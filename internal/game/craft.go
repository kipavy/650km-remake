package game

import (
	"fmt"
	"sort"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// MaxCraft caps the units crafted in one call.
const MaxCraft = 1000

// Craftable lists the recipes whose book is owned, or that need no book.
func Craftable(s *State, c *content.Content) []content.Recipe {
	var out []content.Recipe
	for _, r := range c.Recipes {
		if owns(s, r.Book) {
			out = append(out, r)
		}
	}
	return out
}

// Craft advances the clocks and crafts n units of item. A refusal leaves s untouched.
func Craft(s *State, c *content.Content, cfg config.Config, item string, n int, now time.Time) (Result, error) {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	res := Result{}
	if err := craft(&w, c, cfg, item, n, &res); err != nil {
		return Result{}, err
	}
	*s = w
	return res, nil
}

func craft(s *State, c *content.Content, cfg config.Config, item string, n int, res *Result) error {
	if s.InComa {
		return refuse("Vous êtes dans le coma.")
	}
	if n < 1 {
		return refuse("Quantité invalide.")
	}
	if n > MaxCraft {
		return refuse("Quantité trop grande.")
	}
	var rec content.Recipe
	found := false
	for _, r := range c.Recipes {
		if r.Item == item {
			rec, found = r, true
			break
		}
	}
	if !found {
		return refuse("Cette fabrication n'existe pas.")
	}
	if !owns(s, rec.Book) {
		return refuse("Il vous manque le livre nécessaire.")
	}
	if cfg.CraftEnergy > 0 && n > s.Vitals[content.Energie]/cfg.CraftEnergy {
		return refuse("Vous n'avez pas assez d'énergie.")
	}
	for id, q := range rec.Needs {
		if q > 0 && n > s.Inventory[id]/q {
			return refuse("Il vous manque des ingrédients.")
		}
	}
	for id, q := range rec.Needs {
		if s.Inventory[id] -= q * n; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
	}
	s.Vitals[content.Energie] -= n * cfg.CraftEnergy
	count := max(rec.Count, 1)
	s.Inventory[item] += n * count
	res.Found = map[string]int{item: n * count}
	res.Messages = append(res.Messages, fmt.Sprintf("Vous fabriquez %d x %s.", n*count, Name(c, item)))
	return nil
}

// Equip advances the clocks and puts an owned item into its slot. A refusal leaves s untouched.
func Equip(s *State, c *content.Content, cfg config.Config, item string, now time.Time) error {
	return commit(s, c, cfg, now, func(s *State) error { return equip(s, c, item) })
}

func equip(s *State, c *content.Content, item string) error {
	it, ok := c.Items[item]
	switch {
	case !ok:
		return refuse("Objet inconnu.")
	case s.Inventory[item] <= 0:
		return refuse("Vous ne possédez pas cet objet.")
	case it.Slot == "":
		return refuse("Cet objet ne s'équipe pas.")
	}
	if s.Equipped == nil {
		s.Equipped = map[string]string{}
	}
	if s.Equipped[it.Slot] != item {
		if s.Wear == nil {
			s.Wear = map[string]int{}
		}
		s.Wear[it.Slot] = it.Durability
		if it.Durability <= 0 {
			delete(s.Wear, it.Slot)
		}
	}
	s.Equipped[it.Slot] = item
	return nil
}

// findBook gives, with probability BookFindChance, the first unowned book of 1 <= BookLevel <= Level.
// Books with BookLevel 0 (quest, ruin, building) are never found by gathering.
func findBook(s *State, c *content.Content, cfg config.Config, r RNG, res *Result) {
	if r.Float64() >= cfg.BookFindChance {
		return
	}
	var books []content.Item
	for _, it := range c.Items {
		if it.BookLevel >= 1 && it.BookLevel <= s.Level && s.Inventory[it.ID] <= 0 {
			books = append(books, it)
		}
	}
	if len(books) == 0 {
		return
	}
	sort.Slice(books, func(i, j int) bool {
		if books[i].BookLevel != books[j].BookLevel {
			return books[i].BookLevel < books[j].BookLevel
		}
		return books[i].ID < books[j].ID
	})
	b := books[0]
	s.Inventory[b.ID]++
	res.Messages = append(res.Messages, "Vous avez trouvé : "+b.Name)
}
