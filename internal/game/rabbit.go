package game

import (
	"time"

	"km650/internal/config"
)

// Le tir aux lapins (extras.html; Tir au lapin.wiki; title screen of the V2, La_Chasse_Aux_Lapins_Capture.png): one game of 60 seconds a
// day, 50 silex; « plus elles sont loin et rapides, plus elles rapportent de points ». Pink rabbit: 10 seconds more; messenger pigeon: 10
// silex; rabbit with the name of a player: 1000 points; blue rabbit: 20 % of the points lost; hits in a row raise a multiplier. The Flash
// file is not ours: the game is redrawn (assets/javascript/lapins.js), its speeds, sizes and points are guesses.
//
// The server draws the targets and replays the shots sent by the page: the score is never read from the browser.

const (
	RabbitWidth, RabbitHeight = 700, 400
	RabbitAmmo                = 50
	RabbitTime                = 60000 // ms

	rabbitMaxTime    = 120000 // with the pink rabbits
	rabbitBonusTime  = 10000
	rabbitBonusAmmo  = 10
	rabbitNamedPrize = 1000
	rabbitReload     = 150 // ms between two shots
	rabbitMaxCombo   = 10
	rabbitLate       = 5 * time.Minute // to send a game
	rabbitSlack      = 2 * time.Second // between the clocks of the page and of the server
	RabbitMaxShots   = 400
)

// RabbitHunt is the shooting of the player (State.Rabbit).
type RabbitHunt struct {
	Day   string    `json:",omitempty"` // game day of the last game started
	Seed  int64     `json:",omitempty"` // of the game under way, 0 without one
	Start time.Time `json:",omitzero"`
	Week  string    `json:",omitempty"` // Monday of the week of Best
	Best  int       `json:",omitempty"`
}

// RabbitLane is a row of the field: the smaller, the further, the more points.
type RabbitLane struct {
	Y      int `json:"y"`
	Size   int `json:"s"`
	Factor int `json:"f"`
}

// RabbitLanes: three rows of rabbits, then two of pigeons.
var RabbitLanes = []RabbitLane{{190, 34, 3}, {255, 50, 2}, {335, 72, 1}, {50, 34, 3}, {105, 50, 2}}

// RabbitTarget crosses its lane from At, in Dir, at Speed pixels per second.
type RabbitTarget struct {
	At    int    `json:"t"`
	Kind  string `json:"k"`
	Lane  int    `json:"l"`
	Dir   int    `json:"d"`
	Speed int    `json:"v"`
}

// RabbitShot is a click at T ms after the start.
type RabbitShot struct {
	T int     `json:"t"`
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// RabbitWeek is the Monday of the week of now (YYYY-MM-DD): « Chaque dimanche soir, le palmarès est arrêté ».
func RabbitWeek(cfg config.Config, now time.Time) string {
	l := now.In(location(cfg))
	return time.Date(l.Year(), l.Month(), l.Day()-(int(l.Weekday())+6)%7, 12, 0, 0, 0, l.Location()).Format(dayLayout)
}

// RabbitTargets draws the targets of a game.
func RabbitTargets(seed int64) []RabbitTarget {
	r := NewRNG(seed)
	var out []RabbitTarget
	named := 5000 + r.Intn(50000) // one a game
	for at := 300; at < rabbitMaxTime; at += 350 + r.Intn(500) {
		t := RabbitTarget{At: at, Kind: "lapin", Lane: r.Intn(3), Dir: 1 - 2*r.Intn(2), Speed: 90 + r.Intn(190)}
		switch n := r.Intn(100); {
		case named > 0 && at >= named:
			t.Kind, t.Speed, named = "joueur", 260+r.Intn(80), 0
		case n < 3:
			t.Kind = "rose"
		case n < 11:
			t.Kind = "bleu"
		case n < 15:
			t.Kind, t.Lane = "messager", 3+r.Intn(2)
		case n < 35:
			t.Kind, t.Lane = "pigeon", 3+r.Intn(2)
		}
		out = append(out, t)
	}
	return out
}

// rabbitX is the centre of the target at t ms.
func rabbitX(g RabbitTarget, t int) float64 {
	size, run := float64(RabbitLanes[g.Lane].Size), float64(g.Speed)*float64(t-g.At)/1000
	if g.Dir > 0 {
		return -size + run
	}
	return RabbitWidth + size - run
}

// RabbitScore replays the shots: out of time, out of silex or too close to the previous one, a shot does not count.
func RabbitScore(targets []RabbitTarget, shots []RabbitShot) int {
	score, ammo, end, combo, last := 0, RabbitAmmo, RabbitTime, 0, -rabbitReload
	down := make([]bool, len(targets))
	for _, sh := range shots {
		if sh.T < last+rabbitReload || sh.T >= end || ammo <= 0 || sh.X < 0 || sh.X > RabbitWidth {
			continue
		}
		last = sh.T
		ammo--
		hit := -1
		for i, g := range targets {
			if down[i] || g.At > sh.T {
				continue
			}
			l := RabbitLanes[g.Lane]
			dx, dy, half := sh.X-rabbitX(g, sh.T), sh.Y-float64(l.Y), float64(l.Size)/2
			if dx >= -half && dx <= half && dy >= -half && dy <= half && (hit < 0 || l.Size > RabbitLanes[targets[hit].Lane].Size) {
				hit = i // the nearest one
			}
		}
		if hit < 0 {
			combo = 0
			continue
		}
		down[hit] = true
		g := targets[hit]
		switch g.Kind {
		case "bleu":
			score -= score / 5
			combo = 0
			continue
		case "rose":
			end = min(end+rabbitBonusTime, rabbitMaxTime)
		case "messager":
			ammo += rabbitBonusAmmo
		case "joueur":
			score += rabbitNamedPrize
		default:
			score += g.Speed * RabbitLanes[g.Lane].Factor * (10 + combo) / 100
		}
		combo = min(combo+1, rabbitMaxCombo)
	}
	return score
}

// RabbitLeft is the number of games left today: 1 or 0.
func RabbitLeft(s *State, cfg config.Config, now time.Time) int {
	if s.Rabbit != nil && s.Rabbit.Day == gameDay(cfg, now) {
		return 0
	}
	return 1
}

// StartRabbit opens the game of the day.
func StartRabbit(s *State, cfg config.Config, r RNG, now time.Time) ([]RabbitTarget, error) {
	if Paused(s) {
		return nil, refuse(PausedMessage)
	}
	if RabbitLeft(s, cfg, now) == 0 {
		return nil, refuse("Vous avez déjà joué aujourd'hui. Revenez demain !")
	}
	h := RabbitHunt{}
	if s.Rabbit != nil {
		h = *s.Rabbit
	}
	h.Day, h.Seed, h.Start = gameDay(cfg, now), int64(1+r.Intn(1<<30)), now.UTC()
	s.Rabbit = &h
	return RabbitTargets(h.Seed), nil
}

// FinishRabbit closes the game under way and returns its score.
func FinishRabbit(s *State, cfg config.Config, shots []RabbitShot, now time.Time) (int, error) {
	if s.Rabbit == nil || s.Rabbit.Seed == 0 {
		return 0, refuse("Aucune partie n'est en cours.")
	}
	h := *s.Rabbit
	seed, spent := h.Seed, now.Sub(h.Start)
	h.Seed = 0
	s.Rabbit = &h
	last := 0
	for _, sh := range shots {
		last = max(last, sh.T)
	}
	if spent > rabbitLate || len(shots) > RabbitMaxShots || time.Duration(last)*time.Millisecond > spent+rabbitSlack {
		return 0, nil // too late, or faster than the clock: the game is lost
	}
	score := RabbitScore(RabbitTargets(seed), shots)
	if week := RabbitWeek(cfg, now); h.Week != week { // advanceRabbit has put the previous week aside
		h.Week, h.Best = week, 0
	}
	h.Best = max(h.Best, score)
	return score, nil
}

// advanceRabbit puts the score of a finished week aside for its lot.
func advanceRabbit(s *State, cfg config.Config, now time.Time) {
	if s.Rabbit == nil || s.Rabbit.Week == "" || s.Rabbit.Week >= RabbitWeek(cfg, now) {
		return
	}
	h := *s.Rabbit
	addDue(s, ContestScore{ContestRabbit, h.Week, h.Best})
	h.Week, h.Best = "", 0
	s.Rabbit = &h
}
