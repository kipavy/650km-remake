package config

import "time"

// WorldConfig holds the living world of plan 4: the seed of its draws, the admin overrides, and the settings of each
// sub-plan (events and Haka: 4a, ruins: 4b, tickets, Nowel and the Ancients: 4c, each in its own world_4x.go file).
type WorldConfig struct {
	// Seed feeds every draw of the world (Haka stock, ruin rooms, events): same seed and date, same world.
	Seed int64
	// Overrides are fixed overrides (tests); OverridesAt, when set, adds the ones in force at a given instant (the web
	// server reads them from the store). Neither is ever written back to config.yaml.
	Overrides   WorldOverrides
	OverridesAt func(now time.Time) WorldOverrides

	Events   EventsConfig
	Haka     HakaConfig
	Ruins    RuinsConfig
	Quests   QuestsConfig
	Nowel    NowelConfig
	Weather  WeatherConfig
	Ancients AncientsConfig
}

// DefaultWorldSeed is the seed of the world when world.seed is not set (guess: any fixed value works).
const DefaultWorldSeed = 650

func DefaultWorld() WorldConfig {
	return WorldConfig{
		Seed:     DefaultWorldSeed,
		Events:   DefaultEvents(),
		Haka:     DefaultHaka(),
		Ruins:    DefaultRuins(),
		Quests:   DefaultQuests(),
		Nowel:    DefaultNowel(),
		Weather:  DefaultWeather(),
		Ancients: DefaultAncients(),
	}
}

// Window is an admin override over [From, Until): Open forces the feature open (true) or closed (false).
type Window struct {
	From, Until time.Time
	Open        bool
}

// Contains reports whether t is in [From, Until).
func (w Window) Contains(t time.Time) bool { return !t.Before(w.From) && t.Before(w.Until) }

// EventWindow forces the catalogue event ID over its window (Open false cancels it).
type EventWindow struct {
	ID string
	Window
}

// WorldOverrides are the admin overrides of the world calendar (plan 5 writes them through store.PutWorldOverride).
// An override wins over the calendar, inside its window only; among several, the last one wins. HakaReroll > 0
// forces a new draw of the Haka stock.
type WorldOverrides struct {
	Events     []EventWindow
	Ruins      []Window
	Nowel      []Window
	HakaReroll int
}

// Merge returns o followed by p (p wins where both apply).
func (o WorldOverrides) Merge(p WorldOverrides) WorldOverrides {
	return WorldOverrides{
		Events:     append(append([]EventWindow(nil), o.Events...), p.Events...),
		Ruins:      append(append([]Window(nil), o.Ruins...), p.Ruins...),
		Nowel:      append(append([]Window(nil), o.Nowel...), p.Nowel...),
		HakaReroll: o.HakaReroll + p.HakaReroll,
	}
}

// At returns the overrides known at now: the fixed ones, then those of OverridesAt.
func (w WorldConfig) At(now time.Time) WorldOverrides {
	o := w.Overrides
	if w.OverridesAt != nil {
		o = o.Merge(w.OverridesAt(now))
	}
	return o
}

// rawWorld is the world: section of config.yaml.
type rawWorld struct {
	Seed *int64 `yaml:"seed"`
}

// applyWorld reads the world sections of config.yaml; each sub-plan reads and checks its own section.
func applyWorld(c *Config, r *rawConfig, bad func(format string, args ...any)) {
	set(&c.World.Seed, r.World.Seed)
	applyEvents(&c.World.Events, r.Events, bad)
	applyHaka(&c.World.Haka, r.Haka, bad)
	applyRuins(&c.World.Ruins, r.Ruins, bad)
	applyQuests(&c.World.Quests, r.Quests, bad)
	applyNowel(&c.World.Nowel, r.Nowel, bad)
	applyWeather(&c.World.Weather, r.Weather, bad)
	applyAncients(&c.World.Ancients, r.Ancients, bad)
}
