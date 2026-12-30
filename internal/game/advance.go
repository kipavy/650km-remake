package game

import (
	"math"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

const comaLog = "Vous sombrez dans le coma."

var decayVitals = []content.Vital{content.Faim, content.Soif, content.Hygiene}

// Advance lazily applies everything that happened between the state's clocks and now.
func Advance(s *State, c *content.Content, cfg config.Config, now time.Time) {
	if advancePaused(s, cfg, now) {
		return
	}
	mult := cfg.TimeMultiplier
	if mult <= 0 {
		mult = 1
	}
	advanceHours(s, c, cfg, mult, now)
	if s.Disease != nil && !now.Before(s.Disease.Until) {
		endDisease(s, c) // ends at Until, not at the next tick
	}
	advanceEnergy(s, cfg, mult, now)
	advanceDays(s, c, cfg, now)
	advanceShop(s, cfg, now)
	advanceWorld(s, c, cfg, now)
	pruneBuffs(s, now)
	wearTools(s, c, now)
	pruneWear(s)
	visit(s, s.Pos) // states saved before discovery existed
}

func advanceHours(s *State, c *content.Content, cfg config.Config, mult float64, now time.Time) {
	n := hourTicks(s.LastHour, now)
	if n == 0 {
		return
	}
	decay := make(map[content.Vital]int, len(decayVitals))
	for _, v := range decayVitals {
		decay[v] = int(math.Round(float64(cfg.Decay[v]) * mult))
	}
	t := hourFloor(s.LastHour)
	for i := 0; i < n; i++ {
		t = t.Add(time.Hour)
		if s.InComa && allZero(s, decayVitals) && s.Disease == nil {
			break // nothing can change any more
		}
		for _, v := range decayVitals {
			addVital(s, v, -decay[v])
		}
		if !s.InComa {
			hourlyGifts(s, t)
		}
		diseaseTick(s, c, mult, t) // before the coma check of this tick
		if s.InComa {
			continue
		}
		loss := 0
		if s.Vitals[content.Soif] == 0 {
			loss += 2
		}
		if s.Vitals[content.Faim] == 0 {
			loss++
		}
		if s.Vitals[content.Hygiene] == 0 && t.Hour()%2 == 0 {
			loss++
		}
		addVital(s, content.Sante, -loss)
		if s.Vitals[content.Sante] == 0 {
			enterComa(s, cfg, t)
		}
	}
	s.LastHour = hourFloor(now)
}

func advanceEnergy(s *State, cfg config.Config, mult float64, now time.Time) {
	var n int
	var step time.Duration
	hourly := cfg.EnergyMode != config.EnergyContinuous // the retro mode is the default
	if hourly {
		n = tickBoundaries(s.LastEnergy, now, location(cfg), energyTick(cfg), 100)
	} else {
		step = energyStep(cfg)
		n = stepTicks(s.LastEnergy, now, step)
	}
	if n == 0 {
		return
	}
	gain := int(math.Round(float64(cfg.EnergyRegen) * mult))
	cur := s.Vitals[content.Energie]
	if gain > 0 && n > (100-cur)/gain+1 {
		n = (100-cur)/gain + 1 // avoid overflow; result is capped anyway
	}
	addVital(s, content.Energie, n*gain)
	if hourly {
		s.LastEnergy = now.UTC()
		return
	}
	s.LastEnergy = now.UTC().Truncate(step)
}

func advanceDays(s *State, c *content.Content, cfg config.Config, now time.Time) {
	loc := location(cfg)
	today := dayIn(now, loc)
	if s.LastDay != "" && today <= s.LastDay {
		return
	}
	n := daysCrossed(s.LastDay, today, loc)
	s.LastDay = today
	if n == 0 {
		return
	}
	for _, b := range s.Buffs { // boîte à pharmacie: « chaque nuit », while it lasts
		for v, q := range b.Night {
			if !s.InComa {
				addVital(s, v, q*n)
			}
		}
	}
	// logistique « Augmente la durée de conservation des denrées alimentaires »: 2 % less lost per point (guess)
	keep := max(0, 1-logisticsPerPoint*float64(s.Aptitudes["logistique"]))
	for id, qty := range s.Inventory {
		r, ok := c.Resources[id]
		if !ok || !r.Consumable || r.SpoilPerDay <= 0 {
			continue
		}
		left := qty - int(math.Round(float64(n*r.SpoilPerDay)*keep))
		if left <= 0 {
			delete(s.Inventory, id)
		} else {
			s.Inventory[id] = left
		}
	}
}

const logisticsPerPoint = 0.02

func allZero(s *State, vs []content.Vital) bool {
	for _, v := range vs {
		if s.Vitals[v] != 0 {
			return false
		}
	}
	return true
}

// addVital changes a vital by delta, keeping it within [0, 100].
func addVital(s *State, v content.Vital, delta int) {
	x := s.Vitals[v] + delta
	if x < 0 {
		x = 0
	} else if x > 100 {
		x = 100
	}
	s.Vitals[v] = x
}
