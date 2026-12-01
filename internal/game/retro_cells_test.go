package game

import (
	"strings"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

func shaolanAt(label string) Pos {
	r, col, _ := content.ParseCell(label)
	return Pos{Island: "shaolan", Row: r, Col: col}
}

// The names of the Shaolan cells as the retro shows them (joueur autonome, 2026-12-01).
func TestShaolanCellNamesAsRetro(t *testing.T) {
	c := loadReal(t)
	for label, want := range map[string]string{
		"B7": "Grotte", "D8": "Marae huna", "I3": "Epave pirate", "I9": "Repère des dauphins", "D7": "Plaine",
	} {
		if tr, ok := TerrainAt(c, shaolanAt(label)); !ok || tr.Name != want {
			t.Errorf("%s: %q, want %q", label, tr.Name, want)
		}
	}
	if tr, _ := TerrainAt(c, shaolanAt("D8")); tr.ID != RuinTerrain {
		t.Errorf("D8 is %q, want the ruine terrain", tr.ID)
	}
	if tr, _ := TerrainAt(c, shaolanAt("I9")); tr.ID != CriqueTerrain {
		t.Errorf("I9 is %q, want the crique (dolphin trips)", tr.ID)
	}
	s := NewState(c, config.Default(), shaolanAt("D7"), noon)
	res, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "e"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(res.Messages, "\n"), "Vous vous déplacez : Marae huna.") {
		t.Errorf("messages %v", res.Messages)
	}
}

// Shaolan D4 (the pirogue de Haka) is refused on foot from E5 on the retro; a barque reaches it.
func TestShaolanPirogueNeedsBoat(t *testing.T) {
	c := loadReal(t)
	s := NewState(c, config.Default(), shaolanAt("E5"), noon)
	_, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "no"}, noon)
	refused(t, err)
	if !strings.Contains(err.Error(), "Vous ne pouvez pas vous déplacer sur l'eau sans barque.") {
		t.Errorf("err %v", err)
	}
	s.Inventory[BoatItem] = 1
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "no"}, noon); err != nil {
		t.Fatal(err)
	}
	if tr, _ := TerrainAt(c, s.Pos); s.Pos != shaolanAt("D4") || tr.ID != "pirogue_de_haka" || !tr.Marine {
		t.Errorf("pos %+v terrain %+v", s.Pos, tr)
	}
	// the pirogues of the other islands stay land
	if tr, _ := TerrainAt(c, Pos{Island: "mokona", Row: 3, Col: 2}); tr.ID != "pirogue_de_haka" || tr.Marine {
		t.Errorf("mokona D3 %+v", tr)
	}
}

// Capitales (non-official, wiki:Terrains) and Les six frères (a brother only at set hours, wiki:Les six frères) keep the
// terrain of their cell: the retro shows « Jungle (C-3) », « Colline (C-6) », « Jungle (F-6) » (joueur, 2026-12-01).
func TestOverlaysKeepTerrain(t *testing.T) {
	c := loadReal(t)
	for label, want := range map[string]string{"C3": "jungle", "C6": "colline", "F6": "jungle"} {
		tr, ok := TerrainAt(c, shaolanAt(label))
		if !ok || tr.ID != want || len(tr.Actions) == 0 {
			t.Errorf("%s: %q (%d actions), want %q with its actions", label, tr.ID, len(tr.Actions), want)
		}
	}
	for id, is := range c.Islands {
		for label, sp := range is.Special {
			if sp == "capitale" || sp == "les_six_freres" {
				t.Errorf("%s %s: %s replaces the terrain", id, label, sp)
			}
		}
	}
}
