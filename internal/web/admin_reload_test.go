package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type fakeReloader struct {
	reloads, reverts int
	err              error
	info             ReloadInfo
}

func (f *fakeReloader) Reload() error {
	f.reloads++
	if f.err != nil {
		f.info.LastError = f.err.Error()
	}
	return f.err
}

func (f *fakeReloader) Revert() error    { f.reverts++; return nil }
func (f *fakeReloader) Info() ReloadInfo { return f.info }

func TestAdminReloadRoute(t *testing.T) {
	fr := &fakeReloader{info: ReloadInfo{Data: "abc123", Config: "def456", CanRevert: true}}
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithReloader(fr))
	pc := e.player(t)
	c := e.admin(t)
	expectExpired(t, e.do(t, "POST", "/admin/recharger", url.Values{"_csrf": {"bad"}}, c), "/admin/")
	if rec := e.do(t, "POST", "/admin/recharger", url.Values{"_csrf": {e.csrf(t, pc)}}, pc); rec.Code != http.StatusForbidden {
		t.Errorf("player: status %d", rec.Code)
	}
	if fr.reloads != 0 {
		t.Fatal("reloaded without a valid admin request")
	}
	body := e.get(t, c, "/admin/")
	for _, want := range []string{"Recharger données et config", "abc123", `action="/admin/recharger?revenir=1"`} {
		if !strings.Contains(body, want) {
			t.Errorf("admin page lacks %q", want)
		}
	}
	f := e.adminPost(t, c, "/admin/recharger", "/admin/", url.Values{})
	if fr.reloads != 1 || !strings.Contains(adminFlashText(t, f), "rechargées") {
		t.Errorf("reloads %d, flash %q", fr.reloads, adminFlashText(t, f))
	}
	// failure: an error flash, and the whole error on the page
	long := "data/items.yaml: ligne 12 : champ inconnu « prix »" + strings.Repeat(" détail", 200)
	fr.err = errors.New(long)
	f = e.adminPost(t, c, "/admin/recharger", "/admin/", url.Values{})
	if fl, _ := decodeFlash(f.Value); !fl.Error || !strings.Contains(fl.Messages[0], "champ inconnu") {
		t.Errorf("flash %+v", fl)
	}
	if body := e.get(t, c, "/admin/", f); !strings.Contains(body, strings.TrimSpace(strings.Repeat(" détail", 200))) {
		t.Error("full error missing from the admin page")
	}
	// revert
	fr.err = nil
	e.adminPost(t, c, "/admin/recharger?revenir=1", "/admin/", url.Values{})
	if fr.reverts != 1 {
		t.Errorf("reverts %d", fr.reverts)
	}
	lines, _ := e.st.ListAudit(0, 10)
	if len(lines) != 3 {
		t.Fatalf("audit %+v", lines)
	}
	for _, l := range lines {
		if l.Kind != "reload" {
			t.Errorf("kind %q", l.Kind)
		}
	}
	if !strings.Contains(lines[1].Detail, `"ok":false`) || !strings.Contains(lines[1].Detail, "champ inconnu") {
		t.Errorf("failed reload detail %s", lines[1].Detail)
	}
}

func TestAdminReloadUnavailable(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.admin(t)
	if !strings.Contains(e.get(t, c, "/admin/"), "Rechargement à chaud indisponible") {
		t.Error("no notice without a Reloader")
	}
	f := e.adminPost(t, c, "/admin/recharger", "/admin/", url.Values{})
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Errorf("flash %+v", fl)
	}
}

func TestHealthz(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.player(t)
	rec := e.do(t, "GET", "/healthz", nil)
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d, headers %v", rec.Code, rec.Header())
	}
	var b map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil {
		t.Fatal(err)
	}
	if b["ok"] != true || b["db"] != "ok" || len(b["content"].(string)) != 12 || b["version"] == "" {
		t.Errorf("body %v", b)
	}
	if len(b) != 4 {
		t.Errorf("unexpected keys: %v", b)
	}
	for _, leak := range []string{"Robinson", "Chef", e.path, "test.db"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Errorf("healthz leaks %q", leak)
		}
	}
	e.st.Close()
	if rec := e.do(t, "GET", "/healthz", nil); rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"ok":false`) {
		t.Errorf("closed db: status %d, body %s", rec.Code, rec.Body.String())
	}
}
