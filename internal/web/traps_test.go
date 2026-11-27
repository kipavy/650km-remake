package web

import (
	"net/url"
	"strings"
	"testing"

	"km650/internal/content"
	"km650/internal/game"
)

func addTraps(c *content.Content) {
	c.Resources["viande"] = content.Resource{ID: "viande", Name: "Viande", Source: "guess"}
	c.Items["collet"] = content.Item{ID: "collet", Name: "Collet", Image: "Collet.gif", Category: "tool", TrapUses: 10, Source: "wiki"}
	c.Items["collet_tranchant"] = content.Item{ID: "collet_tranchant", Name: "Collet tranchant", Image: "Collet_tranchant.gif", Category: "tool", TrapUses: 15, Source: "wiki"}
	items := []string{"collet", "collet_tranchant"}
	c.Actions["poser_un_piege"] = content.Action{ID: "poser_un_piege", Name: "Poser un collet", Image: "Poser_un_collet.gif", Kind: "trap_place", Yields: "viande", Items: items, Source: "wiki"}
	c.Actions["relever_un_piege"] = content.Action{ID: "relever_un_piege", Name: "Relever un collet", Image: "Relever_un_collet.gif", Kind: "trap_collect", Yields: "viande", Items: items, Source: "wiki"}
	pl := c.Terrains["plage"]
	pl.Actions = append(pl.Actions, "poser_un_piege", "relever_un_piege")
	c.Terrains["plage"] = pl
}

func TestPlaceTrapChoosesItemAndShowsOnBigMap(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addTraps)
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "test", Row: 4, Col: 4}
		s.Inventory["collet"] = 1
		s.Inventory["collet_tranchant"] = 1
	})
	body := e.get(t, c, "/jeu/jouer.html")
	for _, want := range []string{`<select name="objet"`, `<option value="collet">Collet</option>`, `<option value="collet_tranchant">Collet tranchant</option>`} {
		if !strings.Contains(body, want) {
			t.Errorf("jouer.html lacks %s", want)
		}
	}
	e.post(t, c, url.Values{"_csrf": {e.csrf(t, c)}, "action": {"poser_un_piege"}, "objet": {"collet_tranchant"}})
	s := e.state(t)
	if len(s.Traps) != 1 || s.Traps[0].Item != "collet_tranchant" || s.Traps[0].Cell != "E5" || s.Inventory["collet_tranchant"] != 0 {
		t.Fatalf("traps %+v, inventory %v", s.Traps, s.Inventory)
	}
	body = e.get(t, c, "/jeu/carte.html")
	if !strings.Contains(body, `<div class="objet-deposes"><img src="/wiki-img/Collet_tranchant.gif" alt="Collet tranchant" title="Collet tranchant (E5) : 15 relève(s)" width="25" height="25" /></div>`) {
		t.Error("placed trap not shown on the big map")
	}
	if n := strings.Count(body, `class="objet-deposes"`); n != 1 {
		t.Errorf("%d trap markers, want 1", n)
	}
}

func TestObjetOnlyWithAnAction(t *testing.T) {
	if _, bad := parseInput(url.Values{"action": {"poser_un_piege"}, "objet": {"collet"}}); bad != "" {
		t.Errorf("objet refused: %s", bad)
	}
	if _, bad := parseInput(url.Values{"action": {"manger"}, "objet": {"collet"}}); bad == "" {
		t.Error("objet accepted with manger")
	}
}
