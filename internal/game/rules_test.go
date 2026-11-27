package game

import (
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// gatherMany runs n gathers of action and returns the min and max quantity seen.
func gatherMany(t *testing.T, c *content.Content, cfg config.Config, action string, setup func(s *State), n int) (lo, hi int) {
	t.Helper()
	r := NewRNG(7)
	lo, hi = 1<<30, -1
	for i := 0; i < n; i++ {
		s := newBeach(c)
		if setup != nil {
			setup(&s)
		}
		res, err := Do(&s, c, cfg, r, Input{Action: action}, noon)
		if err != nil {
			t.Fatal(err)
		}
		var q int
		for _, v := range res.Found {
			q = v
		}
		lo, hi = min(lo, q), max(hi, q)
	}
	return lo, hi
}

func noBooks() config.Config {
	cfg := config.Default()
	cfg.BookFindChance = 0
	return cfg
}

func TestGatherNormalScoutZero(t *testing.T) {
	c := richMini(t)
	lo, hi := gatherMany(t, c, noBooks(), "ramasser_des_feuilles", nil, 1000)
	if lo != 1 || hi != 10 {
		t.Errorf("range [%d, %d], want [1, 10]", lo, hi)
	}
}

func TestGatherNormalScoutThirty(t *testing.T) {
	c := richMini(t)
	lo, hi := gatherMany(t, c, noBooks(), "ramasser_des_feuilles", func(s *State) { s.Aptitudes["scout"] = 30 }, 1000)
	// forum:19402.100: "avec 30 points de scout un maximum de 16"
	if hi != 16 || lo < 1 || lo > 2 {
		t.Errorf("range [%d, %d], want max 16", lo, hi)
	}
}

func TestGatherBonusOnlyOnItsResources(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	s.Aptitudes["scout"] = 30
	s.Aptitudes["maitrise_de_la_terre"] = 10
	s.Aptitudes["maitrise_de_l_eau"] = 5
	cfg := config.Default()
	for res, want := range map[string]float64{
		"feuille": 0.6, "bois": 0.6, "pierre": 0.6,
		"fruits_et_legumes": 0.2, "os": 0.2, "coquillage": 0.1, "tissu": 0,
	} {
		if got := GatherBonus(&s, c, cfg, res); !near(got, want) {
			t.Errorf("%s: bonus %v, want %v", res, got, want)
		}
	}
	s.Aptitudes["scout"] = 100
	if got := GatherBonus(&s, c, cfg, "feuille"); !near(got, cfg.GatherBonusCap) {
		t.Errorf("capped bonus %v, want %v", got, cfg.GatherBonusCap)
	}
}

func near(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }

func TestGatherHighUsesSkill(t *testing.T) {
	c := richMini(t)
	c.Items["hache_de_bucheron"] = content.Item{ID: "hache_de_bucheron", Name: "Hache", Category: "tool", Source: "guess"}
	c.Actions["couper_des_feuilles"] = content.Action{ID: "couper_des_feuilles", Name: "Couper des feuilles", Kind: "gather", Energy: 5,
		Yields: "feuille", Quantity: "high", Requires: "hache_de_bucheron", Source: "guess"}
	tr := c.Terrains["plage"]
	tr.Actions = append(tr.Actions, "couper_des_feuilles")
	c.Terrains["plage"] = tr
	own := func(s *State) { s.Inventory["hache_de_bucheron"] = 1 }
	if lo, hi := gatherMany(t, c, noBooks(), "couper_des_feuilles", own, 1000); lo != 1 || hi != 20 {
		t.Errorf("Bûcheronnage 0: range [%d, %d], want [1, 20]", lo, hi)
	}
	// Scout does not boost high quantities; Bûcheronnage 30 reaches the reported max of 60.
	lo, hi := gatherMany(t, c, noBooks(), "couper_des_feuilles", func(s *State) {
		own(s)
		s.Aptitudes["bucheronnage"] = 30
		s.Aptitudes["scout"] = 30
	}, 1000)
	if hi != 60 || lo < 3 {
		t.Errorf("Bûcheronnage 30: range [%d, %d], want max 60", lo, hi)
	}
}

func TestGatherSmall(t *testing.T) {
	c := richMini(t)
	a := c.Actions["ramasser_des_feuilles"]
	a.Quantity = "small"
	c.Actions["ramasser_des_feuilles"] = a
	if lo, hi := gatherMany(t, c, noBooks(), "ramasser_des_feuilles", nil, 500); lo != 1 || hi != 5 {
		t.Errorf("range [%d, %d], want [1, 5]", lo, hi)
	}
}

// withCrashSite adds a site_de_crash terrain at C3 of the test island.
func withCrashSite(c *content.Content) Pos {
	c.Terrains["site_de_crash"] = content.Terrain{ID: "site_de_crash", Name: "Site de crash", Source: "guess"}
	is := c.Islands["test"]
	sp := map[string]string{}
	for k, v := range is.Special {
		sp[k] = v
	}
	sp["C3"] = "site_de_crash"
	is.Special = sp
	c.Islands["test"] = is
	return Pos{Island: "test", Row: 2, Col: 2}
}

func TestComaWakeAtCrashSite(t *testing.T) {
	c := richMini(t)
	crash := withCrashSite(c)
	late := noon.Add(2 * time.Hour)
	s := comaState(c)
	s.Pos = Pos{"test", 6, 6}
	s.Vitals[content.Energie] = 3
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: ActionComaExit}, late); err != nil {
		t.Fatal(err)
	}
	want := map[content.Vital]int{content.Sante: 50, content.Faim: 50, content.Soif: 50, content.Hygiene: 50, content.Energie: 100}
	if !reflect.DeepEqual(s.Vitals, want) {
		t.Errorf("vitals %v, want %v", s.Vitals, want)
	}
	if s.Pos != crash || !IsVisited(&s, crash) {
		t.Errorf("pos %+v, want crash site %+v", s.Pos, crash)
	}

	s = comaState(c)
	camp := Pos{"test", 6, 6}
	s.Camp = &camp
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: ActionComaExit}, late); err != nil {
		t.Fatal(err)
	}
	if s.Pos != camp {
		t.Errorf("pos %+v, want camp", s.Pos)
	}
}

// withShower adds the shower action and its two first levels to the content.
func withShower(c *content.Content) {
	c.Actions["prendre_une_douche"] = content.Action{ID: "prendre_une_douche", Name: "Prendre une douche", Kind: "wash", Energy: 0,
		Requires: "douche", CampOnly: true, Vital: content.Hygiene, Min: 5, Max: 35, OncePerDay: true, GainPerLevel: 5, Source: "guess"}
	c.Items["douche"] = content.Item{ID: "douche", Name: "Douche", Category: "camp", Level: 1, Grants: "prendre_une_douche", Source: "guess"}
	c.Items["douche_fermee"] = content.Item{ID: "douche_fermee", Name: "Douche fermée", Category: "camp", Level: 2, Grants: "prendre_une_douche", Source: "guess"}
}

func TestShowerOncePerParisDay(t *testing.T) {
	c := richMini(t)
	withShower(c)
	cfg := config.Default()
	s := newBeach(c)
	s.Camp = &Pos{"test", 4, 4}
	s.Inventory["douche"] = 1
	s.Vitals[content.Hygiene] = 40
	day := paris(2026, 11, 21, 13, 30)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "prendre_une_douche"}, day); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Hygiene] != 45 || s.Vitals[content.Energie] != 100 || s.DailyDone["prendre_une_douche"] != "2026-11-21" {
		t.Errorf("hygiene %d energy %d daily %v", s.Vitals[content.Hygiene], s.Vitals[content.Energie], s.DailyDone)
	}
	if hasAction(Available(&s, c, cfg, day), "prendre_une_douche") {
		t.Error("shower still listed the same day")
	}
	before := clone(s)
	_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "prendre_une_douche"}, paris(2026, 11, 21, 23, 59))
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Error("state changed on refusal")
	}

	// After midnight in Paris, with the level-2 shower: +10.
	s.Inventory["douche_fermee"] = 1
	next := paris(2026, 11, 22, 0, 5)
	if !hasAction(Available(&s, c, cfg, next), "prendre_une_douche") {
		t.Fatal("shower not listed the next Paris day")
	}
	Advance(&s, c, cfg, next) // apply the hourly decay first
	h := s.Vitals[content.Hygiene]
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "prendre_une_douche"}, next); err != nil {
		t.Fatal(err)
	}
	if got := s.Vitals[content.Hygiene]; got != h+10 {
		t.Errorf("hygiene %d -> %d, want +10 (level 2)", h, got)
	}
}

func TestShowerUpgradeAloneGrantsAction(t *testing.T) {
	c := richMini(t)
	withShower(c)
	cfg := config.Default()
	s := newBeach(c)
	s.Camp = &Pos{"test", 4, 4}
	s.Inventory["douche_fermee"] = 1
	s.Vitals[content.Hygiene] = 40
	if !hasAction(Available(&s, c, cfg, noon), "prendre_une_douche") {
		t.Fatal("shower not listed with only the level-2 shower")
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "prendre_une_douche"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Hygiene] != 50 {
		t.Errorf("hygiene %d, want 50", s.Vitals[content.Hygiene])
	}
}

func TestDailyDoneZeroSafe(t *testing.T) {
	c := richMini(t)
	withShower(c)
	s := newBeach(c)
	s.DailyDone = nil
	s.Camp = &Pos{"test", 4, 4}
	s.Inventory["douche"] = 1
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "prendre_une_douche"}, noon); err != nil {
		t.Fatal(err)
	}
}

func TestFieldHarvestScalesWithLevel(t *testing.T) {
	c := richMini(t)
	c.Resources["fruits_et_legumes"] = content.Resource{ID: "fruits_et_legumes", Name: "Fruits et légumes", Source: "guess"}
	c.Actions["recolter_son_champ"] = content.Action{ID: "recolter_son_champ", Name: "Récolter son champ", Kind: "gather",
		Yields: "fruits_et_legumes", Quantity: "normal", Requires: "jardin", CampOnly: true, OncePerDay: true, Source: "guess"}
	c.Items["jardin"] = content.Item{ID: "jardin", Name: "Jardin", Category: "camp", Level: 1, Grants: "recolter_son_champ", Source: "guess"}
	c.Items["potager"] = content.Item{ID: "potager", Name: "Potager", Category: "camp", Level: 3, Grants: "recolter_son_champ", Source: "guess"}
	lo, hi := gatherMany(t, c, noBooks(), "recolter_son_champ", func(s *State) {
		s.Camp = &Pos{"test", 4, 4}
		s.Inventory["potager"] = 1
	}, 500)
	if lo != 3 || hi != 30 {
		t.Errorf("potager range [%d, %d], want [3, 30]", lo, hi)
	}
}

func TestCraftCostsNoEnergyByDefault(t *testing.T) {
	c := richMini(t)
	s := craftState(c)
	s.Vitals[content.Energie] = 0
	if _, err := Craft(&s, c, config.Default(), "ficelle", 2, noon); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != 0 || s.Inventory["ficelle"] != 2 {
		t.Errorf("energy %d ficelle %d", s.Vitals[content.Energie], s.Inventory["ficelle"])
	}
}
