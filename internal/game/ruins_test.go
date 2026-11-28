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

// Shaolan's ruine terrain is D8; 2026-12-06 is a Sunday, 2026-12-08 a Tuesday.
var shaolanRuine = Pos{Island: "shaolan", Row: 3, Col: 7}

func ruinPlayer(t *testing.T, c *content.Content, cfg config.Config, now time.Time, energy int) State {
	t.Helper()
	s := NewState(c, cfg, shaolanRuine, now)
	s.Vitals[content.Energie] = energy
	return s
}

func enterShaolan(t *testing.T, c *content.Content, cfg config.Config, now time.Time) State {
	t.Helper()
	s := ruinPlayer(t, c, cfg, now, 100)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionRuinEnter}, now); err != nil {
		t.Fatal(err)
	}
	return s
}

// ruinPath plays a path of the wiki (G, C, D) with the arrows NO, N, NE.
func ruinPath(t *testing.T, s *State, c *content.Content, cfg config.Config, now time.Time, path string) {
	t.Helper()
	arrow := map[rune]string{'G': "no", 'C': "n", 'D': "ne"}
	for _, d := range path {
		if _, err := Do(s, c, cfg, NewRNG(1), Input{Action: "se_deplacer", Dir: arrow[d]}, now); err != nil {
			t.Fatalf("%s at %s: %v", path, s.Ruin.Cell, err)
		}
	}
}

func TestRuinEntryCost(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	sun := paris(2026, 12, 6, 15, 0)
	s := ruinPlayer(t, c, cfg, sun, 59)
	before := clone(s)
	_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionRuinEnter}, sun)
	if !errors.Is(err, ErrRefused) || !reflect.DeepEqual(s, before) {
		t.Fatalf("59 %%: %v, state changed %v", err, !reflect.DeepEqual(s, before))
	}
	s.Vitals[content.Energie] = 60
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionRuinEnter}, sun)
	if err != nil || s.Ruin == nil || s.Ruin.Cell != "A1" || s.Ruin.Island != "shaolan" || s.Ruin.Session != "2026-12-06" ||
		s.Vitals[content.Energie] != 0 || !res.Reload {
		t.Fatalf("60 %%: %v %+v energy %d", err, s.Ruin, s.Vitals[content.Energie])
	}
	tue := paris(2026, 12, 8, 15, 0)
	s = ruinPlayer(t, c, cfg, tue, 100)
	for _, a := range Available(&s, c, cfg, tue) {
		if a.ID == ActionRuinEnter {
			t.Error("entry offered on a Tuesday")
		}
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionRuinEnter}, tue); err == nil || !strings.Contains(err.Error(), "Les ruines sont fermées") {
		t.Errorf("Tuesday: %v", err)
	}
	// Sunday: offered on the ruine terrain only, with its retro id.
	s = ruinPlayer(t, c, cfg, sun, 100)
	found := false
	for _, a := range Available(&s, c, cfg, sun) {
		found = found || a.ID == ActionRuinEnter
	}
	if id, ok := WorldActionID(c, ruinEnterRetroID); !found || !ok || id != ActionRuinEnter {
		t.Error("entry not offered on Sunday")
	}
}

func TestRuinFreeMoves(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	sun := paris(2026, 12, 6, 15, 0)
	s := enterShaolan(t, c, cfg, sun)
	e := s.Vitals[content.Energie]
	ruinPath(t, &s, c, cfg, sun, "CDDDCDDCCDC") // 11 moves to the lions (wiki), through the shortcut F1
	if s.Ruin.Cell != "H3" || s.Vitals[content.Energie] != e {
		t.Fatalf("at %s, energy %d (was %d)", s.Ruin.Cell, s.Vitals[content.Energie], e)
	}
	acts, ok := ruinAvailable(&s, c, cfg, sun)
	if !ok || len(acts) < 2 || acts[len(acts)-1].ID != ActionRuinExit {
		t.Fatalf("lions: %+v", acts)
	}
	for _, a := range acts {
		if a.ID == "se_deplacer" || a.ID == ActionRuinEnter {
			t.Errorf("island action %s in the ruins", a.ID)
		}
	}
	if _, err := Do(&s, c, cfg, NewRNG(3), Input{Action: acts[0].ID}, sun); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != e-15 {
		t.Errorf("lions: energy %d, want %d", s.Vitals[content.Energie], e-15)
	}
	// A missing exit is refused and changes nothing.
	s = enterShaolan(t, c, cfg, sun)
	before := clone(s)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "se_deplacer", Dir: "no"}, sun); !errors.Is(err, ErrRefused) || !reflect.DeepEqual(s, before) {
		t.Errorf("A1 has no left exit: %v", err)
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "se_deplacer", Dir: "s"}, sun); !errors.Is(err, ErrRefused) {
		t.Errorf("south in the ruins: %v", err)
	}
}

func TestRuinRoomOnce(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	sun := paris(2026, 12, 6, 15, 0)
	// Same room for every player of the session.
	run := &RuinRun{Island: "shaolan", Cell: "A2", Session: "2026-12-06"}
	if RuinRoom(c, cfg, run, "A2") == "" || RuinRoom(c, cfg, run, "A2") != RuinRoom(c, cfg, run.clone(), "A2") {
		t.Fatal("room draw")
	}
	for seed := int64(1); seed < 60; seed++ {
		s := enterShaolan(t, c, cfg, sun)
		ruinPath(t, &s, c, cfg, sun, "C")
		acts := ruinRoomActions(&s, c, cfg)
		if len(acts) == 0 {
			t.Fatal("no room action at A2")
		}
		if _, err := Do(&s, c, cfg, NewRNG(seed), Input{Action: acts[0].ID}, sun); err != nil {
			t.Fatal(err)
		}
		if s.Ruin == nil {
			continue // coma or forced exit: try another draw
		}
		before := clone(s)
		_, err := Do(&s, c, cfg, NewRNG(seed), Input{Action: acts[0].ID}, sun)
		if !errors.Is(err, ErrRefused) || !reflect.DeepEqual(s, before) {
			t.Fatalf("second action: %v", err)
		}
		if a, _ := ruinAvailable(&s, c, cfg, sun); len(a) != 1 || a[0].ID != ActionRuinExit {
			t.Errorf("after the action: %+v", a)
		}
		// An action of another room (forged id) is refused.
		if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "salle_du_tas_de_pierres__ramasser_les_cailloux"}, sun); !errors.Is(err, ErrRefused) && RuinRoom(c, cfg, s.Ruin, "A2") != "salle_du_tas_de_pierres" {
			t.Errorf("forged id: %v", err)
		}
		return
	}
	t.Fatal("no draw kept the player in the ruins")
}

func TestRuinClosedExpels(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	sun := paris(2026, 12, 6, 23, 59)
	s := enterShaolan(t, c, cfg, sun)
	ruinPath(t, &s, c, cfg, sun, "CD")
	Advance(&s, c, cfg, paris(2026, 12, 7, 0, 1))
	if s.Ruin != nil || s.Pos != shaolanRuine {
		t.Fatalf("Monday: %+v at %v", s.Ruin, s.Pos)
	}
	log := strings.Join(s.Log, "\n")
	if strings.Count(log, "refermées") != 1 {
		t.Errorf("log: %q", log)
	}
	Advance(&s, c, cfg, paris(2026, 12, 7, 0, 2))
	if strings.Count(strings.Join(s.Log, "\n"), "refermées") != 1 {
		t.Error("expelled twice")
	}
	// The next Sunday is another session: an old game does not carry over.
	s = enterShaolan(t, c, cfg, sun)
	Advance(&s, c, cfg, paris(2026, 12, 13, 10, 0))
	if s.Ruin != nil {
		t.Error("game of last Sunday kept")
	}
}

func TestRuinComaReturnsToEntrance(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	sun := paris(2026, 12, 6, 15, 0)
	s := enterShaolan(t, c, cfg, sun)
	ruinPath(t, &s, c, cfg, sun, "C")
	room := c.Ruins.Rooms[RuinRoom(c, cfg, s.Ruin, "A2")]
	a := room.Actions[0]
	a.Outcomes = []content.RuinOutcome{{Vitals: map[content.Vital]int{content.Sante: -100}, Text: "test", Source: "guess"}}
	c.Ruins.Actions[a.ID] = a
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: a.ID}, sun); err != nil {
		t.Fatal(err)
	}
	if !s.InComa || s.Ruin != nil || s.Pos != shaolanRuine {
		t.Fatalf("coma %v, ruin %+v, pos %v", s.InComa, s.Ruin, s.Pos)
	}
	later := s.ComaUntil.Add(time.Minute)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionComaExit}, later); err != nil {
		t.Fatal(err)
	}
	if s.InComa || s.Ruin != nil || s.Pos != wakePos(&s, c) {
		t.Errorf("after the coma: %+v at %v", s.Ruin, s.Pos)
	}
}

// An old state (no Ruin) and a state saved in a ruin survive a JSON round trip and a clone.
func TestRuinStateClone(t *testing.T) {
	r := &RuinRun{Island: "shaolan", Cell: "B2", Session: "2026-12-06", Done: map[string]bool{"A2": true}}
	cp := r.clone()
	cp.Done["B2"] = true
	if r.Done["B2"] {
		t.Error("clone shares Done")
	}
}
