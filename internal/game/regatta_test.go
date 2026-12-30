package game

import (
	"testing"

	"km650/internal/content"
)

// Trophée 650km.wiki and forum:30237, from the plan to the prizes.
func TestTrophy650(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2027, 7, 16, 12, 0)
	haka, _ := findTerrain(c, content.HakaTerrain)
	beach, _ := findTerrain(c, "plage")
	crash, _ := findTerrain(c, "site_de_crash")
	s := campAt(t, c, nil, at)
	r := NewRNG(1)
	do := func(id string) error {
		s.Vitals[content.Energie] = max(s.Vitals[content.Energie], 50)
		_, err := Do(&s, c, cfg, r, Input{Action: id}, at)
		return err
	}
	for id, a := range raceActionsAll {
		if got, ok := WorldActionID(c, a.RetroID); !ok || got != id {
			t.Errorf("retro id %d: %q", a.RetroID, got)
		}
	}
	make1 := func(item string) error {
		for _, rec := range c.Recipes {
			if rec.Item == item {
				for id, n := range rec.Needs {
					if c.Items[id].Category != "quete" || id == "engrenage_parfait" {
						s.Inventory[id] += n
					}
				}
			}
		}
		_, err := Craft(&s, c, cfg, item, 1, at)
		return err
	}
	if make1("base_du_radeau") == nil {
		t.Fatal("a raft without the plan")
	}
	s.Pos = haka
	s.Vitals[content.Energie] = 5
	if _, err := Do(&s, c, cfg, r, Input{Action: "regate_plan"}, at); err != nil || s.Vitals[content.Energie] != 100 || s.Inventory[racePlan] != 1 || do("regate_plan") == nil {
		t.Fatalf("plan: %v, energy %d", err, s.Vitals[content.Energie])
	}
	for _, id := range []string{"base_du_radeau", raft} {
		if err := make1(id); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	s.Pos = beach
	s.Inventory["voile_fleur"] = 1
	s.Vitals[content.Energie] = 100
	if err := do("regate_course"); err != nil || s.Race.Km < 80 || s.Race.Km > 120 || s.Vitals[content.Energie] != 90 {
		t.Fatalf("race: %v %+v", err, s.Race)
	}
	if err := do("regate_fleur"); err != nil || s.Vitals[content.Energie] != 85 {
		t.Errorf("flower sail: %v, energy %d", err, s.Vitals[content.Energie])
	}
	if do("regate_pirate") == nil || do("regate_triche") == nil {
		t.Error("a sail not owned, or the dark man too early")
	}
	at = paris(2027, 7, 28, 12, 0)
	s = campAt(t, c, s.Inventory, at)
	s.Race = &RaceRun{Km: 200, Plan: true}
	s.Pos = crash
	if err := do("regate_plan_moteur"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"moteur", motorRaft} {
		if err := make1(id); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}
	s.Pos = beach
	if do("regate_moteur") == nil {
		t.Error("the engine runs dry")
	}
	s.Inventory[petrol], s.AP = 1, 100
	if err := do("regate_plein"); err != nil || s.Race.Fuel != 10 || s.Inventory[petrol] != 0 {
		t.Fatalf("petrol: %v", err)
	}
	for range 10 {
		if err := do("regate_moteur"); err != nil {
			t.Fatal(err)
		}
	}
	km := s.Race.Km
	if do("regate_moteur") == nil {
		t.Error("an eleventh race with one can")
	}
	if err := do("regate_triche"); err != nil || s.Race.Km != km+300 || s.AP != 0 {
		t.Errorf("dark man: %v", err)
	}
	s.Race = &RaceRun{Km: 12000}
	tea := s.Inventory["sachet_de_the"]
	for range 2 {
		advanceRace(&s, cfg, paris(2027, 7, 30, 0, 1))
	}
	if s.Inventory["sachet_de_the"] != tea+25 || s.Inventory["glaive_de_legionnaire"] != 1 || s.Inventory["casque_en_os"] != 0 || s.Inventory[motorRaft] != 0 || s.Race != nil {
		t.Errorf("prizes: %v", s.Inventory)
	}
}
