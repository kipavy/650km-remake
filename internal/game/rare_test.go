package game

import (
	"slices"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// forum:45440: the cart takes the whole camp (60 energy) and puts it on another cell (60 energy).
func TestCart(t *testing.T) {
	c, cfg, r := loadReal(t), config.Default(), NewRNG(1)
	s := campState(t, c, map[string]int{"hamac": 1})
	do := func(id string) error {
		s.Vitals[content.Energie] = 100
		_, err := Do(&s, c, cfg, r, Input{Action: id}, noon)
		return err
	}
	if do("charger_le_chariot") == nil {
		t.Fatal("loaded without a cart")
	}
	s.Inventory["chariot_vide"] = 1
	s.FireUntil = noon.Add(time.Hour)
	if err := do("charger_le_chariot"); err != nil || s.Camp != nil || s.Vitals[content.Energie] != 40 || s.Inventory["chariot_vide"] != 0 || !s.FireUntil.IsZero() {
		t.Fatalf("load: %v %+v", err, s.Camp)
	}
	if hasAction(Available(&s, c, cfg, noon), "installer_son_campement") || do("installer_son_campement") == nil {
		t.Error("a second camp for free")
	}
	s.Pos = shaolanAt("B3") // site de crash: no camp there
	if hasAction(Available(&s, c, cfg, noon), unloadCartID) || do(unloadCartID) == nil {
		t.Error("unloaded on the crash site")
	}
	s.Pos = shaolanAt("B6")
	if err := do(unloadCartID); err != nil || s.Camp == nil || *s.Camp != s.Pos || s.CartLoaded || s.Inventory["hamac"] != 1 {
		t.Errorf("unload: %v %+v", err, s.Camp)
	}
	if hasAction(Available(&s, c, cfg, noon), unloadCartID) {
		t.Error("unloaded twice")
	}
}

// forum:47769: one key, one treasure.
func TestMagicKey(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	for _, terrain := range []string{"epave_pirate", "vieille_epave"} {
		if !slices.Contains(c.Terrains[terrain].Actions, "ouvrir_le_coffre") {
			t.Errorf("no chest on %s", terrain)
		}
	}
	act, kinds := c.Actions["ouvrir_le_coffre"], map[string]int{}
	for seed := range int64(200) {
		s, res := campState(t, c, map[string]int{"cle_magique": 1}), Result{}
		if err := openChest(&s, c, cfg, NewRNG(seed), act, &res); err != nil || s.Inventory["cle_magique"] != 0 || len(res.Found) != 1 {
			t.Fatalf("%v %v", err, res.Found)
		}
		if openChest(&s, c, cfg, NewRNG(seed), act, &res) == nil {
			t.Fatal("opened without a key")
		}
		for id := range res.Found {
			switch {
			case slices.Contains(act.Items, id):
				kinds["exceptional"]++
			case c.Items[id].Rarity == content.Precieux:
				kinds["precious"]++
			default:
				kinds[id]++
			}
		}
	}
	if len(kinds) != 4 || kinds["exceptional"] < 25 || kinds["precious"] < 60 {
		t.Errorf("treasures: %v", kinds)
	}
}

func TestCloverAndCounter(t *testing.T) {
	c, cfg, r := loadReal(t), config.Default(), NewRNG(1)
	s := campState(t, c, map[string]int{"trefle_a_quatre_feuilles": 2, "compteur_kilometrique_portatif": 1})
	s.Level = 2 // 50 bois, 50 feuille…
	need := func() map[string]int {
		out := map[string]int{}
		for _, p := range Progress(&s, c) {
			if p.Objective.Kind == "own_resource" {
				out[p.Objective.Target] = p.Objective.Count
			}
		}
		return out
	}
	before := need()
	if len(before) == 0 {
		t.Fatal("level 2 asks no resource")
	}
	if _, err := Use(&s, c, cfg, "trefle_a_quatre_feuilles", 1, noon); err != nil {
		t.Fatal(err)
	}
	for id, n := range need() {
		if n != (before[id]*85+99)/100 {
			t.Errorf("%s: %d, was %d", id, n, before[id])
		}
	}
	if _, err := Use(&s, c, cfg, "trefle_a_quatre_feuilles", 1, noon); err == nil || s.Inventory["trefle_a_quatre_feuilles"] != 1 {
		t.Error("two trèfles on one level")
	}
	s.Level = 3
	if o := cloverObjectives(&s, []content.Objective{{Kind: "own_resource", Target: "bois", Count: 100}}); o[0].Count != 100 {
		t.Error("the trèfle lasts beyond its level")
	}

	step := func() int {
		s.Pos = shaolanAt("B3")
		e := s.Vitals[content.Energie]
		if _, err := Do(&s, c, cfg, r, Input{Action: "se_deplacer", Dir: "e"}, noon); err != nil {
			t.Fatal(err)
		}
		return e - s.Vitals[content.Energie]
	}
	if n := step(); n != 2 {
		t.Errorf("a move costs %d", n)
	}
	if _, err := Use(&s, c, cfg, "compteur_kilometrique_portatif", 1, noon); err != nil {
		t.Fatal(err)
	}
	if n := step(); n != 1 {
		t.Errorf("with the compteur: %d", n)
	}
}

// Artefacts de ressource.wiki: « Durée: 10 jours » from the first use.
func TestToolDays(t *testing.T) {
	c, cfg, r := loadReal(t), config.Default(), NewRNG(1)
	s := campState(t, c, map[string]int{"hache_de_bucheron": 2})
	s.Pos = shaolanAt("C4")
	Advance(&s, c, cfg, noon.AddDate(0, 0, 30))
	if s.Inventory["hache_de_bucheron"] != 2 {
		t.Fatal("wears out unused")
	}
	now := noon.AddDate(0, 0, 30)
	s.InComa, s.Vitals[content.Energie] = false, 100
	for _, v := range allVitals {
		s.Vitals[v] = 100
	}
	if _, err := Do(&s, c, cfg, r, Input{Action: "couper_du_bois"}, now); err != nil {
		t.Fatal(err)
	}
	if n := ToolDaysLeft(&s, "hache_de_bucheron", now); n != 10 {
		t.Errorf("%d days left", n)
	}
	Advance(&s, c, cfg, now.AddDate(0, 0, 9))
	if s.Inventory["hache_de_bucheron"] != 2 {
		t.Error("worn out too early")
	}
	Advance(&s, c, cfg, now.AddDate(0, 0, 11))
	if s.Inventory["hache_de_bucheron"] != 1 || len(s.Tools) != 0 {
		t.Errorf("after 11 days: %v %v", s.Inventory["hache_de_bucheron"], s.Tools)
	}
}

// forum:46899: 5 opale, 5 quartz and 5 lapis-lazuli give 5 cristaux, with the cube or the livre de minéralogie 4.
func TestPhilosophersCube(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	for item, ok := range map[string]bool{"cube_philosophal": true, "livre_de_mineralogie_4": true, "livre_de_mineralogie_1": false} {
		s := campState(t, c, map[string]int{item: 1, "opale": 5, "quartz": 5, "lapis_lazuli": 5})
		if _, err := Craft(&s, c, cfg, "cristaux_luminescents", 1, noon); (err == nil) != ok || (ok && s.Inventory["cristaux_luminescents"] != 5) {
			t.Errorf("%s: %v %v", item, err, s.Inventory)
		}
	}
}
