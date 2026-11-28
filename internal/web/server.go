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
}

// Option adjusts the server built by New.
type Option func(*server)

// WithRNG replaces the random generator of the game rules (tests force draws with it).
func WithRNG(r game.RNG) Option {
	return func(s *server) { s.rng = &lockedRNG{r: r} }
}

// New builds the HTTP handler. now drives every time-dependent output.
func New(cfg config.Config, c *content.Content, st *store.Store, now func() time.Time, opts ...Option) http.Handler {
	s := &server{cfg: cfg, content: c, st: st, now: now, mux: http.NewServeMux(), pages: loadTemplates(), rng: newLockedRNG()}
	for _, o := range opts {
		o(s)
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
	s.mux.ServeHTTP(w, r)
}

func (s *server) routes() {
	static := longWriteDeadline(staticHandler(s.cfg.Assets))
	for _, p := range []string{"/media/", "/ruffle/", "/javascript/", "/wiki-img/"} {
		s.mux.Handle("GET "+p, static)
	}
	s.mux.Handle("GET /favicon.ico", static)

	s.mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/public/accueil.html", http.StatusFound)
	})
	s.mux.HandleFunc("GET /public/accueil.html", s.accueil)
	s.mux.HandleFunc("GET /public/inscription.html", s.inscriptionForm)
	s.mux.HandleFunc("POST /public/inscription.html", s.inscriptionSubmit)
	s.mux.HandleFunc("GET /public/reglement.html", s.staticPage("reglement"))
	s.mux.HandleFunc("GET /public/confidentialite.html", s.staticPage("confidentialite"))

	s.mux.HandleFunc("POST /j_security_check", s.login)
	s.mux.HandleFunc("/j_acegi_logout", s.logout)

	s.mux.Handle("GET /jeu/jouer.html", s.jeuPage(http.HandlerFunc(s.jouer)))
	// ajax.js sends "id=3&amp;t=…" (a literal &amp;): AllowQuerySemicolons, on this route only, keeps net/http from logging the ";" of every click.
	s.mux.Handle("GET /jeu/action.html", http.AllowQuerySemicolons(s.requireUser(http.HandlerFunc(s.ajaxAction))))
	s.mux.Handle("GET /jeu/actionner.html", s.requireUser(sameOriginOnly(s.comaGuard(http.HandlerFunc(s.actionner)))))
	s.mux.Handle("GET /jeu/fabriquer_campement.html", s.requireUser(sameOriginOnly(s.comaGuard(http.HandlerFunc(s.fabriquerCampement)))))
	s.mux.Handle("GET /jeu/objectifs.html", s.jeuPage(http.HandlerFunc(s.objectifs)))
	s.mux.Handle("GET /jeu/coma.html", s.requireUser(http.HandlerFunc(s.coma)))
	s.mux.Handle("GET /jeu/sortir_coma.html", s.requireUser(http.HandlerFunc(s.sortirComa)))
	s.mux.Handle("GET /jeu/refresh_objectif.html", s.requireUser(http.HandlerFunc(s.refreshObjectif)))
	s.mux.Handle("POST /jeu/action_choix.html", s.requireUser(s.choixPost()))
	s.mux.Handle("GET /jeu/inventaire.html", s.jeuPage(http.HandlerFunc(s.inventaire)))
	s.mux.Handle("POST /jeu/inventaire.html", s.requireUser(s.equipPost()))
	s.mux.Handle("GET /jeu/fabrication.html", s.jeuPage(http.HandlerFunc(s.fabrication)))
	s.mux.Handle("POST /jeu/fabrication.html", s.requireUser(s.craftPost()))
	s.mux.Handle("GET /jeu/campement.html", s.jeuPage(http.HandlerFunc(s.campement)))
	s.mux.Handle("GET /jeu/aptitudes.html", s.jeuPage(http.HandlerFunc(s.aptitudes)))
	s.mux.Handle("GET /jeu/carte.html", s.jeuPage(http.HandlerFunc(s.carte)))
	s.mux.Handle("POST /jeu/aptitudes.html", s.requireUser(s.allocatePost()))
	s.mux.Handle("POST /jeu/niveau.html", s.requireUser(s.levelUpPost("/jeu/aptitudes.html")))
	s.mux.Handle("POST /jeu/niveau_suivant.html", s.requireUser(s.levelUpPost("/jeu/objectifs.html")))
	s.mux.Handle("POST /jeu/se_nourrir.html", s.requireUser(s.seNourrirPost()))
	for _, p := range bientotPages {
		s.mux.Handle("GET /jeu/"+p+".html", s.jeuPage(http.HandlerFunc(s.bientot)))
	}
	for p, to := range pageRedirects {
		s.mux.Handle("GET "+p, s.jeuPage(http.RedirectHandler(to, http.StatusFound)))
	}
	s.mux.Handle("GET /jeu/boutique.html", s.requireUser(http.HandlerFunc(s.boutique)))
	s.mux.Handle("POST /jeu/boutique.html", s.requireUser(s.buyPost()))

	s.mux.Handle("GET /admin/{$}", s.requireUser(s.requireAdmin(http.HandlerFunc(s.admin))))
	s.mux.Handle("POST /admin/invitation", s.requireUser(s.requireAdmin(http.HandlerFunc(s.adminInvite))))
	s.mux.Handle("POST /admin/points", s.requireUser(s.requireAdmin(http.HandlerFunc(s.adminPoints))))
}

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
