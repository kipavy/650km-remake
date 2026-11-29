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
	if !owns(s, rec.Book) {
		return refuse("Il vous manque le livre nécessaire.")
	}
	if cfg.CraftEnergy > 0 && n > s.Vitals[content.Energie]/cfg.CraftEnergy {
		return refuse("Vous n'avez pas assez d'énergie.")
	}
	if s.Inventory == nil {
		s.Inventory = map[string]int{}
	}
	p := &craftPlan{built: map[string]int{}}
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
	built := p.built
	count := max(rec.Count, 1)
	res.Found = map[string]int{item: n * count}
	ids := make([]string, 0, len(built))
	for id := range built {
		if id != item {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		res.Messages = append(res.Messages, fmt.Sprintf("Vous fabriquez %d x %s (intermédiaire).", built[id], Name(c, id)))
	}
	res.Messages = append(res.Messages, fmt.Sprintf("Vous avez fabriqué %d unité(s) de %s", n*count, strings.ToLower(Name(c, item)))) // retro fabriquer_objet.html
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

// maxIntermediateDepth bounds the chain of intermediates built automatically (a recipe cycle in the data would loop).
const maxIntermediateDepth = 8

// craftPlan is what a craft built: the units made per intermediate and the number of batches at every level.
type craftPlan struct {
	built map[string]int
	lots  int
}

// makeUnits crafts at least units of item into s.Inventory: it rounds up to whole batches, takes each ingredient from
// the stock and builds first what is missing of an ingredient that has a recipe of its own (the retro does it
// automatically, fabrication.html confirmation()). An ingredient already in stock is debited once, whatever the number
// of recipes that need it; built counts the units made per intermediate. It changes s even when it fails: callers work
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
				return refuse("Il vous manque des ingrédients.")
			}
			if !owns(s, sub.Book) {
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
			return refuse("Il vous manque des ingrédients.")
		}
	}
	for _, id := range ids {
		if s.Inventory[id] -= rec.Needs[id] * batches; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
	}
	made := batches * max(rec.Count, 1)
	s.Inventory[item] += made
	p.lots += batches
	if depth > 0 {
		p.built[item] += made
	}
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
// The retro takes no energy for it (campement.html, « Vous avez fabriqué 1 hamac »), nor does the construction of the other
// elements (guess). A refusal leaves s untouched.
func Build(s *State, c *content.Content, cfg config.Config, item string, now time.Time) (Result, error) {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	if Paused(&w) {
		return Result{}, refuse(PausedMessage)
	}
	res := Result{}
	if err := monumentCheck(&w, c, cfg, item); err != nil { // monuments of the Ancients (4c)
		return Result{}, err
	}
	if err := build(&w, c, item, &res); err != nil {
		return Result{}, err
	}
	pruneWear(&w)
	*s = w
	return res, nil
}

// buildable reports whether item is a camp element the player may be offered on campement.html: it has a recipe
// (a recipe, or the free hamac), the player owns its book (if any), does not own it yet and owns no equivalent element of
// the same or a higher level (guess: the same camp action granted, as a douche fermée makes the douche useless). The
// ingredients and the camp are not looked at: the page shows what is missing.
func buildable(s *State, c *content.Content, item string) bool {
	it, ok := c.Items[item]
	if !ok || it.Category != "camp" || s.Inventory[item] > 0 {
		return false
	}
	if rec, found := recipeOf(c, item); found {
		if !owns(s, rec.Book) {
			return false
		}
	} else if item != NapItem {
		return false
	}
	if it.Grants != "" {
		for id, n := range s.Inventory {
			if o := c.Items[id]; n > 0 && o.Grants == it.Grants && o.Level >= it.Level {
				return false
			}
		}
	}
	return true
}

// Buildable lists the camp elements to offer on campement.html (see buildable), in alphabetical order as on the retro
// (barrière en bois, digue de retenue, douche, muret de pierre, protège feu, récupérateur d'eau, toit de feuilles).
func Buildable(s *State, c *content.Content) []string {
	var out []string
	for id := range c.Items {
		if buildable(s, c, id) {
			out = append(out, id)
		}
	}
	sort.Strings(out) // the ids are the names without accents: same order
	return out
}

// BuildItem returns the camp element of a construction id.
func BuildItem(c *content.Content, id int) (string, bool) {
	for item, it := range c.Items {
		if it.Category == "camp" && it.BuildID > 0 && it.BuildID == id {
			return item, true
		}
	}
	return "", false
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
	rec, found := recipeOf(c, item)
	if !found && item != NapItem { // the hamac is free (retro campement.html: no cost listed); the wiki has no recipe for it
		return refuse("Cette construction n'existe pas.")
	}
	if s.Inventory[item] > 0 {
		return refuse("Vous possédez déjà cet élément.")
	}
	if !owns(s, rec.Book) {
		return refuse("Il vous manque le livre nécessaire.")
	}
	if !buildable(s, c, item) {
		return refuse("Vous possédez déjà un équipement équivalent ou meilleur.")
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
