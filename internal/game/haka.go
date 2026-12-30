package game

// Plan 4a owns this file: adventure points and the Pirogue de Haka.

import (
	"fmt"
	"slices"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// HakaTrade is the kind of the Haka offers.
const HakaTrade = "haka_trade"

// hakaWeekStart is the start of the Haka week containing now: Monday 4:00 (loc), guess.
func hakaWeekStart(now time.Time, loc *time.Location) time.Time {
	t := now.In(loc)
	m := localMidnight(t, loc)
	m = m.AddDate(0, 0, -((int(m.Weekday()) + 6) % 7)) // Monday 00:00
	start := time.Date(m.Year(), m.Month(), m.Day(), 4, 0, 0, 0, loc)
	if t.Before(start) {
		start = start.AddDate(0, 0, -7)
	}
	return start
}

// hakaStock draws the offers of the week with NewRNG(seed) (World.HakaStock): cfg.World.Haka.OffersPerWeek distinct
// common offers (guess), in catalogue order. The quest offers are never in the stock.
func hakaStock(c *content.Content, cfg config.Config, seed int64) []string {
	var idx []int
	for i, o := range c.Haka.Offers {
		if o.Quest == "" && o.From == "" {
			idx = append(idx, i)
		}
	}
	n := min(cfg.World.Haka.OffersPerWeek, len(idx))
	if n <= 0 {
		return nil
	}
	r := NewRNG(seed)
	for i := 0; i < n; i++ { // partial Fisher-Yates
		j := i + r.Intn(len(idx)-i)
		idx[i], idx[j] = idx[j], idx[i]
	}
	pick := slices.Clone(idx[:n])
	slices.Sort(pick)
	out := make([]string, 0, n)
	for _, i := range pick {
		out = append(out, c.Haka.Offers[i].ID)
	}
	return out
}

// hakaPrice is the price of o for the player: Price plus PricePerLevel per shown level (« Niveau 0 » is level 1:
// « 10 fois votre niveau dans le jeu », Au voleur !.wiki), counting at least one level (guess: the avis de recherche
// costs at least 10 PA, never 0 at « Niveau 0 »).
func hakaPrice(s *State, o content.HakaOffer) int {
	return o.Price + o.PricePerLevel*max(s.Level-1, 1)
}

// hakaName is the label of an offer: « Troquer 2 x Ficelle contre 20 points d'aventure » (guess, no capture).
func hakaName(c *content.Content, o content.HakaOffer, price int) string {
	if o.Bait > 0 {
		return fmt.Sprintf("Troquer %d x %s contre %d boîtes d'asticots", o.Qty, Name(c, o.Item), o.Bait)
	}
	return fmt.Sprintf("Troquer %d x %s contre %d points d'aventure", o.Qty, Name(c, o.Item), price)
}

// hakaOffers are the offers the player can see now: the stock of the week, then the quest offers of the quests whose
// current step asks for the item (questWants, plan 4b).
func hakaOffers(s *State, c *content.Content, cfg config.Config, now time.Time) []content.HakaOffer {
	if len(c.Haka.Offers) == 0 {
		return nil
	}
	if t, ok := terrainAt(c, s.Pos); !ok || t.ID != content.HakaTerrain {
		return nil
	}
	var out []content.HakaOffer
	for _, id := range WorldAt(c, cfg, now).HakaStock {
		if o, ok := c.Haka.Offer(id); ok {
			out = append(out, o)
		}
	}
	for _, o := range c.Haka.Offers {
		if o.From != "" && inSeason(o.From, o.Until, cfg, now) {
			out = append(out, o)
		}
		if o.Quest == "" {
			continue
		}
		if questWants(s, c, cfg, o.Quest, o.Item) {
			out = append(out, o)
		}
	}
	return out
}

// hakaActions are the offers of the stock on a pirogue_de_haka cell.
func hakaActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	var out []content.Action
	for _, o := range hakaOffers(s, c, cfg, now) {
		out = append(out, content.Action{ID: o.ID, Name: hakaName(c, o, hakaPrice(s, o)), RetroID: o.RetroID, RetroIDSource: o.RetroIDSource,
			Image: o.Image, Kind: HakaTrade, Energy: cfg.World.Haka.Energy, Source: o.Source})
	}
	return out
}

// hakaActionID maps a retro id (2000-2099) to a Haka offer.
func hakaActionID(c *content.Content, retroID int) (string, bool) {
	for _, o := range c.Haka.Offers {
		if o.RetroID == retroID {
			return o.ID, true
		}
	}
	return "", false
}

// doHaka performs an action of kind haka_* (the trade). doCellAction found act among the offers shown to the player
// (hakaActions) and checked the energy; s is the working copy, dropped on a refusal.
func doHaka(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	o, ok := c.Haka.Offer(act.ID)
	if act.Kind != HakaTrade || !ok {
		return refuse("Action inconnue.")
	}
	price := hakaPrice(s, o)
	if s.AP < price {
		return refuse("Il vous faut %d points d'aventure pour ce troc, vous n'en avez que %d.", price, s.AP)
	}
	if n := s.Inventory[content.HakaBait]; n < o.Bait {
		return refuse("Il vous faut %d boîtes d'asticots pour ce troc, vous n'en avez que %d.", o.Bait, n)
	}
	s.Vitals[content.Energie] -= act.Energy
	s.AP -= price
	if s.Inventory == nil {
		s.Inventory = map[string]int{}
	}
	s.Inventory[o.Item] += o.Qty
	res.Found = map[string]int{o.Item: o.Qty}
	if o.Bait > 0 {
		if s.Inventory[content.HakaBait] -= o.Bait; s.Inventory[content.HakaBait] <= 0 {
			delete(s.Inventory, content.HakaBait)
		}
		res.Messages = append(res.Messages, fmt.Sprintf("Vous récupérez %d %s.", o.Qty, Name(c, o.Item)))
		return nil
	}
	res.Messages = append(res.Messages, fmt.Sprintf("Vous récupérez %d %s.", o.Qty, Name(c, o.Item)),
		fmt.Sprintf("Haka vous prend %d points d'aventure.", price))
	return nil
}
