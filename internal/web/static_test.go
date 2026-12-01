package web

import (
	"io"
	"km650/internal/config"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStaticCacheControl(t *testing.T) {
	e := newEnv(t, "../../assets")
	for _, p := range []string{"/ruffle/ruffle.js", "/media/7/css/style.css", "/javascript/infobulle.js", "/favicon.ico"} {
		rec := e.do(t, "GET", p, nil)
		if got := rec.Header().Get("Cache-Control"); rec.Code != http.StatusOK || got != "public, max-age=604800" {
			t.Errorf("%s: status %d, Cache-Control %q", p, rec.Code, got)
		}
	}
	if got := e.do(t, "GET", "/public/accueil.html", nil).Header().Get("Cache-Control"); got != "" {
		t.Errorf("accueil: Cache-Control %q", got)
	}
}

func TestStaticIgnoresServerWriteTimeout(t *testing.T) {
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		io.WriteString(w, "ok")
	})
	for _, tc := range []struct {
		h      http.Handler
		wantOK bool
	}{{slow, false}, {longWriteDeadline(slow), true}} {
		srv := httptest.NewUnstartedServer(tc.h)
		srv.Config.WriteTimeout = 100 * time.Millisecond
		srv.Start()
		res, err := http.Get(srv.URL)
		ok := err == nil
		if ok {
			b, rerr := io.ReadAll(res.Body)
			res.Body.Close()
			ok = rerr == nil && string(b) == "ok"
		}
		srv.Close()
		if ok != tc.wantOK {
			t.Errorf("wantOK=%v, got ok=%v (err %v)", tc.wantOK, ok, err)
		}
	}
}

func TestRememberCookieSlides(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "secret1")
	c := sessionCookie(e.login(t, "Robinson", "secret1", true))
	e.clock = fixedNow.Add(2 * time.Hour)
	rec := e.do(t, "GET", "/jeu/jouer.html", nil, c)
	nc := sessionCookie(rec)
	if nc == nil || nc.Value != c.Value || !nc.Expires.Equal(e.clock.Add(30*24*time.Hour).Truncate(time.Second)) {
		t.Fatalf("refreshed cookie %+v", nc)
	}
}

func TestStaticWriteDeadlineIsFinite(t *testing.T) {
	old := staticWriteTimeout
	staticWriteTimeout = 300 * time.Millisecond
	defer func() { staticWriteTimeout = old }()
	stuck := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(600 * time.Millisecond)
		io.WriteString(w, "ok")
	})
	srv := httptest.NewUnstartedServer(longWriteDeadline(stuck))
	srv.Config.WriteTimeout = 100 * time.Millisecond
	srv.Start()
	defer srv.Close()
	if res, err := http.Get(srv.URL); err == nil {
		b, rerr := io.ReadAll(res.Body)
		res.Body.Close()
		if rerr == nil && string(b) == "ok" {
			t.Error("the write deadline was lifted entirely")
		}
	}
}

func TestStaticDotDotInFileName(t *testing.T) {
	e := newEnv(t, "../../assets")
	rec := e.do(t, "GET", "/wiki-img/"+url.PathEscape("Parle_et_échange....JPG"), nil)
	if rec.Code != http.StatusOK {
		t.Errorf("legit file with dots in its name: status %d", rec.Code)
	}
}

func TestStaticRefusesTraversal(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "ok.txt"), []byte("ok"), 0o600)
	os.MkdirAll(filepath.Join(root, "sub"), 0o755)
	os.WriteFile(filepath.Join(filepath.Dir(root), "secret.txt"), []byte("secret"), 0o600)
	h := staticHandler(root + "/sub")
	for _, p := range []string{"/../secret.txt", "/sub/../../secret.txt", "/%2e%2e/secret.txt", "/..%5csecret.txt", `/..\secret.txt`, `/a/..\..\secret.txt`, "/x/", "/.."} {
		req := httptest.NewRequest("GET", "/", nil)
		req.URL.Path = p
		if u, err := url.PathUnescape(p); err == nil {
			req.URL.Path = u
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%q: status %d, want 404", p, rec.Code)
		}
	}
}

func TestFramingHeadersOnHTML(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.player(t)
	c := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	for _, p := range []string{"/public/accueil.html", "/public/reglement.html", "/jeu/jouer.html"} {
		rec := e.do(t, "GET", p, nil, c)
		if rec.Header().Get("X-Frame-Options") != "SAMEORIGIN" || rec.Header().Get("Content-Security-Policy") != "frame-ancestors 'self'" {
			t.Errorf("%s: headers %v", p, rec.Header())
		}
	}
}

func TestSecureCookiesBehindProxy(t *testing.T) {
	e := newEnvCfg(t, "../../assets", "../content/testdata/mini", func(c *config.Config) { c.SecureCookies = true })
	e.register(t, "Robinson", "vendredi")
	rec := e.login(t, "Robinson", "vendredi", false)
	c := sessionCookie(rec)
	if c == nil || !c.Secure {
		t.Fatalf("session cookie %+v", c)
	}
	e.do(t, "GET", "/jeu/jouer.html", nil, c)
	if rec := e.do(t, "POST", "/jeu/se_nourrir.html", url.Values{"coquillages": {"1"}}, c); flashCookie(rec) == nil || !flashCookie(rec).Secure {
		t.Errorf("flash cookie %+v", flashCookie(rec))
	}
	out := e.do(t, "GET", "/j_acegi_logout", nil, c)
	for _, k := range out.Result().Cookies() {
		if !k.Secure {
			t.Errorf("logout cookie %s not Secure", k.Name)
		}
	}
	// default stays off over plain HTTP
	e2 := newEnv(t, "../../assets")
	e2.register(t, "Robinson", "vendredi")
	if c := sessionCookie(e2.login(t, "Robinson", "vendredi", false)); c == nil || c.Secure {
		t.Errorf("default cookie %+v", c)
	}
}

func TestHasDotDotSegment(t *testing.T) {
	for p, want := range map[string]bool{
		"..": true, "/a/../b": true, `/..\x`: true, `/a\..`: true, "/.. ": true, "/...": true, "/.. ./x": true,
		"/a..b": false, "/Parle....JPG": false, "/a/b.c": false, "/.hidden": false, "/": false,
	} {
		if got := hasDotDotSegment(p); got != want {
			t.Errorf("%q: %v, want %v", p, got, want)
		}
	}
}
