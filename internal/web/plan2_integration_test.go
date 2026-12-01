package web

import (
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
)

// scriptRNG returns the queued values, then 0.999 (no probability triggers) and 0.
// Queued Intn values are clamped to n-1.
type scriptRNG struct {
	floats []float64
	ints   []int
}

func (r *scriptRNG) Float64() float64 {
	if len(r.floats) == 0 {
		return 0.999
	}
	v := r.floats[0]
	r.floats = r.floats[1:]
	return v
}

func (r *scriptRNG) Intn(n int) int {
	if len(r.ints) == 0 {
		return 0
	}
	v := r.ints[0]
	r.ints = r.ints[1:]
	return min(v, n-1)
}

// findCell returns the first cell, in island then reading order, whose terrain satisfies ok.
func findCell(c *content.Content, ok func(island string, t content.Terrain) bool) (game.Pos, bool) {
	ids := make([]string, 0, len(c.Islands))
	for id := range c.Islands {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		for row := 0; row < 9; row++ {
			for col := 0; col < 9; col++ {
				p := game.Pos{Island: id, Row: row, Col: col}
				if t, found := game.TerrainAt(c, p); found && ok(id, t) {
					return p, true
				}
			}
		}
	}
	return game.Pos{}, false
}

// resultat is the #resultat block of a page.
func resultat(t *testing.T, body string) string {
	t.Helper()
	i := strings.Index(body, `<div id="resultat">`)
	if i < 0 {
		t.Fatal("no #resultat")
	}
	return body[i:]
}

// TestRealDataPlan2 plays the Plan 2 mechanics over HTTP on the real data/ content:
// tea, hunting, dolphin, collet, then a disease until it expires.
func TestRealDataPlan2(t *testing.T) {
	rng := &scriptRNG{}
	e := newEnvWith(t, "../../assets", "../../data", nil, nil, WithRNG(rng))
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()

	// « Chasser » / « Chasser un animal marin » are only offered where such animals live.
	for id, tr := range c.Terrains {
		for _, a := range tr.Actions {
			if a != "chasser" && a != "chasser_un_animal_marin" {
				continue
			}
			marine := a == "chasser_un_animal_marin"
			if !slices.ContainsFunc(tr.Animals, func(an string) bool { return c.Animals[an].Marine == marine }) {
				t.Errorf("terrain %s offers %s without such animals", id, a)
			}
		}
	}

	e.register(t, "Robinson", "vendredi")
	ck := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	if ck == nil {
		t.Fatal("no session cookie")
	}
	if rec := e.do(t, "GET", "/jeu/jouer.html", nil, ck); rec.Code != http.StatusOK {
		t.Fatalf("first visit: status %d", rec.Code)
	}
	// act runs an action through GET /jeu/action.html (ajax.js); choice holds the island or trap, each with its own
	// a#id (« Voyager vers <Île> », one placing per trap).
	act := func(slug string, choice ...string) ajaxResp {
		t.Helper()
		if len(choice) == 0 {
			r := e.act(t, ck, slug)
			if r.Err() || len(r.Blocks) < 2 {
				t.Fatalf("%s refused: %q", slug, r.Text())
			}
			return r
		}
		st := e.state(t)
		id := 0
		if slug == game.ActionDolphin {
			for _, tr := range game.DolphinTrips(st, c, cfg) {
				if tr.Island == choice[0] {
					id = tr.Action.RetroID
				}
			}
		} else {
			for _, p := range game.TrapPlacements(st, c, c.Actions[slug]) {
				if p.Item == choice[0] {
					id = p.Action.RetroID
				}
			}
		}
		if id == 0 {
			t.Fatalf("%s %s not offered", slug, choice[0])
		}
		r := e.ajaxID(t, ck, strconv.Itoa(id))
		if r.Err() || len(r.Blocks) < 2 {
			t.Fatalf("%s %s refused: %q", slug, choice[0], r.Text())
		}
		return r
	}

	// 1. Sachet de thé (starting gift): +30 % énergie.
	if n := e.state(t).Inventory["sachet_de_the"]; n != cfg.StartTea || n == 0 {
		t.Fatalf("%d sachets de thé at start, want %d", n, cfg.StartTea)
	}
	e.setState(t, func(s *game.State) { s.Vitals[content.Energie] = 50 })
	inv := e.get(t, ck, "/jeu/artefacts.html")
	if !strings.Contains(inv, `href="/jeu/utiliser.html?id=13">utiliser</a>`) || !strings.Contains(inv, `<h2>Artefacts de caractéristiques</h2>`) {
		t.Error("artefacts.html: no « utiliser » for the tea or no characteristic section")
	}
	if rec := e.ajaxGet(t, ck, "/jeu/utiliser.html?id=13", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("utiliser without Sec-Fetch-Site: %d", rec.Code)
	}
	if rec := e.ajaxGet(t, ck, "/jeu/utiliser.html?id=13", sameOrigin); rec.Code != http.StatusSeeOther {
		t.Fatalf("utiliser: %d", rec.Code)
	}
	if s := e.state(t); s.Vitals[content.Energie] != 80 || s.Inventory["sachet_de_the"] != cfg.StartTea-1 {
		t.Fatalf("after the tea: energy %d, sachets %d", s.Vitals[content.Energie], s.Inventory["sachet_de_the"])
	}

	// 2. Hunt a lapin with a forced draw: the fight sheet shows in #resultat.
	hunt, ok := findCell(c, func(_ string, t content.Terrain) bool {
		return slices.Contains(t.Actions, "chasser") && slices.Contains(t.Actions, "poser_un_piege") && slices.Contains(t.Animals, "lapin")
	})
	if !ok {
		t.Fatal("no cell to hunt lapins and set a collet")
	}
	tr, _ := game.TerrainAt(c, hunt)
	var cands []string
	for _, id := range tr.Animals {
		if a := c.Animals[id]; a.Level <= 1 && !a.Marine {
			cands = append(cands, id)
		}
	}
	sort.Strings(cands)
	i := slices.Index(cands, "lapin")
	for _, id := range cands {
		if c.Animals[id].Level != 1 {
			t.Fatalf("candidate %s has level %d: the weights below assume level 1", id, c.Animals[id].Level)
		}
	}
	e.setState(t, func(s *game.State) {
		s.Pos = hunt
		s.Level = 1
		s.Equipped = map[string]string{}
		s.Vitals[content.Energie] = 100
	})
	body := e.get(t, ck, "/jeu/jouer.html")
	if !strings.Contains(body, `<a id="`+strconv.Itoa(c.Actions["chasser"].RetroID)+`" href="#">`) || strings.Contains(body, `<a id="`+strconv.Itoa(c.Actions["chasser_un_animal_marin"].RetroID)+`" href="#">`) {
		t.Error("land hunt not offered alone on a land hunting cell")
	}
	// encounter, then lapin (uniform weights); attack and life drawn at their minimum, the player hits for its full
	// attack first: the answer is 11, ajax.js goes to combat.html (TestHuntGoesToCombatPage)
	rng.floats = []float64{0, (float64(i) + 0.5) / float64(len(cands))}
	rng.ints = []int{0, 0, 1000}
	if res := e.act(t, ck, "chasser").Blocks; len(res) != 1 || strings.TrimSpace(res[0]) != "11" {
		t.Errorf("hunt answer = %q, want 11", res)
	}
	if s := e.state(t); s.Kills["lapin"] != 1 || s.Inventory["viande"] != 5 {
		t.Errorf("after the hunt: kills %v, viande %d", s.Kills, s.Inventory["viande"])
	}

	// 3. Collet: place it, see it, collect it an hour later.
	e.setState(t, func(s *game.State) { s.Inventory["collet"] = 1 })
	if !strings.Contains(e.get(t, ck, "/jeu/jouer.html"), `<a id="`+strconv.Itoa(c.Actions["poser_un_piege"].RetroID)+`" href="#"><img title="" onMouseOver="affiche('','Poser un collet')"`) {
		t.Error("collet not offered as an a#id")
	}
	act("poser_un_piege", "collet")
	if !strings.Contains(e.get(t, ck, "/jeu/jouer.html"), "Piège posé ici : Collet (10 relève(s), prochaine relève à") {
		t.Error("placed collet not described on jouer.html")
	}
	if !strings.Contains(e.get(t, ck, "/jeu/carte.html"), `alt="Collet"`) {
		t.Error("placed collet not on the big map")
	}
	e.clock = e.clock.Add(time.Hour)
	f := act("relever_un_piege")
	if s := e.state(t); s.Inventory["viande"] <= 5 || len(s.Traps) != 1 || s.Traps[0].Uses != 9 {
		t.Errorf("after the collection: viande %d, traps %+v (%v)", s.Inventory["viande"], s.Traps, f.Text())
	}

	// 4. Dolphin from the start island's crique to another known island, paid in poissons.
	start := e.state(t).Start
	crique, ok := findCell(c, func(island string, t content.Terrain) bool {
		return island == start.Island && t.ID == game.CriqueTerrain
	})
	if !ok {
		t.Fatal("no crique sauvage on the start island")
	}
	e.setState(t, func(s *game.State) {
		s.Pos = crique
		s.Inventory[game.FishResource] = cfg.Travel.Fish + 10
		s.Vitals[content.Energie] = 100
	})
	body = e.get(t, ck, "/jeu/jouer.html")
	var dest string
	for _, id := range cfg.Travel.KnownIslands {
		if id != start.Island && strings.Contains(body, fmt.Sprintf("Voyager vers %s (-%d poissons)", c.Islands[id].Name, cfg.Travel.Fish)) {
			dest = id
			break
		}
	}
	if dest == "" {
		t.Fatal("no dolphin to a known island on the crique")
	}
	act(game.ActionDolphin, dest)
	if s := e.state(t); s.Pos.Island != dest || s.Inventory[game.FishResource] != 10 || !slices.Contains(s.Islands, dest) {
		t.Fatalf("after the dolphin: %+v, poissons %d, islands %v", s.Pos, s.Inventory[game.FishResource], s.Islands)
	}
	if body := e.get(t, ck, "/jeu/jouer.html"); !strings.Contains(body, `<span id="info-joueur-nom-ile">`+c.Islands[dest].Name+`</span>`) {
		t.Errorf("jouer.html does not show the island %s", c.Islands[dest].Name)
	}

	// 5. A risky action with a forced draw: the disease shows in #maladie, then expires.
	risky, ok := findCell(c, func(_ string, t content.Terrain) bool {
		return slices.ContainsFunc(t.Actions, func(a string) bool { return c.Actions[a].Disease > 0 && c.Actions[a].Kind == "gather" })
	})
	if !ok {
		t.Fatal("no risky gathering cell")
	}
	rt, _ := game.TerrainAt(c, risky)
	var riskyAct string
	for _, a := range rt.Actions {
		if c.Actions[a].Disease > 0 && c.Actions[a].Kind == "gather" {
			riskyAct = a
			break
		}
	}
	e.setState(t, func(s *game.State) {
		s.Pos = risky
		s.Vitals[content.Energie] = 100
		s.Vitals[content.Sante] = 90 // some risky actions are safe at full health (forum:46409.6)
		if r := c.Actions[riskyAct].Requires; r != "" {
			s.Inventory[r] = 1
		}
	})
	// the disease roll (0 < risk) and the severity (0: severity 1); Intn picks the quantity and the first disease
	rng.floats = []float64{0, 0}
	rng.ints = nil
	f = act(riskyAct)
	s := e.state(t)
	if s.Disease == nil {
		t.Fatalf("no disease after %s (%v)", riskyAct, f.Text())
	}
	dis := c.Diseases[s.Disease.ID]
	if !strings.Contains(plain(f.Blocks[8]), "Vous êtes malade : "+dis.Name) {
		t.Errorf("disease %s not shown in block 8 (#maladie): %q", dis.Name, f.Blocks[8])
	}
	if !strings.Contains(e.get(t, ck, "/jeu/jouer.html"), "Vous êtes malade : "+dis.Name) {
		t.Error("disease not shown on a later visit")
	}
	for !e.clock.After(s.Disease.Until) {
		e.clock = e.clock.Add(time.Hour)
		body = e.get(t, ck, "/jeu/jouer.html")
	}
	if s := e.state(t); s.Disease != nil {
		t.Errorf("disease still active at %v: %+v", e.clock, s.Disease)
	}
	if strings.Contains(body, "Vous êtes malade") {
		t.Error("expired disease still shown")
	}
}
