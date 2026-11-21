package config

import (
	"testing"
	"time"

	"km650/internal/content"
)

func TestConfigDefaults(t *testing.T) {
	c := Default()
	if c.EnergyRegen != 30 {
		t.Errorf("EnergyRegen = %d, want 30", c.EnergyRegen)
	}
	if c.ComaDuration != 4*time.Hour {
		t.Errorf("ComaDuration = %v, want 4h", c.ComaDuration)
	}
	if c.Location == nil || c.Location.String() != "Europe/Paris" {
		t.Errorf("Location = %v, want Europe/Paris", c.Location)
	}
	if c.TimeMultiplier != 1 || c.EnergyRegenEvery != 30*time.Minute {
		t.Errorf("TimeMultiplier/EnergyRegenEvery = %v/%v", c.TimeMultiplier, c.EnergyRegenEvery)
	}
	if c.Decay[content.Faim] != 2 || c.Decay[content.Soif] != 1 || c.Decay[content.Hygiene] != 1 {
		t.Errorf("Decay = %v", c.Decay)
	}
	if c.GatherNormal != [2]int{2, 6} || c.GatherHigh != [2]int{5, 12} {
		t.Errorf("Gather = %v %v", c.GatherNormal, c.GatherHigh)
	}
	if c.BookFindChance != 0.03 || c.CraftEnergy != 5 || c.ComaWakeHealth != 20 {
		t.Errorf("BookFindChance/CraftEnergy/ComaWakeHealth = %v/%v/%v", c.BookFindChance, c.CraftEnergy, c.ComaWakeHealth)
	}
	if c.Listen != ":8650" || c.DB != "650km.db" || c.Assets != "assets" || c.Data != "data" {
		t.Errorf("paths = %q %q %q %q", c.Listen, c.DB, c.Assets, c.Data)
	}
}
