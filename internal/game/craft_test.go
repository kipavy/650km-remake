package game

import (
	"math"
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

type zeroRNG struct{}

func (zeroRNG) Intn(n int) int   { return 0 }
func (zeroRNG) Float64() float64 { return 0 }

func craftState(c *content.Content) State {
	s := newBeach(c)
	s.Inventory["manuel_de_survie_1"] = 1
	s.Inventory["feuille"] = 12
	return s
}

func TestCraftConsumesAndProduces(t *testing.T) {
	c := richMini(t)
	s := craftState(c)
	if _, err := Craft(&s, c, config.Default(), "ficelle", 2, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["feuille"] != 2 || s.Inventory["ficelle"] != 2 || s.Vitals[content.Energie] != 100 {
		t.Errorf("inventory %v energy %d", s.Inventory, s.Vitals[content.Energie])
	}
}

func TestCraftCountDefaultsToOneAndMultiplies(t *testing.T) {
	c := richMini(t)
	c.Recipes[0].Count = 3
	s := craftState(c)
	if _, err := Craft(&s, c, config.Default(), "ficelle", 2, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["ficelle"] != 6 {
		t.Errorf("ficelle %d", s.Inventory["ficelle"])
	}
}

func TestCraftRefusals(t *testing.T) {
	c := richMini(t)
	cfg := config.Default()
	cfg.CraftEnergy = 5 // keep the energy refusal covered
	cases := map[string]func(s *State) (string, int){
		"no book":    func(s *State) (string, int) { delete(s.Inventory, "manuel_de_survie_1"); return "ficelle", 1 },
		"not enough": func(s *State) (string, int) { return "ficelle", 3 },
		"zero":       func(s *State) (string, int) { return "ficelle", 0 },
		"negative":   func(s *State) (string, int) { return "ficelle", -1 },
		"unknown":    func(s *State) (string, int) { return "nope", 1 },
		"energy":     func(s *State) (string, int) { s.Vitals[content.Energie] = 4; return "ficelle", 1 },
		"coma": func(s *State) (string, int) {
			*s = comaState(c)
			s.Inventory["manuel_de_survie_1"] = 1
			s.Inventory["feuille"] = 12
			return "ficelle", 1
		},
	}
	for name, setup := range cases {
		s := craftState(c)
		item, n := setup(&s)
		before := clone(s)
		_, err := Craft(&s, c, cfg, item, n, noon)
		if err == nil {
			t.Errorf("%s: no error", name)
			continue
		}
		refused(t, err)
		if !reflect.DeepEqual(before, s) {
			t.Errorf("%s: state changed", name)
		}
	}
}

func TestCraftRefusalAfterAdvanceLeavesStateUntouched(t *testing.T) {
	c := richMini(t)
	s := craftState(c)
	before := clone(s)
	_, err := Craft(&s, c, config.Default(), "ficelle", 3, noon.Add(5*3600e9))
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Error("Advance leaked into a refused craft")
	}
}

func TestCraftable(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	if got := Craftable(&s, c); len(got) != 0 {
		t.Errorf("craftable without book: %v", got)
	}
	s.Inventory["manuel_de_survie_1"] = 1
	if got := Craftable(&s, c); len(got) != 1 || got[0].Item != "ficelle" {
		t.Errorf("craftable = %v", got)
	}
	c.Recipes = append(c.Recipes, content.Recipe{Item: "x", Needs: map[string]int{"bois": 1}})
	if got := Craftable(&s, c); len(got) != 2 {
		t.Errorf("bookless recipe missing: %v", got)
	}
}

func TestEquipRequiresOwnership(t *testing.T) {
	c := richMini(t)
	c.Items["machette"] = content.Item{ID: "machette", Name: "Machette", Category: "tool", Slot: "main", Source: "guess"}
	s := newBeach(c)
	before := clone(s)
	refused(t, Equip(&s, c, config.Default(), "machette", noon))
	if !reflect.DeepEqual(before, s) {
		t.Error("state changed")
	}
	s.Inventory["machette"] = 1
	if err := Equip(&s, c, config.Default(), "machette", noon); err != nil {
		t.Fatal(err)
	}
	if s.Equipped["main"] != "machette" {
		t.Errorf("equipped %v", s.Equipped)
	}
	s.Inventory["ficelle"] = 1
	refused(t, Equip(&s, c, config.Default(), "ficelle", noon)) // no slot
	refused(t, Equip(&s, c, config.Default(), "nope", noon))
}

func TestBookFoundOnGather(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	res, err := Do(&s, c, config.Default(), zeroRNG{}, Input{Action: "ramasser_des_feuilles"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if s.Inventory["manuel_de_survie_1"] != 1 {
		t.Fatalf("book not found: %v", s.Inventory)
	}
	// zeroRNG also catches the mini action's disease, so the book message is not last.
	if !slicesContain(res.Messages, "Vous avez trouvé : Manuel de survie 1") {
		t.Errorf("messages %q", res.Messages)
	}
	// already owned: no further book
	if _, err := Do(&s, c, config.Default(), zeroRNG{}, Input{Action: "ramasser_des_feuilles"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["manuel_de_survie_1"] != 1 {
		t.Errorf("book duplicated: %v", s.Inventory)
	}
}

func TestBookFindRespectsLevelAndOrder(t *testing.T) {
	c := richMini(t)
	c.Items["manuel_de_survie_2"] = content.Item{ID: "manuel_de_survie_2", Name: "Manuel 2", Category: "book", BookLevel: 2}
	c.Items["manuel_a"] = content.Item{ID: "manuel_a", Name: "Manuel A", Category: "book", BookLevel: 2}
	s := newBeach(c)
	if _, err := Do(&s, c, config.Default(), zeroRNG{}, Input{Action: "ramasser_des_feuilles"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["manuel_a"] != 0 || s.Inventory["manuel_de_survie_2"] != 0 {
		t.Errorf("level-2 book found at level 1: %v", s.Inventory)
	}
	s.Level = 2
	if _, err := Do(&s, c, config.Default(), zeroRNG{}, Input{Action: "ramasser_des_feuilles"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["manuel_a"] != 1 || s.Inventory["manuel_de_survie_2"] != 0 {
		t.Errorf("order BookLevel then id violated: %v", s.Inventory)
	}
}

func TestBookLevelZeroNeverFound(t *testing.T) {
	c := richMini(t)
	delete(c.Items, "manuel_de_survie_1")
	c.Items["livre_de_quete"] = content.Item{ID: "livre_de_quete", Name: "Livre de quête", Category: "book", BookLevel: 0}
	s := newBeach(c)
	s.Level = 10
	for i := 0; i < 20; i++ {
		if _, err := Do(&s, c, config.Default(), zeroRNG{}, Input{Action: "ramasser_des_feuilles"}, noon); err != nil {
			t.Fatal(err)
		}
		s.Vitals[content.Energie] = 100
	}
	if s.Inventory["livre_de_quete"] != 0 {
		t.Errorf("quest book found: %v", s.Inventory)
	}
}

func TestCraftHugeQuantityRefused(t *testing.T) {
	c := richMini(t)
	c.Recipes = append(c.Recipes, content.Recipe{Item: "gratuit", Count: 7})
	for name, tc := range map[string]struct {
		item string
		n    int
	}{
		"MaxInt":     {"ficelle", math.MaxInt},
		"MaxInt/5+1": {"ficelle", math.MaxInt/5 + 1},
		"no needs":   {"gratuit", math.MaxInt},
		"over cap":   {"gratuit", MaxCraft + 1},
	} {
		s := craftState(c)
		before := clone(s)
		_, err := Craft(&s, c, config.Default(), tc.item, tc.n, noon)
		if err == nil {
			t.Errorf("%s: no error", name)
			continue
		}
		refused(t, err)
		if !reflect.DeepEqual(before, s) {
			t.Errorf("%s: state changed", name)
		}
	}
}

func TestEquipRefusedInComa(t *testing.T) {
	c := richMini(t)
	c.Items["machette"] = content.Item{ID: "machette", Name: "Machette", Category: "tool", Slot: "main", Source: "guess"}
	s := newBeach(c)
	s.Inventory["machette"] = 1
	s.InComa, s.ComaUntil = true, noon.Add(time.Hour)
	before := clone(s)
	refused(t, Equip(&s, c, config.Default(), "machette", noon))
	if !reflect.DeepEqual(before, s) {
		t.Error("state changed")
	}
}
