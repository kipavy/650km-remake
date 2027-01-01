package web

import (
	"bytes"
	"embed"
	"errors"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"path"
	"slices"
	"strings"

	"km650/internal/store"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

type pageTemplate = template.Template

var (
	publicPages = []string{"accueil", "inscription", "reglement", "confidentialite"}
	// jeuPages are the game pages of the base; the other game pages are discovered (loadTemplatesFS).
	jeuPages = []string{"jouer", "nouveau", "inventaire", "artefacts", "bidouilles", "livres", "outils", "objets_quete", "equipement", "fabrication", "campement", "aptitudes", "carte", "admin", "boutique", "bientot", "coma", "objectifs", "combat"}
)

// loadTemplates parses the embedded templates; see loadTemplatesFS.
func loadTemplates() map[string]*pageTemplate { return loadTemplatesFS(templateFS) }

// sharedTemplate reports whether a template file is a fragment included in every game page (and in "blocs").
func sharedTemplate(base string) bool {
	return strings.HasPrefix(base, "layout_") || strings.HasPrefix(base, "blocs_") || strings.HasPrefix(base, "bloc_") || base == "inventaire_commun.tmpl"
}

// loadTemplatesFS discovers templates/*.tmpl in fsys: the publicPages use layout_public, the shared fragments
// (layout_*, blocs_*, bloc_*, inventaire_commun) are included in every game page, and any other template is a game
// page named after its file. A plan adds a page by adding a file, without touching this one.
func loadTemplatesFS(fsys fs.FS) map[string]*pageTemplate {
	files, err := fs.Glob(fsys, "templates/*.tmpl")
	if err != nil || len(files) == 0 {
		panic("web: no templates found")
	}
	var shared, blocs []string
	var pagesFound []string
	for _, f := range files {
		base := path.Base(f)
		switch {
		case base == "layout_public.tmpl", modernFile(base):
		case sharedTemplate(base):
			shared = append(shared, f)
			if strings.HasPrefix(base, "blocs_") || strings.HasPrefix(base, "bloc_") {
				blocs = append(blocs, f)
			}
		default:
			pagesFound = append(pagesFound, strings.TrimSuffix(base, ".tmpl"))
		}
	}
	// the names defined by each file: a name defined twice among the files of one page would silently override
	// (html/template keeps the last), so it panics; only "content", defined once by each page, repeats across pages.
	defs := map[string][]string{}
	for _, f := range files {
		defs[f] = definedNames(fsys, f)
	}
	check := func(page string, fs ...string) {
		owner := map[string]string{}
		for _, f := range fs {
			for _, n := range defs[f] {
				if o, dup := owner[n]; dup {
					panic("web: template " + n + " defined by " + o + " and " + f + " (page " + page + ")")
				}
				owner[n] = f
			}
		}
	}
	pages := map[string]*pageTemplate{}
	for _, p := range pagesFound {
		if slices.Contains(publicPages, p) {
			check(p, "templates/layout_public.tmpl", "templates/"+p+".tmpl")
			pages[p] = template.Must(template.ParseFS(fsys, "templates/layout_public.tmpl", "templates/"+p+".tmpl"))
			continue
		}
		check(p, append(slices.Clone(shared), "templates/"+p+".tmpl")...)
		pages[p] = template.Must(template.ParseFS(fsys, append(slices.Clone(shared), "templates/"+p+".tmpl")...))
	}
	addModern(fsys, pages, shared, pagesFound, check)
	check("blocs", blocs...)
	// the blocks alone, for the answers of ajax.go
	pages["blocs"] = template.Must(template.ParseFS(fsys, blocs...))
	return pages
}

// definedNames lists the {{define}} names of a template file (not the file's own template).
func definedNames(fsys fs.FS, file string) []string {
	b, err := fs.ReadFile(fsys, file)
	if err != nil {
		panic(err)
	}
	root := path.Base(file)
	t := template.Must(template.New(root).Parse(string(b)))
	var names []string
	for _, d := range t.Templates() {
		if d.Name() != root {
			names = append(names, d.Name())
		}
	}
	return names
}

type publicData struct {
	Heure, Mn, Sec    int
	EnLigne, Inscrits int
	Erreur, Info      string
	Login, Invitation string
	Objet             string
	Parrain           string // login of the referral link (parrainage.go)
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
	page, root := s.pages[name], templateRoot(name)
	if b, ok := data.(interface{ modernPage(string) string }); ok {
		if m := s.pages[b.modernPage(name)]; m != nil {
			page, root = m, modernLayout
		}
	}
	if err := page.ExecuteTemplate(&buf, root, data); err != nil {
		s.serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}

func templateRoot(name string) string {
	if slices.Contains(publicPages, name) {
		return "layout_public.tmpl"
	}
	return "layout_jeu.tmpl"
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
	s.renderPublic(w, "inscription", func(d *publicData) { d.Parrain = referrerOf(r) })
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

type startChoice struct {
	item string
	qty  int
}

// startChoices maps the registration form values of the original site to the starting item.
var startChoices = map[string]startChoice{
	"18": {"tube_d_aspirine", 3},
	"19": {"machette_a_bois", 1},
	"20": {"barre_de_cereales", 3},
}

func (s *server) inscriptionSubmit(w http.ResponseWriter, r *http.Request) {
	login := strings.TrimSpace(r.PostFormValue("joueur.login"))
	pass := r.PostFormValue("joueur.password")
	invite := strings.ToUpper(strings.TrimSpace(r.PostFormValue("invitation")))
	objet := r.PostFormValue("objet")
	parrain := referrerOf(r)
	fail := func(msg string) {
		s.renderPublic(w, "inscription", func(d *publicData) {
			d.Erreur, d.Login, d.Invitation, d.Objet, d.Parrain = msg, login, invite, objet, parrain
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
	choice, ok := startChoices[objet]
	if !ok {
		fail("Choisissez un objet de départ.")
		return
	}
	uid, err := s.st.Register(login, pass, invite, choice.item)
	if err != nil {
		for _, e := range registerErrors {
			if errors.Is(err, e.err) {
				fail(e.msg)
				return
			}
		}
		s.serverError(w, err)
		return
	}
	if parrain != "" {
		if _, err := s.st.SetReferrer(uid, parrain); err != nil { // the account exists: a lost referrer is no reason to fail
			log.Printf("parrainage: %v", err)
		}
		http.SetCookie(w, referrerCookie(r, "", -1))
	}
	http.Redirect(w, r, "/public/accueil.html?inscrit=1", http.StatusFound)
}
