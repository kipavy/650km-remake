package game

import (
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// Trades between friends on the same cell (mécaniques §11, forum:46409, refonte of 01/10/2008).
const (
	// TradesPerDay is the number of proposals a player may send per day: « Vous pouvez encore effectuer 2
	// proposition(s) de troc » ([J]trocs.html:278); the received ones are not limited.
	TradesPerDay = 2
	// TradeMaxTotal and TradeMaxPerResource bound each side of a trade: 200 units, 100 of one resource (forum:46409).
	TradeMaxTotal       = 200
	TradeMaxPerResource = 100
	// TradeExpiry is when a proposal expires, with a refusal message (forum:46409).
	TradeExpiry = 5 * 24 * time.Hour
	// TradeResetHour is the hour of the daily tasks, when the proposals of the day are counted anew (forum:33087).
	TradeResetHour = 4
)

// tradeCategories are the categories that can be traded: base, chimique, minérale, végétale (forum:46409); books,
// artefacts, bidouilles, quest objects and equipment cannot.
var tradeCategories = map[string]bool{"base": true, "chimique": true, "minerale": true, "vegetale": true}

// Tradable reports whether id is a resource that can be traded.
func Tradable(c *content.Content, id string) bool {
	r, ok := c.Resources[id]
	return ok && tradeCategories[r.Category]
}

// TradeDayStart is the last TradeResetHour (game time zone) at or before now: the proposals created since then count
// for the day.
func TradeDayStart(cfg config.Config, now time.Time) time.Time {
	loc := location(cfg)
	l := now.In(loc)
	start := time.Date(l.Year(), l.Month(), l.Day(), TradeResetHour, 0, 0, 0, loc)
	if now.Before(start) {
		start = time.Date(l.Year(), l.Month(), l.Day()-1, TradeResetHour, 0, 0, 0, loc)
	}
	return start
}

// ValidateOffer checks a proposal: known tradable resources, 1 to TradeMaxPerResource units each, at most TradeMaxTotal
// per side, and at least one unit given (guess).
func ValidateOffer(c *content.Content, give, want map[string]int) error {
	if len(give) == 0 {
		return refuse("Vous devez proposer au moins une ressource.")
	}
	for _, side := range []map[string]int{give, want} {
		total := 0
		for id, q := range side {
			if !Tradable(c, id) {
				return refuse("%s ne peut pas être troqué : seules les ressources s'échangent.", Name(c, id))
			}
			if q < 1 || q > TradeMaxPerResource {
				return refuse("Vous pouvez échanger de 1 à %d unités d'une même ressource.", TradeMaxPerResource)
			}
			total += q
		}
		if total > TradeMaxTotal {
			return refuse("Vous pouvez échanger au plus %d unités par personne.", TradeMaxTotal)
		}
	}
	return nil
}

// ApplyTrade carries out a trade: from gives give to to, and receives want. It works on advanced copies of both states
// (spoilage first) and writes them back only when every check passes: a refusal leaves both untouched.
func ApplyTrade(from, to *State, c *content.Content, cfg config.Config, give, want map[string]int, now time.Time) (Result, Result, error) {
	if err := ValidateOffer(c, give, want); err != nil {
		return Result{}, Result{}, err
	}
	fw, tw := clone(*from), clone(*to)
	Advance(&fw, c, cfg, now)
	Advance(&tw, c, cfg, now)
	switch {
	case Paused(&tw):
		return Result{}, Result{}, refuse(PausedMessage)
	case Paused(&fw):
		return Result{}, Result{}, refuse("Ce survivant est en pause.")
	case tw.Ruin != nil || fw.Ruin != nil:
		return Result{}, Result{}, refuse("On ne troque pas dans les ruines.") // guess
	case tw.NowelFrom != nil || fw.NowelFrom != nil:
		return Result{}, Result{}, refuse("On ne troque pas sur Nowel.") // guess
	case tw.InComa:
		return Result{}, Result{}, refuse("Vous êtes dans le coma.")
	case fw.InComa:
		return Result{}, Result{}, refuse("Ce survivant est dans le coma.")
	case fw.Pos != tw.Pos:
		return Result{}, Result{}, refuse("Vous devez être sur la même case que ce survivant pour accepter.") // guess
	}
	for id, q := range give {
		if fw.Inventory[id] < q {
			return Result{}, Result{}, refuse("Ce survivant n'a plus assez de %s.", Name(c, id))
		}
	}
	for id, q := range want {
		if tw.Inventory[id] < q {
			return Result{}, Result{}, refuse("Vous n'avez pas assez de %s.", Name(c, id))
		}
	}
	move := func(src, dst *State, items map[string]int) {
		if dst.Inventory == nil {
			dst.Inventory = map[string]int{}
		}
		for id, q := range items {
			src.Inventory[id] -= q
			if src.Inventory[id] <= 0 {
				delete(src.Inventory, id)
			}
			dst.Inventory[id] += q
		}
	}
	move(&fw, &tw, give)
	move(&tw, &fw, want)
	*from, *to = fw, tw
	return Result{Messages: []string{"Votre proposition de troc a été acceptée."}}, Result{Messages: []string{"Le troc est fait."}}, nil
}
