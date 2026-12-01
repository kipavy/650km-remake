package game

import (
	"reflect"
	"strings"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

// intermediateContent adds a two-level chain to the mini content: planche (2 bois) and cadre (2 planche + 1 bois).
func intermediateContent(t *testing.T) *content.Content {
	c := richMini(t)
	c.Resources["bois"] = content.Resource{ID: "bois", Name: "Bois", Source: "guess"}
	c.Items["planche"] = content.Item{ID: "planche", Name: "Planche", Category: "bidouille", Source: "guess"}
	c.Items["cadre"] = content.Item{ID: "cadre", Name: "Cadre", Category: "bidouille", Source: "guess"}
	c.Recipes = append(c.Recipes,
		content.Recipe{Item: "planche", Needs: map[string]int{"bois": 2}, Count: 1, Source: "guess"},
		content.Recipe{Item: "cadre", Needs: map[string]int{"planche": 2, "bois": 1}, Count: 1, Source: "guess"})
	return c
}

func TestCraftBuildsIntermediates(t *testing.T) {
	c := intermediateContent(t)
	cfg := config.Default()
	cfg.CraftEnergy = 2

	t.Run("builds only the missing ones, debited once", func(t *testing.T) {
		s := newBeach(c)
		s.Inventory["bois"], s.Inventory["planche"] = 5, 1 // cadre needs 2 planche (one in stock) and 1 bois
		res, err := Craft(&s, c, cfg, "cadre", 1, noon)
		if err != nil {
			t.Fatal(err)
		}
		// one planche built (2 bois), then 2 planche and 1 bois debited: 5 - 2 - 1 = 2 bois left
		if s.Inventory["cadre"] != 1 || s.Inventory["planche"] != 0 || s.Inventory["bois"] != 2 {
			t.Errorf("inventory %v", s.Inventory)
		}
		if s.Vitals[content.Energie] != 96 { // 2 lots: the cadre and the planche built
			t.Errorf("energy %d", s.Vitals[content.Energie])
		}
		// retro craft-30: one message, the intermediates are not listed
		if !reflect.DeepEqual(res.Messages, []string{"Vous avez fabriqué 1 unité(s) de cadre"}) || res.Found["cadre"] != 1 {
			t.Errorf("result %+v", res)
		}
	})
	t.Run("uses nothing more when the stock is enough", func(t *testing.T) {
		s := newBeach(c)
		s.Inventory["bois"], s.Inventory["planche"] = 1, 2
		if _, err := Craft(&s, c, cfg, "cadre", 1, noon); err != nil {
			t.Fatal(err)
		}
		if s.Inventory["bois"] != 0 || s.Inventory["planche"] != 0 || s.Inventory["cadre"] != 1 {
			t.Errorf("inventory %v", s.Inventory)
		}
	})
	t.Run("scales with the quantity", func(t *testing.T) {
		s := newBeach(c)
		s.Inventory["bois"] = 15 // 3 cadres: 6 planche (12 bois) + 3 bois
		if _, err := Craft(&s, c, cfg, "cadre", 3, noon); err != nil {
			t.Fatal(err)
		}
		if s.Inventory["cadre"] != 3 || s.Inventory["bois"] != 0 || s.Inventory["planche"] != 0 {
			t.Errorf("inventory %v", s.Inventory)
		}
	})
	t.Run("a missing base resource refuses atomically", func(t *testing.T) {
		s := newBeach(c)
		s.Inventory["bois"] = 4 // 2 planche need 4 bois, then 1 more bois is missing
		before := clone(s)
		_, err := Craft(&s, c, cfg, "cadre", 1, noon)
		refused(t, err)
		if !strings.HasSuffix(err.Error(), ": Vous ne possédez pas les ressources requises.") { // retro craft-25
			t.Errorf("refusal %q", err)
		}
		if !reflect.DeepEqual(before, s) {
			t.Errorf("state changed: %v", s.Inventory)
		}
	})
	t.Run("an intermediate whose book is missing is refused", func(t *testing.T) {
		c := intermediateContent(t)
		c.Items["livre"] = content.Item{ID: "livre", Name: "Livre", Category: "book", Source: "guess"}
		for i := range c.Recipes {
			if c.Recipes[i].Item == "planche" {
				c.Recipes[i].Book = "livre"
			}
		}
		s := newBeach(c)
		s.Inventory["bois"] = 20
		before := clone(s)
		_, err := Craft(&s, c, cfg, "cadre", 1, noon)
		refused(t, err)
		if !reflect.DeepEqual(before, s) {
			t.Error("state changed")
		}
	})
}

func TestTreasureMapRecipe(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	var rec content.Recipe
	for _, r := range c.Recipes {
		if r.Item == "carte_au_tresor" {
			rec = r
		}
	}
	// fabrication.html?id=16: the 4 pieces, one of each, no book, fabricable=284
	if rec.Item == "" || rec.Book != "" || len(rec.Needs) != 4 || rec.RetroID != 284 || rec.RetroIDSource != "retro" {
		t.Fatalf("recipe %+v", rec)
	}
	for i := 1; i <= 4; i++ {
		id := "morceau_de_carte_" + string(rune('0'+i))
		if rec.Needs[id] != 1 || c.Items[id].Category != "quete" {
			t.Errorf("%s: need %d, item %+v", id, rec.Needs[id], c.Items[id])
		}
	}
	s := NewState(c, config.Default(), beach, noon)
	found := false
	for _, r := range Craftable(&s, c) {
		found = found || r.Item == "carte_au_tresor"
	}
	if !found {
		t.Error("the map must be craftable without a book")
	}
	for id := range rec.Needs {
		s.Inventory[id] = 1
	}
	if _, err := Craft(&s, c, config.Default(), "carte_au_tresor", 1, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["carte_au_tresor"] != 1 || s.Inventory["morceau_de_carte_1"] != 0 {
		t.Errorf("inventory %v", s.Inventory)
	}
}
