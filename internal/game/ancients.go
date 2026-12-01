package game

// Plan 4c owns this file: Réveil des Anciens (offerings, devotion, prayers) and their aptitudes.

import (
	"fmt"
	"math"
	"slices"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// journalLevel: from this level on, the Journal des Anciens halves the resource, adventure-point and hunting objectives
// (wiki, forum:46409).
const journalLevel = 11

// statueTerrain is the terrain of the statue of an Ancient, one per island of the five.
const statueTerrain = "statue_de_l_ancien"

// statueLevel: from this level on, a player with the Journal des Anciens sees the statues (guess). The statue is seen
// with the journal (forum:57969 #4 and #12, 2009: buyers see it on the map and stand « au pied de la statue » at level
// 96, #11) and not without it: the retro player, levels 1 to 3 without the journal, sees « Jungle (C-2) » and the
// jungle actions on Shaolan (joueur autonome, 2026-11-28 22:15 and 2026-12-01 11:36). The remake gives the journal to
// every player (plan 3a), so the statue waits for the level where the journal starts to act (« Niveaux 11 à 99 »,
// purchase screen, Achat_Addon_des_Anciens.jpg).
const statueLevel = journalLevel

// helpLevel: « Proposer son aide » and the offerings are open from this level on: « Niveau 100 : Accès aux nouvelles
// actions de l'addon sur les cases des statues » (purchase screen); below it the statue only has the actions of the
// ruins (forum:57969 #11, level 96: « fouillé les lieux, prendre des pierres [...] et c'est tout », #102).
const helpLevel = 100

// SeesStatue reports whether the player sees the statues of the Ancients (statueLevel); otherwise their cell shows the
// terrain under them (content.Island.Under).
func SeesStatue(s *State) bool {
	return s != nil && s.Inventory[AddonItem] > 0 && s.Level >= statueLevel
}

// Offering is the offering in progress (State.Offering, at most one).
type Offering struct {
	Ancient string
	Needs   map[string]int `json:",omitempty"`
}

// clone deep-copies o (nil stays nil); clone() of the state calls it.
func (o *Offering) clone() *Offering {
	if o == nil {
		return nil
	}
	out := *o
	out.Needs = cloneMap(o.Needs)
	return &out
}

// journalObjectives halves (rounded up) the own_resource, ap and kill objectives from journalLevel on, for a player
// who owns the Journal des Anciens. It returns copies: the stored objectives are never changed, so the reduction
// applies once.
func journalObjectives(s *State, objs []content.Objective) []content.Objective {
	if s.Level < journalLevel || s.Inventory[AddonItem] <= 0 {
		return objs
	}
	out := make([]content.Objective, len(objs))
	for i, o := range objs {
		switch o.Kind {
		case "own_resource", "ap", "kill":
			o.Count = (o.Count + 1) / 2
		}
		out[i] = o
	}
	return out
}

// ancientGatherBonus is added to GatherBonus for resource: bonus_per_point (guess, like Scout) per point of each Ancient
// aptitude that names the resource (wiki).
func ancientGatherBonus(s *State, c *content.Content, cfg config.Config, resource string) float64 {
	bonus := 0.0
	for _, a := range c.Ancients.List {
		if slices.Contains(a.Gather, resource) {
			bonus += cfg.World.Ancients.BonusPerPoint * float64(s.Aptitudes[a.Aptitude])
		}
	}
	return bonus
}

// ancientCombatBonus is added to Attack, Defense and Hunt (Instinct prédateur): one point of attack and of hunting per
// point of the aptitude (guess; the wiki names the bonus without a figure).
func ancientCombatBonus(s *State, c *content.Content) (attack, defense, hunt int) {
	for _, a := range c.Ancients.List {
		if a.Combat {
			attack += s.Aptitudes[a.Aptitude]
			hunt += s.Aptitudes[a.Aptitude]
		}
	}
	return attack, 0, hunt
}

// statueAncient is the Ancient whose statue the player stands on and sees.
func statueAncient(s *State, c *content.Content) (content.Ancient, bool) {
	if id, ok := c.CellTerrain(s.Pos.Island, s.Pos.Row, s.Pos.Col); !ok || id != statueTerrain || !SeesStatue(s) {
		return content.Ancient{}, false
	}
	return c.Ancients.OfIsland(s.Pos.Island)
}

// ancientActions are the actions of the statues and monuments on the cell: « Proposer son aide » on a statue from
// helpLevel on (refused while another offering is under way), « Faire une offrande » on the statue of the Ancient of
// the offering, « Faire une prière » at the camp for each monument owned.
func ancientActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	var out []content.Action
	if a, ok := statueAncient(s, c); ok {
		switch {
		case s.Offering != nil && s.Offering.Ancient == a.ID:
			out = append(out, a.Offer)
		case s.Level >= helpLevel:
			out = append(out, a.Help)
		}
	}
	if atCamp(s) {
		for _, a := range c.Ancients.List {
			if s.Inventory[a.Monument] > 0 {
				out = append(out, a.Prayer)
			}
		}
	}
	return out
}

// ancientActionID maps a retro id to an Ancient action.
func ancientActionID(c *content.Content, retroID int) (string, bool) {
	for _, a := range c.Ancients.List {
		for _, act := range []content.Action{a.Help, a.Offer, a.Prayer} {
			if act.RetroID == retroID && retroID > 0 {
				return act.ID, true
			}
		}
	}
	return "", false
}

// ancientOf returns the Ancient whose action act is.
func ancientOf(c *content.Content, act content.Action) (content.Ancient, bool) {
	for _, a := range c.Ancients.List {
		if act.ID == a.Help.ID || act.ID == a.Offer.ID || act.ID == a.Prayer.ID {
			return a, true
		}
	}
	return content.Ancient{}, false
}

// offeringNeeds draws the offering of a: each of its resources, offering_share (guess) of the resource objective of
// the current level, or of 20 per level when the level asks none of it.
func offeringNeeds(s *State, c *content.Content, cfg config.Config, a content.Ancient) map[string]int {
	objs, _ := levelObjectives(s, c)
	needs := map[string]int{}
	for _, r := range a.Offering {
		base := 20 * max(s.Level, 1)
		for _, o := range objs {
			if o.Kind == "own_resource" && o.Target == r && o.Count > 0 {
				base = o.Count
			}
		}
		needs[r] = max(1, int(math.Ceil(cfg.World.Ancients.OfferingShare*float64(base))))
	}
	return needs
}

func addDevotion(s *State, id string, d int) {
	if s.Devotion == nil {
		s.Devotion = map[string]int{}
	}
	s.Devotion[id] = max(0, s.Devotion[id]+d) // never negative (wiki)
}

// doAncient performs an action of kind ancien_*. doCellAction has checked that the action is offered here; s is a
// working copy, dropped on a refusal.
func doAncient(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	a, ok := ancientOf(c, act)
	if !ok {
		return refuse("Action inconnue.")
	}
	ac := cfg.World.Ancients
	switch act.Kind {
	case "ancien_aide":
		switch {
		case s.Inventory[AddonItem] <= 0:
			return refuse("Il vous faut le %s.", Name(c, AddonItem))
		case s.Offering != nil:
			other, _ := c.Ancients.Ancient(s.Offering.Ancient)
			return refuse("Vous devez d'abord terminer votre offrande à l'Ancien de %s.", other.Name)
		}
		s.Vitals[content.Energie] -= act.Energy
		s.Offering = &Offering{Ancient: a.ID, Needs: offeringNeeds(s, c, cfg, a)}
		res.Messages = append(res.Messages, fmt.Sprintf("L'Ancien de %s accepte votre aide. Il demande en offrande : %s.", a.Name, missing(c, s.Offering.Needs)))
	case "ancien_offrande":
		if s.Offering == nil || s.Offering.Ancient != a.ID {
			return refuse("Vous n'avez pas d'offrande en cours pour cet Ancien.")
		}
		if !hasAll(s, s.Offering.Needs) {
			return refuse("Il vous faut %s.", missing(c, s.Offering.Needs))
		}
		s.Vitals[content.Energie] -= act.Energy
		take(s, s.Offering.Needs)
		s.Offering = nil
		pts := ac.Offering
		if s.Inventory[a.Monument] > 0 {
			pts = ac.OfferingMonument
		}
		addDevotion(s, a.ID, pts)
		for _, id := range a.Allies {
			addDevotion(s, id, ac.Ally)
		}
		for _, id := range a.Enemies {
			addDevotion(s, id, -ac.Enemy)
		}
		res.Messages = append(res.Messages, fmt.Sprintf("Vous faites une offrande à l'Ancien de %s : +%d points de dévotion, +%d à ses alliés, -%d à ses ennemis.",
			a.Name, pts, ac.Ally, ac.Enemy))
	case "ancien_priere":
		switch {
		case !atCamp(s) || s.Inventory[a.Monument] <= 0:
			return refuse("Il vous faut le %s à votre campement.", Name(c, a.Monument))
		case s.Devotion[a.ID] < ac.Prayer:
			return refuse("Il vous faut %d points de dévotion auprès de l'Ancien de %s.", ac.Prayer, a.Name)
		}
		s.Vitals[content.Energie] -= act.Energy
		addDevotion(s, a.ID, -ac.Prayer)
		res.Messages = append(res.Messages, fmt.Sprintf("Vous faites une prière à l'Ancien de %s.", a.Name))
		return give(s, c, map[string]int{a.Idol: 1}, res)
	default:
		return refuse("Action inconnue.")
	}
	return nil
}

// isMonument reports whether item is the monument of an Ancient.
func isMonument(c *content.Content, item string) bool {
	for _, a := range c.Ancients.List {
		if a.Monument == item {
			return true
		}
	}
	return false
}

// monumentCheck refuses to build the monument of an Ancient below monument_needs devotion points (forum:46409).
func monumentCheck(s *State, c *content.Content, cfg config.Config, item string) error {
	for _, a := range c.Ancients.List {
		if a.Monument == item && s.Devotion[a.ID] < cfg.World.Ancients.MonumentNeeds {
			return refuse("Il vous faut %d points de dévotion auprès de l'Ancien de %s.", cfg.World.Ancients.MonumentNeeds, a.Name)
		}
	}
	return nil
}

// AncientRelations lists, for the devotions page, the allies and enemies of each Ancient with their points.
type AncientRelations struct {
	Ancient           content.Ancient
	Points            int
	Allies, Enemies   []content.Ancient
	AllyPts, EnemyPts []int
}

// Relations returns the devotion of each Ancient with its allies and enemies, in the order of the data.
func Relations(s *State, c *content.Content) []AncientRelations {
	var out []AncientRelations
	for _, a := range c.Ancients.List {
		r := AncientRelations{Ancient: a, Points: s.Devotion[a.ID]}
		for _, id := range a.Allies {
			o, _ := c.Ancients.Ancient(id)
			r.Allies, r.AllyPts = append(r.Allies, o), append(r.AllyPts, s.Devotion[id])
		}
		for _, id := range a.Enemies {
			o, _ := c.Ancients.Ancient(id)
			r.Enemies, r.EnemyPts = append(r.Enemies, o), append(r.EnemyPts, s.Devotion[id])
		}
		out = append(out, r)
	}
	return out
}

// NeedsText lists quantities and names (« 10 Bois, 5 Feuille »), for the pages.
func NeedsText(c *content.Content, need map[string]int) string { return missing(c, need) }
