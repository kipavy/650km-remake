package game

import (
	"strings"
	"testing"

	"km650/internal/config"
)

func TestStills(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	at := paris(2026, 12, 1, 12, 0)
	s := NewState(c, cfg, beach, at)
	camp := s.Pos
	s.Camp = &camp
	if hasAction(Available(&s, c, cfg, at), "alambic_alambic_en_fer") {
		t.Error("offered without a still")
	}
	last := 0
	for _, a := range stills {
		s.Inventory = map[string]int{a.item: 1}
		_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "alambic_" + a.item}, at)
		if err == nil || !strings.Contains(err.Error(), "moût") || !strings.Contains(err.Error(), "bouteille") {
			t.Errorf("%s without must: %v", a.item, err)
		}
		s.Inventory[a.must], s.Inventory[stillBottle] = 1, 2
		if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "alambic_" + a.item}, at); err != nil {
			t.Fatalf("%s: %v", a.item, err)
		}
		if got := s.Inventory[stillGives]; got <= last || s.Inventory[a.must] != 0 || s.Inventory[stillBottle] != 1 {
			t.Errorf("%s: %v", a.item, s.Inventory)
		} else {
			last = got
		}
		if id, ok := WorldActionID(c, a.retroID); !ok || id != "alambic_"+a.item {
			t.Errorf("retro id %d -> %q", a.retroID, id)
		}
	}
	// The chain goes on to the copper still, and each pot and must can be made.
	if c.Items["alambic_en_fer"].EvolvesTo != "alambic_en_cuivre" {
		t.Errorf("iron still evolves to %q", c.Items["alambic_en_fer"].EvolvesTo)
	}
	for _, id := range []string{"plaque_de_cuivre", "marmite_en_cuivre", "mout_dans_une_marmite_en_fer", "mout_dans_une_marmite_en_cuivre", "alambic_en_cuivre"} {
		if _, ok := recipeOf(c, id); !ok {
			t.Errorf("no recipe for %s", id)
		}
	}
}
