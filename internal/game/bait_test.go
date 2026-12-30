package game

import (
	"slices"
	"testing"

	"km650/internal/content"
)

func TestBaits(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	all := baits(c)
	if len(all) != 13 {
		t.Fatalf("%d baits: %v", len(all), all)
	}
	for i, id := range all {
		if got, ok := WorldActionID(c, baitRetroID+i); !ok || got != baitPrefix+id {
			t.Errorf("%s: %q", id, got)
		}
		n := 0
		for _, rec := range c.Recipes {
			if rec.Item == id {
				n++
				if rec.Count != 3 || rec.Book == "" || len(rec.Needs) < 2 {
					t.Errorf("recipe %+v", rec)
				}
			}
		}
		if n != 1 {
			t.Errorf("%s: %d recipes", id, n)
		}
	}
	for id, a := range c.Animals { // every place of a sheet is a terrain of the game
		for _, p := range a.BaitPlaces {
			if _, ok := c.Terrains[p]; !ok {
				t.Errorf("%s: unknown terrain %s", id, p)
			}
		}
	}
	plain, ok := findTerrain(c, "plaine")
	if !ok {
		t.Fatal("no plain")
	}
	s := campAt(t, c, map[string]int{"appat_de_graines": 1, "appat_pour_predateurs": 1}, noon)
	s.Pos = plain
	acts := Available(&s, c, cfg, noon)
	has := func(id string) bool {
		return slices.ContainsFunc(acts, func(a content.Action) bool { return a.ID == baitPrefix+id })
	}
	if !has("appat_de_graines") || has("appat_pour_predateurs") || has("appat_de_legumes") {
		t.Error("wrong baits offered on the plain")
	}
	res, err := Do(&s, c, cfg, NewRNG(4), Input{Action: baitPrefix + "appat_de_graines"}, noon)
	if err != nil || res.Combat == nil || !slices.Contains([]string{"pigeon", "oie"}, res.Combat.Animal) || s.Inventory["appat_de_graines"] != 0 {
		t.Fatalf("%v %+v", err, res.Combat)
	}
	if _, err := Do(&s, c, cfg, NewRNG(4), Input{Action: baitPrefix + "appat_de_graines"}, noon); err == nil {
		t.Error("baited with nothing")
	}
}
