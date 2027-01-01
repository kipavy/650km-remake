package game

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// hakaMini puts a Pirogue de Haka on the beach cell of the mini content, with 24 common offers and one quest offer.
func hakaMini(t *testing.T) *content.Content {
	t.Helper()
	c := richMini(t)
	c.Terrains[content.HakaTerrain] = content.Terrain{ID: content.HakaTerrain, Name: "Pirogue de Haka", Source: "wiki"}
	is := c.Islands[beach.Island]
	is.Grid[beach.Row][beach.Col] = content.HakaTerrain
	delete(is.Special, content.CellLabel(beach.Row, beach.Col))
	c.Islands[beach.Island] = is
	for i := 0; i < 24; i++ {
		id := fmt.Sprintf("objet_%02d", i)
		c.Items[id] = content.Item{ID: id, Name: fmt.Sprintf("Objet %d", i), Category: "artefact", Source: "guess"}
		c.Haka.Offers = append(c.Haka.Offers, content.HakaOffer{ID: "haka_" + id, Item: id, Qty: 2, Price: 10 * (i + 1),
			RetroID: 2000 + i, RetroIDSource: "guess", Source: "wiki"})
	}
	c.Items["avis_de_recherche"] = content.Item{ID: "avis_de_recherche", Name: "Avis de recherche", Category: "quete", Source: "wiki"}
	c.Haka.Offers = append(c.Haka.Offers, content.HakaOffer{ID: "haka_avis_de_recherche", Item: "avis_de_recherche", Qty: 1, PricePerLevel: 10,
		Quest: "au_voleur", RetroID: 2024, RetroIDSource: "guess", Source: "wiki"})
	return c
}

func TestHakaWeeklyStock(t *testing.T) {
	c := hakaMini(t)
	cfg := config.Default()
	mon := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	stock := WorldAt(c, cfg, mon).HakaStock
	if len(stock) != 6 {
		t.Fatalf("stock %v, want 6 offers", stock)
	}
	seen := map[string]bool{}
	for _, id := range stock {
		o, ok := c.Haka.Offer(id)
		if seen[id] || !ok || o.Quest != "" {
			t.Errorf("stock offer %q: duplicate, unknown or quest offer", id)
		}
		seen[id] = true
	}
	for _, at := range []time.Time{mon.Add(time.Minute), paris(2026, 12, 3, 12, 0), time.Date(2026, 12, 6, 23, 59, 0, 0, time.UTC)} {
		if got := WorldAt(c, cfg, at).HakaStock; !reflect.DeepEqual(got, stock) {
			t.Errorf("%v: stock %v, want %v", at, got, stock)
		}
	}
	next := WorldAt(c, cfg, time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)).HakaStock
	if len(next) != 6 || reflect.DeepEqual(next, stock) {
		t.Errorf("next week: %v", next)
	}
	if prev := WorldAt(c, cfg, mon.Add(-time.Minute)).HakaStock; reflect.DeepEqual(prev, stock) {
		t.Errorf("previous week: %v", prev)
	}
	// The admin reroll draws another stock; the size is configurable.
	cfg.World.Overrides.HakaReroll = 1
	if got := WorldAt(c, cfg, mon).HakaStock; reflect.DeepEqual(got, stock) {
		t.Error("reroll: same stock")
	}
	cfg = config.Default()
	cfg.World.Haka.OffersPerWeek = 50
	if got := WorldAt(c, cfg, mon).HakaStock; len(got) != 24 {
		t.Errorf("50 offers asked: %d", len(got))
	}
}

func TestHakaActionsOnPirogueOnly(t *testing.T) {
	c := hakaMini(t)
	cfg := config.Default()
	at := paris(2026, 12, 1, 12, 0)
	s := NewState(c, cfg, beach, at)
	stock := WorldAt(c, cfg, at).HakaStock
	var got []string
	for _, a := range Available(&s, c, cfg, at) {
		if a.Kind == "haka_trade" {
			got = append(got, a.ID)
			o, _ := c.Haka.Offer(a.ID)
			if a.RetroID != o.RetroID || a.Energy != 0 || a.Name != hakaName(c, o, o.Price) {
				t.Errorf("action %+v", a)
			}
			if id, ok := WorldActionID(c, a.RetroID); !ok || id != a.ID {
				t.Errorf("retro id %d -> %q", a.RetroID, id)
			}
		}
	}
	if !reflect.DeepEqual(got, stock) {
		t.Errorf("actions %v, stock %v", got, stock)
	}
	// The quest offer is hidden while the quest is not under way (QuestAt, plan 4b).
	for _, id := range got {
		if id == "haka_avis_de_recherche" {
			t.Error("quest offer shown")
		}
	}
	s.Pos = Pos{Island: beach.Island, Row: beach.Row - 1, Col: beach.Col}
	for _, a := range Available(&s, c, cfg, at) {
		if a.Kind == "haka_trade" {
			t.Fatalf("Haka offer %s off the pirogue", a.ID)
		}
	}
}

func TestHakaTradeAtomic(t *testing.T) {
	c := hakaMini(t)
	cfg := config.Default()
	at := paris(2026, 12, 1, 12, 0)
	id := WorldAt(c, cfg, at).HakaStock[0]
	o, _ := c.Haka.Offer(id)
	for i := range c.Haka.Offers {
		if c.Haka.Offers[i].ID == id {
			c.Haka.Offers[i].Price = 100
		}
	}
	s := NewState(c, cfg, beach, at)
	s.AP = 100
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, at)
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("Vous récupérez 2 %s.", Name(c, o.Item)); len(res.Messages) == 0 || res.Messages[0] != want {
		t.Errorf("messages %q, want %q first (plan 4, Task 3)", res.Messages, want)
	}
	if s.AP != 0 || s.Inventory[o.Item] != 2 || res.Found[o.Item] != 2 || s.Vitals[content.Energie] != 100 {
		t.Errorf("AP %d, inventory %v, found %v, energy %d", s.AP, s.Inventory, res.Found, s.Vitals[content.Energie])
	}

	// 99 points: refused, nothing changes.
	s = NewState(c, cfg, beach, at)
	s.AP = 99
	before := clone(s)
	_, err = Do(&s, c, cfg, NewRNG(1), Input{Action: id}, at)
	refused(t, err)
	if !reflect.DeepEqual(s, before) {
		t.Error("refused trade changed the state")
	}

	// An offer of the catalogue that is not in this week's stock, a quest offer without the quest, an unknown id.
	s.AP = 100000
	stock := map[string]bool{}
	for _, x := range WorldAt(c, cfg, at).HakaStock {
		stock[x] = true
	}
	for _, x := range c.Haka.Offers {
		if stock[x.ID] {
			continue
		}
		before = clone(s)
		_, err = Do(&s, c, cfg, NewRNG(1), Input{Action: x.ID}, at)
		refused(t, err)
		if !reflect.DeepEqual(s, before) {
			t.Errorf("%s out of stock changed the state", x.ID)
		}
	}
	_, err = Do(&s, c, cfg, NewRNG(1), Input{Action: "haka_inconnu"}, at)
	refused(t, err)
}

func TestHakaTradeEnergy(t *testing.T) {
	c := hakaMini(t)
	cfg := config.Default()
	cfg.World.Haka.Energy = 5
	at := paris(2026, 12, 1, 12, 0)
	id := WorldAt(c, cfg, at).HakaStock[0]
	s := NewState(c, cfg, beach, at)
	s.AP = 1000
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, at); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != 95 {
		t.Errorf("energy %d, want 95", s.Vitals[content.Energie])
	}
}

func TestHakaPricePerLevel(t *testing.T) {
	c := hakaMini(t)
	o, _ := c.Haka.Offer("haka_avis_de_recherche")
	s := newBeach(c)
	for level, want := range map[int]int{0: 10, 1: 10, 2: 10, 3: 20, 6: 50} { // « Niveau 0 » is level 1; at least 10 PA (guess)
		s.Level = level
		if got := hakaPrice(&s, o); got != want {
			t.Errorf("level %d: price %d, want %d", level, got, want)
		}
	}
}

func TestHakaShopOrder(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	at := paris(2026, 12, 1, 12, 0)
	s := NewState(c, cfg, beach, at)
	s.Pos, _ = findTerrain(c, content.HakaTerrain)
	s.AP = 1100
	shop := HakaShop(&s, c, cfg, at)
	if !shop.Here || len(shop.Permanent) != 16 || len(shop.Rare) != 6 || shop.Left <= 0 || shop.Left > 7*24*time.Hour {
		t.Fatalf("shop: here %v, %d permanent, %d rare, left %v", shop.Here, len(shop.Permanent), len(shop.Rare), shop.Left)
	}
	rare := shop.Rare[0].Offer
	order := func(b map[string]int) error {
		_, err := HakaOrder(&s, c, cfg, b, at)
		return err
	}
	for name, b := range map[string]map[string]int{
		"empty": {}, "two of a rare piece": {rare.ID: 2}, "unknown": {"haka_inconnu": 1}, "negative": {"haka_ficelle": -1},
		"too dear": {rare.ID: 1, "haka_ficelle": 11}, "quest not under way": {"haka_gant_vert": 1},
	} {
		before := clone(s)
		if err := order(b); err == nil || !reflect.DeepEqual(s, before) {
			t.Errorf("%s: err %v, state changed %v", name, err, !reflect.DeepEqual(s, before))
		}
	}
	if err := order(map[string]int{rare.ID: 1, "haka_ficelle": 10}); err != nil || s.AP != 0 || s.Inventory["ficelle"] != 10 || s.Inventory[rare.Item] != 1 {
		t.Fatalf("order: %v, AP %d, %v", err, s.AP, s.Inventory)
	}
	// The rare piece is gone for the week, in the shop as among the actions, and back another week when it is drawn.
	s.AP = 5000
	if err := order(map[string]int{rare.ID: 1}); err == nil {
		t.Error("the same rare piece twice in a week")
	}
	if hasAction(Available(&s, c, cfg, at), rare.ID) || HakaShop(&s, c, cfg, at).Rare[0].Max != 0 {
		t.Error("the rare piece is still offered")
	}
	// Away from the pirogue the shop can be read, not used.
	s.Pos = beach
	if HakaShop(&s, c, cfg, at).Here || order(map[string]int{"haka_ficelle": 1}) == nil {
		t.Error("trade away from the pirogue")
	}
}
