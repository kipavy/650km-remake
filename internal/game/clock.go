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

func energyTick(cfg config.Config) time.Duration {
	if cfg.EnergyTick < time.Minute {
		return time.Hour
	}
	return cfg.EnergyTick
}

// DailyResetHour is the hour (game time zone) the daily actions, the scratch tickets, the trades and the mountain start
// anew: « à 1 h du matin (heure de France), comme les tickets à gratter et les actions quotidiennes » (retro, news of
// 2026-12-19).
const DailyResetHour = 1

// gameDay is the day of the daily tasks at now: the date of the last DailyResetHour.
func gameDay(cfg config.Config, now time.Time) string {
	return dailyResetStart(location(cfg), now, DailyResetHour).Format(dayLayout)
}

// dailyResetStart is the last hour:00 (in loc) at or before now: the start of a game day that resets at that hour.
func dailyResetStart(loc *time.Location, now time.Time, hour int) time.Time {
	l := now.In(loc)
	start := time.Date(l.Year(), l.Month(), l.Day(), hour, 0, 0, 0, loc)
	if now.Before(start) {
		start = time.Date(l.Year(), l.Month(), l.Day()-1, hour, 0, 0, 0, loc)
	}
	return start
}

func localMidnight(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// tickFloor is the last boundary at or before t: multiples of tick from the local midnight of t.
func tickFloor(t time.Time, loc *time.Location, tick time.Duration) time.Time {
	m := localMidnight(t, loc)
	return m.Add(t.Sub(m) / tick * tick)
}

// nextTick is the first boundary after b; a day ends with a boundary at the next local midnight, so that the
// 23 h and 25 h days of the clock changes neither add nor drop a boundary.
func nextTick(b time.Time, loc *time.Location, tick time.Duration) time.Time {
	m := localMidnight(b, loc)
	cand := m.Add((b.Sub(m)/tick + 1) * tick)
	y, mo, d := m.Date()
	if nm := time.Date(y, mo, d+1, 0, 0, 0, 0, loc); !cand.Before(nm) {
		return nm
	}
	return cand
}

// tickBoundaries counts the tick boundaries (local time) in (last, now], at most limit.
func tickBoundaries(last, now time.Time, loc *time.Location, tick time.Duration, limit int) int {
	n := 0
	for b := tickFloor(last, loc, tick); n < limit; n++ {
		b = nextTick(b, loc, tick)
		if b.After(now) {
			break
		}
	}
	return n
}
