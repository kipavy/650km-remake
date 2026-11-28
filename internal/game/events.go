package game

// Plan 4a owns this file: daily events (mini-événements of the week-end, micro-événements).

import (
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// ActiveEvent is an event in force (World.Events).
type ActiveEvent struct {
	ID          string
	From, Until time.Time
}

// eventsAt draws the events active at now from the calendar and adds the overrides in force (ov).
func eventsAt(c *content.Content, cfg config.Config, now time.Time, ov []config.EventWindow) []ActiveEvent {
	return nil
}

// eventGatherMult multiplies the quantity gathered by act (1 = no event).
func eventGatherMult(s *State, c *content.Content, cfg config.Config, now time.Time, act content.Action) float64 {
	return 1
}

// eventGatherYield is the resource act yields under the events (gather_replace), act.Yields without one.
func eventGatherYield(s *State, c *content.Content, cfg config.Config, now time.Time, act content.Action) string {
	return act.Yields
}

// eventEnergyMult multiplies the energy cost of act (1 = no event); actionEnergy rounds up.
func eventEnergyMult(s *State, c *content.Content, cfg config.Config, now time.Time, act content.Action) float64 {
	return 1
}

// eventAptitudeMult multiplies the gathering bonus of an aptitude (Scout x5).
func eventAptitudeMult(s *State, c *content.Content, cfg config.Config, now time.Time, aptitude string) float64 {
	return 1
}

// eventLoot is the extra loot of a defeated animal, nil without event.
func eventLoot(s *State, c *content.Content, cfg config.Config, now time.Time, a content.Animal) map[string]int {
	return nil
}

// doEvent performs an action of kind event_*.
func doEvent(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	return refuse("Action inconnue.")
}
