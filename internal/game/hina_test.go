package game

import (
	"testing"
	"time"

	"km650/internal/content"
)

// Le mariage d'Hina.wiki: the bag, the places by the hour, the quantities, the rewards that add up.
func TestHinaWedding(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2027, 9, 20, 10, 0)
	haka := shaolanAt("D4")
	melanah := Pos{Island: "melanah", Row: 1, Col: 6}
	s := NewState(c, cfg, haka, at)
	s.Pos = haka
	do := func(id string) error {
		s.Vitals[content.Energie] = 100
		_, err := Do(&s, c, cfg, NewRNG(4), Input{Action: id}, at)
		return err
	}
	for id, a := range hinaActionsAll {
		if got, ok := WorldActionID(c, a.RetroID); !ok || got != id {
			t.Errorf("retro id %d: %q", a.RetroID, got)
		}
	}
	if err := do("hina_sac"); err != nil || s.Inventory[hinaBag] != 1 {
		t.Fatalf("bag: %v", err)
	}
	if do("hina_sac") == nil {
		t.Error("two bags from Haka")
	}
	s.Pos = melanah
	if err := do("hina_attraper"); err != nil || s.Inventory[hinaButterfly] < 80 || s.Inventory[hinaButterfly] > 120 || s.Vitals[content.Energie] != 95 {
		t.Fatalf("by hand: %v %d", err, s.Inventory[hinaButterfly])
	}
	s.Inventory["filet_a_papillons"] = 1
	if _, err := Use(&s, c, cfg, "filet_a_papillons", 1, at); err != nil {
		t.Fatal(err)
	}
	before := s.Inventory[hinaButterfly]
	if err := do("hina_attraper"); err != nil || s.Inventory[hinaButterfly]-before < 400 || s.Inventory[hinaButterfly]-before > 500 {
		t.Errorf("with the net: %v %d", err, s.Inventory[hinaButterfly]-before)
	}
	for range 3 {
		_ = do("hina_attraper")
	}
	if s.Inventory[hinaButterfly] != 1000 || do("hina_attraper") == nil {
		t.Errorf("the bag holds %d", s.Inventory[hinaButterfly])
	}
	at = at.Add(3 * time.Hour) // the afternoon: Mokona
	if hasAction(Available(&s, c, cfg, at), "hina_attraper") {
		t.Error("still on Melanah after noon")
	}
	s.Pos = haka
	if err := do("hina_donner"); err != nil || s.Hina.Given != 1000 || s.Inventory[hinaButterfly] != 0 || s.Inventory[hinaBag] != 1 {
		t.Fatalf("given: %v %+v", err, s.Hina)
	}
	rabbits := s.Inventory["pet_de_lapin"]
	s.Inventory[hinaButterfly] = 99001
	if err := do("hina_donner"); err != nil || s.Inventory["pet_de_lapin"] != rabbits+3 || s.Inventory["alcool"] != 100 || s.Inventory["tube_en_acier"] != 1 ||
		s.Inventory["veste_en_cuir"] != 1 || s.Inventory["sucre"] != 1 || s.Inventory["veste_de_l_elu"] != 0 {
		t.Errorf("100 001 butterflies: %v %v", err, s.Inventory)
	}
	s.Inventory[hinaButterfly] = 10
	if err := do("hina_donner"); err != nil || s.Inventory["pet_de_lapin"] != rabbits+3 {
		t.Errorf("a reward twice: %v", err)
	}
	s.Inventory[hinaButterfly] = 150000
	if err := do("hina_donner"); err != nil || s.Inventory["haka_menu_1"] != 1 {
		t.Errorf("250 000 butterflies: %v", err)
	}
	s.Inventory[hinaButterfly] = 10
	at = paris(2027, 10, 1, 0, 5)
	Advance(&s, c, cfg, at)
	if s.Hina != nil || s.Inventory[hinaButterfly] != 0 || hasAction(Available(&s, c, cfg, at), "hina_donner") {
		t.Error("the wedding goes on in October")
	}
}

func TestSurvivorWeekend(t *testing.T) {
	c := loadReal(t)
	if a, b := EventSurvivorMult(c, quietCfg(), noon), EventSurvivorMult(c, under("week_end_criage"), noon); a != 1 || b != 2 {
		t.Errorf("x %v without event, x %v under it", a, b)
	}
}

// forum:29833: « 160 boites d'asticots contre 1 haka menu 1 », with its surprise.
func TestHakaMenu(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	haka, at := shaolanAt("D4"), paris(2027, 3, 15, 12, 0)
	s := NewState(c, cfg, haka, at)
	s.Pos, s.Inventory[content.HakaBait] = haka, 200
	if hasAction(Available(&s, c, cfg, at.AddDate(0, 0, 5)), "haka_haka_menu_1") {
		t.Error("the menu is offered on 20 March")
	}
	do := func(id string) error {
		_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, at)
		return err
	}
	if err := do("haka_haka_menu_1"); err != nil || s.Inventory[content.HakaBait] != 40 || s.Inventory["haka_menu_1"] != 1 {
		t.Fatalf("menu: %v %v", err, s.Inventory)
	}
	if do("haka_haka_burger") == nil {
		t.Error("a burger for 40 boxes")
	}
	seen := map[string]bool{}
	for i := range 60 {
		w := clone(s)
		if _, err := Use(&w, c, cfg, "haka_menu_1", 1, at.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
		if w.Inventory["haka_burger"] != 1 || w.Inventory["haka_soda"] != 1 || w.Inventory["haka_frites"] != 1 {
			t.Fatalf("dishes: %v", w.Inventory)
		}
		surprises := 0
		for _, id := range []string{"bonnet_de_l_elu", "slip_d_angelstar", "sarbacane_etrange"} {
			if w.Inventory[id] > 0 {
				seen[id], surprises = true, surprises+1
			}
		}
		if w.AP > s.AP {
			seen["ap"], surprises = true, surprises+1
		}
		if surprises != 1 {
			t.Fatalf("%d surprises", surprises)
		}
	}
	if len(seen) != 4 {
		t.Errorf("surprises seen: %v", seen)
	}
}
