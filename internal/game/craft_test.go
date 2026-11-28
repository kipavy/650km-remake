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

// The camp elements are built from campement.html: not craftable, and Build debits atomically.
func TestCampElementsAreBuiltNotCrafted(t *testing.T) {
	c := dataContent(t)
	cfg := config.Default()
	s := NewState(c, cfg, Pos{Island: "shaolan", Row: 1, Col: 1}, noon)
	s.Inventory["bois"], s.Inventory["feuille"], s.Inventory["pierre"] = 10, 10, 10
	for _, r := range Craftable(&s, c) {
		if c.Items[r.Item].Category == "camp" {
			t.Errorf("%s is craftable", r.Item)
		}
	}
	if _, err := Craft(&s, c, cfg, "abri_de_fortune", 1, noon); err == nil || s.Inventory["abri_de_fortune"] != 0 || s.Inventory["bois"] != 10 {
		t.Errorf("crafted a camp element: %v", err)
	}
	if _, err := Build(&s, c, cfg, "abri_de_fortune", noon); err == nil {
		t.Error("built without a camp")
	}
	p := s.Pos
	s.Camp = &p
	if _, err := Build(&s, c, cfg, "abri_de_fortune", noon); err != nil || s.Inventory["abri_de_fortune"] != 1 || s.Inventory["bois"] != 0 {
		t.Errorf("build: %v %v", err, s.Inventory)
	}
	if _, err := Build(&s, c, cfg, "recuperateur_d_eau", noon); err == nil || s.Inventory["recuperateur_d_eau"] != 0 {
		t.Error("built the water collector without resources")
	}
}

// LevelUp, Allocate and Equip refuse during a coma.
func TestLevelAptitudesEquipRefusedInComa(t *testing.T) {
	c := dataContent(t)
	cfg := config.Default()
	s := NewState(c, cfg, Pos{Island: "shaolan", Row: 1, Col: 1}, noon)
	s.InComa, s.ComaUntil = true, noon.Add(time.Hour)
	s.AptitudePoints = 3
	s.Inventory["fruits_et_legumes"] = 50
	s.Inventory["fronde"] = 1
	p := s.Pos
	s.Camp = &p
	if err := LevelUp(&s, c, cfg, noon); err == nil {
		t.Error("level up in a coma")
	}
	var apt string
	for id := range c.Aptitudes {
		if len(Prerequisites(c, id)) == 0 {
			apt = id
			break
		}
	}
	if err := Allocate(&s, c, cfg, apt, 1, noon); err == nil {
		t.Error("allocation in a coma")
	}
	if err := Equip(&s, c, cfg, "fronde", noon); err == nil {
		t.Error("equip in a coma")
	}
	if s.Level != 1 || s.AptitudePoints != 3 || len(s.Equipped) != 0 {
		t.Errorf("state changed: level %d points %d", s.Level, s.AptitudePoints)
	}
}
