package game

// Plan 4c owns this file: scratch tickets and the stèle des aventuriers.

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// ticketKey is the DailyDone key of a ticket game (minijeu=grattageRessource...): one ticket per game and per day.
func ticketKey(minijeu string) string { return "ticket:" + minijeu }

// doTicket performs an action of kind ticket_*: the tickets are scratched from extras.html (Scratch), never from a cell.
func doTicket(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	return refuse("Action inconnue.")
}

// TicketsLeft is the number of tickets of game minijeu the player can still scratch today (cfg.Location): 1 or 0.
func TicketsLeft(s *State, cfg config.Config, minijeu string, now time.Time) int {
	if s.DailyDone[ticketKey(minijeu)] == dayIn(now, location(cfg)) {
		return 0
	}
	return 1
}

// Scratch advances the clocks and scratches today's ticket of game minijeu (retro: gratter_ticket.html?minijeu=). One
// ticket per game and per day, reset at midnight (cfg.Location, forum:37205); the three games are independent. Tickets
// are free and allowed in a coma, as the extras page is outside the island, but refused during a pause, like every
// action (Do). A refusal leaves s untouched.
func Scratch(s *State, c *content.Content, cfg config.Config, r RNG, minijeu string, now time.Time) (Result, error) {
	g, ok := c.Tickets.Game(minijeu)
	if !ok {
		return Result{}, refuse("Ce ticket n'existe pas.")
	}
	w := clone(*s)
	Advance(&w, c, cfg, now)
	if Paused(&w) {
		return Result{}, refuse(PausedMessage)
	}
	key, today := ticketKey(minijeu), dayIn(now, location(cfg))
	if w.DailyDone[key] == today {
		return Result{}, refuse("Vous avez déjà gratté ce ticket aujourd'hui. Revenez demain !")
	}
	if w.DailyDone == nil {
		w.DailyDone = map[string]string{}
	}
	w.DailyDone[key] = today
	res := Result{}
	p := drawPrize(g.Prizes, r)
	won := false
	if p.AP > 0 {
		if w.AP > math.MaxInt-p.AP {
			return Result{}, refuse("Quantité trop grande.")
		}
		w.AP += p.AP
		won = true
		res.Messages = append(res.Messages, fmt.Sprintf("Vous gagnez %d points d'aventure.", p.AP))
	}
	gains := map[string]int{}
	for id, q := range p.Items {
		gains[id] += q
	}
	if len(p.Pool) > 0 && p.Max >= p.Min && p.Min > 0 {
		gains[p.Pool[r.Intn(len(p.Pool))]] += p.Min + r.Intn(p.Max-p.Min+1)
	}
	for _, id := range slices.Sorted(maps.Keys(gains)) {
		q := gains[id]
		if w.Inventory == nil {
			w.Inventory = map[string]int{}
		}
		if w.Inventory[id] > math.MaxInt-q {
			return Result{}, refuse("Quantité trop grande.")
		}
		w.Inventory[id] += q
		if res.Found == nil {
			res.Found = map[string]int{}
		}
		res.Found[id] += q
		won = true
		res.Messages = append(res.Messages, fmt.Sprintf("Vous récupérez %d %s.", q, Name(c, id)))
	}
	if !won {
		res.Messages = append(res.Messages, "Perdu ! Ce ticket n'est pas gagnant. Retentez votre chance demain.")
	} else {
		res.Messages = append([]string{"Ticket gagnant !"}, res.Messages...)
	}
	*s = w
	return res, nil
}

// drawPrize draws one prize with probability weight / total (a zero prize when there is none).
func drawPrize(prizes []content.TicketPrize, r RNG) content.TicketPrize {
	total := 0
	for _, p := range prizes {
		total += max(p.Weight, 0)
	}
	if total <= 0 {
		return content.TicketPrize{}
	}
	n := r.Intn(total)
	for _, p := range prizes {
		if n < max(p.Weight, 0) {
			return p
		}
		n -= max(p.Weight, 0)
	}
	return content.TicketPrize{}
}
