package config

import (
	"os"
	"path/filepath"
	"strings"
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

func writeCfg(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadOverridesDefaults(t *testing.T) {
	c, err := Load(writeCfg(t, "gather:\n  normal: [1, 3]\nenergy:\n  every: 10m\ntime:\n  timezone: UTC\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.GatherNormal != [2]int{1, 3} {
		t.Errorf("GatherNormal = %v", c.GatherNormal)
	}
	if c.GatherHigh != [2]int{5, 12} || c.EnergyRegenEvery != 10*time.Minute || c.Location.String() != "UTC" {
		t.Errorf("unexpected: %v %v %v", c.GatherHigh, c.EnergyRegenEvery, c.Location)
	}
}

func TestLoadRejectsNegative(t *testing.T) {
	for _, body := range []string{
		"time:\n  multiplier: 0\n",
		"time:\n  multiplier: -2\n",
		"gather:\n  high: [9, 3]\n",
		"books:\n  find_chance: 1.5\n",
		"coma:\n  wake_health: 0\n",
		"time:\n  timezone: Nowhere/Land\n",
		"decay:\n  faim: -1\n",
		"typo_key: 1\n",
	} {
		if _, err := Load(writeCfg(t, body)); err == nil {
			t.Errorf("Load(%q) = nil error", body)
		}
	}
}

func TestLoadJoinsErrorsNamingKeys(t *testing.T) {
	_, err := Load(writeCfg(t, "time:\n  multiplier: 0\ncraft_energy: -1\n"))
	if err == nil || !strings.Contains(err.Error(), "time.multiplier") || !strings.Contains(err.Error(), "craft_energy") {
		t.Errorf("err = %v", err)
	}
}

func TestLoadExampleIsDefault(t *testing.T) {
	c, err := Load("../../config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	d := Default()
	if c.GatherNormal != d.GatherNormal || c.EnergyRegenEvery != d.EnergyRegenEvery || c.ComaDuration != d.ComaDuration ||
		c.BookFindChance != d.BookFindChance || c.Listen != d.Listen || c.Decay[content.Faim] != 2 {
		t.Errorf("example differs from defaults: %+v", c)
	}
}

func TestLoadSecureCookies(t *testing.T) {
	if Default().SecureCookies {
		t.Error("secure_cookies must default to false")
	}
	c, err := Load(writeCfg(t, "secure_cookies: true\n"))
	if err != nil || !c.SecureCookies {
		t.Errorf("%v %v", c.SecureCookies, err)
	}
}
