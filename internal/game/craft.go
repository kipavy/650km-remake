package game

import (
	"fmt"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// MaxCraft caps the units crafted in one call.
const MaxCraft = 1000

// Craftable lists the recipes whose book is owned, or that need no book. The camp elements are not in it: the retro
// builds them from campement.html (Build), its fabrication menu has no camp category.
func Craftable(s *State, c *content.Content) []content.Recipe {
	var out []content.Recipe
	for _, r := range c.Recipes {
		if c.Items[r.Item].Category == "camp" {
			continue
		}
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
	pruneWear(&w)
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
	if c.Items[item].Category == "camp" {
		return refuse("Cet élément se construit dans votre campement.")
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
	startWear(s, c, item) // kept across unequip and re-equip
	s.Equipped[it.Slot] = item
	return nil
}

// Build advances the clocks and builds one camp element (an item of category camp with a recipe) from the camp page.
// The retro takes no energy for it (campement.html, « Vous avez fabriqué 1 hamac »). A refusal leaves s untouched.
func Build(s *State, c *content.Content, cfg config.Config, item string, now time.Time) (Result, error) {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	res := Result{}
	if err := build(&w, c, item, &res); err != nil {
		return Result{}, err
	}
	pruneWear(&w)
	*s = w
	return res, nil
}

func build(s *State, c *content.Content, item string, res *Result) error {
	if s.InComa {
		return refuse("Vous êtes dans le coma.")
	}
	if s.Camp == nil {
		return refuse("Vous n'avez pas de campement.")
	}
	if c.Items[item].Category != "camp" {
		return refuse("Cette construction n'existe pas.")
	}
	var rec content.Recipe
	found := false
	for _, r := range c.Recipes {
		if r.Item == item {
			rec, found = r, true
			break
		}
	}
	if !found && item != NapItem { // the hamac is free (retro campement.html: no cost listed); the wiki has no recipe for it
		return refuse("Cette construction n'existe pas.")
	}
	if s.Inventory[item] > 0 {
		return refuse("Vous possédez déjà cet élément.")
	}
	if !owns(s, rec.Book) {
		return refuse("Il vous manque le livre nécessaire.")
	}
	for id, q := range rec.Needs {
		if s.Inventory[id] < q {
			return refuse("Il vous manque des ingrédients.")
		}
	}
	for id, q := range rec.Needs {
		if s.Inventory[id] -= q; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
	}
	if s.Inventory == nil {
		s.Inventory = map[string]int{}
	}
	s.Inventory[item] = 1
	res.Found = map[string]int{item: 1}
	res.Messages = append(res.Messages, "Vous avez fabriqué 1 "+strings.ToLower(Name(c, item)))
	return nil
}
