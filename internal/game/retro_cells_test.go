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

// TestActionsNeedTheirItem: an action whose item or state is missing is not listed, as on the retro (joueur autonome,
// 2026-12-01, without hache, pioche, canne, arme d'hast ni piège posé): Jungle C-4 without Couper du bois nor Relever
// un collet, Montagne B-8 without Excaver, Epave pirate I-3 without Pêcher nor Chasser un animal marin. Each appears
// once its item is there; Do still refuses the hidden ones.
func TestActionsNeedTheirItem(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	for _, tc := range []struct {
		cell, id string
		give     func(s *State)
	}{
		{"C4", "couper_du_bois", func(s *State) { s.Inventory["hache_de_bucheron"] = 1 }},
		{"C4", "couper_des_feuilles", func(s *State) { s.Inventory["hache_de_bucheron"] = 1 }},
		{"B8", "excaver_des_pierres", func(s *State) { s.Inventory["pioche_de_mineur"] = 1 }},
		{"B8", "excaver_des_silex", func(s *State) { s.Inventory["pioche_de_mineur"] = 1 }},
		{"I3", "pecher", func(s *State) { s.Inventory["harpon"] = 1 }},
		{"I3", "chasser_un_animal_marin", func(s *State) {
			s.Inventory["hallebarde"] = 1
			s.Equipped = map[string]string{WeaponSlot: "hallebarde"}
		}},
		{"C4", "relever_un_piege", func(s *State) {
			s.Traps = []Trap{{Item: "collet", Island: "shaolan", Cell: "C4", Uses: 2, NextAt: noon}}
		}},
		{"I8", "relever_un_filet", func(s *State) {
			s.Traps = []Trap{{Item: "grand_filet_de_peche", Island: "shaolan", Cell: "I8", Uses: 2, NextAt: noon}}
		}},
		{"I8", "verifier_le_contenu_de_votre_panier_de_crabes", func(s *State) {
			s.Traps = []Trap{{Item: "panier_de_crabes", Island: "shaolan", Cell: "I8", Uses: 2, NextAt: noon}}
		}},
	} {
		s := NewState(c, cfg, shaolanAt(tc.cell), noon)
		if hasAction(Available(&s, c, cfg, noon), tc.id) {
			t.Errorf("%s: %s listed without its item", tc.cell, tc.id)
		}
		if tc.id != "relever_un_piege" && tc.id != "relever_un_filet" && tc.id != "verifier_le_contenu_de_votre_panier_de_crabes" {
			_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: tc.id}, noon)
			refused(t, err)
		}
		tc.give(&s)
		if !hasAction(Available(&s, c, cfg, noon), tc.id) {
			t.Errorf("%s: %s not listed with its item", tc.cell, tc.id)
		}
	}
	// a trap of another family or on another cell does not show the collect
	s := NewState(c, cfg, shaolanAt("I8"), noon)
	s.Traps = []Trap{{Item: "collet", Island: "shaolan", Cell: "I8", Uses: 2}, {Item: "petit_filet_de_peche", Island: "shaolan", Cell: "I7", Uses: 2}}
	if as := Available(&s, c, cfg, noon); hasAction(as, "relever_un_filet") || hasAction(as, "verifier_le_contenu_de_votre_panier_de_crabes") {
		t.Errorf("I8 with a collet here and a filet in I7: %v", actionIDs(as))
	}
}

// TestMonReveClosed: « Mon rêve était trop beau » is closed by default (quests.closed: the retro never shows « Fouiller
// le sable »); reopened, its first step is on every plage from level 1 (forum:47213); closed after the player began
// it, he goes on.
func TestMonReveClosed(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	fouiller := content.QuestActionID("mon_reve_etait_trop_beau", "fouiller_le_sable")
	s := NewState(c, cfg, shaolanAt("I8"), noon)
	s.Quests = map[string]QuestProgress{"mon_reve_etait_trop_beau": {Step: "fouiller_le_sable"}} // auto-started before the closing
	if hasAction(Available(&s, c, cfg, noon), fouiller) {
		t.Error("Fouiller le sable listed while the quest is closed")
	}
	_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: fouiller}, noon)
	refused(t, err)

	open := config.Default()
	open.World.Quests.Closed = nil
	if !hasAction(Available(&s, c, open, noon), fouiller) {
		t.Fatal("Fouiller le sable not listed with the quest open")
	}
	if _, err := Do(&s, c, open, NewRNG(1), Input{Action: fouiller}, noon); err != nil {
		t.Fatal(err)
	}
	// begun: the closing no longer hides it
	if st, ok := QuestAt(&s, "mon_reve_etait_trop_beau"); !ok || st != "pierre_ponce" {
		t.Fatalf("after the first step: %q %v", st, ok)
	}
	if _, ok := questStep(&s, cfg, c.Quests.ByID["mon_reve_etait_trop_beau"]); !ok {
		t.Error("a begun quest is stopped by the closing")
	}
}
