package web

import (
	"database/sql"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func (e *testEnv) admin(t *testing.T) *http.Cookie {
	t.Helper()
	if err := e.st.EnsureAdmin("Chef", "motdepasse"); err != nil {
		t.Fatal(err)
	}
	c := sessionCookie(e.login(t, "Chef", "motdepasse", false))
	if c == nil {
		t.Fatal("no admin session")
	}
	return c
}

func TestAdminForbiddenForPlayers(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	rec := e.do(t, "GET", "/admin/", nil, c)
	if rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "réservé") {
		t.Errorf("GET: status %d, body %q", rec.Code, rec.Body.String())
	}
	form := url.Values{"_csrf": {e.csrf(t, c)}}
	if rec := e.do(t, "POST", "/admin/invitation", form, c); rec.Code != http.StatusForbidden {
		t.Errorf("POST: status %d", rec.Code)
	}
	if invs, _ := e.st.ListInvites(); len(invs) != 1 {
		t.Errorf("%d invites, want only the registration one", len(invs))
	}
	if strings.Contains(e.get(t, c, "/jeu/jouer.html"), "/admin/") {
		t.Error("admin link shown to a player")
	}
	if rec := e.do(t, "GET", "/admin/", nil); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/public/accueil.html" {
		t.Errorf("anonymous: status %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := e.do(t, "POST", "/admin/invitation", url.Values{}); rec.Code != http.StatusFound {
		t.Errorf("anonymous POST: status %d", rec.Code)
	}
}

func TestAdminCreatesInvite(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.player(t)
	c := e.admin(t)
	if !strings.Contains(e.get(t, c, "/jeu/jouer.html"), `href="/admin/"`) {
		t.Error("admin link missing from the menu")
	}
	body := e.get(t, c, "/admin/")
	for _, want := range []string{"Créer une invitation", `action="/admin/invitation"`, "utilisée par Robinson", "Niveau"} {
		if !strings.Contains(body, want) {
			t.Errorf("admin page lacks %q", want)
		}
	}
	csrf := regexp.MustCompile(`name="_csrf" value="([^"]+)"`).FindStringSubmatch(body)
	if csrf == nil {
		t.Fatal("no csrf field")
	}
	if rec := e.do(t, "POST", "/admin/invitation", url.Values{"_csrf": {"bad"}}, c); rec.Code != http.StatusForbidden {
		t.Errorf("bad csrf: status %d", rec.Code)
	}
	rec := e.do(t, "POST", "/admin/invitation", url.Values{"_csrf": {csrf[1]}}, c)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/" {
		t.Fatalf("POST: status %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
	f := flashCookie(rec)
	if f == nil {
		t.Fatal("no flash")
	}
	invs, err := e.st.ListInvites()
	if err != nil || len(invs) != 2 {
		t.Fatalf("invites %v, %v", invs, err)
	}
	adminUID, _ := e.st.Authenticate("Chef", "motdepasse")
	if invs[0].CreatedBy != adminUID || invs[0].UsedBy != 0 {
		t.Errorf("new invite %+v", invs[0])
	}
	body = e.get(t, c, "/admin/", f)
	if strings.Count(body, invs[0].Code) < 2 {
		t.Errorf("code %s not shown in flash and list", invs[0].Code)
	}
	if !strings.Contains(body, "libre") {
		t.Error("free invite not labelled")
	}
}

func TestAdminSurvivesCorruptPlayerState(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.player(t)
	uid, _ := e.st.Authenticate("Robinson", "vendredi")
	db, err := sql.Open("sqlite", e.path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE players SET state_json = '{garbage' WHERE user_id = ?`, uid); err != nil {
		t.Fatal(err)
	}
	c := e.admin(t)
	body := e.get(t, c, "/admin/")
	if !strings.Contains(body, "Robinson") || !strings.Contains(body, "état illisible") {
		t.Error("corrupt player not shown as unreadable")
	}
}
