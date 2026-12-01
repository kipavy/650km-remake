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
	Animals   []content.Animal
	Diseases  []content.Disease
	// Files are the other files of data/, by path relative to it ("events.yaml", "ruins/shaolan.yaml"): the living world
	// (plan 4), one extraction step per sub-plan (worldSteps).
	Files map[string]any
}

// worldSteps are the extraction steps of the living world, each in the file of the sub-plan that owns it. They run
// after the base content (they may add islands, terrains or animals, reconciled with the rest) and write in b.Files.
var worldSteps = []func(dir string, b *Bundle, log *Log) error{
	extractEvents, extractHaka, extractRuins, extractQuests, extractNowel, extractAncients, extractBrothers,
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
	applyRetroTerrains(b.Terrains, log)
	if b.Items, b.Recipes, err = itemsAndRecipes(dir, log); err != nil {
		return nil, nil, err
	}
	if b.Levels, err = levels(dir, log); err != nil {
		return nil, nil, err
	}
	if b.Aptitudes, err = aptitudes(dir, log); err != nil {
		return nil, nil, err
	}
	if b.Animals, err = animals(dir, log); err != nil {
		return nil, nil, err
	}
	if b.Diseases, err = diseases(dir, log); err != nil {
		return nil, nil, err
	}
	for _, step := range worldSteps {
		if err := step(dir, b, log); err != nil {
			return nil, nil, err
		}
	}
	reconcileAnimalsAndDiseases(b, log)
	fixImages(b, dir, log)
	resolveGrants(b, log)
	if err := campChains(dir, b, log); err != nil {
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
	for i, it := range b.Items {
		if lvl, ok := retroBookLevel[it.ID]; ok && it.Category == "book" {
			log.Add("Valeurs devinées", "%s : niveau d'apparition %d (guess, le wiki dit %d) ; ramassé sur sa case au niveau 9 du rétro "+
				"et pas aux passages précédents, au niveau 6 au plus (joueur autonome, 2026-12-01)", it.ID, lvl, it.BookLevel)
			b.Items[i].BookLevel, b.Items[i].Source = lvl, "guess"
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

// retroBookLevel is the level from which a book lies on its cell, where the retro differs from Livres.wiki. The autonomous
// player picked these five up at level 9 (2026-12-01, 21:55-22:04 UTC), each on its first pass over its cell at level 9,
// though he had crossed the same cells at levels 4 to 6 without finding them (I-2 at level 4 only): their level is in
// 7..9 (5..9 for the livre de cuisine 1). 9 is a guess within that bound. The wiki puts them at 11 or 15, the livre de
// poterie in a quest only (« livre de poterie 1 » on the retro).
var retroBookLevel = map[string]int{
	"livre_de_metallurgie_1": 9,
	"livre_de_zoologie_1":    9,
	"livre_d_outillage_1":    9,
	"livre_de_poterie":       9,
	"livre_de_cuisine_1":     9,
}

// reconcileAnimalsAndDiseases drops references the content cannot resolve:
// terrain animals without a sheet, loot that is neither a resource nor an
// item, remedies that are not items and cured diseases that do not exist.
func reconcileAnimalsAndDiseases(b *Bundle, log *Log) {
	known := map[string]bool{}
	for _, r := range b.Resources {
		known[r.ID] = true
	}
	for _, it := range b.Items {
		known[it.ID] = true
	}
	animals := map[string]bool{}
	for i, a := range b.Animals {
		animals[a.ID] = true
		for _, k := range sortedKeys(a.Loot) {
			if !known[k] {
				log.Add("Animaux", "%s : butin %s %d ignoré (ni ressource ni objet)", a.ID, k, a.Loot[k])
				delete(b.Animals[i].Loot, k)
			}
		}
	}
	dropped := map[string][]string{}
	for i, t := range b.Terrains {
		kept := []string{}
		for _, a := range t.Animals {
			if animals[a] {
				kept = append(kept, a)
			} else {
				dropped[a] = append(dropped[a], t.ID)
			}
		}
		b.Terrains[i].Animals = kept
	}
	for _, a := range sortedKeys(dropped) {
		log.Add("Animaux de terrain retirés (sans fiche dans Animaux.wiki)", "%s (%s)", a, strings.Join(dropped[a], ", "))
	}
	diseases := map[string]bool{}
	for i, d := range b.Diseases {
		diseases[d.ID] = true
		kept := []string{}
		for _, r := range d.Remedies {
			if known[r] {
				kept = append(kept, r)
			} else {
				log.Add("Maladies", "%s : remède %s ignoré (objet non modélisé)", d.ID, r)
			}
		}
		b.Diseases[i].Remedies = kept
	}
	for i, it := range b.Items {
		if it.Use == nil || len(it.Use.Cures) == 0 {
			continue
		}
		u := *it.Use
		u.Cures = nil
		for _, d := range it.Use.Cures {
			if diseases[d] {
				u.Cures = append(u.Cures, d)
			} else {
				log.Add(topicItems, "%s : soigne %s, maladie inconnue ; ignoré", it.ID, d)
			}
		}
		if u.Vital == nil && u.Cures == nil && !u.LeaveComa && u.Gather == nil {
			b.Items[i].Use = nil
			continue
		}
		b.Items[i].Use = &u
	}
}

// resolveGrants maps each camp item's "Nouvelle Action" reference (action id or
// icon name, e.g. "Boir de l'eau.gif") to an extracted action, dropping the others.
func resolveGrants(b *Bundle, log *Log) {
	byRef := map[string]string{}
	for _, a := range b.Actions {
		byRef[a.ID] = a.ID
		if a.Image != "" {
			byRef[ID(cleanName(stem(a.Image)))] = a.ID
		}
	}
	for i, it := range b.Items {
		if it.Grants == "" {
			continue
		}
		if id, ok := byRef[it.Grants]; ok {
			b.Items[i].Grants = id
			continue
		}
		log.Add("Non modélisé", "%s : action %s non modélisée, ignorée", it.ID, it.Grants)
		b.Items[i].Grants = ""
	}
}
