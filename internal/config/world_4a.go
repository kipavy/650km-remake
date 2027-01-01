package config

// Plan 4a (events and Pirogue de Haka) owns this file.

// EventsConfig holds the daily events (events: section of config.yaml). The calendar is a guess (no source of V2); the
// window of the week-end (Friday 12:00 to Monday 12:00) and the length of the micro-events (15 min to 2 h) are wiki.
type EventsConfig struct {
	WeekendChance float64 // chance that a week-end has a mini-événement
	MicroPerDay   int     // at most this many micro-événements a day (uniform draw in 0..MicroPerDay)
	// The micro-événements start between MicroFrom:00 and MicroUntil:00 and last MicroMinMinutes to MicroMaxMinutes.
	MicroFrom, MicroUntil            int
	MicroMinMinutes, MicroMaxMinutes int
}

func DefaultEvents() EventsConfig {
	return EventsConfig{WeekendChance: 0.5, MicroPerDay: 2, MicroFrom: 8, MicroUntil: 23, MicroMinMinutes: 15, MicroMaxMinutes: 120}
}

type rawEvents struct {
	WeekendChance   *float64 `yaml:"weekend_chance"`
	MicroPerDay     *int     `yaml:"micro_per_day"`
	MicroFrom       *int     `yaml:"micro_from"`
	MicroUntil      *int     `yaml:"micro_until"`
	MicroMinMinutes *int     `yaml:"micro_min_minutes"`
	MicroMaxMinutes *int     `yaml:"micro_max_minutes"`
}

func applyEvents(dst *EventsConfig, r rawEvents, bad func(format string, args ...any)) {
	set(&dst.WeekendChance, r.WeekendChance)
	set(&dst.MicroPerDay, r.MicroPerDay)
	set(&dst.MicroFrom, r.MicroFrom)
	set(&dst.MicroUntil, r.MicroUntil)
	set(&dst.MicroMinMinutes, r.MicroMinMinutes)
	set(&dst.MicroMaxMinutes, r.MicroMaxMinutes)
	if dst.WeekendChance < 0 || dst.WeekendChance > 1 {
		bad("events.weekend_chance: must be in 0..1, got %v", dst.WeekendChance)
	}
	if dst.MicroPerDay < 0 {
		bad("events.micro_per_day: must be >= 0, got %d", dst.MicroPerDay)
	}
	if dst.MicroFrom < 0 || dst.MicroUntil > 24 || dst.MicroFrom >= dst.MicroUntil {
		bad("events.micro_from/micro_until: want 0 <= from < until <= 24, got %d and %d", dst.MicroFrom, dst.MicroUntil)
	}
	if dst.MicroMinMinutes < 1 || dst.MicroMaxMinutes < dst.MicroMinMinutes {
		bad("events.micro_min_minutes/micro_max_minutes: want 1 <= min <= max, got %d and %d", dst.MicroMinMinutes, dst.MicroMaxMinutes)
	}
}

// HakaConfig holds the Pirogue de Haka (haka: section of config.yaml). Both values are guesses: the wiki says only
// that the offers were « en constante rotation ».
type HakaConfig struct {
	OffersPerWeek int // rare pieces drawn each Monday at 0:00 UTC (6: retro, 2027-01-01)
	Energy        int // energy cost of a trade
}

func DefaultHaka() HakaConfig { return HakaConfig{OffersPerWeek: 6, Energy: 0} }

type rawHaka struct {
	OffersPerWeek *int `yaml:"offers_per_week"`
	Energy        *int `yaml:"energy"`
}

func applyHaka(dst *HakaConfig, r rawHaka, bad func(format string, args ...any)) {
	set(&dst.OffersPerWeek, r.OffersPerWeek)
	set(&dst.Energy, r.Energy)
	if dst.OffersPerWeek < 1 {
		bad("haka.offers_per_week: must be >= 1, got %d", dst.OffersPerWeek)
	}
	if dst.Energy < 0 || dst.Energy > 100 {
		bad("haka.energy: must be in 0..100, got %d", dst.Energy)
	}
}
