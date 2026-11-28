package game

// Plan 4c owns this file: the island of Nowel.

import (
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// nowelCalendar opens Nowel from 15/12 to 05/01 included (cfg.Location), guess: the wiki only gives a first opening on
// 17/12/2008 « pour une quinzaine ».
func nowelCalendar(cfg config.Config, now time.Time) bool {
	t := now.In(location(cfg))
	m, d := t.Month(), t.Day()
	return (m == time.December && d >= 15) || (m == time.January && d <= 5)
}

// nowelActions are the Nowel actions of the cell (fly to Nowel from a crique sauvage, tree, Grinch...).
func nowelActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	return nil
}

// nowelActionID maps a retro id to a Nowel action.
func nowelActionID(c *content.Content, retroID int) (string, bool) { return "", false }

// doNowel performs an action of kind nowel_*.
func doNowel(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	return refuse("Action inconnue.")
}

// advanceNowel, in Advance: end of the season with the player on Nowel -> back to NowelFrom.
func advanceNowel(s *State, c *content.Content, cfg config.Config, w World, now time.Time) {}
