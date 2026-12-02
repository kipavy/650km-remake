package game

import (
	"encoding/json"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

// Resource objectives count what is gathered during the level, not the stock (retro « Niveau 10 »: 115 tôle owned,
// « tôle 95 » still asked).
func TestGatherFeedsResourceObjectives(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	s.Inventory["feuille"] = 40 // stock from before: not counted
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "ramasser_des_feuilles"}, noon); err != nil {
		t.Fatal(err)
	}
	if q := s.Inventory["feuille"] - 40; q < 1 || gathered(&s, "feuille") != q {
		t.Errorf("gathered %v for %d feuilles", s.Gathered, q)
	}
}

func TestHuntFeedsResourceObjectivesCraftDoesNot(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	equipped(t, c, &s, "sagaie")
	hunt(t, c, &s, &scriptRNG{floats: []float64{0, 0}, ints: []int{1, 5, 5, 1, 5}})
	if gathered(&s, "viande") != 5 {
		t.Errorf("hunt loot not counted: %v", s.Gathered)
	}

	c = richMini(t)
	s = craftState(c)
	if _, err := Craft(&s, c, config.Default(), "ficelle", 2, noon); err != nil {
		t.Fatal(err)
	}
	if len(s.Gathered) != 0 {
		t.Errorf("craft counted as gathering: %v", s.Gathered)
	}
}

func TestGatheredPersistedAndResetOnLevelUp(t *testing.T) {
	c := loadReal(t)
	s := realAtLevel(t, c, 1)
	s.GatheredLevel = 1
	addGathered(&s, "fruits_et_legumes", 30)
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var back State
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	Repair(&back, c)
	if gathered(&back, "fruits_et_legumes") != 30 {
		t.Fatalf("counter lost on reload: %d %v", back.GatheredLevel, back.Gathered)
	}
	satisfy(&back, c)
	if err := LevelUp(&back, c, config.Default(), noon); err != nil {
		t.Fatal(err)
	}
	if back.GatheredLevel != 2 || len(back.Gathered) != 0 {
		t.Errorf("counter not reset: %d %v", back.GatheredLevel, back.Gathered)
	}
}

// A save from before the counter keeps the progress it showed under the stock rule.
func TestMigrateGatheredDataLevel(t *testing.T) {
	c := loadReal(t)
	s := realAtLevel(t, c, 1) // fruits et légumes 50
	s.GatheredLevel, s.Gathered = 0, nil
	s.Inventory["fruits_et_legumes"] = 80
	s.Inventory["bois"] = 12 // not asked at level 1
	Repair(&s, c)
	if s.GatheredLevel != 1 || gathered(&s, "fruits_et_legumes") != 50 || gathered(&s, "bois") != 0 {
		t.Errorf("migration: level %d %v", s.GatheredLevel, s.Gathered)
	}
	Repair(&s, c) // once only
	if gathered(&s, "fruits_et_legumes") != 50 {
		t.Errorf("migrated twice: %v", s.Gathered)
	}
}

func TestMigrateGatheredGeneratedLevel(t *testing.T) {
	c := loadReal(t)
	s := realAtLevel(t, c, 12)
	s.GatheredLevel, s.Gathered = 0, nil
	// drawn under the former rule: stock (500 bois) + amount, and a crafted resource as own_resource
	s.Objectives = []content.Objective{{Kind: "own_resource", Target: "bois", Count: 1000}, {Kind: "own_resource", Target: "argile", Count: 3}}
	s.ObjectivesLevel, s.ObjectivesIsland = 12, s.Pos.Island
	s.Inventory["bois"], s.Inventory["argile"] = 500, 2
	Repair(&s, c)
	if s.Objectives[0].Count != 1000 || s.Objectives[1].Kind != "own_item" {
		t.Errorf("objectives %v", s.Objectives)
	}
	ps := Progress(&s, c)
	if ps[0].Have != 500 || ps[1].Have != 2 {
		t.Errorf("progress changed by the migration: %v", ps)
	}

	// objectives drawn afresh during the migration are amounts to gather: nothing is seeded
	s = realAtLevel(t, c, 12)
	s.GatheredLevel, s.Gathered = 0, nil
	for _, b := range baseResources {
		s.Inventory[b.id] = 5000
	}
	Repair(&s, c)
	if len(s.Gathered) != 0 || s.GatheredLevel != 12 {
		t.Errorf("fresh objectives seeded: %v", s.Gathered)
	}
	for _, p := range Progress(&s, c) {
		if p.Objective.Kind == "own_resource" && p.Done {
			t.Errorf("%v met by the stock", p)
		}
	}
}
