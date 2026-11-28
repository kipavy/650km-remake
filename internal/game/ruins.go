package game

// Plan 4b owns this file: ruins and their labyrinths.

import (
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// RuinRun is a player's game in the ruins (State.Ruin, nil outside).
type RuinRun struct {
	Island  string
	Cell    string          // A1..I9 of the ruin plan
	Session string          // World.RuinSession when the player entered
	Done    map[string]bool `json:",omitempty"` // cells whose room action was done in this game
}

// clone deep-copies r (nil stays nil); clone() of the state calls it.
func (r *RuinRun) clone() *RuinRun {
	if r == nil {
		return nil
	}
	out := *r
	out.Done = cloneMap(r.Done)
	return &out
}

// ruinsCalendar opens the ruins every Sunday, 00:00 to 24:00 (cfg.Location): the day is retro ([J]accueil.html:299),
// the hours a guess. from is the start of the window.
func ruinsCalendar(cfg config.Config, now time.Time) (open bool, from time.Time) {
	loc := location(cfg)
	if now.In(loc).Weekday() != time.Sunday {
		return false, time.Time{}
	}
	return true, localMidnight(now, loc)
}

// ruinAvailable replaces Available while the player is in a ruin (ok true): room actions, directions, exit, eat.
func ruinAvailable(s *State, c *content.Content, cfg config.Config, now time.Time) ([]content.Action, bool) {
	return nil, false
}

// ruinDo takes over Do while the player is in a ruin (handled true): moves G/C/D (ids 36-38), rooms, exit.
func ruinDo(s *State, c *content.Content, cfg config.Config, r RNG, in Input, now time.Time, res *Result) (bool, error) {
	return false, nil
}

// ruinActions are the dynamic ruin actions of the cell (enter the ruins...).
func ruinActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	return nil
}

// ruinActionID maps a retro id to a dynamic ruin action.
func ruinActionID(c *content.Content, retroID int) (string, bool) { return "", false }

// doRuin performs an action of kind ruin_*.
func doRuin(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	return refuse("Action inconnue.")
}

// advanceRuin, in Advance: ruins closed, session changed or coma -> out of the ruin.
func advanceRuin(s *State, c *content.Content, cfg config.Config, w World, now time.Time) {}
