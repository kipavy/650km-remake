package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

// pathTo finds, by breadth-first search over land cells, the moves from p to the nearest
// cell offering one of the actions; it returns the directions and the action found.
func pathTo(c *content.Content, p game.Pos, actions ...string) ([]string, string) {
	type node struct {
		pos  game.Pos
		dirs []string
	}
	seen := map[game.Pos]bool{p: true}
	queue := []node{{pos: p}}
	dirs := map[string][2]int{"n": {-1, 0}, "ne": {-1, 1}, "e": {0, 1}, "se": {1, 1}, "s": {1, 0}, "so": {1, -1}, "o": {0, -1}, "no": {-1, -1}}
	order := []string{"n", "ne", "e", "se", "s", "so", "o", "no"}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		t, _ := game.TerrainAt(c, n.pos)
		for _, a := range t.Actions {
			for _, want := range actions {
				if a == want {
					return n.dirs, a
				}
			}
		}
		for _, d := range order {
			next := game.Pos{Island: n.pos.Island, Row: n.pos.Row + dirs[d][0], Col: n.pos.Col + dirs[d][1]}
			if nt, ok := game.TerrainAt(c, next); ok && !nt.Marine && !seen[next] {
				seen[next] = true
				queue = append(queue, node{pos: next, dirs: append(append([]string{}, n.dirs...), d)})
			}
		}
	}
	return nil, ""
}

// TestRealDataLevel1 plays level 1 over HTTP on the real data/ content.
func TestRealDataLevel1(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	e.register(t, "Robinson", "vendredi")
	ck := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	if ck == nil {
		t.Fatal("no session cookie")
	}
	if rec := e.do(t, "GET", "/jeu/jouer.html", nil, ck); rec.Code != http.StatusOK {
		t.Fatalf("first visit: status %d", rec.Code)
	}
	if !strings.Contains(e.get(t, ck, "/jeu/jouer.html"), `value="installer_son_campement"`) {
		t.Error("camp install not offered on the start cell")
	}
	if want := "Nécessite 20 points en Bivouac, 20 points en Chasse, 10 points en Maîtrise de la terre, 10 points en Scout"; !strings.Contains(e.get(t, ck, "/jeu/aptitudes.html"), want) {
		t.Errorf("aptitudes page lacks %q", want)
	}
	s := e.state(t)
	tr, _ := game.TerrainAt(c, s.Pos)
	if !c.Islands[s.Pos.Island].Start || tr.ID != "plage" || !tr.CampAllowed {
		t.Fatalf("start cell %+v is %q (camp_allowed=%v)", s.Pos, tr.ID, tr.CampAllowed)
	}

	tok := e.csrf(t, ck)
	act := func(form url.Values) flash {
		t.Helper()
		form.Set("_csrf", tok)
		f, _ := decodeFlash(e.post(t, ck, form).Value)
		if f.Error {
			t.Fatalf("%v refused: %v", form, f.Messages)
		}
		return f
	}

	f := act(url.Values{"action": {"installer_son_campement"}})
	if s := e.state(t); s.Camp == nil || s.Inventory[game.NapItem] != 1 {
		t.Fatalf("after camp: camp %v, hamac %d", s.Camp, s.Inventory[game.NapItem])
	}
	if !strings.Contains(strings.Join(f.Messages, " "), "Hamac") {
		t.Errorf("camp messages %q", f.Messages)
	}

	moves, gather := pathTo(c, e.state(t).Pos, "ceuillir_des_fruits", "recueillir_des_racines", "recolter_des_champignons")
	if gather == "" {
		t.Fatal("no fruit-gathering cell reachable on the start island")
	}
	// ensure moves and gathers always have energy: regenerate by advancing the injected clock
	rest := func(need int) {
		for e.state(t).Vitals[content.Energie] < need {
			e.clock = e.clock.Add(30 * time.Minute)
			e.do(t, "GET", "/jeu/jouer.html", nil, ck)
		}
	}
	for _, d := range moves {
		rest(c.Actions["se_deplacer"].Energy)
		act(url.Values{"action": {"se_deplacer"}, "dir": {d}})
	}
	for i := 0; e.state(t).Inventory["fruits_et_legumes"] < 50; i++ {
		if i > 100 {
			t.Fatal("too many gathers")
		}
		rest(c.Actions[gather].Energy)
		f := act(url.Values{"action": {gather}})
		if !strings.Contains(f.Messages[0], "x Fruits et légumes") {
			t.Fatalf("gather message %q", f.Messages)
		}
	}
	if paris := e.clock.In(time.FixedZone("CET", 3600)); paris.Day() != fixedNow.Day() {
		t.Fatalf("clock crossed midnight (%v): spoilage would skew the test", paris)
	}

	f, _ = decodeFlash(e.postTo(t, ck, "/jeu/niveau.html", "/jeu/aptitudes.html", url.Values{}).Value)
	if f.Error {
		t.Fatalf("level up refused: %v", f.Messages)
	}
	if s := e.state(t); s.Level != 2 || s.AptitudePoints != game.AptitudePointsPerLevel {
		t.Errorf("level %d, points %d", s.Level, s.AptitudePoints)
	}
}
