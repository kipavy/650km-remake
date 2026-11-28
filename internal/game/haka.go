package game

// Plan 4a owns this file: adventure points and the Pirogue de Haka.

import (
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// hakaWeekStart is the start of the Haka week containing now: Monday 4:00 (loc), guess.
func hakaWeekStart(now time.Time, loc *time.Location) time.Time {
	t := now.In(loc)
	m := localMidnight(t, loc)
	m = m.AddDate(0, 0, -((int(m.Weekday()) + 6) % 7)) // Monday 00:00
	start := time.Date(m.Year(), m.Month(), m.Day(), 4, 0, 0, 0, loc)
	if t.Before(start) {
		start = start.AddDate(0, 0, -7)
	}
	return start
}

// hakaStock draws the offers of the week with NewRNG(seed) (World.HakaStock).
func hakaStock(c *content.Content, cfg config.Config, seed int64) []string { return nil }

// hakaActions are the offers of the stock on a pirogue_de_haka cell.
func hakaActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	return nil
}

// hakaActionID maps a retro id (2000-2099) to a Haka offer.
func hakaActionID(c *content.Content, retroID int) (string, bool) { return "", false }

// doHaka performs an action of kind haka_* (the trade).
func doHaka(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	return refuse("Action inconnue.")
}
