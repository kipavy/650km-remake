// Package config holds the tunable rule and server settings.
package config

import (
	"time"
	_ "time/tzdata"

	"km650/internal/content"
)

type Config struct {
	TimeMultiplier   float64
	EnergyRegen      int
	EnergyRegenEvery time.Duration
	Decay            map[content.Vital]int
	ComaDuration     time.Duration
	GatherNormal     [2]int
	GatherHigh       [2]int
	BookFindChance   float64
	CraftEnergy      int
	ComaWakeHealth   int
	Location         *time.Location
	Listen           string
	DB               string
	Assets           string
	Data             string
	AdminLogin       string
	AdminPassword    string
	SecureCookies    bool
}

func Default() Config {
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		panic(err) // tzdata is embedded, so this cannot happen
	}
	return Config{
		TimeMultiplier:   1,
		EnergyRegen:      30,
		EnergyRegenEvery: 30 * time.Minute,
		Decay:            map[content.Vital]int{content.Faim: 2, content.Soif: 1, content.Hygiene: 1},
		ComaDuration:     4 * time.Hour,
		GatherNormal:     [2]int{2, 6},
		GatherHigh:       [2]int{5, 12},
		BookFindChance:   0.03,
		CraftEnergy:      5,
		ComaWakeHealth:   20,
		Location:         loc,
		Listen:           ":8650",
		DB:               "650km.db",
		Assets:           "assets",
		Data:             "data",
	}
}
