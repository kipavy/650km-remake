package game

import (
	"testing"

	"km650/internal/content"
)

// La grande fête d'Halloween !.wiki: ghosts, tools, lots, points and prizes.
func TestHalloween(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2027, 11, 2, 12, 0)
	forest, ok := findTerrain(c, "foret_dense")
	if !ok {
		t.Fatal("no forest")
	}
	s := campAt(t, c, map[string]int{"gants_a_citrouille": 1, "outils_tres_boooh": 2, "cageot_de_citrouilles": 1}, at)
	s.Pos = forest
	r := NewRNG(3)
	do := func(id string) error {
		s.Vitals[content.Energie] = 100
		_, err := Do(&s, c, cfg, r, Input{Action: id}, at)
		return err
	}
	for id, a := range pumpkinActionsAll {
		if got, ok := WorldActionID(c, a.RetroID); !ok || got != id {
			t.Errorf("retro id %d: %q", a.RetroID, got)
		}
	}
	for id, want := range map[string]int{"gants_a_citrouille": 5, "rateau_a_citrouille": 10, "pelle_a_citrouille": 15} {
		if c.Items[id].Durability != want {
			t.Errorf("%s: solidity %d, want %d", id, c.Items[id].Durability, want)
		}
	}
	for n := range 5 {
		before := map[string]int{}
		for _, p := range pumpkins {
			before[p.id] = s.Inventory[p.id]
		}
		if err := do("citrouille_ramasser"); err != nil {
			t.Fatalf("pick %d: %v", n, err)
		}
		found := 0
		for _, p := range pumpkins {
			if d := s.Inventory[p.id] - before[p.id]; d != 0 {
				if found++; d < p.min || d > p.max {
					t.Errorf("%s: lot of %d", p.id, d)
				}
			}
		}
		if found != 1 {
			t.Errorf("pick %d: %d kinds", n, found)
		}
	}
	if s.Inventory["gants_a_citrouille"] != 0 || do("citrouille_ramasser") == nil {
		t.Error("the gloves last more than 5 pickings")
	}
	points := pumpkinPoints(&s)
	if err := do("citrouille_cageot"); err != nil || pumpkinPoints(&s) != points+500 {
		t.Errorf("crate: %v", err)
	}
	if err := do("citrouille_brillante"); err != nil || pumpkinPoints(&s) != points+509 {
		t.Errorf("shiny: %v", err)
	}
	if err := do("citrouille_parfaite"); err != nil || pumpkinPoints(&s) != points+599 || do("citrouille_brillante") == nil {
		t.Errorf("perfect: %v", err)
	}

	for _, p := range pumpkins {
		s.Inventory[p.id] = 0
	}
	s.Inventory["citrouille_parfaite"], s.Inventory["citrouille_normale"] = 1000, 10000
	rabbits, kisses := s.Inventory["pet_de_lapin"], s.Inventory["bisou_de_yapadesouci"]
	advancePumpkins(&s, cfg, at)
	if s.Inventory["citrouille_parfaite"] != 1000 {
		t.Error("prizes before the end")
	}
	copper := s.Inventory["cuivre"]
	for range 2 { // paid once
		advancePumpkins(&s, cfg, paris(2027, 11, 15, 0, 1))
	}
	if s.Inventory["bisou_de_yapadesouci"] != kisses+5 || s.Inventory["cuivre"] != copper+50 || s.Inventory["pet_de_lapin"] != rabbits ||
		s.Inventory["citrouille_parfaite"] != 0 {
		t.Errorf("110 000 points: %v", s.Inventory)
	}

	met := map[string]int{}
	for range 200 {
		met[ghostOf(c, cfg, r, c.Animals["loup"], at).ID]++
	}
	if met["loup"] < 50 || met["fantome_hurlant"] < 50 || ghostOf(c, cfg, r, c.Animals["loup"], noon).ID != "loup" {
		t.Errorf("met %v", met)
	}
}

// Un chasseur sachant chasser.wiki: « sans arme ni chaussures », and a reward that depends on the hour.
func TestHunterPhilouz(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2027, 6, 20, 1, 0)
	s := campAt(t, c, map[string]int{"hache": 1}, at)
	s.Pos, _ = findTerrain(c, "ruine")
	s.Equipped = map[string]string{WeaponSlot: "hache"}
	r := NewRNG(1)
	fightHim := func() error {
		s.InComa = false
		for _, v := range allVitals {
			s.Vitals[v] = 100
		}
		_, err := Do(&s, c, cfg, r, Input{Action: content.QuestActionID("un_chasseur_sachant_chasser", "combattre")}, at)
		return err
	}
	if fightHim() == nil {
		t.Fatal("armed")
	}
	delete(s.Equipped, WeaponSlot)
	ap := s.AP
	for n := 0; s.Inventory["slip_d_angelstar"] < 2; n++ { // 1 o'clock: the second reward, and he comes back
		if err := fightHim(); err != nil || n > 500 {
			t.Fatalf("fight %d: %v", n, err)
		}
	}
	if s.AP < ap+600 || s.Inventory["fronde"] != 0 {
		t.Errorf("rewards: %d points, %v", s.AP-ap, s.Inventory)
	}
}

// forum:58674: letters come with the pumpkins, pile up, and each one buys one fight in a cave.
func TestPhilouzChallenge(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2027, 11, 2, 12, 0)
	s := campAt(t, c, map[string]int{philouzLetter: 2}, at)
	kind := "citrouille_defi"
	r := NewRNG(1)
	try := func() error {
		s.InComa = false
		for _, v := range allVitals {
			s.Vitals[v] = 100
		}
		_, err := Do(&s, c, cfg, r, Input{Action: kind}, at)
		return err
	}
	if try() == nil {
		t.Error("fight out of a cave")
	}
	s.Pos, _ = findTerrain(c, "grotte")
	won := 0
	for n := range 2 {
		s.Aptitudes["combat"] = 60
		before := s.Inventory["citrouille_parfaite"]
		if err := try(); err != nil {
			t.Fatalf("fight %d: %v", n, err)
		}
		if s.Inventory["citrouille_parfaite"] > before {
			won++
		}
	}
	if s.Inventory[philouzLetter] != 0 || try() == nil {
		t.Errorf("a third fight with two letters (%d left, %d won)", s.Inventory[philouzLetter], won)
	}
	a := c.Animals[philouzGhost]
	if a.LifeMin != 300 || a.Loot["citrouille_parfaite"] == 0 {
		t.Errorf("ghost %+v", a)
	}
}
