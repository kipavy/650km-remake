package game

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// Trap is a trap placed on a cell; it can be collected Uses more times, from NextAt on.
type Trap struct {
	Item   string
	Island string
	Cell   string // label such as "D4"
	Uses   int
	NextAt time.Time
}

// trapAptitudes maps the resource a trap yields to the aptitude that boosts it (guess, research §3).
var trapAptitudes = map[string]string{
	"viande":     "chasse",
	"poisson":    "secret_du_pecheur",
	"coquillage": "maitrise_de_l_eau",
}

// TrapsAt lists the traps placed on p.
func TrapsAt(s *State, p Pos) []Trap {
	cell := content.CellLabel(p.Row, p.Col)
	var out []Trap
	for _, t := range s.Traps {
		if t.Island == p.Island && t.Cell == cell {
			out = append(out, t)
		}
	}
	return out
}

// trapIndex is the index of the trap of act's family on the player's cell, -1 when none.
func trapIndex(s *State, act content.Action) int {
	cell := content.CellLabel(s.Pos.Row, s.Pos.Col)
	for i, t := range s.Traps {
		if t.Island == s.Pos.Island && t.Cell == cell && slices.Contains(act.Items, t.Item) {
			return i
		}
	}
	return -1
}

// TrapPlacement is the placing of one owned trap: an action of #actions-environnement like the others, one per item,
// as the retro gives each choice its own a#id (« Voyager vers Inaho », « ... Karaho »). guess: no placing was seen on
// the retro; the label is the action's (wiki:Actions) when the player owns a single trap of the family, followed by
// the trap's name in parentheses when he owns several.
type TrapPlacement struct {
	Item   string
	Action content.Action // ID is the trap_place action
}

// TrapRetroID is the a#id of placing act.Items[i]: the action's own id for the first item, then (guess)
// 10000 + 10 x id + i, above every other range of ids (content validation keeps i < 10).
func TrapRetroID(act content.Action, i int) int {
	if i == 0 {
		return act.RetroID
	}
	return 10000 + 10*act.RetroID + i
}

// TrapPlacements lists the placings of act for the traps the player owns, in the action's order.
func TrapPlacements(s *State, c *content.Content, act content.Action) []TrapPlacement {
	owned := TrapChoices(s, act)
	var out []TrapPlacement
	for i, id := range act.Items {
		if !slices.Contains(owned, id) {
			continue
		}
		a := act
		a.RetroID = TrapRetroID(act, i)
		if len(owned) > 1 {
			a.Name = fmt.Sprintf("%s (%s)", act.Name, strings.ToLower(Name(c, id)))
		}
		out = append(out, TrapPlacement{Item: id, Action: a})
	}
	return out
}

// TrapPlacementByRetroID maps the a#id of a placing to its action and item.
func TrapPlacementByRetroID(c *content.Content, retroID int) (action, item string, ok bool) {
	for _, a := range c.Actions {
		if a.Kind != "trap_place" {
			continue
		}
		for i, id := range a.Items {
			if TrapRetroID(a, i) == retroID {
				return a.ID, id, true
			}
		}
	}
	return "", "", false
}

// TrapChoices lists the owned items act can place, in the action's order.
func TrapChoices(s *State, act content.Action) []string {
	var out []string
	for _, id := range act.Items {
		if s.Inventory[id] > 0 {
			out = append(out, id)
		}
	}
	return out
}

func placeTrap(s *State, c *content.Content, cfg config.Config, act content.Action, item string, now time.Time, res *Result) error {
	if item == "" {
		if owned := TrapChoices(s, act); len(owned) > 0 {
			item = owned[0]
		}
	}
	it, known := c.Items[item]
	switch {
	case item == "":
		return refuse("Il vous manque un objet nécessaire.")
	case !known || !slices.Contains(act.Items, item) || it.TrapUses <= 0:
		return refuse("Cet objet ne se pose pas ici.")
	case s.Inventory[item] <= 0:
		return refuse("Vous ne possédez pas cet objet.")
	case trapIndex(s, act) >= 0:
		return refuse("Vous avez déjà posé un piège de ce type ici.")
	case s.Vitals[content.Energie] < cfg.Traps.PlaceEnergy:
		return refuse("Vous n'avez pas assez d'énergie.")
	}
	s.Vitals[content.Energie] -= cfg.Traps.PlaceEnergy
	removeOne(s, item)
	next := hourFloor(now).Add(time.Hour)
	if cfg.Traps.FirstCollect == config.FirstCollectOneHour {
		next = now.UTC().Add(time.Hour)
	}
	s.Traps = append(s.Traps, Trap{Item: item, Island: s.Pos.Island, Cell: content.CellLabel(s.Pos.Row, s.Pos.Col), Uses: it.TrapUses, NextAt: next})
	res.Messages = append(res.Messages, fmt.Sprintf("Vous posez : %s.", it.Name))
	return nil
}

// collectTrap empties the trap of act's family on the cell: free, but it needs
// cfg.Traps.CollectMinEnergy, and only once per hour.
func collectTrap(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, now time.Time, res *Result) error {
	i := trapIndex(s, act)
	switch {
	case i < 0:
		return refuse("Vous n'avez pas posé de piège de ce type ici.")
	case s.Vitals[content.Energie] < cfg.Traps.CollectMinEnergy:
		return refuse("Vous êtes trop fatigué pour relever votre piège.")
	case now.Before(s.Traps[i].NextAt):
		return refuse("Votre piège n'est pas encore prêt : prochaine relève à %s.", s.Traps[i].NextAt.In(location(cfg)).Format("15h04"))
	}
	t := &s.Traps[i]
	k := max(cfg.Traps.YieldMax[t.Item], 1)
	bonus := cfg.Traps.BonusPerPoint * float64(s.Aptitudes[trapAptitudes[act.Yields]])
	q := int(math.Round(float64(1+r.Intn(k)) * (1 + bonus) * eventNamedMult(c, cfg, now, act)))
	s.Inventory[act.Yields] += q
	res.Found = map[string]int{act.Yields: q}
	name := Name(c, t.Item)
	res.Messages = append(res.Messages, fmt.Sprintf("Vous relevez votre %s : %d x %s.", name, q, Name(c, act.Yields)))
	if t.Uses--; t.Uses <= 0 {
		s.Traps = slices.Delete(s.Traps, i, i+1)
		res.Messages = append(res.Messages, fmt.Sprintf("Piège usé et retiré : %s.", name))
		return nil
	}
	t.NextAt = hourFloor(now).Add(time.Hour)
	return nil
}

// fishTool is the owned fishing tool of act with the best fish bonus, "" when none.
// The tool must be equipped: on the retro « Pêcher » appears at the source F-7 only once the crafted canne à pêche is
// equipped (equiper.html?id=15), not while it is merely owned (joueur, 2026-12-01). A tool without a slot (harpon in
// the wiki data) cannot be equipped and still counts when owned (guess).
func fishTool(s *State, c *content.Content, act content.Action) string {
	best := ""
	for _, id := range act.Items {
		if s.Inventory[id] > 0 && (c.Items[id].Slot == "" || isEquipped(s, id)) && (best == "" || c.Items[id].Fish > c.Items[best].Fish) {
			best = id
		}
	}
	return best
}

// FishChance is the success chance of rod fishing with tool (research §3, guess).
func FishChance(s *State, c *content.Content, cfg config.Config, tool string) float64 {
	f := cfg.Fishing
	return min(f.Max, f.Base+f.PerPoint*float64(Aptitude(s, "peche")+c.Items[tool].Fish))
}

// fish casts the best owned tool; the tool wears by one only on a catch.
func fish(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, now time.Time, res *Result) error {
	tool := fishTool(s, c, act)
	if tool == "" {
		return refuse("Il vous manque un objet nécessaire.")
	}
	f := cfg.Fishing
	if f.Quantity[1] < f.Quantity[0] {
		return refuse("Action indisponible.")
	}
	s.Vitals[content.Energie] -= act.Energy
	if r.Float64() >= FishChance(s, c, cfg, tool) {
		res.Messages = append(res.Messages, "Vous ne trouvez pas de poisson cette fois-ci") // retro text, without a full stop
		return nil
	}
	base := f.Quantity[0] + r.Intn(f.Quantity[1]-f.Quantity[0]+1)
	q := int(math.Round(float64(base) * (1 + f.SecretPerPoint*float64(Aptitude(s, "secret_du_pecheur"))) * eventNamedMult(c, cfg, now, act)))
	s.Inventory[act.Yields] += q
	res.Found = map[string]int{act.Yields: q}
	// shown as the retro's gain block « Vous récupérez 6 unités de poisson » (web.gain drops this line)
	res.Messages = append(res.Messages, fmt.Sprintf("Vous trouvez %d x %s.", q, Name(c, act.Yields)))
	if wearItem(s, c, tool, 1) {
		res.Messages = append(res.Messages, fmt.Sprintf("Votre %s se brise.", Name(c, tool)))
	}
	return nil
}

// repairTraps drops the traps whose item or cell the content no longer knows.
func repairTraps(s *State, c *content.Content) {
	s.Traps = slices.DeleteFunc(s.Traps, func(t Trap) bool {
		row, col, err := content.ParseCell(t.Cell)
		_, terrain := terrainAt(c, Pos{Island: t.Island, Row: row, Col: col})
		if it, ok := c.Items[t.Item]; ok && it.TrapUses > 0 && err == nil && terrain {
			return false
		}
		log.Printf("repair: trap %+v dropped", t)
		return true
	})
	if len(s.Traps) == 0 {
		s.Traps = nil
	}
}

// isEquipped reports whether item id is worn in some slot.
func isEquipped(s *State, id string) bool {
	for _, e := range s.Equipped {
		if e == id {
			return true
		}
	}
	return false
}
