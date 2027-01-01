package game

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// World is the living world at an instant (plan 4). It has no state of its own: WorldAt computes it from the date
// (cfg.Location), cfg.World.Seed and the admin overrides, so a restart misses nothing and every player sees the same.
type World struct {
	Events      []ActiveEvent // active events (4a)
	RuinsOpen   bool
	RuinSession string // date (cfg.Location) of the start of the current ruin window, "" when closed
	HakaWeek    string // date (cfg.Location) of the Monday that starts the Haka week, "+n" after n rerolls
	HakaSeed    int64  // seed of the Haka draw of the week
	HakaStock   []string
	NowelOpen   bool
}

// WorldAt is pure and deterministic: same content, config (seed, overrides) and instant, same World. An override wins
// over the calendar inside its window only; among several, the last one wins.
func WorldAt(c *content.Content, cfg config.Config, now time.Time) World {
	loc := location(cfg)
	ov := cfg.World.At(now)
	var w World

	open, from := ruinsCalendar(cfg, now)
	for _, o := range ov.Ruins {
		if o.Contains(now) {
			open, from = o.Open, o.From
		}
	}
	if w.RuinsOpen = open; open {
		w.RuinSession = dayIn(from, loc)
	}

	w.HakaWeek = dayIn(hakaWeekStart(now), time.UTC)
	if ov.HakaReroll > 0 {
		w.HakaWeek += fmt.Sprintf("+%d", ov.HakaReroll)
	}
	w.HakaSeed = WorldSeed(cfg, "haka:"+w.HakaWeek)
	w.HakaStock = hakaStock(c, cfg, w.HakaSeed)

	w.NowelOpen = nowelCalendar(cfg, now)
	for _, o := range ov.Nowel {
		if o.Contains(now) {
			w.NowelOpen = o.Open
		}
	}

	w.Events = eventsAt(c, cfg, now, ov.Events)
	return w
}

// WorldSeed derives the seed of a draw of the world from cfg.World.Seed and a period key ("haka:2026-11-30",
// "ruins:shaolan:2026-12-06"...): never the RNG of the request.
func WorldSeed(cfg config.Config, key string) int64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d|%s", cfg.World.Seed, key)
	return int64(h.Sum64() & math.MaxInt64)
}

// advanceWorld applies the world to a player in Advance (ruin closed, end of the Nowel season...).
func advanceWorld(s *State, c *content.Content, cfg config.Config, now time.Time) {
	w := WorldAt(c, cfg, now)
	advanceRuin(s, c, cfg, w, now)
	advanceNowel(s, c, cfg, w, now)
	advanceHina(s, cfg, now)
	advancePumpkins(s, cfg, now)
	advanceRace(s, cfg, now)
	advanceWeather(s, c, cfg, now)
	advanceRabbit(s, cfg, now)
}

// worldKind is the handler of the actions whose Kind starts with prefix (content.WorldKindPrefixes, same order).
// The events and the tickets have no cell action (the tickets are scratched from extras.html).
type worldKind struct {
	prefix string
	do     func(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error
}

var worldKinds = []worldKind{
	{"haka_", doHaka},
	{"ruin_", doRuin},
	{"quest_", doQuest},
	{"nowel_", doNowel},
	{"ancien_", doAncient},
	{"frere_", doBrother},
	{"hina_", doHina},
	{"citrouille_", doPumpkin},
	{"temple_", doTemple},
	{"regate_", doRace},
	{"appater_", doBait},
	{"alambic_", doStill},
}

func worldHandler(kind string) (worldKind, bool) {
	if !content.IsWorldKind(kind) {
		return worldKind{}, false
	}
	for _, k := range worldKinds {
		if strings.HasPrefix(kind, k.prefix) {
			return k, true
		}
	}
	return worldKind{}, false
}

// worldActions lists the dynamic actions of the world on the player's cell (Haka offers, quest steps...), after the
// cell actions in Available and looked up by id in Do.
func worldActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	var out []content.Action
	for _, f := range []func(*State, *content.Content, config.Config, time.Time) []content.Action{
		hakaActions, ruinActions, questActions, nowelActions, ancientActions, brotherActions, hinaActions, pumpkinActions, templeActions, raceActions, baitActions, stillActions,
	} {
		out = append(out, f(s, c, cfg, now)...)
	}
	return out
}

// WorldActionID maps the retro id of a dynamic world action (action.html?id=) to its action id.
func WorldActionID(c *content.Content, retroID int) (string, bool) {
	for _, f := range []func(*content.Content, int) (string, bool){
		hakaActionID, ruinActionID, questActionID, nowelActionID, ancientActionID, brotherActionID, hinaActionID, pumpkinActionID, templeActionID, raceActionID, baitActionID, stillActionID,
	} {
		if id, ok := f(c, retroID); ok {
			return id, true
		}
	}
	return "", false
}

// actionEnergy is the energy cost of act at now, after the event multipliers (rounded up, never negative).
func actionEnergy(s *State, c *content.Content, cfg config.Config, act content.Action, now time.Time) int {
	if act.Kind == "move" {
		act.Energy = moveCost(s, act.Energy)
	}
	m := eventEnergyMult(s, c, cfg, now, act)
	if m == 1 {
		return act.Energy
	}
	return max(0, int(math.Ceil(float64(act.Energy)*m-1e-9)))
}
