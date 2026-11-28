package game

import (
	"time"

	"km650/internal/config"
)

const dayLayout = "2006-01-02"

// defaultEnergyStep and parisLoc stand in for unset cfg.EnergyRegenEvery and cfg.Location.
const defaultEnergyStep = 30 * time.Minute

var parisLoc = config.Default().Location

// location is the time zone of the game day (nap, spoilage).
func location(cfg config.Config) *time.Location {
	if cfg.Location == nil {
		return parisLoc
	}
	return cfg.Location
}

func energyStep(cfg config.Config) time.Duration {
	if cfg.EnergyRegenEvery <= 0 {
		return defaultEnergyStep
	}
	return cfg.EnergyRegenEvery
}

func hourFloor(t time.Time) time.Time { return t.UTC().Truncate(time.Hour) }

// hourTicks counts full UTC hours crossed after last (an hour boundary) up to now.
func hourTicks(last, now time.Time) int {
	n := hourFloor(now).Sub(hourFloor(last)) / time.Hour
	if n < 0 {
		return 0
	}
	return int(n)
}

// stepTicks counts step boundaries crossed between last and now.
func stepTicks(last, now time.Time, step time.Duration) int {
	n := now.UTC().Truncate(step).Sub(last.UTC().Truncate(step)) / step
	if n < 0 {
		return 0
	}
	return int(n)
}

func dayIn(t time.Time, loc *time.Location) string { return t.In(loc).Format(dayLayout) }

// daysCrossed counts calendar dates in loc entered after lastDay up to today.
func daysCrossed(lastDay, today string, loc *time.Location) int {
	d, err := time.ParseInLocation(dayLayout, lastDay, loc)
	if err != nil {
		return 0
	}
	n := 0
	for d.Format(dayLayout) < today {
		d = d.AddDate(0, 0, 1)
		n++
	}
	return n
}

// localHourFloor is the start of the full hour of t in loc (zones with a half-hour offset have their own full hours).
func localHourFloor(t time.Time, loc *time.Location) time.Time {
	_, off := t.In(loc).Zone()
	shift := time.Duration(off%3600) * time.Second
	return t.Add(shift).Truncate(time.Hour).Add(-shift)
}

// localHourTicks counts the full hours of loc crossed between last and now. Hours are absolute durations, so a
// daylight-saving change (23 or 25 hour days) neither adds nor drops a tick.
func localHourTicks(last, now time.Time, loc *time.Location) int {
	n := localHourFloor(now, loc).Sub(localHourFloor(last, loc)) / time.Hour
	if n < 0 {
		return 0
	}
	return int(n)
}
