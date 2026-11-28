package web

import (
	"strings"
	"testing"

	"km650/internal/game"
)

// TestFabricationEmptySectionShowsNothing: an empty category shows the sub-menu alone, as the captures (?id=11, 12, 13, 15, 7).
func TestFabricationEmptySectionShowsNothing(t *testing.T) {
	e := newEnv(t, "../../assets") // mini: no weapon recipe
	c := e.player(t)
	body := e.get(t, c, "/jeu/fabrication.html?id=11")
	for _, no := range []string{`class="fabrication"`, "<h2>", "souligne", "spacer-10h"} {
		if strings.Contains(body, no) {
			t.Errorf("empty section carries %q", no)
		}
	}
	if !strings.Contains(body, `id="menu-fabrication"`) {
		t.Error("no sub-menu")
	}
	e.setState(t, func(s *game.State) { s.Inventory["manuel_de_survie_1"] = 1 })
	if body := e.get(t, c, ficelleSection); !strings.Contains(body, `class="fabrication"`) {
		t.Error("a section with a recipe shows nothing")
	}
}
