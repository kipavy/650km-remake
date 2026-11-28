package game

import (
	"sort"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

// campPlayer is a player with a camp on the spot, every book, and plenty of every resource and of the items that are not
// camp elements and have no recipe.
func campPlayer(t *testing.T, c *content.Content) State {
	t.Helper()
	s := realAtLevel(t, c, 1)
	camp := s.Pos
	s.Camp = &camp
	for id := range c.Resources {
		s.Inventory[id] = 100000
	}
	for id, it := range c.Items {
		switch {
		case it.Category == "book":
			s.Inventory[id] = 1
		case it.Category != "camp":
			s.Inventory[id] = 1000
		}
	}
	for _, a := range c.Ancients.List { // the monuments of the Ancients need 40 devotion points (4c)
		addDevotion(&s, a.ID, 40)
	}
	return s
}

// Every camp recipe is offered by the camp page (Buildable) and built by Build, through its construction id.
func TestEveryCampRecipeIsBuildable(t *testing.T) {
	c := loadReal(t)
	cfg := config.Default()
	n := 0
	for _, r := range c.Recipes {
		if c.Items[r.Item].Category != "camp" {
			continue
		}
		n++
		it := c.Items[r.Item]
		if it.BuildID <= 0 {
			t.Errorf("%s has no build_id", r.Item)
			continue
		}
		if back, ok := BuildItem(c, it.BuildID); !ok || back != r.Item {
			t.Errorf("%s: build id %d leads to %q", r.Item, it.BuildID, back)
		}
		s := campPlayer(t, c)
		if got := Buildable(&s, c); !contains(got, r.Item) {
			t.Errorf("%s is not offered by Buildable", r.Item)
		}
		res, err := Build(&s, c, cfg, r.Item, noon)
		if err != nil {
			t.Errorf("%s: Build: %v", r.Item, err)
			continue
		}
		if s.Inventory[r.Item] != 1 || res.Found[r.Item] != 1 {
			t.Errorf("%s not built", r.Item)
		}
	}
	if n < 60 {
		t.Errorf("only %d camp recipes", n)
	}
	s := campPlayer(t, c)
	if _, err := Build(&s, c, cfg, NapItem, noon); err != nil || s.Inventory[NapItem] != 1 {
		t.Errorf("hamac: %v", err)
	}
	for id, want := range map[string]int{"abri_de_fortune": 73, "recuperateur_d_eau": 75, "hamac": 405} {
		if it := c.Items[id]; it.BuildID != want || it.BuildIDSource != "retro" {
			t.Errorf("%s: build_id %d (%s), want %d (retro)", id, it.BuildID, it.BuildIDSource, want)
		}
	}
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// A book-less construction needs the book only when its recipe has one; an owned element, or an equivalent one of the
// same or a higher level, is no longer offered.
func TestBuildableRules(t *testing.T) {
	c := loadReal(t)
	s := campPlayer(t, c)
	for id, it := range c.Items {
		if it.Category == "book" {
			delete(s.Inventory, id)
		}
	}
	got := Buildable(&s, c)
	if !contains(got, "douche") || !contains(got, "jardin") || contains(got, "forge_personnelle") {
		t.Errorf("without books: %v", got)
	}
	s.Inventory["douche_fermee"] = 1 // level 2: the douche (1) is of no use, the douche en pierre (3) is
	got = Buildable(&s, c)
	if contains(got, "douche") || contains(got, "douche_fermee") || !contains(got, "douche_en_pierre") {
		t.Errorf("with a douche fermée: %v", got)
	}
	if _, err := Build(&s, c, config.Default(), "douche", noon); err == nil {
		t.Error("a lower douche was built")
	}
	if !sort.SliceIsSorted(got, func(i, j int) bool { return c.Items[got[i]].BuildID < c.Items[got[j]].BuildID }) {
		t.Error("Buildable is not sorted by construction id")
	}
}

// The douche, built, gives the camp action prendre_une_douche end to end.
func TestShowerBuiltThenUsed(t *testing.T) {
	c := loadReal(t)
	cfg := config.Default()
	s := campPlayer(t, c)
	s.Vitals[content.Hygiene] = 10
	has := func() bool {
		for _, a := range Available(&s, c, cfg, noon) {
			if a.ID == "prendre_une_douche" {
				return true
			}
		}
		return false
	}
	if has() {
		t.Fatal("douche offered before it is built")
	}
	if _, err := Build(&s, c, cfg, "douche", noon); err != nil {
		t.Fatal(err)
	}
	if !has() {
		t.Fatal("prendre_une_douche not available once the douche is built")
	}
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.5}, Input{Action: "prendre_une_douche"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Hygiene] <= 10 {
		t.Errorf("hygiene %d, not raised by the shower", s.Vitals[content.Hygiene])
	}
}

// Every objective that can be drawn targets something Craft or Build can really give.
func TestGeneratedCraftTargetsObtainable(t *testing.T) {
	c := loadReal(t)
	cfg := config.Default()
	seen := map[string]bool{}
	for _, n := range []int{9, 12, 20, 35, 60} {
		for seed := int64(1); seed <= 60; seed++ {
			s := campPlayer(t, c)
			s.Level, s.Seed = n, seed
			if seed%3 == 0 { // few books
				for id, it := range c.Items {
					if it.Category == "book" && int64(len(id))%2 == seed%2 {
						delete(s.Inventory, id)
					}
				}
			}
			for _, o := range generateObjectives(&s, c, n) {
				if o.Kind != "own_item" {
					continue
				}
				seen[o.Target] = true
				w := clone(s)
				var err error
				if c.Items[o.Target].Category == "camp" {
					_, err = Build(&w, c, cfg, o.Target, noon)
				} else {
					_, err = Craft(&w, c, cfg, o.Target, 1, noon)
				}
				if err != nil {
					t.Errorf("level %d seed %d: objective %v cannot be obtained: %v", n, seed, o, err)
				} else if w.Inventory[o.Target] < o.Count {
					t.Errorf("level %d seed %d: objective %v: got %d", n, seed, o, w.Inventory[o.Target])
				}
			}
		}
	}
	camps := 0
	for id := range seen {
		if c.Items[id].Category == "camp" {
			camps++
		}
	}
	if len(seen) == 0 || camps == 0 {
		t.Errorf("no item (%d) or camp element (%d) objective drawn: the test checks nothing", len(seen), camps)
	}
}
