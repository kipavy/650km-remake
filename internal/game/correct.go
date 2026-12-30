package game

import (
	"strings"

	"km650/internal/config"
	"km650/internal/content"
)

// MaxCorrectQty caps the quantity an admin correction can set.
const MaxCorrectQty = 9999

// Correction is an admin fix of a player's state; a nil field means "no change". The level and the aptitudes are
// not part of it: they follow the objectives.
type Correction struct {
	Sante, Faim, Soif, Hygiene, Energie *int
	Island, Cell                        *string // together; Cell as "B3" or "B-3"
	Item                                *string // with Qty: an item or resource id of the content
	Qty                                 *int    // >= 0; 0 removes the item
	WakeComa                            bool    // ends the coma as a normal wake-up (ComaWakeVitals, ComaWakeEnergy)
	Cure                                *string // id of the current disease, removed
}

// Apply bounds and applies corr to s, and returns the changed fields as {field: [before, after]}. A refusal
// (ErrRefused, with a French message) leaves s untouched. The caller advances s to now first.
func Apply(s *State, c *content.Content, cfg config.Config, corr Correction) (map[string][2]any, error) {
	w := clone(*s)
	diff := map[string][2]any{}
	if corr.WakeComa {
		if !w.InComa {
			return nil, refuse("Le joueur n'est pas dans le coma.")
		}
		w.InComa = false
		wakeFromComa(&w, c, cfg, &Result{})
		diff["coma"] = [2]any{true, false}
	}
	if corr.Cure != nil {
		if w.Disease == nil || w.Disease.ID != *corr.Cure {
			return nil, refuse("Le joueur n'a pas la maladie %q.", *corr.Cure)
		}
		w.Disease = nil
		diff["maladie"] = [2]any{*corr.Cure, ""}
	}
	for _, f := range []struct {
		v   content.Vital
		val *int
	}{{content.Sante, corr.Sante}, {content.Faim, corr.Faim}, {content.Soif, corr.Soif}, {content.Hygiene, corr.Hygiene}, {content.Energie, corr.Energie}} {
		if f.val == nil {
			continue
		}
		if *f.val < 0 || *f.val > 100 {
			return nil, refuse("%s : valeur entre 0 et 100, pas %d.", f.v, *f.val)
		}
		if old := s.Vitals[f.v]; old != *f.val || corr.WakeComa {
			diff[string(f.v)] = [2]any{old, *f.val}
		}
		w.Vitals[f.v] = *f.val
	}
	if (corr.Island == nil) != (corr.Cell == nil) {
		return nil, refuse("Un déplacement demande l'île et la case.")
	}
	if corr.Island != nil {
		if _, ok := c.Islands[*corr.Island]; !ok {
			return nil, refuse("Île inconnue : %q.", *corr.Island)
		}
		row, col, err := content.ParseCell(strings.ReplaceAll(strings.ToUpper(*corr.Cell), "-", ""))
		if err != nil {
			return nil, refuse("Case invalide : %q (format B3 ou B-3).", *corr.Cell)
		}
		p := Pos{Island: *corr.Island, Row: row, Col: col}
		if _, ok := terrainAt(c, p); !ok {
			return nil, refuse("La case %s n'existe pas sur l'île %s.", content.CellLabel(row, col), *corr.Island)
		}
		diff["position"] = [2]any{posLabel(w.Pos), posLabel(p)}
		w.Pos = p // the camp stays where it is
		visit(&w, p)
		discoverIsland(&w, p.Island)
	}
	if (corr.Item == nil) != (corr.Qty == nil) {
		return nil, refuse("Une correction d'inventaire demande l'objet et la quantité.")
	}
	if corr.Item != nil {
		id := *corr.Item
		_, isItem := c.Items[id]
		_, isRes := c.Resources[id]
		if !isItem && !isRes {
			return nil, refuse("Objet inconnu : %q.", id)
		}
		if *corr.Qty < 0 || *corr.Qty > MaxCorrectQty {
			return nil, refuse("Quantité entre 0 et %d, pas %d.", MaxCorrectQty, *corr.Qty)
		}
		diff["objet "+id] = [2]any{w.Inventory[id], *corr.Qty}
		if *corr.Qty == 0 {
			delete(w.Inventory, id)
			for slot, eq := range w.Equipped {
				if eq == id {
					delete(w.Equipped, slot)
				}
			}
		} else {
			w.Inventory[id] = *corr.Qty
		}
	}
	if len(diff) == 0 {
		return nil, refuse("Aucune correction demandée.")
	}
	pruneWear(&w)
	*s = w
	return diff, nil
}

func posLabel(p Pos) string { return p.Island + " " + content.CellLabel(p.Row, p.Col) }
