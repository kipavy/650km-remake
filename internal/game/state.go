// Package game implements the player state and the rules engine.
package game

import (
	"time"

	"km650/internal/content"
)

type Pos struct {
	Island string
	Row    int
	Col    int
}

type State struct {
	Vitals         map[content.Vital]int
	Pos            Pos
	Start          Pos
	Camp           *Pos
	Inventory      map[string]int
	Equipped       map[string]string
	Level          int
	AptitudePoints int
	Aptitudes      map[string]int
	ComaUntil      time.Time
	InComa         bool
	NapDay         string // YYYY-MM-DD, Europe/Paris
	LastHour       time.Time
	LastEnergy     time.Time
	LastDay        string // YYYY-MM-DD, Europe/Paris
	Log            []string
}

var allVitals = []content.Vital{content.Faim, content.Soif, content.Hygiene, content.Sante, content.Energie}

// NewState returns a fresh player at start; clocks are set to now so nothing applies retroactively.
func NewState(c *content.Content, start Pos, now time.Time) State {
	vitals := make(map[content.Vital]int, len(allVitals))
	for _, v := range allVitals {
		vitals[v] = 100
	}
	return State{
		Vitals:     vitals,
		Pos:        start,
		Start:      start,
		Inventory:  map[string]int{},
		Equipped:   map[string]string{},
		Level:      1,
		Aptitudes:  map[string]int{},
		LastHour:   hourFloor(now),
		LastEnergy: now.UTC().Truncate(defaultEnergyStep),
		LastDay:    dayIn(now, parisLoc),
	}
}
