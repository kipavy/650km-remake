package game

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func TestWorldAtDeterministic(t *testing.T) {
	c := loadMini(t)
	now := paris(2026, 12, 6, 15, 0) // a Sunday
	a, b := config.Default(), config.Default()
	w1, w2 := WorldAt(c, a, now), WorldAt(c, b, now)
	if !reflect.DeepEqual(w1, w2) || !reflect.DeepEqual(w1, WorldAt(c, a, now)) {
		t.Fatalf("same seed and date, different worlds:\n%+v\n%+v", w1, w2)
	}
	if !w1.RuinsOpen || w1.RuinSession != "2026-12-06" || w1.HakaWeek != "2026-11-30" || w1.NowelOpen {
		t.Errorf("world of Sunday 6/12: %+v", w1)
	}
	b.World.Seed = a.World.Seed + 1
	if WorldAt(c, b, now).HakaSeed == w1.HakaSeed {
		t.Error("another seed draws the same Haka stock")
	}
	// The Haka week starts on Monday at 4:00 (Paris).
	if got := WorldAt(c, a, paris(2026, 12, 7, 3, 59)); got.HakaWeek != "2026-11-30" || got.HakaSeed != w1.HakaSeed {
		t.Errorf("Monday 3:59: %+v", got)
	}
	if got := WorldAt(c, a, paris(2026, 12, 7, 4, 0)); got.HakaWeek != "2026-12-07" || got.HakaSeed == w1.HakaSeed {
		t.Errorf("Monday 4:00: %+v", got)
	}
	if got := WorldAt(c, a, paris(2026, 12, 20, 12, 0)); !got.NowelOpen {
		t.Errorf("20/12: Nowel closed: %+v", got)
	}
	if got := WorldAt(c, a, paris(2027, 1, 10, 12, 0)); got.NowelOpen {
		t.Errorf("10/01: Nowel open: %+v", got)
	}
}

func TestWorldOverrideWins(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	tue := paris(2026, 12, 8, 0, 0)
	cfg.World.Overrides.Ruins = []config.Window{{From: tue.Add(10 * time.Hour), Until: tue.Add(12 * time.Hour), Open: true}}
	for _, tc := range []struct {
		at   time.Time
		open bool
	}{{tue.Add(9 * time.Hour), false}, {tue.Add(10 * time.Hour), true}, {tue.Add(11*time.Hour + 59*time.Minute), true}, {tue.Add(12 * time.Hour), false}} {
		w := WorldAt(c, cfg, tc.at)
		if w.RuinsOpen != tc.open {
			t.Errorf("%v: ruins open %v, want %v", tc.at, w.RuinsOpen, tc.open)
		}
		if tc.open && w.RuinSession != "2026-12-08" {
			t.Errorf("%v: session %q", tc.at, w.RuinSession)
		}
	}
	// A closing override wins over the Sunday calendar, in its window only.
	sun := paris(2026, 12, 6, 0, 0)
	cfg.World.Overrides.Ruins = []config.Window{{From: sun, Until: sun.Add(6 * time.Hour)}}
	if WorldAt(c, cfg, sun.Add(time.Hour)).RuinsOpen || !WorldAt(c, cfg, sun.Add(7*time.Hour)).RuinsOpen {
		t.Error("closing override")
	}
	// The overrides read at each request (OverridesAt) count like the fixed ones; Nowel and the Haka reroll too.
	calls := 0
	cfg.World.Overrides = config.WorldOverrides{}
	cfg.World.OverridesAt = func(now time.Time) config.WorldOverrides {
		calls++
		return config.WorldOverrides{Nowel: []config.Window{{From: tue, Until: tue.Add(time.Hour), Open: true}}, HakaReroll: 1}
	}
	w := WorldAt(c, cfg, tue)
	base := WorldAt(c, config.Default(), tue)
	if calls == 0 || !w.NowelOpen || w.HakaSeed == base.HakaSeed || w.HakaWeek == base.HakaWeek {
		t.Errorf("OverridesAt not applied: %+v (calls %d)", w, calls)
	}
}

// oldState is a player saved by plan 3b, before the world fields.
const oldState = `{"Vitals":{"energie":80,"faim":90,"hygiene":70,"sante":100,"soif":60},"Pos":{"Island":"test","Row":4,"Col":4},
"Start":{"Island":"test","Row":4,"Col":4},"Inventory":{"bois":3},"Equipped":{},"Level":2,"AptitudePoints":0,"Aptitudes":{},
"ComaUntil":"0001-01-01T00:00:00Z","InComa":false,"NapDay":"","LastHour":"2026-11-28T12:00:00Z","LastEnergy":"2026-11-28T12:00:00Z",
"LastDay":"2026-11-28","Log":null,"DailyDone":{"x":"2026-11-28"},"AP":12,"ShopPoints":40,"ShopDay":"2026-11-28"}`

func TestOldStateLoadsWithWorldFields(t *testing.T) {
	var s State
	if err := json.Unmarshal([]byte(oldState), &s); err != nil {
		t.Fatal(err)
	}
	if s.Ruin != nil || s.Quests != nil || s.Devotion != nil || s.Offering != nil || s.NowelFrom != nil || s.AP != 12 {
		t.Fatalf("old state: %+v", s)
	}
	out, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"Ruin", "Quests", "Devotion", "Offering", "NowelFrom"} {
		if strings.Contains(string(out), `"`+k+`"`) {
			t.Errorf("empty %s saved", k)
		}
	}

	s.Ruin = &RuinRun{Island: "shaolan", Cell: "A1", Session: "2026-12-06", Done: map[string]bool{"A1": true}}
	s.Quests = map[string]QuestProgress{"omelette": {Step: "2"}}
	s.Devotion = map[string]int{"mokona": 3}
	s.Offering = &Offering{Ancient: "mokona", Needs: map[string]int{"bois": 10}}
	s.NowelFrom = &Pos{Island: "test", Row: 1, Col: 1}
	want := clone(s)
	w := clone(s)
	w.Ruin.Cell = "B2"
	w.Ruin.Done["B2"] = true
	w.Quests["omelette"] = QuestProgress{Step: "3"}
	w.Quests["autre"] = QuestProgress{}
	w.Devotion["mokona"] = 9
	w.Offering.Needs["bois"] = 1
	w.Offering.Ancient = "inaho"
	w.NowelFrom.Row = 8
	if !reflect.DeepEqual(s, want) {
		t.Errorf("changing the clone changed the original:\n%+v\n%+v", s, want)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var back State
	if err := json.Unmarshal(b, &back); err != nil || !reflect.DeepEqual(normalize(back), normalize(s)) {
		t.Errorf("round trip: %v\n%+v\n%+v", err, back, s)
	}
}

func TestWorldKindsMatchContent(t *testing.T) {
	var got []string
	for _, k := range worldKinds {
		got = append(got, k.prefix)
	}
	if !reflect.DeepEqual(got, content.WorldKindPrefixes) {
		t.Errorf("game world kinds %v, content %v", got, content.WorldKindPrefixes)
	}
}

// A world action of the data reaches its sub-plan; until the sub-plan handles it, it is refused and nothing changes.
func TestWorldKindDispatch(t *testing.T) {
	c := richMini(t)
	for _, k := range content.WorldKindPrefixes {
		id := k + "test"
		c.Actions[id] = content.Action{ID: id, Name: id, Kind: k + "x", RetroID: 2000, RetroIDSource: "guess", Source: "guess"}
		tr := c.Terrains["plage"]
		tr.Actions = []string{id}
		c.Terrains["plage"] = tr
		s := newBeach(c)
		before := clone(s)
		if !hasAction(Available(&s, c, config.Default(), noon), id) {
			t.Fatalf("%s not available", id)
		}
		_, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: id}, noon)
		refused(t, err)
		if !reflect.DeepEqual(s, before) {
			t.Errorf("%s: refused action changed the state", id)
		}
	}
}

// The socle hooks are neutral: no event, no Ancient bonus, no world action.
func TestWorldHooksNeutral(t *testing.T) {
	c := richMini(t)
	cfg := config.Default()
	s := newBeach(c)
	act := c.Actions["ramasser_des_feuilles"]
	if m := eventGatherMult(&s, c, cfg, noon, act); m != 1 {
		t.Errorf("eventGatherMult %v", m)
	}
	if y := eventGatherYield(&s, c, cfg, noon, act); y != act.Yields {
		t.Errorf("eventGatherYield %q", y)
	}
	if e := actionEnergy(&s, c, cfg, act, noon); e != act.Energy {
		t.Errorf("energy %d, want %d", e, act.Energy)
	}
	if m := eventAptitudeMult(&s, c, cfg, noon, "scout"); m != 1 {
		t.Errorf("eventAptitudeMult %v", m)
	}
	if l := eventLoot(&s, c, cfg, noon, content.Animal{ID: "loup"}); l != nil {
		t.Errorf("eventLoot %v", l)
	}
	if b := ancientGatherBonus(&s, c, cfg, "bois"); b != 0 {
		t.Errorf("ancientGatherBonus %v", b)
	}
	if a, d, h := ancientCombatBonus(&s, c); a != 0 || d != 0 || h != 0 {
		t.Errorf("ancientCombatBonus %d %d %d", a, d, h)
	}
	if as := worldActions(&s, c, cfg, noon); len(as) != 0 {
		t.Errorf("world actions %v", as)
	}
	if _, ok := QuestAt(&s, "omelette"); ok {
		t.Error("QuestAt without the quest engine")
	}
	if id, ok := WorldActionID(c, 2000); ok {
		t.Errorf("WorldActionID 2000 = %q", id)
	}
}

func TestUseIdolRaisesAptitude(t *testing.T) {
	c := richMini(t)
	c.Aptitudes["symbiose"] = content.Aptitude{ID: "symbiose", Name: "Symbiose", Max: 2, Ancient: true, Source: "wiki"}
	c.Items["idole_de_shaolan"] = content.Item{ID: "idole_de_shaolan", Name: "Idole de Shaolan", Category: "artefact",
		Use: &content.ItemUse{Aptitude: map[string]int{"symbiose": 1}}, RetroID: 3065, RetroIDSource: "guess", Source: "wiki"}
	s := newBeach(c)
	s.Inventory["idole_de_shaolan"] = 3
	if _, err := Use(&s, c, config.Default(), "idole_de_shaolan", 2, noon); err != nil {
		t.Fatal(err)
	}
	if s.Aptitudes["symbiose"] != 2 || s.Inventory["idole_de_shaolan"] != 1 {
		t.Fatalf("aptitude %d, idols %d", s.Aptitudes["symbiose"], s.Inventory["idole_de_shaolan"])
	}
	_, err := Use(&s, c, config.Default(), "idole_de_shaolan", 1, noon)
	refused(t, err) // at the maximum
	// No point can be spent on an aptitude of the Ancients.
	s = newBeach(c)
	s.AptitudePoints = 5
	refused(t, Allocate(&s, c, config.Default(), "symbiose", 1, noon))
}
