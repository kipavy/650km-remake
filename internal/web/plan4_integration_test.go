package web

import (
	"html"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

// decSunday is Sunday 2026-12-20, 15:00 in Paris: the ruins are open and so is the Nowel season.
var decSunday = time.Date(2026, 12, 20, 14, 0, 0, 0, time.UTC)

// terrainPos is the first cell of terrain on island in the real data.
func terrainPos(t *testing.T, c *content.Content, island, terrain string) game.Pos {
	t.Helper()
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if id, ok := c.CellTerrain(island, row, col); ok && id == terrain {
				return game.Pos{Island: island, Row: row, Col: col}
			}
		}
	}
	t.Fatalf("no %s on %s", terrain, island)
	return game.Pos{}
}

const reload = "\n1\n###RAWR###\ntrue\n"

// TestRealDataWorld plays the living world on the real data, a Sunday of December, through HTTP (AJAX ###RAWR###):
// the ruins of Shaolan (entry, one room, exit), the stèle, a trade with Haka, the flight to Nowel.
func TestRealDataWorld(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	e.clock = decSunday
	srv := e.h.(*server)
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = terrainPos(t, srv.content, "shaolan", game.RuinTerrain)
		s.Vitals["energie"], s.Vitals["sante"] = 100, 100
	})

	// Ruins of Shaolan: entry (the page reloads in ruin mode).
	if r := e.ajaxID(t, c, "3998"); r.Raw != reload || e.state(t).Ruin == nil {
		t.Fatalf("entry: %q", r.Raw)
	}
	page := e.get(t, c, "/jeu/jouer.html")
	for _, want := range []string{`id="deplacement-fleche-ruine"`, `src="/javascript/ruines.js?v=1"`, `id="manger-ruine"`, `id="d37"`} {
		if !strings.Contains(page, want) {
			t.Errorf("ruin mode: no %s", want)
		}
	}
	// One room: move (arrows NO/N/NE = G/C/D) until a cell has a room action (one per cell and per game).
	arrow := map[string]string{"G": "36", "C": "37", "D": "38"}
	var room content.Action
	for i := 0; i < 20 && room.ID == ""; i++ {
		st := e.state(t)
		for _, a := range game.Available(st, srv.content, srv.cfg, e.clock) {
			if a.Kind == "ruin_room" {
				room = a
				break
			}
		}
		if room.ID != "" {
			break
		}
		exits := game.RuinExitsOpen(srv.content, srv.cfg, st.Ruin)
		if len(exits) == 0 {
			t.Fatalf("dead end at %s", st.Ruin.Cell)
		}
		if r := e.ajaxID(t, c, arrow[exits[0]]); r.Raw != reload {
			t.Fatalf("move: %q", r.Raw)
		}
	}
	if room.ID == "" {
		t.Fatalf("no room action reached")
	}
	r := e.ajaxID(t, c, itoa(room.RetroID))
	if r.Err() {
		t.Fatalf("room %s: %s", room.ID, r.Text())
	}
	if st := e.state(t); st.Ruin != nil && !st.Ruin.Done[st.Ruin.Cell] {
		t.Errorf("room %s not marked done", room.ID)
	}
	if st := e.state(t); st.Ruin != nil {
		if r := e.ajaxID(t, c, "3999"); r.Raw != reload || e.state(t).Ruin != nil {
			t.Fatalf("exit: %q", r.Raw)
		}
	}
	if st := e.state(t); st.InComa {
		e.setState(t, func(s *game.State) { s.InComa, s.ComaUntil = false, time.Time{} }) // an unlucky room
	}

	// The stèle des aventuriers (gratter_ticket.html, same protection as the actions).
	apBefore := e.state(t).AP
	resp := e.scratch(t, c, "grattageAventure", sameOrigin)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("stèle: %d", resp.StatusCode)
	}
	if st := e.state(t); st.DailyDone["ticket:grattageAventure"] != "2026-12-20" || st.AP < apBefore {
		t.Errorf("stèle: AP %d -> %d, %v", apBefore, st.AP, st.DailyDone)
	}
	if !strings.Contains(e.get(t, c, "/jeu/extras.html"), `<p class="caution">0</p>`) {
		t.Error("the stèle is still offered")
	}

	// Haka: the first offer of the week's stock.
	w := game.WorldAt(srv.content, srv.cfg, e.clock)
	offer, ok := srv.content.Haka.Offer(w.HakaStock[0])
	if !ok {
		t.Fatalf("stock %v", w.HakaStock)
	}
	e.setState(t, func(s *game.State) {
		s.Pos = terrainPos(t, srv.content, "shaolan", content.HakaTerrain)
		s.AP = offer.Price
	})
	r = e.ajaxID(t, c, itoa(offer.RetroID))
	if r.Err() || len(r.Blocks) != 18 || !strings.Contains(html.UnescapeString(r.Text()), "Vous récupérez") {
		t.Fatalf("Haka: %d blocks, %q", len(r.Blocks), r.Text())
	}
	if st := e.state(t); st.AP != 0 || st.Inventory[offer.Item] < offer.Qty {
		t.Errorf("Haka: AP %d, %s %d", st.AP, offer.Item, st.Inventory[offer.Item])
	}

	// Nowel: the flight from the crique sauvage, free (wiki).
	crique := terrainPos(t, srv.content, "shaolan", game.CriqueTerrain)
	e.setState(t, func(s *game.State) { s.Pos = crique; s.Vitals["energie"] = 0 })
	flight := srv.content.Nowel.Flight
	r = e.ajaxID(t, c, itoa(flight.RetroID))
	if r.Err() {
		t.Fatalf("flight: %s", r.Text())
	}
	if st := e.state(t); st.Pos.Island != srv.content.Nowel.Island || st.NowelFrom == nil || *st.NowelFrom != crique {
		t.Errorf("after the flight: %+v from %v", st.Pos, st.NowelFrom)
	}
	if !strings.Contains(html.UnescapeString(e.get(t, c, "/jeu/jouer.html")), srv.content.Nowel.Return.Name) {
		t.Error("no way back on the crique of Nowel")
	}
}

// retroPlayers reads, at test time, the names of the players of the rabbit shooting ranking in the retro captures
// (extras.html), so that they are never written in the repository.
func retroPlayers(t *testing.T) []string {
	t.Helper()
	files, _ := filepath.Glob("../../sources/retro/*/pages/jeu/extras.html")
	if len(files) == 0 {
		t.Skip("capture absent")
	}
	seen := map[string]bool{}
	var out []string
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		page := decodeLatin9(string(b))
		ul := regexp.MustCompile(`(?s)<ul id="joueurs">(.*?)</ul>`).FindStringSubmatch(page)
		if ul == nil {
			continue
		}
		for _, m := range regexp.MustCompile(`<li>\s*([^<]+?)\s*<b>`).FindAllStringSubmatch(ul[1], -1) {
			if n := strings.TrimSpace(m[1]); n != "" && !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	if len(out) == 0 {
		t.Fatal("no player of the ranking found: the pattern of this test is out of date")
	}
	return out
}

// TestWorldNoForbiddenContent: no page of plan 4 shows Patreon, the Wednesday ruins of the partner island, the
// patrons, the rabbit shooting and its ranking, nor a player of the retro. The Lapin de Nowel is an animal of the
// game: « lapin » alone is allowed.
func TestWorldNoForbiddenContent(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	e.clock = decSunday
	srv := e.h.(*server)
	c := e.player(t)
	pages := map[string]string{}
	grab := func(name, path string) { pages[name] = e.get(t, c, path) }
	grab("extras", "/jeu/extras.html")
	grab("devotions", "/jeu/devotions.html")
	grab("objets_quete", "/jeu/objets_quete.html")
	e.setState(t, func(s *game.State) { s.Pos = terrainPos(t, srv.content, "shaolan", content.HakaTerrain) })
	grab("jouer (Haka)", "/jeu/jouer.html")
	e.setState(t, func(s *game.State) {
		s.Pos = terrainPos(t, srv.content, "shaolan", game.RuinTerrain)
		s.Vitals["energie"] = 100
	})
	grab("jouer (ruine)", "/jeu/jouer.html")
	e.ajaxID(t, c, "3998")
	grab("jouer (dans les ruines)", "/jeu/jouer.html")
	e.ajaxID(t, c, "3999")
	e.setState(t, func(s *game.State) { s.Pos = terrainPos(t, srv.content, "shaolan", game.CriqueTerrain) })
	grab("jouer (crique)", "/jeu/jouer.html")
	e.ajaxID(t, c, itoa(srv.content.Nowel.Flight.RetroID))
	grab("jouer (Nowel)", "/jeu/jouer.html")
	tree := srv.content.Nowel.Tree
	row, col, _ := content.ParseCell(tree)
	e.setState(t, func(s *game.State) { s.Pos = game.Pos{Island: srv.content.Nowel.Island, Row: row, Col: col} })
	grab("jouer (Arbre de Nowel)", "/jeu/jouer.html")

	forbidden := regexp.MustCompile(`(?i)patreon|stripe|€|nemopointisland|nemo point|dekronia|discord|mercredi|mécène|fondateur|tir aux lapins|tir_lapin|classement`)
	players := retroPlayers(t)
	for name, body := range pages {
		// the scripts of the original game are served as they are; only the page is checked
		body = regexp.MustCompile(`(?s)<script[^>]*src="[^"]*"[^>]*></script>`).ReplaceAllString(body, "")
		if m := forbidden.FindString(body); m != "" {
			t.Errorf("%s contains %q", name, m)
		}
		for _, p := range players {
			if regexp.MustCompile(`\b` + regexp.QuoteMeta(p) + `\b`).MatchString(body) {
				t.Errorf("%s contains a player of the retro", name) // the name itself is never printed
			}
		}
	}
}
