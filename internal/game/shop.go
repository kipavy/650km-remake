package game

import (
	"fmt"
	"math"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// AddonItem is the Réveil des Anciens add-on, given to every player (its effects belong to plan 4).
const AddonItem = "journal_des_anciens"

// giveAddon gives one AddonItem to a player who has none and reports whether it did.
func giveAddon(s *State, c *content.Content) bool {
	if c == nil {
		return false
	}
	if _, ok := c.Items[AddonItem]; !ok || s.Inventory[AddonItem] > 0 {
		return false
	}
	if s.Inventory == nil {
		s.Inventory = map[string]int{}
	}
	s.Inventory[AddonItem] = 1
	return true
}

// advanceShop pays the daily allowance for each date crossed, topping the balance up to the cap
// but never lowering a balance already above it. A save without ShopDay starts today.
func advanceShop(s *State, cfg config.Config, now time.Time) {
	loc := location(cfg)
	today := dayIn(now, loc)
	if s.ShopDay == "" {
		s.ShopDay = today
		return
	}
	if today <= s.ShopDay {
		return
	}
	n := daysCrossed(s.ShopDay, today, loc)
	s.ShopDay = today
	daily, limit := cfg.Shop.Daily, cfg.Shop.Cap
	if n == 0 || daily <= 0 || s.ShopPoints >= limit {
		return
	}
	if gap := limit - s.ShopPoints; n >= (gap+daily-1)/daily {
		s.ShopPoints = limit
	} else {
		s.ShopPoints += n * daily
	}
}

// Buy advances the clocks and buys n units of a shop line. A refusal leaves s untouched.
// Buying is allowed in a coma: the shop is outside the game.
func Buy(s *State, c *content.Content, cfg config.Config, entryID string, n int, now time.Time) (Result, error) {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	var entry *content.ShopEntry
	for i := range c.Shop {
		if c.Shop[i].ID == entryID {
			entry = &c.Shop[i]
			break
		}
	}
	switch {
	case entry == nil || entry.Retired || !InSeason(*entry, cfg, now) || entry.Price < 1:
		return Result{}, refuse("Cet article n'existe pas.")
	case n < 1:
		return Result{}, refuse("Quantité invalide.")
	case n > MaxCraft:
		return Result{}, refuse("Quantité trop grande.")
	case n > w.ShopPoints/entry.Price:
		return Result{}, refuse("Vous n'avez pas assez de points.")
	}
	if w.Inventory == nil {
		w.Inventory = map[string]int{}
	}
	found := map[string]int{}
	for id, q := range entry.Items {
		if q < 0 || q > math.MaxInt/n {
			return Result{}, refuse("Quantité trop grande.")
		}
		add := q * n
		if w.Inventory[id] > math.MaxInt-add {
			return Result{}, refuse("Quantité trop grande.")
		}
		w.Inventory[id] += add
		found[id] = add
	}
	w.ShopPoints -= entry.Price * n
	*s = w
	return Result{
		Found:    found,
		Messages: []string{fmt.Sprintf("Vous achetez %d x %s pour %d points.", n, entry.Name, entry.Price*n)},
	}, nil
}

// Grant adds points to the balance (an admin gift: no cap, no clock).
func Grant(s *State, cfg config.Config, points int) error {
	if points < 1 || points > cfg.Shop.GrantMax {
		return refuse("Don invalide.")
	}
	if s.ShopPoints > math.MaxInt-points {
		return refuse("Solde trop élevé.")
	}
	s.ShopPoints += points
	return nil
}
