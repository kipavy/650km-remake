package content

import "testing"

// TestRuinPlansValid: 81 cells per plan, A1 is the entrance, every exit leads to a cell of the plan; Shaolan has 76
// rooms and 5 shortcuts (Ruines de Shaolan.wiki); every room kind resolves to a category or an invariable room.
func TestRuinPlansValid(t *testing.T) {
	c, err := Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	r := c.Ruins
	if len(r.Plans) != 6 { // five islands and the temple of Namoha
		t.Fatalf("%d plans", len(r.Plans))
	}
	for is, p := range r.Plans {
		if len(p.Cells) != 81 {
			t.Errorf("%s: %d cells", is, len(p.Cells))
		}
		if _, ok := p.Cell(RuinEntrance); !ok {
			t.Errorf("%s: no A1", is)
		}
		shortcuts := 0
		for _, cell := range p.Cells {
			for _, d := range RuinExits {
				if to := cell.Exit(d); to != "" {
					if _, ok := p.Cell(to); !ok {
						t.Errorf("%s %s: exit %s to %s", is, cell.Cell, d, to)
					}
				}
			}
			switch {
			case cell.Kind == RuinShortcut:
				shortcuts++
			case r.RoomCategory(cell.Kind):
				if len(r.CategoryRooms(cell.Kind, is)) == 0 {
					t.Errorf("%s %s: no room in category %s", is, cell.Cell, cell.Kind)
				}
			case r.FixedRoom(cell.Kind, is) == "":
				t.Errorf("%s %s: kind %s has no room", is, cell.Cell, cell.Kind)
			}
		}
		if is == "shaolan" && (shortcuts != 5 || len(p.Cells)-shortcuts != 76) {
			t.Errorf("shaolan: %d shortcuts", shortcuts)
		}
	}
	if a, ok := r.Actions[r.ByRetroID[3002]]; !ok || a.Room == "" {
		t.Errorf("retro id 3002: %+v", a)
	}
}
