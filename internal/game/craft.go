package game

import (
	"fmt"
	"sort"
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
		if knows(s, r) && recipeOpen(s, r) {
			out = append(out, r)
		}
	}
	return out
}

// knows reports whether the player owns the book of the recipe, or what replaces it.
func knows(s *State, r content.Recipe) bool {
	return owns(s, r.Book) || (r.Instead != "" && owns(s, r.Instead))
}

// recipeOpen reports whether the quests allow the recipe (Recipe.Quest, Recipe.UntilQuest).
func recipeOpen(s *State, r content.Recipe) bool {
	return (r.Quest == "" || QuestDone(s, r.Quest)) && (r.UntilQuest == "" || !QuestDone(s, r.UntilQuest)) &&
		(r.Plan == "" || s.Inventory[r.Plan] > 0) && (r.Camp == "" || s.Inventory[r.Camp] > 0)
}

// Craft advances the clocks and crafts n units of item. A refusal leaves s untouched.
func Craft(s *State, c *content.Content, cfg config.Config, item string, n int, now time.Time) (Result, error) {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	c = EventContent(c, cfg, now)
	if Paused(&w) {
		return Result{}, refuse(PausedMessage)
	}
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
	rec, found := recipeOf(c, item)
	if !found {
		return refuse("Cette fabrication n'existe pas.")
	}
	if c.Items[item].Category == "camp" {
		return refuse("Cet élément se construit dans votre campement.")
	}
	if !knows(s, rec) {
		return refuse("Il vous manque le livre nécessaire.")
	}
	if !recipeOpen(s, rec) {
		return refuse("Vous ne pouvez pas fabriquer cet objet.") // guess
	}
	if rec.MaxOwned > 0 && s.Inventory[item]+n*max(rec.Count, 1) > rec.MaxOwned {
		return refuse("Vous ne pouvez en porter que %d à la fois.", rec.MaxOwned) // guess
	}
	if cfg.CraftEnergy > 0 && n > s.Vitals[content.Energie]/cfg.CraftEnergy {
		return refuse("Vous n'avez pas assez d'énergie.")
	}
	if s.Inventory == nil {
		s.Inventory = map[string]int{}
	}
	p := &craftPlan{}
	if err := makeUnits(s, c, item, n*max(rec.Count, 1), 0, p); err != nil {
		return err
	}
	// guess (the retro does not say): every batch costs the energy of a craft, the intermediates built on the way too. The
	// total is checked before the debit; a refusal leaves the caller's state alone (it works on a clone).
	total := p.lots * cfg.CraftEnergy
	if total > s.Vitals[content.Energie] {
		return refuse("Vous n'avez pas assez d'énergie.")
	}
	s.Vitals[content.Energie] -= total
	count := max(rec.Count, 1)
	res.Found = map[string]int{item: n * count}
	// retro fabriquer_objet.html: one message, the intermediates built on the way are not listed (joueur/pages
	// 2026-12-01T17-32-07-190Z-craft-30, 5 hameçons built with their 5 ficelles).
	res.Messages = append(res.Messages, fmt.Sprintf("Vous avez fabriqué %d unité(s) de %s", n*count, strings.ToLower(Name(c, item))))
	return nil
}

func recipeOf(c *content.Content, item string) (content.Recipe, bool) {
	for _, r := range c.Recipes {
		if r.Item == item {
			return r, true
		}
	}
	return content.Recipe{}, false
}

// MissingResourcesMessage is the refusal of fabriquer_objet.html when the ingredients lack, intermediates included (retro:
// joueur/pages 2026-12-01T17-31-39-938Z-craft-25, 15 ficelles asked with 95 feuilles).
const MissingResourcesMessage = "Vous ne possédez pas les ressources requises."

// maxIntermediateDepth bounds the chain of intermediates built automatically (a recipe cycle in the data would loop).
const maxIntermediateDepth = 8

// craftPlan is what a craft built: the number of batches at every level.
type craftPlan struct {
	lots int
}

// makeUnits crafts at least units of item into s.Inventory: it rounds up to whole batches, takes each ingredient from
// the stock and builds first what is missing of an ingredient that has a recipe of its own (the retro does it
// automatically, fabrication.html confirmation()). An ingredient already in stock is debited once, whatever the number
// of recipes that need it. It changes s even when it fails: callers work
// on a clone.
func makeUnits(s *State, c *content.Content, item string, units, depth int, p *craftPlan) error {
	rec, _ := recipeOf(c, item)
	batches := (units + max(rec.Count, 1) - 1) / max(rec.Count, 1)
	ids := make([]string, 0, len(rec.Needs))
	for id := range rec.Needs {
		ids = append(ids, id)
	}
	sort.Strings(ids) // a fixed order, so that two ingredients drawing on the same resource always give the same outcome
	// An intermediate built for one ingredient may use up the stock of another (or of the first, if it needs it too): go
	// over the ingredients again until all are in stock, within the depth limit, then check.
	for pass := 0; pass <= maxIntermediateDepth; pass++ {
		again := false
		for _, id := range ids {
			short := rec.Needs[id]*batches - s.Inventory[id]
			if short <= 0 {
				continue
			}
			sub, ok := recipeOf(c, id)
			if !ok || c.Items[id].Category == "camp" || depth >= maxIntermediateDepth {
				return refuse(MissingResourcesMessage)
			}
			if !knows(s, sub) {
				return refuse("Il vous manque le livre nécessaire.")
			}
			if err := makeUnits(s, c, id, short, depth+1, p); err != nil {
				return err
			}
			again = true
		}
		if !again {
			break
		}
	}
	for _, id := range ids { // what an intermediate used up may be needed here too
		if s.Inventory[id] < rec.Needs[id]*batches {
			return refuse(MissingResourcesMessage)
		}
	}
	for _, id := range ids {
		if s.Inventory[id] -= rec.Needs[id] * batches; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
	}
	s.Inventory[item] += batches * max(rec.Count, 1)
	p.lots += batches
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
