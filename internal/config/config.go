// Package config holds the tunable rule and server settings.
package config

import (
	"time"
	_ "time/tzdata"

	"km650/internal/content"
)

type Config struct {
	TimeMultiplier        float64
	EnergyMode            string        // EnergyHourly (retro, default) or EnergyContinuous (V2 2009)
	EnergyTick            time.Duration // hourly mode: length of a step, aligned on multiples of it from local midnight
	EnergyRegen           int           // points per full hour (hourly) or per EnergyRegenEvery (continuous)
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
	BookOtherChance       float64
	CraftEnergy           int
	StartTea              int
	ComaWakeVitals        int
	ComaWakeEnergy        int // least energy at wake-up; the energy of before the coma and its recovery are kept
	Disease               DiseaseConfig
	Hunt                  HuntConfig
	Travel                TravelConfig
	Traps                 TrapsConfig
	Fishing               FishingConfig
	MoveFinds             MoveFindsConfig
	Shop                  ShopConfig
	World                 WorldConfig
	Location              *time.Location
	Listen                string
	DB                    string
	Assets                string
	Data                  string
	AdminLogin            string
	AdminPassword         string
	SecureCookies         bool
	Ops                   OpsConfig
}

// Energy regeneration modes. The retro gives +30 % at once on every full hour (Paris time), observed in play on
// 2026-11-28 (docs/research/2026-11-28-capture-ecarts.md); V2 (2009) regained 15 % per hour continuously.
const (
	EnergyHourly     = "hourly"
	EnergyContinuous = "continuous"
)

func Default() Config {
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		panic(err) // tzdata is embedded, so this cannot happen
	}
	return Config{
		TimeMultiplier:        1,
		EnergyMode:            EnergyHourly,
		EnergyTick:            time.Hour,
		EnergyRegen:           30,
		EnergyRegenEvery:      time.Hour,
		Decay:                 map[content.Vital]int{content.Faim: 1, content.Soif: 1, content.Hygiene: 2},
		ComaDuration:          time.Hour,
		GatherBase:            [2]int{1, 10},
		GatherSmall:           [2]int{1, 5},
		GatherScoutPerPoint:   0.02,
		GatherMasteryPerPoint: 0.02,
		GatherHighPerPoint:    0.0667,
		GatherBonusCap:        1.40,
		GatherHigh:            [2]int{1, 20},
		BookOtherChance:       1,
		CraftEnergy:           0,
		StartTea:              50,
		ComaWakeVitals:        20,
		ComaWakeEnergy:        30,
		Disease:               DefaultDisease(),
		Hunt:                  DefaultHunt(),
		Travel:                DefaultTravel(),
		Traps:                 DefaultTraps(),
		Fishing:               DefaultFishing(),
		MoveFinds:             DefaultMoveFinds(),
		Shop:                  DefaultShop(),
		World:                 DefaultWorld(),
		Location:              loc,
		Listen:                ":8650",
		DB:                    "650km.db",
		Assets:                "assets",
		Data:                  "data",
		Ops:                   DefaultOps(),
	}
}

// DiseaseConfig holds the guessed disease probabilities (research §4).
type DiseaseConfig struct {
	// HealthSensitive lists the actions whose risk is multiplied by FullHealthFactor at full health.
	HealthSensitive  []string
	FullHealthFactor float64
	// HygieneMid applies when hygiene is in 25..49, HygieneLow below 25.
	HygieneMid float64
	HygieneLow float64
	// The risk is multiplied by 1 - médecine / MedicineDivisor.
	MedicineDivisor float64
	// SeverityWeights are the draw weights of severities 1..4.
	SeverityWeights [4]float64
	// WaterMasteryPerPoint shortens a new disease by this fraction per point of maîtrise de l'eau.
	WaterMasteryPerPoint float64
	// NotRandom lists diseases a risky action never draws (poisons come from specific sources).
	NotRandom []string
}

func DefaultDisease() DiseaseConfig {
	return DiseaseConfig{
		HealthSensitive:      []string{"boire_de_l_eau_fraiche", "boire_de_l_eau_de_source", "se_baigner_en_eau_vive", "recolter_des_champignons"},
		FullHealthFactor:     0,
		HygieneMid:           1.5,
		HygieneLow:           2,
		MedicineDivisor:      60,
		SeverityWeights:      [4]float64{60, 25, 12, 3},
		WaterMasteryPerPoint: 0.01,
		NotRandom:            []string{"poison_leger", "poison_virulent", "venin"},
	}
}

// HuntConfig holds the hunting and combat settings (research §2); probabilities are guesses.
type HuntConfig struct {
	// « Chasser » meets an animal with min(EncounterMax, EncounterBase + Chasse × EncounterPerHunt).
	EncounterBase    float64
	EncounterPerHunt float64
	EncounterMax     float64
	// A move from MoveAttackMinLevel on meets an animal with MoveBase + Chasse × MovePerHunt.
	MoveBase           float64
	MovePerHunt        float64
	MoveAttackMinLevel int
	// Rounds is the maximum number of combat rounds (forum:10888).
	Rounds int
	// ClothesWearMax: each worn piece loses randint(0, ClothesWearMax) per animal hit (wiki:Chasse).
	ClothesWearMax int
}

func DefaultHunt() HuntConfig {
	return HuntConfig{
		EncounterBase:      1, // retro: 14 rencontres sur 14 « Chasser » à Chasse 0 (2026-11-29)
		EncounterPerHunt:   0.004,
		EncounterMax:       1,
		MoveBase:           0.02,
		MovePerHunt:        0.001,
		MoveAttackMinLevel: 11,
		Rounds:             5,
		ClothesWearMax:     3,
	}
}

// TravelConfig holds the dolphin travel between islands (research §8).
type TravelConfig struct {
	// KnownIslands can be reached by dolphin even before being visited.
	KnownIslands []string
	// NamohaOpen unlocks Namoha (normally after the quest « Mon rêve était trop beau »).
	NamohaOpen bool
	// Fish is the poissons paid per trip: 300 on the retro (« Voyager vers Inaho (-300 poissons) », joueur autonome,
	// 2026-12-01 ; forum:46409 said 150 in 2008); Energy is a guess.
	Fish   int
	Energy int
}

func DefaultTravel() TravelConfig {
	return TravelConfig{
		KnownIslands: []string{"shaolan", "mokona", "inaho", "karaho", "melanah"},
		Fish:         300,
		Energy:       5,
	}
}

// First collect of a trap: the next full hour after placing it (guess), or one hour after.
const (
	FirstCollectNextHour = "next_hour"
	FirstCollectOneHour  = "one_hour"
)

// TrapsConfig holds the traps (research §3); yields are guesses.
type TrapsConfig struct {
	// PlaceEnergy: 5 per the Grimoire (forum:41550, forum:18034), 0 per wiki:Actions.
	PlaceEnergy int
	// CollectMinEnergy: collecting is free but needs this much energy (forum:654).
	CollectMinEnergy int
	FirstCollect     string
	// YieldMax is k per trap item: a collect gives round(randint(1, k) x (1 + BonusPerPoint x aptitude)).
	YieldMax      map[string]int
	BonusPerPoint float64
}

func DefaultTraps() TrapsConfig {
	return TrapsConfig{
		PlaceEnergy:      5,
		CollectMinEnergy: 10,
		FirstCollect:     FirstCollectNextHour,
		YieldMax: map[string]int{
			"collet": 3, "collet_tranchant": 6, "piege_a_loup": 10, "piege_a_loup_acere": 15, "fosse_a_ours": 30,
			"petit_filet_de_peche": 10, "grand_filet_de_peche": 30, "panier_de_crabes": 20, "panier_a_huitres": 40,
		},
		BonusPerPoint: 0.02,
	}
}

// FishingConfig holds rod fishing (research §3, guesses): success
// min(Max, Base + PerPoint x (pêche + tool fish bonus)), amount
// round(randint(Quantity) x (1 + SecretPerPoint x secret du pêcheur)).
type FishingConfig struct {
	Base, PerPoint, Max float64
	Quantity            [2]int
	SecretPerPoint      float64
}

func DefaultFishing() FishingConfig {
	return FishingConfig{Base: 0, PerPoint: 0.01, Max: 0.9, Quantity: [2]int{1, 10}, SecretPerPoint: 0.02}
}

// MoveFindsConfig holds the common artefacts found while moving: each move finds one with Chance, drawn by the Items
// weights (« Vous récupérez 1 barre de céréales », retro 2026-11-29 and 2026-12-01; « Vous récupérez 1 sachet de thé »,
// retro 2026-12-10; forum:26949, forum:45440). The sachet weight is a guess.
//
// ObjectiveChance is the chance, on a move, to find an item of Items that the current level asks to own and that the
// player still lacks: the retro player found no lingette parfumée in 433 moves before Niveau 9, then one after 100
// moves while it was the level objective (2026-12-01). The value is a guess from that single find.
type MoveFindsConfig struct {
	Chance          float64
	ObjectiveChance float64
	Items           map[string]float64
	// SearchChance is the chance of « Rechercher un objet civilisé »; PerPoint is added to it and to Chance for each point
	// of Recherche; Rarities weigh the findable artefacts (content.Item.Rarity).
	SearchChance float64
	PerPoint     float64
	Rarities     map[string]float64
}

func DefaultMoveFinds() MoveFindsConfig {
	return MoveFindsConfig{Chance: 0.007, ObjectiveChance: 0.01, Items: map[string]float64{"lingette_parfumee": 2, "bouteille_de_the_glace": 1, "barre_de_cereales": 1, "sachet_de_the": 1},
		SearchChance: 0.02, PerPoint: 0.01, Rarities: map[string]float64{"commun": 2, "peu_commun": 1, "rare": 0.4, "precieux": 0.1}}
}

// ShopConfig holds the fictitious shop currency (research §5, guesses): Daily points are paid for
// each Paris date, topping the balance up to Cap; an admin grant is bounded by GrantMax and may
// exceed Cap.
type ShopConfig struct {
	Daily, Cap, GrantMax int
}

func DefaultShop() ShopConfig { return ShopConfig{Daily: 50, Cap: 500, GrantMax: 10000} }
