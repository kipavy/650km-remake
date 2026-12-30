package game

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// Values observed in play on the retro (docs/research/2026-11-28-capture-ecarts.md, « Relevés en jeu »).

func hourlyEnergy(t *testing.T, from, to time.Time, start int) int {
	t.Helper()
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, cfg, start0, from)
	s.Vitals[content.Energie] = start
	Advance(&s, c, cfg, to)
	return s.Vitals[content.Energie]
}

var start0 = Pos{Island: "ile", Row: 4, Col: 4}

func TestEnergyRegen30PerHour(t *testing.T) {
	cases := []struct {
		name     string
		from, to time.Time
		start    int
		want     int
	}{
		{"13:59 to 14:00 gives 30", paris(2026, 11, 28, 13, 59), paris(2026, 11, 28, 14, 0), 10, 40},
		{"14:01 to 14:59 gives 0", paris(2026, 11, 28, 14, 1), paris(2026, 11, 28, 14, 59), 10, 10},
		{"13:30 to 16:10 gives 90", paris(2026, 11, 28, 13, 30), paris(2026, 11, 28, 16, 10), 0, 90},
		{"13:30 to 16:10 is capped at 100", paris(2026, 11, 28, 13, 30), paris(2026, 11, 28, 16, 10), 40, 100},
		{"no continuous regen between full hours", paris(2026, 11, 28, 13, 4), paris(2026, 11, 28, 13, 43), 13, 13},
		{"the retro case: 15 to 45 at 14:00", paris(2026, 11, 28, 13, 43), paris(2026, 11, 28, 14, 19), 15, 45},
	}
	for _, tc := range cases {
		if got := hourlyEnergy(t, tc.from, tc.to, tc.start); got != tc.want {
			t.Errorf("%s: energy %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestEnergyHourlyNoDoubleCount(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, cfg, start0, paris(2026, 11, 28, 13, 30))
	s.Vitals[content.Energie] = 0
	for _, now := range []time.Time{paris(2026, 11, 28, 14, 0), paris(2026, 11, 28, 14, 0), paris(2026, 11, 28, 14, 20), paris(2026, 11, 28, 14, 59)} {
		Advance(&s, c, cfg, now)
		if got := s.Vitals[content.Energie]; got != 30 {
			t.Fatalf("at %v: energy %d, want 30", now, got)
		}
	}
	Advance(&s, c, cfg, paris(2026, 11, 28, 15, 0))
	if got := s.Vitals[content.Energie]; got != 60 {
		t.Errorf("at 15:00: energy %d, want 60", got)
	}
	Advance(&s, c, cfg, paris(2026, 11, 28, 14, 30)) // the clock going back changes nothing
	if got := s.Vitals[content.Energie]; got != 60 {
		t.Errorf("clock back: energy %d, want 60", got)
	}
}

// The clocks change on 2026-03-29 (23 h day) and 2026-10-25 (25 h day); full hours stay full hours.
func TestEnergyHourlyDaylightSaving(t *testing.T) {
	// spring: 01:30 CET to 03:30 CEST is one elapsed hour, crossing one full hour (03:00 CEST)
	if got := hourlyEnergy(t, paris(2026, 3, 29, 1, 30), paris(2026, 3, 29, 3, 30), 0); got != 30 {
		t.Errorf("spring: energy %d, want 30 (one elapsed hour)", got)
	}
	// autumn: 01:30 CEST to 02:30 CET (second pass) crosses 02:00 CEST and 02:00 CET
	first := paris(2026, 10, 25, 1, 30)
	second := first.Add(2 * time.Hour) // 02:30 CET
	if got := hourlyEnergy(t, first, second, 0); got != 60 {
		t.Errorf("autumn: energy %d, want 60", got)
	}
	if got := hourlyEnergy(t, paris(2026, 10, 24, 22, 30), paris(2026, 10, 25, 22, 30), 0); got != 100 {
		t.Errorf("25 h day: energy %d, want 100 (capped)", got)
	}
}

func TestEnergyContinuousModeKept(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	cfg.EnergyMode, cfg.EnergyRegen, cfg.EnergyRegenEvery = config.EnergyContinuous, 15, time.Hour // V2: 15 %/h
	s := NewState(c, cfg, start0, paris(2026, 11, 28, 13, 59))
	s.Vitals[content.Energie] = 0
	Advance(&s, c, cfg, paris(2026, 11, 28, 15, 1))
	if got := s.Vitals[content.Energie]; got != 30 {
		t.Errorf("continuous: energy %d, want 30", got)
	}
}

func TestComaLastsOneHour(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	if cfg.ComaDuration != time.Hour {
		t.Fatalf("default coma %v, want 1h", cfg.ComaDuration)
	}
	s := NewState(c, cfg, start0, paris(2026, 11, 28, 10, 10))
	s.Vitals[content.Sante], s.Vitals[content.Soif] = 1, 0
	s.Vitals[content.Energie] = 0
	Advance(&s, c, cfg, paris(2026, 11, 28, 11, 5)) // health reaches 0 at 11:00
	if !s.InComa {
		t.Fatal("expected a coma")
	}
	if want := paris(2026, 11, 28, 12, 0); !s.ComaUntil.Equal(want) {
		t.Fatalf("ComaUntil %v, want %v", s.ComaUntil, want)
	}
	if as := Available(&s, c, cfg, paris(2026, 11, 28, 11, 59)); len(as) != 0 {
		t.Errorf("actions during the coma: %v", as)
	}
	// the hourly energy keeps arriving during the coma, and waking keeps it (30 at least) with the other vitals at 20 (retro, 2026-12-19)
	wake := paris(2026, 11, 28, 12, 0)
	if as := Available(&s, c, cfg, wake); len(as) != 1 || as[0].ID != ActionComaExit {
		t.Fatalf("at 12:00 the only action must be the coma exit, got %v", as)
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionComaExit}, wake); err != nil {
		t.Fatal(err)
	}
	if s.InComa || s.Vitals[content.Energie] != 60 || s.Vitals[content.Sante] != 20 || s.Vitals[content.Faim] != 20 {
		t.Errorf("after waking: coma %v vitals %v", s.InComa, s.Vitals)
	}
}

func dataContent(t *testing.T) *content.Content {
	t.Helper()
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

var crashSite = Pos{Island: "shaolan", Row: 1, Col: 2} // B3

func TestCrashSiteActions(t *testing.T) {
	c := dataContent(t)
	cfg := config.Default()
	want := []struct {
		id, name string
		retro    int
		min, max int
	}{
		{"rechercher_de_la_tole", "Rechercher de la tôle", 26, 2, 10},
		{"rechercher_du_tissu", "Rechercher du tissu", 27, 1, 6},
		{"chercher_des_survivants", "Chercher des survivants", 19, 0, 0},
		{"rechercher_un_objet_civilise", "Rechercher un objet civilisé", 28, 0, 0},
	}
	for _, w := range want {
		a, ok := c.Actions[w.id]
		if !ok || a.Name != w.name || a.RetroID != w.retro || a.RetroIDSource != "retro" || a.Min != w.min || a.Max != w.max || a.Energy != 5 {
			t.Errorf("%s = %+v", w.id, a)
		}
	}
	if _, ok := c.Actions["ramasser_des_toles"]; ok {
		t.Error("ramasser_des_toles must be renamed")
	}
	if c.Actions["rechercher_de_la_tole"].Source != "retro" || c.Actions["chercher_des_survivants"].Source != "guess" {
		t.Error("sources: tôle must be retro, survivants gains guess")
	}
	s := NewState(c, cfg, crashSite, noon)
	for _, w := range want {
		if !hasAction(Available(&s, c, cfg, noon), w.id) {
			t.Errorf("%s not available at the crash site", w.id)
		}
	}
	// amounts stay in the observed range, and both ends are reached
	for _, w := range want[:2] {
		seen := map[int]bool{}
		rng := NewRNG(7)
		for i := 0; i < 400; i++ {
			s := NewState(c, cfg, crashSite, noon)
			res, err := Do(&s, c, cfg, rng, Input{Action: w.id}, noon)
			if err != nil {
				t.Fatal(err)
			}
			for _, q := range res.Found {
				seen[q] = true
			}
			if s.Vitals[content.Energie] != 95 {
				t.Fatalf("%s costs %d", w.id, 100-s.Vitals[content.Energie])
			}
		}
		for q := range seen {
			if q < w.min || q > w.max {
				t.Errorf("%s found %d, outside %d-%d", w.id, q, w.min, w.max)
			}
		}
		if !seen[w.min] || !seen[w.max] {
			t.Errorf("%s never reached the ends %d and %d: %v", w.id, w.min, w.max, seen)
		}
	}
	for id, msg := range map[string]string{"chercher_des_survivants": "Vous n'avez trouvé aucun survivant", "rechercher_un_objet_civilise": "Vous n'avez rien trouvé"} {
		s := NewState(c, cfg, crashSite, noon)
		res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, noon)
		if err != nil || len(res.Messages) != 1 || res.Messages[0] != msg || len(res.Found) != 0 || s.Vitals[content.Energie] != 95 {
			t.Errorf("%s: %v %+v energy %d", id, err, res, s.Vitals[content.Energie])
		}
	}
}

func TestObservedGatherRangesAndCosts(t *testing.T) {
	c := dataContent(t)
	for id, r := range map[string][2]int{"ceuillir_des_fruits": {1, 10}, "ramasser_des_feuilles": {1, 10}, "ramasser_du_bois": {1, 10}} {
		a := c.Actions[id]
		if a.Min != r[0] || a.Max != r[1] || a.Source != "retro" || a.Energy != 5 {
			t.Errorf("%s = %+v", id, a)
		}
	}
	if a := c.Actions["ceuillir_des_fruits"]; a.Name != "Cueillir des fruits" {
		t.Errorf("name %q", a.Name)
	}
	if a := c.Actions["installer_son_campement"]; a.Energy != 5 || a.Source != "retro" {
		t.Errorf("installer_son_campement = %+v", a)
	}
	if r := c.Resources["fruits_et_legumes"]; r.SpoilPerDay != 5 {
		t.Errorf("fruits spoil %d, want 5 per day (retro)", r.SpoilPerDay)
	}
	if a := c.Actions["faire_une_sieste"]; a.Kind != "nap" || a.Requires != "hamac" || !a.CampOnly {
		t.Errorf("nap = %+v", a)
	}
}

func TestMoveCosts2(t *testing.T) {
	c := dataContent(t)
	cfg := config.Default()
	if a := c.Actions["se_deplacer"]; a.Energy != 2 || a.Source != "retro" {
		t.Fatalf("se_deplacer = %+v", a)
	}
	// west of the crash site B3 is the jungle B2: 2 %
	s := NewState(c, cfg, crashSite, noon)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "se_deplacer", Dir: "o"}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != 98 || s.Pos.Col != 1 {
		t.Errorf("energy %d pos %+v", s.Vitals[content.Energie], s.Pos)
	}
}

func TestInstallCampCostsFiveAndSaysCampement(t *testing.T) {
	c := dataContent(t)
	cfg := config.Default()
	s := NewState(c, cfg, Pos{Island: "shaolan", Row: 1, Col: 1}, noon) // jungle B2
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "installer_son_campement"}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != 95 || res.Found["campement"] != 1 || s.Camp == nil {
		t.Errorf("energy %d found %v camp %v", s.Vitals[content.Energie], res.Found, s.Camp)
	}
}

func TestNapGivesFullEnergyAndTwentyHealth(t *testing.T) {
	c := dataContent(t)
	cfg := config.Default()
	s := NewState(c, cfg, Pos{Island: "shaolan", Row: 1, Col: 1}, noon)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "installer_son_campement"}, noon); err != nil {
		t.Fatal(err)
	}
	if _, err := Build(&s, c, cfg, NapItem, noon); err != nil {
		t.Fatal(err)
	}
	s.Vitals[content.Energie], s.Vitals[content.Sante] = 8, 50
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "faire_une_sieste"}, noon)
	if err != nil || s.Vitals[content.Energie] != 100 || s.Vitals[content.Sante] != 70 {
		t.Fatalf("%v energy %d health %d", err, s.Vitals[content.Energie], s.Vitals[content.Sante])
	}
	if len(res.Messages) != 1 || res.Messages[0] != "Une bonne sieste enfin ! Vous récupérez 100% d'énergie et 20% de santé." {
		t.Errorf("messages %q", res.Messages)
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "faire_une_sieste"}, noon.Add(time.Hour)); err == nil {
		t.Error("second nap the same day must be refused")
	}
}

func TestGuaranaOnlyAtOrBelow50(t *testing.T) {
	c := dataContent(t)
	cfg := config.Default()
	for _, tc := range []struct {
		energy, want int
		refused      bool
	}{{51, 51, true}, {100, 100, true}, {50, 100, false}, {10, 60, false}, {0, 50, false}} {
		s := NewState(c, cfg, start0b(c), noon)
		s.Vitals[content.Energie] = tc.energy
		s.Inventory["graines_de_guarana"] = 1
		_, err := Use(&s, c, cfg, "graines_de_guarana", 1, noon)
		if tc.refused {
			refused(t, err)
			if s.Inventory["graines_de_guarana"] != 1 {
				t.Errorf("energy %d: the seed was consumed by a refusal", tc.energy)
			}
		} else if err != nil {
			t.Errorf("energy %d: %v", tc.energy, err)
		}
		if s.Vitals[content.Energie] != tc.want {
			t.Errorf("energy %d: now %d, want %d", tc.energy, s.Vitals[content.Energie], tc.want)
		}
	}
	s := NewState(c, cfg, start0b(c), noon)
	s.Inventory["graines_de_guarana"] = 1
	_, err := Use(&s, c, cfg, "graines_de_guarana", 1, noon)
	if err == nil || err.Error() == "" || !strings.Contains(err.Error(), "énergie") {
		t.Errorf("refusal must be in French: %v", err)
	}
}

func start0b(c *content.Content) Pos { return Pos{Island: "shaolan", Row: 1, Col: 1} }

// The step of the hourly mode is a guess (the 2026-11-28 readings show no tick at 13:00, one between 13:43 and 14:19):
// energy.tick sets it, aligned on multiples of it from the local midnight.
func TestEnergyTickTwoHours(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	cfg.EnergyTick = 2 * time.Hour
	run := func(from, to time.Time, e int) int {
		s := NewState(c, cfg, start0, from)
		s.Vitals[content.Energie] = e
		Advance(&s, c, cfg, to)
		return s.Vitals[content.Energie]
	}
	for _, tc := range []struct {
		name     string
		from, to time.Time
		start    int
		want     int
	}{
		{"no tick at 13:00 (the readings)", paris(2026, 11, 28, 12, 27), paris(2026, 11, 28, 13, 1), 43, 43},
		{"a tick between 13:43 and 14:19", paris(2026, 11, 28, 13, 43), paris(2026, 11, 28, 14, 19), 15, 45},
		{"15:00 is not a tick", paris(2026, 11, 28, 14, 1), paris(2026, 11, 28, 15, 59), 10, 10},
		{"13:30 to 16:10 crosses 14:00 and 16:00", paris(2026, 11, 28, 13, 30), paris(2026, 11, 28, 16, 10), 0, 60},
		{"midnight is a tick", paris(2026, 11, 28, 23, 30), paris(2026, 11, 29, 0, 10), 0, 30},
	} {
		if got := run(tc.from, tc.to, tc.start); got != tc.want {
			t.Errorf("%s: energy %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestEnergyHalfHourZone(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	loc, err := time.LoadLocation("Asia/Kolkata") // UTC+5:30: its full hours are at :30 UTC
	if err != nil {
		t.Fatal(err)
	}
	cfg.Location = loc
	run := func(from, to time.Time) int {
		s := NewState(c, cfg, start0, from)
		s.Vitals[content.Energie] = 0
		Advance(&s, c, cfg, to)
		return s.Vitals[content.Energie]
	}
	in := func(h, m int) time.Time { return time.Date(2026, 11, 28, h, m, 0, 0, loc) }
	if got := run(in(13, 59), in(14, 0)); got != 30 {
		t.Errorf("13:59 to 14:00 IST: %d, want 30", got)
	}
	if got := run(in(14, 1), in(14, 59)); got != 0 {
		t.Errorf("14:01 to 14:59 IST: %d, want 0", got)
	}
	if got := run(in(13, 30), in(16, 10)); got != 90 {
		t.Errorf("13:30 to 16:10 IST: %d, want 90", got)
	}
}

// States saved by the continuous mode have a LastEnergy at xx:00 or xx:30: moving to the hourly mode gives one tick, not two.
func TestEnergyMigrationFromHalfHourClock(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, cfg, start0, paris(2026, 11, 28, 13, 10))
	s.Vitals[content.Energie] = 0
	s.LastEnergy = paris(2026, 11, 28, 13, 30).UTC()
	Advance(&s, c, cfg, paris(2026, 11, 28, 14, 10))
	if got := s.Vitals[content.Energie]; got != 30 {
		t.Errorf("energy %d, want one tick (30)", got)
	}
	Advance(&s, c, cfg, paris(2026, 11, 28, 14, 50))
	if got := s.Vitals[content.Energie]; got != 30 {
		t.Errorf("energy %d after the same hour, want 30", got)
	}
}

func TestEnergyArrivesDuringComa(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, cfg, start0, paris(2026, 11, 28, 11, 10))
	s.InComa, s.ComaUntil = true, paris(2026, 11, 28, 12, 0)
	s.Vitals[content.Sante], s.Vitals[content.Faim], s.Vitals[content.Soif], s.Vitals[content.Hygiene] = 0, 0, 0, 0
	s.Vitals[content.Energie] = 10
	Advance(&s, c, cfg, paris(2026, 11, 28, 11, 59))
	if s.Vitals[content.Energie] != 10 {
		t.Fatalf("energy %d before the tick, want 10", s.Vitals[content.Energie])
	}
	Advance(&s, c, cfg, paris(2026, 11, 28, 12, 0))
	if !s.InComa || s.Vitals[content.Energie] != 40 {
		t.Fatalf("coma %v energy %d at 12:00, want the coma still on and 40", s.InComa, s.Vitals[content.Energie])
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionComaExit}, paris(2026, 11, 28, 12, 0)); err != nil || s.Vitals[content.Energie] != 40 {
		t.Errorf("wake: %v energy %d", err, s.Vitals[content.Energie])
	}
}

func TestInstallCampRefusedUnderFivePercent(t *testing.T) {
	c := dataContent(t)
	cfg := config.Default()
	s := NewState(c, cfg, Pos{Island: "shaolan", Row: 1, Col: 1}, noon)
	s.Vitals[content.Energie] = 4
	before := clone(s)
	_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "installer_son_campement"}, noon)
	refused(t, err)
	if !reflect.DeepEqual(before, s) || s.Camp != nil {
		t.Errorf("state changed by a refusal: %+v", s)
	}
}

func TestGuaranaChecksSeedBySeed(t *testing.T) {
	c := dataContent(t)
	cfg := config.Default()
	s := NewState(c, cfg, Pos{Island: "shaolan", Row: 1, Col: 1}, noon)
	s.Vitals[content.Energie] = 40
	s.Inventory["graines_de_guarana"] = 2
	before := clone(s)
	_, err := Use(&s, c, cfg, "graines_de_guarana", 2, noon)
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Errorf("a refused use changed the state: %+v", s)
	}
	if _, err := Use(&s, c, cfg, "graines_de_guarana", 1, noon); err != nil || s.Inventory["graines_de_guarana"] != 1 || s.Vitals[content.Energie] != 90 {
		t.Errorf("one seed: %v energy %d left %d", err, s.Vitals[content.Energie], s.Inventory["graines_de_guarana"])
	}
	if _, err := Use(&s, c, cfg, "graines_de_guarana", 1, noon); err == nil {
		t.Error("the second seed at 90 % must be refused")
	}
}
