package game

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// scriptRNG returns the queued values in order, then 0; Intn values are clamped to n-1.
type scriptRNG struct {
	ints   []int
	floats []float64
}

func (r *scriptRNG) Intn(n int) int {
	if len(r.ints) == 0 {
		return 0
	}
	v := r.ints[0]
	r.ints = r.ints[1:]
	return min(v, n-1)
}

func (r *scriptRNG) Float64() float64 {
	if len(r.floats) == 0 {
		return 0
	}
	v := r.floats[0]
	r.floats = r.floats[1:]
	return v
}

// huntMini adds hunting to the mini content: plage has « Chasser » and only lapin and
// tigre, lagon has the marine hunt and requin.
func huntMini(t *testing.T) *content.Content {
	t.Helper()
	c := richMini(t)
	c.Actions["chasser"] = content.Action{ID: "chasser", Name: "Chasser", Kind: "hunt", Energy: 5, Source: "wiki"}
	c.Actions["chasser_un_animal_marin"] = content.Action{ID: "chasser_un_animal_marin", Name: "Chasser un animal marin", Kind: "hunt_marine", Energy: 5, Source: "wiki"}
	c.Animals["lapin"] = content.Animal{ID: "lapin", Name: "Lapin", Level: 1, AttackMin: 0, AttackMax: 1, LifeMin: 5, LifeMax: 15,
		Loot: map[string]int{"viande": 5}, AP: 2, Source: "wiki"}
	c.Animals["tigre"] = content.Animal{ID: "tigre", Name: "Tigre", Level: 1, AttackMin: 200, AttackMax: 200, LifeMin: 500, LifeMax: 500,
		Loot: map[string]int{"viande": 20}, AP: 30, Source: "wiki"}
	c.Animals["ours"] = content.Animal{ID: "ours", Name: "Ours", Level: 30, AttackMin: 1, AttackMax: 1, LifeMin: 1, LifeMax: 1, Source: "wiki"}
	c.Animals["requin"] = content.Animal{ID: "requin", Name: "Requin", Level: 1, AttackMin: 0, AttackMax: 0, LifeMin: 1, LifeMax: 1,
		Loot: map[string]int{"poisson": 3}, Marine: true, Source: "wiki"}
	c.Items["sagaie"] = content.Item{ID: "sagaie", Name: "Sagaie", Category: "weapon", Slot: "arme", Durability: 20, Attack: 10, Hunt: 5, WeaponType: "hast", Source: "wiki"}
	c.Items["arc"] = content.Item{ID: "arc", Name: "Arc", Category: "weapon", Slot: "arme", Durability: 50, Attack: 5, Defense: -5, TwoHanded: true,
		Ammo: []string{"fleches", "ficelle"}, WeaponType: "distance", Source: "wiki"}
	c.Items["fleches"] = content.Item{ID: "fleches", Name: "Flèches", Category: "weapon", Attack: 10, Source: "wiki"}
	c.Items["tunique"] = content.Item{ID: "tunique", Name: "Tunique", Category: "clothing", Slot: "corps", Durability: 2, Defense: 5, Source: "wiki"}
	pl := c.Terrains["plage"]
	pl.Actions = append(pl.Actions, "chasser")
	pl.Animals = []string{"lapin", "ours"}
	c.Terrains["plage"] = pl
	lg := c.Terrains["lagon"]
	lg.Actions = append(lg.Actions, "chasser_un_animal_marin")
	lg.Animals = []string{"requin"}
	c.Terrains["lagon"] = lg
	return c
}

func equipped(t *testing.T, c *content.Content, s *State, ids ...string) {
	t.Helper()
	for _, id := range ids {
		s.Inventory[id]++
		if err := equip(s, c, id); err != nil {
			t.Fatal(err)
		}
	}
}

func hunt(t *testing.T, c *content.Content, s *State, r RNG) Result {
	t.Helper()
	res, err := Do(s, c, config.Default(), r, Input{Action: "chasser"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestCharacteristics(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	s.Vitals[content.Sante] = 95
	s.Aptitudes["secret_du_chasseur"] = 3
	s.Aptitudes["chasse"] = 4
	if a, d, h := Attack(&s, c), Defense(&s, c), Hunt(&s, c); a != 12 || d != 9 || h != 7 {
		t.Errorf("bare attack/defense/hunt = %d/%d/%d, want 12/9/7", a, d, h)
	}
	equipped(t, c, &s, "sagaie", "tunique")
	if a, d, h := Attack(&s, c), Defense(&s, c), Hunt(&s, c); a != 22 || d != 14 || h != 12 {
		t.Errorf("equipped = %d/%d/%d, want 22/14/12", a, d, h)
	}
	// An ammo weapon without ammo adds nothing; its (negative) defense still counts.
	equipped(t, c, &s, "arc")
	if a, d := Attack(&s, c), Defense(&s, c); a != 12 || d != 9 {
		t.Errorf("arc without ammo = %d/%d, want 12/9", a, d)
	}
	s.Inventory["fleches"] = 1
	if a := Attack(&s, c); a != 27 {
		t.Errorf("arc with flèches = %d, want 27 (12 + 5 + 10)", a)
	}
}

func TestHuntRabbitTwoRounds(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	equipped(t, c, &s, "sagaie") // attack 20, defense 10
	r := &scriptRNG{
		floats: []float64{0, 0},      // encounter, animal pick (lapin: weight 1, ours above level)
		ints:   []int{1, 5, 5, 1, 5}, // animal attack 1, life 5+5; r1: player 5, animal 1; r2: player 5, 10 >= 10 kills
	}
	res := hunt(t, c, &s, r)
	cb := res.Combat
	if cb == nil {
		t.Fatalf("no combat: %v", res.Messages)
	}
	if cb.Animal != "lapin" || cb.Attack != 1 || cb.Life != 10 || cb.PlayerAttack != 20 || cb.PlayerDefense != 10 {
		t.Errorf("combat = %+v", cb)
	}
	if cb.Outcome != OutcomeWin || len(cb.Rounds) != 2 {
		t.Fatalf("outcome %q rounds %+v", cb.Outcome, cb.Rounds)
	}
	if r1 := cb.Rounds[0]; r1.AnimalHit != 1 || r1.Damage != 0 || r1.PlayerHit != 5 {
		t.Errorf("round 1 = %+v", r1)
	}
	if s.Inventory["viande"] != 5 || s.AP != 2 || s.Kills["lapin"] != 1 {
		t.Errorf("viande %d AP %d kills %v", s.Inventory["viande"], s.AP, s.Kills)
	}
	if s.Wear["sagaie"] != 18 || s.Equipped["arme"] != "sagaie" {
		t.Errorf("wear %v equipped %v", s.Wear, s.Equipped)
	}
	if s.Vitals[content.Energie] != 95 || s.Vitals[content.Sante] != 100 {
		t.Errorf("energie %d sante %d", s.Vitals[content.Energie], s.Vitals[content.Sante])
	}
	if cb.Loot["viande"] != 5 || cb.AP != 2 {
		t.Errorf("loot %v AP %d", cb.Loot, cb.AP)
	}
}

func TestHuntStrongAnimalComaOnce(t *testing.T) {
	c := huntMini(t)
	pl := c.Terrains["plage"]
	pl.Animals = []string{"tigre"}
	c.Terrains["plage"] = pl
	s := newBeach(c)
	s.Vitals[content.Sante] = 30                                  // defense 3
	r := &scriptRNG{floats: []float64{0, 0}, ints: []int{0, 150}} // fixed stats are not drawn; the player misses, the tigre hits 150
	res := hunt(t, c, &s, r)
	cb := res.Combat
	if cb == nil || cb.Outcome != OutcomeComa || len(cb.Rounds) != 1 || cb.Rounds[0].Damage != 30 || cb.Rounds[0].PlayerHit != 0 { // 147 raw, 30 health actually lost
		t.Fatalf("combat = %+v", cb)
	}
	if !s.InComa || s.Vitals[content.Sante] != 0 || !s.ComaUntil.Equal(noon.Add(time.Hour)) {
		t.Errorf("coma %v sante %d until %v", s.InComa, s.Vitals[content.Sante], s.ComaUntil)
	}
	if s.Kills["tigre"] != 0 || s.Inventory["viande"] != 0 {
		t.Errorf("no loot on coma: %v %v", s.Kills, s.Inventory)
	}
	until := s.ComaUntil
	Advance(&s, c, config.Default(), noon.Add(2*time.Hour))
	if !s.InComa || !s.ComaUntil.Equal(until) || strings.Count(strings.Join(s.Log, "\n"), comaLog) != 1 {
		t.Errorf("coma triggered again: until %v log %v", s.ComaUntil, s.Log)
	}
}

func TestHuntAnimalFleesAfterFiveRounds(t *testing.T) {
	c := huntMini(t)
	pl := c.Terrains["plage"]
	pl.Animals = []string{"tigre"}
	c.Terrains["plage"] = pl
	s := newBeach(c)
	res := hunt(t, c, &s, &scriptRNG{}) // every draw 0: both miss every round
	cb := res.Combat
	if cb == nil || cb.Outcome != OutcomeFlee || len(cb.Rounds) != 5 {
		t.Fatalf("combat = %+v", cb)
	}
	if s.Kills["tigre"] != 0 || s.Inventory["viande"] != 0 || s.AP != 0 || s.Vitals[content.Sante] != 100 {
		t.Errorf("flee gives nothing: kills %v inv %v AP %d", s.Kills, s.Inventory, s.AP)
	}
}

func TestWeaponBreaksRoundOneKeepsBonus(t *testing.T) {
	c := huntMini(t)
	it := c.Items["sagaie"]
	it.Durability = 1
	c.Items["sagaie"] = it
	s := newBeach(c)
	equipped(t, c, &s, "sagaie")                                           // attack 20
	r := &scriptRNG{floats: []float64{0, 0}, ints: []int{0, 10, 0, 0, 20}} // attack 0, life 15; r1: miss (sagaie breaks), animal 0; r2: 20
	res := hunt(t, c, &s, r)
	cb := res.Combat
	if cb == nil || len(cb.Rounds) != 2 || cb.Outcome != OutcomeWin {
		t.Fatalf("combat = %+v", cb)
	}
	if len(cb.Rounds[0].Broken) != 1 || cb.Rounds[0].Broken[0] != "sagaie" {
		t.Errorf("round 1 broken = %v", cb.Rounds[0].Broken)
	}
	if cb.Rounds[1].PlayerHit != 20 {
		t.Errorf("round 2 hit = %d, want 20: the broken weapon keeps its bonus", cb.Rounds[1].PlayerHit)
	}
	if _, ok := s.Equipped["arme"]; ok || s.Inventory["sagaie"] != 0 {
		t.Errorf("sagaie not destroyed: equipped %v inv %d", s.Equipped, s.Inventory["sagaie"])
	}
	if _, ok := s.Wear["sagaie"]; ok {
		t.Errorf("wear kept for a destroyed weapon: %v", s.Wear)
	}
}

func TestClothesWearOnHit(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	equipped(t, c, &s, "tunique") // durability 2, defense 15 total
	if s.Wear["tunique"] != 2 {
		t.Fatalf("wear on equip = %v", s.Wear)
	}
	// lapin attack 1, life 5; r1: player 1, hit 1 (wear 1); r2: player 1, hit 1 (wear 3 -> destroyed); r3: player 3 -> 5 kills
	r := &scriptRNG{floats: []float64{0, 0}, ints: []int{1, 0, 1, 1, 1, 1, 1, 3, 3}}
	res := hunt(t, c, &s, r)
	cb := res.Combat
	if cb == nil || cb.Outcome != OutcomeWin || len(cb.Rounds) != 3 || cb.Rounds[2].AnimalStruck {
		t.Fatalf("combat = %+v", cb)
	}
	if len(cb.Rounds[1].Broken) != 1 || cb.Rounds[1].Broken[0] != "tunique" || s.Inventory["tunique"] != 0 {
		t.Errorf("tunique not destroyed: %+v inv %v", cb.Rounds, s.Inventory)
	}
	if _, ok := s.Equipped["corps"]; ok {
		t.Error("tunique still equipped")
	}
}

func TestAmmoConsumed(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	s.Inventory["fleches"] = 3
	s.Inventory["ficelle"] = 4
	equipped(t, c, &s, "arc")                                              // attack 10 + 5 + 10
	r := &scriptRNG{floats: []float64{0, 0}, ints: []int{0, 10, 0, 0, 24}} // r1: miss, animal 0; r2: 24 > 15
	res := hunt(t, c, &s, r)
	cb := res.Combat
	if cb == nil || cb.PlayerAttack != 25 || len(cb.Rounds) != 2 {
		t.Fatalf("combat = %+v", cb)
	}
	if cb.Rounds[0].Ammo != "fleches" || s.Inventory["fleches"] != 1 || s.Inventory["ficelle"] != 4 {
		t.Errorf("ammo: round %q fleches %d ficelle %d", cb.Rounds[0].Ammo, s.Inventory["fleches"], s.Inventory["ficelle"])
	}
	if s.Wear["arc"] != 48 {
		t.Errorf("arc wear = %d", s.Wear["arc"])
	}
}

func TestHuntNoEncounter(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	cfg := config.Default()
	cfg.Hunt.EncounterBase, cfg.Hunt.EncounterMax = 0.05, 0.9                                       // the retro meets an animal every time; the rule still holds
	res, err := Do(&s, c, cfg, &scriptRNG{floats: []float64{0.06}}, Input{Action: "chasser"}, noon) // p = 0.05 with chasse 0
	if err != nil {
		t.Fatal(err)
	}
	if res.Combat != nil || s.Vitals[content.Energie] != 95 || len(res.Messages) == 0 {
		t.Errorf("combat %+v energie %d msgs %v", res.Combat, s.Vitals[content.Energie], res.Messages)
	}
}

func TestHuntRefusedWithoutEnergy(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	s.Vitals[content.Energie] = 4
	before := clone(s)
	_, err := Do(&s, c, config.Default(), &scriptRNG{}, Input{Action: "chasser"}, noon)
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Errorf("state changed: %+v", s)
	}
}

func TestMarineHuntNeedsHastOrThrowingWeapon(t *testing.T) {
	c := huntMini(t)
	s := NewState(c, config.Default(), Pos{"test", 0, 0}, noon)
	in := Input{Action: "chasser_un_animal_marin"}
	_, err := Do(&s, c, config.Default(), &scriptRNG{}, in, noon)
	refused(t, err)
	if s.Vitals[content.Energie] != 100 {
		t.Errorf("energy spent on refusal: %d", s.Vitals[content.Energie])
	}
	equipped(t, c, &s, "sagaie")
	res, err := Do(&s, c, config.Default(), &scriptRNG{ints: []int{1}}, in, noon) // the player hits 1: the requin (life 1) dies
	if err != nil {
		t.Fatal(err)
	}
	if res.Combat == nil || res.Combat.Animal != "requin" || s.Kills["requin"] != 1 {
		t.Errorf("combat %+v kills %v", res.Combat, s.Kills)
	}
}

// « Chasser » never offers a land animal above the player's level nor a marine one.
func TestHuntAnimalSelection(t *testing.T) {
	c := huntMini(t)
	pl := c.Terrains["plage"]
	pl.Animals = []string{"ours", "requin"}
	c.Terrains["plage"] = pl
	s := newBeach(c)
	res := hunt(t, c, &s, &scriptRNG{})
	if res.Combat != nil {
		t.Errorf("met %s", res.Combat.Animal)
	}
	s.Level = 30
	res = hunt(t, c, &s, &scriptRNG{})
	if res.Combat == nil || res.Combat.Animal != "ours" {
		t.Errorf("level 30: combat %+v", res.Combat)
	}
}

func TestMoveNeverAttackedBelowLevel11(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	res, err := Do(&s, c, config.Default(), zeroRNG{}, Input{Action: "se_deplacer", Dir: "s"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if res.Combat != nil {
		t.Errorf("attacked at level 1: %+v", res.Combat)
	}
}

func TestMoveAttackedFromLevel11(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	s.Level = 11
	res, err := Do(&s, c, config.Default(), &scriptRNG{}, Input{Action: "se_deplacer", Dir: "s"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if res.Combat == nil || s.Pos != (Pos{"test", 5, 4}) || s.Vitals[content.Energie] != 98 {
		t.Fatalf("combat %+v pos %+v", res.Combat, s.Pos)
	}
	// Any animal of the terrain, whatever its level.
	if a := res.Combat.Animal; a != "lapin" && a != "ours" {
		t.Errorf("animal %q", a)
	}
}

func TestKillObjective(t *testing.T) {
	c := huntMini(t)
	c.Levels = []content.Level{{N: 1, Objectives: []content.Objective{{Kind: "kill", Target: "lapin", Count: 2}}}}
	s := newBeach(c)
	s.Kills = map[string]int{"lapin": 1}
	if p := Progress(&s, c); len(p) != 1 || p[0].Have != 1 || p[0].Done {
		t.Errorf("progress = %+v", p)
	}
	s.Kills["lapin"] = 2
	if p := Progress(&s, c); !p[0].Done {
		t.Errorf("progress = %+v", p)
	}
}

func TestCloneCopiesHuntMaps(t *testing.T) {
	s := State{Kills: map[string]int{"lapin": 1}, Wear: map[string]int{"arme": 3}, AP: 4}
	w := clone(s)
	w.Kills["lapin"]++
	w.Wear["arme"]--
	if s.Kills["lapin"] != 1 || s.Wear["arme"] != 3 || w.AP != 4 {
		t.Errorf("clone shares maps: %+v", s)
	}
}

// Swapping items must not repair them: wear belongs to the item, not the slot.
func TestSwapKeepsWear(t *testing.T) {
	c := huntMini(t)
	c.Items["pagne"] = content.Item{ID: "pagne", Name: "Pagne", Category: "clothing", Slot: "corps", Durability: 9, Defense: 1, Source: "wiki"}
	s := newBeach(c)
	equipped(t, c, &s, "sagaie", "tunique")
	s.Wear["sagaie"], s.Wear["tunique"] = 3, 1
	equipped(t, c, &s, "arc", "pagne")
	if s.Wear["arc"] != 50 || s.Wear["pagne"] != 9 {
		t.Errorf("new items not fresh: %v", s.Wear)
	}
	if err := equip(&s, c, "sagaie"); err != nil {
		t.Fatal(err)
	}
	if err := equip(&s, c, "tunique"); err != nil {
		t.Fatal(err)
	}
	if s.Wear["sagaie"] != 3 || s.Wear["tunique"] != 1 || s.Wear["arc"] != 50 {
		t.Errorf("swap repaired: %v", s.Wear)
	}
}

func TestDestroyedUnitNextOneFresh(t *testing.T) {
	c := huntMini(t)
	it := c.Items["sagaie"]
	it.Durability = 1
	c.Items["sagaie"] = it
	s := newBeach(c)
	s.Inventory["sagaie"] = 1
	equipped(t, c, &s, "sagaie") // 2 units
	hunt(t, c, &s, &scriptRNG{floats: []float64{0, 0}, ints: []int{0, 10, 0, 0, 0, 19}})
	if s.Inventory["sagaie"] != 1 {
		t.Fatalf("inventory = %d, want 1", s.Inventory["sagaie"])
	}
	if _, ok := s.Wear["sagaie"]; ok {
		t.Errorf("destroyed exemplar's wear kept: %v", s.Wear)
	}
	if err := equip(&s, c, "sagaie"); err != nil {
		t.Fatal(err)
	}
	if s.Wear["sagaie"] != 1 {
		t.Errorf("second unit not fresh: %v", s.Wear)
	}
}

func TestWearDroppedWhenItemGone(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	s.Inventory["remede"] = 1
	s.Wear = map[string]int{"remede": 4, "sagaie": 2}
	if _, err := Use(&s, c, config.Default(), "remede", 1, noon); err != nil {
		t.Fatal(err)
	}
	if len(s.Wear) != 0 {
		t.Errorf("wear of items no longer owned kept: %v", s.Wear)
	}
}

func TestRepairMigratesSlotWear(t *testing.T) {
	c := huntMini(t)
	s := newBeach(c)
	s.Inventory["sagaie"], s.Inventory["tunique"], s.Inventory["arc"] = 1, 1, 1
	s.Equipped = map[string]string{"arme": "sagaie", "corps": "tunique"}
	s.Wear = map[string]int{"arme": 3, "corps": 1, "tete": 7, "arc": 40}
	Repair(&s, c)
	if !reflect.DeepEqual(s.Wear, map[string]int{"sagaie": 3, "tunique": 1, "arc": 40}) {
		t.Errorf("wear = %v", s.Wear)
	}
}

// Once the weapon is destroyed it neither uses ammo nor wears; the attack stays fixed.
func TestDestroyedWeaponStopsAmmo(t *testing.T) {
	c := huntMini(t)
	it := c.Items["arc"]
	it.Durability = 1
	c.Items["arc"] = it
	s := newBeach(c)
	s.Inventory["fleches"] = 3
	equipped(t, c, &s, "arc") // attack 25
	res := hunt(t, c, &s, &scriptRNG{floats: []float64{0, 0}, ints: []int{0, 10, 0, 0, 25}})
	cb := res.Combat
	if cb == nil || len(cb.Rounds) != 2 || cb.Rounds[1].PlayerHit != 25 {
		t.Fatalf("combat = %+v", cb)
	}
	if cb.Rounds[1].Ammo != "" || s.Inventory["fleches"] != 2 {
		t.Errorf("ammo used after the arc broke: round 2 %q, flèches %d", cb.Rounds[1].Ammo, s.Inventory["fleches"])
	}
}

// The retro fight of 2026-11-29 23:15 (joueur/pages): araignée matoutou attack 10, life 19, player attack 6, defense 11;
// the player hits 3, 2, 1, 0, 1, the spider 5, 4, 9, 3, 0, all parried: it flees with 12 life, health unchanged.
func TestRetroSpiderFlees(t *testing.T) {
	c := huntMini(t)
	c.Animals["araignee"] = content.Animal{ID: "araignee", Name: "Araignée", Level: 1, AttackMin: 5, AttackMax: 14, LifeMin: 10, LifeMax: 30,
		Loot: map[string]int{"viande": 1}, AP: 2, Source: "retro"}
	c.Items["armure"] = content.Item{ID: "armure", Name: "Armure", Category: "clothing", Slot: "corps", Durability: 100, Defense: 1, Source: "wiki"}
	pl := c.Terrains["plage"]
	pl.Animals = []string{"araignee"}
	c.Terrains["plage"] = pl
	s := newBeach(c)
	equipped(t, c, &s, "armure")
	a, d := Attack(&s, c), Defense(&s, c)
	ints := []int{10 - 5, 19 - 10}
	for i, p := range []int{3, 2, 1, 0, 1} {
		ints = append(ints, p, []int{5, 4, 9, 3, 0}[i])
		if []int{5, 4, 9, 3, 0}[i] > 0 {
			ints = append(ints, 0) // armure wear
		}
	}
	res := hunt(t, c, &s, &scriptRNG{floats: []float64{0, 0}, ints: ints})
	cb := res.Combat
	if a < 3 || d < 9 || cb == nil || cb.Outcome != OutcomeFlee || cb.Left != 12 || len(cb.Rounds) != 5 || s.Vitals[content.Sante] != 100 {
		t.Fatalf("attack %d defense %d combat %+v sante %d", a, d, cb, s.Vitals[content.Sante])
	}
}
