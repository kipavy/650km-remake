package game

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
)

func tradePair(t *testing.T, now time.Time) (*State, *State) {
	t.Helper()
	c := loadMini(t)
	cfg := config.Default()
	start := Pos{Island: "test", Row: 1, Col: 2}
	a := NewState(c, cfg, start, now)
	b := NewState(c, cfg, start, now)
	a.Inventory = map[string]int{"bois": 50, "feuille": 10}
	for _, s := range []*State{&a, &b} {
		s.Level, s.Created = TradeMinLevel+1, now.Add(-TradeMinAge)
	}
	b.Inventory = map[string]int{"feuille": 30, "fruits_et_legumes": 5}
	return &a, &b
}

func TestTradeConservesResources(t *testing.T) {
	c := loadMini(t)
	now := time.Date(2026, 11, 21, 17, 0, 0, 0, time.UTC)
	a, b := tradePair(t, now)
	before := map[string]int{}
	for _, s := range []*State{a, b} {
		for id, q := range s.Inventory {
			before[id] += q
		}
	}
	give, want := map[string]int{"bois": 20}, map[string]int{"feuille": 30}
	if _, _, err := ApplyTrade(a, b, c, config.Default(), give, want, now); err != nil {
		t.Fatal(err)
	}
	after := map[string]int{}
	for _, s := range []*State{a, b} {
		for id, q := range s.Inventory {
			after[id] += q
		}
	}
	if !reflect.DeepEqual(before, after) {
		t.Errorf("sums changed: %v -> %v", before, after)
	}
	if a.Inventory["bois"] != 30 || a.Inventory["feuille"] != 40 || b.Inventory["bois"] != 20 {
		t.Errorf("A %v, B %v", a.Inventory, b.Inventory)
	}
	if _, ok := b.Inventory["feuille"]; ok {
		t.Error("an empty stock is kept at 0")
	}
}

func TestTradeRefusalLeavesStatesUntouched(t *testing.T) {
	c := loadMini(t)
	now := time.Date(2026, 11, 21, 17, 0, 0, 0, time.UTC)
	for name, edit := range map[string]func(a, b *State) (map[string]int, map[string]int){
		"stock": func(a, b *State) (map[string]int, map[string]int) {
			return map[string]int{"bois": 10}, map[string]int{"feuille": 31}
		},
		"sender": func(a, b *State) (map[string]int, map[string]int) { return map[string]int{"bois": 51}, nil },
		"cell": func(a, b *State) (map[string]int, map[string]int) {
			b.Pos.Col++
			return map[string]int{"bois": 1}, nil
		},
		"coma": func(a, b *State) (map[string]int, map[string]int) {
			a.InComa, a.ComaUntil = true, now.Add(time.Hour)
			return map[string]int{"bois": 1}, nil
		},
	} {
		a, b := tradePair(t, now)
		give, want := edit(a, b)
		ca, cb := clone(*a), clone(*b)
		_, _, err := ApplyTrade(a, b, c, config.Default(), give, want, now)
		if !errors.Is(err, ErrRefused) {
			t.Errorf("%s: %v", name, err)
		}
		if !reflect.DeepEqual(*a, ca) || !reflect.DeepEqual(*b, cb) {
			t.Errorf("%s: a state changed", name)
		}
	}
}

func TestTradeResourcesOnly(t *testing.T) {
	c := loadMini(t)
	for _, bad := range []struct{ give, want map[string]int }{
		{map[string]int{"manuel_de_survie_1": 1}, nil},
		{map[string]int{"bois": 1}, map[string]int{"remede": 1}},
		{map[string]int{"ficelle": 1}, nil},
		{map[string]int{"bois": 101}, nil},
		{map[string]int{"bois": 100, "feuille": 100, "fruits_et_legumes": 1}, nil},
		{map[string]int{"bois": 1}, map[string]int{"bois": 100, "feuille": 100, "fruits_et_legumes": 1}},
		{map[string]int{"bois": 0}, nil},
		{nil, map[string]int{"bois": 1}},
		{map[string]int{"inconnu": 1}, nil},
	} {
		if err := ValidateOffer(c, bad.give, bad.want); !errors.Is(err, ErrRefused) {
			t.Errorf("%v / %v accepted", bad.give, bad.want)
		}
	}
	if err := ValidateOffer(c, map[string]int{"bois": 100, "feuille": 100}, map[string]int{"fruits_et_legumes": 100}); err != nil {
		t.Errorf("200 units: %v", err)
	}
}

func TestTradeSpoilageBeforeCheck(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	evening := time.Date(2026, 11, 21, 22, 30, 0, 0, time.UTC) // 23:30 in Paris
	a, b := tradePair(t, evening)
	give := map[string]int{"bois": 1}
	want := map[string]int{"fruits_et_legumes": 5} // 5 units, 5 spoil per day
	cb := clone(*b)
	ca := clone(*a)
	_, _, err := ApplyTrade(a, b, c, cfg, give, want, evening.Add(time.Hour)) // past midnight
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("after midnight: %v", err)
	}
	if !reflect.DeepEqual(*b, cb) || !reflect.DeepEqual(*a, ca) {
		t.Error("refusal changed a state")
	}
	if _, _, err := ApplyTrade(a, b, c, cfg, give, want, evening); err != nil {
		t.Fatalf("before midnight: %v", err)
	}
}

func TestTradeDayStart(t *testing.T) {
	cfg := config.Default()
	paris := cfg.Location
	for _, c := range []struct{ now, want time.Time }{
		{time.Date(2026, 11, 21, 0, 59, 0, 0, paris), time.Date(2026, 11, 20, 1, 0, 0, 0, paris)},
		{time.Date(2026, 11, 21, 1, 0, 0, 0, paris), time.Date(2026, 11, 21, 1, 0, 0, 0, paris)},
		// end of summer time: 25 October 2026, 3:00 CEST -> 2:00 CET
		{time.Date(2026, 10, 25, 0, 59, 0, 0, paris), time.Date(2026, 10, 24, 1, 0, 0, 0, paris)},
		{time.Date(2026, 10, 25, 23, 0, 0, 0, paris), time.Date(2026, 10, 25, 1, 0, 0, 0, paris)},
	} {
		if got := TradeDayStart(cfg, c.now); !got.Equal(c.want) {
			t.Errorf("%v: %v, want %v", c.now, got, c.want)
		}
	}
}

// The trades open at the shown level 10, three days after the arrival (retro, 2026-12-19).
func TestTradeOpen(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	a, b := tradePair(t, now)
	if err := TradeOpen(a, now); err != nil {
		t.Fatal(err)
	}
	c, cfg := loadMini(t), config.Default()
	for name, edit := range map[string]func(s *State){
		"level": func(s *State) { s.Level-- },
		"age":   func(s *State) { s.Created = s.Created.Add(time.Second) },
	} {
		x, y := clone(*a), clone(*b)
		edit(&x)
		if err := TradeOpen(&x, now); !errors.Is(err, ErrRefused) {
			t.Errorf("%s: %v", name, err)
		}
		give := map[string]int{"feuille": 1}
		if _, _, err := ApplyTrade(&x, &y, c, cfg, give, nil, now); !errors.Is(err, ErrRefused) {
			t.Errorf("%s of the proposer: %v", name, err)
		}
		if _, _, err := ApplyTrade(&y, &x, c, cfg, give, nil, now); !errors.Is(err, ErrRefused) {
			t.Errorf("%s of the recipient: %v", name, err)
		}
	}
}
