package game

import (
	"errors"
	"sort"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// presenceMini is the mini data set with a mountain of n cells: a resource on every cell but the last two, then
// adventure points and an item (the summit).
func presenceMini(t *testing.T, n int) (*content.Content, string, string) {
	t.Helper()
	c := loadMini(t)
	var res, item []string
	for id := range c.Resources {
		res = append(res, id)
	}
	for id := range c.Items {
		item = append(item, id)
	}
	sort.Strings(res)
	sort.Strings(item)
	p := content.Presence{Name: "La montagne de la fidélité", Image: "/media/7/data/presence/fond_decembre.jpg",
		ResetHour: 6, FlameDays: 7, BuybackAP: 300, BuybackMaxDays: 3, Source: "retro"}
	for i := 1; i <= n; i++ {
		cell := content.PresenceCell{Num: i, Type: content.PresenceResource, ID: res[0], Q: 50, Name: "r", X: 10, Y: 90, Source: "retro"}
		switch i {
		case n - 1:
			cell = content.PresenceCell{Num: i, Type: content.PresenceAP, Q: 150, Name: "point d'aventure", Source: "retro"}
		case n:
			cell = content.PresenceCell{Num: i, Type: content.PresenceTea, ID: item[0], Q: 1, Name: "i", Step: "sommet", Source: "retro"}
		}
		p.Cells = append(p.Cells, cell)
	}
	c.Presence = p
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	return c, res[0], item[0]
}

func TestPresenceDayResetsAtSixParis(t *testing.T) {
	c, _, _ := presenceMini(t, 30)
	cfg := config.Default()
	for _, tc := range []struct {
		now  time.Time
		want string
	}{
		{paris(2026, 12, 13, 12, 17), "2026-12-13"},
		{paris(2026, 12, 14, 5, 59), "2026-12-13"},
		{paris(2026, 12, 14, 6, 0), "2026-12-14"},
		{paris(2026, 12, 14, 0, 30), "2026-12-13"},
		{paris(2027, 3, 28, 6, 0), "2027-03-28"}, // summer time starts at 2 h that night
	} {
		if got := PresenceDay(c, cfg, tc.now); got != tc.want {
			t.Errorf("%v: day %s, want %s", tc.now, got, tc.want)
		}
	}
	// capture taken at 12:17:13 UTC (13:17:13 in Paris): resetDans 60166 s, 6 h in Paris to one second
	s := NewState(c, cfg, start, paris(2026, 12, 13, 12, 0))
	v := PresenceView(&s, c, cfg, paris(2026, 12, 13, 13, 17).Add(13*time.Second))
	if v.ResetIn != 60167 || !v.Due || v.Next != 1 || v.Mountain != 1 || v.Day != "2026-12-13" {
		t.Errorf("fresh view: %+v", v)
	}
}

func TestPresenceClimbOncePerDay(t *testing.T) {
	c, res, _ := presenceMini(t, 30)
	cfg := config.Default()
	now := paris(2026, 12, 13, 12, 17)
	s := NewState(c, cfg, start, now)
	s.Inventory = map[string]int{}
	g, err := Climb(&s, c, cfg, PresenceSaveNothing, now)
	if err != nil {
		t.Fatal(err)
	}
	if g.Num != 1 || g.Quantity != 50 || g.Doubled || g.Summit || s.Inventory[res] != 50 {
		t.Errorf("first climb: %+v, %d", g, s.Inventory[res])
	}
	v := PresenceView(&s, c, cfg, now)
	if v.Due || v.Position != 1 || v.Next != 2 || v.Streak != 1 || v.Best != 1 || v.Total != 1 {
		t.Errorf("after the climb: %+v", v)
	}
	before := clone(s)
	if _, err := Climb(&s, c, cfg, PresenceSaveNothing, paris(2026, 12, 14, 5, 59)); !IsPresenceDone(err) || !errors.Is(err, ErrRefused) {
		t.Fatalf("second climb before 6 h: %v", err)
	}
	if s.Inventory[res] != before.Inventory[res] || *s.Presence != *before.Presence {
		t.Error("the refusal changed the state")
	}
	if g, err := Climb(&s, c, cfg, PresenceSaveNothing, paris(2026, 12, 14, 6, 0)); err != nil || g.Num != 2 {
		t.Fatalf("next day at 6 h: %+v %v", g, err)
	}
	if s.Presence.Streak != 2 {
		t.Errorf("streak %d", s.Presence.Streak)
	}
}

func TestPresenceFlameDoublesResources(t *testing.T) {
	c, res, _ := presenceMini(t, 30)
	cfg := config.Default()
	day := paris(2026, 12, 1, 9, 0)
	s := NewState(c, cfg, start, day)
	s.Inventory = map[string]int{}
	for i := 0; i < 6; i++ {
		if g, err := Climb(&s, c, cfg, "", day.AddDate(0, 0, i)); err != nil || g.Doubled {
			t.Fatalf("day %d: %+v %v", i+1, g, err)
		}
	}
	if v := PresenceView(&s, c, cfg, day.AddDate(0, 0, 5)); v.Flame || v.Streak != 6 {
		t.Errorf("6 days: %+v", v)
	}
	g, err := Climb(&s, c, cfg, "", day.AddDate(0, 0, 6)) // the 7th day lights the flame and is doubled already
	if err != nil || !g.Doubled || g.Quantity != 100 || s.Inventory[res] != 6*50+100 {
		t.Fatalf("7th day: %+v %v, %d", g, err, s.Inventory[res])
	}
	if v := PresenceView(&s, c, cfg, day.AddDate(0, 0, 6)); !v.Flame || v.Streak != 7 {
		t.Errorf("flame: %+v", v)
	}
	// adventure points and items are never doubled
	s.Presence.Position = 28
	ap := s.AP
	if g, err := Climb(&s, c, cfg, "", day.AddDate(0, 0, 7)); err != nil || g.Doubled || g.Quantity != 150 || s.AP != ap+150 {
		t.Errorf("pa cell: %+v %v", g, err)
	}
}

func TestPresenceMissedDay(t *testing.T) {
	c, _, _ := presenceMini(t, 30)
	cfg := config.Default()
	day := paris(2026, 12, 1, 9, 0)
	s := NewState(c, cfg, start, day)
	s.Inventory = map[string]int{}
	for i := 0; i < 8; i++ {
		if _, err := Climb(&s, c, cfg, "", day.AddDate(0, 0, i)); err != nil {
			t.Fatal(err)
		}
	}
	// 2026-12-09 missed: the flame is out, the pawn has not moved back, the streak can be saved for 300 PA
	v := PresenceView(&s, c, cfg, day.AddDate(0, 0, 9))
	if !v.Due || v.Missed != 1 || v.Streak != 0 || v.StreakBefore != 8 || v.Flame || !v.Rescue || v.Position != 8 || v.Next != 9 {
		t.Fatalf("missed day: %+v", v)
	}
	w := clone(s)
	if _, err := Climb(&w, c, cfg, "joker", day.AddDate(0, 0, 9)); !errors.Is(err, ErrRefused) {
		t.Errorf("joker: %v", err)
	}
	// « Grimper sans sauver »: the streak restarts at 1, the cell is not doubled
	g, err := Climb(&w, c, cfg, PresenceSaveNothing, day.AddDate(0, 0, 9))
	if err != nil || g.Num != 9 || g.Doubled || w.Presence.Streak != 1 || w.Presence.Best != 8 || g.Rescued != "" {
		t.Errorf("without saving: %+v %v %+v", g, err, w.Presence)
	}
	// more missed days than the buyback allows: no rescue
	if v := PresenceView(&s, c, cfg, day.AddDate(0, 0, 12)); v.Missed != 4 || v.Rescue || v.Streak != 0 {
		t.Errorf("4 missed days: %+v", v)
	}
	if g, err := Climb(&w, c, cfg, PresenceSaveAP, day.AddDate(0, 0, 14)); err != nil || w.Presence.Streak != 1 || g.Rescued != "" {
		t.Errorf("no rescue to choose: %+v %v", g, err)
	}
}

func TestPresenceBuyback(t *testing.T) {
	c, _, _ := presenceMini(t, 30)
	cfg := config.Default()
	day := paris(2026, 12, 1, 9, 0)
	s := NewState(c, cfg, start, day)
	for i := 0; i < 7; i++ {
		if _, err := Climb(&s, c, cfg, "", day.AddDate(0, 0, i)); err != nil {
			t.Fatal(err)
		}
	}
	then := day.AddDate(0, 0, 9) // 2 days missed: 600 PA
	s.AP = 599
	before := clone(s)
	if _, err := Climb(&s, c, cfg, PresenceSaveAP, then); !errors.Is(err, ErrRefused) || s.AP != 599 || *s.Presence != *before.Presence {
		t.Fatalf("not enough PA: %v, %d", err, s.AP)
	}
	s.AP = 700
	g, err := Climb(&s, c, cfg, PresenceSaveAP, then)
	if err != nil || s.AP != 100 || s.Presence.Streak != 8 || !g.Doubled || g.Rescued != "600 PA" {
		t.Fatalf("buyback: %+v %v, AP %d, %+v", g, err, s.AP, s.Presence)
	}
	if v := PresenceView(&s, c, cfg, then); !v.Flame || v.Missed != 0 {
		t.Errorf("after the buyback: %+v", v)
	}
}

func TestPresenceSummitStartsNewMountain(t *testing.T) {
	c, _, item := presenceMini(t, 3)
	cfg := config.Default()
	day := paris(2026, 12, 1, 9, 0)
	s := NewState(c, cfg, start, day)
	s.Inventory = map[string]int{}
	var g PresenceGain
	for i := 0; i < 3; i++ {
		var err error
		if g, err = Climb(&s, c, cfg, "", day.AddDate(0, 0, i)); err != nil {
			t.Fatal(err)
		}
	}
	if !g.Summit || g.Num != 3 || s.Inventory[item] != 1 {
		t.Errorf("summit: %+v, %d", g, s.Inventory[item])
	}
	v := PresenceView(&s, c, cfg, day.AddDate(0, 0, 3))
	if v.Mountain != 2 || v.Position != 0 || v.Next != 1 || v.Summits != 1 || v.Total != 3 || v.Streak != 3 {
		t.Errorf("new mountain: %+v", v)
	}
	if g, err := Climb(&s, c, cfg, "", day.AddDate(0, 0, 3)); err != nil || g.Num != 1 || s.Presence.Streak != 4 {
		t.Errorf("first cell of the 2nd mountain: %+v %v", g, err)
	}
}

func TestPresencePausedRefused(t *testing.T) {
	c, _, _ := presenceMini(t, 30)
	cfg := config.Default()
	now := paris(2026, 12, 13, 12, 0)
	s := NewState(c, cfg, start, now)
	s.PausedAt, s.PausedUntil = now.Add(-time.Hour), now.Add(48*time.Hour)
	if _, err := Climb(&s, c, cfg, "", now); !errors.Is(err, ErrRefused) || s.Presence != nil {
		t.Errorf("pause: %v", err)
	}
}

// The data file holds the 30 cells of the capture.
func TestPresenceRealData(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	p := c.Presence
	if len(p.Cells) != 30 || p.ResetHour != 6 || p.FlameDays != 7 || p.BuybackAP != 300 || p.BuybackMaxDays != 3 {
		t.Fatalf("presence.yaml: %d cells, %+v", len(p.Cells), p)
	}
	for n, want := range map[int]string{7: "boussole_electronique", 21: "veste_en_toile", 28: "arc_de_chasse", 30: "boite_de_the"} {
		if p.Cells[n-1].ID != want {
			t.Errorf("cell %d: %s", n, p.Cells[n-1].ID)
		}
	}
	if p.Cells[13].Type != content.PresenceAP || p.Cells[13].Q != 150 || p.Cells[0].ID != "coquillage" || p.Cells[0].X != 10.62 {
		t.Errorf("cells 1 and 14: %+v %+v", p.Cells[0], p.Cells[13])
	}
}
