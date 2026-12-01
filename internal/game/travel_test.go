package game

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// travelMini adds a crique (B2) to the test island and copies it as mokona, namoha, nowel (the island of Nowel) and inconnue
// with their crique at C3; the player stands on the test island's crique with 400 poissons.
func travelMini(t *testing.T) (*content.Content, State) {
	t.Helper()
	c := richMini(t)
	c.Terrains[CriqueTerrain] = content.Terrain{ID: CriqueTerrain, Name: "Crique sauvage", Source: "wiki"}
	home := c.Islands["test"]
	for _, id := range []string{"mokona", "namoha", "nowel", "inconnue"} {
		is := home
		is.ID, is.Start = id, false
		is.Special = map[string]string{"C3": CriqueTerrain}
		c.Islands[id] = is
	}
	c.Nowel.Island = "nowel" // the island of Nowel is read from the data (nowel.yaml)
	home.Special = map[string]string{"B2": CriqueTerrain, "D4": "lagon"}
	c.Islands["test"] = home
	s := newBeach(c)
	s.Pos = Pos{Island: "test", Row: 1, Col: 1}
	s.Inventory[FishResource] = 400
	return c, s
}

func dolphin(island string) Input { return Input{Action: ActionDolphin, Island: island} }

func TestDolphinRefusedLeavesStateUnchanged(t *testing.T) {
	cfg := config.Default()
	for name, setup := range map[string]func(s *State) Input{
		"not enough fish":  func(s *State) Input { s.Inventory[FishResource] = 299; return dolphin("mokona") },
		"unknown island":   func(s *State) Input { return dolphin("inconnue") },
		"namoha locked":    func(s *State) Input { s.Islands = append(s.Islands, "namoha"); return dolphin("namoha") },
		"nowel":            func(s *State) Input { s.Islands = append(s.Islands, "nowel"); return dolphin("nowel") },
		"no such island":   func(s *State) Input { return dolphin("atlantide") },
		"same island":      func(s *State) Input { return dolphin("test") },
		"no island chosen": func(s *State) Input { return dolphin("") },
		"not on a crique":  func(s *State) Input { s.Pos = beach; return dolphin("mokona") },
		"no energy":        func(s *State) Input { s.Vitals[content.Energie] = 4; return dolphin("mokona") },
		"in coma": func(s *State) Input {
			s.InComa, s.ComaUntil = true, noon.Add(time.Hour)
			return dolphin("mokona")
		},
	} {
		c, s := travelMini(t)
		in := setup(&s)
		Advance(&s, c, cfg, noon)
		before := clone(s)
		_, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, in, noon)
		refused(t, err)
		if !reflect.DeepEqual(s, before) {
			t.Errorf("%s: state changed", name)
		}
	}
}

func TestDolphinTravel(t *testing.T) {
	c, s := travelMini(t)
	cfg := config.Default()
	// the retro lists every other island with a trip, Namoha included; Nowel and islands without a trip id never
	var trips []string
	for _, tr := range DolphinTrips(&s, c, cfg) {
		trips = append(trips, fmt.Sprintf("%s %d %s %s", tr.Island, tr.Action.RetroID, tr.Action.Name, tr.Action.Image))
	}
	if want := []string{"mokona 144 Voyager vers Île de test (-300 poissons) 88511186.gif", "namoha 161 Voyager vers Île de test (-300 poissons) 15932414.gif"}; !slices.Equal(trips, want) {
		t.Errorf("trips %q, want %q", trips, want)
	}
	if got := DolphinDestinations(&s, c, cfg); !slices.Equal(got, []string{"mokona"}) {
		t.Errorf("destinations %v", got)
	}
	for id, want := range map[int]string{143: "inaho", 144: "mokona", 145: "melanah", 146: "karaho", 161: "namoha", content.BuiltinRetroIDMin: "shaolan"} {
		if got, ok := DolphinTripByRetroID(id); !ok || got != want {
			t.Errorf("a#%d: %q, want %q", id, got, want)
		}
	}
	res, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, dolphin("mokona"), noon)
	if err != nil {
		t.Fatal(err)
	}
	if s.Inventory[FishResource] != 100 || s.Vitals[content.Energie] != 95 {
		t.Errorf("fish %d, energy %d", s.Inventory[FishResource], s.Vitals[content.Energie])
	}
	if want := (Pos{Island: "mokona", Row: 2, Col: 2}); s.Pos != want || !IsVisited(&s, want) {
		t.Errorf("pos %+v, visited %v", s.Pos, s.Visited)
	}
	if !slices.Equal(s.Islands, []string{"mokona", "test"}) || len(res.Messages) == 0 {
		t.Errorf("islands %v, messages %q", s.Islands, res.Messages)
	}
	// back home: the start island is always discovered
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, dolphin("test"), noon); err == nil {
		t.Fatal("travel with 100 poissons accepted")
	}
	s.Inventory[FishResource] = 300
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, dolphin("test"), noon); err != nil {
		t.Fatal(err)
	}
	if s.Pos != (Pos{Island: "test", Row: 1, Col: 1}) || s.Inventory[FishResource] != 0 {
		t.Errorf("pos %+v, fish %d", s.Pos, s.Inventory[FishResource])
	}
	s.Pos = beach
	if len(DolphinTrips(&s, c, cfg)) != 0 {
		t.Error("dolphin listed off the crique")
	}
}

func TestDolphinDiscoveredAndNamohaOpen(t *testing.T) {
	c, s := travelMini(t)
	cfg := config.Default()
	cfg.Travel.NamohaOpen = true
	s.Islands = append(s.Islands, "inconnue", "namoha", "nowel")
	if got := DolphinDestinations(&s, c, cfg); !slices.Equal(got, []string{"inconnue", "mokona", "namoha"}) {
		t.Errorf("destinations %v", got)
	}
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, dolphin("namoha"), noon); err != nil {
		t.Fatal(err)
	}
	if s.Pos.Island != "namoha" {
		t.Errorf("pos %+v", s.Pos)
	}
}

func TestComaOnAnotherIslandWakesAtItsCrique(t *testing.T) {
	c, s := travelMini(t)
	cfg := config.Default()
	camp := Pos{Island: "test", Row: 3, Col: 4}
	s.Camp = &camp
	s.Pos = Pos{Island: "mokona", Row: 6, Col: 6}
	s.InComa, s.ComaUntil = true, noon
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, Input{Action: ActionComaExit}, noon); err != nil {
		t.Fatal(err)
	}
	if want := (Pos{Island: "mokona", Row: 2, Col: 2}); s.Pos != want {
		t.Errorf("woke at %+v, want %+v", s.Pos, want)
	}
	// at home the camp still wins
	s.Pos = Pos{Island: "test", Row: 6, Col: 6}
	s.InComa, s.ComaUntil = true, noon
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, Input{Action: ActionComaExit}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Pos != camp {
		t.Errorf("woke at %+v, want the camp", s.Pos)
	}
}

// A camp on another island is not a wake-up place: back home the crash site, else the start.
func TestComaWakeIgnoresCampOfAnotherIsland(t *testing.T) {
	c, s := travelMini(t)
	cfg := config.Default()
	camp := Pos{Island: "mokona", Row: 6, Col: 6}
	s.Camp = &camp
	s.Pos = Pos{Island: "test", Row: 6, Col: 6}
	s.InComa, s.ComaUntil = true, noon
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, Input{Action: ActionComaExit}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Pos != s.Start {
		t.Errorf("woke at %+v, want the start %+v", s.Pos, s.Start)
	}
	crash := withCrashSite(c)
	s.Pos = Pos{Island: "test", Row: 6, Col: 6}
	s.InComa, s.ComaUntil = true, noon
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, Input{Action: ActionComaExit}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Pos != crash {
		t.Errorf("woke at %+v, want the crash site %+v", s.Pos, crash)
	}
	// on the camp's island the camp wins over its crique
	s.Pos = Pos{Island: "mokona", Row: 0, Col: 0}
	s.InComa, s.ComaUntil = true, noon
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, Input{Action: ActionComaExit}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Pos != camp {
		t.Errorf("woke at %+v, want the camp %+v", s.Pos, camp)
	}
}
