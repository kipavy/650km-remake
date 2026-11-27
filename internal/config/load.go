package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"

	"km650/internal/content"
)

type rawConfig struct {
	Listen string `yaml:"listen"`
	DB     string `yaml:"db"`
	Assets string `yaml:"assets"`
	Data   string `yaml:"data"`
	Admin  struct {
		Login    *string `yaml:"login"`
		Password *string `yaml:"password"`
	} `yaml:"admin"`
	Time struct {
		Multiplier *float64 `yaml:"multiplier"`
		Timezone   string   `yaml:"timezone"`
	} `yaml:"time"`
	Energy struct {
		Regen *int      `yaml:"regen"`
		Every *duration `yaml:"every"`
	} `yaml:"energy"`
	Decay struct {
		Faim    *int `yaml:"faim"`
		Soif    *int `yaml:"soif"`
		Hygiene *int `yaml:"hygiene"`
	} `yaml:"decay"`
	Coma struct {
		Duration   *duration `yaml:"duration"`
		WakeHealth *int      `yaml:"wake_health"`
	} `yaml:"coma"`
	Gather struct {
		Normal *[2]int `yaml:"normal"`
		High   *[2]int `yaml:"high"`
	} `yaml:"gather"`
	Books struct {
		FindChance *float64 `yaml:"find_chance"`
	} `yaml:"books"`
	CraftEnergy   *int `yaml:"craft_energy"`
	SecureCookies bool `yaml:"secure_cookies"`
}

type duration time.Duration

func (d *duration) UnmarshalYAML(n *yaml.Node) error {
	var s string
	if err := n.Decode(&s); err != nil {
		return err
	}
	v, err := time.ParseDuration(s)
	if err != nil {
		return err
	}
	*d = duration(v)
	return nil
}

func set[T any](dst *T, src *T) {
	if src != nil {
		*dst = *src
	}
}

func setDur(dst *time.Duration, src *duration) {
	if src != nil {
		*dst = time.Duration(*src)
	}
}

func setStr(dst *string, src string) {
	if src != "" {
		*dst = src
	}
}

// Load reads path over Default(), rejects unknown keys and validates values.
func Load(path string) (Config, error) {
	c := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	var r rawConfig
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&r); err != nil && err.Error() != "EOF" {
		return c, fmt.Errorf("%s: %w", path, err)
	}

	setStr(&c.Listen, r.Listen)
	setStr(&c.DB, r.DB)
	setStr(&c.Assets, r.Assets)
	setStr(&c.Data, r.Data)
	set(&c.AdminLogin, r.Admin.Login)
	set(&c.AdminPassword, r.Admin.Password)
	set(&c.TimeMultiplier, r.Time.Multiplier)
	set(&c.EnergyRegen, r.Energy.Regen)
	setDur(&c.EnergyRegenEvery, r.Energy.Every)
	setDur(&c.ComaDuration, r.Coma.Duration)
	set(&c.ComaWakeHealth, r.Coma.WakeHealth)
	set(&c.GatherNormal, r.Gather.Normal)
	set(&c.GatherHigh, r.Gather.High)
	set(&c.BookFindChance, r.Books.FindChance)
	set(&c.CraftEnergy, r.CraftEnergy)
	c.SecureCookies = r.SecureCookies

	var errs []error
	bad := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	for vital, v := range map[content.Vital]*int{content.Faim: r.Decay.Faim, content.Soif: r.Decay.Soif, content.Hygiene: r.Decay.Hygiene} {
		if v != nil {
			c.Decay[vital] = *v
		}
	}
	if r.Time.Timezone != "" {
		loc, err := time.LoadLocation(r.Time.Timezone)
		if err != nil {
			bad("time.timezone: unknown timezone %q", r.Time.Timezone)
		} else {
			c.Location = loc
		}
	}

	if c.TimeMultiplier <= 0 {
		bad("time.multiplier: must be > 0, got %v", c.TimeMultiplier)
	}
	if c.EnergyRegen < 0 {
		bad("energy.regen: must be >= 0, got %d", c.EnergyRegen)
	}
	if c.EnergyRegenEvery <= 0 {
		bad("energy.every: must be > 0, got %v", c.EnergyRegenEvery)
	}
	for _, vital := range []content.Vital{content.Faim, content.Soif, content.Hygiene} {
		if c.Decay[vital] < 0 {
			bad("decay.%s: must be >= 0, got %d", vital, c.Decay[vital])
		}
	}
	if c.ComaDuration <= 0 {
		bad("coma.duration: must be > 0, got %v", c.ComaDuration)
	}
	if c.ComaWakeHealth < 1 || c.ComaWakeHealth > 100 {
		bad("coma.wake_health: must be in 1..100, got %d", c.ComaWakeHealth)
	}
	for key, g := range map[string][2]int{"gather.normal": c.GatherNormal, "gather.high": c.GatherHigh} {
		if g[0] < 0 || g[0] > g[1] {
			bad("%s: need 0 <= min <= max, got [%d, %d]", key, g[0], g[1])
		}
	}
	if c.BookFindChance < 0 || c.BookFindChance > 1 {
		bad("books.find_chance: must be in [0,1], got %v", c.BookFindChance)
	}
	if c.CraftEnergy < 0 {
		bad("craft_energy: must be >= 0, got %d", c.CraftEnergy)
	}
	return c, errors.Join(errs...)
}
