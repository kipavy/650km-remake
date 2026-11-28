package web

import (
	"net/url"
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

func TestDolphinFromTheCrique(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addCriques, WithRNG(maxRNG{}))
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "test", Row: 1, Col: 1}
		s.Inventory[game.FishResource] = 200
	})
	body := e.get(t, c, "/jeu/jouer.html")
	if !strings.Contains(body, `<select name="ile"`) || !strings.Contains(body, `<option value="mokona">Mokona</option>`) ||
		!strings.Contains(body, `value="partir_en_dauphin"`) {
		t.Fatalf("dolphin action missing:\n%s", body)
	}
	if strings.Contains(body, `<a id="1990" href="#">`) || !strings.Contains(body, `action="/jeu/action_choix.html"`) {
		t.Error("the dolphin must go through the choice form, not an a#id")
	}
	tok := e.csrf(t, c)

	// ile is only accepted with the dolphin
	e.post(t, c, url.Values{"_csrf": {tok}, "action": {"ramasser_des_feuilles"}, "ile": {"mokona"}})
	if s := e.state(t); s.Pos.Island != "test" || s.Inventory["feuille"] != 0 {
		t.Fatalf("ile accepted with another action: %+v %v", s.Pos, s.Inventory)
	}

	e.post(t, c, url.Values{"_csrf": {tok}, "action": {game.ActionDolphin}, "ile": {"mokona"}})
	s := e.state(t)
	if s.Pos != (game.Pos{Island: "mokona", Row: 2, Col: 2}) || s.Inventory[game.FishResource] != 50 {
		t.Errorf("after the trip: %+v, poissons %d", s.Pos, s.Inventory[game.FishResource])
	}
}
