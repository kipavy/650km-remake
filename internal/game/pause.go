package game

import (
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// The pause of options.html ([J]options.html:277, 362-363): « vous ne pourrez plus en sortir avant 3 jours. Pendant
// cette période, vous retournez à votre campement, ne perdez plus de ressources, ne tombez pas malade et ne pouvez pas
// être attaqué. »

// PauseDuration is the minimum length of a pause: « qu'au bout de 3 jours complets » ([J]options.html:277).
const PauseDuration = 72 * time.Hour

// PausedMessage is the refusal of every action during a pause (guess).
const PausedMessage = "Votre compte est en pause."

// Paused reports whether the player is in pause: from Pause until he leaves it with Unpause (guess: the exit is manual).
func Paused(s *State) bool { return !s.PausedUntil.IsZero() }

// advancePaused keeps the clocks of a paused player at now without any effect: no decay, no spoilage, no disease, no
// regeneration (guess for the regeneration). The shop allowance goes on (guess: the shop is outside the game).
func advancePaused(s *State, cfg config.Config, now time.Time) bool {
	if !Paused(s) {
		return false
	}
	s.LastHour = hourFloor(now)
	s.LastEnergy = newLastEnergy(cfg, now)
	s.LastDay = dayIn(now, location(cfg))
	advanceShop(s, cfg, now)
	return true
}

// Pause puts the player in pause for at least PauseDuration, at his camp, or at his start cell without a camp (guess).
// It is refused during a coma (guess).
func Pause(s *State, c *content.Content, cfg config.Config, now time.Time) error {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	switch {
	case Paused(&w):
		return refuse("Votre compte est déjà en pause.")
	case w.InComa:
		return refuse("Vous êtes dans le coma.")
	case w.Ruin != nil:
		return refuse("Vous ne pouvez pas vous mettre en pause dans les ruines.") // guess
	case w.NowelFrom != nil:
		return refuse("Vous ne pouvez pas vous mettre en pause sur Nowel.") // guess
	}
	w.Pos = w.Start
	if w.Camp != nil {
		w.Pos = *w.Camp
	}
	visit(&w, w.Pos)
	w.PausedUntil = now.Add(PauseDuration).UTC()
	w.PausedAt = now.UTC()
	*s = w
	return nil
}

// Unpause ends the pause, not before PausedUntil. The clocks start again from now: nothing of the pause is caught up,
// and the timers (disease, buffs, traps) are pushed back by the real length of the pause, as if it had not happened.
func Unpause(s *State, cfg config.Config, now time.Time) error {
	if !Paused(s) {
		return refuse("Votre compte n'est pas en pause.")
	}
	if now.Before(s.PausedUntil) {
		return refuse("Vous pourrez reprendre le jeu le %s.", s.PausedUntil.In(location(cfg)).Format("02/01/2006 à 15:04"))
	}
	advancePaused(s, cfg, now)
	if !s.PausedAt.IsZero() && now.After(s.PausedAt) {
		d := now.Sub(s.PausedAt)
		if s.Disease != nil {
			s.Disease.Until = s.Disease.Until.Add(d)
		}
		if s.FireUntil.After(s.PausedAt) {
			s.FireUntil = s.FireUntil.Add(d)
		}
		for id, until := range s.Tools {
			s.Tools[id] = until.Add(d)
		}
		for i := range s.Buffs {
			s.Buffs[i].Until = s.Buffs[i].Until.Add(d)
		}
		for i := range s.Traps {
			if !s.Traps[i].NextAt.IsZero() {
				s.Traps[i].NextAt = s.Traps[i].NextAt.Add(d)
			}
		}
	}
	s.PausedUntil, s.PausedAt = time.Time{}, time.Time{}
	return nil
}
