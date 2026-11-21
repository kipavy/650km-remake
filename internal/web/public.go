package web

import (
	"bytes"
	"embed"
	"errors"
	"html/template"
	"net/http"
	"strings"

	"km650/internal/store"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

type pageTemplate = template.Template

var publicPages = []string{"accueil", "inscription", "reglement", "confidentialite"}

func loadTemplates() map[string]*pageTemplate {
	pages := map[string]*pageTemplate{}
	for _, p := range publicPages {
		pages[p] = template.Must(template.ParseFS(templateFS, "templates/layout_public.tmpl", "templates/"+p+".tmpl"))
	}
	pages["jouer"] = template.Must(template.ParseFS(templateFS, "templates/jouer_placeholder.tmpl"))
	return pages
}

type publicData struct {
	Heure, Mn, Sec    int
	EnLigne, Inscrits int
	Erreur, Info      string
	Login, Invitation string
}

func (s *server) publicData() (publicData, error) {
	now := s.now()
	paris := now.In(s.cfg.Location)
	d := publicData{Heure: paris.Hour(), Mn: paris.Minute(), Sec: paris.Second()}
	var err error
	if d.EnLigne, err = s.st.CountActiveSessions(now); err != nil {
		return d, err
	}
	d.Inscrits, err = s.st.CountUsers()
	return d, err
}

func (s *server) render(w http.ResponseWriter, name string, data any) {
	var buf bytes.Buffer
	if err := s.pages[name].ExecuteTemplate(&buf, templateRoot(name), data); err != nil {
		s.serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

func templateRoot(name string) string {
	if name == "jouer" {
		return "jouer_placeholder.tmpl"
	}
	return "layout_public.tmpl"
}

func (s *server) renderPublic(w http.ResponseWriter, name string, edit func(*publicData)) {
	d, err := s.publicData()
	if err != nil {
		s.serverError(w, err)
		return
	}
	if edit != nil {
		edit(&d)
	}
	s.render(w, name, d)
}

func (s *server) accueil(w http.ResponseWriter, r *http.Request) {
	s.renderPublic(w, "accueil", func(d *publicData) {
		q := r.URL.Query()
		if q.Get("erreur") == "1" {
			d.Erreur = "Identifiant ou mot de passe incorrect."
		}
		if q.Get("inscrit") == "1" {
			d.Info = "Bienvenue sur l'île ! Votre compte est créé, vous pouvez vous connecter."
		}
	})
}

func (s *server) staticPage(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { s.renderPublic(w, name, nil) }
}

func (s *server) inscriptionForm(w http.ResponseWriter, r *http.Request) {
	s.renderPublic(w, "inscription", nil)
}

var registerErrors = []struct {
	err error
	msg string
}{
	{store.ErrInviteInvalid, "Code d'invitation invalide ou déjà utilisé."},
	{store.ErrLoginTaken, "Ce nom d'aventurier est déjà pris."},
	{store.ErrLoginInvalid, "Le login doit faire 3 à 20 caractères (lettres, chiffres, _ ou -)."},
	{store.ErrPasswordTooShort, "Le mot de passe doit faire au moins 6 caractères."},
	{store.ErrPasswordTooLong, "Le mot de passe est trop long (72 octets maximum)."},
}

func (s *server) inscriptionSubmit(w http.ResponseWriter, r *http.Request) {
	login := strings.TrimSpace(r.PostFormValue("joueur.login"))
	pass := r.PostFormValue("joueur.password")
	invite := strings.ToUpper(strings.TrimSpace(r.PostFormValue("invitation")))
	fail := func(msg string) {
		s.renderPublic(w, "inscription", func(d *publicData) {
			d.Erreur, d.Login, d.Invitation = msg, login, invite
		})
	}
	switch {
	case pass != r.PostFormValue("password2"):
		fail("Les deux mots de passe ne correspondent pas.")
		return
	case r.PostFormValue("reglementChk") == "":
		fail("Vous devez accepter les conditions d'utilisation.")
		return
	}
	if _, err := s.st.Register(login, pass, invite); err != nil {
		for _, e := range registerErrors {
			if errors.Is(err, e.err) {
				fail(e.msg)
				return
			}
		}
		s.serverError(w, err)
		return
	}
	http.Redirect(w, r, "/public/accueil.html?inscrit=1", http.StatusFound)
}

// jouerPlaceholder stands in until the game page exists.
func (s *server) jouerPlaceholder(w http.ResponseWriter, r *http.Request) {
	uid, _ := currentUser(r)
	s.render(w, "jouer", struct{ UID int64 }{uid})
}
