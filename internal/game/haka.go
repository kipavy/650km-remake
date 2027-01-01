package game

// Plan 4a owns this file: adventure points and the Pirogue de Haka.

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// HakaTrade is the kind of the Haka offers.
const HakaTrade = "haka_trade"

// hakaWeekStart is the start of the Haka week containing now: Monday 0:00 UTC, as on the retro (haka.jsp, 2027-01-01
// 18:16:54 UTC: « reste » 193386 s).
func hakaWeekStart(now time.Time) time.Time {
	t := now.UTC()
	return time.Date(t.Year(), t.Month(), t.Day()-(int(t.Weekday())+6)%7, 0, 0, 0, 0, time.UTC)
}

// hakaStock draws the rare pieces of the week with NewRNG(seed) (World.HakaStock): cfg.World.Haka.OffersPerWeek distinct
// ones (6 on the retro), in catalogue order. The permanent, quest and seasonal offers are never in it.
func hakaStock(c *content.Content, cfg config.Config, seed int64) []string {
	var idx []int
	for i, o := range c.Haka.Offers {
		if o.Rare() {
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

// hakaTaken reports whether the player took the rare piece o this week.
func hakaTaken(s *State, o content.HakaOffer, w World) bool {
	return o.Rare() && s.HakaTaken[o.ID] == w.HakaWeek
}

// hakaOffers are the offers the player can take now: what is always on board, the rare pieces of the week not taken yet,
// then the seasonal offers and those of the quests whose current step asks for the item (questWants, plan 4b).
func hakaOffers(s *State, c *content.Content, cfg config.Config, now time.Time) []content.HakaOffer {
	if len(c.Haka.Offers) == 0 {
		return nil
	}
	if t, ok := terrainAt(c, s.Pos); !ok || t.ID != content.HakaTerrain {
		return nil
	}
	return hakaShelves(s, c, cfg, now, false)
}

// hakaShelves are hakaOffers wherever the player stands; with taken, the rare pieces already taken are in it too.
func hakaShelves(s *State, c *content.Content, cfg config.Config, now time.Time, taken bool) []content.HakaOffer {
	var out []content.HakaOffer
	for _, o := range c.Haka.Offers {
		if o.Always {
			out = append(out, o)
		}
	}
	w := WorldAt(c, cfg, now)
	for _, id := range w.HakaStock {
		if o, ok := c.Haka.Offer(id); ok && (taken || !hakaTaken(s, o, w)) {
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
	takeRare(s, o, WorldAt(c, cfg, now))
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

// takeRare notes that the player took the rare piece o this week; the notes of the other weeks go.
func takeRare(s *State, o content.HakaOffer, w World) {
	if !o.Rare() {
		return
	}
	kept := map[string]string{o.ID: w.HakaWeek}
	for id, week := range s.HakaTaken {
		if week == w.HakaWeek {
			kept[id] = week
		}
	}
	s.HakaTaken = kept
}

// HakaArticle is one line of the shop of the pirogue (/jeu/haka.html).
type HakaArticle struct {
	Offer content.HakaOffer
	Price int // adventure points, or boîtes d'asticots when Offer.Bait > 0
	Max   int // units of the offer the player may still take; 0: « déjà pris »
}

// HakaShelf is the shop as the player sees it: Here tells whether they stand on the pirogue, Left the time before the rare
// pieces change.
type HakaShelf struct {
	Here                   bool
	Left                   time.Duration
	Quest, Rare, Permanent []HakaArticle
}

// HakaMaxPerLine caps the units of a line of an order (« max » 9999 on the retro).
const HakaMaxPerLine = 9999

// HakaShop lists the articles of the pirogue for the player, wherever they are (the retro lists them from afar too).
func HakaShop(s *State, c *content.Content, cfg config.Config, now time.Time) HakaShelf {
	t, ok := terrainAt(c, s.Pos)
	out := HakaShelf{Here: ok && t.ID == content.HakaTerrain, Left: hakaWeekStart(now).AddDate(0, 0, 7).Sub(now)}
	w := WorldAt(c, cfg, now)
	for _, o := range hakaShelves(s, c, cfg, now, true) {
		a := HakaArticle{Offer: o, Price: hakaPrice(s, o), Max: HakaMaxPerLine}
		if o.Bait > 0 {
			a.Price = o.Bait
		}
		switch {
		case o.Always:
			out.Permanent = append(out.Permanent, a)
		case o.Rare():
			if a.Max = 1; hakaTaken(s, o, w) {
				a.Max = 0
			}
			out.Rare = append(out.Rare, a)
		default:
			if o.Quest != "" {
				a.Max = 1
			}
			out.Quest = append(out.Quest, a)
		}
	}
	return out
}

// HakaOrder trades a whole basket (offer id -> units of the offer) at once, all or nothing.
func HakaOrder(s *State, c *content.Content, cfg config.Config, basket map[string]int, now time.Time) (Result, error) {
	w := clone(*s)
	Advance(&w, c, cfg, now)
	shop := HakaShop(&w, c, cfg, now)
	switch {
	case Paused(&w):
		return Result{}, refuse(PausedMessage)
	case w.InComa:
		return Result{}, refuse("Vous êtes dans le coma.")
	case !shop.Here || w.Ruin != nil:
		return Result{}, refuse("Haka n'est pas ici. Rejoignez sa pirogue pour échanger.") // retro, haka.jsp
	case len(basket) == 0:
		return Result{}, refuse("Votre liste est vide.")
	}
	res, left := Result{Found: map[string]int{}}, len(basket)
	world := WorldAt(c, cfg, now)
	points, bait := 0, 0
	for _, a := range slices.Concat(shop.Quest, shop.Rare, shop.Permanent) {
		n, ok := basket[a.Offer.ID]
		if !ok {
			continue
		}
		left--
		if n < 1 || n > a.Max {
			return Result{}, refuse("Haka ne peut pas vous donner autant de %s.", strings.ToLower(Name(c, a.Offer.Item)))
		}
		if a.Offer.Bait > 0 {
			bait += n * a.Price
		} else {
			points += n * a.Price
		}
		w.Inventory[a.Offer.Item] += n * a.Offer.Qty
		res.Found[a.Offer.Item] += n * a.Offer.Qty
		takeRare(&w, a.Offer, world)
	}
	switch {
	case left > 0:
		return Result{}, refuse("Haka n'a plus un des objets de votre liste.")
	case points > w.AP:
		return Result{}, refuse("Il vous faut %d points d'aventure pour ce troc, vous n'en avez que %d.", points, w.AP)
	case bait > 0 && s.Inventory[content.HakaBait] < bait:
		return Result{}, refuse("Il vous faut %d boîtes d'asticots pour ce troc, vous n'en avez que %d.", bait, s.Inventory[content.HakaBait])
	case cfg.World.Haka.Energy > w.Vitals[content.Energie]:
		return Result{}, refuse("Vous n'avez pas assez d'énergie.")
	}
	w.AP -= points
	w.Vitals[content.Energie] -= cfg.World.Haka.Energy
	if bait > 0 {
		if w.Inventory[content.HakaBait] -= bait; w.Inventory[content.HakaBait] <= 0 {
			delete(w.Inventory, content.HakaBait)
		}
	}
	*s = w
	return res, nil
}
