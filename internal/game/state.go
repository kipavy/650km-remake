// Package game implements the player state and the rules engine.
package game

import (
	"slices"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

type Pos struct {
	Island string
	Row    int
	Col    int
}

type State struct {
	Vitals           map[content.Vital]int
	Pos              Pos
	Start            Pos
	Camp             *Pos
	Inventory        map[string]int
	Equipped         map[string]string
	Level            int
	AptitudePoints   int
	Aptitudes        map[string]int
	ComaUntil        time.Time
	InComa           bool
	NapDay           string // YYYY-MM-DD, cfg.Location
	LastHour         time.Time
	LastEnergy       time.Time
	LastDay          string // YYYY-MM-DD, cfg.Location
	Log              []string
	LogSeen          int                 `json:",omitempty"` // Log lines already shown
	Created          time.Time           `json:",omitzero"`
	Visited          map[string][]string `json:",omitempty"` // island id -> discovered cell labels
	DailyDone        map[string]string   `json:",omitempty"` // once-per-day action id -> YYYY-MM-DD, cfg.Location
	Buffs            []Buff              `json:",omitempty"` // active temporary gather bonuses
	Disease          *ActiveDisease      `json:",omitempty"` // current disease, nil when healthy
	AP               int                 `json:",omitempty"` // adventure points
	Kills            map[string]int      `json:",omitempty"` // animal id -> animals killed
	Wear             map[string]int      `json:",omitempty"` // item id -> durability left of its worn exemplar (other units are fresh)
	Seed             int64               `json:",omitempty"` // per-player draw of the book cells (NewState: creation time and start cell)
	BookCells        map[string]string   `json:",omitempty"` // book id -> fixed cell label on the start island
	Islands          []string            `json:",omitempty"` // discovered island ids, sorted
	Objectives       []content.Objective `json:",omitempty"` // generated objectives of ObjectivesLevel (levels beyond the data)
	ObjectivesLevel  int                 `json:",omitempty"`
	ObjectivesRules  int                 `json:",omitempty"` // objectivesRules they were drawn with
	ObjectivesIsland string              `json:",omitempty"` // island the generated objectives were drawn for
	Traps            []Trap              `json:",omitempty"` // placed traps
	ShopPoints       int                 `json:",omitempty"` // fictitious shop currency
	ShopDay          string              `json:",omitempty"` // date (cfg.Location) the daily allowance was last paid up to; empty on old saves
	// The living world (plan 4); the scratch tickets use DailyDone (ticketKey).
	Ruin      *RuinRun                 `json:",omitempty"` // game in the ruins, nil outside (4b)
	Quests    map[string]QuestProgress `json:",omitempty"` // quest id -> progress (4b)
	Devotion  map[string]int           `json:",omitempty"` // Ancient id -> devotion points, never negative (4c)
	Offering  *Offering                `json:",omitempty"` // offering in progress, at most one (4c)
	NowelFrom *Pos                     `json:",omitempty"` // cell the player flew to Nowel from, nil off Nowel (4c)
	Presence  *Presence                `json:",omitempty"` // la montagne de la fidélité (presence.html), nil before the first climb

	// Friends is the number of friends, FriendsAll whether every other survivor is one: they live in the store, the web
	// layer sets them before the objectives are read or a level is passed.
	Friends    int               `json:"-"`
	FriendsAll bool              `json:"-"`
	Referral   *Referral         `json:",omitempty"` // rewards of parrainage.html (referral.go)
	HakaTaken  map[string]string `json:",omitempty"` // rare pieces of Haka already taken: offer id -> World.HakaWeek
	NewsSeen   int               `json:",omitempty"` // id of the last news read (accueil.html)

	WeatherDay   string               `json:",omitempty"` // game day whose weather is applied (weather.go)
	Rabbit       *RabbitHunt          `json:",omitempty"` // le tir aux lapins (rabbit.go), replaced and never changed in place
	Due          []ContestScore       `json:",omitempty"` // finished contests whose lot is not paid yet (contest.go)
	Race         *RaceRun             `json:",omitempty"` // le trophée 650km (regatta.go), replaced and never changed in place
	Temple       *TempleState         `json:",omitempty"` // the Temple des devs (temple.go), replaced and never changed in place
	Hina         *HinaRun             `json:",omitempty"` // le mariage d'Hina (hina.go), replaced and never changed in place
	CampSolidity map[string]int       `json:",omitempty"` // solidity of the elements built with aptitudes (solidity.go)
	CartLoaded   bool                 `json:",omitempty"` // the camp is on the cart (rare.go)
	CloverLevel  int                  `json:",omitempty"` // level whose objectives a trèfle reduced
	Tools        map[string]time.Time `json:",omitempty"` // end of the tools in use

	FireUntil time.Time `json:",omitzero"` // end of the camp fire (fire.go)

	PausedUntil time.Time `json:",omitzero"` // pause (options.html): the earliest exit; zero when the player is not in pause
	PausedAt    time.Time `json:",omitzero"` // start of the pause: Unpause shifts the timers by its real length
}

// Buff is a temporary gathering bonus from a used item, active until Until.
type Buff struct {
	Item   string
	Gather map[string]float64
	Until  time.Time
	// The other timed effects of content.ItemUse; never changed in place (the copies of a state share them).
	Boost       map[string]int        `json:",omitempty"`
	VitalAction map[content.Vital]int `json:",omitempty"`
	Night       map[content.Vital]int `json:",omitempty"`
	MoveEnergy  int                   `json:",omitempty"`
	Hourly      map[content.Vital]int `json:",omitempty"`
	GatherAll   float64               `json:",omitempty"`
}

// Aptitude is the player's points in id, with those lent by the active artefacts.
func Aptitude(s *State, id string) int {
	n := s.Aptitudes[id]
	for _, b := range s.Buffs {
		n += b.Boost[id]
	}
	return n
}

var allVitals = []content.Vital{content.Faim, content.Soif, content.Hygiene, content.Sante, content.Energie}

// NewState returns a fresh player at start; clocks are set to now so nothing applies retroactively.
func NewState(c *content.Content, cfg config.Config, start Pos, now time.Time) State {
	vitals := make(map[content.Vital]int, len(allVitals))
	for _, v := range allVitals {
		vitals[v] = 100
	}
	s := State{
		Vitals:     vitals,
		Pos:        start,
		Start:      start,
		Inventory:  map[string]int{},
		Equipped:   map[string]string{},
		Level:      1,
		Aptitudes:  map[string]int{},
		LastHour:   hourFloor(now),
		LastEnergy: newLastEnergy(cfg, now),
		LastDay:    dayIn(now, location(cfg)),
		WeatherDay: gameDay(cfg, now),
		ShopDay:    dayIn(now, location(cfg)), // no allowance on day 0
		Created:    now.UTC(),
	}
	visit(&s, start)
	discoverIsland(&s, start.Island)
	s.Seed = playerSeed(&s)
	assignBookCells(&s, c)
	giveAddon(&s, c)
	return s
}

// visit records p as a discovered cell.
func visit(s *State, p Pos) {
	if p.Island == "" || IsVisited(s, p) {
		return
	}
	if s.Visited == nil {
		s.Visited = map[string][]string{}
	}
	s.Visited[p.Island] = append(s.Visited[p.Island], content.CellLabel(p.Row, p.Col))
}

// IsVisited reports whether the player has discovered p.
func IsVisited(s *State, p Pos) bool {
	return slices.Contains(s.Visited[p.Island], content.CellLabel(p.Row, p.Col))
}

// newLastEnergy is the energy clock of a new state: the creation instant in the hourly mode (its steps follow the
// local time, so a UTC truncation could count a step that was not crossed), the step boundary in the continuous mode.
func newLastEnergy(cfg config.Config, now time.Time) time.Time {
	if cfg.EnergyMode == config.EnergyContinuous {
		return now.UTC().Truncate(energyStep(cfg))
	}
	return now.UTC()
}
