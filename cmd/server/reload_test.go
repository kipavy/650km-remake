package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

const extraResource = "- {id: caillou_test, name: Caillou de test, image: caillou.png, category: base, source: guess}\n"

type reloadEnv struct {
	dir, cfgPath string
	st           *store.Store
	l            *liveHandler
	uid          int64
	admin        *http.Cookie
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func writeConfig(t *testing.T, e *reloadEnv, listen string) {
	t.Helper()
	assets, _ := filepath.Abs("../../assets")
	cfg := "listen: \"" + listen + "\"\ndb: \"" + filepath.Join(e.dir, "test.db") + "\"\nassets: \"" + assets + "\"\ndata: \"" +
		filepath.Join(e.dir, "data") + "\"\nadmin:\n  login: \"Chef\"\n  password: \"motdepasse\"\n"
	if err := os.WriteFile(e.cfgPath, []byte(cfg), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (e *reloadEnv) editData(t *testing.T, file string, fn func(string) string) {
	t.Helper()
	p := filepath.Join(e.dir, "data", file)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(fn(string(b))), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newReloadEnv(t *testing.T) *reloadEnv {
	t.Helper()
	e := &reloadEnv{dir: t.TempDir()}
	e.cfgPath = filepath.Join(e.dir, "config.yaml")
	copyDir(t, "../../internal/content/testdata/mini", filepath.Join(e.dir, "data"))
	e.editData(t, "resources.yaml", func(s string) string { return s + extraResource })
	writeConfig(t, e, ":8650")
	cfg, err := config.Load(e.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	c, err := content.Load(cfg.Data)
	if err != nil {
		t.Fatal(err)
	}
	if e.st, err = store.Open(cfg.DB); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.st.Close() })
	if err := e.st.EnsureAdmin(cfg.AdminLogin, cfg.AdminPassword); err != nil {
		t.Fatal(err)
	}
	code, _ := e.st.CreateInvite(0)
	if e.uid, err = e.st.Register("Robinson", "vendredi", code, ""); err != nil {
		t.Fatal(err)
	}
	island, row, col, _ := c.StartPos()
	st := game.NewState(c, cfg, game.Pos{Island: island, Row: row, Col: col}, time.Now())
	st.Inventory["bois"], st.Inventory["caillou_test"] = 3, 1
	if err := e.st.CreatePlayer(e.uid, st); err != nil {
		t.Fatal(err)
	}
	if e.l, err = newLiveHandler(e.cfgPath, cfg, c, e.st, time.Now); err != nil {
		t.Fatal(err)
	}
	rec := e.do(t, "POST", "/j_security_check", url.Values{"j_username": {"Chef"}, "j_password": {"motdepasse"}})
	for _, k := range rec.Result().Cookies() {
		if k.Name == "JSESSIONID" && k.Value != "" {
			e.admin = k
		}
	}
	if e.admin == nil {
		t.Fatal("no admin session")
	}
	return e
}

func (e *reloadEnv) do(t *testing.T, method, target string, form url.Values, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	e.l.ServeHTTP(rec, req)
	return rec
}

func (e *reloadEnv) playerPage(t *testing.T) string {
	t.Helper()
	rec := e.do(t, "GET", "/admin/joueur?id="+strconv.FormatInt(e.uid, 10), nil, e.admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("player page: status %d", rec.Code)
	}
	return rec.Body.String()
}

func renameBois(s string) string {
	return strings.Replace(s, "name: Bois,", "name: Bois flotté,", 1)
}

func TestReloadSwapsOnSuccess(t *testing.T) {
	e := newReloadEnv(t)
	if body := e.playerPage(t); !strings.Contains(body, "<td>Bois</td>") {
		t.Fatal("initial name missing")
	}
	data0 := e.l.Info().Data
	e.editData(t, "resources.yaml", renameBois)
	if err := e.l.Reload(); err != nil {
		t.Fatal(err)
	}
	if body := e.playerPage(t); !strings.Contains(body, "Bois flotté") {
		t.Error("new name not served after the reload")
	}
	if info := e.l.Info(); info.Data == data0 || !info.CanRevert || info.LastError != "" {
		t.Errorf("info %+v", info)
	}
}

func TestReloadKeepsOldOnInvalidContent(t *testing.T) {
	for name, edit := range map[string]func(string) string{
		"yaml":          func(s string) string { return renameBois(s) + "- {id: [\n" },
		"unknown field": func(s string) string { return renameBois(s) + "- {id: pierre_x, name: X, prix: 3, source: guess}\n" },
		"validate":      func(s string) string { return renameBois(s) + "- {id: bois, name: Doublon, source: guess}\n" },
	} {
		t.Run(name, func(t *testing.T) {
			e := newReloadEnv(t)
			e.editData(t, "resources.yaml", edit)
			err := e.l.Reload()
			if err == nil {
				t.Fatal("invalid content accepted")
			}
			if !strings.Contains(e.l.Info().LastError, "resources.yaml") {
				t.Errorf("error does not name the file: %v", err)
			}
			if body := e.playerPage(t); strings.Contains(body, "Bois flotté") || !strings.Contains(body, "<td>Bois</td>") {
				t.Error("the old version is no longer served")
			}
		})
	}
}

func TestReloadRefusesOrphanIDs(t *testing.T) {
	e := newReloadEnv(t)
	e.editData(t, "resources.yaml", func(s string) string { return strings.Replace(s, extraResource, "", 1) })
	err := e.l.Reload()
	if err == nil || !strings.Contains(err.Error(), `"caillou_test"`) || !strings.Contains(err.Error(), "1 joueur") {
		t.Fatalf("err %v", err)
	}
	if !strings.Contains(e.playerPage(t), "Caillou de test") {
		t.Error("old content not served")
	}
}

var csrfField = regexp.MustCompile(`name="_csrf" value="([0-9a-f]{64})"`)

func TestReloadKeepsSessionsAndCSRF(t *testing.T) {
	e := newReloadEnv(t)
	m := csrfField.FindStringSubmatch(e.do(t, "GET", "/admin/", nil, e.admin).Body.String())
	if m == nil {
		t.Fatal("no csrf")
	}
	e.editData(t, "resources.yaml", renameBois)
	if err := e.l.Reload(); err != nil {
		t.Fatal(err)
	}
	rec := e.do(t, "POST", "/admin/invitation", url.Values{"_csrf": {m[1]}}, e.admin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/" {
		t.Fatalf("status %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
	invs, _ := e.st.ListInvites()
	if len(invs) != 2 {
		t.Errorf("form issued before the reload refused: %d invites", len(invs))
	}
}

func TestReloadNonReloadableKeys(t *testing.T) {
	e := newReloadEnv(t)
	writeConfig(t, e, ":9999")
	if err := e.l.Reload(); err != nil {
		t.Fatal(err)
	}
	if w := e.l.Info().Warnings; len(w) != 1 || w[0] != "listen" {
		t.Errorf("warnings %v", w)
	}
	if got := e.l.cur.Load().cfg.Listen; got != ":8650" {
		t.Errorf("listen %q, want the old value", got)
	}
}

func TestReloadRevert(t *testing.T) {
	e := newReloadEnv(t)
	if err := e.l.Revert(); err == nil {
		t.Error("revert without a previous version")
	}
	e.editData(t, "resources.yaml", renameBois)
	if err := e.l.Reload(); err != nil {
		t.Fatal(err)
	}
	if err := e.l.Revert(); err != nil {
		t.Fatal(err)
	}
	if body := e.playerPage(t); strings.Contains(body, "Bois flotté") {
		t.Error("revert kept the new content")
	}
}

func TestReloadConcurrentRequests(t *testing.T) {
	e := newReloadEnv(t)
	var wg sync.WaitGroup
	errs := make(chan string, 400)
	start := make(chan struct{})
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			target := "/healthz"
			if i%2 == 0 {
				target = "/public/accueil.html"
			}
			req := httptest.NewRequest("GET", target, nil)
			rec := httptest.NewRecorder()
			e.l.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				errs <- target + ": " + strconv.Itoa(rec.Code)
			}
		}(i)
	}
	close(start)
	for i := 0; i < 20; i++ {
		if err := e.l.Reload(); err != nil {
			t.Fatal(err)
		}
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}

func TestReloadRevertRefusesOrphanIDs(t *testing.T) {
	e := newReloadEnv(t)
	e.editData(t, "resources.yaml", func(s string) string {
		return renameBois(s) + "- {id: galet_neuf, name: Galet neuf, image: galet.png, category: base, source: guess}\n"
	})
	if err := e.l.Reload(); err != nil {
		t.Fatal(err)
	}
	if err := e.st.WithPlayer(e.uid, func(st *game.State) error { st.Inventory["galet_neuf"] = 2; return nil }); err != nil {
		t.Fatal(err)
	}
	err := e.l.Revert()
	if err == nil || !strings.Contains(err.Error(), `"galet_neuf"`) {
		t.Fatalf("revert with an orphan id: %v", err)
	}
	if !strings.Contains(e.playerPage(t), "Bois flotté") {
		t.Error("the refused revert changed the version in service")
	}
}
