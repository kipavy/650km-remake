package game

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func TestUnpauseShiftsTimers(t *testing.T) {
	s, c, cfg := pausedPlayer(t)
	diseaseEnd := pauseNow.Add(2 * time.Hour)
	buffEnd := pauseNow.Add(time.Hour)
	trapAt := pauseNow.Add(3 * time.Hour)
	for id := range c.Diseases {
		s.Disease = &ActiveDisease{ID: id, Until: diseaseEnd}
		break
	}
	if s.Disease == nil {
		t.Fatal("no disease in the mini content")
	}
	s.Buffs = []Buff{{Item: "x", Gather: map[string]float64{"bois": 0.1}, Until: buffEnd}}
	s.Traps = []Trap{{Item: "piege", Island: "test", Cell: "B3", Uses: 1, NextAt: trapAt}}
	if err := Pause(s, c, cfg, pauseNow); err != nil {
		t.Fatal(err)
	}
	if !s.PausedAt.Equal(pauseNow) {
		t.Fatalf("PausedAt = %v", s.PausedAt)
	}
	const d = 80 * time.Hour
	if err := Unpause(s, cfg, pauseNow.Add(d)); err != nil {
		t.Fatal(err)
	}
	if s.Disease == nil || !s.Disease.Until.Equal(diseaseEnd.Add(d)) {
		t.Errorf("disease: %+v", s.Disease)
	}
	if len(s.Buffs) != 1 || !s.Buffs[0].Until.Equal(buffEnd.Add(d)) {
		t.Errorf("buffs: %+v", s.Buffs)
	}
	if len(s.Traps) != 1 || !s.Traps[0].NextAt.Equal(trapAt.Add(d)) {
		t.Errorf("traps: %+v", s.Traps)
	}
	if !s.PausedAt.IsZero() || Paused(s) {
		t.Error("still paused")
	}
}

func TestPauseRefusedInRuinOrOnNowel(t *testing.T) {
	s, c, cfg := pausedPlayer(t)
	sunday := time.Date(2026, 12, 6, 12, 0, 0, 0, cfg.Location)
	s.Ruin = testRuinRun(t, c, cfg, sunday)
	if err := Pause(s, c, cfg, sunday); !errors.Is(err, ErrRefused) || Paused(s) {
		t.Errorf("in a ruin: %v", err)
	}
	if s.Ruin == nil {
		t.Error("the refused pause took the player out of the ruin")
	}
	s, c, cfg = pausedPlayer(t)
	xmas := nowelTime(t, c, cfg)
	from := s.Pos
	s.NowelFrom = &from
	if err := Pause(s, c, cfg, xmas); !errors.Is(err, ErrRefused) || Paused(s) {
		t.Errorf("on Nowel: %v", err)
	}
}

// testRuinRun gives the test island a one-cell ruin plan and returns a game of the session open at now (a Sunday),
// which advanceRuin keeps.
func testRuinRun(t *testing.T, c *content.Content, cfg config.Config, now time.Time) *RuinRun {
	t.Helper()
	w := WorldAt(c, cfg, now)
	if !w.RuinsOpen {
		t.Fatalf("the ruins are closed on %v", now)
	}
	if c.Ruins.Plans == nil {
		c.Ruins.Plans = map[string]content.RuinPlan{}
	}
	c.Ruins.Plans["test"] = content.RuinPlan{Island: "test", Cells: []content.RuinCell{{Cell: content.RuinEntrance, Kind: content.RuinShortcut}}}
	return &RuinRun{Island: "test", Cell: content.RuinEntrance, Session: w.RuinSession}
}

// nowelTime makes the test island the island of Nowel and returns an instant of the Nowel season.
func nowelTime(t *testing.T, c *content.Content, cfg config.Config) time.Time {
	t.Helper()
	c.Nowel.Island = "test"
	xmas := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	if !WorldAt(c, cfg, xmas).NowelOpen {
		t.Fatal("Nowel is not open on 24 December")
	}
	return xmas
}

func TestTradeRefusedInRuinOrOnNowel(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	sunday := time.Date(2026, 12, 6, 12, 0, 0, 0, cfg.Location)
	run := func() *RuinRun { return testRuinRun(t, c, cfg, sunday) }
	for name, edit := range map[string]func(a, b *State){
		"ruin A":  func(a, b *State) { a.Ruin = run() },
		"ruin B":  func(a, b *State) { b.Ruin = run() },
		"nowel A": func(a, b *State) { p := a.Pos; a.NowelFrom = &p },
		"nowel B": func(a, b *State) { p := b.Pos; b.NowelFrom = &p },
	} {
		now := sunday
		if name[:5] == "nowel" {
			now = nowelTime(t, c, cfg)
		}
		a, b := tradePair(t, now)
		edit(a, b)
		ca, cb := clone(*a), clone(*b)
		if _, _, err := ApplyTrade(a, b, c, cfg, map[string]int{"bois": 1}, nil, now); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(*a, ca) || !reflect.DeepEqual(*b, cb) {
			t.Errorf("%s: a state changed", name)
		}
	}
}
