package web

import (
	"net/http"
	"net/url"
	"strconv"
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
	if !strings.Contains(e.get(t, ck, "/jeu/jouer.html"), `<a id="`+strconv.Itoa(c.Actions["installer_son_campement"].RetroID)+`" href="#">`) {
		t.Error("camp install not offered on the start cell")
	}
	if body := e.get(t, ck, "/jeu/aptitudes.html"); !strings.Contains(body, ">Bivouaque<") || strings.Contains(body, "Architecture") {
		t.Error("aptitudes page: Bivouaque missing, or a locked aptitude listed")
	}
	s := e.state(t)
	tr, _ := game.TerrainAt(c, s.Pos)
	if !c.Islands[s.Pos.Island].Start || tr.ID != "plage" || !tr.CampAllowed {
		t.Fatalf("start cell %+v is %q (camp_allowed=%v)", s.Pos, tr.ID, tr.CampAllowed)
	}

	act := func(slug string, dir ...string) ajaxResp {
		t.Helper()
		r := e.act(t, ck, slug, dir...)
		if r.Err() || len(r.Blocks) != 18 {
			t.Fatalf("%s %v refused: %q", slug, dir, r.Text())
		}
		return r
	}

	f := act("installer_son_campement")
	if s := e.state(t); s.Camp == nil || s.Inventory[game.NapItem] != 0 {
		t.Fatalf("after camp: camp %v, hamac %d (it is built from campement.html)", s.Camp, s.Inventory[game.NapItem])
	}
	if !strings.Contains(f.Text(), "campement") {
		t.Errorf("camp messages %q", f.Text())
	}
	if rec := e.ajaxGet(t, ck, "/jeu/fabriquer_campement.html?id=405", sameOrigin); rec.Code != http.StatusSeeOther || e.state(t).Inventory[game.NapItem] != 1 {
		t.Fatalf("free hamac: %d, %d", rec.Code, e.state(t).Inventory[game.NapItem])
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
		act("se_deplacer", d)
	}
	for i := 0; e.state(t).Inventory["fruits_et_legumes"] < 50; i++ {
		if i > 100 {
			t.Fatal("too many gathers")
		}
		rest(c.Actions[gather].Energy)
		f := act(gather)
		if !strings.Contains(f.Text(), "unités de fruits et légumes") && !strings.Contains(f.Text(), "1 fruits et légumes") {
			t.Fatalf("gather message %q", f.Text())
		}
	}
	if paris := e.clock.In(time.FixedZone("CET", 3600)); paris.Day() != fixedNow.Day() {
		t.Fatalf("clock crossed midnight (%v): spoilage would skew the test", paris)
	}

	lf, _ := decodeFlash(e.postTo(t, ck, "/jeu/niveau_suivant.html", "/jeu/objectifs.html", url.Values{}).Value)
	if lf.Error {
		t.Fatalf("level up refused: %v", lf.Messages)
	}
	if s := e.state(t); s.Level != 2 || s.AptitudePoints != game.AptitudePointsPerLevel {
		t.Errorf("level %d, points %d", s.Level, s.AptitudePoints)
	}

	// level 1 of the retro (data level 2): the objectives are met end to end, the abri and the water collector
	// being built from campement.html (fabriquer_campement.html), then the level is passed from objectifs.html
	e.setState(t, func(s *game.State) {
		s.Inventory["bois"], s.Inventory["feuille"], s.Inventory["pierre"] = 70, 110, 70
		s.GatheredLevel, s.Gathered = s.Level, map[string]int{"bois": 50, "feuille": 50, "pierre": 50} // gathered during the level
	})
	for _, id := range []string{"73", "75"} {
		if rec := e.ajaxGet(t, ck, "/jeu/fabriquer_campement.html?id="+id, sameOrigin); rec.Code != http.StatusSeeOther {
			t.Fatalf("build %s: %d", id, rec.Code)
		}
	}
	if s := e.state(t); s.Inventory["abri_de_fortune"] != 1 || s.Inventory["recuperateur_d_eau"] != 1 || s.Inventory["bois"] != 50 || s.Inventory["feuille"] != 50 || s.Inventory["pierre"] != 55 {
		t.Fatalf("after the builds: %v", s.Inventory)
	}
	if !strings.Contains(e.get(t, ck, "/jeu/objectifs.html"), `action="/jeu/niveau_suivant.html"`) {
		t.Fatal("level 1 objectives met but no level-up button")
	}
	lf, _ = decodeFlash(e.postTo(t, ck, "/jeu/niveau_suivant.html", "/jeu/objectifs.html", url.Values{}).Value)
	if lf.Error || e.state(t).Level != 3 {
		t.Errorf("level-up to 3 refused: %v (level %d)", lf.Messages, e.state(t).Level)
	}
}
