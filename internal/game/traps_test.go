package game

import (
	"reflect"
	"strings"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

// trapMini: plage takes collets, lagon takes filets and rod fishing.
func trapMini(t *testing.T) *content.Content {
	t.Helper()
	c := richMini(t)
	for id, uses := range map[string]int{"collet": 10, "collet_tranchant": 15, "petit_filet_de_peche": 30} {
		c.Items[id] = content.Item{ID: id, Name: id, Category: "tool", TrapUses: uses, Source: "wiki"}
	}
	c.Items["collet"] = content.Item{ID: "collet", Name: "Collet", Image: "Collet.gif", Category: "tool", TrapUses: 10, Source: "wiki"}
	c.Items["canne_a_peche"] = content.Item{ID: "canne_a_peche", Name: "Canne à pêche", Category: "bidouille", Durability: 15, Fish: 5, Source: "wiki"}
	c.Items["harpon"] = content.Item{ID: "harpon", Name: "Harpon", Category: "bidouille", Durability: 50, Fish: 20, Source: "wiki"}
	collets := []string{"collet", "collet_tranchant"}
	filets := []string{"petit_filet_de_peche"}
	c.Actions["poser_un_piege"] = content.Action{ID: "poser_un_piege", Name: "Poser un collet", Kind: "trap_place", Yields: "viande", Items: collets, Source: "wiki"}
	c.Actions["relever_un_piege"] = content.Action{ID: "relever_un_piege", Name: "Relever un collet", Kind: "trap_collect", Yields: "viande", Items: collets, Source: "wiki"}
	c.Actions["poser_un_filet"] = content.Action{ID: "poser_un_filet", Name: "Poser un filet", Kind: "trap_place", Yields: "poisson", Items: filets, Source: "wiki"}
	c.Actions["relever_un_filet"] = content.Action{ID: "relever_un_filet", Name: "Relever un filet", Kind: "trap_collect", Yields: "poisson", Items: filets, Source: "wiki"}
	c.Actions["pecher"] = content.Action{ID: "pecher", Name: "Pêcher", Kind: "fish", Energy: 5, Yields: "poisson", Items: []string{"canne_a_peche", "harpon"}, Source: "guess"}
	pl := c.Terrains["plage"]
	pl.Actions = append(pl.Actions, "poser_un_piege", "relever_un_piege")
	c.Terrains["plage"] = pl
	lg := c.Terrains["lagon"]
	lg.Actions = append(lg.Actions, "poser_un_filet", "relever_un_filet")
	c.Terrains["lagon"] = lg
	return c
}

func TestTrapPlaceThenHourlyCollect(t *testing.T) {
	c := trapMini(t)
	cfg := config.Default()
	s := newBeach(c)
	s.Inventory["collet"] = 1
	if _, err := Do(&s, c, cfg, &scriptRNG{}, Input{Action: "poser_un_piege"}, noon); err != nil {
		t.Fatal(err)
	}
	want := []Trap{{Item: "collet", Island: "test", Cell: "E5", Uses: 10, NextAt: utc(2026, 11, 21, 13, 0)}}
	if !reflect.DeepEqual(s.Traps, want) || s.Inventory["collet"] != 0 || s.Vitals[content.Energie] != 95 {
		t.Fatalf("after placing: traps %+v, inventory %v, energy %d", s.Traps, s.Inventory, s.Vitals[content.Energie])
	}
	before := clone(s)
	_, err := Do(&s, c, cfg, &scriptRNG{}, Input{Action: "relever_un_piege"}, utc(2026, 11, 21, 12, 59))
	refused(t, err)
	if !strings.Contains(err.Error(), "14h00") { // 13:00 UTC is 14h00 in Paris
		t.Errorf("refusal %q does not tell the next collect time", err)
	}
	if !reflect.DeepEqual(s, before) {
		t.Error("refused collect changed the state")
	}
	s.Aptitudes["chasse"] = 10 // +20 %
	res, err := Do(&s, c, cfg, &scriptRNG{ints: []int{2}}, Input{Action: "relever_un_piege"}, utc(2026, 11, 21, 13, 20))
	if err != nil {
		t.Fatal(err)
	}
	// randint(1, 3) = 3, x 1.2 = 3.6 -> 4
	if s.Inventory["viande"] != 4 || res.Found["viande"] != 4 {
		t.Errorf("viande %d, found %v", s.Inventory["viande"], res.Found)
	}
	if s.Traps[0].Uses != 9 || !s.Traps[0].NextAt.Equal(utc(2026, 11, 21, 14, 0)) || s.Vitals[content.Energie] != 100 {
		t.Errorf("after collect: %+v, energy %d", s.Traps[0], s.Vitals[content.Energie])
	}
	_, err = Do(&s, c, cfg, &scriptRNG{}, Input{Action: "relever_un_piege"}, utc(2026, 11, 21, 13, 59))
	refused(t, err)
}

func TestTrapYieldWithinBounds(t *testing.T) {
	c := trapMini(t)
	cfg := config.Default()
	for _, draw := range []int{0, 1, 2, 99} {
		s := newBeach(c)
		s.Traps = []Trap{{Item: "collet", Island: "test", Cell: "E5", Uses: 10, NextAt: noon}}
		res, err := Do(&s, c, cfg, &scriptRNG{ints: []int{draw}}, Input{Action: "relever_un_piege"}, noon)
		if err != nil {
			t.Fatal(err)
		}
		if n := res.Found["viande"]; n < 1 || n > cfg.Traps.YieldMax["collet"] {
			t.Errorf("draw %d: %d viande outside 1..%d", draw, n, cfg.Traps.YieldMax["collet"])
		}
	}
}

func TestTrapRemovedAfterLastUse(t *testing.T) {
	c := trapMini(t)
	s := newBeach(c)
	s.Traps = []Trap{{Item: "collet", Island: "test", Cell: "E5", Uses: 1, NextAt: noon}}
	res, err := Do(&s, c, config.Default(), &scriptRNG{}, Input{Action: "relever_un_piege"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Traps) != 0 || !strings.Contains(strings.Join(res.Messages, " "), "usé") {
		t.Errorf("traps %+v, messages %v", s.Traps, res.Messages)
	}
	_, err = Do(&s, c, config.Default(), &scriptRNG{}, Input{Action: "relever_un_piege"}, utc(2026, 11, 21, 14, 0))
	refused(t, err)
}

func TestTrapCollectOnlyOnItsCell(t *testing.T) {
	c := trapMini(t)
	s := newBeach(c)
	s.Traps = []Trap{{Item: "collet", Island: "test", Cell: "B2", Uses: 5, NextAt: noon}}
	_, err := Do(&s, c, config.Default(), &scriptRNG{}, Input{Action: "relever_un_piege"}, noon)
	refused(t, err)
}

func TestTrapPlaceRefusals(t *testing.T) {
	c := trapMini(t)
	cfg := config.Default()
	s := newBeach(c)
	s.Inventory["collet"] = 2
	s.Inventory["petit_filet_de_peche"] = 1
	before := clone(s)
	for _, in := range []Input{
		{Action: "poser_un_filet"},                               // not on a beach
		{Action: "poser_un_piege", Item: "petit_filet_de_peche"}, // not a collet
		{Action: "poser_un_piege", Item: "collet_tranchant"},     // not owned
	} {
		_, err := Do(&s, c, cfg, &scriptRNG{}, in, noon)
		refused(t, err)
	}
	s.Pos = Pos{Island: "test", Row: 0, Col: 0} // lagon: no collet on the sea
	_, err := Do(&s, c, cfg, &scriptRNG{}, Input{Action: "poser_un_piege"}, noon)
	refused(t, err)
	s.Pos = beach
	if !reflect.DeepEqual(s, before) {
		t.Error("refusals changed the state")
	}
	if _, err := Do(&s, c, cfg, &scriptRNG{}, Input{Action: "poser_un_piege", Item: "collet"}, noon); err != nil {
		t.Fatal(err)
	}
	_, err = Do(&s, c, cfg, &scriptRNG{}, Input{Action: "poser_un_piege"}, noon)
	refused(t, err) // one collet per cell
}

func TestTrapEnergyRules(t *testing.T) {
	c := trapMini(t)
	cfg := config.Default()
	cfg.Traps.PlaceEnergy = 5
	s := newBeach(c)
	s.Inventory["collet"] = 1
	if _, err := Do(&s, c, cfg, &scriptRNG{}, Input{Action: "poser_un_piege"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != 95 {
		t.Errorf("energy %d after placing, want 95", s.Vitals[content.Energie])
	}
	cfg.EnergyRegen = 0 // keep the energy where the test puts it
	s.Vitals[content.Energie] = 9
	_, err := Do(&s, c, cfg, &scriptRNG{}, Input{Action: "relever_un_piege"}, utc(2026, 11, 21, 13, 0))
	refused(t, err)
	s.Vitals[content.Energie] = 10
	if _, err := Do(&s, c, cfg, &scriptRNG{}, Input{Action: "relever_un_piege"}, utc(2026, 11, 21, 13, 0)); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != 10 {
		t.Errorf("collect cost energy: %d", s.Vitals[content.Energie])
	}
}

func TestTrapFirstCollectOneHour(t *testing.T) {
	c := trapMini(t)
	cfg := config.Default()
	cfg.Traps.FirstCollect = config.FirstCollectOneHour
	s := newBeach(c)
	s.Inventory["collet"] = 1
	if _, err := Do(&s, c, cfg, &scriptRNG{}, Input{Action: "poser_un_piege"}, noon); err != nil {
		t.Fatal(err)
	}
	if want := utc(2026, 11, 21, 13, 10); !s.Traps[0].NextAt.Equal(want) {
		t.Errorf("NextAt %v, want %v", s.Traps[0].NextAt, want)
	}
}

func TestTrapsCloned(t *testing.T) {
	s := State{Traps: []Trap{{Item: "collet", Uses: 3}}}
	w := clone(s)
	w.Traps[0].Uses = 1
	if s.Traps[0].Uses != 3 {
		t.Error("clone shares the traps")
	}
}

func lagoon(c *content.Content) State {
	s := newBeach(c)
	s.Pos = Pos{Island: "test", Row: 0, Col: 0}
	return s
}

func TestFishChance(t *testing.T) {
	c := trapMini(t)
	cfg := config.Default()
	s := lagoon(c)
	// retro: 1 catch out of 30 « Pêcher » at pêche 0 with the canne équipée (joueur autonome, 2026-12-01)
	if p := FishChance(&s, c, cfg, "canne_a_peche"); p < 0.0499 || p > 0.0501 {
		t.Errorf("chance %v, want 0.05 (0 + (0 + 5) / 100)", p)
	}
	s.Aptitudes["peche"] = 100
	if p := FishChance(&s, c, cfg, "canne_a_peche"); p != 0.9 {
		t.Errorf("chance %v, want the 0.9 cap", p)
	}
}

func TestFishingWearsRodOnlyOnSuccess(t *testing.T) {
	c := trapMini(t)
	cfg := config.Default()
	s := lagoon(c)
	s.Inventory["canne_a_peche"] = 1
	s.Equipped = map[string]string{"outil": "canne_a_peche"}
	res, err := Do(&s, c, cfg, &scriptRNG{floats: []float64{0.5}}, Input{Action: "pecher"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if s.Inventory["poisson"] != 0 || len(s.Wear) != 0 || s.Vitals[content.Energie] != 95 || len(res.Messages) != 1 ||
		res.Messages[0] != "Vous ne trouvez pas de poisson cette fois-ci" {
		t.Errorf("failed cast: poisson %d, wear %v, energy %d, messages %v", s.Inventory["poisson"], s.Wear, s.Vitals[content.Energie], res.Messages)
	}
	s.Aptitudes["secret_du_pecheur"] = 25 // +50 %
	if _, err := Do(&s, c, cfg, &scriptRNG{floats: []float64{0.01}, ints: []int{4}}, Input{Action: "pecher"}, noon); err != nil {
		t.Fatal(err)
	}
	// randint(1, 10) = 5, x 1.5 = 7.5 -> 8
	if s.Inventory["poisson"] != 8 || s.Wear["canne_a_peche"] != 14 {
		t.Errorf("success: poisson %d, wear %v", s.Inventory["poisson"], s.Wear)
	}
	s.Wear["canne_a_peche"] = 1
	res, err = Do(&s, c, cfg, &scriptRNG{floats: []float64{0.01}}, Input{Action: "pecher"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if s.Inventory["canne_a_peche"] != 0 || len(s.Wear) != 0 || !strings.Contains(strings.Join(res.Messages, " "), "se brise") {
		t.Errorf("rod not broken: inventory %v, wear %v, messages %v", s.Inventory, s.Wear, res.Messages)
	}
	_, err = Do(&s, c, cfg, &scriptRNG{}, Input{Action: "pecher"}, noon)
	refused(t, err) // no rod left
}

func TestFishingUsesBestTool(t *testing.T) {
	c := trapMini(t)
	s := lagoon(c)
	s.Inventory["canne_a_peche"] = 1
	s.Inventory["harpon"] = 1
	if _, err := Do(&s, c, config.Default(), &scriptRNG{floats: []float64{0.1}}, Input{Action: "pecher"}, noon); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Wear["harpon"]; !ok || len(s.Wear) != 1 {
		t.Errorf("wear %v, want the harpon (fish 20) used", s.Wear)
	}
}

func TestRepairDropsUnplayableTraps(t *testing.T) {
	c := trapMini(t)
	s := newBeach(c)
	keep := Trap{Item: "collet", Island: "test", Cell: "E5", Uses: 2, NextAt: noon}
	s.Traps = []Trap{keep, {Item: "licorne", Island: "test", Cell: "E5", Uses: 2}, {Item: "collet", Island: "disparue", Cell: "A1", Uses: 2}, {Item: "collet", Island: "test", Cell: "Z9", Uses: 2}}
	Repair(&s, c)
	if !reflect.DeepEqual(s.Traps, []Trap{keep}) {
		t.Errorf("traps %+v", s.Traps)
	}
}

func TestRealTrapsHaveYieldMax(t *testing.T) {
	c := loadReal(t)
	cfg := config.Default()
	n := 0
	for id, it := range c.Items {
		if it.TrapUses > 0 {
			n++
			if cfg.Traps.YieldMax[id] < 1 {
				t.Errorf("trap %s has no traps.yield_max", id)
			}
		}
	}
	if n != 9 {
		t.Errorf("%d traps in the data, want 9", n)
	}
}

func TestBrokenEquippedRodLeavesSlot(t *testing.T) {
	c := trapMini(t)
	rod := c.Items["canne_a_peche"]
	rod.Slot = "outil"
	c.Items["canne_a_peche"] = rod
	c.Levels = []content.Level{{N: 1, Objectives: []content.Objective{{Kind: "equipped", Target: "canne_a_peche", Count: 1}}}}
	s := lagoon(c)
	equipped(t, c, &s, "canne_a_peche")
	if p := Progress(&s, c); !p[0].Done {
		t.Fatalf("progress %+v", p)
	}
	s.Wear["canne_a_peche"] = 1
	if _, err := Do(&s, c, config.Default(), &scriptRNG{floats: []float64{0.01}}, Input{Action: "pecher"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["canne_a_peche"] != 0 {
		t.Fatalf("rod not broken: %v", s.Inventory)
	}
	if _, ok := s.Equipped["outil"]; ok {
		t.Errorf("broken rod still equipped: %v", s.Equipped)
	}
	if p := Progress(&s, c); p[0].Done || p[0].Have != 0 {
		t.Errorf("broken rod still counts: %+v", p)
	}
}

func TestPlacedEquippedTrapLeavesSlot(t *testing.T) {
	c := trapMini(t)
	ct := c.Items["collet_tranchant"]
	ct.Slot = "outil"
	c.Items["collet_tranchant"] = ct
	s := newBeach(c)
	equipped(t, c, &s, "collet_tranchant")
	if _, err := Do(&s, c, config.Default(), &scriptRNG{}, Input{Action: "poser_un_piege", Item: "collet_tranchant"}, noon); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Equipped["outil"]; ok {
		t.Errorf("placed trap still equipped: %v", s.Equipped)
	}
}

func TestProgressIgnoresEquippedNotOwned(t *testing.T) {
	c := trapMini(t)
	c.Levels = []content.Level{{N: 1, Objectives: []content.Objective{{Kind: "equipped", Target: "collet", Count: 1}}}}
	s := newBeach(c)
	s.Equipped["outil"] = "collet" // e.g. a save from before the slot pruning
	if p := Progress(&s, c); p[0].Done {
		t.Errorf("unowned equipped item counts: %+v", p)
	}
}
