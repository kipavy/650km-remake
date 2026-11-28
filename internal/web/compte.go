package web

import (
	"errors"
	"net/http"

	"km650/internal/game"
	"km650/internal/store"
)

// Account pages of the top menu: profil.html ([C]profil.html:268-345, without the Patreon block nor the e-mail),
// reparer_compte.html ([C]reparer_compte.html:266-277) and options.html ([J]options.html:266-395, without the Patreon
// paragraph). The remake sends no e-mail: the unsubscription is confirmed by the password (guess).

const (
	profilePage  = "/jeu/profil.html"
	optionsPage  = "/jeu/options.html"
	msgBadOld    = "Mot de passe actuel incorrect."               // guess
	msgMismatch  = "Les deux mots de passe ne correspondent pas." // as the registration
	msgProfileOK = "Votre profil a été mis à jour."               // guess
)

type profilData struct {
	pageBase
	Login string
	ID    int64
}

// profil is GET /jeu/profil.html: the login and the id of the logged-in player only.
func (s *server) profil(w http.ResponseWriter, r *http.Request) {
	uid, _, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	login, err := s.st.Login(uid)
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, "profil", profilData{pageBase: b, Login: login, ID: uid})
}

// profilPost is POST /jeu/profil.html (ancienPassword, password, password2): changes the password; the other sessions
// of the player end (guess).
func (s *server) profilPost(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, profilePage) {
		return
	}
	if _, bad := formFields(r.PostForm, "ancienPassword", "password", "password2"); bad != "" {
		back(w, r, profilePage, true, bad)
		return
	}
	pass := r.PostForm.Get("password") // not trimmed: a password keeps its spaces
	if pass != r.PostForm.Get("password2") {
		back(w, r, profilePage, true, msgMismatch)
		return
	}
	uid, _ := currentUser(r)
	sess, _ := sessionFrom(r)
	err := s.st.ChangePassword(uid, r.PostForm.Get("ancienPassword"), pass, sess.token)
	if errors.Is(err, store.ErrBadCredentials) {
		back(w, r, profilePage, true, msgBadOld)
		return
	}
	for _, e := range registerErrors {
		if errors.Is(err, e.err) {
			back(w, r, profilePage, true, e.msg)
			return
		}
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	back(w, r, profilePage, false, msgProfileOK)
}

type reparerData struct {
	pageBase
	Repaired bool
}

// reparerCompte is GET /jeu/reparer_compte.html and /jeu/vider_cache.html (guess: the same tool), the links of
// profil.html. It changes the state, so it refuses cross-site requests.
func (s *server) reparerCompte(w http.ResponseWriter, r *http.Request) {
	uid, _ := currentUser(r)
	repaired := false
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		repaired = game.RepairAccount(p, s.content)
		return nil
	})
	if errors.Is(err, store.ErrNoPlayer) {
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusSeeOther)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	s.render(w, "reparer_compte", reparerData{pageBase: s.base(w, r, &st), Repaired: repaired})
}

type optionsData struct {
	pageBase
	Admin bool
}

// optionMessages are the flashes of the toggles (guess): [on, off].
var optionMessages = map[string][2]string{
	"flash":  {"Les en-têtes flash sont désactivés.", "Les en-têtes flash sont réactivés."},
	"bulles": {"Les infobulles sont désactivées.", "Les infobulles sont réactivées."},
	"amitie": {"Les demandes d'amitié sont bloquées.", "Les demandes d'amitié sont de nouveau acceptées."},
}

// options is GET /jeu/options.html[?action=flash|bulles|amitie|pause]. An action changes the account: it refuses
// cross-site requests, then goes back to options.html with a flash.
func (s *server) options(w http.ResponseWriter, r *http.Request) {
	action := r.URL.Query().Get("action")
	if action == "" {
		s.comaGuard(http.HandlerFunc(s.optionsPage)).ServeHTTP(w, r)
		return
	}
	if crossSite(r) {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
		return
	}
	uid, _ := currentUser(r)
	if action == "pause" {
		s.pauseAction(w, r, uid)
		return
	}
	msgs, ok := optionMessages[action]
	if !ok {
		back(w, r, optionsPage, true, "Action inconnue.")
		return
	}
	on, err := s.st.ToggleOption(uid, action)
	if err != nil {
		s.serverError(w, err)
		return
	}
	msg := msgs[1]
	if on {
		msg = msgs[0]
	}
	back(w, r, optionsPage, false, msg)
}

// pauseAction is ?action=pause: not available before the pause task (guess).
func (s *server) pauseAction(w http.ResponseWriter, r *http.Request, uid int64) {
	back(w, r, optionsPage, true, "Bientôt disponible.")
}

func (s *server) optionsPage(w http.ResponseWriter, r *http.Request) {
	_, _, b, ok := s.socialPage(w, r)
	if !ok {
		return
	}
	s.render(w, "options", optionsData{pageBase: b, Admin: b.IsAdmin})
}

// optionsPost is POST /jeu/options.html (action=desinscription, password): deletes the account after checking the
// password (guess: the retro sends an e-mail with a link). An admin account cannot unsubscribe (guess).
func (s *server) optionsPost(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, optionsPage) {
		return
	}
	uid, _ := currentUser(r)
	switch r.PostForm.Get("action") {
	case "desinscription":
		if _, bad := formFields(r.PostForm, "action", "password"); bad != "" {
			back(w, r, optionsPage, true, bad)
			return
		}
		if admin, err := s.st.IsAdmin(uid); err != nil || admin {
			if err != nil {
				s.serverError(w, err)
				return
			}
			back(w, r, optionsPage, true, "Un compte administrateur ne peut pas se désinscrire.")
			return
		}
		err := s.st.CheckPassword(uid, r.PostForm.Get("password"))
		if errors.Is(err, store.ErrBadCredentials) {
			back(w, r, optionsPage, true, msgBadOld)
			return
		}
		if err == nil {
			err = s.st.DeleteUser(uid)
		}
		if err != nil {
			s.serverError(w, err)
			return
		}
		s.logout(w, r)
	default:
		s.optionsPostMore(w, r, uid)
	}
}

// optionsPostMore handles the other POST actions of options.html.
func (s *server) optionsPostMore(w http.ResponseWriter, r *http.Request, uid int64) {
	back(w, r, optionsPage, true, badRequest)
}
