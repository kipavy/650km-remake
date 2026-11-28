package game

// Plan 4c owns this file: the island of Nowel.

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// nowelModQuest is the State.Quests key of the moderators hunt: Step lists the cells already hit, Done once the bonnet
// is given. It stays in Go (Task 11): the five moderators are hit in any order, which the sequential steps of the
// data quests (plan 4b) do not express.
const nowelModQuest = "nowel_moderateurs"

// nowelCalendar opens Nowel every year from cfg.World.Nowel.From to Until (cfg.Location; guess: 15/12 to 05/01, the
// wiki only gives a first opening on 17/12/2008 « pour une quinzaine »).
func nowelCalendar(cfg config.Config, now time.Time) bool {
	return cfg.World.Nowel.Open(now.In(location(cfg)))
}

// onNowel reports whether the player is on the island of Nowel.
func onNowel(s *State, c *content.Content) bool {
	return c.Nowel.Island != "" && s.Pos.Island == c.Nowel.Island
}

// nowelActions are the Nowel actions of the cell: the flight from a crique sauvage during the season, the flight back
// from the crique of Nowel, the gifts of the tree, the Grinch on the cell of the hour, the moderators not hit yet.
func nowelActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	n := c.Nowel
	if _, ok := c.Islands[n.Island]; !ok || n.Island == "" {
		return nil
	}
	if !onNowel(s, c) {
		if onCrique(s, c) && WorldAt(c, cfg, now).NowelOpen {
			return []content.Action{n.Flight}
		}
		return nil
	}
	var out []content.Action
	label := content.CellLabel(s.Pos.Row, s.Pos.Col)
	if label == n.ReturnCell {
		out = append(out, n.Return)
	}
	if label == n.Tree {
		for _, g := range n.Gifts {
			out = append(out, g.Action)
		}
	}
	if cell := n.Grinch.GrinchCell(now.In(location(cfg)).Hour()); cell != "" && cell == label {
		out = append(out, n.Grinch.Action)
	}
	hit := nowelHit(s)
	for _, m := range n.Moderators.List {
		if m.Cell == label && !slices.Contains(hit, m.Cell) && !s.Quests[nowelModQuest].Done {
			out = append(out, n.ModeratorAction(m))
		}
	}
	return out
}

// nowelHit lists the cells of the moderators already hit.
func nowelHit(s *State) []string { return strings.Fields(s.Quests[nowelModQuest].Step) }

// nowelActionID maps a retro id to a Nowel action.
func nowelActionID(c *content.Content, retroID int) (string, bool) {
	for _, a := range c.Nowel.Actions() {
		if a.RetroID == retroID && retroID > 0 {
			return a.ID, true
		}
	}
	return "", false
}

// hasAll reports whether the inventory holds every quantity of need.
func hasAll(s *State, need map[string]int) bool {
	for id, q := range need {
		if s.Inventory[id] < q {
			return false
		}
	}
	return true
}

// take removes need from the inventory (hasAll checked).
func take(s *State, need map[string]int) {
	for id, q := range need {
		if s.Inventory[id] -= q; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
	}
}

// give adds gain to the inventory and to res, with one « Vous récupérez » line per item; it refuses an overflow.
func give(s *State, c *content.Content, gain map[string]int, res *Result) error {
	if s.Inventory == nil {
		s.Inventory = map[string]int{}
	}
	for _, id := range slices.Sorted(maps.Keys(gain)) {
		q := gain[id]
		if s.Inventory[id] > math.MaxInt-q {
			return refuse("Quantité trop grande.")
		}
		s.Inventory[id] += q
		if res.Found == nil {
			res.Found = map[string]int{}
		}
		res.Found[id] += q
		res.Messages = append(res.Messages, fmt.Sprintf("Vous récupérez %d %s.", q, Name(c, id)))
	}
	return nil
}

// grinchKey is the DailyDone key of the Grinch hunt: one hunt per day (guess, cfg.Location; the wiki does not say).
const grinchKey = "grinch"

// unequipped returns an item of need that can be equipped (it has a slot) but is not, "" when there is none. An item
// without a slot (the fronde à neige of the data is a quest item) only needs to be in the inventory.
func unequipped(s *State, c *content.Content, need map[string]int) string {
	for _, id := range slices.Sorted(maps.Keys(need)) {
		if it, ok := c.Items[id]; ok && it.Slot != "" && s.Equipped[it.Slot] != id {
			return id
		}
	}
	return ""
}

func missing(c *content.Content, need map[string]int) string {
	var parts []string
	for _, id := range slices.Sorted(maps.Keys(need)) {
		parts = append(parts, fmt.Sprintf("%d %s", need[id], Name(c, id)))
	}
	return strings.Join(parts, ", ")
}

// doNowel performs an action of kind nowel_*. doCellAction has checked that the action is offered on the cell and
// that the energy suffices; s is a working copy, dropped on a refusal.
func doNowel(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	n := c.Nowel
	switch act.Kind {
	case "nowel_vol":
		if onNowel(s, c) || !WorldAt(c, cfg, now).NowelOpen {
			return refuse("L'île de Nowel n'est pas accessible.")
		}
		row, col, err := content.ParseCell(n.ReturnCell)
		if err != nil {
			return refuse("L'île de Nowel n'est pas accessible.")
		}
		from := s.Pos
		s.Vitals[content.Energie] -= act.Energy
		s.NowelFrom = &from
		s.Pos = Pos{Island: n.Island, Row: row, Col: col}
		visit(s, s.Pos)
		res.Messages = append(res.Messages, "Vous vous envolez pour l'île de Nowel.")
		gear := map[string]int{}
		for id, q := range n.Gear {
			if s.Inventory[id] == 0 {
				gear[id] = q
			}
		}
		return give(s, c, gear, res)
	case "nowel_retour":
		s.Vitals[content.Energie] -= act.Energy
		leaveNowel(s, c)
		res.Messages = append(res.Messages, "Vous quittez l'île de Nowel.")
	case "nowel_cadeau":
		for _, g := range n.Gifts {
			if g.Action.ID != act.ID {
				continue
			}
			if !hasAll(s, g.Cost) {
				return refuse("Il vous faut %s.", missing(c, g.Cost))
			}
			if len(g.Prizes) == 0 {
				return refuse("Ce cadeau est vide.")
			}
			s.Vitals[content.Energie] -= act.Energy
			take(s, g.Cost)
			res.Messages = append(res.Messages, "Vous ouvrez le cadeau.")
			return give(s, c, g.Prizes[r.Intn(len(g.Prizes))], res)
		}
		return refuse("Action inconnue.")
	case "nowel_grinch":
		today := dayIn(now, location(cfg))
		if s.DailyDone[grinchKey] == today {
			return refuse("Le Grinch s'est déjà enfui pour aujourd'hui. Revenez demain !")
		}
		if !hasAll(s, n.Grinch.Needs) {
			return refuse("Pour chasser le Grinch, il vous faut %s.", missing(c, n.Grinch.Needs))
		}
		if id := unequipped(s, c, n.Grinch.Needs); id != "" {
			return refuse("Vous devez d'abord équiper votre %s.", Name(c, id))
		}
		if s.DailyDone == nil {
			s.DailyDone = map[string]string{}
		}
		s.DailyDone[grinchKey] = today
		s.Vitals[content.Energie] -= act.Energy
		take(s, n.Grinch.Consumes)
		res.Messages = append(res.Messages, "Vous bombardez le Grinch de boules de neige : il est vaincu !")
		return give(s, c, n.Grinch.Gives, res)
	case "nowel_moderateur":
		for _, m := range n.Moderators.List {
			if n.ModeratorAction(m).ID != act.ID {
				continue
			}
			if !hasAll(s, n.Moderators.Consumes) {
				return refuse("Il vous faut %s.", missing(c, n.Moderators.Consumes))
			}
			s.Vitals[content.Energie] -= act.Energy
			take(s, n.Moderators.Consumes)
			if s.Quests == nil {
				s.Quests = map[string]QuestProgress{}
			}
			p := s.Quests[nowelModQuest]
			hit := append(nowelHit(s), m.Cell)
			p.Step = strings.Join(hit, " ")
			res.Messages = append(res.Messages, fmt.Sprintf("Vous touchez %s avec une boule de neige !", m.Name))
			if len(hit) >= len(n.Moderators.List) {
				p.Done = true
				res.Messages = append(res.Messages, "Vous avez touché toute l'équipe !")
				s.Quests[nowelModQuest] = p
				return give(s, c, n.Moderators.Reward, res)
			}
			s.Quests[nowelModQuest] = p
			return nil
		}
		return refuse("Action inconnue.")
	case "nowel_boules":
		if len(act.Items) == 0 || act.Max < act.Min || act.Min < 1 {
			return refuse("Action indisponible.")
		}
		s.Vitals[content.Energie] -= act.Energy
		return give(s, c, map[string]int{act.Items[0]: act.Min + r.Intn(act.Max-act.Min+1)}, res)
	default:
		return refuse("Action inconnue.")
	}
	return nil
}

// leaveNowel brings the player back to the cell it flew from (NowelFrom), else to the crique of its start island.
func leaveNowel(s *State, c *content.Content) {
	dest := s.Start
	if s.NowelFrom != nil {
		dest = *s.NowelFrom
	} else if p, ok := criquePos(c, s.Start.Island); ok {
		dest = p
	}
	s.Pos = dest
	s.NowelFrom = nil
	visit(s, dest)
}

// advanceNowel, in Advance: end of the season with the player on Nowel -> back to NowelFrom. NowelFrom is dropped
// once the player is off the island.
func advanceNowel(s *State, c *content.Content, cfg config.Config, w World, now time.Time) {
	switch {
	case onNowel(s, c) && !w.NowelOpen:
		leaveNowel(s, c)
		appendLog(s, "La saison de Nowel est finie : vous êtes ramené chez vous.")
	case !onNowel(s, c) && s.NowelFrom != nil:
		s.NowelFrom = nil
	}
}
