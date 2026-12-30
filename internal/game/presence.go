package game

// La montagne de la fidélité (/jeu/presence.html): one cell climbed per day of presence (data/presence.yaml).
//
// From the retro page (capture of 2026-12-13, the rules of « Comment ça marche » and its script):
//   - a presence day starts at Presence.ResetHour (1 h, game time zone; 6 h before 2026-12-19); one climb per day;
//   - a missed day never moves the pawn back;
//   - FlameDays consecutive days light the flame: the "ressource" cells are doubled, from the climb that reaches the
//     streak (quantiteVue: serieApres() >= serieFlamme); a missed day puts it out;
//   - the streak can be bought back at BuybackAP adventure points per missed day, up to BuybackMaxDays days, or the
//     player climbs without saving it (« Grimper sans sauver », the streak restarts at 1 day);
//   - 30 cells; at the summit the player starts again at the foot of a new mountain.
//
// The jokers of the patrons (Mécènes, Fondateurs) are left out: they come with real-money patronage.
//
// guess (not shown by the capture):
//   - the summit rolls over at once: the climb of the last cell counts the summit and puts the pawn back at the foot
//     of mountain n+1 (position 0), which reuses the same path;
//   - the rescue is offered when the streak before the missed days was at least 1 day; with more missed days than
//     BuybackMaxDays the streak is lost without a choice; a streak bought back goes on from where it stood (the missed
//     days do not count in it);
//   - the climb is allowed in a coma (the page is outside the island, like the shop and the tickets) but refused
//     during a pause, like every action.

import (
	"errors"
	"fmt"
	"math"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// Presence is the player's progress on the mountain; nil until the first climb.
type Presence struct {
	Mountain int    `json:",omitempty"` // number of the current mountain, 1-based (0 stands for 1)
	Position int    `json:",omitempty"` // cells climbed on the current mountain
	LastDay  string `json:",omitempty"` // presence day (YYYY-MM-DD) of the last climb
	Streak   int    `json:",omitempty"` // consecutive presence days, up to LastDay
	Best     int    `json:",omitempty"` // best streak
	Total    int    `json:",omitempty"` // presence days (climbs)
	Summits  int    `json:",omitempty"` // summits reached
}

// Rescue choices of the climb (sauver=): buy the streak back with adventure points, or do nothing.
const (
	PresenceSaveAP      = "pa"
	PresenceSaveNothing = "rien"
)

// ErrPresenceDone refuses a second climb the same presence day (the page reloads, E.deja).
var ErrPresenceDone = fmt.Errorf("%w: Tu as déjà grimpé aujourd’hui.", ErrRefused) // guess: text not captured

// PresenceStatus is the state of the mountain shown by presence.html (the object E of the retro script).
type PresenceStatus struct {
	Due          bool   // aRecuperer: today's cell is waiting
	Position     int    // cells climbed on the current mountain
	Next         int    // prochaine: the cell of the next climb, 1-based
	Streak       int    // serie: 0 once a day was missed
	StreakBefore int    // serieAvant: the streak before the missed days
	Flame        bool   // flamme: Streak >= FlameDays
	ResetIn      int    // resetDans: seconds until the next presence day
	Day          string // jour: today's presence day
	Mountain     int    // numero
	Best         int    // meilleure
	Total        int    // total
	Summits      int    // sommets
	Missed       int    // manques: presence days missed since the last climb
	Rescue       bool   // sauvetage: the streak can still be bought back
	AP           int    // pa
}

// PresenceGain is the outcome of a climb (the JSON answer of the retro POST).
type PresenceGain struct {
	Num      int    // the cell climbed, 1-based
	Quantity int    // quantite: units received, doubled by the flame
	Doubled  bool   // flamme: the flame doubled the cell
	Summit   bool   // sommet: the cell was the last one
	Rescued  string // sauvetage: how the streak was saved, "" when it was not (« Série sauvée (300 PA) »)
}

// presenceDayStart is the last reset hour (game time zone) at or before now.
func presenceDayStart(c *content.Content, cfg config.Config, now time.Time) time.Time {
	return dailyResetStart(location(cfg), now, c.Presence.ResetHour)
}

// PresenceDay is the presence day of now: the date of the last reset hour.
func PresenceDay(c *content.Content, cfg config.Config, now time.Time) string {
	return presenceDayStart(c, cfg, now).Format(dayLayout)
}

// PresenceView computes the state of the mountain at now; s is not changed.
func PresenceView(s *State, c *content.Content, cfg config.Config, now time.Time) PresenceStatus {
	var p Presence
	if s.Presence != nil {
		p = *s.Presence
	}
	start := presenceDayStart(c, cfg, now)
	next := time.Date(start.Year(), start.Month(), start.Day()+1, c.Presence.ResetHour, 0, 0, 0, start.Location())
	today := start.Format(dayLayout)
	v := PresenceStatus{
		Due: p.LastDay < today, Position: p.Position, Next: p.Position + 1, Streak: p.Streak, StreakBefore: p.Streak,
		ResetIn: int(next.Sub(now) / time.Second), Day: today, Mountain: max(p.Mountain, 1),
		Best: p.Best, Total: p.Total, Summits: p.Summits, AP: s.AP,
	}
	if v.Due && p.LastDay != "" {
		v.Missed = max(daysCrossed(p.LastDay, today, location(cfg))-1, 0)
	}
	if v.Missed > 0 {
		v.Streak = 0 // a missed day puts the flame out
		v.Rescue = p.Streak > 0 && v.Missed <= c.Presence.BuybackMaxDays
	}
	v.Flame = v.Streak >= c.Presence.FlameDays
	return v
}

// PresenceQuantity is the quantity of cell climbed with a streak of streak days: the resources are doubled by the
// flame (quantiteVue of the retro script).
func PresenceQuantity(c *content.Content, cell content.PresenceCell, streak int) (int, bool) {
	if cell.Type == content.PresenceResource && streak >= c.Presence.FlameDays {
		return cell.Q * 2, true
	}
	return cell.Q, false
}

// Climb advances the clocks and climbs today's cell (POST presence.html, action=recuperer). save is the rescue choice
// when days were missed (PresenceSaveAP or PresenceSaveNothing; anything else counts as nothing when there is no
// rescue to choose). A refusal leaves s untouched.
func Climb(s *State, c *content.Content, cfg config.Config, save string, now time.Time) (PresenceGain, error) {
	cells := c.Presence.Cells
	if len(cells) == 0 {
		return PresenceGain{}, refuse("Impossible de charger ta montagne. Recharge la page.")
	}
	w := clone(*s)
	Advance(&w, c, cfg, now)
	if Paused(&w) {
		return PresenceGain{}, refuse(PausedMessage)
	}
	v := PresenceView(&w, c, cfg, now)
	if !v.Due {
		return PresenceGain{}, ErrPresenceDone
	}
	var p Presence
	if w.Presence != nil {
		p = *w.Presence
	}
	var g PresenceGain
	streak := v.Streak + 1
	if v.Rescue {
		switch save {
		case PresenceSaveAP:
			cost := c.Presence.BuybackAP * v.Missed
			if w.AP < cost {
				return PresenceGain{}, refuse("Il te faut %d points d’aventure pour racheter ta série.", cost) // guess
			}
			w.AP -= cost
			streak = v.StreakBefore + 1
			g.Rescued = fmt.Sprintf("%d PA", cost) // guess: the label of the retro answer is not captured
		case PresenceSaveNothing:
		default:
			return PresenceGain{}, refuse("Choisis comment grimper.") // guess (the jokers are left out)
		}
	}
	pos := min(max(p.Position, 0), len(cells)-1)
	cell := cells[pos]
	g.Num = pos + 1
	g.Quantity, g.Doubled = PresenceQuantity(c, cell, streak)
	switch cell.Type {
	case content.PresenceAP:
		if w.AP > math.MaxInt-g.Quantity {
			return PresenceGain{}, refuse("Quantité trop grande.")
		}
		w.AP += g.Quantity
	default:
		if w.Inventory == nil {
			w.Inventory = map[string]int{}
		}
		if w.Inventory[cell.ID] > math.MaxInt-g.Quantity {
			return PresenceGain{}, refuse("Quantité trop grande.")
		}
		w.Inventory[cell.ID] += g.Quantity
	}
	p.Mountain = max(p.Mountain, 1)
	p.Position = pos + 1
	p.LastDay = v.Day
	p.Streak = streak
	p.Best = max(p.Best, streak)
	p.Total++
	if p.Position >= len(cells) {
		g.Summit = true
		p.Summits++
		p.Mountain++
		p.Position = 0
	}
	w.Presence = &p
	*s = w
	return g, nil
}

// IsPresenceDone reports whether err is the refusal of a second climb the same day.
func IsPresenceDone(err error) bool { return errors.Is(err, ErrPresenceDone) }
