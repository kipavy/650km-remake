package game

import (
	"sort"

	"km650/internal/config"
	"km650/internal/content"
)

// moveFind gives, with cfg.MoveFinds.Chance, one common artefact on a move, drawn by its weight. On the retro the
// autonomous player found 1 barre de céréales (twice) and 1 bouteille de thé glacé in 433 moves, shown as the gain block
// « Vous récupérez 1 … » (2026-11-29 and 2026-12-01); the forum lists lingettes, thé and barres de céréales as what a
// tour of the island brings (forum:26949, 2008). Unknown items are skipped.
func moveFind(s *State, c *content.Content, cfg config.Config, r RNG, res *Result) {
	mf := cfg.MoveFinds
	if id := wantedFind(s, c, mf); id != "" && mf.ObjectiveChance > 0 {
		if r.Float64() < mf.ObjectiveChance {
			giveFound(s, c, res, id, 1)
			return
		}
	}
	if r.Float64() >= mf.Chance+searchBonus(s, mf) {
		return
	}
	if id := drawFind(c, mf, r); id != "" {
		giveFound(s, c, res, id, 1)
	}
}

// artefactSearches are the actions « Recherche : permet de trouver un artefact » (forum:42408): crash site, ruins, lac
// souterrain.
var artefactSearches = map[string]bool{"rechercher_un_objet_civilise": true, "fouiller_les_lieux": true, "plonger_dans_le_lac_souterrain": true,
	"plonger_admirer_les_coraux": true}

// civilFind draws the search of a crash site: SearchChance (rare at Recherche 0: 25 empty searches on the retro, « + de
// 40 clics et toujours rien » in forum:30143) + the bonus of Recherche.
func civilFind(s *State, c *content.Content, cfg config.Config, r RNG, res *Result) bool {
	mf := cfg.MoveFinds
	if r.Float64() >= mf.SearchChance+searchBonus(s, mf) {
		return false
	}
	id := drawFind(c, mf, r)
	if id == "" {
		return false
	}
	giveFound(s, c, res, id, 1)
	return true
}

// searchBonus is the chance added by Recherche, which « augmente les chances de trouver un artefact civilisé »: at 30
// points about one cell in three (wiki:Aptitudes).
func searchBonus(s *State, mf config.MoveFindsConfig) float64 {
	return mf.PerPoint * float64(Aptitude(s, "recherche"))
}

// drawFind draws one artefact among those of the official help (Item.Rarity, weighted by mf.Rarities) and mf.Items, whose
// weights win; "" when there is none.
func drawFind(c *content.Content, mf config.MoveFindsConfig, r RNG) string {
	weights := map[string]float64{}
	for id, it := range c.Items {
		if w := mf.Rarities[it.Rarity]; it.Rarity != "" && w > 0 {
			weights[id] = w
		}
	}
	for id, w := range mf.Items {
		if _, ok := c.Items[id]; ok && w > 0 {
			weights[id] = w
		}
	}
	ids := make([]string, 0, len(weights))
	for id := range weights {
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return ""
	}
	sort.Strings(ids)
	total := 0.0
	for _, id := range ids {
		total += weights[id]
	}
	x := r.Float64() * total
	for _, id := range ids {
		if x < weights[id] {
			return id
		}
		x -= weights[id]
	}
	return ids[len(ids)-1]
}

// wantedFind returns the move-find item that an own_item objective of the current level asks for and that the player
// does not own enough of yet, or "".
func wantedFind(s *State, c *content.Content, mf config.MoveFindsConfig) string {
	objs, ok := levelObjectives(s, c)
	if !ok {
		return ""
	}
	for _, o := range objs {
		if o.Kind != "own_item" || mf.Items[o.Target] <= 0 || s.Inventory[o.Target] >= o.Count {
			continue
		}
		if _, ok := c.Items[o.Target]; ok {
			return o.Target
		}
	}
	return ""
}
