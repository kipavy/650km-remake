package game

import (
	"slices"
	"strings"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

func brotherAt(t *testing.T, c *content.Content, id string) (content.Brother, Pos) {
	t.Helper()
	for _, b := range c.Brothers.List {
		if b.ID == id {
			r, col, err := content.ParseCell(b.Cell)
			if err != nil {
				t.Fatal(err)
			}
			return b, Pos{Island: b.Island, Row: r, Col: col}
		}
	}
	t.Fatalf("no brother %s", id)
	return content.Brother{}, Pos{}
}

// Chuck (Shaolan C6, a#1126) is listed at 23:33 and 11:41 on the retro, outside the 01h00-07h30 of the wiki: he is there
// at every hour. The other brothers keep the hours of the wiki (Jack, Inaho E5, 10h00 to 16h00; Vince, Namoha E6, three
// windows).
func TestBrothersHours(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	if len(c.Brothers.List) != 6 {
		t.Fatalf("%d brothers", len(c.Brothers.List))
	}
	listed := func(id string, h, m int) bool {
		b, p := brotherAt(t, c, id)
		s := NewState(c, cfg, p, paris(2026, 11, 10, 12, 0))
		s.Pos = p
		for _, a := range Available(&s, c, cfg, paris(2026, 12, 1, h, m)) {
			if a.ID == b.Action.ID {
				return true
			}
		}
		return false
	}
	for _, tc := range []struct {
		id   string
		h, m int
		want bool
	}{
		{"chuck", 23, 33, true}, {"chuck", 11, 41, true}, {"chuck", 3, 0, true},
		{"jack", 9, 59, false}, {"jack", 10, 0, true}, {"jack", 15, 59, true}, {"jack", 16, 0, false},
		{"vince", 3, 30, true}, {"vince", 11, 30, true}, {"vince", 12, 30, false}, {"vince", 19, 0, true},
		{"mike", 21, 59, true}, {"mike", 22, 0, false},
	} {
		if got := listed(tc.id, tc.h, tc.m); got != tc.want {
			t.Errorf("%s at %02d:%02d: listed %v, want %v", tc.id, tc.h, tc.m, got, tc.want)
		}
	}
	chuck, _ := brotherAt(t, c, "chuck")
	if chuck.Action.RetroID != 1126 || chuck.Action.Name != "Négocier avec Chuck" || !chuck.AnyHour {
		t.Errorf("chuck %+v", chuck)
	}
	if id, ok := WorldActionID(c, 1126); !ok || id != chuck.Action.ID {
		t.Errorf("a#1126 -> %q %v", id, ok)
	}
}

// Négocier avec Chuck: without clothes he lists his trades; with 2 sets en tissu he gives a set en toile (wiki).
func TestNegotiateWithChuck(t *testing.T) {
	c := loadData(t)
	cfg := config.Default()
	now := paris(2026, 12, 1, 12, 46)
	chuck, p := brotherAt(t, c, "chuck")
	s := NewState(c, cfg, p, now)
	s.Pos = p
	s.Inventory = map[string]int{}
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: chuck.Action.ID}, now)
	if err != nil {
		t.Fatal(err)
	}
	if msg := strings.Join(res.Messages, "\n"); !strings.Contains(msg, chuck.Dialogue) || !strings.Contains(msg, "Vous n'avez rien à échanger avec Chuck.") {
		t.Errorf("without clothes: %q", msg)
	}
	tissu := chuck.Trades[0]
	if !strings.Contains(tissu.Label, "tissu") || tissu.Give["veste_en_tissu"] != 2 || tissu.Get["veste_en_toile"] != 1 {
		t.Fatalf("first trade %+v", tissu)
	}
	for id, n := range tissu.Give {
		s.Inventory[id] = n
	}
	s.Inventory["veste_en_tissu"]++
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: chuck.Action.ID}, now); err != nil {
		t.Fatal(err)
	}
	for id := range tissu.Get {
		if s.Inventory[id] != 1 {
			t.Errorf("%s: %d, want 1", id, s.Inventory[id])
		}
	}
	if s.Inventory["veste_en_tissu"] != 1 || s.Inventory["calot_en_tissu"] != 0 {
		t.Errorf("after the trade: %v", s.Inventory)
	}
	jack, jp := brotherAt(t, c, "jack")
	s.Pos = jp
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: jack.Action.ID}, paris(2026, 12, 1, 20, 0)); err == nil {
		t.Error("Jack answered at 20:00")
	}
	if slices.ContainsFunc(c.Brothers.List, func(b content.Brother) bool { return len(b.Trades) == 0 }) {
		t.Error("a brother without trades")
	}
}
