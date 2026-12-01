package game

import (
	"maps"
	"reflect"
	"slices"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

const survie1 = "manuel_de_survie_1"

// bookBeach is a beach player whose manuel_de_survie_1 lies one cell east (E6).
func bookBeach(t *testing.T, objective bool) (*content.Content, State) {
	t.Helper()
	c := richMini(t)
	if objective {
		c.Levels[0].Objectives = append(c.Levels[0].Objectives, content.Objective{Kind: "own_item", Target: survie1, Count: 1})
	}
	s := newBeach(c)
	s.BookCells = map[string]string{survie1: "E6"}
	return c, s
}

func TestBookFoundOnItsCellWhenAskedByObjective(t *testing.T) {
	c, s := bookBeach(t, true)
	res, err := Do(&s, c, config.Default(), fixedRNG{f: 0.999}, Input{Action: "se_deplacer", Dir: "e"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if s.Inventory[survie1] != 1 || !slicesContain(res.Messages, "Vous récupérez 1 manuel de survie 1") {
		t.Fatalf("book not found: %v %q", s.Inventory, res.Messages)
	}
	// owned: never found twice
	s.Pos = beach
	if _, err := Do(&s, c, config.Default(), fixedRNG{f: 0}, Input{Action: "se_deplacer", Dir: "e"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory[survie1] != 1 {
		t.Errorf("book duplicated: %v", s.Inventory)
	}
}

func TestBookElsewhereOrGatherFindsNothing(t *testing.T) {
	c, s := bookBeach(t, true)
	for _, in := range []Input{{Action: "se_deplacer", Dir: "o"}, {Action: "ramasser_des_feuilles"}} {
		if _, err := Do(&s, c, config.Default(), fixedRNG{f: 0.999}, in, noon); err != nil {
			t.Fatal(err)
		}
	}
	if s.Inventory[survie1] != 0 {
		t.Errorf("book found off its cell: %v", s.Inventory)
	}
}

func TestBookNotAskedUsesOtherChance(t *testing.T) {
	cfg := config.Default()
	cfg.BookOtherChance = 0.25 // the mechanism; the retro value is 1 (TestBookNotAskedAlwaysFoundOnRetro)
	for _, tc := range []struct {
		name  string
		level int
		book  int
		f     float64
		found bool
	}{
		{"lucky", 1, 1, 0.2, true},
		{"unlucky", 1, 1, 0.3, false},
		{"level too low", 1, 2, 0, false},
		{"objective above level 10 is not certain", 11, 1, 0.3, false},
	} {
		c, s := bookBeach(t, false)
		it := c.Items[survie1]
		it.BookLevel = tc.book
		c.Items[survie1] = it
		s.Level = tc.level
		if tc.level > 10 {
			c.Levels = append(c.Levels, content.Level{N: tc.level, Objectives: []content.Objective{{Kind: "own_item", Target: survie1, Count: 1}}})
		}
		if _, err := Do(&s, c, cfg, fixedRNG{f: tc.f}, Input{Action: "se_deplacer", Dir: "e"}, noon); err != nil {
			t.Fatal(err)
		}
		if got := s.Inventory[survie1] == 1; got != tc.found {
			t.Errorf("%s: found %v, want %v", tc.name, got, tc.found)
		}
	}
}

// TestBookNotAskedAlwaysFoundOnRetro: on the retro the autonomous player picked up 5 books no objective asked for
// (métallurgie 1, zoologie 1, outillage 1, poterie 1, cuisine 1) on his first pass over their cells at level 9, 66 of the
// 67 land cells of Shaolan in 93 moves (2026-12-01): books.other_chance is 1, a book is found as soon as the level allows.
func TestBookNotAskedAlwaysFoundOnRetro(t *testing.T) {
	cfg := config.Default()
	if cfg.BookOtherChance != 1 {
		t.Fatalf("books.other_chance = %v, want 1 (retro)", cfg.BookOtherChance)
	}
	c, s := bookBeach(t, false)
	it := c.Items[survie1]
	it.BookLevel = 9
	c.Items[survie1] = it
	s.Level = 9
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.999}, Input{Action: "se_deplacer", Dir: "e"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory[survie1] != 1 {
		t.Errorf("book of level 9 not found at level 9: %v", s.Inventory)
	}
}

func TestBookNotFoundOnAnotherIsland(t *testing.T) {
	c, s := bookBeach(t, true)
	other := c.Islands["test"]
	other.ID, other.Start = "mokona", false
	c.Islands["mokona"] = other
	s.Pos = Pos{Island: "mokona", Row: 4, Col: 4}
	if _, err := Do(&s, c, config.Default(), fixedRNG{f: 0}, Input{Action: "se_deplacer", Dir: "e"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory[survie1] != 0 {
		t.Errorf("book found on another island: %v", s.Inventory)
	}
}

func loadReal(t *testing.T) *content.Content {
	t.Helper()
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestBookCellsStablePerPlayerOnLand(t *testing.T) {
	c := loadReal(t)
	island, row, col, err := c.StartPos()
	if err != nil {
		t.Fatal(err)
	}
	start := Pos{Island: island, Row: row, Col: col}
	cfg := config.Default()
	a := NewState(c, cfg, start, noon)
	again := NewState(c, cfg, start, noon)
	b := NewState(c, cfg, start, noon.Add(time.Nanosecond))
	if !reflect.DeepEqual(a.BookCells, again.BookCells) {
		t.Error("book cells are not stable for the same player")
	}
	if reflect.DeepEqual(a.BookCells, b.BookCells) {
		t.Error("two players share the same book cells")
	}
	books := 0
	for _, it := range c.Items {
		if it.BookLevel >= 1 {
			books++
			if _, ok := a.BookCells[it.ID]; !ok {
				t.Errorf("book %s has no cell", it.ID)
			}
		}
	}
	if len(a.BookCells) != books {
		t.Errorf("%d book cells for %d books of level >= 1", len(a.BookCells), books)
	}
	land := landCells(c, island)
	distinct := map[string]bool{}
	for id, label := range a.BookCells {
		r, col, err := content.ParseCell(label)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if tr, ok := terrainAt(c, Pos{Island: island, Row: r, Col: col}); !ok || tr.Marine {
			t.Errorf("%s on %s: not a land cell", id, label)
		}
		distinct[label] = true
	}
	if want := min(books, len(land)); len(distinct) != want {
		t.Errorf("%d distinct cells, want %d", len(distinct), want)
	}
}

func TestRepairAssignsBookCellsDeterministically(t *testing.T) {
	c := loadReal(t)
	island, row, col, _ := c.StartPos()
	s := NewState(c, config.Default(), Pos{Island: island, Row: row, Col: col}, noon)
	s.Seed, s.BookCells, s.Islands = 0, nil, nil
	s.Visited["mokona"] = []string{"B2"}
	s1, s2 := clone(s), clone(s)
	Repair(&s1, c)
	Repair(&s2, c)
	if len(s1.BookCells) == 0 || !reflect.DeepEqual(s1.BookCells, s2.BookCells) || s1.Seed == 0 || s1.Seed != s2.Seed {
		t.Errorf("repair book cells %d, seeds %d/%d", len(s1.BookCells), s1.Seed, s2.Seed)
	}
	if !reflect.DeepEqual(s1.Islands, []string{"mokona", "shaolan"}) {
		t.Errorf("islands %v", s1.Islands)
	}
	// a book removed from the content loses its cell; existing cells are kept
	kept := maps.Clone(s1.BookCells)
	s1.BookCells["livre_disparu"] = "A1"
	Repair(&s1, c)
	if !reflect.DeepEqual(s1.BookCells, kept) {
		t.Error("repair changed the book cells")
	}
	if !slices.Equal(s1.Islands, []string{"mokona", "shaolan"}) {
		t.Errorf("islands %v", s1.Islands)
	}
}
