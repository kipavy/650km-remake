package web

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"

	"km650/internal/content"
	"km650/internal/game"
)

// addCriques puts a crique on the test island (B2) and adds Mokona with its crique at C3.
func addCriques(c *content.Content) {
	c.Terrains[game.CriqueTerrain] = content.Terrain{ID: game.CriqueTerrain, Name: "Crique sauvage", Source: "wiki"}
	home := c.Islands["test"]
	mk := home
	mk.ID, mk.Name, mk.Start = "mokona", "Mokona", false
	mk.Special = map[string]string{"C3": game.CriqueTerrain}
	c.Islands["mokona"] = mk
	home.Special = map[string]string{"B2": game.CriqueTerrain, "D4": "lagon"}
	c.Islands["test"] = home
}

// TestDolphinFromTheCrique: the trip is an a#id of #actions-environnement, clicked through ajax.js (action.html?id=).
func TestDolphinFromTheCrique(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addCriques, WithRNG(maxRNG{}))
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "test", Row: 1, Col: 1}
		s.Inventory[game.FishResource] = 299
	})
	body := e.get(t, c, "/jeu/jouer.html")
	want := `<a id="144" href="#"><img title="" onMouseOver="affiche('','Voyager vers Mokona (-300 poissons)')" onMouseOut="affiche('cache')" src="/wiki-img/88511186.gif" width="60" height="60" alt="Voyager vers Mokona (-300 poissons)" />`
	if !strings.Contains(body, want) {
		t.Fatalf("trip to Mokona missing:\n%s", body)
	}
	if strings.Contains(body, "<select") || strings.Contains(body, "action_choix") {
		t.Error("jouer.html still has the choice form")
	}
	// too few poissons: refused, nothing changes (guess: the retro text was never seen)
	r := e.ajaxID(t, c, "144")
	if !r.Err() || !strings.Contains(html.UnescapeString(r.Text()), "Il vous faut 300 poissons pour le dauphin.") {
		t.Errorf("trip with 299 poissons: %q", r.Text())
	}
	if s := e.state(t); s.Pos.Island != "test" || s.Inventory[game.FishResource] != 299 {
		t.Fatalf("refused trip changed the state: %+v, poissons %d", s.Pos, s.Inventory[game.FishResource])
	}
	e.setState(t, func(s *game.State) { s.Inventory[game.FishResource] = 310 })
	r = e.ajaxID(t, c, "144")
	if r.Err() {
		t.Fatalf("trip refused: %q", r.Text())
	}
	s := e.state(t)
	if s.Pos != (game.Pos{Island: "mokona", Row: 2, Col: 2}) || s.Inventory[game.FishResource] != 10 {
		t.Errorf("after the trip: %+v, poissons %d", s.Pos, s.Inventory[game.FishResource])
	}
	if last := r.Blocks[len(r.Blocks)-1]; !strings.Contains(last, "Mokona") {
		t.Errorf("island block %q", last)
	}
}

// TestShaolanRepereDesDauphins renders jouer.html on Shaolan I9 with the real data, as the retro capture (joueur
// autonome, 2026-12-01, a level-3 player without poissons who never left Shaolan): the four actions of the cove, then
// one trip per island, Namoha included, every link sorted by name.
func TestShaolanRepereDesDauphins(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "shaolan", Row: 8, Col: 8}
		s.Level = 3
		delete(s.Inventory, game.FishResource)
	})
	body := e.get(t, c, "/jeu/jouer.html")
	env := body[strings.Index(body, `<div id="actions-environnement">`):strings.Index(body, `<div id="actions-objet">`)]
	links := regexp.MustCompile(`<a id="(\d+)" href="#"><img [^>]*alt="([^"]*)"`).FindAllStringSubmatch(env, -1)
	var got []string
	for _, m := range links {
		got = append(got, m[1]+" "+html.UnescapeString(m[2]))
	}
	want := []string{"63 Boire de l'eau salée", "5 Ramasser des coquillages", "9 Ramasser des galets", "12 Se baigner",
		"143 Voyager vers Inaho (-300 poissons)", "146 Voyager vers Karaho (-300 poissons)", "145 Voyager vers Melanah (-300 poissons)",
		"144 Voyager vers Mokona (-300 poissons)", "161 Voyager vers Namoha (-300 poissons)"}
	if !slices.Equal(got, want) {
		t.Errorf("#actions-environnement:\n got %q\nwant %q", got, want)
	}
	if !strings.Contains(body, "Repère des dauphins") {
		t.Error("terrain name missing")
	}
	// Namoha is listed but closed without its quest (guess: the retro refusal was never seen)
	e.setState(t, func(s *game.State) { s.Inventory[game.FishResource] = 400 })
	r := e.ajaxID(t, c, "161")
	if !r.Err() || !strings.Contains(html.UnescapeString(r.Text()), "Le dauphin ne peut pas vous emmener sur cette île.") {
		t.Errorf("trip to Namoha: %q", r.Text())
	}
	if s := e.state(t); s.Pos.Island != "shaolan" || s.Inventory[game.FishResource] != 400 {
		t.Errorf("refused trip changed the state: %+v", s.Pos)
	}
	// Inaho is known: the trip goes
	if r := e.ajaxID(t, c, "143"); r.Err() {
		t.Fatalf("trip to Inaho refused: %q", r.Text())
	}
	if s := e.state(t); s.Pos.Island != "inaho" || s.Inventory[game.FishResource] != 100 {
		t.Errorf("after the trip: %+v, poissons %d", s.Pos, s.Inventory[game.FishResource])
	}
}
