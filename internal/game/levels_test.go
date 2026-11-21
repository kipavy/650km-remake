package game

import (
	"errors"
	"reflect"
	"testing"

	"km650/internal/content"
)

func levelContent() *content.Content {
	return &content.Content{
		Levels: []content.Level{
			{N: 1, Objectives: []content.Objective{
				{Kind: "own_camp", Count: 1},
				{Kind: "own_resource", Target: "fruit", Count: 50},
			}},
			{N: 2, Objectives: []content.Objective{
				{Kind: "equipped", Target: "hache", Count: 1},
				{Kind: "own_item", Target: "ficelle", Count: 2},
			}},
		},
		Aptitudes: map[string]content.Aptitude{
			"construction": {ID: "construction", Max: 30},
			"architecture": {ID: "architecture", Max: 30, RequiresAptitude: "construction", RequiresPoints: 15},
		},
	}
}

func levelState() State {
	return State{Level: 1, Inventory: map[string]int{}, Equipped: map[string]string{}, Aptitudes: map[string]int{}}
}

func TestProgressLevel1(t *testing.T) {
	c := levelContent()
	s := levelState()
	for _, p := range Progress(&s, c) {
		if p.Done {
			t.Errorf("%v should not be done", p)
		}
	}
	s.Camp = &Pos{}
	s.Inventory["fruit"] = 50
	ps := Progress(&s, c)
	if len(ps) != 2 {
		t.Fatalf("got %d objectives", len(ps))
	}
	for _, p := range ps {
		if !p.Done {
			t.Errorf("%v should be done", p)
		}
	}
}

func TestProgressEquippedAndNoData(t *testing.T) {
	c := levelContent()
	s := levelState()
	s.Level = 2
	s.Equipped["main"] = "hache"
	s.Inventory["ficelle"] = 1
	ps := Progress(&s, c)
	if !ps[0].Done || ps[0].Have != 1 || ps[1].Done || ps[1].Have != 1 {
		t.Errorf("progress %v", ps)
	}
	s.Level = 9
	if Progress(&s, c) != nil {
		t.Error("expected nil for level without data")
	}
}

func TestLevelUpGrantsSix(t *testing.T) {
	c := levelContent()
	s := levelState()
	s.Camp = &Pos{}
	s.Inventory["fruit"] = 50
	if err := LevelUp(&s, c); err != nil {
		t.Fatal(err)
	}
	if s.Level != 2 || s.AptitudePoints != 6 {
		t.Errorf("level %d points %d", s.Level, s.AptitudePoints)
	}
}

func TestLevelUpRefusedIncomplete(t *testing.T) {
	c := levelContent()
	s := levelState()
	before := clone(s)
	if err := LevelUp(&s, c); !errors.Is(err, ErrRefused) {
		t.Fatalf("err %v", err)
	}
	if !reflect.DeepEqual(s, before) {
		t.Error("state changed")
	}
}

func TestLevelUpRefusedNoNextLevel(t *testing.T) {
	c := levelContent()
	s := levelState()
	s.Level = 2
	s.Equipped["main"] = "hache"
	s.Inventory["ficelle"] = 2
	if err := LevelUp(&s, c); !errors.Is(err, ErrRefused) || s.Level != 2 {
		t.Errorf("err %v level %d", err, s.Level)
	}
}

func TestAllocatePrereq(t *testing.T) {
	c := levelContent()
	s := levelState()
	s.AptitudePoints = 5
	s.Aptitudes["construction"] = 14
	if err := Allocate(&s, c, "architecture", 1); !errors.Is(err, ErrRefused) {
		t.Fatalf("err %v", err)
	}
	if s.AptitudePoints != 5 || s.Aptitudes["architecture"] != 0 {
		t.Error("state changed")
	}
	s.Aptitudes["construction"] = 15
	if err := Allocate(&s, c, "architecture", 2); err != nil {
		t.Fatal(err)
	}
	if s.Aptitudes["architecture"] != 2 || s.AptitudePoints != 3 {
		t.Errorf("%v %d", s.Aptitudes, s.AptitudePoints)
	}
}

func TestAllocateOverMaxRefused(t *testing.T) {
	c := levelContent()
	s := levelState()
	s.AptitudePoints = 6
	s.Aptitudes["construction"] = 29
	if err := Allocate(&s, c, "construction", 2); !errors.Is(err, ErrRefused) {
		t.Fatalf("err %v", err)
	}
	if s.Aptitudes["construction"] != 29 || s.AptitudePoints != 6 {
		t.Error("state changed")
	}
}

func TestAllocateInvalid(t *testing.T) {
	c := levelContent()
	s := levelState()
	s.AptitudePoints = 3
	for _, tc := range []struct {
		apt string
		pts int
	}{{"construction", 0}, {"construction", 4}, {"inconnue", 1}} {
		if err := Allocate(&s, c, tc.apt, tc.pts); !errors.Is(err, ErrRefused) {
			t.Errorf("%v: err %v", tc, err)
		}
	}
}
