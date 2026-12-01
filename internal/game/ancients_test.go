package game

import (
	"errors"
	"slices"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

// statuePlayer is a player of the real data on the statue of the Ancient of island, with the Journal des Anciens, at
// helpLevel (« Proposer son aide » is open).
func statuePlayer(t *testing.T, c *content.Content, cfg config.Config, island string) State {
	t.Helper()
	now := paris(2026, 11, 10, 12, 0)
	s := NewState(c, cfg, Pos{Island: island}, now)
	statue(t, c, &s, island)
	s.Inventory = map[string]int{AddonItem: 1}
	s.Level = helpLevel
	return s
}

// The statue of Shaolan (C2) is hidden without the journal or below statueLevel: the cell is the jungle of the retro
// (« Jungle (C-2) », levels 1 to 3). With the journal it is the statue, with the actions of the ruins (forum:57969 #11,
// level 96); « Proposer son aide » waits for level 100 (purchase screen of the journal).
func TestStatueSeenWithJournal(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	now := paris(2026, 11, 10, 12, 0)
	sh, _ := c.Ancients.Ancient("shaolan")
	for _, tc := range []struct {
		level   int
		journal bool
		terrain string
		help    bool
	}{
		{1, true, "jungle", false}, {statueLevel - 1, true, "jungle", false}, {50, false, "jungle", false},
		{statueLevel, true, statueTerrain, false}, {96, true, statueTerrain, false}, {helpLevel, true, statueTerrain, true},
	} {
		s := statuePlayer(t, c, cfg, "shaolan")
		s.Level = tc.level
		if !tc.journal {
			s.Inventory = map[string]int{}
		}
		if t2, _ := PlayerTerrainAt(&s, c, s.Pos); t2.ID != tc.terrain {
			t.Errorf("level %d journal %v: terrain %q, want %q", tc.level, tc.journal, t2.ID, tc.terrain)
		}
		var ids []string
		for _, a := range Available(&s, c, cfg, now) {
			ids = append(ids, a.ID)
		}
		if got := slices.Contains(ids, sh.Help.ID); got != tc.help {
			t.Errorf("level %d journal %v: help %v in %v", tc.level, tc.journal, got, ids)
		}
		if tc.terrain == statueTerrain && (!slices.Contains(ids, "chercher_des_survivants") || !slices.Contains(ids, "fouiller_les_lieux")) {
			t.Errorf("level %d: statue actions %v", tc.level, ids)
		}
		if tc.terrain == "jungle" && !slices.Contains(ids, "ramasser_du_bois") {
			t.Errorf("level %d journal %v: jungle actions %v", tc.level, tc.journal, ids)
		}
	}
}

func statue(t *testing.T, c *content.Content, s *State, island string) {
	t.Helper()
	for r := 0; r < 9; r++ {
		for col := 0; col < 9; col++ {
			if id, _ := c.CellTerrain(island, r, col); id == statueTerrain {
				s.Pos = Pos{Island: island, Row: r, Col: col}
				return
			}
		}
	}
	t.Fatalf("no statue on %s", island)
}

func TestJournalHalvesObjectives(t *testing.T) {
	s := State{Level: 11, Inventory: map[string]int{AddonItem: 1}}
	objs := []content.Objective{{Kind: "own_resource", Target: "bois", Count: 300}, {Kind: "ap", Count: 25}, {Kind: "kill", Target: "loup", Count: 3}, {Kind: "own_item", Target: "hache", Count: 1}}
	got := journalObjectives(&s, objs)
	if got[0].Count != 150 || got[1].Count != 13 || got[2].Count != 2 || got[3].Count != 1 {
		t.Errorf("level 11: %+v", got)
	}
	if objs[0].Count != 300 {
		t.Error("stored objectives changed")
	}
	if again := journalObjectives(&s, objs); again[0].Count != 150 {
		t.Error("halved twice")
	}
	s.Level = 10
	if got := journalObjectives(&s, objs); got[0].Count != 300 {
		t.Errorf("level 10: %+v", got)
	}
	s.Level, s.Inventory = 11, map[string]int{}
	if got := journalObjectives(&s, objs); got[0].Count != 300 {
		t.Error("halved without the Journal")
	}
}

func TestOfferingPoints(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	now := paris(2026, 11, 10, 12, 0)
	s := statuePlayer(t, c, cfg, "mokona")
	mok, _ := c.Ancients.Ancient("mokona")
	s.Devotion = map[string]int{mok.Enemies[0]: 1, mok.Enemies[1]: 5}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: mok.Help.ID}, now); err != nil {
		t.Fatal(err)
	}
	if s.Offering == nil || s.Offering.Ancient != "mokona" || len(s.Offering.Needs) == 0 {
		t.Fatalf("offering %+v", s.Offering)
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: mok.Offer.ID}, now); !errors.Is(err, ErrRefused) {
		t.Errorf("offering without the resources: %v", err)
	}
	for id, q := range s.Offering.Needs {
		s.Inventory[id] = q
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: mok.Offer.ID}, now); err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"mokona": 2, mok.Allies[0]: 1, mok.Allies[1]: 1, mok.Enemies[0]: 0, mok.Enemies[1]: 3}
	for id, n := range want {
		if s.Devotion[id] != n {
			t.Errorf("%s: %d points, want %d", id, s.Devotion[id], n)
		}
	}
	if s.Offering != nil || s.Inventory["viande"] != 0 {
		t.Errorf("after the offering: %+v %v", s.Offering, s.Inventory)
	}
	// With the monument: +5.
	s.Inventory[mok.Monument] = 1
	Do(&s, c, cfg, NewRNG(1), Input{Action: mok.Help.ID}, now)
	for id, q := range s.Offering.Needs {
		s.Inventory[id] = q
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: mok.Offer.ID}, now); err != nil || s.Devotion["mokona"] != 7 {
		t.Errorf("with the monument: %d, %v", s.Devotion["mokona"], err)
	}
}

func TestOneOfferingAtATime(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	now := paris(2026, 11, 10, 12, 0)
	s := statuePlayer(t, c, cfg, "mokona")
	mok, _ := c.Ancients.Ancient("mokona")
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: mok.Help.ID}, now); err != nil {
		t.Fatal(err)
	}
	statue(t, c, &s, "shaolan")
	sh, _ := c.Ancients.Ancient("shaolan")
	if !slices.Contains(actionIDs(Available(&s, c, cfg, now)), sh.Help.ID) {
		t.Fatal("no help on the statue of Shaolan")
	}
	before := s.Offering.clone()
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: sh.Help.ID}, now); !errors.Is(err, ErrRefused) || s.Offering.Ancient != before.Ancient {
		t.Errorf("second offering: %v, %+v", err, s.Offering)
	}
}

func TestPrayerIdol(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	now := paris(2026, 11, 10, 12, 0)
	s := statuePlayer(t, c, cfg, "shaolan")
	camp := s.Pos
	s.Camp = &camp
	sh, _ := c.Ancients.Ancient("shaolan")
	if slices.Contains(actionIDs(Available(&s, c, cfg, now)), sh.Prayer.ID) {
		t.Error("prayer without the monument")
	}
	s.Inventory[sh.Monument] = 1
	s.Devotion = map[string]int{"shaolan": 24}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: sh.Prayer.ID}, now); !errors.Is(err, ErrRefused) {
		t.Errorf("24 points: %v", err)
	}
	s.Devotion["shaolan"] = 25
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: sh.Prayer.ID}, now); err != nil || s.Inventory[sh.Idol] != 1 || s.Devotion["shaolan"] != 0 {
		t.Fatalf("prayer: %v %v %v", err, s.Inventory, s.Devotion)
	}
	if _, err := Use(&s, c, cfg, sh.Idol, 1, now); err != nil || s.Aptitudes["symbiose"] != 1 {
		t.Errorf("idol: %v %v", err, s.Aptitudes)
	}
	// Symbiose gathers more wood (guess: 0.02 per point).
	if b := ancientGatherBonus(&s, c, cfg, "bois"); b != 0.02 {
		t.Errorf("bonus %v", b)
	}
}

func TestMonumentNeeds40(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	now := paris(2026, 11, 10, 12, 0)
	s := statuePlayer(t, c, cfg, "shaolan")
	camp := s.Pos
	s.Camp = &camp
	s.Inventory = map[string]int{"journal_des_anciens": 1, "bois": 500, "feuille": 500, "fruits_et_legumes": 500, "abri_de_fortune": 1}
	s.Devotion = map[string]int{"shaolan": 39}
	if _, err := Build(&s, c, cfg, "monument_de_shaolan", now); !errors.Is(err, ErrRefused) || s.Inventory["bois"] != 500 {
		t.Errorf("39 points: %v", err)
	}
	s.Devotion["shaolan"] = 40
	if _, err := Build(&s, c, cfg, "monument_de_shaolan", now); err != nil || s.Inventory["monument_de_shaolan"] != 1 {
		t.Errorf("40 points: %v", err)
	}
}

func TestInstinctPredateur(t *testing.T) {
	c := loadData(t)
	s := State{Aptitudes: map[string]int{"instinct_predateur": 3}, Vitals: map[content.Vital]int{}}
	if a, d, h := ancientCombatBonus(&s, c); a != 3 || d != 0 || h != 3 {
		t.Errorf("bonus %d %d %d", a, d, h)
	}
}
