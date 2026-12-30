package game

import (
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func campState(t *testing.T, c *content.Content, inv map[string]int) State {
	t.Helper()
	s := NewState(c, config.Default(), shaolanAt("B4"), noon)
	pos := s.Pos
	s.Camp, s.Inventory = &pos, cloneMap(inv)
	if s.Inventory == nil {
		s.Inventory = map[string]int{}
	}
	return s
}

// Campement.wiki and forum:41550: 30 bois, then 10, with a protège feu.
func TestCampFire(t *testing.T) {
	c, cfg, r := loadReal(t), config.Default(), NewRNG(1)
	do := func(s *State, id string, at time.Time) error {
		_, err := Do(s, c, cfg, r, Input{Action: id}, at)
		return err
	}
	const light, feed = "allumer_un_feu_de_camp", "entretenir_le_feu_de_camp"
	s := campState(t, c, map[string]int{"bois": 100})
	if hasAction(Available(&s, c, cfg, noon), light) || do(&s, light, noon) == nil {
		t.Fatal("lit without a protège feu")
	}
	s.Inventory["protege_feu"] = 1
	if a := Available(&s, c, cfg, noon); !hasAction(a, light) || hasAction(a, feed) {
		t.Fatalf("out: %v", actionIDs(a))
	}
	if err := do(&s, light, noon); err != nil || s.Inventory["bois"] != 70 || FireHours(&s, cfg, noon) != 10 {
		t.Fatalf("light: %v, bois %d, %d h", err, s.Inventory["bois"], FireHours(&s, cfg, noon))
	}
	if a := Available(&s, c, cfg, noon); hasAction(a, light) || !hasAction(a, feed) {
		t.Fatalf("lit: %v", actionIDs(a))
	}
	if CampResistance(&s, c, noon) != 4 {
		t.Errorf("resistance %d, want 2 (protège feu) + 2 (fire)", CampResistance(&s, c, noon))
	}
	s.Aptitudes["maitrise_du_feu"] = 5
	if err := do(&s, feed, noon); err != nil || s.Inventory["bois"] != 60 || FireHours(&s, cfg, noon) != 25 {
		t.Fatalf("feed: %v, bois %d, %d h", err, s.Inventory["bois"], FireHours(&s, cfg, noon))
	}
	if FireLit(&s, noon.Add(26*time.Hour)) {
		t.Error("burns for ever")
	}
	// the torche: 5 hours, no bois
	s.Inventory["torche"] = 1
	if _, err := Use(&s, c, cfg, "torche", 1, noon); err != nil || FireHours(&s, cfg, noon) != 30 || s.Inventory["torche"] != 0 {
		t.Errorf("torche: %v, %d h", err, FireHours(&s, cfg, noon))
	}
}

// Équipement du campement.wiki: the fish farm (+100 % with the bac), two graines per arbuste, 20 to 150 viande.
func TestCampHarvests(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	run := func(id string, inv map[string]int, seed int64) (State, map[string]int) {
		s := campState(t, c, inv)
		res, err := Do(&s, c, cfg, NewRNG(seed), Input{Action: id}, noon)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if _, err := Do(&s, c, cfg, NewRNG(seed), Input{Action: id}, noon); err == nil {
			t.Errorf("%s: twice a day", id)
		}
		return s, res.Found
	}
	const fish = "pecher_des_poissons_d_elevage"
	s := campState(t, c, map[string]int{"bassin_de_pisciculture": 1})
	if hasAction(Available(&s, c, cfg, noon), fish) {
		t.Error("fish farm without épuisette")
	}
	_, one := run(fish, map[string]int{"bassin_de_pisciculture": 1, "epuisette": 1}, 3)
	_, two := run(fish, map[string]int{"bassin_de_pisciculture_a_bac": 1, "epuisette": 1}, 3)
	if one["poisson"] < 1 || two["poisson"] != 2*one["poisson"] {
		t.Errorf("poisson %v, à bac %v", one, two)
	}
	if _, f := run("recolter_des_graines_de_guarana", map[string]int{"arbuste_a_guarana": 3}, 1); f["graines_de_guarana"] != 6 {
		t.Errorf("guarana %v", f)
	}
	gone := 0
	for seed := range int64(400) {
		s, f := run("chasse_avec_le_petit_dino", map[string]int{"petit_dino": 2}, seed)
		if f["viande"] < 20 || f["viande"] > 150 {
			t.Fatalf("viande %v", f)
		}
		gone += 2 - s.Inventory["petit_dino"]
	}
	if gone < 5 || gone > 45 { // 5 % of 400
		t.Errorf("%d dinos left out of 400 hunts", gone)
	}
}

// The giant egg: a fire, three days, two days, three meals of 100 viande; a failed change starts the quest over.
func TestGiantEgg(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	grown, lost := 0, 0
	for seed := range int64(60) {
		s, r, now := campState(t, c, map[string]int{"oeuf_geant": 1, "viande": 300}), NewRNG(seed), noon
		s.Quests = map[string]QuestProgress{"omelette": {Step: "rechauffer"}}
		if _, err := Do(&s, c, cfg, r, Input{Action: content.QuestActionID("omelette", "rechauffer")}, now); err == nil {
			t.Fatal("warmed without a fire")
		}
		for day, step := range []string{"rechauffer", "rechauffer", "rechauffer", "rechauffer_colore", "rechauffer_colore", "nourrir", "nourrir", "nourrir"} {
			now = noon.AddDate(0, 0, day)
			for _, v := range allVitals {
				s.Vitals[v] = 100
			}
			s.LastEnergy = now                                                            // only the days of the quest are tested
			s.FireUntil, s.InComa, s.Inventory["viande"] = now.Add(time.Hour), false, 200 // some of it spoils overnight
			if _, err := Do(&s, c, cfg, r, Input{Action: content.QuestActionID("omelette", step)}, now); err != nil {
				t.Fatalf("day %d %s: %v", day, step, err)
			}
			if _, going := s.Quests["omelette"]; !going || s.Quests["omelette"].Step == "oeuf_geant" {
				break
			}
		}
		n := s.Inventory["oeuf_geant"] + s.Inventory["oeuf_geant_colore"] + s.Inventory["oeuf_de_bebe_dino"]
		switch {
		case n != 0:
			t.Fatalf("an egg is left: %v", s.Inventory)
		case s.Inventory["petit_dino"] == 1:
			grown++
		default:
			lost++
		}
	}
	if grown < 35 || lost < 3 { // 0.9² = 81 % grow
		t.Errorf("%d grown, %d lost", grown, lost)
	}
}

func TestRepairOmelette(t *testing.T) {
	c := loadReal(t)
	for _, tc := range []struct {
		step, item, want string
		count            int
	}{
		{"rechauffer", "oeuf_geant", "rechauffer", 2}, {"rechauffer", "oeuf_geant_colore", "rechauffer_colore", 4},
		{"nourrir", "oeuf_de_bebe_dino", "nourrir", 1}, {"petit_dino", "petit_dino", "", 0},
	} {
		s := campState(t, c, map[string]int{"oeuf_geant": 1})
		s.Quests = map[string]QuestProgress{"omelette": {Step: tc.step, Count: tc.count}}
		for range 2 { // stable
			Repair(&s, c)
		}
		if s.Quests["omelette"].Step != tc.want || s.Inventory[tc.item] != 1 || (tc.item != "oeuf_geant" && s.Inventory["oeuf_geant"] != 0) {
			t.Errorf("%s %d: %+v %v", tc.step, tc.count, s.Quests["omelette"], s.Inventory)
		}
	}
}
