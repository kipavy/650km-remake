package web

import (
	"database/sql"
	"html"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"km650/internal/game"
)

func (e *testEnv) robinsonUID(t *testing.T) int64 {
	t.Helper()
	uid, err := e.st.Authenticate("Robinson", "vendredi")
	if err != nil {
		t.Fatal(err)
	}
	return uid
}

func (e *testEnv) updatedAt(t *testing.T, uid int64) int64 {
	t.Helper()
	db, err := sql.Open("sqlite", e.path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var at int64
	if err := db.QueryRow(`SELECT updated_at FROM players WHERE user_id = ?`, uid).Scan(&at); err != nil {
		t.Fatal(err)
	}
	return at
}

func TestAdminJoueurPage(t *testing.T) {
	e := newEnv(t, "../../assets")
	pc := e.player(t)
	e.setState(t, func(s *game.State) { s.Inventory["bois"] = 4 })
	uid := e.robinsonUID(t)
	c := e.admin(t)
	page := "/admin/joueur?id=" + strconv.FormatInt(uid, 10)
	if rec := e.do(t, "GET", page, nil, pc); rec.Code != http.StatusForbidden {
		t.Errorf("player: status %d", rec.Code)
	}
	if rec := e.do(t, "GET", page, nil); rec.Code != http.StatusFound {
		t.Errorf("anonymous: status %d", rec.Code)
	}
	before := e.updatedAt(t, uid)
	e.clock = e.clock.Add(3 * time.Hour)
	body := html.UnescapeString(e.get(t, c, page))
	for _, want := range []string{"Robinson", "<details", `"Vitals"`, `action="/admin/joueur"`, `name="motif"`, "Bois", "4"} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if after := e.updatedAt(t, uid); after != before {
		t.Errorf("GET wrote the state: updated_at %d -> %d", before, after)
	}
	if rec := e.do(t, "GET", "/admin/joueur?id=999", nil, c); rec.Code != http.StatusNotFound {
		t.Errorf("unknown player: status %d", rec.Code)
	}
	if rec := e.do(t, "GET", "/admin/joueur?id=abc", nil, c); rec.Code != http.StatusNotFound {
		t.Errorf("bad id: status %d", rec.Code)
	}
	if !strings.Contains(e.get(t, c, "/admin/"), `href="/admin/joueur?id=`+strconv.FormatInt(uid, 10)+`"`) {
		t.Error("no link from the player list")
	}
}

func TestAdminJoueurCorruptState(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.player(t)
	uid := e.robinsonUID(t)
	db, _ := sql.Open("sqlite", e.path)
	defer db.Close()
	if _, err := db.Exec(`UPDATE players SET state_json = '{garbage' WHERE user_id = ?`, uid); err != nil {
		t.Fatal(err)
	}
	c := e.admin(t)
	body := e.get(t, c, "/admin/joueur?id="+strconv.FormatInt(uid, 10))
	if !strings.Contains(body, "{garbage") || strings.Contains(body, `name="motif"`) {
		t.Error("corrupt state: raw JSON missing or form shown")
	}
}

func TestAdminJoueurPostAudited(t *testing.T) {
	e := newEnv(t, "../../assets")
	pc := e.player(t)
	e.setState(t, func(s *game.State) { s.Vitals["faim"] = 12 })
	uid := e.robinsonUID(t)
	c := e.admin(t)
	id := strconv.FormatInt(uid, 10)
	back := "/admin/joueur?id=" + id
	// a player cannot post
	if rec := e.do(t, "POST", "/admin/joueur", url.Values{"id": {id}, "motif": {"triche"}, "faim": {"100"}, "_csrf": {e.csrf(t, pc)}}, pc); rec.Code != http.StatusForbidden {
		t.Errorf("player POST: status %d", rec.Code)
	}
	expectExpired(t, e.do(t, "POST", "/admin/joueur", url.Values{"id": {id}, "motif": {"test"}, "faim": {"80"}, "_csrf": {"bad"}}, c), "/admin/")
	// empty motif
	f := e.adminPost(t, c, "/admin/joueur", back, url.Values{"id": {id}, "motif": {""}, "faim": {"80"}})
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Errorf("empty motif accepted: %+v", fl)
	}
	// out of bounds
	f = e.adminPost(t, c, "/admin/joueur", back, url.Values{"id": {id}, "motif": {"test"}, "sante": {"150"}})
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Errorf("sante 150 accepted: %+v", fl)
	}
	if lines, _ := e.st.ListAudit(uid, 10); len(lines) != 0 {
		t.Fatalf("audit after refusals: %+v", lines)
	}
	f = e.adminPost(t, c, "/admin/joueur", back, url.Values{"id": {id}, "motif": {"bug de la faim"}, "faim": {"80"}, "soif": {""}, "objet": {""}, "quantite": {""}})
	if fl, _ := decodeFlash(f.Value); fl.Error {
		t.Fatalf("valid correction refused: %+v", fl)
	}
	if e.state(t).Vitals["faim"] != 80 {
		t.Errorf("faim %d", e.state(t).Vitals["faim"])
	}
	lines, _ := e.st.ListAudit(uid, 10)
	if len(lines) != 1 || lines[0].Kind != "player.correct" || lines[0].AdminLogin != "Chef" {
		t.Fatalf("audit %+v", lines)
	}
	if !strings.Contains(lines[0].Detail, `"motif":"bug de la faim"`) || !strings.Contains(lines[0].Detail, `"diff":{"faim":[12,80]}`) {
		t.Errorf("detail %s", lines[0].Detail)
	}
	body := html.UnescapeString(e.get(t, c, back))
	if !strings.Contains(body, "bug de la faim") {
		t.Error("audit not shown on the player page")
	}
	journal := html.UnescapeString(e.get(t, c, "/admin/journal"))
	if !strings.Contains(journal, "player.correct") || !strings.Contains(journal, "Robinson") {
		t.Error("journal lacks the correction")
	}
	if rec := e.do(t, "GET", "/admin/journal", nil, pc); rec.Code != http.StatusForbidden {
		t.Errorf("journal for a player: status %d", rec.Code)
	}
}

func TestAdminPointsAudited(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.player(t)
	uid := e.robinsonUID(t)
	c := e.admin(t)
	e.adminPost(t, c, "/admin/points", "/admin/", url.Values{"joueur": {strconv.FormatInt(uid, 10)}, "points": {"100"}})
	e.adminPost(t, c, "/admin/points", "/admin/", url.Values{"joueur": {"tous"}, "points": {"5"}})
	lines, _ := e.st.ListAudit(0, 10)
	if len(lines) != 2 || lines[0].Kind != "shop.grant" || lines[1].Kind != "shop.grant" || lines[1].TargetID != uid || lines[0].TargetID != 0 {
		t.Errorf("audit %+v", lines)
	}
}
