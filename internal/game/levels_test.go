package game

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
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
			"construction": {ID: "construction", Name: "Construction", Max: 30},
			"architecture": {ID: "architecture", Max: 30, Requires: map[string]int{"construction": 15}},
			"bivouac":      {ID: "bivouac", Name: "Bivouac", Max: 30},
			"scout":        {ID: "scout", Name: "Scout", Max: 30},
			"logistique":   {ID: "logistique", Name: "Logistique", Max: 30, Requires: map[string]int{"bivouac": 30, "scout": 15}},
		},
	}
}

func levelState() State {
	return NewState(nil, config.Default(), Pos{}, noon)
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
	s.Inventory["fruit"] = 50 // the stock does not count: the fruit must be gathered during the level
	if ps := Progress(&s, c); ps[1].Done || ps[1].Have != 0 {
		t.Errorf("stock counted: %v", ps[1])
	}
	addGathered(&s, "fruit", 50)
	s.Inventory["fruit"] = 0 // and what was gathered stays counted once eaten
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
	s.Inventory["hache"] = 1
	s.Inventory["ficelle"] = 1
	ps := Progress(&s, c)
	if !ps[0].Done || ps[0].Have != 1 || ps[1].Done || ps[1].Have != 1 {
		t.Errorf("progress %v", ps)
	}
	s.Level = 9
	if n := len(Progress(&s, c)); n < 2 || n > 6 {
		t.Errorf("level beyond the data: %d generated objectives", n)
	}
	if Progress(&s, &content.Content{}) != nil {
		t.Error("expected nil without level data")
	}
}

func TestLevelUpGrantsSix(t *testing.T) {
	c := levelContent()
	s := levelState()
	s.Camp = &Pos{}
	addGathered(&s, "fruit", 50)
	if err := LevelUp(&s, c, config.Default(), noon); err != nil {
		t.Fatal(err)
	}
	if s.Level != 2 || s.AptitudePoints != 6 {
		t.Errorf("level %d points %d", s.Level, s.AptitudePoints)
	}
	if s.GatheredLevel != 2 || gathered(&s, "fruit") != 0 {
		t.Errorf("counter not reset on level-up: level %d %v", s.GatheredLevel, s.Gathered)
	}
}

func TestLevelUpRefusedIncomplete(t *testing.T) {
	c := levelContent()
	s := levelState()
	before := clone(s)
	if err := LevelUp(&s, c, config.Default(), noon); !errors.Is(err, ErrRefused) {
		t.Fatalf("err %v", err)
	}
	if !reflect.DeepEqual(s, before) {
		t.Error("state changed")
	}
}

func TestLevelUpRefusedNoNextLevel(t *testing.T) {
	c := levelContent()
	c.Levels = c.Levels[:0:0]
	s := levelState()
	s.Level = 2
	s.Equipped["main"] = "hache"
	s.Inventory["ficelle"] = 2
	if err := LevelUp(&s, c, config.Default(), noon); !errors.Is(err, ErrRefused) || s.Level != 2 {
		t.Errorf("err %v level %d", err, s.Level)
	}
}

func TestAllocatePrereq(t *testing.T) {
	c := levelContent()
	s := levelState()
	s.AptitudePoints = 5
	s.Aptitudes["construction"] = 14
	if err := Allocate(&s, c, config.Default(), "architecture", 1, noon); !errors.Is(err, ErrRefused) {
		t.Fatalf("err %v", err)
	}
	if err := Allocate(&s, c, config.Default(), "architecture", 1, noon); !strings.Contains(err.Error(), "15 points en Construction") {
		t.Errorf("prerequisite not shown by name: %v", err)
	}
	if s.AptitudePoints != 5 || s.Aptitudes["architecture"] != 0 {
		t.Error("state changed")
	}
	s.Aptitudes["construction"] = 15
	if err := Allocate(&s, c, config.Default(), "architecture", 2, noon); err != nil {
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
	if err := Allocate(&s, c, config.Default(), "construction", 2, noon); !errors.Is(err, ErrRefused) {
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
		if err := Allocate(&s, c, config.Default(), tc.apt, tc.pts, noon); !errors.Is(err, ErrRefused) {
			t.Errorf("%v: err %v", tc, err)
		}
	}
}

func TestLevelUpAdvancesFirst(t *testing.T) {
	c := levelContent()
	c.Resources = map[string]content.Resource{"fruit": {ID: "fruit", Consumable: true, SpoilPerDay: 5}}
	cfg := config.Default()
	s := NewState(c, cfg, Pos{}, paris(2026, 11, 21, 23, 0))
	s.Camp = &Pos{}
	addGathered(&s, "fruit", 50)
	s.Inventory["fruit"] = 55
	if err := LevelUp(&s, c, cfg, paris(2026, 11, 22, 0, 30)); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["fruit"] != 50 || s.LastDay != "2026-11-22" {
		t.Errorf("fruit %d lastDay %s", s.Inventory["fruit"], s.LastDay)
	}
}

func TestLevelUpAndAllocateRefusedInComa(t *testing.T) {
	c := levelContent()
	cfg := config.Default()
	s := levelState()
	s.Camp = &Pos{}
	s.Inventory["fruit"] = 50
	s.AptitudePoints = 6
	s.InComa, s.ComaUntil = true, noon.Add(time.Hour)
	before := clone(s)
	if err := LevelUp(&s, c, cfg, noon); !errors.Is(err, ErrRefused) {
		t.Errorf("level up in coma: %v", err)
	}
	if err := Allocate(&s, c, cfg, "construction", 1, noon); !errors.Is(err, ErrRefused) {
		t.Errorf("allocate in coma: %v", err)
	}
	if !reflect.DeepEqual(s, before) {
		t.Error("state changed")
	}
}

func TestAllocateEveryPrereqRequired(t *testing.T) {
	c := levelContent()
	s := levelState()
	s.AptitudePoints = 5
	s.Aptitudes["bivouac"] = 30
	s.Aptitudes["scout"] = 14
	err := Allocate(&s, c, config.Default(), "logistique", 1, noon)
	if !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "15 points en Scout") || strings.Contains(err.Error(), "Bivouac") {
		t.Fatalf("err %v", err)
	}
	s.Aptitudes["bivouac"], s.Aptitudes["scout"] = 0, 0
	err = Allocate(&s, c, config.Default(), "logistique", 1, noon)
	if err == nil || !strings.Contains(err.Error(), "30 points en Bivouac, 15 points en Scout") {
		t.Fatalf("err %v", err)
	}
	s.Aptitudes["bivouac"], s.Aptitudes["scout"] = 30, 15
	if err := Allocate(&s, c, config.Default(), "logistique", 1, noon); err != nil || s.Aptitudes["logistique"] != 1 {
		t.Fatalf("err %v aptitudes %v", err, s.Aptitudes)
	}
}
