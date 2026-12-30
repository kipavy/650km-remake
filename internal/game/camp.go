package game

import (
	"sort"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// ShelterItem is the abri de fortune: until it is built, campement.html offers it and the hamac only (retro: joueur/pages
// crawl-jeu_campement.html offers these two; once it is built, …2026-11-28T18-22-26-220Z-goto-jeu_campement.html offers
// the seven first elements of the other chains).
const ShelterItem = "abri_de_fortune"

// maxChain bounds a walk along an evolution chain (a cycle in the data would loop).
const maxChain = 16

// chainRoot returns the first element of the evolution chain of item (item itself outside any chain).
func chainRoot(c *content.Content, item string) string {
	for i := 0; i < maxChain && c.Items[item].EvolvesFrom != ""; i++ {
		item = c.Items[item].EvolvesFrom
	}
	return item
}

// ownedInChain returns the element of the evolution chain of item that the player owns, "" when none.
func ownedInChain(s *State, c *content.Content, item string) string {
	id := chainRoot(c, item)
	for i := 0; i < maxChain && id != ""; i++ {
		if s.Inventory[id] > 0 {
			return id
		}
		id = c.Items[id].EvolvesTo
	}
	return ""
}

// campConditions checks what the wiki asks to build or reach item (Équipement du campement): the book of its recipe,
// the aptitude points, and every other base chain owned at a level. The texts are a guess (no capture of a refusal).
func campConditions(s *State, c *content.Content, item string) error {
	it := c.Items[item]
	if rec, ok := recipeOf(c, item); ok && !owns(s, rec.Book) {
		return refuse("Il vous manque le livre nécessaire.")
	}
	apts := make([]string, 0, len(it.RequiresAptitudes))
	for a := range it.RequiresAptitudes {
		apts = append(apts, a)
	}
	sort.Strings(apts)
	for _, a := range apts {
		if n := it.RequiresAptitudes[a]; s.Aptitudes[a] < n {
			name := c.Aptitudes[a].Name
			if name == "" {
				name = a
			}
			return refuse("Il vous faut %d point(s) dans l'aptitude %s.", n, name)
		}
	}
	if lvl := it.RequiresBaseLevel; lvl > 0 {
		own := chainRoot(c, item)
		for id, b := range c.Items {
			if !b.CampBase || b.EvolvesFrom != "" || id == own {
				continue
			}
			if o := ownedInChain(s, c, id); o == "" || c.Items[o].Level < lvl {
				return refuse("Tous vos équipements de base doivent être au niveau %d.", lvl)
			}
		}
	}
	return nil
}

// buildable reports whether item is a camp element offered under « Constructions disponibles » of campement.html: the
// first element of a chain (the next ones are reached by « Evoluer »), with a recipe (or the free hamac), no element of
// its chain owned, its conditions met (campConditions), and, but for the abri de fortune and the hamac, once an element
// of the abri chain is built (retro captures; guess for the elements with a book, never seen before the abri). The
// ingredients are not looked at: the page shows what is missing.
func buildable(s *State, c *content.Content, item string) bool {
	it, ok := c.Items[item]
	if !ok || it.Category != "camp" || it.EvolvesFrom != "" || ownedInChain(s, c, item) != "" {
		return false
	}
	if _, found := recipeOf(c, item); !found && item != NapItem {
		return false
	}
	if item != ShelterItem && item != NapItem && ownedInChain(s, c, ShelterItem) == "" {
		return false
	}
	return campConditions(s, c, item) == nil
}

// Buildable lists the camp elements to offer on campement.html (see buildable), in alphabetical order as on the retro
// (barrière en bois, digue de retenue, douche, muret de pierre, protège feu, récupérateur d'eau, toit de feuilles). A
// monument of the Ancients is offered only with the devotion points it needs: every player owns the journal des
// anciens, and the retro capture, after the abri de fortune, offers no monument (guess).
func Buildable(s *State, c *content.Content, cfg config.Config) []string {
	var out []string
	for id := range c.Items {
		if buildable(s, c, id) && monumentCheck(s, c, cfg, id) == nil {
			out = append(out, id)
		}
	}
	sort.Strings(out) // the ids are the names without accents: same order
	return out
}

// BuildItem returns the camp element of a construction id (also the id of « Evoluer », evoluer_campement.html?id=).
func BuildItem(c *content.Content, id int) (string, bool) {
	for item, it := range c.Items {
		if it.Category == "camp" && it.BuildID > 0 && it.BuildID == id {
			return item, true
		}
	}
	return "", false
}

// Build advances the clocks and builds one camp element (an item of category camp with a recipe) from the camp page.
// The retro takes no energy for it (campement.html, « Vous avez fabriqué 1 hamac »), nor does the construction of the other
// elements (guess). A refusal leaves s untouched.
func Build(s *State, c *content.Content, cfg config.Config, item string, now time.Time) (Result, error) {
	c = EventContent(c, cfg, now)
	return campChange(s, c, cfg, now, func(w *State, res *Result) error {
		if err := monumentCheck(w, c, cfg, item); err != nil { // monuments of the Ancients (4c)
			return err
		}
		return build(w, c, item, res)
	})
}

// Evolve advances the clocks and evolves the owned camp element item into the next one of its chain (« Evoluer »,
// evoluer_campement.html?id=<build id of item>): it takes the recipe of the next element and replaces item with it. No
// energy, as Build (guess). A refusal leaves s untouched.
func Evolve(s *State, c *content.Content, cfg config.Config, item string, now time.Time) (Result, error) {
	c = EventContent(c, cfg, now)
	return campChange(s, c, cfg, now, func(w *State, res *Result) error { return evolve(w, c, item, res) })
}

func campChange(s *State, c *content.Content, cfg config.Config, now time.Time, fn func(w *State, res *Result) error) (Result, error) {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	if Paused(&w) {
		return Result{}, refuse(PausedMessage)
	}
	res := Result{}
	if err := fn(&w, &res); err != nil {
		return Result{}, err
	}
	pruneWear(&w)
	*s = w
	return res, nil
}

func campGuards(s *State) error {
	if s.InComa {
		return refuse("Vous êtes dans le coma.")
	}
	if s.Camp == nil {
		return refuse("Vous n'avez pas de campement.")
	}
	return nil
}

func build(s *State, c *content.Content, item string, res *Result) error {
	if err := campGuards(s); err != nil {
		return err
	}
	it := c.Items[item]
	if it.Category != "camp" {
		return refuse("Cette construction n'existe pas.")
	}
	if _, found := recipeOf(c, item); !found && item != NapItem { // the hamac is free (retro campement.html: no cost listed); the wiki has no recipe for it
		return refuse("Cette construction n'existe pas.")
	}
	switch {
	case s.Inventory[item] > 0:
		return refuse("Vous possédez déjà cet élément.")
	case ownedInChain(s, c, item) != "":
		return refuse("Vous possédez déjà un équipement équivalent ou meilleur.")
	case it.EvolvesFrom != "":
		return refuse("Cet élément s'obtient en faisant évoluer votre %s.", strings.ToLower(Name(c, it.EvolvesFrom)))
	case item != ShelterItem && item != NapItem && ownedInChain(s, c, ShelterItem) == "":
		return refuse("Vous devez d'abord construire un %s.", strings.ToLower(Name(c, ShelterItem)))
	}
	if err := campConditions(s, c, item); err != nil {
		return err
	}
	if err := payRecipe(s, c, item); err != nil {
		return err
	}
	s.Inventory[item] = 1
	setSolidity(s, c, item, "")
	res.Found = map[string]int{item: 1}
	res.Messages = append(res.Messages, "Vous avez fabriqué 1 "+strings.ToLower(Name(c, item)))
	return nil
}

// Evolvable returns the element the owned camp element item may evolve into now, "" when it has none or the wiki's
// conditions of the next level are not met (the ingredients are not looked at: the page shows what is missing).
func Evolvable(s *State, c *content.Content, item string) string {
	next := c.Items[item].EvolvesTo
	if next == "" || s.Inventory[item] <= 0 || campConditions(s, c, next) != nil {
		return ""
	}
	return next
}

func evolve(s *State, c *content.Content, item string, res *Result) error {
	if err := campGuards(s); err != nil {
		return err
	}
	it := c.Items[item]
	switch {
	case it.Category != "camp":
		return refuse("Cette construction n'existe pas.")
	case s.Inventory[item] <= 0:
		return refuse("Vous ne possédez pas cet élément.")
	case it.EvolvesTo == "":
		return refuse("Cet élément ne peut plus évoluer.")
	}
	next := it.EvolvesTo
	if err := campConditions(s, c, next); err != nil {
		return err
	}
	if err := payRecipe(s, c, next); err != nil {
		return err
	}
	delete(s.Inventory, item)
	delete(s.Wear, item)
	s.Inventory[next] = 1
	setSolidity(s, c, next, item)
	res.Found = map[string]int{next: 1}
	// guess: the retro text of an evolution is not captured; the one of a construction (« Vous avez fabriqué 1 hamac »)
	res.Messages = append(res.Messages, "Vous avez fabriqué 1 "+strings.ToLower(Name(c, next)))
	return nil
}

// payRecipe takes the ingredients of the recipe of item (none for the hamac), or refuses when one is missing.
func payRecipe(s *State, c *content.Content, item string) error {
	rec, _ := recipeOf(c, item)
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
	return nil
}
