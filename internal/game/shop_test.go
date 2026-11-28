package game

import (
	"math"
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func shopMini(t *testing.T) *content.Content {
	c := richMini(t)
	c.Items[AddonItem] = content.Item{ID: AddonItem, Name: "Journal des Anciens", Category: "book", Source: "guess"}
	c.Shop = []content.ShopEntry{
		{ID: "lot_poisson", Name: "Lot de poissons", Price: 10, Items: map[string]int{"poisson": 5}, Source: "guess"},
		{ID: "vieux", Name: "Vieux lot", Price: 1, Items: map[string]int{"poisson": 1}, Retired: true, Source: "guess"},
	}
	return c
}

func parisAt(y int, mo time.Month, d, h int) time.Time {
	return time.Date(y, mo, d, h, 0, 0, 0, config.Default().Location)
}

func TestShopAllowance(t *testing.T) {
	cfg := config.Default()
	c := shopMini(t)
	start := parisAt(2026, 11, 21, 12)
	s := NewState(c, cfg, beach, start)
	if s.ShopPoints != 0 || s.ShopDay != "2026-11-21" {
		t.Fatalf("new state: %d %q", s.ShopPoints, s.ShopDay)
	}
	Advance(&s, c, cfg, start.Add(6*time.Hour)) // same day
	if s.ShopPoints != 0 {
		t.Fatalf("same day paid %d", s.ShopPoints)
	}
	Advance(&s, c, cfg, parisAt(2026, 11, 24, 8)) // 3 dates
	if s.ShopPoints != 150 {
		t.Fatalf("3 days: %d", s.ShopPoints)
	}
	Advance(&s, c, cfg, parisAt(2026, 11, 24, 23)) // no re-pay
	if s.ShopPoints != 150 {
		t.Fatalf("repaid: %d", s.ShopPoints)
	}
	Advance(&s, c, cfg, parisAt(2026, 12, 25, 8)) // 30+ days away
	if s.ShopPoints != 500 {
		t.Fatalf("absence: %d, want the cap", s.ShopPoints)
	}
}

func TestShopAllowanceNeverLowersAboveCap(t *testing.T) {
	cfg := config.Default()
	c := shopMini(t)
	s := NewState(c, cfg, beach, parisAt(2026, 11, 21, 12))
	s.ShopPoints = 800
	Advance(&s, c, cfg, parisAt(2026, 11, 25, 12))
	if s.ShopPoints != 800 {
		t.Fatalf("balance %d", s.ShopPoints)
	}
	s.ShopPoints = 480
	Advance(&s, c, cfg, parisAt(2026, 11, 26, 12))
	if s.ShopPoints != 500 {
		t.Fatalf("topped up to %d", s.ShopPoints)
	}
}

func TestShopAllowanceDST(t *testing.T) {
	cfg := config.Default()
	c := shopMini(t)
	// 2026-10-25 is 25 hours long in Paris: two date changes between the 24th noon and the 26th noon.
	s := NewState(c, cfg, beach, parisAt(2026, 10, 24, 12))
	Advance(&s, c, cfg, parisAt(2026, 10, 26, 12))
	if s.ShopPoints != 100 {
		t.Fatalf("fall back: %d", s.ShopPoints)
	}
	// 2026-03-29 is 23 hours long.
	s = NewState(c, cfg, beach, parisAt(2026, 3, 28, 23))
	Advance(&s, c, cfg, parisAt(2026, 3, 30, 0))
	if s.ShopPoints != 100 {
		t.Fatalf("spring forward: %d", s.ShopPoints)
	}
}

func TestShopOldSaveGetsNoRetroactiveAllowance(t *testing.T) {
	cfg := config.Default()
	c := shopMini(t)
	s := NewState(c, cfg, beach, parisAt(2026, 11, 1, 12))
	s.ShopDay = ""
	Advance(&s, c, cfg, parisAt(2026, 11, 20, 12))
	if s.ShopPoints != 0 || s.ShopDay != "2026-11-20" {
		t.Fatalf("old save: %d %q", s.ShopPoints, s.ShopDay)
	}
}

func TestBuy(t *testing.T) {
	cfg := config.Default()
	c := shopMini(t)
	now := parisAt(2026, 11, 21, 12)
	s := NewState(c, cfg, beach, now)
	s.ShopPoints = 35
	res, err := Buy(&s, c, cfg, "lot_poisson", 3, now)
	if err != nil {
		t.Fatal(err)
	}
	if s.ShopPoints != 5 || s.Inventory["poisson"] != 15 || res.Found["poisson"] != 15 || len(res.Messages) != 1 {
		t.Fatalf("after buy: %d %v %+v", s.ShopPoints, s.Inventory, res)
	}
	s.InComa = true
	s.ShopPoints = 10
	if _, err := Buy(&s, c, cfg, "lot_poisson", 1, now); err != nil {
		t.Fatalf("buying in coma refused: %v", err)
	}
}

func TestBuyRefusalsLeaveStateUntouched(t *testing.T) {
	cfg := config.Default()
	c := shopMini(t)
	now := parisAt(2026, 11, 21, 12)
	s := NewState(c, cfg, beach, now)
	s.ShopPoints = 35
	for _, tc := range []struct {
		id string
		n  int
	}{{"nope", 1}, {"vieux", 1}, {"lot_poisson", 0}, {"lot_poisson", -2}, {"lot_poisson", 4}, {"lot_poisson", MaxCraft + 1}, {"lot_poisson", math.MaxInt}} {
		before := clone(s)
		_, err := Buy(&s, c, cfg, tc.id, tc.n, now)
		refused(t, err)
		if !reflect.DeepEqual(before, s) {
			t.Fatalf("%v changed the state", tc)
		}
	}
}

func TestGrant(t *testing.T) {
	cfg := config.Default()
	var s State
	s.ShopPoints = 600
	if err := Grant(&s, cfg, 10000); err != nil || s.ShopPoints != 10600 {
		t.Fatalf("grant over cap: %v %d", err, s.ShopPoints)
	}
	for _, p := range []int{0, -5, 10001} {
		refused(t, Grant(&s, cfg, p))
	}
	s.ShopPoints = math.MaxInt
	refused(t, Grant(&s, cfg, 1))
	if s.ShopPoints != math.MaxInt {
		t.Fatal("overflow changed balance")
	}
}

func TestAddonGivenOnce(t *testing.T) {
	cfg := config.Default()
	c := shopMini(t)
	s := NewState(c, cfg, beach, noon)
	if s.Inventory[AddonItem] != 1 {
		t.Fatalf("new state: %v", s.Inventory)
	}
	delete(s.Inventory, AddonItem)
	Repair(&s, c)
	Repair(&s, c)
	if s.Inventory[AddonItem] != 1 {
		t.Fatalf("after repair: %v", s.Inventory)
	}
	s.Inventory[AddonItem] = 2
	Repair(&s, c)
	if s.Inventory[AddonItem] != 2 {
		t.Fatalf("repair changed a held add-on: %v", s.Inventory)
	}
	c2 := richMini(t) // item absent from content
	s2 := NewState(c2, cfg, beach, noon)
	Repair(&s2, c2)
	if s2.Inventory[AddonItem] != 0 {
		t.Fatalf("absent item given: %v", s2.Inventory)
	}
}

func TestBuyItemOverflowRefused(t *testing.T) {
	cfg := config.Default()
	c := shopMini(t)
	c.Shop = append(c.Shop, content.ShopEntry{ID: "enorme", Name: "Lot énorme", Price: 1, Items: map[string]int{"poisson": math.MaxInt/2 + 2}, Source: "guess"})
	now := parisAt(2026, 11, 21, 12)
	s := NewState(c, cfg, beach, now)
	s.ShopPoints = 10
	before := clone(s)
	_, err := Buy(&s, c, cfg, "enorme", 4, now) // q*4 wraps to a small positive number
	refused(t, err)
	if !reflect.DeepEqual(before, s) {
		t.Fatal("overflowing purchase changed the state")
	}
}
