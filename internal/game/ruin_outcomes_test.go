package game

import (
	"testing"

	"km650/internal/content"
)

// Lots of two draws, and the outcomes that leave a breath or halve a disease.
func TestRuinRareOutcomes(t *testing.T) {
	c := loadReal(t)
	seen := map[string]bool{}
	for _, room := range c.Ruins.Rooms {
		for _, a := range room.Actions {
			for _, o := range a.Outcomes {
				seen["also"] = seen["also"] || len(o.Also) > 0 && o.AlsoQty > 0 && len(o.Any) > 0
				seen["breath"] = seen["breath"] || o.LastBreath
				seen["half"] = seen["half"] || o.HalfDisease
				seen["scroll"] = seen["scroll"] || o.Give["anno_1486_le_11_septembre"] > 0
				seen["full"] = seen["full"] || o.Vitals[content.Soif] == 100 && o.Vitals[content.Faim] == 100
				for _, id := range append(append([]string(nil), o.Any...), o.Also...) {
					if c.Items[id].ID == "" && c.Resources[id].ID == "" {
						t.Errorf("%s: unknown %q", room.Name, id)
					}
				}
			}
		}
	}
	for _, k := range []string{"also", "breath", "half", "scroll", "full"} {
		if !seen[k] {
			t.Errorf("no outcome %q in the rooms", k)
		}
	}
}
