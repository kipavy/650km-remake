package game

import (
	"fmt"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// Use advances the clocks and consumes n units of a usable item. A refusal leaves s untouched.
// A buff item that is already active is refused rather than extended; only an item that
// leaves the coma works during one.
func Use(s *State, c *content.Content, cfg config.Config, item string, n int, now time.Time) (Result, error) {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	res := Result{}
	if err := use(&w, c, cfg, item, n, now, &res); err != nil {
		return Result{}, err
	}
	*s = w
	return res, nil
}

func use(s *State, c *content.Content, cfg config.Config, item string, n int, now time.Time, res *Result) error {
	it, ok := c.Items[item]
	switch {
	case !ok:
		return refuse("Objet inconnu.")
	case s.Inventory[item] <= 0:
		return refuse("Vous ne possédez pas cet objet.")
	case it.Use == nil:
		return refuse("Cet objet ne s'utilise pas.")
	case n < 1:
		return refuse("Quantité invalide.")
	case n > MaxCraft:
		return refuse("Quantité trop grande.")
	case n > s.Inventory[item]:
		return refuse("Vous n'en avez pas assez : %s.", it.Name)
	}
	u := it.Use
	if s.InComa && !u.LeaveComa {
		return refuse("Vous êtes dans le coma.")
	}
	if u.LeaveComa && !s.InComa {
		return refuse("Vous n'êtes pas dans le coma.")
	}
	hasBuff := len(u.Gather) > 0 && u.DurationHours > 0
	if hasBuff {
		if n > 1 {
			return refuse("Un seul exemplaire à la fois.")
		}
		for _, b := range s.Buffs {
			if b.Item == item {
				return refuse("Cet objet est déjà actif.")
			}
		}
	}
	if s.Inventory[item] -= n; s.Inventory[item] <= 0 {
		delete(s.Inventory, item)
	}
	res.Messages = append(res.Messages, fmt.Sprintf("Vous utilisez %d x %s.", n, it.Name))
	if u.LeaveComa {
		wakeFromComa(s, c, cfg, res)
	}
	for _, v := range allVitals {
		if d, ok := u.Vital[v]; ok {
			addVital(s, v, d*n)
		}
	}
	if len(u.Cures) > 0 || u.ReduceDiseaseHours > 0 {
		res.Messages = append(res.Messages, applyCure(s, c, u, n))
	}
	if hasBuff {
		mult := cfg.TimeMultiplier
		if mult <= 0 {
			mult = 1
		}
		g := cloneMap(u.Gather)
		s.Buffs = append(s.Buffs, Buff{Item: item, Gather: g, Until: now.Add(time.Duration(float64(u.DurationHours) * float64(time.Hour) / mult))})
		res.Messages = append(res.Messages, "Son effet est actif.")
	}
	return nil
}

// applyCure applies the cure effects of n units and returns the message to show.
// Diseases do not exist yet, so nothing is ever cured.
func applyCure(s *State, c *content.Content, u *content.ItemUse, n int) string {
	return "Vous n'êtes pas malade."
}

// pruneBuffs drops the buffs that have expired at now.
func pruneBuffs(s *State, now time.Time) {
	if len(s.Buffs) == 0 {
		return
	}
	kept := s.Buffs[:0:0]
	for _, b := range s.Buffs {
		if now.Before(b.Until) {
			kept = append(kept, b)
		}
	}
	if len(kept) == 0 {
		kept = nil
	}
	s.Buffs = kept
}
