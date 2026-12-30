package game

import (
	"slices"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

// searchAt runs an action 60 times on a cell and returns what it found.
func searchAt(t *testing.T, c *content.Content, cell, id string, inv map[string]int) map[string]int {
	t.Helper()
	cfg, r, found := config.Default(), NewRNG(7), map[string]int{}
	s := NewState(c, cfg, shaolanAt(cell), noon)
	s.Inventory = cloneMap(inv)
	for range 60 {
		s.Vitals[content.Energie], s.Vitals[content.Sante], s.Disease = 100, 100, nil
		res, err := Do(&s, c, cfg, r, Input{Action: id}, noon)
		if err != nil {
			t.Fatalf("%s %s: %v", cell, id, err)
		}
		for k, n := range res.Found {
			if n < 1 || n > 10 {
				t.Errorf("%s: %d x %s", id, n, k)
			}
			found[k] += n
		}
	}
	return found
}

func keys(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Ressources minérales.wiki: the pioche, and for each mineral its terrains and its livre de minéralogie.
func TestMineralSearch(t *testing.T) {
	c := loadReal(t)
	for _, tc := range []struct {
		cell, id string
		inv      map[string]int
		want     []string
	}{
		{"B8", "chercher_des_mineraux", map[string]int{"pioche_de_mineur": 1}, nil},
		{"B8", "chercher_des_mineraux", map[string]int{"livre_de_mineralogie_1": 1}, nil},
		{"B8", "chercher_des_mineraux", map[string]int{"pioche_de_mineur": 1, "livre_de_mineralogie_1": 1}, []string{"fer"}},
		{"B8", "chercher_des_mineraux", map[string]int{"pioche_de_mineur": 1, "livre_de_mineralogie_1": 1, "livre_de_mineralogie_3": 1}, []string{"fer", "quartz"}},
		{"B6", "chercher_des_mineraux_colline", map[string]int{"pioche_de_mineur": 1, "livre_de_mineralogie_1": 1}, []string{"opale"}},
		{"C5", "ramasser_du_sable_a_vert", map[string]int{"tamis": 1, "livre_de_mineralogie_1": 1}, []string{"sable_a_vert"}},
		{"C5", "ramasser_du_sable_a_vert", map[string]int{"livre_de_mineralogie_1": 1}, nil},
	} {
		if got := keys(searchAt(t, c, tc.cell, tc.id, tc.inv)); !slices.Equal(got, tc.want) && len(got)+len(tc.want) > 0 {
			t.Errorf("%s %s %v: %v, want %v", tc.cell, tc.id, tc.inv, got, tc.want)
		}
	}
}

// Cueillir des plantes: hidden without a livre d'herbologie (the retro does not show it at level 12), then the plants of
// the terrain.
func TestPlantSearch(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	s := NewState(c, cfg, shaolanAt("B4"), noon) // plaine
	if hasAction(Available(&s, c, cfg, noon), "cueillir_des_plantes") {
		t.Error("listed without a book")
	}
	s.Inventory["livre_d_herbologie_1"] = 1
	if !hasAction(Available(&s, c, cfg, noon), "cueillir_des_plantes") {
		t.Fatalf("not listed with the book: %v", actionIDs(Available(&s, c, cfg, noon)))
	}
	if got := keys(searchAt(t, c, "B4", "cueillir_des_plantes", map[string]int{"livre_d_herbologie_1": 1})); !slices.Equal(got, []string{"cerise", "euphraise", "laiteron", "saponaire"}) {
		t.Errorf("plaine: %v", got)
	}
}
