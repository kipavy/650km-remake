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
	if mf.Chance <= 0 {
		return
	}
	ids := make([]string, 0, len(mf.Items))
	total := 0.0
	for id, w := range mf.Items {
		if _, ok := c.Items[id]; ok && w > 0 {
			ids = append(ids, id)
			total += w
		}
	}
	if total <= 0 || r.Float64() >= mf.Chance {
		return
	}
	sort.Strings(ids)
	x := r.Float64() * total
	pick := ids[len(ids)-1]
	for _, id := range ids {
		if x < mf.Items[id] {
			pick = id
			break
		}
		x -= mf.Items[id]
	}
	giveFound(s, c, res, pick, 1)
}
