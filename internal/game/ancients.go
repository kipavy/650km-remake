package game

// Plan 4c owns this file: Réveil des Anciens (offerings, devotion, prayers) and their aptitudes.

import (
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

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

// ancientGatherBonus is added to GatherBonus for resource (Colonisation, Symbiose...), 0 = none.
func ancientGatherBonus(s *State, c *content.Content, cfg config.Config, resource string) float64 {
	return 0
}

// ancientCombatBonus is added to Attack, Defense and Hunt (Instinct prédateur).
func ancientCombatBonus(s *State, c *content.Content) (attack, defense, hunt int) { return 0, 0, 0 }

// ancientActions are the actions of the statues and monuments on the cell.
func ancientActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	return nil
}

// ancientActionID maps a retro id to an Ancient action.
func ancientActionID(c *content.Content, retroID int) (string, bool) { return "", false }

// doAncient performs an action of kind ancien_*.
func doAncient(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	return refuse("Action inconnue.")
}
