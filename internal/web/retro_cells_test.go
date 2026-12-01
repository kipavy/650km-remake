package web

import (
	"strings"
	"testing"

	"km650/internal/game"
)

// jouer.html names the Shaolan ruins cell as the retro does: « Marae huna (D-8) » (joueur autonome, 2026-12-01).
func TestJouerShowsRuinName(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Pos = game.Pos{Island: "shaolan", Row: 3, Col: 7} })
	body := e.get(t, c, "/jeu/jouer.html")
	if !strings.Contains(body, "Marae huna") || !strings.Contains(body, "(D-8)") {
		t.Error("jouer.html on Shaolan D8 lacks « Marae huna (D-8) »")
	}
}
