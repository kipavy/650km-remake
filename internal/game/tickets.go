package game

// Plan 4c owns this file: scratch tickets and the stèle des aventuriers.

import (
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// ticketKey is the DailyDone key of a ticket game (minijeu=grattageRessource...): one ticket per game and per day.
func ticketKey(minijeu string) string { return "ticket:" + minijeu }

// doTicket performs an action of kind ticket_*.
func doTicket(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	return refuse("Action inconnue.")
}
