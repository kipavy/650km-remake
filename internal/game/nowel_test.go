package game

import (
	"errors"
	"slices"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func loadData(t *testing.T) *content.Content {
	t.Helper()
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func actionIDs(acts []content.Action) []string {
	var out []string
	for _, a := range acts {
		out = append(out, a.ID)
	}
	return out
}

// nowelPlayer is a player of the real data on the crique sauvage of Shaolan.
func nowelPlayer(t *testing.T, c *content.Content, cfg config.Config, now time.Time) State {
	t.Helper()
	p, ok := criquePos(c, "shaolan")
	if !ok {
		t.Fatal("no crique on shaolan")
	}
	s := NewState(c, cfg, p, now)
	s.Inventory = map[string]int{}
	return s
}

func TestNowelGrid(t *testing.T) {
	c := loadData(t)
	is, ok := c.Islands["nowel"]
	if !ok {
		t.Fatal("no island nowel")
	}
	got := map[string]int{}
	for _, row := range is.Grid {
		for _, id := range row {
			got[id]++
		}
	}
	want := map[string]int{"banquise": 42, "plaine_enneigee": 20, "colline_enneigee": 14, "montagne_enneigee": 3, "arbre_de_nowel": 1, "crique_sauvage": 1}
	for id, n := range want {
		if got[id] != n {
			t.Errorf("%s: %d cells, want %d (wiki)", id, got[id], n)
		}
	}
	if is.Grid[4][4] != "arbre_de_nowel" || is.Grid[8][8] != "crique_sauvage" {
		t.Errorf("E5 %s, I9 %s", is.Grid[4][4], is.Grid[8][8])
	}
	for _, id := range []string{"pingouin_de_nowel", "ours_de_nowel", "python_de_nowel"} {
		if a, ok := c.Animals[id]; !ok || a.Level != 0 {
			t.Errorf("animal %s: %+v", id, a)
		}
	}
	if c.Animals["ours_de_nowel"].Loot["sucre_d_orge"] != 2 {
		t.Errorf("ours de Nowel loot %v (wiki: 2 sucres d'orge)", c.Animals["ours_de_nowel"].Loot)
	}
	if _, ok := c.Animals["le_grinch"]; ok {
		t.Error("the Grinch is a hunt, not an animal")
	}
}

func TestNowelSeason(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	dec20 := paris(2026, 12, 20, 10, 0)
	s := nowelPlayer(t, c, cfg, dec20)
	from := s.Pos
	if !slices.Contains(actionIDs(Available(&s, c, cfg, dec20)), c.Nowel.Flight.ID) {
		t.Fatal("no flight on 20/12")
	}
	if slices.Contains(actionIDs(Available(&s, c, cfg, paris(2027, 1, 10, 10, 0))), c.Nowel.Flight.ID) {
		t.Error("flight offered on 10/01")
	}
	s.Vitals[content.Energie] = 0 // the flight is free (wiki)
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: c.Nowel.Flight.ID}, dec20)
	if err != nil {
		t.Fatal(err)
	}
	if s.Pos.Island != "nowel" || content.CellLabel(s.Pos.Row, s.Pos.Col) != "I9" || s.NowelFrom == nil || *s.NowelFrom != from {
		t.Fatalf("after the flight: %+v from %v", s.Pos, s.NowelFrom)
	}
	if s.Inventory["fronde_a_neige"] != 1 || len(res.Messages) == 0 {
		t.Errorf("arrival: %v %v", s.Inventory, res.Messages)
	}
	acts := actionIDs(Available(&s, c, cfg, dec20))
	if slices.Contains(acts, ActionDolphin) || !slices.Contains(acts, c.Nowel.Return.ID) {
		t.Errorf("on the crique of Nowel: %v", acts)
	}
	// End of the season: back to NowelFrom in Advance, once.
	Advance(&s, c, cfg, paris(2027, 1, 6, 0, 1))
	if s.Pos != from || s.NowelFrom != nil {
		t.Errorf("after the season: %+v, from %v", s.Pos, s.NowelFrom)
	}
	// The flight back from I9.
	s = nowelPlayer(t, c, cfg, dec20)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: c.Nowel.Flight.ID}, dec20); err != nil {
		t.Fatal(err)
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: c.Nowel.Return.ID}, dec20); err != nil || s.Pos != from || s.NowelFrom != nil {
		t.Errorf("flight back: %+v, %v", s.Pos, err)
	}
	// An admin override opens Nowel out of season.
	cfg.World.Overrides.Nowel = []config.Window{{From: paris(2027, 3, 1, 0, 0), Until: paris(2027, 3, 2, 0, 0), Open: true}}
	s = nowelPlayer(t, c, cfg, paris(2027, 3, 1, 12, 0))
	if !slices.Contains(actionIDs(Available(&s, c, cfg, paris(2027, 3, 1, 12, 0))), c.Nowel.Flight.ID) {
		t.Error("override ignored")
	}
}

// at puts s on cell label of Nowel.
func at(s *State, label string) {
	r, col, _ := content.ParseCell(label)
	s.Pos = Pos{Island: "nowel", Row: r, Col: col}
	from := Pos{Island: "shaolan"}
	s.NowelFrom = &from
}

func TestGrinchByHour(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	day := func(h, m int) time.Time { return paris(2026, 12, 20, h, m) }
	s := nowelPlayer(t, c, cfg, day(0, 0))
	grinch := c.Nowel.Grinch.Action.ID
	for _, tc := range []struct {
		cell string
		h, m int
		here bool
	}{{"I5", 7, 59, true}, {"I5", 8, 0, false}, {"F3", 8, 0, true}, {"B5", 12, 30, true}, {"B5", 16, 30, false}, {"A9", 16, 30, false}, {"A9", 18, 0, true}, {"A9", 23, 59, true}} {
		at(&s, tc.cell)
		if got := slices.Contains(actionIDs(Available(&s, c, cfg, day(tc.h, tc.m))), grinch); got != tc.here {
			t.Errorf("%s at %02d:%02d: Grinch %v, want %v", tc.cell, tc.h, tc.m, got, tc.here)
		}
	}
	at(&s, "A9")
	s.Vitals[content.Energie] = 100
	s.Inventory = map[string]int{"boule_de_neige": 4, "fronde_a_neige": 1}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: grinch}, day(19, 0)); !errors.Is(err, ErrRefused) || s.Inventory["boule_de_neige"] != 4 {
		t.Errorf("4 snowballs: %v", err)
	}
	s.Inventory["boule_de_neige"] = 6
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: grinch}, day(19, 0)); err != nil || s.Inventory["tete_de_grinch"] != 1 || s.Inventory["boule_de_neige"] != 1 {
		t.Errorf("hunt: %v %v", s.Inventory, err)
	}
}

// A coma on Nowel that lasts past the end of the season: the player wakes up off Nowel, on its own island.
func TestNowelComaAtSeasonEnd(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	dec20 := paris(2026, 12, 20, 10, 0)
	s := nowelPlayer(t, c, cfg, dec20)
	from := s.Pos
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: c.Nowel.Flight.ID}, dec20); err != nil {
		t.Fatal(err)
	}
	jan5 := paris(2027, 1, 5, 23, 30)
	Advance(&s, c, cfg, jan5)
	if s.Pos.Island != "nowel" {
		t.Fatalf("not on Nowel on 05/01: %+v", s.Pos)
	}
	enterComa(&s, cfg, jan5)
	jan6 := paris(2027, 1, 6, 12, 0)
	if !jan6.After(s.ComaUntil) {
		t.Fatalf("the coma lasts until %v", s.ComaUntil)
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: ActionComaExit}, jan6); err != nil {
		t.Fatal(err)
	}
	if s.InComa || s.Pos.Island == "nowel" || s.Pos.Island != from.Island || s.NowelFrom != nil {
		t.Errorf("woke up at %+v (coma %v, from %v)", s.Pos, s.InComa, s.NowelFrom)
	}
}

// The animals of Nowel are animals of the bestiary, met on the snowy terrains: the loot of an event (4a) applies to
// them like to any animal.
func TestNowelAnimalsEventLoot(t *testing.T) {
	c := loadData(t)
	cfg := quietCfg()
	met := map[string]bool{}
	for _, row := range c.Islands["nowel"].Grid {
		for _, id := range row {
			for _, a := range c.Terrains[id].Animals {
				met[a] = true
			}
		}
	}
	if !met["ours_de_nowel"] || !met["pingouin_de_nowel"] {
		t.Fatalf("animals met on Nowel: %v", met)
	}
	at := paris(2026, 12, 20, 15, 0)
	c.Events.Events = append(c.Events.Events, content.Event{ID: "test_nowel", Name: "Test", Kind: content.EventMicro, Source: "guess",
		Effects: []content.EventEffect{{Type: content.EffectExtraLoot, Animal: "ours_de_nowel", Loot: map[string]int{"sucre_d_orge": 3}}}})
	forceEvent(&cfg, "test_nowel", at.Add(-time.Hour), at.Add(time.Hour))
	s := nowelPlayer(t, c, cfg, at)
	if got := eventLoot(&s, c, cfg, at, c.Animals["ours_de_nowel"]); got["sucre_d_orge"] != 3 {
		t.Errorf("event loot of the ours de Nowel: %v", got)
	}
	if got := eventLoot(&s, c, cfg, at.Add(2*time.Hour), c.Animals["ours_de_nowel"]); len(got) != 0 {
		t.Errorf("after the event: %v", got)
	}
}

// The gifts of the tree give the items defined by plan 4a (events.yaml, haka.yaml), without redefining them.
func TestNowelGiftsWithItemsOf4a(t *testing.T) {
	c := loadData(t)
	prizes := map[string]bool{}
	for _, g := range c.Nowel.Gifts {
		for _, p := range g.Prizes {
			for id := range p {
				prizes[id] = true
			}
		}
	}
	for _, id := range []string{"savon_de_marseille", "kit_de_couture", "pierre_d_affutage", "fil_et_aiguille", "boite_de_pansements", "squelette_d_animal"} {
		if _, ok := c.Items[id]; !ok || !prizes[id] {
			t.Errorf("%s: item %v, prize %v", id, ok, prizes[id])
		}
	}
}

// One Grinch hunt per day (guess), and the sling must be equipped when it is an equippable item.
func TestGrinchOncePerDayAndEquipped(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	grinch := c.Nowel.Grinch.Action.ID
	s := nowelPlayer(t, c, cfg, paris(2026, 12, 20, 0, 0))
	at(&s, "A9")
	s.Vitals[content.Energie] = 100
	s.Inventory = map[string]int{"boule_de_neige": 20, "fronde_a_neige": 1}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: grinch}, paris(2026, 12, 20, 19, 0)); err != nil {
		t.Fatal(err)
	}
	before := clone(s)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: grinch}, paris(2026, 12, 20, 20, 0)); !errors.Is(err, ErrRefused) || s.Inventory["boule_de_neige"] != before.Inventory["boule_de_neige"] {
		t.Errorf("second hunt the same day: %v", err)
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: grinch}, paris(2026, 12, 21, 19, 0)); err != nil || s.Inventory["tete_de_grinch"] != 2 {
		t.Errorf("next day: %v %v", err, s.Inventory)
	}
	// An equippable sling must be equipped.
	it := c.Items["fronde_a_neige"]
	it.Slot = WeaponSlot
	c.Items["fronde_a_neige"] = it
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: grinch}, paris(2026, 12, 22, 19, 0)); !errors.Is(err, ErrRefused) {
		t.Errorf("sling not equipped: %v", err)
	}
	s.Equipped[WeaponSlot] = "fronde_a_neige"
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: grinch}, paris(2026, 12, 22, 19, 0)); err != nil {
		t.Errorf("sling equipped: %v", err)
	}
}

func TestCadeauVert(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	now := paris(2026, 12, 20, 10, 0)
	s := nowelPlayer(t, c, cfg, now)
	at(&s, "E5")
	vert := "prendre_un_cadeau_vert"
	if !slices.Contains(actionIDs(Available(&s, c, cfg, now)), vert) {
		t.Fatal("no green gift at the tree")
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: vert}, now); !errors.Is(err, ErrRefused) {
		t.Errorf("without a head: %v", err)
	}
	s.Inventory = map[string]int{"tete_de_grinch": 1}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: vert}, now); err != nil || s.Inventory["tete_de_grinch"] != 0 || s.Inventory["sucre_d_orge"] != 150 {
		t.Errorf("green gift: %v %v", s.Inventory, err)
	}
	// A blue gift costs 20 sucres d'orge.
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "prendre_un_cadeau_bleu"}, now); err != nil || s.Inventory["sucre_d_orge"] != 130 {
		t.Errorf("blue gift: %v %v", s.Inventory, err)
	}
	// A gift is not offered away from the tree.
	at(&s, "E6")
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: vert}, now); !errors.Is(err, ErrRefused) {
		t.Errorf("away from the tree: %v", err)
	}
}

func TestNowelModerators(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	now := paris(2026, 12, 20, 10, 0)
	s := nowelPlayer(t, c, cfg, now)
	s.Inventory = map[string]int{"boule_de_neige": 10}
	for i, m := range c.Nowel.Moderators.List {
		at(&s, m.Cell)
		id := c.Nowel.ModeratorAction(m).ID
		if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, now); err != nil {
			t.Fatalf("%s: %v", m.Name, err)
		}
		if slices.Contains(actionIDs(Available(&s, c, cfg, now)), id) {
			t.Errorf("%s offered twice", m.Name)
		}
		if got := s.Inventory["bonnet_de_nowel"]; (i < 4 && got != 0) || (i == 4 && got != 1) {
			t.Errorf("after %d moderators: %d bonnets", i+1, got)
		}
	}
	if s.Inventory["boule_de_neige"] != 5 {
		t.Errorf("snowballs %d", s.Inventory["boule_de_neige"])
	}
	if id, ok := nowelActionID(c, c.Nowel.Flight.RetroID); !ok || id != c.Nowel.Flight.ID {
		t.Error("retro id of the flight")
	}
}

func TestSnowballs(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	now := paris(2026, 12, 20, 10, 0)
	s := nowelPlayer(t, c, cfg, now)
	at(&s, "E4")
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "faire_des_boules_de_neige"}, now); err != nil {
		t.Fatal(err)
	}
	if n := s.Inventory["boule_de_neige"]; n < 1 || n > 3 || s.Vitals[content.Energie] != 98 {
		t.Errorf("snowballs %d, energy %d", n, s.Vitals[content.Energie])
	}
}
