package game

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// The energy of before the coma and its recovery are kept, 30 % at least; the other gauges wake at 20 % (retro, 2026-12-19).
func TestComaWakeEnergy(t *testing.T) {
	c, cfg := loadMini(t), config.Default()
	for _, tc := range []struct{ before, want int }{{0, 30}, {45, 75}, {90, 100}} {
		s := NewState(c, cfg, Pos{Island: "test", Row: 1, Col: 2}, noon)
		s.Vitals[content.Energie] = tc.before
		enterComa(&s, cfg, noon)
		if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "sortir_du_coma"}, noon.Add(61*time.Minute)); err != nil {
			t.Fatal(err)
		}
		if s.Vitals[content.Energie] != tc.want || s.Vitals[content.Sante] != 20 || s.Vitals[content.Faim] != 20 {
			t.Errorf("energy %d: woke with %v, want energy %d and 20 %%", tc.before, s.Vitals, tc.want)
		}
	}
}

// The daily tasks start anew at 1:00 (game time zone), not at midnight.
func TestGameDay(t *testing.T) {
	cfg := config.Default()
	if d := gameDay(cfg, paris(2026, 12, 20, 0, 59)); d != "2026-12-19" {
		t.Errorf("0:59 is of %s", d)
	}
	if d := gameDay(cfg, paris(2026, 12, 20, 1, 0)); d != "2026-12-20" {
		t.Errorf("1:00 is of %s", d)
	}
}

func TestFriendsObjective(t *testing.T) {
	c := loadData(t)
	s := NewState(c, config.Default(), Pos{Island: "shaolan"}, noon)
	s.Level = 8
	done := func() bool {
		for _, p := range Progress(&s, c) {
			if p.Objective.Kind == "friends" {
				return p.Done
			}
		}
		t.Fatal("level 8 has no friends objective")
		return false
	}
	if done() {
		t.Error("done without friends")
	}
	if s.Friends = 3; !done() {
		t.Error("not done with 3 friends")
	}
	if s.Friends, s.FriendsAll = 1, true; !done() {
		t.Error("not done with every survivor of a small server")
	}
}

// data/maj.yaml: 50 lead balls at once; one poisoned spear at a time, until the boar is dead, which opens the Razorback.
func TestUpdateRecipes(t *testing.T) {
	c, cfg := loadData(t), config.Default()
	s := NewState(c, cfg, Pos{Island: "shaolan"}, noon)
	s.Inventory = map[string]int{"livre_d_armes_6": 1, "plomb": 50, "charbon_de_bois": 10}
	if _, err := Craft(&s, c, cfg, "billes_de_plomb", 1, noon); err != nil || s.Inventory["billes_de_plomb"] != 50 || s.Inventory["plomb"] != 0 {
		t.Errorf("lead balls: %v %v", err, s.Inventory)
	}
	s.Inventory = map[string]int{"amanite_phalloide": 500, "bois": 500, "ficelle": 100, "os": 500, "lame_en_fer": 5}
	if _, err := Craft(&s, c, cfg, "lance_razorback", 1, noon); !errors.Is(err, ErrRefused) {
		t.Errorf("Razorback before the boar: %v", err)
	}
	if _, err := Craft(&s, c, cfg, "lance_empoisonnee", 1, noon); err != nil {
		t.Fatal(err)
	}
	if _, err := Craft(&s, c, cfg, "lance_empoisonnee", 1, noon); !errors.Is(err, ErrRefused) {
		t.Errorf("a second poisoned spear: %v", err)
	}
	s.Quests = map[string]QuestProgress{"la_chasse_aux_animaux_dangereux": {Done: true}}
	delete(s.Inventory, "lance_empoisonnee")
	if _, err := Craft(&s, c, cfg, "lance_empoisonnee", 1, noon); !errors.Is(err, ErrRefused) {
		t.Errorf("poisoned spear after the quest: %v", err)
	}
	if _, err := Craft(&s, c, cfg, "lance_razorback", 1, noon); err != nil {
		t.Errorf("Razorback: %v", err)
	}
}

// Objectives drawn with the amounts of before 2026-12 are drawn again, once, unless already met.
func TestOldObjectivesDrawnAgain(t *testing.T) {
	c := loadData(t)
	old := func(ap int) State {
		s := NewState(c, config.Default(), Pos{Island: "shaolan", Row: 5, Col: 5}, noon)
		s.Level, s.ObjectivesLevel, s.ObjectivesIsland, s.AP = 12, 12, "shaolan", ap
		s.Objectives, s.ObjectivesRules = []content.Objective{{Kind: "ap", Count: 191}}, 0
		return s
	}
	s := old(0)
	Repair(&s, c)
	if len(s.Objectives) < 2 || s.ObjectivesRules != objectivesRules {
		t.Fatalf("not drawn again: %v", s.Objectives)
	}
	first := s.Objectives
	s.Inventory["bois"] = 1000
	Repair(&s, c)
	if !reflect.DeepEqual(first, s.Objectives) {
		t.Errorf("drawn twice: %v then %v", first, s.Objectives)
	}
	s = old(191)
	Repair(&s, c)
	if len(s.Objectives) != 1 {
		t.Errorf("met objectives lost: %v", s.Objectives)
	}
}

func TestNewManualForOwnersOfTheOld(t *testing.T) {
	c := loadData(t)
	for created, want := range map[time.Time]int{noon: 1, time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC): 0} {
		s := NewState(c, config.Default(), Pos{Island: "shaolan", Row: 5, Col: 5}, created)
		Repair(&s, c)
		if s.Inventory["manuel_de_survie_7"] != 0 {
			t.Error("given without the 6")
		}
		s.Inventory["manuel_de_survie_6"] = 1
		Repair(&s, c)
		Repair(&s, c)
		if got := s.Inventory["manuel_de_survie_7"]; got != want {
			t.Errorf("created %v: %d manuals 7, want %d", created, got, want)
		}
	}
}
