// Package config holds the tunable rule and server settings.
package config

import (
	"time"
	_ "time/tzdata"

	"km650/internal/content"
)

type Config struct {
	TimeMultiplier        float64
	EnergyRegen           int
	EnergyRegenEvery      time.Duration
	Decay                 map[content.Vital]int
	ComaDuration          time.Duration
	GatherBase            [2]int
	GatherSmall           [2]int
	GatherScoutPerPoint   float64
	GatherMasteryPerPoint float64
	GatherHighPerPoint    float64
	GatherBonusCap        float64
	GatherHigh            [2]int
	BookFindChance        float64
	CraftEnergy           int
	StartTea              int
	ComaWakeVitals        int
	Location              *time.Location
	Listen                string
	DB                    string
	Assets                string
	Data                  string
	AdminLogin            string
	AdminPassword         string
	SecureCookies         bool
}

func Default() Config {
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		panic(err) // tzdata is embedded, so this cannot happen
	}
	return Config{
		TimeMultiplier:        1,
		EnergyRegen:           30,
		EnergyRegenEvery:      30 * time.Minute,
		Decay:                 map[content.Vital]int{content.Faim: 2, content.Soif: 1, content.Hygiene: 1},
		ComaDuration:          4 * time.Hour,
		GatherBase:            [2]int{1, 10},
		GatherSmall:           [2]int{1, 5},
		GatherScoutPerPoint:   0.02,
		GatherMasteryPerPoint: 0.02,
		GatherHighPerPoint:    0.0667,
		GatherBonusCap:        1.40,
		GatherHigh:            [2]int{1, 20},
		BookFindChance:        0.03,
		CraftEnergy:           0,
		StartTea:              50,
		ComaWakeVitals:        50,
		Location:              loc,
		Listen:                ":8650",
		DB:                    "650km.db",
		Assets:                "assets",
		Data:                  "data",
	}
}
