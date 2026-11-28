package web

import (
	"bytes"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"km650/internal/config"
)

func captureAccessLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := accessLogger
	accessLogger = log.New(&buf, "", 0)
	t.Cleanup(func() { accessLogger = old })
	return &buf
}

func TestAccessLogNoSecrets(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	buf := captureAccessLog(t)
	rec := e.do(t, "POST", "/j_security_check?j_password=dans-la-requete", url.Values{"j_username": {"Robinson"}, "j_password": {"vendredi"}})
	c := sessionCookie(rec)
	if c == nil {
		t.Fatal("no session")
	}
	e.do(t, "GET", "/jeu/jouer.html?t=123&secret=x", nil, c)
	e.do(t, "GET", "/media/7/css/style.css", nil)
	e.do(t, "GET", "/media/absent.css", nil)
	out := buf.String()
	for _, leak := range []string{"vendredi", "j_password", "dans-la-requete", c.Value, "secret", "t=123", "Robinson"} {
		if strings.Contains(out, leak) {
			t.Errorf("access log leaks %q:\n%s", leak, out)
		}
	}
	uid := e.robinsonUID(t)
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("%d lines, want 3 (the static 200 is not logged):\n%s", len(lines), out)
	}
	if !strings.HasPrefix(lines[0], "access: POST /j_security_check 302 ") || !strings.HasSuffix(lines[0], " uid=0") {
		t.Errorf("login line %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "access: GET /jeu/jouer.html 200 ") || !strings.HasSuffix(lines[1], " uid="+itoa(int(uid))) {
		t.Errorf("page line %q", lines[1])
	}
	if !strings.HasPrefix(lines[2], "access: GET /media/absent.css 404 ") {
		t.Errorf("static error line %q", lines[2])
	}
}

func TestAccessLogDisabled(t *testing.T) {
	e := newEnvCfg(t, "../../assets", "../content/testdata/mini", func(c *config.Config) { c.Ops.Log.Access = false })
	buf := captureAccessLog(t)
	e.do(t, "GET", "/public/accueil.html", nil)
	if buf.Len() != 0 {
		t.Errorf("logged with access: false: %s", buf.String())
	}
}

func TestAdminBackupRoute(t *testing.T) {
	dir := t.TempDir()
	e := newEnvCfg(t, "../../assets", "../content/testdata/mini", func(c *config.Config) { c.Ops.Backup.Dir = dir; c.Ops.Backup.Keep = 2 })
	pc := e.player(t)
	c := e.admin(t)
	if rec := e.do(t, "POST", "/admin/sauvegarde", url.Values{"_csrf": {e.csrf(t, pc)}}, pc); rec.Code != http.StatusForbidden {
		t.Errorf("player: status %d", rec.Code)
	}
	expectExpired(t, e.do(t, "POST", "/admin/sauvegarde", url.Values{"_csrf": {"bad"}}, c), "/admin/")
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatal("backup taken without a valid admin request")
	}
	f := e.adminPost(t, c, "/admin/sauvegarde", "/admin/", url.Values{})
	if !strings.Contains(adminFlashText(t, f), "650km-20261121-173256.db") {
		t.Errorf("flash %q", adminFlashText(t, f))
	}
	body := e.get(t, c, "/admin/")
	if !strings.Contains(body, "650km-20261121-173256.db") || strings.Contains(body, dir) {
		t.Error("backup not listed, or the directory path disclosed")
	}
	// a second one in the same second is refused, with an error flash
	f = e.adminPost(t, c, "/admin/sauvegarde", "/admin/", url.Values{})
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Errorf("flash %+v", fl)
	}
	lines, _ := e.st.ListAudit(0, 10)
	if len(lines) != 2 || lines[0].Kind != "backup" || !strings.Contains(lines[1].Detail, `"fichier":"650km-20261121-173256.db"`) {
		t.Errorf("audit %+v", lines)
	}
	// rotation keeps 2
	for i := 0; i < 3; i++ {
		e.clock = e.clock.Add(1e9)
		e.adminPost(t, c, "/admin/sauvegarde", "/admin/", url.Values{})
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 2 {
		t.Errorf("%d files after rotation, want 2", len(entries))
	}
}
