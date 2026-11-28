package web

import (
	"errors"
	"net/http"
	"strings"

	"km650/internal/game"
	"km650/internal/store"
)

// The pause of options.html (game.Pause): during it, every /jeu/ page but options, profil, messagerie, boutique and
// goodies shows the pause message with the button « Reprendre le jeu » (guess, not captured). The actions are refused by
// the rules (game.PausedMessage).

// pausePages are the pages a paused player can still open (guess, plan 3 social).
var pausePages = map[string]bool{
	"/jeu/options.html": true, "/jeu/profil.html": true, "/jeu/messagerie.html": true, "/jeu/ecrire_message.html": true,
	"/jeu/boutique.html": true, "/jeu/goodies.html": true,
}

type pauseData struct {
	pageBase
	Until string
}

// pauseGuard shows the pause page instead of a /jeu/ page during a pause.
func (s *server) pauseGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if pausePages[r.URL.Path] {
			next.ServeHTTP(w, r)
			return
		}
		uid, _ := currentUser(r)
		st, err := s.st.GetPlayer(uid)
		switch {
		case errors.Is(err, store.ErrNoPlayer) || (err == nil && !game.Paused(st)):
			next.ServeHTTP(w, r)
		case err != nil:
			s.serverError(w, err)
		default:
			s.render(w, "pause", pauseData{pageBase: s.base(w, r, st), Until: s.frDate(st.PausedUntil)})
		}
	})
}

// pauseAction is GET /jeu/options.html?action=pause, after the confirm() of Pause() ([J]options.html:277).
func (s *server) pauseAction(w http.ResponseWriter, r *http.Request, uid int64) {
	var until string
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Repair(p, s.content)
		if err := game.Pause(p, s.content, s.cfg, s.now()); err != nil {
			return err
		}
		until = s.frDate(p.PausedUntil)
		return nil
	})
	switch {
	case errors.Is(err, game.ErrRefused):
		back(w, r, optionsPage, true, refusalText(err))
	case errors.Is(err, store.ErrNoPlayer):
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusSeeOther)
	case err != nil:
		s.serverError(w, err)
	default:
		back(w, r, optionsPage, false, "Votre compte est en pause. Vous pourrez reprendre le jeu le "+until+".") // guess
	}
}

// resume is POST /jeu/options.html (action=reprendre): the button « Reprendre le jeu » (guess).
func (s *server) resume(w http.ResponseWriter, r *http.Request, uid int64) {
	if _, bad := formFields(r.PostForm, "action"); bad != "" {
		back(w, r, optionsPage, true, bad)
		return
	}
	err := s.st.WithPlayer(uid, func(p *game.State) error { return game.Unpause(p, s.cfg, s.now()) })
	switch {
	case errors.Is(err, game.ErrRefused):
		back(w, r, "/jeu/jouer.html", true, strings.TrimSpace(refusalText(err)))
	case errors.Is(err, store.ErrNoPlayer):
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusSeeOther)
	case err != nil:
		s.serverError(w, err)
	default:
		back(w, r, "/jeu/jouer.html", false, "Vous reprenez le jeu.") // guess
	}
}
