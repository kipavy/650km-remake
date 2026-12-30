package web

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"km650/internal/game"
)

// sunday is 2026-12-06 15:00, Paris: the ruins are open.
var sunday = time.Date(2026, 12, 6, 14, 0, 0, 0, time.UTC)

func ruinEnv(t *testing.T) (*testEnv, *http.Cookie) {
	t.Helper()
	e := newEnvData(t, "../../assets", "../../data")
	e.clock = sunday
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "shaolan", Row: 3, Col: 7} // D8: ruine
		s.Vitals["energie"] = 100
	})
	return e, c
}

func TestJouerRuinMode(t *testing.T) {
	e, c := ruinEnv(t)
	page := e.get(t, c, "/jeu/jouer.html")
	if !strings.Contains(page, `src="/wiki-img/Entrer_dans_les_ruines.gif"`) || strings.Contains(page, "deplacement-fleche-ruine") {
		t.Fatal("outside: no entry, or ruin arrows")
	}
	rec := e.ajaxGet(t, c, "/jeu/action.html?id=176", sameOrigin)
	f := flashCookie(rec)
	if r := parseRawr(rec); r.Raw != "\n1\n###RAWR###\ntrue\n" || f == nil {
		t.Fatalf("entry: %q, flash %v", r.Raw, f)
	}
	page = e.get(t, c, "/jeu/jouer.html", f)
	for _, want := range []string{`id="deplacement-fleche-ruine"`, `id="manger-ruine"`, `id="d37"`, "Vous entrez dans les ruines", "Sortir_des_ruines.gif", "BG_Ruine.jpg"} {
		if !strings.Contains(page, want) {
			t.Errorf("ruin mode: no %s", want)
		}
	}
	// A1 has only the centre exit: d36 and d38 are not links; the island arrows and the mini-map are gone.
	for _, bad := range []string{`id="d36"`, `id="d38"`, `id="d42"`, `id="deplacement-fleche"`, `id="position-actuelle"`} {
		if strings.Contains(page, bad) {
			t.Errorf("ruin mode: %s present", bad)
		}
	}
	// Exit: back to the island page.
	if r := e.ajaxID(t, c, "3999"); r.Raw != "\n1\n###RAWR###\ntrue\n" || e.state(t).Ruin != nil {
		t.Fatalf("exit: %q", r.Raw)
	}
	page = e.get(t, c, "/jeu/jouer.html")
	if strings.Contains(page, "deplacement-fleche-ruine") || !strings.Contains(page, `id="position-actuelle"`) {
		t.Error("after the exit: still in ruin mode")
	}
}

func TestRuinAjaxMove(t *testing.T) {
	e, c := ruinEnv(t)
	e.ajaxID(t, c, "176")
	if r := e.ajaxID(t, c, "37"); r.Err() || e.state(t).Ruin.Cell != "A2" {
		t.Fatalf("centre: %s at %s", r.Text(), e.state(t).Ruin.Cell)
	}
	before := *e.state(t).Ruin
	if r := e.ajaxID(t, c, "37"); !r.Err() || !strings.Contains(r.Text(), "direction") { // A2 has no centre exit
		t.Errorf("missing exit: %q", r.Text())
	}
	if e.state(t).Ruin.Cell != before.Cell {
		t.Error("state changed by a refused move")
	}
	// Room action through its retro id, once.
	st := e.state(t)
	acts := game.Available(st, e.h.(*server).content, e.h.(*server).cfg, e.clock)
	var room string
	for _, a := range acts {
		if a.Kind == "ruin_room" {
			room = itoa(a.RetroID)
			break
		}
	}
	if room == "" {
		t.Fatal("no room action")
	}
	page := e.get(t, c, "/jeu/jouer.html")
	if !strings.Contains(page, `<a id="`+room+`"`) {
		t.Errorf("room action %s not on the page", room)
	}
	e.ajaxID(t, c, room)
	if st := e.state(t); st.Ruin != nil && !st.InComa {
		if r := e.ajaxID(t, c, room); !r.Err() {
			t.Errorf("second room action: %q", r.Text())
		}
	}
	// cross-site -> 403
	if rec := e.ajaxGet(t, c, "/jeu/action.html?id=37", map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != 403 {
		t.Errorf("cross-site: %d", rec.Code)
	}
}

// Temple des devs: the answer of the riddle is only in the source of the page (« rendez-vous à la source »).
func TestTempleRiddleInSource(t *testing.T) {
	e, c := ruinEnv(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "namoha", Row: 4, Col: 2}
		s.Ruin = &game.RuinRun{Island: "namoha", Cell: "D4", Session: "2026-12-06", Seed: 5}
	})
	page := e.get(t, c, "/jeu/jouer.html")
	if !strings.Contains(page, "BG_Temple_des_devs.jpg") || strings.Contains(page, "data-inscription") {
		t.Error("before the reading: no banner, or the answer")
	}
	acts := game.Available(e.state(t), e.h.(*server).content, e.h.(*server).cfg, e.clock)
	for _, a := range acts {
		if a.Name == "Lire l'inscription" {
			e.ajaxID(t, c, strconv.Itoa(a.RetroID))
		}
	}
	if page = e.get(t, c, "/jeu/jouer.html"); !strings.Contains(page, `data-inscription="Pour résoudre l`) {
		t.Error("no answer in the source")
	}
}
