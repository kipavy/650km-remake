package game

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

var (
	beach = Pos{Island: "test", Row: 4, Col: 4}
	noon  = utc(2026, 11, 21, 12, 10)
)

// richMini extends the mini content in memory with camp, nap, drink and eat support.
func richMini(t *testing.T) *content.Content {
	t.Helper()
	c := loadMini(t)
	c.Actions["boire_de_l_eau"] = content.Action{ID: "boire_de_l_eau", Name: "Boire de l'eau", Kind: "drink", Energy: 5, CampOnly: true, Vital: content.Soif, Min: 10, Max: 20, Source: "guess"}
	c.Actions["faire_une_sieste"] = content.Action{ID: "faire_une_sieste", Name: "Faire une sieste", Kind: "nap", Requires: NapItem, CampOnly: true, Source: "guess"}
	c.Actions["installer_son_campement"] = content.Action{ID: "installer_son_campement", Name: "Installer son campement", Kind: "camp_install", Source: "guess"}
	c.Actions["pecher"] = content.Action{ID: "pecher", Name: "Pêcher", Kind: "gather", Energy: 5, Yields: "poisson", Source: "guess"}
	c.Items[BoatItem] = content.Item{ID: BoatItem, Name: "Barque", Category: "tool", Source: "guess"}
	c.Items[NapItem] = content.Item{ID: NapItem, Name: "Hamac", Category: "camp", Source: "guess"}
	c.Resources["viande"] = content.Resource{ID: "viande", Name: "Viande", Consumable: true,
		Eat: map[content.Vital]int{content.Faim: 10, content.Sante: 2, content.Hygiene: -2}, Source: "guess"}
	c.Resources["poisson"] = content.Resource{ID: "poisson", Name: "Poisson", Source: "guess"}
	tr := c.Terrains["plage"]
	tr.Actions = append(tr.Actions, "installer_son_campement", "boire_de_l_eau")
	c.Terrains["plage"] = tr
	lg := c.Terrains["lagon"]
	lg.Actions = append(lg.Actions, "pecher")
	c.Terrains["lagon"] = lg
	return c
}

func newBeach(c *content.Content) State { return NewState(c, config.Default(), beach, noon) }

func refused(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused", err)
	}
}

func hasAction(as []content.Action, id string) bool {
	for _, a := range as {
		if a.ID == id {
			return true
		}
	}
	return false
}

func TestMoveCostsTwo(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "se"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != 98 || s.Pos != (Pos{"test", 5, 5}) {
		t.Errorf("energy %d pos %+v", s.Vitals[content.Energie], s.Pos)
	}
}

func TestMoveDirections(t *testing.T) {
	c := richMini(t)
	want := map[string][2]int{"n": {3, 4}, "s": {5, 4}, "e": {4, 5}, "o": {4, 3}, "ne": {3, 5}, "no": {3, 3}, "se": {5, 5}, "so": {5, 3}}
	for d, w := range want {
		s := newBeach(c)
		if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: d}, noon); err != nil {
			if d == "no" {
				continue // D4 is an override to lagon
			}
			t.Fatalf("%s: %v", d, err)
		}
		if s.Pos.Row != w[0] || s.Pos.Col != w[1] {
			t.Errorf("%s -> %+v, want %v", d, s.Pos, w)
		}
	}
}

func TestMoveOffGridRefused(t *testing.T) {
	c := richMini(t)
	s := NewState(c, config.Default(), Pos{"test", 0, 0}, noon)
	s.Inventory[BoatItem] = 1
	before := clone(s)
	_, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "no"}, noon)
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Errorf("state changed: %+v vs %+v", before, s)
	}
	_, err = Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "zz"}, noon)
	refused(t, err)
}

func TestMoveIntoSeaRefusedWithoutBoat(t *testing.T) {
	c := richMini(t)
	s := NewState(c, config.Default(), Pos{"test", 1, 1}, noon)
	before := clone(s)
	_, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "no"}, noon)
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Error("state changed on refusal")
	}
	s.Inventory[BoatItem] = 1
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "no"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Pos != (Pos{"test", 0, 0}) {
		t.Errorf("pos %+v", s.Pos)
	}
}

func TestGatherYieldsInRange(t *testing.T) {
	c := richMini(t)
	for seed := int64(0); seed < 100; seed++ {
		s := newBeach(c)
		res, err := Do(&s, c, config.Default(), NewRNG(seed), Input{Action: "ramasser_des_feuilles"}, noon)
		if err != nil {
			t.Fatal(err)
		}
		q := s.Inventory["feuille"]
		if q < 1 || q > 10 || res.Found["feuille"] != q || s.Vitals[content.Energie] != 95 {
			t.Fatalf("seed %d: qty %d found %v energy %d", seed, q, res.Found, s.Vitals[content.Energie])
		}
	}
}

func TestGatherHighAndEmptyQuantity(t *testing.T) {
	c := richMini(t)
	a := c.Actions["ramasser_des_feuilles"]
	a.Quantity = "high"
	c.Actions["ramasser_des_feuilles"] = a
	for seed := int64(0); seed < 50; seed++ {
		s := newBeach(c)
		if _, err := Do(&s, c, config.Default(), NewRNG(seed), Input{Action: "ramasser_des_feuilles"}, noon); err != nil {
			t.Fatal(err)
		}
		if q := s.Inventory["feuille"]; q < 1 || q > 20 {
			t.Fatalf("high qty %d", q)
		}
	}
	a.Quantity = ""
	c.Actions["ramasser_des_feuilles"] = a
	s := newBeach(c)
	if _, err := Do(&s, c, config.Default(), NewRNG(3), Input{Action: "ramasser_des_feuilles"}, noon); err != nil {
		t.Fatal(err)
	}
	if q := s.Inventory["feuille"]; q < 1 || q > 10 {
		t.Fatalf("empty qty %d", q)
	}
}

func TestNotEnoughEnergy(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	s.Vitals[content.Energie] = 4
	before := clone(s)
	_, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "ramasser_des_feuilles"}, noon)
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Error("state changed on refusal")
	}
}

func TestActionNotOnCellRefused(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	before := clone(s)
	_, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "pecher"}, noon)
	refused(t, err)
	_, err = Do(&s, c, config.Default(), NewRNG(1), Input{Action: "inexistante"}, noon)
	refused(t, err)
	_, err = Do(&s, c, config.Default(), NewRNG(1), Input{Action: "boire_de_l_eau"}, noon)
	refused(t, err) // camp-only, no camp
	if !reflect.DeepEqual(before, s) {
		t.Error("state changed on refusal")
	}
}

func TestRefusalAfterAdvanceLeavesStateUntouched(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	before := clone(s)
	_, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "pecher"}, noon.Add(5*time.Hour))
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Error("Advance leaked into a refused action")
	}
}

func TestEatEffectsAndBounds(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	s.Inventory["viande"] = 4
	s.Vitals[content.Faim], s.Vitals[content.Sante], s.Vitals[content.Hygiene] = 95, 50, 50
	res, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: ActionEat, Eat: map[string]int{"viande": 3}}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Messages) != 1 || !strings.HasPrefix(res.Messages[0], "Vos caractéristiques ont été modifiées : Faim : ") {
		t.Errorf("messages %q", res.Messages)
	}
	s.Inventory["viande"] = 1
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: ActionEat, Eat: map[string]int{"viande": 2}}, noon); err == nil || !strings.Contains(err.Error(), "Vous n'avez pas assez de viandes!") {
		t.Errorf("over stock: %v", err)
	}
	v := s.Vitals
	if v[content.Faim] != 100 || v[content.Sante] != 56 || v[content.Hygiene] != 44 || s.Inventory["viande"] != 1 {
		t.Errorf("vitals %v inventory %v", v, s.Inventory)
	}
}

func TestEatRefusals(t *testing.T) {
	c := richMini(t)
	cases := map[string]map[string]int{
		"negative":    {"viande": -1},
		"zero":        {"viande": 0},
		"over stock":  {"viande": 3},
		"inedible":    {"bois": 1},
		"unknown":     {"nope": 1},
		"empty":       {},
		"mixed valid": {"viande": 1, "bois": 1},
	}
	for name, eat := range cases {
		s := newBeach(c)
		s.Inventory["viande"] = 2
		s.Inventory["bois"] = 1
		s.Vitals[content.Faim] = 50
		before := clone(s)
		_, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: ActionEat, Eat: eat}, noon)
		if !errors.Is(err, ErrRefused) {
			t.Errorf("%s: err = %v", name, err)
		}
		if !reflect.DeepEqual(before, s) {
			t.Errorf("%s: state changed", name)
		}
	}
}

func comaState(c *content.Content) State {
	s := newBeach(c)
	s.InComa = true
	s.ComaUntil = noon.Add(2 * time.Hour)
	s.Vitals[content.Sante] = 0
	s.Vitals[content.Faim], s.Vitals[content.Soif], s.Vitals[content.Hygiene] = 0, 0, 0
	return s
}

func TestComaBlocksActions(t *testing.T) {
	c := richMini(t)
	s := comaState(c)
	s.Inventory["viande"] = 1
	before := clone(s)
	for _, in := range []Input{
		{Action: "se_deplacer", Dir: "n"},
		{Action: "ramasser_des_feuilles"},
		{Action: ActionEat, Eat: map[string]int{"viande": 1}},
		{Action: ActionComaExit},
	} {
		_, err := Do(&s, c, config.Default(), NewRNG(1), in, noon)
		refused(t, err)
	}
	if !reflect.DeepEqual(before, s) {
		t.Error("state changed")
	}
	if got := Available(&s, c, config.Default(), noon); len(got) != 0 {
		t.Errorf("available during coma: %v", got)
	}
}

func TestLeaveComaAfterDuration(t *testing.T) {
	c := richMini(t)
	cfg := config.Default()
	late := noon.Add(2 * time.Hour)
	s := comaState(c)
	s.Pos = Pos{"test", 2, 2}
	if got := Available(&s, c, config.Default(), late); len(got) != 1 || got[0].ID != ActionComaExit {
		t.Fatalf("available = %v", got)
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionComaExit}, late); err != nil {
		t.Fatal(err)
	}
	if s.InComa || s.Vitals[content.Sante] != cfg.ComaWakeVitals || s.Pos != beach {
		t.Errorf("after coma: %+v", s)
	}

	s = comaState(c)
	camp := Pos{"test", 6, 6}
	s.Camp = &camp
	s.Visited = nil // the wake-up cell must be marked by leaving the coma itself
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionComaExit}, late); err != nil {
		t.Fatal(err)
	}
	if s.Pos != camp {
		t.Errorf("pos %+v, want camp", s.Pos)
	}
	if !IsVisited(&s, camp) {
		t.Errorf("wake-up cell not visited: %v", s.Visited)
	}
}

func TestInstallCampOnce(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	if !hasAction(Available(&s, c, config.Default(), noon), "installer_son_campement") {
		t.Fatal("install not listed")
	}
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "installer_son_campement"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Camp == nil || *s.Camp != beach {
		t.Fatalf("camp %v", s.Camp)
	}
	if hasAction(Available(&s, c, config.Default(), noon), "installer_son_campement") {
		t.Error("install still listed")
	}
	before := clone(s)
	_, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "installer_son_campement"}, noon)
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Error("state changed")
	}
}

func TestInstallCampNotAllowedOnTerrain(t *testing.T) {
	c := richMini(t)
	tr := c.Terrains["plage"]
	tr.CampAllowed = false
	c.Terrains["plage"] = tr
	s := newBeach(c)
	_, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "installer_son_campement"}, noon)
	refused(t, err)
	if hasAction(Available(&s, c, config.Default(), noon), "installer_son_campement") {
		t.Error("install listed")
	}
}

func TestCampActionsOnlyAtCamp(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	s.Camp = &Pos{"test", 4, 4}
	s.Vitals[content.Soif] = 50
	cfg := config.Default()
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "boire_de_l_eau"}, noon); err != nil {
		t.Fatal(err)
	}
	if v := s.Vitals[content.Soif]; v < 60 || v > 70 || s.Vitals[content.Energie] != 95 {
		t.Errorf("soif %d energie %d", v, s.Vitals[content.Energie])
	}
	s.Pos = Pos{"test", 4, 5}
	_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "boire_de_l_eau"}, noon)
	refused(t, err)
}

func TestNapOncePerParisDay(t *testing.T) {
	c := richMini(t)
	cfg := config.Default()
	s := newBeach(c)
	s.Camp = &Pos{"test", 4, 4}
	_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "faire_une_sieste"}, noon)
	refused(t, err) // no hammock
	s.Inventory[NapItem] = 1
	s.Vitals[content.Energie], s.Vitals[content.Sante] = 10, 50
	day := paris(2026, 11, 21, 13, 0)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "faire_une_sieste"}, day); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != 100 || s.Vitals[content.Sante] != 70 || s.NapDay != "2026-11-21" {
		t.Errorf("vitals %v nap %s", s.Vitals, s.NapDay)
	}
	if hasAction(Available(&s, c, config.Default(), day), "faire_une_sieste") {
		t.Error("nap still listed")
	}
	before := clone(s)
	_, err = Do(&s, c, cfg, NewRNG(1), Input{Action: "faire_une_sieste"}, paris(2026, 11, 21, 23, 30))
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Error("state changed")
	}
	next := paris(2026, 11, 22, 1, 0) // the game day starts at 1:00
	if !hasAction(Available(&s, c, config.Default(), next), "faire_une_sieste") {
		t.Error("nap not listed next Paris day")
	}
	s.Vitals[content.Sante] = 50
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "faire_une_sieste"}, next); err != nil {
		t.Fatal(err)
	}
}

func TestAvailableListsMove(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	got := Available(&s, c, config.Default(), noon)
	for _, id := range []string{"se_deplacer", "ramasser_des_feuilles"} {
		if !hasAction(got, id) {
			t.Errorf("%s missing from %v", id, got)
		}
	}
	if hasAction(got, "boire_de_l_eau") || hasAction(got, "pecher") {
		t.Errorf("unexpected actions %v", got)
	}
}

func TestInstallCampDoesNotGrantHammock(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	res, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "installer_son_campement"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	// the retro builds the hamac from campement.html (Build), the camp does not bring it
	if s.Inventory[NapItem] != 0 {
		t.Errorf("hamac = %d, want 0", s.Inventory[NapItem])
	}
	if !reflect.DeepEqual(res.Messages, []string{"Vous trouvez 1 x campement."}) {
		t.Errorf("messages %q", res.Messages)
	}
	if hasAction(Available(&s, c, config.Default(), noon), "faire_une_sieste") {
		t.Error("nap listed without a hamac")
	}
	if _, err := Build(&s, c, config.Default(), NapItem, noon); err != nil || s.Inventory[NapItem] != 1 {
		t.Fatalf("free hamac: %v, %d", err, s.Inventory[NapItem])
	}
	if !hasAction(Available(&s, c, config.Default(), noon), "faire_une_sieste") {
		t.Error("nap not listed once the hamac is built")
	}
}

func TestGatherMessageUsesName(t *testing.T) {
	c := richMini(t)
	cfg := config.Default()
	s := newBeach(c)
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "ramasser_des_feuilles"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Messages) != 1 || !strings.HasSuffix(res.Messages[0], " x Feuille.") {
		t.Errorf("messages %q", res.Messages)
	}
}

func TestNonParisLocation(t *testing.T) {
	c := richMini(t)
	cfg := config.Default()
	cfg.Location = time.FixedZone("UTC-10", -10*3600)
	s := NewState(c, cfg, beach, utc(2026, 11, 21, 8, 0)) // 20 Nov, 22:00 local
	if s.LastDay != "2026-11-20" {
		t.Errorf("LastDay = %s, want local day 2026-11-20", s.LastDay)
	}
	s.Camp = &Pos{"test", 4, 4}
	s.Inventory[NapItem] = 1
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "faire_une_sieste"}, utc(2026, 11, 21, 20, 0)); err != nil {
		t.Fatal(err)
	}
	if s.NapDay != "2026-11-21" {
		t.Errorf("NapDay = %s", s.NapDay)
	}
	// 22 Nov in Paris but still 21 Nov locally: the nap stays used.
	later := utc(2026, 11, 22, 1, 0)
	if hasAction(Available(&s, c, cfg, later), "faire_une_sieste") {
		t.Error("nap listed again on the same local day")
	}
	_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "faire_une_sieste"}, later)
	refused(t, err)
}
