package game

import (
	"maps"
	"slices"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

// Observations of the autonomous player on the retro, levels 3 to 9 (2026-12-01, /srv/650km/joueur/log.jsonl).

// TestAttraperDesPoissonsRetro: 40 « Attraper des poissons » (a#75) at the source F-7, no tool: 13 misses « Les poissons
// vous ont esquivé et vous vous plantez la main sur un oursin. Vous perdez 1% de santé. », 27 catches of 1 (11), 2 (9)
// or 3 (7) poissons.
func TestAttraperDesPoissonsRetro(t *testing.T) {
	c := loadReal(t)
	act := c.Actions["attraper_des_poissons"]
	if act.Fail != 0.325 || act.FailHealth != 1 || act.Min != 1 || act.Max != 3 || act.Source != "retro" {
		t.Fatalf("attraper_des_poissons = %+v", act)
	}
	s := realAtLevel(t, c, 6)
	s.Pos = Pos{Island: "shaolan", Row: 5, Col: 6} // Source F-7
	s.Vitals[content.Sante] = 80
	res, err := Do(&s, c, config.Default(), &scriptRNG{floats: []float64{0.3}}, Input{Action: "attraper_des_poissons"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	want := "Les poissons vous ont esquivé et vous vous plantez la main sur un oursin. Vous perdez 1% de santé."
	if s.Inventory["poisson"] != 0 || s.Vitals[content.Sante] != 79 || s.Vitals[content.Energie] != 95 || !slices.Equal(res.Messages, []string{want}) {
		t.Errorf("miss: poisson %d, santé %d, énergie %d, %q", s.Inventory["poisson"], s.Vitals[content.Sante], s.Vitals[content.Energie], res.Messages)
	}
	res, err = Do(&s, c, config.Default(), &scriptRNG{floats: []float64{0.4}, ints: []int{2}}, Input{Action: "attraper_des_poissons"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if s.Inventory["poisson"] != 3 || s.Vitals[content.Sante] != 79 || res.Found["poisson"] != 3 {
		t.Errorf("catch: poisson %d, santé %d, found %v", s.Inventory["poisson"], s.Vitals[content.Sante], res.Found)
	}
	// over many casts: misses near 13/40, catches 1 to 3
	r := NewRNG(650)
	miss, n := 0, 4000
	for range n {
		s.Vitals[content.Energie], s.Vitals[content.Sante] = 100, 100
		before := s.Inventory["poisson"]
		if _, err := Do(&s, c, config.Default(), r, Input{Action: "attraper_des_poissons"}, noon); err != nil {
			t.Fatal(err)
		}
		switch d := s.Inventory["poisson"] - before; {
		case d == 0:
			miss++
		case d < 1 || d > 3:
			t.Fatalf("caught %d", d)
		}
	}
	if f := float64(miss) / float64(n); f < 0.29 || f > 0.36 {
		t.Errorf("miss rate %.3f, want about 0.325", f)
	}
}

// TestPecherRetro: « Pêcher » is action.html?id=7 on the retro; with the canne équipée at pêche 0, 1 catch (6 poissons)
// out of 30, the other 29 « Vous ne trouvez pas de poisson cette fois-ci ».
func TestPecherRetro(t *testing.T) {
	c := loadReal(t)
	if a := c.Actions["pecher"]; a.RetroID != 7 || a.RetroIDSource != "retro" {
		t.Errorf("pecher retro id %d (%s), want 7 (retro)", a.RetroID, a.RetroIDSource)
	}
	cfg := config.Default()
	s := realAtLevel(t, c, 6)
	if p := FishChance(&s, c, cfg, "canne_a_peche"); p > 0.1 {
		t.Errorf("chance %v with the canne at pêche 0, the retro gave 1/30", p)
	}
	if cfg.Fishing.Quantity[1] < 6 {
		t.Errorf("fishing.quantity %v: 6 poissons seen in one catch", cfg.Fishing.Quantity)
	}
}

// TestMoveFindRetro: a move may find a barre de céréales, a bouteille de thé glacé or a lingette parfumée (3 finds in
// 433 moves on the retro; forum:26949). Without it, level 10 (« Posséder 1 lingette parfumée ») could not be met.
func TestMoveFindRetro(t *testing.T) {
	c := loadReal(t)
	cfg := config.Default()
	for _, id := range slices.Sorted(maps.Keys(cfg.MoveFinds.Items)) {
		if _, ok := c.Items[id]; !ok {
			t.Errorf("move_finds.items: %s is not an item", id)
		}
	}
	if cfg.MoveFinds.Chance <= 0 || cfg.MoveFinds.Chance > 0.02 {
		t.Errorf("move_finds.chance %v, the retro gave 3/433", cfg.MoveFinds.Chance)
	}
	cfg.MoveFinds.Rarities = nil // the artefacts seen on the retro only
	for _, tc := range []struct {
		floats []float64
		want   string
	}{
		{[]float64{0.001, 0}, "barre_de_cereales"},        // weights 1, 1, 2, 1 in id order
		{[]float64{0.001, 0.3}, "bouteille_de_the_glace"}, // 1.5 of 5
		{[]float64{0.001, 0.6}, "lingette_parfumee"},      // 3 of 5
		{[]float64{0.001, 0.99}, "sachet_de_the"},         // 4.95 of 5
		{[]float64{0.5}, ""},                              // no find
		{[]float64{cfg.MoveFinds.Chance}, ""},             // the bound is excluded
	} {
		s := realAtLevel(t, c, 9)
		var res Result
		moveFind(&s, c, cfg, &scriptRNG{floats: tc.floats}, &res)
		if tc.want == "" {
			if len(res.Found) != 0 {
				t.Errorf("%v: found %v", tc.floats, res.Found)
			}
			continue
		}
		if s.Inventory[tc.want] != 1 || res.Found[tc.want] != 1 || len(res.Messages) != 1 {
			t.Errorf("%v: inventory %d, found %v, messages %v, want 1 %s", tc.floats, s.Inventory[tc.want], res.Found, res.Messages, tc.want)
		}
	}
	// through a real move, then level 10 can be passed with the lingette
	s := realAtLevel(t, c, 10)
	before := s.Pos
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.99, n: 0}, Input{Action: "se_deplacer", Dir: "e"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Pos == before {
		t.Fatal("no move")
	}
	var res Result
	moveFind(&s, c, cfg, &scriptRNG{floats: []float64{0, 0.99}}, &res)
	if p := Progress(&s, c); len(p) != 1 || !p[0].Done || p[0].Objective.Target != "lingette_parfumee" {
		t.Errorf("level 10 progress %+v", p)
	}
}

// TestRechercherObjetCiviliseRetro: 25 « Rechercher un objet civilisé » at the crash site B-3, all « Vous n'avez rien
// trouvé » (2026-12-01, action.html?id=28).
func TestRechercherObjetCiviliseRetro(t *testing.T) {
	c := loadReal(t)
	s := realAtLevel(t, c, 9)
	s.Pos = Pos{Island: "shaolan", Row: 1, Col: 2} // Site de crash B-3
	inv := maps.Clone(s.Inventory)
	r := NewRNG(31) // a seed with 25 misses: the chance at Recherche 0 is small, not zero
	for i := range 25 {
		s.Vitals[content.Energie] = 100
		res, err := Do(&s, c, config.Default(), r, Input{Action: "rechercher_un_objet_civilise"}, noon)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(res.Messages, []string{"Vous n'avez rien trouvé"}) || s.Vitals[content.Energie] != 95 {
			t.Fatalf("try %d: %q, energy %d", i, res.Messages, s.Vitals[content.Energie])
		}
	}
	if !maps.Equal(s.Inventory, inv) {
		t.Errorf("inventory changed: %v -> %v", inv, s.Inventory)
	}
}

// While the level asks for a lingette parfumée, a move finds one with move_finds.objective_chance (one find in 100
// moves on the retro, guess), above the common chance; once owned, only the common draw remains.
func TestMoveFindObjective(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	s := realAtLevel(t, c, 10)
	var res Result
	moveFind(&s, c, cfg, &scriptRNG{floats: []float64{0.008, 0.99}}, &res)
	if s.Inventory["lingette_parfumee"] != 1 {
		t.Fatalf("objective find: %v", res.Found)
	}
	res = Result{}
	moveFind(&s, c, cfg, &scriptRNG{floats: []float64{0.008, 0.99}}, &res)
	if len(res.Found) != 0 {
		t.Errorf("owned already, found %v", res.Found)
	}
}
