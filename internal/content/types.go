// Package content defines the game-content model loaded from YAML under data/.
package content

import (
	"fmt"
	"strings"
)

type Vital string

const (
	Faim    Vital = "faim"
	Soif    Vital = "soif"
	Hygiene Vital = "hygiene"
	Sante   Vital = "sante"
	Energie Vital = "energie"
)

type Resource struct {
	ID    string `yaml:"id"`
	Name  string `yaml:"name"`
	Image string `yaml:"image"`
	// Category is the retro inventory category: base, chimique, minerale or vegetale (the wiki page it comes from).
	Category    string        `yaml:"category"`
	Consumable  bool          `yaml:"consumable"`
	SpoilPerDay int           `yaml:"spoil_per_day"`
	Eat         map[Vital]int `yaml:"eat"`
	// Found lists the terrains where the plant or the mineral is found (wiki, « Location »), with the livre de minéralogie
	// Book when it needs one.
	Found  []string `yaml:"found,omitempty"`
	Book   string   `yaml:"book,omitempty"`
	Source string   `yaml:"source"`
}

type Terrain struct {
	ID          string   `yaml:"id"`
	Name        string   `yaml:"name"`
	Color       string   `yaml:"color"`
	Banner      string   `yaml:"banner"`
	Image       string   `yaml:"image,omitempty"` // tile icon
	Marine      bool     `yaml:"marine"`
	CampAllowed bool     `yaml:"camp_allowed"`
	Actions     []string `yaml:"actions"`
	Animals     []string `yaml:"animals"`
	Source      string   `yaml:"source"`
}

type Island struct {
	ID       string            `yaml:"id"`
	Name     string            `yaml:"name"`
	Start    bool              `yaml:"start"`
	Grid     [9][9]string      `yaml:"grid"`
	Special  map[string]string `yaml:"special"`
	MapImage string            `yaml:"map_image,omitempty"`
	MapGrid  MapGrid           `yaml:"map_grid,omitempty"`
	// Names are the per-cell display names that replace the terrain name (the ruins of Shaolan show « Marae huna »).
	Names map[string]CellName `yaml:"names,omitempty"`
	// Water lists the cells that cannot be walked on without a barque although their terrain is land (Shaolan D4).
	Water []string `yaml:"water,omitempty"`
	// Under is the terrain a cell shows to a player who does not see its place: the statue of an Ancient is seen only
	// with the Journal des Anciens (game.SeesStatue); the retro shows « Jungle (C-2) » on Shaolan without it.
	Under  map[string]CellUnder `yaml:"under,omitempty"`
	Source string               `yaml:"source"`
}

// CellUnder is the terrain under a place of a cell and its provenance (retro or guess).
type CellUnder struct {
	Terrain string `yaml:"terrain"`
	Source  string `yaml:"source"`
}

// CellName is the display name of one cell and its provenance (retro, wiki, forum or guess).
type CellName struct {
	Name   string `yaml:"name"`
	Source string `yaml:"source"`
}

// MapGrid locates the 9x9 grid on an island map image, in image pixels.
type MapGrid struct {
	X      float64 `yaml:"x"`
	Y      float64 `yaml:"y"`
	Cell   float64 `yaml:"cell"`
	Width  int     `yaml:"width"`
	Height int     `yaml:"height"`
}

type Action struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
	// RetroID is the numeric id of the action on the retro game (a#<id> of jouer.html, action.html?id=<id>).
	// RetroIDSource is "retro" when a capture shows it and "guess" for the stable ids we gave (>= 1000).
	// The moves use their own ids, MoveRetroIDs.
	RetroID       int    `yaml:"retro_id"`
	RetroIDSource string `yaml:"retro_id_source"`
	Image         string `yaml:"image"`
	Kind          string `yaml:"kind"`
	Energy        int    `yaml:"energy"`
	Yields        string `yaml:"yields"`
	Quantity      string `yaml:"quantity"` // "", normal, high or small
	Requires      string `yaml:"requires"`
	CampOnly      bool   `yaml:"camp_only"`
	Vital         Vital  `yaml:"vital"`
	Min           int    `yaml:"min"`
	Max           int    `yaml:"max"`
	// Disease is the base probability of catching a disease (0..1).
	Disease    float64 `yaml:"disease,omitempty"`
	OncePerDay bool    `yaml:"once_per_day,omitempty"`
	// GainPerLevel is the vital gain per level of the camp equipment used.
	GainPerLevel int `yaml:"gain_per_level,omitempty"`
	// Message is the text of a "search" action that finds nothing.
	Message string `yaml:"message,omitempty"`
	// Finds are the resources a "search" may find where Resource.Found and Book allow it, Tool the item it needs for that
	// (without it the action is listed all the same and finds nothing, as on the retro: pioche de mineur, tamis).
	Finds []string `yaml:"finds,omitempty"`
	Tool  string   `yaml:"tool,omitempty"`
	// Fail is the chance (0..1) that a "gather" action finds nothing: the player spends the energy, loses FailHealth %
	// of health and reads FailMessage (« Attraper des poissons » on the retro).
	Fail        float64 `yaml:"fail,omitempty"`
	FailMessage string  `yaml:"fail_message,omitempty"`
	FailHealth  int     `yaml:"fail_health,omitempty"`
	// Costs are the resources or items a "make" action consumes; Gives is the item it makes, one unit (Allumer une
	// torche). The action is listed only when the player owns the costs.
	Costs map[string]int `yaml:"costs,omitempty"`
	Gives string         `yaml:"gives,omitempty"`
	// Items lists the accepted items, any one of them (traps for trap_place and
	// trap_collect, fishing tools for fish).
	Items  []string `yaml:"items,omitempty"`
	Source string   `yaml:"source"`
}

// MoveRetroIDs are the retro ids of the 8 move arrows (a#d36..a#d43 of jouer.html, [J]jouer.html:603-613), by direction.
var MoveRetroIDs = map[string]int{"no": 36, "n": 37, "ne": 38, "e": 39, "o": 40, "so": 41, "s": 42, "se": 43}

// The built-in actions (coma exit, move, the trip back to Shaolan) are not in the data files; their guessed retro ids
// come from this range. The other dolphin trips have their retro ids (game.dolphinTrips).
const BuiltinRetroIDMin, BuiltinRetroIDMax = 1990, 1999

type Item struct {
	ID       string `yaml:"id"`
	Name     string `yaml:"name"`
	Image    string `yaml:"image"`
	Category string `yaml:"category"`
	// Subcategory is the sub-menu of the retro inventory page of the category (artefacts, bidouilles, equipment):
	// the wiki page the item comes from, "" for the categories without sub-menu.
	Subcategory string `yaml:"subcategory,omitempty"`
	// RetroID is the numeric object id of a usable item (utiliser.html?id=<RetroID>); RetroIDSource is "retro" when a
	// capture shows it (13 sachet de thé, 18 tube d'aspirine) and "guess" for the ids >= 3000 we gave.
	RetroID       int    `yaml:"retro_id,omitempty"`
	RetroIDSource string `yaml:"retro_id_source,omitempty"`
	Slot          string `yaml:"slot"`
	Durability    int    `yaml:"durability"`
	BookLevel     int    `yaml:"book_level"`
	Attack        int    `yaml:"attack,omitempty"`
	Defense       int    `yaml:"defense,omitempty"`
	Hunt          int    `yaml:"hunt,omitempty"`
	Fish          int    `yaml:"fish,omitempty"`
	TwoHanded     bool   `yaml:"two_handed,omitempty"`
	// Ammo lists the resources or items the weapon can consume each round,
	// in wiki order (= order of preference).
	Ammo []string `yaml:"ammo,omitempty"`
	// WeaponType is hast, distance or corps_a_corps (weapons only).
	WeaponType string `yaml:"weapon_type,omitempty"`
	// Level is the camp equipment level (1..7); Grants is the camp action it provides.
	Level  int      `yaml:"level,omitempty"`
	Grants string   `yaml:"grants,omitempty"`
	Use    *ItemUse `yaml:"use,omitempty"`
	// Description is the text of the official help (artefacts); Rarity makes the item findable (Commun…Precieux).
	Description string `yaml:"description,omitempty"`
	Rarity      string `yaml:"rarity,omitempty"`
	// TrapUses is the number of collections of a placed trap.
	TrapUses int    `yaml:"trap_uses,omitempty"`
	Source   string `yaml:"source"`
	// BuildID is the id of a camp element in GET /jeu/fabriquer_campement.html?id=<BuildID> (the construction link of
	// campement.html); BuildIDSource is "retro" (73 abri de fortune, 75 récupérateur d'eau, 405 hamac: captures) or "guess"
	// (>= BuildIDGuessMin). Only the camp elements that can be built have one.
	BuildID       int    `yaml:"build_id,omitempty"`
	BuildIDSource string `yaml:"build_id_source,omitempty"`
	// Camp evolution chains (campement.html « Evoluer »): EvolvesTo is the element this one evolves into, EvolvesFrom the
	// one it evolves from; EvolvesSource is "retro" when a capture shows the link (abri de fortune → abri en bois) and
	// "wiki" otherwise (Équipement du campement: successive levels of the same family).
	EvolvesTo     string `yaml:"evolves_to,omitempty"`
	EvolvesFrom   string `yaml:"evolves_from,omitempty"`
	EvolvesSource string `yaml:"evolves_source,omitempty"`
	// CampBase marks the « Équipement de base » of the camp (the seven chains abri, barrière, muret, digue, douche,
	// récupérateur d'eau, toit), whose levels condition the others.
	CampBase bool `yaml:"camp_base,omitempty"`
	// Security is the « Sécurité : +N » of a camp element (wiki).
	Security int `yaml:"security,omitempty"`
	// Resistance is the « Résistance aux maladies : +N% » of a camp element (wiki); Firepit marks the protège feu, which the
	// camp fire needs.
	Resistance int  `yaml:"resistance,omitempty"`
	Firepit    bool `yaml:"firepit,omitempty"`
	// ToolDays is the life of a tool from its first use (hache de bûcheron, pioche de mineur: 10 days, wiki).
	ToolDays int `yaml:"tool_days,omitempty"`
	// RequiresBaseLevel: every other base chain must be owned at this level at least (wiki: « tous les autres équipements
	// de base sont au Niveau N »); RequiresAptitudes are the aptitude points needed (wiki, « Construction : 15 »).
	RequiresBaseLevel int            `yaml:"requires_base_level,omitempty"`
	RequiresAptitudes map[string]int `yaml:"requires_aptitudes,omitempty"`
}

// BuildIDGuessMin is the first guessed construction id.
const BuildIDGuessMin = 6000

// ItemUse is the effect of using (consuming) one unit of an item.
type ItemUse struct {
	Vital map[Vital]int `yaml:"vital,omitempty"`
	// Cures lists disease ids; with ReduceDiseaseHours 0 the disease is cured outright.
	Cures              []string `yaml:"cures,omitempty"`
	ReduceDiseaseHours int      `yaml:"reduce_disease_hours,omitempty"`
	LeaveComa          bool     `yaml:"leave_coma,omitempty"`
	// MaxEnergy, when > 0, makes the item usable only while the energy is at most that (guarana: 50, retro).
	MaxEnergy int `yaml:"max_energy,omitempty"`
	// Gather maps resource ids to a gathering bonus (0.1 = +10 %) lasting DurationHours.
	Gather        map[string]float64 `yaml:"gather,omitempty"`
	DurationHours int                `yaml:"duration_hours,omitempty"`
	// Aptitude maps aptitude ids to the points one unit adds for good (idols of the Ancients: +1).
	Aptitude map[string]int `yaml:"aptitude,omitempty"`
	// Boost maps aptitude ids to points lent for DurationHours (« Chasse : +30 points pendant 3 jours »).
	Boost map[string]int `yaml:"boost,omitempty"`
	// VitalAction maps a vital to the points added to each drink or wash action for DurationHours; Night maps a vital to
	// the points gained at each change of day meanwhile.
	VitalAction map[Vital]int `yaml:"vital_action,omitempty"`
	Night       map[Vital]int `yaml:"night,omitempty"`
	// Give is what one unit contains (boxes, « A usage unique. Bois : +500 »).
	Give map[string]int `yaml:"give,omitempty"`
	// RepairClothes gives solidity to the clothes worn, up to their base; RepairWeapon to the weapon held, even beyond.
	RepairClothes int `yaml:"repair_clothes,omitempty"`
	RepairWeapon  int `yaml:"repair_weapon,omitempty"`
	// FireHours is the time the item adds to the camp fire, without bois (torche: 5).
	FireHours int `yaml:"fire_hours,omitempty"`
	// The season gifts: Hourly is added each hour for DurationHours, GatherAll is a bonus on every gathering (3 = +300 %),
	// Action an action offered everywhere meanwhile; GiveOne is a choice of lots, one per unit.
	Hourly    map[Vital]int  `yaml:"hourly,omitempty"`
	GatherAll float64        `yaml:"gather_all,omitempty"`
	Action    string         `yaml:"action,omitempty"`
	GiveOne   map[string]int `yaml:"give_one,omitempty"`
	// GiveOneAP is one more lot of GiveOne: adventure points (la surprise du Haka menu).
	GiveOneAP int `yaml:"give_one_ap,omitempty"`
	// MoveEnergy is the energy of a move for DurationHours (compteur kilométrique portatif: 1); Clover takes 15 % off the
	// resources asked by the current level.
	MoveEnergy int  `yaml:"move_energy,omitempty"`
	Clover     bool `yaml:"clover,omitempty"`
}

// Timed reports an effect that lasts: the retro says « équiper » for these artefacts, « utiliser » for the others.
func (u *ItemUse) Timed() bool {
	return u.DurationHours > 0 && (len(u.Gather)+len(u.Boost)+len(u.VitalAction)+len(u.Night)+len(u.Hourly)+u.MoveEnergy > 0 || u.GatherAll > 0 || u.Action != "")
}

// Rarities of the artefacts found while walking or searching a crash site (official help, forum:45440).
const (
	Commun    = "commun"
	PeuCommun = "peu_commun"
	Rare      = "rare"
	Precieux  = "precieux"
)

type Animal struct {
	ID        string         `yaml:"id"`
	Name      string         `yaml:"name"`
	Image     string         `yaml:"image"`
	Level     int            `yaml:"level"`
	AttackMin int            `yaml:"attack_min"`
	AttackMax int            `yaml:"attack_max"`
	LifeMin   int            `yaml:"life_min"`
	LifeMax   int            `yaml:"life_max"`
	Loot      map[string]int `yaml:"loot"`
	AP        int            `yaml:"ap"` // adventure points
	Marine    bool           `yaml:"marine"`
	// Bait is the item that draws the animal, on the terrains BaitPlaces (« Appâter »).
	Bait       string   `yaml:"bait,omitempty"`
	BaitPlaces []string `yaml:"bait_places,omitempty"`
	Source     string   `yaml:"source"`
}

type Disease struct {
	ID            string            `yaml:"id"`
	Name          string            `yaml:"name"`
	Severity      int               `yaml:"severity"` // 1..4
	PerHour       map[Vital]float64 `yaml:"per_hour"`
	DurationHours int               `yaml:"duration_hours"`
	Remedies      []string          `yaml:"remedies"` // item ids
	Source        string            `yaml:"source"`
}

type Recipe struct {
	Item  string         `yaml:"item"`
	Book  string         `yaml:"book"`
	Needs map[string]int `yaml:"needs"`
	Count int            `yaml:"count"`
	// Instead is an item that opens the recipe without the book (cube philosophal).
	Instead string `yaml:"instead,omitempty"`
	// RetroID is the hidden fabricable= of fabriquer_objet.html (284 for the treasure map, read in the capture);
	// RetroIDSource is "retro" for it and "guess" for the ids >= 5000 we gave.
	RetroID       int    `yaml:"retro_id,omitempty"`
	RetroIDSource string `yaml:"retro_id_source,omitempty"`
	// Quest opens the recipe once that quest is finished, UntilQuest closes it then; MaxOwned, when > 0, refuses a craft that
	// would leave more units than that (« Tu ne peux en porter qu'une à la fois »).
	Quest      string `yaml:"quest,omitempty"`
	UntilQuest string `yaml:"until_quest,omitempty"`
	MaxOwned   int    `yaml:"max_owned,omitempty"`
	// Plan is an object to own for the recipe to be offered, kept (the plans of the raft).
	Plan string `yaml:"plan,omitempty"`
	// Camp is a camp element to have for the recipe to be offered (the alcool needs its still).
	Camp   string `yaml:"camp,omitempty"`
	Source string `yaml:"source"`
}

type Objective struct {
	Kind   string `yaml:"kind"`
	Target string `yaml:"target"`
	Count  int    `yaml:"count"`
}

type Level struct {
	N          int         `yaml:"n"`
	Objectives []Objective `yaml:"objectives"`
	Source     string      `yaml:"source"`
}

type Aptitude struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
	Max  int    `yaml:"max"`
	// Description is the line under the name on aptitudes.html (the retro's, « Chaque point de cette compétence … »).
	Description string `yaml:"description,omitempty"`
	// Requires maps every prerequisite aptitude to the points needed in it.
	Requires map[string]int `yaml:"requires,omitempty"`
	// Ancient marks the aptitudes of the Ancients (Réveil des Anciens): no point can be spent on them, only an idol
	// raises them, and aptitudes.html lists them once the player has some.
	Ancient bool   `yaml:"ancient,omitempty"`
	Source  string `yaml:"source"`
}

type Content struct {
	Resources map[string]Resource
	Terrains  map[string]Terrain
	Islands   map[string]Island
	Actions   map[string]Action
	Items     map[string]Item
	Recipes   []Recipe
	Levels    []Level
	Aptitudes map[string]Aptitude
	Animals   map[string]Animal
	Diseases  map[string]Disease
	Shop      []ShopEntry
	// The living world (plan 4): optional files, each type in the file of the sub-plan that owns it.
	Events   Events
	Haka     Haka
	Ruins    Ruins
	Quests   Quests
	Tickets  Tickets
	Nowel    Nowel
	Ancients Ancients
	Brothers Brothers
	Presence Presence // la montagne de la fidélité (presence.html)
	Updates  Updates  // official updates of the retro (updates.go)
	News     []News   // news of the remake, latest first (updates.go)
}

// CellLabel returns the label of a grid cell, e.g. (3,3) -> "D4".
func CellLabel(row, col int) string {
	return fmt.Sprintf("%c%d", 'A'+row, col+1)
}

// ParseCell parses a label such as "D4" into zero-based row and column.
func ParseCell(label string) (row, col int, err error) {
	label = strings.TrimSpace(label)
	if len(label) != 2 || label[0] < 'A' || label[0] > 'I' || label[1] < '1' || label[1] > '9' {
		return 0, 0, fmt.Errorf("invalid cell label %q", label)
	}
	return int(label[0] - 'A'), int(label[1] - '1'), nil
}

// ShopEntry is one line of the shop, bought with the fictitious currency.
type ShopEntry struct {
	ID      string         `yaml:"id"`
	Name    string         `yaml:"name"`
	Section string         `yaml:"section"`
	Price   int            `yaml:"price"`
	Items   map[string]int `yaml:"items"` // item or resource id -> quantity per purchase
	Retired bool           `yaml:"retired,omitempty"`
	// From and Until (« 02-08 », month and day, both included) limit the sale to a season of each year.
	From   string `yaml:"from,omitempty"`
	Until  string `yaml:"until,omitempty"`
	Source string `yaml:"source"`
	Note   string `yaml:"note,omitempty"`
}
