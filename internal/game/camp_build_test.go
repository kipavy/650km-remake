package game

import (
	"slices"
	"sort"
	"strings"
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

// campReady gives the player every aptitude at its maximum and the element of each base chain at level (an abri de
// fortune at least), but for the chain of skip: the conditions of every camp element are met.
func campReady(s *State, c *content.Content, level int, skip string) {
	if s.Aptitudes == nil {
		s.Aptitudes = map[string]int{}
	}
	for id, a := range c.Aptitudes {
		s.Aptitudes[id] = a.Max
	}
	for id, it := range c.Items {
		if !it.CampBase || it.EvolvesFrom != "" || chainRoot(c, skip) == id {
			continue
		}
		e := id
		for c.Items[e].Level < level && c.Items[e].EvolvesTo != "" {
			e = c.Items[e].EvolvesTo
		}
		s.Inventory[e] = 1
	}
}

// Every camp recipe is obtained from the camp page, through its construction id: the first element of a chain is
// offered by Buildable and built by Build, the next ones by Evolve from the previous one.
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
		campReady(&s, c, 4, r.Item)
		if it.EvolvesFrom != "" {
			s.Inventory[it.EvolvesFrom] = 1
			if got := Evolvable(&s, c, it.EvolvesFrom); got != r.Item {
				t.Errorf("%s: Evolvable(%s) = %q", r.Item, it.EvolvesFrom, got)
			}
			if contains(Buildable(&s, c, config.Default()), r.Item) {
				t.Errorf("%s is offered by Buildable, but evolves from %s", r.Item, it.EvolvesFrom)
			}
			res, err := Evolve(&s, c, cfg, it.EvolvesFrom, noon)
			if err != nil {
				t.Errorf("%s: Evolve: %v", r.Item, err)
				continue
			}
			if s.Inventory[r.Item] != 1 || s.Inventory[it.EvolvesFrom] != 0 || res.Found[r.Item] != 1 {
				t.Errorf("%s not evolved", r.Item)
			}
			continue
		}
		if got := Buildable(&s, c, config.Default()); !contains(got, r.Item) {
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
	for id, want := range map[string]int{"abri_de_fortune": 73, "recuperateur_d_eau": 75, "hamac": 405, "abri_en_bois": 78, "douche_fermee": 195, "recuperateur_d_eau_propre": 196} {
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

// The constructions offered follow the retro captures: the abri de fortune and the hamac alone without camp element
// (crawl-jeu_campement.html), then, the abri and the hamac built, the first element of the seven other chains
// (…2026-11-28T18-22-26-220Z-goto-jeu_campement.html, alphabetical order). A built element leaves the list with its chain.
func TestBuildableRules(t *testing.T) {
	c := loadReal(t)
	s := campPlayer(t, c)
	got := Buildable(&s, c, config.Default())
	if want := []string{"abri_de_fortune", "hamac"}; !slices.Equal(got, want) {
		t.Errorf("without camp element: %v, want %v (books owned or not)", got, want)
	}
	if _, err := Build(&s, c, config.Default(), "douche", noon); err == nil || !strings.Contains(err.Error(), "abri de fortune") {
		t.Errorf("douche built before the abri de fortune: %v", err)
	}
	for id, it := range c.Items {
		if it.Category == "book" {
			delete(s.Inventory, id)
		}
	}
	s.Inventory["abri_de_fortune"], s.Inventory["hamac"] = 1, 1
	got = Buildable(&s, c, config.Default())
	want := []string{"barriere_en_bois", "digue_de_retenue", "douche", "muret_de_pierre", "protege_feu", "recuperateur_d_eau", "toit_de_feuilles"}
	if !slices.Equal(got, want) {
		t.Errorf("after the abri de fortune: %v, want %v", got, want)
	}
	s.Inventory["douche_fermee"] = 1 // an element of the chain owned: the chain leaves the list
	got = Buildable(&s, c, config.Default())
	if contains(got, "douche") || contains(got, "douche_fermee") || contains(got, "douche_en_pierre") {
		t.Errorf("with a douche fermée: %v", got)
	}
	if _, err := Build(&s, c, config.Default(), "douche", noon); err == nil {
		t.Error("a lower douche was built")
	}
	if _, err := Build(&s, c, config.Default(), "douche_en_pierre", noon); err == nil {
		t.Error("a douche en pierre was built without evolving")
	}
	s.Aptitudes = map[string]int{"maitrise_de_la_terre": 1} // the wiki condition of the jardin
	if got := Buildable(&s, c, config.Default()); !contains(got, "jardin") {
		t.Errorf("jardin not offered with Maîtrise de la Terre 1: %v", got)
	}
	if !sort.StringsAreSorted(got) {
		t.Error("Buildable is not in alphabetical order (retro campement.html)")
	}
}

// Evolve takes the recipe of the next element and replaces the owned one; it refuses without the ingredients, without
// the element, at the end of a chain, and when the wiki conditions of the next level are not met.
func TestEvolve(t *testing.T) {
	c := loadReal(t)
	cfg := config.Default()
	s := campPlayer(t, c)
	s.Inventory["abri_de_fortune"] = 1
	bois := s.Inventory["bois"]
	res, err := Evolve(&s, c, cfg, "abri_de_fortune", noon)
	if err != nil {
		t.Fatal(err)
	}
	if s.Inventory["abri_de_fortune"] != 0 || s.Inventory["abri_en_bois"] != 1 || s.Inventory["bois"] != bois-100 {
		t.Errorf("after Evolve: abri %d, abri en bois %d, bois %d (was %d)", s.Inventory["abri_de_fortune"], s.Inventory["abri_en_bois"], s.Inventory["bois"], bois)
	}
	if len(res.Messages) != 1 || res.Messages[0] != "Vous avez fabriqué 1 abri en bois" {
		t.Errorf("messages %q", res.Messages)
	}
	if _, err := Evolve(&s, c, cfg, "abri_de_fortune", noon); err == nil {
		t.Error("evolved an element not owned")
	}
	// level 3: every other base chain at level 2 and 1 point of Construction (wiki)
	if _, err := Evolve(&s, c, cfg, "abri_en_bois", noon); err == nil || Evolvable(&s, c, "abri_en_bois") != "" {
		t.Error("abri en pierre without the other base elements at level 2")
	}
	campReady(&s, c, 2, "abri_en_bois")
	s.Aptitudes = map[string]int{}
	if _, err := Evolve(&s, c, cfg, "abri_en_bois", noon); err == nil || !strings.Contains(err.Error(), "Construction") {
		t.Errorf("abri en pierre without Construction: %v", err)
	}
	s.Aptitudes["construction"] = 1
	if Evolvable(&s, c, "abri_en_bois") != "abri_en_pierre" {
		t.Error("abri en pierre not evolvable once the conditions are met")
	}
	s.Inventory["pierre"] = 10
	before := clone(s)
	if _, err := Evolve(&s, c, cfg, "abri_en_bois", noon); err == nil || !strings.Contains(err.Error(), "ingrédients") {
		t.Errorf("evolved without the ingredients: %v", err)
	}
	if s.Inventory["abri_en_bois"] != 1 || s.Inventory["pierre"] != before.Inventory["pierre"] {
		t.Error("a refusal changed the state")
	}
	s.Inventory["hamac"] = 1
	if _, err := Evolve(&s, c, cfg, "hamac", noon); err == nil {
		t.Error("the hamac evolved")
	}
	// the douche fermée keeps the shower, at a higher level
	s.Inventory["douche"] = 1
	delete(s.Inventory, "douche_fermee")
	if _, err := Evolve(&s, c, cfg, "douche", noon); err != nil {
		t.Fatal(err)
	}
	if lvl := EquipmentLevel(&s, c, c.Actions["prendre_une_douche"]); lvl != 2 {
		t.Errorf("shower level %d after the evolution, want 2", lvl)
	}
}

// The douche, built, gives the camp action prendre_une_douche end to end.
func TestShowerBuiltThenUsed(t *testing.T) {
	c := loadReal(t)
	cfg := config.Default()
	s := campPlayer(t, c)
	s.Inventory[ShelterItem] = 1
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
			s.Inventory[ShelterItem] = 1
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
