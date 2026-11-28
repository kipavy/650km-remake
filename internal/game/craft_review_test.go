package game

import (
	"reflect"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

func craftCfg() config.Config {
	cfg := config.Default()
	cfg.CraftEnergy = 2
	return cfg
}

func addItem(c *content.Content, id, category string, needs map[string]int, count int) {
	c.Items[id] = content.Item{ID: id, Name: id, Category: category, Source: "guess"}
	c.Recipes = append(c.Recipes, content.Recipe{Item: id, Needs: needs, Count: count, Source: "guess"})
}

// The energy is the one of every batch, intermediates included, checked before any debit.
func TestCraftEnergyCountsIntermediates(t *testing.T) {
	c := intermediateContent(t)
	cfg := craftCfg()
	s := newBeach(c)
	s.Inventory["bois"] = 5 // cadre: 2 planche (2 lots) + the cadre itself = 3 lots = 6 energy
	s.Vitals[content.Energie] = 5
	before := clone(s)
	_, err := Craft(&s, c, cfg, "cadre", 1, noon)
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Errorf("state changed: %v", s.Inventory)
	}
	s.Inventory["bois"], s.Vitals[content.Energie] = 5, 6
	// 2 planche need 4 bois, the cadre 1: exactly 5; 3 lots = 6 energy
	if _, err := Craft(&s, c, cfg, "cadre", 1, noon); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != 0 {
		t.Errorf("energy %d, want 0", s.Vitals[content.Energie])
	}
}

// An intermediate made in batches of 3 leaves what is not needed in stock.
func TestCraftIntermediateBatchLeavesRemainder(t *testing.T) {
	c := richMini(t)
	c.Resources["bois"] = content.Resource{ID: "bois", Name: "Bois", Source: "guess"}
	addItem(c, "clou", "bidouille", map[string]int{"bois": 1}, 3)
	addItem(c, "caisse", "bidouille", map[string]int{"clou": 4}, 1)
	s := newBeach(c)
	s.Inventory["bois"] = 2
	if _, err := Craft(&s, c, craftCfg(), "caisse", 1, noon); err != nil {
		t.Fatal(err)
	}
	// 4 clous need 2 batches (6 clous, 2 bois), 2 clous are left
	if s.Inventory["caisse"] != 1 || s.Inventory["clou"] != 2 || s.Inventory["bois"] != 0 {
		t.Errorf("inventory %v", s.Inventory)
	}
	if s.Vitals[content.Energie] != 100-3*2 { // caisse + 2 batches of clou
		t.Errorf("energy %d", s.Vitals[content.Energie])
	}
}

// An intermediate that uses up the stock of an ingredient is built again for it instead of refusing.
func TestCraftRebuildsConsumedIngredient(t *testing.T) {
	c := richMini(t)
	c.Resources["bois"] = content.Resource{ID: "bois", Name: "Bois", Source: "guess"}
	addItem(c, "a_planche", "bidouille", map[string]int{"bois": 2}, 1)
	addItem(c, "b_clou", "bidouille", map[string]int{"a_planche": 1}, 1)
	addItem(c, "cadre", "bidouille", map[string]int{"a_planche": 1, "b_clou": 1}, 1)
	s := newBeach(c)
	s.Inventory["a_planche"], s.Inventory["bois"] = 1, 2
	// a_planche is in stock when checked, then b_clou uses it up: it must be rebuilt (2 bois)
	if _, err := Craft(&s, c, craftCfg(), "cadre", 1, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["cadre"] != 1 || s.Inventory["a_planche"] != 0 || s.Inventory["bois"] != 0 || s.Inventory["b_clou"] != 0 {
		t.Errorf("inventory %v", s.Inventory)
	}
}

func TestCraftCycleRefused(t *testing.T) {
	c := richMini(t)
	addItem(c, "a", "bidouille", map[string]int{"b": 1}, 1)
	addItem(c, "b", "bidouille", map[string]int{"a": 1}, 1)
	s := newBeach(c)
	before := clone(s)
	_, err := Craft(&s, c, craftCfg(), "a", 1, noon)
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Error("state changed")
	}
}

func TestCraftCampIntermediateRefused(t *testing.T) {
	c := richMini(t)
	c.Resources["bois"] = content.Resource{ID: "bois", Name: "Bois", Source: "guess"}
	addItem(c, "abri", "camp", map[string]int{"bois": 1}, 1)
	addItem(c, "meuble", "bidouille", map[string]int{"abri": 1}, 1)
	s := newBeach(c)
	s.Inventory["bois"] = 10
	before := clone(s)
	_, err := Craft(&s, c, craftCfg(), "meuble", 1, noon)
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Errorf("state changed: %v", s.Inventory)
	}
}
