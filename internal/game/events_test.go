package game

import (
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// eventsMini adds a small catalogue of events (taken from Mini-évènements.wiki) to the rich mini content.
func eventsMini(t *testing.T) *content.Content {
	t.Helper()
	c := huntMini(t)
	c.Resources["bois"] = content.Resource{ID: "bois", Name: "Bois", Category: "base", Source: "guess"}
	c.Resources["houx"] = content.Resource{ID: "houx", Name: "Houx", Category: "vegetale", Source: "guess"}
	c.Actions["ramasser_du_bois"] = content.Action{ID: "ramasser_du_bois", Name: "Ramasser du bois", Kind: "gather", Energy: 5, Yields: "bois", Quantity: "normal", Source: "guess"}
	pl := c.Terrains["plage"]
	pl.Actions = append(pl.Actions, "ramasser_du_bois")
	c.Terrains["plage"] = pl
	c.Animals["loup"] = c.Animals["lapin"]
	loup := c.Animals["loup"]
	loup.ID, loup.Name = "loup", "Loup"
	c.Animals["loup"] = loup
	c.Items["pierre_d_affutage"] = content.Item{ID: "pierre_d_affutage", Name: "Pierre d'affûtage", Category: "artefact", Source: "wiki"}
	c.Events = content.Events{Events: []content.Event{
		{ID: "operation_tempete_de_feuilles", Name: "Opération tempête de feuilles", Kind: content.EventWeekend, Source: "wiki",
			Effects: []content.EventEffect{{Type: content.EffectGatherMult, Resources: []string{"feuille"}, Mult: 2}}},
		{ID: "de_l_huile_de_coude", Name: "De l'huile de coude dans les semelles !", Kind: content.EventWeekend, Source: "wiki",
			Effects: []content.EventEffect{{Type: content.EffectEnergyMult, Mult: 0.5}}},
		{ID: "scout", Name: "SCOUT TOUJOURS PRÊTS !!", Kind: content.EventWeekend, Source: "wiki",
			Effects: []content.EventEffect{{Type: content.EffectAptitudeMult, Aptitude: "scout", Mult: 5}}},
		{ID: "crocs_de_loulou", Name: "Ca pique les crocs de Loulou depuis qu'ils sont affutés", Kind: content.EventMicro, Source: "wiki",
			Effects: []content.EventEffect{{Type: content.EffectExtraLoot, Animal: "loup", Loot: map[string]int{"pierre_d_affutage": 1}}}},
		{ID: "pierre_taillee", Name: "Sous une pierre taillée, j'ai trouvé une plante précieuse...", Kind: content.EventMicro, Source: "wiki",
			Effects: []content.EventEffect{{Type: content.EffectGatherReplace, Actions: []string{"ramasser_du_bois"}, Replace: "houx"}}},
	}}
	return c
}

// quietCfg has no event from the calendar: only the overrides of the test.
func quietCfg() config.Config {
	cfg := config.Default()
	cfg.World.Events.WeekendChance = 0
	cfg.World.Events.MicroPerDay = 0
	cfg.World.Weather.DiseaseFactor = 0
	return cfg
}

func forceEvent(cfg *config.Config, id string, from, until time.Time) {
	cfg.World.Overrides.Events = append(cfg.World.Overrides.Events, config.EventWindow{ID: id, Window: config.Window{From: from, Until: until, Open: true}})
}

func activeIDs(evs []ActiveEvent) []string {
	var out []string
	for _, e := range evs {
		out = append(out, e.ID)
	}
	return out
}

func TestWeekendWindow(t *testing.T) {
	c := eventsMini(t)
	cfg := config.Default()
	cfg.World.Events.WeekendChance = 1
	cfg.World.Events.MicroPerDay = 0
	// Friday 23/10/2026 to Monday 26/10/2026: the clocks go back on Sunday 25/10 (winter time).
	for _, tc := range []struct {
		at     time.Time
		active bool
	}{
		{paris(2026, 10, 23, 11, 59), false},
		{paris(2026, 10, 23, 12, 0), true},
		{paris(2026, 10, 25, 23, 0), true},
		{paris(2026, 10, 26, 11, 59), true},
		{paris(2026, 10, 26, 12, 0), false},
		{paris(2026, 10, 28, 12, 0), false},
	} {
		evs := WorldAt(c, cfg, tc.at).Events
		if got := len(evs) == 1; got != tc.active {
			t.Errorf("%v: events %v, want active %v", tc.at, evs, tc.active)
			continue
		}
		if tc.active {
			e := evs[0]
			if !e.From.Equal(paris(2026, 10, 23, 12, 0)) || !e.Until.Equal(paris(2026, 10, 26, 12, 0)) {
				t.Errorf("%v: window %v - %v", tc.at, e.From, e.Until)
			}
			if ev, ok := EventByID(c, e.ID); !ok || ev.Kind != content.EventWeekend {
				t.Errorf("drawn %q is not a week-end event", e.ID)
			}
		}
	}
	// Same week-end, same event; the chance is honoured.
	if a, b := WorldAt(c, cfg, paris(2026, 10, 23, 13, 0)).Events, WorldAt(c, cfg, paris(2026, 10, 25, 23, 0)).Events; !reflect.DeepEqual(activeIDs(a), activeIDs(b)) {
		t.Errorf("the event changes during the week-end: %v %v", a, b)
	}
	cfg.World.Events.WeekendChance = 0
	if evs := WorldAt(c, cfg, paris(2026, 10, 24, 12, 0)).Events; len(evs) != 0 {
		t.Errorf("chance 0: %v", evs)
	}
}

func TestMicroEventsCalendar(t *testing.T) {
	c := eventsMini(t)
	cfg := config.Default()
	cfg.World.Events.WeekendChance = 0
	cfg.World.Events.MicroPerDay = 2
	days, seen := 0, 0
	for d := 0; d < 60; d++ {
		day := paris(2026, 11, 2, 0, 0).AddDate(0, 0, d)
		micro := microDraws(c, cfg, day, location(cfg))
		if len(micro) > 2 {
			t.Fatalf("%v: %d micro-events", day, len(micro))
		}
		if len(micro) > 0 {
			days++
		}
		for _, m := range micro {
			seen++
			if m.From.Before(day.Add(8*time.Hour)) || !m.From.Before(day.Add(23*time.Hour)) {
				t.Errorf("%v starts at %v", m.ID, m.From)
			}
			if d := m.Until.Sub(m.From); d < 15*time.Minute || d > 2*time.Hour {
				t.Errorf("%v lasts %v", m.ID, d)
			}
			if ev, _ := EventByID(c, m.ID); ev.Kind != content.EventMicro {
				t.Errorf("%s is not a micro-event", m.ID)
			}
			// Active inside its window, from WorldAt.
			if !hasID(WorldAt(c, cfg, m.From).Events, m.ID) || hasID(WorldAt(c, cfg, m.Until).Events, m.ID) && !overlaps(micro, m) {
				t.Errorf("%s not active in its window only", m.ID)
			}
		}
	}
	if days == 0 || days == 60 || seen == 0 {
		t.Errorf("%d days with micro-events out of 60", days)
	}
}

func hasID(evs []ActiveEvent, id string) bool {
	for _, e := range evs {
		if e.ID == id {
			return true
		}
	}
	return false
}

// overlaps reports whether another draw of the same id covers the end of m.
func overlaps(all []ActiveEvent, m ActiveEvent) bool {
	for _, o := range all {
		if o != m && o.ID == m.ID && !m.Until.Before(o.From) && m.Until.Before(o.Until) {
			return true
		}
	}
	return false
}

func TestEventOverrides(t *testing.T) {
	c := eventsMini(t)
	cfg := quietCfg()
	tue := paris(2026, 12, 8, 10, 0)
	forceEvent(&cfg, "scout", tue, tue.Add(time.Hour))
	forceEvent(&cfg, "inconnu", tue, tue.Add(time.Hour)) // not in the catalogue: ignored
	if got := activeIDs(WorldAt(c, cfg, tue).Events); !reflect.DeepEqual(got, []string{"scout"}) {
		t.Errorf("forced: %v", got)
	}
	if got := WorldAt(c, cfg, tue.Add(time.Hour)).Events; len(got) != 0 {
		t.Errorf("after the window: %v", got)
	}
	// A closing override cancels a drawn week-end event, in its window only.
	cfg = config.Default()
	cfg.World.Events.WeekendChance = 1
	cfg.World.Events.MicroPerDay = 0
	sat := paris(2026, 12, 12, 10, 0)
	id := WorldAt(c, cfg, sat).Events[0].ID
	cfg.World.Overrides.Events = []config.EventWindow{{ID: id, Window: config.Window{From: sat, Until: sat.Add(time.Hour)}}}
	if got := WorldAt(c, cfg, sat).Events; len(got) != 0 {
		t.Errorf("cancelled: %v", got)
	}
	if got := WorldAt(c, cfg, sat.Add(time.Hour)).Events; len(got) != 1 {
		t.Errorf("after the cancellation: %v", got)
	}
}

// eventRNG draws the same value for every Intn (clamped) and Float64 0.999 (no disease, no encounter).
type eventRNG int

func (r eventRNG) Intn(n int) int { return min(int(r), n-1) }
func (eventRNG) Float64() float64 { return 0.999 }

func TestTempeteDeFeuilles(t *testing.T) {
	c := eventsMini(t)
	cfg := quietCfg()
	at := paris(2026, 12, 8, 10, 0)
	gatherAt := func(cfg config.Config, act string) int {
		s := NewState(c, cfg, beach, at)
		res, err := Do(&s, c, cfg, eventRNG(2), Input{Action: act}, at)
		if err != nil {
			t.Fatal(err)
		}
		for _, q := range res.Found {
			return q
		}
		t.Fatalf("%s found nothing", act)
		return 0
	}
	leaves, wood := gatherAt(cfg, "ramasser_des_feuilles"), gatherAt(cfg, "ramasser_du_bois")
	forceEvent(&cfg, "operation_tempete_de_feuilles", at.Add(-time.Hour), at.Add(time.Hour))
	if got := gatherAt(cfg, "ramasser_des_feuilles"); got != 2*leaves || leaves == 0 {
		t.Errorf("feuilles under the event: %d, want 2 x %d", got, leaves)
	}
	if got := gatherAt(cfg, "ramasser_du_bois"); got != wood {
		t.Errorf("bois under the event: %d, want %d", got, wood)
	}
}

func TestEnergyHalf(t *testing.T) {
	c := eventsMini(t)
	cfg := quietCfg()
	at := paris(2026, 12, 8, 10, 0)
	forceEvent(&cfg, "de_l_huile_de_coude", at.Add(-time.Hour), at.Add(time.Hour))
	s := NewState(c, cfg, beach, at)
	if _, err := Do(&s, c, cfg, eventRNG(0), Input{Action: "se_deplacer", Dir: "n"}, at); err != nil {
		t.Fatal(err)
	}
	if e := s.Vitals[content.Energie]; e != 99 {
		t.Errorf("move under the event: energy %d, want 99 (2 %% x 0.5)", e)
	}
	// 5 % x 0.5 = 2.5, rounded up to 3.
	if _, err := Do(&s, c, cfg, eventRNG(0), Input{Action: "ramasser_des_feuilles"}, at); err != nil {
		t.Fatal(err)
	}
	if e := s.Vitals[content.Energie]; e != 96 {
		t.Errorf("gathering under the event: energy %d, want 96", e)
	}
	// Outside the window, the usual cost.
	later := at.Add(time.Hour)
	s = NewState(c, cfg, beach, later)
	if _, err := Do(&s, c, cfg, eventRNG(0), Input{Action: "se_deplacer", Dir: "n"}, later); err != nil {
		t.Fatal(err)
	}
	if e := s.Vitals[content.Energie]; e != 98 {
		t.Errorf("after the event: energy %d, want 98", e)
	}
}

func TestScoutTimesFive(t *testing.T) {
	c := eventsMini(t)
	cfg := quietCfg()
	at := paris(2026, 12, 8, 10, 0)
	s := NewState(c, cfg, beach, at)
	s.Aptitudes["scout"] = 5 // +10 % without event, +50 % under it
	before := gatherBonusAt(&s, c, cfg, "bois", at)
	forceEvent(&cfg, "scout", at, at.Add(time.Hour))
	if got := gatherBonusAt(&s, c, cfg, "bois", at); !nearEv(got, 5*before) || before == 0 {
		t.Errorf("scout bonus %v, want 5 x %v", got, before)
	}
	if got := gatherBonusAt(&s, c, cfg, "poisson", at); got != 0 {
		t.Errorf("poisson bonus %v", got)
	}
}

func nearEv(a, b float64) bool { return a-b < 1e-9 && b-a < 1e-9 }

func TestGatherReplace(t *testing.T) {
	c := eventsMini(t)
	cfg := quietCfg()
	at := paris(2026, 12, 8, 23, 0)
	forceEvent(&cfg, "pierre_taillee", at, at.Add(15*time.Minute))
	s := NewState(c, cfg, beach, at)
	res, err := Do(&s, c, cfg, eventRNG(2), Input{Action: "ramasser_du_bois"}, at)
	if err != nil {
		t.Fatal(err)
	}
	if res.Found["houx"] == 0 || s.Inventory["bois"] != 0 || s.Inventory["houx"] != res.Found["houx"] {
		t.Errorf("found %v, inventory %v", res.Found, s.Inventory)
	}
}

func TestMicroEventLoot(t *testing.T) {
	c := eventsMini(t)
	pl := c.Terrains["plage"]
	pl.Animals = []string{"loup"}
	c.Terrains["plage"] = pl
	cfg := quietCfg()
	from := paris(2026, 1, 25, 17, 20)
	until := paris(2026, 1, 25, 18, 10)
	forceEvent(&cfg, "crocs_de_loulou", from, until)
	huntAt := func(at time.Time) (State, Result) {
		s := NewState(c, cfg, beach, at)
		equipped(t, c, &s, "sagaie")
		r := &scriptRNG{floats: []float64{0, 0}, ints: []int{1, 5, 5, 1, 5}} // as TestHuntRabbitTwoRounds: a win
		res, err := Do(&s, c, cfg, r, Input{Action: "chasser"}, at)
		if err != nil {
			t.Fatal(err)
		}
		if res.Combat == nil || res.Combat.Outcome != OutcomeWin {
			t.Fatalf("%v: no win: %+v", at, res.Combat)
		}
		return s, res
	}
	s, res := huntAt(from.Add(10 * time.Minute))
	if s.Inventory["pierre_d_affutage"] != 1 || res.Combat.Loot["pierre_d_affutage"] != 1 || s.Inventory["viande"] != 5 {
		t.Errorf("during the event: inventory %v, loot %v", s.Inventory, res.Combat.Loot)
	}
	s, res = huntAt(until.Add(time.Minute))
	if s.Inventory["pierre_d_affutage"] != 0 || res.Combat.Loot["pierre_d_affutage"] != 0 || s.Inventory["viande"] != 5 {
		t.Errorf("after the event: inventory %v, loot %v", s.Inventory, res.Combat.Loot)
	}
}

// Multipliers of several events multiply; the energy never goes below 0.
func TestEventMultipliersCombine(t *testing.T) {
	c := eventsMini(t)
	c.Events.Events = append(c.Events.Events, content.Event{ID: "x2", Name: "x2", Kind: content.EventWeekend, Source: "guess",
		Effects: []content.EventEffect{{Type: content.EffectGatherMult, Mult: 3}, {Type: content.EffectEnergyMult, Actions: []string{"ramasser_des_feuilles"}, Mult: 0.1}}})
	cfg := quietCfg()
	at := paris(2026, 12, 8, 10, 0)
	forceEvent(&cfg, "x2", at, at.Add(time.Hour))
	forceEvent(&cfg, "operation_tempete_de_feuilles", at, at.Add(time.Hour))
	forceEvent(&cfg, "de_l_huile_de_coude", at, at.Add(time.Hour))
	s := NewState(c, cfg, beach, at)
	act := c.Actions["ramasser_des_feuilles"]
	if m := eventGatherMult(&s, c, cfg, at, act); !nearEv(m, 6) {
		t.Errorf("gather mult %v, want 6", m)
	}
	if e := actionEnergy(&s, c, cfg, act, at); e != 1 { // 5 x 0.05 = 0.25 -> 1
		t.Errorf("energy %d, want 1", e)
	}
	if m := eventGatherMult(&s, c, cfg, at, c.Actions["ramasser_du_bois"]); !nearEv(m, 3) {
		t.Errorf("bois mult %v, want 3", m)
	}
}
