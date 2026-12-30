package game

import (
	"fmt"
	"math"
	"slices"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// EventContent is c under the events at now: the recipes on offer (craft_mult) ask for less, one unit at least. c itself
// is never changed.
func EventContent(c *content.Content, cfg config.Config, now time.Time) *content.Content {
	var offers []content.EventEffect
	for _, e := range eventEffects(c, cfg, now) {
		if e.Type == content.EffectCraftMult {
			offers = append(offers, e)
		}
	}
	if len(offers) == 0 {
		return c
	}
	out := *c
	out.Recipes = slices.Clone(c.Recipes)
	for _, e := range offers {
		for i, r := range out.Recipes {
			if !slices.Contains(e.Items, r.Item) {
				continue
			}
			needs := make(map[string]int, len(r.Needs))
			for id, n := range r.Needs {
				needs[id] = max(1, int(math.Ceil(float64(n)*e.Mult-1e-9)))
			}
			out.Recipes[i].Needs = needs
		}
	}
	return &out
}

// eventNamedMult multiplies what an action that is not a gathering gives (rod, traps, baths): only the effects that name
// it count.
func eventNamedMult(c *content.Content, cfg config.Config, now time.Time, act content.Action) float64 {
	m := 1.0
	for _, e := range eventEffects(c, cfg, now) {
		if e.Type == content.EffectGatherMult && slices.Contains(e.Actions, act.ID) {
			m *= e.Mult
		}
	}
	return m
}

// eventFindChance is the chance added to a search of a crash site by each event that makes objects findable (guess).
const eventFindChance = 0.1

// eventFind draws one of the objects that the events make findable « avec l'action Chercher des objets civilisés ».
func eventFind(s *State, c *content.Content, cfg config.Config, r RNG, now time.Time, res *Result) bool {
	for _, e := range eventEffects(c, cfg, now) {
		if e.Type == content.EffectFind && r.Float64() < eventFindChance {
			giveFound(s, c, res, e.Items[r.Intn(len(e.Items))], 1)
			return true
		}
	}
	return false
}

// eventAP is the adventure points of a defeated animal: under « L'AVENTURE C'EST ENCORE L'AVENTURE ! » those that give
// none give some (the amount is a guess).
func eventAP(c *content.Content, cfg config.Config, now time.Time, a content.Animal) int {
	if a.AP == 0 {
		for _, e := range eventEffects(c, cfg, now) {
			if e.Type == content.EffectAnimalAP {
				return int(e.Mult)
			}
		}
	}
	return a.AP
}

// InSeason reports whether a shop entry is on sale at now: all year without a season.
func InSeason(e content.ShopEntry, cfg config.Config, now time.Time) bool {
	return e.From == "" || inSeason(e.From, e.Until, cfg, now)
}

func inSeason(from, until string, cfg config.Config, now time.Time) bool {
	day := now.In(location(cfg)).Format("01-02")
	return from <= day && day <= until
}

// seasonQuest opens a quest of the season, or ends it: what is left turns into Quest.Leaves.
func seasonQuest(s *State, q content.Quest, cfg config.Config, now time.Time) {
	p, started := s.Quests[q.ID]
	switch in := inSeason(q.From, q.Until, cfg, now); {
	case in && !started && s.Level >= q.MinLevel:
		setQuest(s, q.ID, QuestProgress{Step: q.Steps[0].ID})
	case !in && started && q.Keep && !questNotBegun(q, p): // finished later
	case !in && started:
		delete(s.Quests, q.ID)
		for id, to := range q.Leaves {
			if n := s.Inventory[id]; n > 0 {
				delete(s.Inventory, id)
				if to != "" {
					s.Inventory[to] += n
				}
			}
		}
	}
}

func buffActive(s *State, item string) bool {
	return slices.ContainsFunc(s.Buffs, func(b Buff) bool { return b.Item == item })
}

// addBuff starts the lasting effect of item.
func addBuff(s *State, cfg config.Config, item string, u *content.ItemUse, now time.Time) {
	s.Buffs = append(s.Buffs, Buff{Item: item, Gather: cloneMap(u.Gather), Boost: u.Boost, VitalAction: u.VitalAction, Night: u.Night, MoveEnergy: u.MoveEnergy,
		Hourly: u.Hourly, GatherAll: u.GatherAll, Until: now.Add(time.Duration(float64(u.DurationHours) * float64(time.Hour) / timeMult(cfg)))})
}

// giveOne gives one of the lots of an item that contains « un de ces choix » (poisson d'avril), with a generator derived
// from the player and the instant.
func giveOne(s *State, c *content.Content, cfg config.Config, u *content.ItemUse, n int, now time.Time, res *Result) {
	ids := sortedIDs(u.GiveOne)
	r := NewRNG(WorldSeed(cfg, fmt.Sprintf("lot:%d:%d", s.Seed, now.UnixNano())))
	lots := len(ids)
	if u.GiveOneAP > 0 {
		lots++
	}
	for range n {
		i := r.Intn(lots)
		if i == len(ids) {
			s.AP += u.GiveOneAP
			res.Messages = append(res.Messages, fmt.Sprintf("Vous gagnez %d points d'aventure.", u.GiveOneAP))
			continue
		}
		id := ids[i]
		giveFound(s, c, res, id, u.GiveOne[id])
	}
}

// hourlyGifts adds what the active artefacts give each hour (cadeau de la Saint Valentin), at the tick t.
func hourlyGifts(s *State, t time.Time) {
	for _, b := range s.Buffs {
		if t.After(b.Until) {
			continue
		}
		for _, v := range allVitals {
			addVital(s, v, b.Hourly[v])
		}
	}
}
