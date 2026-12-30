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
		Mode  string    `yaml:"mode"`
		Tick  *duration `yaml:"tick"`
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
		WakeVitals *int      `yaml:"wake_vitals"`
		WakeEnergy *int      `yaml:"wake_energy"`
		WakeHealth *int      `yaml:"wake_health"` // legacy alias of wake_vitals
	} `yaml:"coma"`
	Gather struct {
		Base            *[2]int  `yaml:"base"`
		Normal          *[2]int  `yaml:"normal"` // legacy alias of base
		High            *[2]int  `yaml:"high"`
		Small           *[2]int  `yaml:"small"`
		ScoutPerPoint   *float64 `yaml:"scout_per_point"`
		MasteryPerPoint *float64 `yaml:"mastery_per_point"`
		HighPerPoint    *float64 `yaml:"high_per_point"`
		BonusCap        *float64 `yaml:"bonus_cap"`
	} `yaml:"gather"`
	Books struct {
		FindChance  *float64 `yaml:"find_chance"` // removed, kept so old files still load
		OtherChance *float64 `yaml:"other_chance"`
	} `yaml:"books"`
	CraftEnergy *int `yaml:"craft_energy"`
	Start       struct {
		Tea *int `yaml:"tea"`
	} `yaml:"start"`
	Disease struct {
		HealthSensitiveActions *[]string   `yaml:"health_sensitive_actions"`
		FullHealthFactor       *float64    `yaml:"full_health_factor"`
		HygieneMid             *float64    `yaml:"hygiene_mid"`
		HygieneLow             *float64    `yaml:"hygiene_low"`
		MedicineDivisor        *float64    `yaml:"medicine_divisor"`
		SeverityWeights        *[4]float64 `yaml:"severity_weights"`
		WaterMasteryPerPoint   *float64    `yaml:"water_mastery_per_point"`
		NotRandom              *[]string   `yaml:"not_random"`
	} `yaml:"disease"`
	Hunt struct {
		EncounterBase      *float64 `yaml:"encounter_base"`
		EncounterPerHunt   *float64 `yaml:"encounter_per_hunt"`
		EncounterMax       *float64 `yaml:"encounter_max"`
		MoveBase           *float64 `yaml:"move_base"`
		MovePerHunt        *float64 `yaml:"move_per_hunt"`
		MoveAttackMinLevel *int     `yaml:"move_attack_min_level"`
		Rounds             *int     `yaml:"rounds"`
		ClothesWearMax     *int     `yaml:"clothes_wear_max"`
	} `yaml:"hunt"`
	Travel struct {
		KnownIslands *[]string `yaml:"known_islands"`
		NamohaOpen   *bool     `yaml:"namoha_open"`
		Fish         *int      `yaml:"fish"`
		Energy       *int      `yaml:"energy"`
	} `yaml:"travel"`
	Traps struct {
		PlaceEnergy      *int           `yaml:"place_energy"`
		CollectMinEnergy *int           `yaml:"collect_min_energy"`
		FirstCollect     *string        `yaml:"first_collect"`
		YieldMax         map[string]int `yaml:"yield_max"` // merged over the defaults
		BonusPerPoint    *float64       `yaml:"bonus_per_point"`
	} `yaml:"traps"`
	Fishing struct {
		Base           *float64 `yaml:"base"`
		PerPoint       *float64 `yaml:"per_point"`
		Max            *float64 `yaml:"max"`
		Quantity       *[2]int  `yaml:"quantity"`
		SecretPerPoint *float64 `yaml:"secret_per_point"`
	} `yaml:"fishing"`
	MoveFinds struct {
		Chance          *float64           `yaml:"chance"`
		ObjectiveChance *float64           `yaml:"objective_chance"`
		Items           map[string]float64 `yaml:"items"` // replaces the default list when set
		SearchChance    *float64           `yaml:"search_chance"`
		PerPoint        *float64           `yaml:"per_point"`
		Rarities        map[string]float64 `yaml:"rarities"`
	} `yaml:"move_finds"`
	Shop struct {
		Daily    *int `yaml:"daily"`
		Cap      *int `yaml:"cap"`
		GrantMax *int `yaml:"grant_max"`
	} `yaml:"shop"`
	SecureCookies bool `yaml:"secure_cookies"`
	// The living world (plan 4): world.go, then one section per sub-plan (world_4a.go, world_4b.go, world_4c.go).
	World    rawWorld    `yaml:"world"`
	Events   rawEvents   `yaml:"events"`
	Haka     rawHaka     `yaml:"haka"`
	Ruins    rawRuins    `yaml:"ruins"`
	Quests   rawQuests   `yaml:"quests"`
	Nowel    rawNowel    `yaml:"nowel"`
	Weather  rawWeather  `yaml:"weather"`
	Ancients rawAncients `yaml:"ancients"`
	Ops      rawOps      `yaml:"ops"` // plan 5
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
	setStr(&c.EnergyMode, r.Energy.Mode)
	setDur(&c.EnergyTick, r.Energy.Tick)
	set(&c.EnergyRegen, r.Energy.Regen)
	setDur(&c.EnergyRegenEvery, r.Energy.Every)
	setDur(&c.ComaDuration, r.Coma.Duration)
	set(&c.ComaWakeVitals, r.Coma.WakeHealth)
	set(&c.ComaWakeVitals, r.Coma.WakeVitals)
	set(&c.ComaWakeEnergy, r.Coma.WakeEnergy)
	set(&c.GatherBase, r.Gather.Normal)
	set(&c.GatherBase, r.Gather.Base)
	set(&c.GatherHigh, r.Gather.High)
	set(&c.GatherSmall, r.Gather.Small)
	set(&c.GatherScoutPerPoint, r.Gather.ScoutPerPoint)
	set(&c.GatherMasteryPerPoint, r.Gather.MasteryPerPoint)
	set(&c.GatherHighPerPoint, r.Gather.HighPerPoint)
	set(&c.GatherBonusCap, r.Gather.BonusCap)
	set(&c.BookOtherChance, r.Books.OtherChance)
	set(&c.CraftEnergy, r.CraftEnergy)
	set(&c.StartTea, r.Start.Tea)
	c.SecureCookies = r.SecureCookies
	d := &c.Disease
	set(&d.HealthSensitive, r.Disease.HealthSensitiveActions)
	set(&d.FullHealthFactor, r.Disease.FullHealthFactor)
	set(&d.HygieneMid, r.Disease.HygieneMid)
	set(&d.HygieneLow, r.Disease.HygieneLow)
	set(&d.MedicineDivisor, r.Disease.MedicineDivisor)
	set(&d.SeverityWeights, r.Disease.SeverityWeights)
	set(&d.WaterMasteryPerPoint, r.Disease.WaterMasteryPerPoint)
	set(&d.NotRandom, r.Disease.NotRandom)
	h := &c.Hunt
	set(&h.EncounterBase, r.Hunt.EncounterBase)
	set(&h.EncounterPerHunt, r.Hunt.EncounterPerHunt)
	set(&h.EncounterMax, r.Hunt.EncounterMax)
	set(&h.MoveBase, r.Hunt.MoveBase)
	set(&h.MovePerHunt, r.Hunt.MovePerHunt)
	set(&h.MoveAttackMinLevel, r.Hunt.MoveAttackMinLevel)
	set(&h.Rounds, r.Hunt.Rounds)
	set(&h.ClothesWearMax, r.Hunt.ClothesWearMax)
	tr := &c.Travel
	set(&tr.KnownIslands, r.Travel.KnownIslands)
	set(&tr.NamohaOpen, r.Travel.NamohaOpen)
	set(&tr.Fish, r.Travel.Fish)
	set(&tr.Energy, r.Travel.Energy)
	tp := &c.Traps
	set(&tp.PlaceEnergy, r.Traps.PlaceEnergy)
	set(&tp.CollectMinEnergy, r.Traps.CollectMinEnergy)
	set(&tp.FirstCollect, r.Traps.FirstCollect)
	set(&tp.BonusPerPoint, r.Traps.BonusPerPoint)
	for id, k := range r.Traps.YieldMax {
		tp.YieldMax[id] = k
	}
	fi := &c.Fishing
	set(&fi.Base, r.Fishing.Base)
	set(&fi.PerPoint, r.Fishing.PerPoint)
	set(&fi.Max, r.Fishing.Max)
	set(&fi.Quantity, r.Fishing.Quantity)
	set(&fi.SecretPerPoint, r.Fishing.SecretPerPoint)
	set(&c.MoveFinds.Chance, r.MoveFinds.Chance)
	set(&c.MoveFinds.ObjectiveChance, r.MoveFinds.ObjectiveChance)
	set(&c.MoveFinds.SearchChance, r.MoveFinds.SearchChance)
	set(&c.MoveFinds.PerPoint, r.MoveFinds.PerPoint)
	if r.MoveFinds.Rarities != nil {
		c.MoveFinds.Rarities = r.MoveFinds.Rarities
	}
	if r.MoveFinds.Items != nil {
		c.MoveFinds.Items = r.MoveFinds.Items
	}
	sh := &c.Shop
	set(&sh.Daily, r.Shop.Daily)
	set(&sh.Cap, r.Shop.Cap)
	set(&sh.GrantMax, r.Shop.GrantMax)

	var errs []error
	bad := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }
	applyWorld(&c, &r, bad)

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
	if c.EnergyMode != EnergyHourly && c.EnergyMode != EnergyContinuous {
		bad("energy.mode: must be %q or %q, got %q", EnergyHourly, EnergyContinuous, c.EnergyMode)
	}
	if c.EnergyTick < time.Minute {
		bad("energy.tick: must be >= 1m, got %v", c.EnergyTick)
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
	if c.ComaWakeEnergy < 0 || c.ComaWakeEnergy > 100 {
		bad("coma.wake_energy: must be in 0..100, got %d", c.ComaWakeEnergy)
	}
	if c.ComaWakeVitals < 1 || c.ComaWakeVitals > 100 {
		bad("coma.wake_vitals: must be in 1..100, got %d", c.ComaWakeVitals)
	}
	for key, g := range map[string][2]int{"gather.base": c.GatherBase, "gather.high": c.GatherHigh, "gather.small": c.GatherSmall} {
		if g[0] < 0 || g[0] > g[1] {
			bad("%s: need 0 <= min <= max, got [%d, %d]", key, g[0], g[1])
		}
	}
	for key, f := range map[string]float64{"gather.scout_per_point": c.GatherScoutPerPoint, "gather.mastery_per_point": c.GatherMasteryPerPoint,
		"gather.high_per_point": c.GatherHighPerPoint, "gather.bonus_cap": c.GatherBonusCap} {
		if f < 0 {
			bad("%s: must be >= 0, got %v", key, f)
		}
	}
	if c.BookOtherChance < 0 || c.BookOtherChance > 1 {
		bad("books.other_chance: must be in [0,1], got %v", c.BookOtherChance)
	}
	if c.CraftEnergy < 0 {
		bad("craft_energy: must be >= 0, got %d", c.CraftEnergy)
	}
	for _, k := range []struct {
		key string
		f   float64
	}{{"disease.full_health_factor", d.FullHealthFactor}, {"disease.hygiene_mid", d.HygieneMid}, {"disease.hygiene_low", d.HygieneLow}} {
		if k.f < 0 {
			bad("%s: must be >= 0, got %v", k.key, k.f)
		}
	}
	if d.MedicineDivisor <= 0 {
		bad("disease.medicine_divisor: must be > 0, got %v", d.MedicineDivisor)
	}
	if d.WaterMasteryPerPoint < 0 || d.WaterMasteryPerPoint > 1 {
		bad("disease.water_mastery_per_point: must be in [0,1], got %v", d.WaterMasteryPerPoint)
	}
	total := 0.0
	for _, w := range d.SeverityWeights {
		if w < 0 {
			total = -1
			break
		}
		total += w
	}
	if total <= 0 {
		bad("disease.severity_weights: need weights >= 0 with a positive sum, got %v", d.SeverityWeights)
	}
	for _, k := range []struct {
		key string
		f   float64
	}{{"hunt.encounter_base", h.EncounterBase}, {"hunt.encounter_per_hunt", h.EncounterPerHunt}, {"hunt.encounter_max", h.EncounterMax},
		{"hunt.move_base", h.MoveBase}, {"hunt.move_per_hunt", h.MovePerHunt}} {
		if k.f < 0 || k.f > 1 {
			bad("%s: must be in [0,1], got %v", k.key, k.f)
		}
	}
	if h.MoveAttackMinLevel < 1 {
		bad("hunt.move_attack_min_level: must be >= 1, got %d", h.MoveAttackMinLevel)
	}
	if h.Rounds < 1 {
		bad("hunt.rounds: must be >= 1, got %d", h.Rounds)
	}
	if h.ClothesWearMax < 0 {
		bad("hunt.clothes_wear_max: must be >= 0, got %d", h.ClothesWearMax)
	}
	if tr.Fish < 0 {
		bad("travel.fish: must be >= 0, got %d", tr.Fish)
	}
	if tr.Energy < 0 || tr.Energy > 100 {
		bad("travel.energy: must be in 0..100, got %d", tr.Energy)
	}
	for key, e := range map[string]int{"traps.place_energy": tp.PlaceEnergy, "traps.collect_min_energy": tp.CollectMinEnergy} {
		if e < 0 || e > 100 {
			bad("%s: must be in 0..100, got %d", key, e)
		}
	}
	if tp.FirstCollect != FirstCollectNextHour && tp.FirstCollect != FirstCollectOneHour {
		bad("traps.first_collect: want %s or %s, got %q", FirstCollectNextHour, FirstCollectOneHour, tp.FirstCollect)
	}
	for id, k := range tp.YieldMax {
		if k < 1 {
			bad("traps.yield_max.%s: must be >= 1, got %d", id, k)
		}
	}
	if tp.BonusPerPoint < 0 {
		bad("traps.bonus_per_point: must be >= 0, got %v", tp.BonusPerPoint)
	}
	for key, f := range map[string]float64{"fishing.base": fi.Base, "fishing.per_point": fi.PerPoint, "fishing.max": fi.Max} {
		if f < 0 || f > 1 {
			bad("%s: must be in [0,1], got %v", key, f)
		}
	}
	if fi.Quantity[0] < 1 || fi.Quantity[0] > fi.Quantity[1] {
		bad("fishing.quantity: need 1 <= min <= max, got [%d, %d]", fi.Quantity[0], fi.Quantity[1])
	}
	if fi.SecretPerPoint < 0 {
		bad("fishing.secret_per_point: must be >= 0, got %v", fi.SecretPerPoint)
	}
	if mf := c.MoveFinds; mf.Chance < 0 || mf.Chance > 1 {
		bad("move_finds.chance: must be in [0,1], got %v", mf.Chance)
	}
	if oc := c.MoveFinds.ObjectiveChance; oc < 0 || oc > 1 {
		bad("move_finds.objective_chance: must be in [0,1], got %v", oc)
	}
	if mf := c.MoveFinds; mf.SearchChance < 0 || mf.SearchChance > 1 || mf.PerPoint < 0 || mf.PerPoint > 1 {
		bad("move_finds: search_chance and per_point must be in [0,1], got %v and %v", mf.SearchChance, mf.PerPoint)
	}
	for id, w := range c.MoveFinds.Rarities {
		if w < 0 {
			bad("move_finds.rarities.%s: must be >= 0, got %v", id, w)
		}
	}
	for id, w := range c.MoveFinds.Items {
		if w < 0 {
			bad("move_finds.items.%s: must be >= 0, got %v", id, w)
		}
	}
	if sh.Daily < 0 {
		bad("shop.daily: must be >= 0, got %d", sh.Daily)
	}
	if sh.Cap < 0 {
		bad("shop.cap: must be >= 0, got %d", sh.Cap)
	}
	if sh.GrantMax < 1 {
		bad("shop.grant_max: must be >= 1, got %d", sh.GrantMax)
	}
	if c.StartTea < 0 {
		bad("start.tea: must be >= 0, got %d", c.StartTea)
	}
	applyOps(&c.Ops, r.Ops, bad)
	return c, errors.Join(errs...)
}
