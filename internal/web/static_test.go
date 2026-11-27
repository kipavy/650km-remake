package web

import (
	"io"
	"net/http"
	"net/http/httptest"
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
