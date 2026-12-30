package config

import (
	"os"
	"path/filepath"
	"reflect"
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
	if c.ComaDuration != time.Hour {
		t.Errorf("ComaDuration = %v, want 1h", c.ComaDuration)
	}
	if c.Location == nil || c.Location.String() != "Europe/Paris" {
		t.Errorf("Location = %v, want Europe/Paris", c.Location)
	}
	if c.TimeMultiplier != 1 || c.EnergyRegenEvery != time.Hour || c.EnergyMode != EnergyHourly {
		t.Errorf("TimeMultiplier/EnergyRegenEvery = %v/%v", c.TimeMultiplier, c.EnergyRegenEvery)
	}
	if c.Decay[content.Faim] != 1 || c.Decay[content.Soif] != 1 || c.Decay[content.Hygiene] != 2 {
		t.Errorf("Decay = %v", c.Decay)
	}
	if c.GatherBase != [2]int{1, 10} || c.GatherHigh != [2]int{1, 20} || c.GatherSmall != [2]int{1, 5} {
		t.Errorf("Gather = %v %v %v", c.GatherBase, c.GatherHigh, c.GatherSmall)
	}
	if c.GatherScoutPerPoint != 0.02 || c.GatherMasteryPerPoint != 0.02 || c.GatherHighPerPoint != 0.0667 || c.GatherBonusCap != 1.4 {
		t.Errorf("Gather bonus = %v %v %v %v", c.GatherScoutPerPoint, c.GatherMasteryPerPoint, c.GatherHighPerPoint, c.GatherBonusCap)
	}
	if c.BookOtherChance != 1 || c.CraftEnergy != 0 || c.ComaWakeVitals != 20 || c.ComaWakeEnergy != 30 {
		t.Errorf("BookOtherChance/CraftEnergy/ComaWakeVitals = %v/%v/%v", c.BookOtherChance, c.CraftEnergy, c.ComaWakeVitals)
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
	c, err := Load(writeCfg(t, "gather:\n  base: [1, 3]\n  scout_per_point: 0.05\nenergy:\n  every: 10m\ntime:\n  timezone: UTC\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.GatherBase != [2]int{1, 3} || c.GatherScoutPerPoint != 0.05 {
		t.Errorf("GatherBase = %v, scout %v", c.GatherBase, c.GatherScoutPerPoint)
	}
	if c.GatherHigh != [2]int{1, 20} || c.EnergyRegenEvery != 10*time.Minute || c.Location.String() != "UTC" {
		t.Errorf("unexpected: %v %v %v", c.GatherHigh, c.EnergyRegenEvery, c.Location)
	}
}

// Old configs keep loading: gather.normal and coma.wake_health map onto the new keys.
func TestLoadLegacyKeys(t *testing.T) {
	c, err := Load(writeCfg(t, "gather:\n  normal: [2, 6]\ncoma:\n  wake_health: 20\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.GatherBase != [2]int{2, 6} || c.ComaWakeVitals != 20 {
		t.Errorf("GatherBase %v ComaWakeVitals %d", c.GatherBase, c.ComaWakeVitals)
	}
	c, err = Load(writeCfg(t, "gather:\n  normal: [2, 6]\n  base: [1, 4]\ncoma:\n  wake_health: 20\n  wake_vitals: 60\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.GatherBase != [2]int{1, 4} || c.ComaWakeVitals != 60 {
		t.Errorf("new keys must win: GatherBase %v ComaWakeVitals %d", c.GatherBase, c.ComaWakeVitals)
	}
}

func TestLoadRejectsNegative(t *testing.T) {
	for _, body := range []string{
		"time:\n  multiplier: 0\n",
		"time:\n  multiplier: -2\n",
		"gather:\n  high: [9, 3]\n",
		"books:\n  other_chance: 1.5\n",
		"travel:\n  fish: -1\n",
		"travel:\n  energy: 101\n",
		"coma:\n  wake_health: 0\n",
		"coma:\n  wake_vitals: 101\n",
		"gather:\n  small: [3, 1]\n",
		"gather:\n  bonus_cap: -1\n",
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
	if c.GatherBase != d.GatherBase || c.GatherHigh != d.GatherHigh || c.GatherSmall != d.GatherSmall ||
		c.GatherScoutPerPoint != d.GatherScoutPerPoint || c.GatherHighPerPoint != d.GatherHighPerPoint ||
		c.CraftEnergy != d.CraftEnergy || c.ComaWakeVitals != d.ComaWakeVitals || c.EnergyRegenEvery != d.EnergyRegenEvery || c.ComaDuration != d.ComaDuration ||
		c.BookOtherChance != d.BookOtherChance || c.StartTea != d.StartTea || c.Listen != d.Listen || !reflect.DeepEqual(c.Decay, d.Decay) ||
		!reflect.DeepEqual(c.Disease, d.Disease) || c.Hunt != d.Hunt || !reflect.DeepEqual(c.Travel, d.Travel) ||
		!reflect.DeepEqual(c.Traps, d.Traps) || c.Fishing != d.Fishing || c.Shop != d.Shop {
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

func TestExampleDropsLegacyKeys(t *testing.T) {
	b, err := os.ReadFile("../../config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"wake_health", "normal:"} {
		if strings.Contains(string(b), k) {
			t.Errorf("config.example.yaml still documents %q", k)
		}
	}
}

func TestLoadStartTea(t *testing.T) {
	if Default().StartTea != 50 {
		t.Errorf("default StartTea = %d", Default().StartTea)
	}
	c, err := Load(writeCfg(t, "start:\n  tea: 20\n"))
	if err != nil || c.StartTea != 20 {
		t.Errorf("tea = %d, %v", c.StartTea, err)
	}
	if _, err := Load(writeCfg(t, "start:\n  tea: -1\n")); err == nil || !strings.Contains(err.Error(), "start.tea") {
		t.Errorf("err = %v", err)
	}
}

func TestDiseaseDefaultsAndLoad(t *testing.T) {
	d := Default().Disease
	if d.FullHealthFactor != 0 || d.HygieneMid != 1.5 || d.HygieneLow != 2 || d.MedicineDivisor != 60 ||
		d.SeverityWeights != [4]float64{60, 25, 12, 3} || d.WaterMasteryPerPoint != 0.01 {
		t.Errorf("disease defaults = %+v", d)
	}
	if len(d.HealthSensitive) != 4 || d.HealthSensitive[0] != "boire_de_l_eau_fraiche" || d.HealthSensitive[3] != "recolter_des_champignons" {
		t.Errorf("health sensitive = %v", d.HealthSensitive)
	}
	if len(d.NotRandom) != 3 || d.NotRandom[0] != "poison_leger" || d.NotRandom[1] != "poison_virulent" || d.NotRandom[2] != "venin" {
		t.Errorf("not random = %v", d.NotRandom)
	}
	c, err := Load(writeCfg(t, "disease:\n  severity_weights: [1, 0, 0, 0]\n  medicine_divisor: 30\n  health_sensitive_actions: []\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Disease.SeverityWeights != [4]float64{1, 0, 0, 0} || c.Disease.MedicineDivisor != 30 || len(c.Disease.HealthSensitive) != 0 || c.Disease.HygieneLow != 2 {
		t.Errorf("loaded %+v", c.Disease)
	}
	for _, body := range []string{
		"disease:\n  full_health_factor: -0.1\n",
		"disease:\n  hygiene_mid: -1\n",
		"disease:\n  hygiene_low: -1\n",
		"disease:\n  medicine_divisor: 0\n",
		"disease:\n  severity_weights: [0, 0, 0, 0]\n",
		"disease:\n  severity_weights: [60, -1, 12, 3]\n",
		"disease:\n  water_mastery_per_point: 1.5\n",
		"disease:\n  water_mastery_per_point: -0.01\n",
		"disease:\n  typo: 1\n",
	} {
		if _, err := Load(writeCfg(t, body)); err == nil || !strings.Contains(err.Error(), "disease") && !strings.Contains(err.Error(), "typo") {
			t.Errorf("Load(%q) err = %v", body, err)
		}
	}
}

func TestHuntDefaultsAndLoad(t *testing.T) {
	h := Default().Hunt
	want := HuntConfig{EncounterBase: 1, EncounterPerHunt: 0.004, EncounterMax: 1,
		MoveBase: 0.02, MovePerHunt: 0.001, MoveAttackMinLevel: 11, Rounds: 5, ClothesWearMax: 3}
	if h != want {
		t.Errorf("hunt defaults = %+v", h)
	}
	c, err := Load(writeCfg(t, "hunt:\n  move_attack_min_level: 1\n  encounter_max: 0.5\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Hunt.MoveAttackMinLevel != 1 || c.Hunt.EncounterMax != 0.5 || c.Hunt.Rounds != 5 {
		t.Errorf("loaded %+v", c.Hunt)
	}
	for _, body := range []string{"hunt:\n  encounter_max: 1.5\n", "hunt:\n  rounds: 0\n", "hunt:\n  move_per_hunt: -1\n", "hunt:\n  clothes_wear_max: -1\n"} {
		if _, err := Load(writeCfg(t, body)); err == nil {
			t.Errorf("Load(%q) = nil error", body)
		}
	}
}

func TestTravelAndBooksDefaults(t *testing.T) {
	d := Default()
	want := TravelConfig{KnownIslands: []string{"shaolan", "mokona", "inaho", "karaho", "melanah"}, Fish: 300, Energy: 5}
	if !reflect.DeepEqual(d.Travel, want) {
		t.Errorf("Travel = %+v, want %+v", d.Travel, want)
	}
	c, err := Load(writeCfg(t, "books:\n  find_chance: 0.5\ntravel:\n  namoha_open: true\n  known_islands: [shaolan]\n"))
	if err != nil {
		t.Fatalf("old books.find_chance must still load: %v", err)
	}
	if !c.Travel.NamohaOpen || !reflect.DeepEqual(c.Travel.KnownIslands, []string{"shaolan"}) || c.BookOtherChance != 1 {
		t.Errorf("loaded %+v / %v", c.Travel, c.BookOtherChance)
	}
}

func TestTrapsAndFishingLoad(t *testing.T) {
	d := Default()
	if d.Traps.PlaceEnergy != 5 || d.Traps.CollectMinEnergy != 10 || d.Traps.FirstCollect != FirstCollectNextHour || d.Traps.YieldMax["fosse_a_ours"] != 30 || len(d.Traps.YieldMax) != 9 {
		t.Errorf("traps defaults = %+v", d.Traps)
	}
	if d.Fishing != (FishingConfig{Base: 0, PerPoint: 0.01, Max: 0.9, Quantity: [2]int{1, 10}, SecretPerPoint: 0.02}) {
		t.Errorf("fishing defaults = %+v", d.Fishing)
	}
	c, err := Load(writeCfg(t, "traps:\n  place_energy: 5\n  first_collect: one_hour\n  yield_max:\n    collet: 4\nfishing:\n  max: 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Traps.PlaceEnergy != 5 || c.Traps.FirstCollect != FirstCollectOneHour || c.Traps.YieldMax["collet"] != 4 || c.Traps.YieldMax["collet_tranchant"] != 6 || c.Fishing.Max != 1 {
		t.Errorf("loaded %+v / %+v", c.Traps, c.Fishing)
	}
	for _, body := range []string{"traps:\n  first_collect: soon\n", "traps:\n  place_energy: 101\n", "traps:\n  yield_max:\n    collet: 0\n",
		"fishing:\n  base: 2\n", "fishing:\n  quantity: [5, 1]\n", "fishing:\n  quantity: [0, 3]\n", "traps:\n  bonus_per_point: -1\n"} {
		if _, err := Load(writeCfg(t, body)); err == nil {
			t.Errorf("Load(%q) = nil error", body)
		}
	}
}

func TestLoadEnergyMode(t *testing.T) {
	dir := t.TempDir()
	write := func(body string) string {
		p := filepath.Join(dir, "c.yaml")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	c, err := Load(write("energy:\n  mode: continuous\n  regen: 15\n  every: 1h\n"))
	if err != nil || c.EnergyMode != EnergyContinuous || c.EnergyRegen != 15 || c.EnergyRegenEvery != time.Hour {
		t.Errorf("continuous: %v %+v", err, c)
	}
	if _, err := Load(write("energy:\n  mode: sometimes\n")); err == nil || !strings.Contains(err.Error(), "energy.mode") {
		t.Errorf("bad mode accepted: %v", err)
	}
	if Default().EnergyMode != EnergyHourly {
		t.Error("default mode must be hourly")
	}
}

func TestLoadEnergyTick(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(p, []byte("energy:\n  tick: 2h\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(p)
	if err != nil || c.EnergyTick != 2*time.Hour || Default().EnergyTick != time.Hour {
		t.Errorf("%v %v", err, c.EnergyTick)
	}
	if err := os.WriteFile(p, []byte("energy:\n  tick: 0s\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "energy.tick") {
		t.Errorf("zero tick accepted: %v", err)
	}
}
