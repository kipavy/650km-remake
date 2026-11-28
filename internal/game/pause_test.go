package game

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

var pauseNow = time.Date(2026, 11, 21, 17, 0, 0, 0, time.UTC)

func pausedPlayer(t *testing.T) (*State, *content.Content, config.Config) {
	t.Helper()
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, cfg, Pos{Island: "test", Row: 1, Col: 2}, pauseNow)
	s.Vitals[content.Faim], s.Vitals[content.Energie] = 60, 40
	s.Inventory["fruits_et_legumes"] = 12
	return &s, c, cfg
}

func TestPauseFreezesVitals(t *testing.T) {
	s, c, cfg := pausedPlayer(t)
	if err := Pause(s, c, cfg, pauseNow); err != nil {
		t.Fatal(err)
	}
	vitals, inv, disease := cloneMap(s.Vitals), cloneMap(s.Inventory), s.Disease
	later := pauseNow.Add(3 * 24 * time.Hour)
	Advance(s, c, cfg, later)
	if !reflect.DeepEqual(s.Vitals, vitals) || !reflect.DeepEqual(s.Inventory, inv) || s.Disease != disease {
		t.Errorf("changed during the pause: %v %v", s.Vitals, s.Inventory)
	}
	if _, err := Do(s, c, cfg, NewRNG(1), Input{Action: "ramasser_des_feuilles"}, later); !errors.Is(err, ErrRefused) {
		t.Errorf("action during the pause: %v", err)
	}
	if _, err := Do(s, c, cfg, NewRNG(1), Input{Action: "se_deplacer", Dir: "e"}, later); !errors.Is(err, ErrRefused) {
		t.Errorf("move during the pause: %v", err)
	}
	if err := Allocate(s, c, cfg, AppelALAide, 1, later); !errors.Is(err, ErrRefused) {
		t.Errorf("allocate during the pause: %v", err)
	}
}

func TestPauseReturnsToCamp(t *testing.T) {
	s, c, cfg := pausedPlayer(t)
	camp := Pos{Island: "test", Row: 3, Col: 3}
	s.Camp = &camp
	if err := Pause(s, c, cfg, pauseNow); err != nil || s.Pos != camp {
		t.Fatalf("with a camp: %v %+v", err, s.Pos)
	}
	s, c, cfg = pausedPlayer(t)
	s.Pos = Pos{Island: "test", Row: 5, Col: 5}
	if err := Pause(s, c, cfg, pauseNow); err != nil || s.Pos != s.Start {
		t.Fatalf("without a camp: %v %+v", err, s.Pos)
	}
	if err := Pause(s, c, cfg, pauseNow); !errors.Is(err, ErrRefused) {
		t.Errorf("twice: %v", err)
	}
	s, c, cfg = pausedPlayer(t)
	s.InComa, s.ComaUntil = true, pauseNow.Add(time.Hour)
	if err := Pause(s, c, cfg, pauseNow); !errors.Is(err, ErrRefused) || Paused(s) {
		t.Errorf("in a coma: %v", err)
	}
}

func TestUnpauseTooEarly(t *testing.T) {
	s, c, cfg := pausedPlayer(t)
	if err := Pause(s, c, cfg, pauseNow); err != nil {
		t.Fatal(err)
	}
	until := s.PausedUntil
	before := clone(*s)
	if err := Unpause(s, cfg, until.Add(-time.Second)); !errors.Is(err, ErrRefused) {
		t.Fatalf("too early: %v", err)
	}
	if !reflect.DeepEqual(*s, before) {
		t.Fatal("a refused exit changed the state")
	}
	faim := s.Vitals[content.Faim]
	if err := Unpause(s, cfg, until); err != nil || Paused(s) {
		t.Fatalf("at PausedUntil: %v", err)
	}
	// the first hour after applies the normal decay, without catching up the 3 days
	Advance(s, c, cfg, until.Add(time.Hour))
	if want := faim - cfg.Decay[content.Faim]; s.Vitals[content.Faim] != want {
		t.Errorf("faim one hour after: %d, want %d", s.Vitals[content.Faim], want)
	}
	if s.Inventory["fruits_et_legumes"] != 12 {
		t.Errorf("spoiled during the pause: %d", s.Inventory["fruits_et_legumes"])
	}
}

func TestOldStateNoPause(t *testing.T) {
	var s State
	if err := json.Unmarshal([]byte(`{"Level":3,"Pos":{"Island":"test","Row":1,"Col":2}}`), &s); err != nil {
		t.Fatal(err)
	}
	if Paused(&s) {
		t.Fatal("an old state is in pause")
	}
	b, _ := json.Marshal(State{})
	if strings.Contains(string(b), "PausedUntil") {
		t.Error("PausedUntil written when zero")
	}
}
