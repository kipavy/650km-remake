package game

import (
	"slices"
	"testing"

	"km650/internal/content"
)

// Mais où est passée Ginette.wiki: the three objects of Karaho and Shaolan, then the challenges of Melanah.
func TestGinette(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	quest := []string{"opinel_de_roger", "miche_de_pain_dans_son_torchon", "saucisson_justin_boudou"}
	for _, id := range quest {
		found := false
		for _, a := range c.Ruins.Actions {
			for _, o := range a.Outcomes {
				if o.Give[id] > 0 && a.Room == "salle_de_roger_et_ginette" {
					t.Errorf("%s given by the couple", id)
				}
				found = found || o.Give[id] > 0
			}
		}
		if !found {
			t.Errorf("%s is nowhere to be found", id)
		}
	}
	offered := func(inv map[string]int) int {
		s := inRoom(t, c, "melanah", "roger_et_ginette", inv)
		return len(ruinRoomActions(&s, c, cfg))
	}
	all := map[string]int{quest[0]: 1, quest[1]: 1, quest[2]: 1}
	if a, b, d := offered(nil), offered(map[string]int{quest[0]: 1}), offered(all); a != 0 || b != 1 || d != 4 {
		t.Errorf("%d, %d and %d actions", a, b, d)
	}
	for _, a := range c.Ruins.Rooms["salle_de_roger_et_ginette"].Actions {
		if len(a.Requires) == 0 || !a.Offered {
			t.Errorf("%s: %+v", a.ID, a)
		}
		if len(a.Requires) != 3 {
			continue
		}
		won, lost := false, false
		for seed := range int64(20) {
			s := inRoom(t, c, "melanah", "roger_et_ginette", clone(State{Inventory: all}).Inventory)
			for _, v := range allVitals {
				s.Vitals[v] = 50
			}
			ap := s.AP
			if err := doRuinRoom(&s, c, cfg, NewRNG(seed), content.Action{ID: a.ID, Name: a.Name}, noon, &Result{}); err != nil {
				t.Fatal(err)
			}
			switch gain := s.AP - ap; {
			case gain >= 87 && gain <= 208 && s.Inventory[quest[0]] == 1 && s.Inventory["houille"] >= 16:
				won = true
			case gain == 0 && s.Inventory[quest[0]]+s.Inventory[quest[1]]+s.Inventory[quest[2]] == 0:
				lost = true
			default:
				t.Errorf("seed %d: %d points, %v", seed, gain, s.Inventory)
			}
		}
		if !won || !lost {
			t.Errorf("won %v, lost %v", won, lost)
		}
	}
}

// The solidity lost or given back by a room, on everything or on one piece, and the sets « 1 vêtement de pirate ».
func TestRuinOutcomeEffects(t *testing.T) {
	c := loadReal(t)
	s := NewState(c, quietCfg(), shaolanRuine, noon)
	s.Inventory = map[string]int{"veste_en_cuir": 1, "pantalon_en_cuir": 1, "tissu": 5}
	s.Equipped = map[string]string{"corps": "veste_en_cuir", "jambes": "pantalon_en_cuir"}
	apply := func(o content.RuinOutcome) {
		applyRuinOutcome(&s, c, quietCfg(), NewRNG(2), o, noon, &Result{})
	}
	full := c.Items["pantalon_en_cuir"].Durability
	apply(content.RuinOutcome{WearSlots: map[string]int{"jambes": 5}})
	if s.Wear["pantalon_en_cuir"] != full-5 || s.Wear["veste_en_cuir"] != 0 {
		t.Errorf("wear %v", s.Wear)
	}
	apply(content.RuinOutcome{WearAll: -3})
	if s.Wear["pantalon_en_cuir"] != full-2 {
		t.Errorf("mended to %v", s.Wear)
	}
	apply(content.RuinOutcome{WearSlots: map[string]int{"jambes": -50}})
	if _, worn := s.Wear["pantalon_en_cuir"]; worn {
		t.Errorf("not as new: %v", s.Wear)
	}
	apply(content.RuinOutcome{Lose: map[string]int{"tissu": 20}, Any: []string{"tricorne_de_pirate", "veste_de_pirate"}, AnyQty: 1})
	if s.Inventory["tissu"] != 0 || s.Inventory["tricorne_de_pirate"]+s.Inventory["veste_de_pirate"] != 1 {
		t.Errorf("inventory %v", s.Inventory)
	}
	for id, room := range c.Ruins.Rooms {
		for _, a := range room.Actions {
			for _, o := range a.Outcomes {
				if len(o.Any) > 0 && o.AnyQty <= 0 {
					t.Errorf("%s: nothing drawn", id)
				}
				for _, any := range append(slices.Clone(o.Any), o.Also...) {
					if Name(c, any) == any {
						t.Errorf("%s: unknown %s", id, any)
					}
				}
			}
		}
	}
}
