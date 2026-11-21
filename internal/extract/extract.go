package extract

import (
	"sort"
	"strings"

	"km650/internal/content"
)

// Bundle is the whole extracted content, ready to be written under data/.
type Bundle struct {
	Resources []content.Resource
	Terrains  []content.Terrain
	Islands   []content.Island
	Actions   []content.Action
	Items     []content.Item
	Recipes   []content.Recipe
	Levels    []content.Level
	Aptitudes []content.Aptitude
}

const guessSlot = "outil"

// Extract runs every domain extractor and reconciles cross-references:
// terrain actions are limited to extracted actions, and items that a level
// asks to equip get a slot.
func Extract(dir string) (*Bundle, *Log, error) {
	log := &Log{}
	b := &Bundle{}
	var err error
	if b.Resources, err = resources(dir, log); err != nil {
		return nil, nil, err
	}
	if b.Terrains, err = Terrains(dir); err != nil {
		return nil, nil, err
	}
	if b.Islands, err = islands(dir, log); err != nil {
		return nil, nil, err
	}
	if b.Actions, err = actions(dir, log); err != nil {
		return nil, nil, err
	}
	if b.Items, b.Recipes, err = itemsAndRecipes(dir, log); err != nil {
		return nil, nil, err
	}
	if b.Levels, err = levels(dir, log); err != nil {
		return nil, nil, err
	}
	if b.Aptitudes, err = aptitudes(dir, log); err != nil {
		return nil, nil, err
	}

	for _, id := range sortedKeys(mapMarine) {
		log.Add("Corrections", "%s : marine (classé terrain rare non marin par Terrains.wiki) d'après les légendes des cartes — %s", id, mapMarine[id])
	}
	known := map[string]bool{}
	for _, a := range b.Actions {
		known[a.ID] = true
	}
	dropped := map[string][]string{}
	for i, t := range b.Terrains {
		kept := []string{}
		for _, a := range t.Actions {
			if known[a] {
				kept = append(kept, a)
			} else {
				dropped[a] = append(dropped[a], t.ID)
			}
		}
		b.Terrains[i].Actions = kept
	}
	for _, a := range sortedKeys(dropped) {
		log.Add("Actions de terrain retirées (non modélisées)", "%s (%s)", a, strings.Join(dropped[a], ", "))
	}

	equipped := map[string]bool{}
	for _, l := range b.Levels {
		for _, o := range l.Objectives {
			if o.Kind == "equipped" {
				equipped[o.Target] = true
			}
		}
	}
	for i, it := range b.Items {
		if equipped[it.ID] && it.Slot == "" {
			b.Items[i].Slot, b.Items[i].Source = guessSlot, "guess"
			log.Add("Valeurs devinées", "%s : emplacement %q (guess), un niveau demande de s'en équiper mais le wiki ne donne pas d'emplacement", it.ID, guessSlot)
		}
	}
	for _, it := range b.Items {
		if it.Category == "book" && it.BookLevel == 0 {
			log.Add("Livres", "%s : pas de niveau d'apparition (quête, ruines ou monstre) ; book_level 0", it.ID)
		}
	}
	sort.Slice(b.Levels, func(i, j int) bool { return b.Levels[i].N < b.Levels[j].N })
	return b, log, nil
}
