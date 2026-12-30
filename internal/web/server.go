// Package web serves the original assets, the public pages and the game pages.
package web

import (
	"context"
	"crypto/rand"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

type server struct {
	cfg     config.Config
	content *content.Content
	st      *store.Store
	now     func() time.Time
	mux     *http.ServeMux
	pages   map[string]*pageTemplate
	rng     *lockedRNG
	served  map[string]bool // "METHOD path" ("ANY path" without method) of every route registered through handle
	scores  scoreCache
	adm     adminOptions // plan 5: hooks of the admin (WithReloader, WithWorld)
}

// Option adjusts the server built by New.
type Option func(*server)

// WithRNG replaces the random generator of the game rules (tests force draws with it).
func WithRNG(r game.RNG) Option {
	return func(s *server) { s.rng = &lockedRNG{r: r} }
}

// New builds the HTTP handler. now drives every time-dependent output.
func New(cfg config.Config, c *content.Content, st *store.Store, now func() time.Time, opts ...Option) http.Handler {
	s := &server{cfg: cfg, content: c, st: st, now: now, mux: http.NewServeMux(), pages: loadTemplates(), rng: newLockedRNG(), served: map[string]bool{}}
	for _, o := range opts {
		o(s)
	}
	if st != nil && s.cfg.World.OverridesAt == nil {
		s.cfg.World.OverridesAt = s.worldOverridesAt // plan 4: the admin overrides of the world, read at each request
	}
	s.routes()
	return s
}

type secureKey struct{}

// secureRequest reports whether cookies set for r must be Secure: direct TLS, or secure_cookies behind a TLS proxy.
func secureRequest(r *http.Request) bool {
	return r.TLS != nil || r.Context().Value(secureKey{}) != nil
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.cfg.SecureCookies {
		r = r.WithContext(context.WithValue(r.Context(), secureKey{}, true))
	}
	h := w.Header()
	h.Set("X-Frame-Options", "SAMEORIGIN")
	h.Set("Content-Security-Policy", "frame-ancestors 'self'")
	s.serveLogged(w, r) // the mux, with the access log of plan 5
}

func (s *server) routes() {
	static := longWriteDeadline(staticHandler(s.cfg.Assets))
	for _, p := range []string{"/media/", "/ruffle/", "/javascript/", "/wiki-img/"} {
		s.handle("GET "+p, static)
	}
	s.handle("GET /favicon.ico", static)

	s.handleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/public/accueil.html", http.StatusFound)
	})
	s.handleFunc("GET /public/accueil.html", s.accueil)
	s.handleFunc("GET /public/inscription.html", s.inscriptionForm)
	s.handleFunc("POST /public/inscription.html", s.inscriptionSubmit)
	s.handleFunc("GET /public/reglement.html", s.staticPage("reglement"))
	s.handleFunc("GET /public/confidentialite.html", s.staticPage("confidentialite"))

	s.handleFunc("POST /j_security_check", s.login)
	s.handleFunc("/j_acegi_logout", s.logout)

	s.handle("GET /jeu/jouer.html", s.jeuPage(http.HandlerFunc(s.jouer)))
	// ajax.js sends "id=3&amp;t=…" (a literal &amp;): AllowQuerySemicolons, on this route only, keeps net/http from logging the ";" of every click.
	s.handle("GET /jeu/action.html", http.AllowQuerySemicolons(s.requireUser(http.HandlerFunc(s.ajaxAction))))
	s.handle("GET /jeu/actionner.html", s.requireUser(sameOriginOnly(s.comaGuard(http.HandlerFunc(s.actionner)))))
	s.handle("GET /jeu/fabriquer_campement.html", s.requireUser(sameOriginOnly(s.comaGuard(http.HandlerFunc(s.fabriquerCampement)))))
	s.handle("GET /jeu/evoluer_campement.html", s.requireUser(sameOriginOnly(s.comaGuard(http.HandlerFunc(s.evoluerCampement)))))
	s.handle("GET /jeu/objectifs.html", s.jeuPage(http.HandlerFunc(s.objectifs)))
	s.handle("GET /jeu/coma.html", s.requireUser(http.HandlerFunc(s.coma)))
	s.handle("GET /jeu/combat.html", s.requireUser(s.pauseGuard(http.HandlerFunc(s.combat)))) // no comaGuard: a fight can end in a coma
	s.handle("GET /jeu/sortir_coma.html", s.requireUser(http.HandlerFunc(s.sortirComa)))
	s.handle("GET /jeu/refresh_objectif.html", s.requireUser(http.HandlerFunc(s.refreshObjectif)))
	for _, def := range invPages {
		s.handle("GET "+def.Path, s.jeuPage(s.inventairePage(def)))
	}
	s.handle("POST /jeu/equipement.html", s.requireUser(s.equipPost()))
	s.handle("GET /jeu/utiliser.html", s.requireUser(http.HandlerFunc(s.utiliser)))
	s.handle("GET /jeu/equiper.html", s.requireUser(http.HandlerFunc(s.utiliser))) // the timed artefacts
	s.handle("GET /jeu/fabrication.html", s.jeuPage(http.HandlerFunc(s.fabrication)))
	s.handle("POST /jeu/fabriquer_objet.html", s.requireUser(s.craftPost()))
	s.handle("GET /jeu/campement.html", s.jeuPage(http.HandlerFunc(s.campement)))
	s.handle("GET /jeu/aptitudes.html", s.jeuPage(http.HandlerFunc(s.aptitudes)))
	s.handle("GET /jeu/carte.html", s.jeuPage(http.HandlerFunc(s.carte)))
	s.handle("POST /jeu/aptitudes.html", s.requireUser(s.allocatePost()))
	s.handle("POST /jeu/niveau_suivant.html", s.requireUser(s.levelUpPost("/jeu/objectifs.html")))
	s.handle("POST /jeu/se_nourrir.html", s.requireUser(s.seNourrirPost()))
	s.handle("GET /jeu/boutique.html", s.requireUser(http.HandlerFunc(s.boutique)))
	s.handle("POST /jeu/boutique.html", s.requireUser(s.buyPost()))

	for _, g := range routeGroups {
		g(s)
	}
	// the placeholder only for the pages that no plan serves
	for _, p := range bientotPages {
		if !s.servedGET("/jeu/" + p + ".html") {
			s.handle("GET /jeu/"+p+".html", s.jeuPage(http.HandlerFunc(s.bientot)))
		}
	}
}

// routeGroups are the route registrations of the plans: each plan appends its own in an init function of its
// <plan>_routes.go file. They run after the base routes and before the "Bientôt" placeholders.
var routeGroups []func(*server)

// handle registers a route and notes the path it serves.
func (s *server) handle(pattern string, h http.Handler) {
	method, p := "ANY", pattern
	if m, rest, ok := strings.Cut(pattern, " "); ok {
		method, p = m, strings.TrimSpace(rest)
	}
	s.served[method+" "+p] = true
	s.mux.Handle(pattern, h)
}

func (s *server) handleFunc(pattern string, h http.HandlerFunc) { s.handle(pattern, h) }

// servedGET reports whether a GET on path is already served by a registered route.
func (s *server) servedGET(path string) bool { return s.served["GET "+path] || s.served["ANY "+path] }

var contentTypes = map[string]string{
	".css":  "text/css; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".wasm": "application/wasm",
	".swf":  "application/x-shockwave-flash",
	".png":  "image/png",
	".gif":  "image/gif",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".webp": "image/webp",
	".svg":  "image/svg+xml",
	".ico":  "image/x-icon",
	".mp3":  "audio/mpeg",
	".xml":  "text/xml; charset=utf-8",
}

// noDirFS hides directories so http.FileServer never lists them.
type noDirFS struct{ http.FileSystem }

func (f noDirFS) Open(name string) (http.File, error) {
	file, err := f.FileSystem.Open(name)
	if err != nil {
		return nil, err
	}
	st, err := file.Stat()
	if err != nil || st.IsDir() {
		file.Close()
		return nil, os.ErrNotExist
	}
	return file, nil
}

func staticHandler(root string) http.Handler {
	fsrv := http.FileServer(noDirFS{http.Dir(root)})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := path.Clean("/" + r.URL.Path)
		if strings.HasSuffix(r.URL.Path, "/") || hasDotDotSegment(r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		// Windows' registry may map extensions to odd types; pin the ones we serve.
		if ct, ok := contentTypes[strings.ToLower(path.Ext(p))]; ok {
			w.Header().Set("Content-Type", ct)
		}
		// The original assets never change; FileServer drops this header on errors.
		w.Header().Set("Cache-Control", staticCacheControl)
		fsrv.ServeHTTP(w, r)
	})
}

const staticCacheControl = "public, max-age=604800"

// staticWriteTimeout replaces the server-wide WriteTimeout for static files, which would cut large
// ones (the ~14 MB Ruffle wasm) on slow links.
var staticWriteTimeout = 10 * time.Minute

func longWriteDeadline(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(staticWriteTimeout)) // unsupported writers keep their defaults
		h.ServeHTTP(w, r)
	})
}

func randomKey() []byte {
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		panic(err)
	}
	return k
}

// hasDotDotSegment reports whether a decoded path has a ".." segment (or a Windows-equivalent), with / or  as separators.
func hasDotDotSegment(p string) bool {
	for _, seg := range strings.FieldsFunc(p, func(r rune) bool { return r == '/' || r == '\\' }) {
		// Windows ignores trailing dots and spaces, so ".. " and "..." also climb
		if strings.Trim(seg, ". ") == "" && strings.Count(seg, ".") >= 2 {
			return true
		}
	}
	return false
}
