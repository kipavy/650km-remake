package config

import (
	"slices"
	"strings"
	"time"
)

// Plan 4b (ruins and quests) owns this file.

// RuinsConfig holds the ruins (ruins: section of config.yaml).
type RuinsConfig struct {
	// EntryEnergy is the energy (%) taken to enter the ruins: 60 (forum:7114, forum:559; the wiki says 90, a FAQ 40),
	// a guess until the retro is read on a Sunday.
	EntryEnergy int
	// LionsEnergy is the energy (%) of the lions' cupboard action, the only one paid inside (Ruines.wiki: 15).
	LionsEnergy int
	// Weekday is the opening day of the ruins (retro: Sunday, [J]accueil.html:299), from 00:00 to 24:00 (guess).
	Weekday time.Weekday
	// TreasureFindChance is the chance, at each move, to find a missing piece of the treasure map (quest « La carte au
	// trésor » : « au hasard en se déplaçant », wiki ; « très lente », the chance is a guess).
	TreasureFindChance float64
}

func DefaultRuins() RuinsConfig {
	return RuinsConfig{EntryEnergy: 60, LionsEnergy: 15, Weekday: time.Sunday, TreasureFindChance: 0.005}
}

type rawRuins struct {
	EntryEnergy *int     `yaml:"entry_energy"`
	LionsEnergy *int     `yaml:"lions_energy"`
	Weekday     *string  `yaml:"weekday"`
	Treasure    *float64 `yaml:"treasure_find_chance"`
}

var weekdays = map[string]time.Weekday{"sunday": time.Sunday, "monday": time.Monday, "tuesday": time.Tuesday,
	"wednesday": time.Wednesday, "thursday": time.Thursday, "friday": time.Friday, "saturday": time.Saturday}

func applyRuins(dst *RuinsConfig, r rawRuins, bad func(format string, args ...any)) {
	set(&dst.EntryEnergy, r.EntryEnergy)
	set(&dst.LionsEnergy, r.LionsEnergy)
	set(&dst.TreasureFindChance, r.Treasure)
	if dst.TreasureFindChance < 0 || dst.TreasureFindChance > 1 {
		bad("ruins.treasure_find_chance: must be in [0, 1], got %v", dst.TreasureFindChance)
	}
	if r.Weekday != nil {
		d, ok := weekdays[strings.ToLower(*r.Weekday)]
		if !ok {
			bad("ruins.weekday: unknown day %q", *r.Weekday)
		}
		dst.Weekday = d
	}
	if dst.EntryEnergy < 0 || dst.EntryEnergy > 100 {
		bad("ruins.entry_energy: must be in [0, 100], got %d", dst.EntryEnergy)
	}
	if dst.LionsEnergy < 0 || dst.LionsEnergy > 100 {
		bad("ruins.lions_energy: must be in [0, 100], got %d", dst.LionsEnergy)
	}
}

// QuestsConfig holds the quests (quests: section of config.yaml).
type QuestsConfig struct {
	// Closed lists the quests not offered: a quest not begun yet does not start (no action, no step). The default
	// closes « Mon rêve était trop beau »: the retro never shows « Fouiller le sable » (24 Plage cells and the crique of
	// Shaolan, joueur autonome 2026-12-01, levels 1 to 3), and its news of 26/11 and 28/11/2026 list the quests of 2009
	// put back (lance empoisonnée, lanterne éternelle, carte au trésor), not this one. In 2008-2009 it was open to every
	// player on any plage from the start (forum:47213 #0 and #36, forum:47127): why the retro hides it is unknown.
	Closed []string
}

func DefaultQuests() QuestsConfig {
	return QuestsConfig{Closed: []string{"mon_reve_etait_trop_beau"}}
}

type rawQuests struct {
	Closed *[]string `yaml:"closed"`
}

func applyQuests(dst *QuestsConfig, r rawQuests, bad func(format string, args ...any)) {
	set(&dst.Closed, r.Closed)
	for _, id := range dst.Closed {
		if id == "" {
			bad("quests.closed: empty quest id")
		}
	}
}

// QuestClosed reports whether quest id is closed (quests.closed).
func (q QuestsConfig) QuestClosed(id string) bool { return slices.Contains(q.Closed, id) }
