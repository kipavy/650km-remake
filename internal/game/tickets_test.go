package game

import (
	"errors"
	"math"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// ticketsMini is the mini data set with the three ticket games of data/tickets.yaml (weights of the plan).
func ticketsMini(t *testing.T) *content.Content {
	t.Helper()
	c := loadMini(t)
	var res string
	for id := range c.Resources {
		res = id
		break
	}
	c.Tickets = content.Tickets{Games: []content.TicketGame{
		{ID: "grattageRessource", Source: "retro", Prizes: []content.TicketPrize{
			{Weight: 60, Source: "guess"}, {Weight: 40, Pool: []string{res}, Min: 10, Max: 50, Source: "guess"}}},
		{ID: "grattageSachet", Source: "retro", Prizes: []content.TicketPrize{
			{Weight: 40, Source: "wiki"}, {Weight: 40, Items: map[string]int{res: 1}, Source: "wiki"},
			{Weight: 15, Items: map[string]int{res: 2}, Source: "wiki"}, {Weight: 5, Items: map[string]int{res: 3}, Source: "wiki"}}},
		{ID: "grattageAventure", Source: "retro", Prizes: []content.TicketPrize{
			{Weight: 50, Source: "wiki"}, {Weight: 35, AP: 10, Source: "wiki"}, {Weight: 12, AP: 50, Source: "wiki"}, {Weight: 3, AP: 100, Source: "wiki"}}},
	}}
	return c
}

func TestTicketOncePerDay(t *testing.T) {
	c := ticketsMini(t)
	cfg := config.Default()
	now := paris(2026, 12, 1, 23, 59)
	s := NewState(c, cfg, start, now)
	r := NewRNG(1)
	if _, err := Scratch(&s, c, cfg, r, "grattageAventure", now); err != nil {
		t.Fatal(err)
	}
	if TicketsLeft(&s, cfg, "grattageAventure", now) != 0 || TicketsLeft(&s, cfg, "grattageSachet", now) != 1 {
		t.Error("tickets left")
	}
	before := clone(s)
	if _, err := Scratch(&s, c, cfg, r, "grattageAventure", now); !errors.Is(err, ErrRefused) {
		t.Fatalf("second ticket the same day: %v", err)
	}
	if s.AP != before.AP || s.DailyDone[ticketKey("grattageAventure")] != before.DailyDone[ticketKey("grattageAventure")] {
		t.Error("refusal changed the state")
	}
	for _, g := range []string{"grattageSachet", "grattageRessource"} {
		if _, err := Scratch(&s, c, cfg, r, g, now); err != nil {
			t.Errorf("%s: the games are independent: %v", g, err)
		}
	}
	reset := paris(2026, 12, 2, 1, 0)
	if TicketsLeft(&s, cfg, "grattageAventure", reset.Add(-time.Minute)) != 0 {
		t.Error("a new ticket before 1:00")
	}
	if TicketsLeft(&s, cfg, "grattageAventure", reset) != 1 {
		t.Error("no new ticket at 1:00")
	}
	if _, err := Scratch(&s, c, cfg, r, "grattageAventure", reset); err != nil {
		t.Errorf("next day at 1:00: %v", err)
	}
}

func TestTicketUnknownGame(t *testing.T) {
	c := ticketsMini(t)
	cfg := config.Default()
	now := paris(2026, 12, 1, 12, 0)
	s := NewState(c, cfg, start, now)
	for _, g := range []string{"autre", "", "ticket:grattageAventure"} {
		if _, err := Scratch(&s, c, cfg, NewRNG(1), g, now); !errors.Is(err, ErrRefused) {
			t.Errorf("minijeu=%q: %v", g, err)
		}
	}
	if len(s.DailyDone) != 0 {
		t.Errorf("DailyDone %v", s.DailyDone)
	}
}

// constRNG returns its value for every draw (Intn clamps it below n).
type constRNG struct{ n int }

func (f constRNG) Intn(n int) int   { return min(f.n, n-1) }
func (f constRNG) Float64() float64 { return 0 }

func TestTicketPrizes(t *testing.T) {
	c := ticketsMini(t)
	cfg := config.Default()
	now := paris(2026, 12, 1, 12, 0)
	s := NewState(c, cfg, start, now)
	s.Inventory = map[string]int{}
	// Intn(100) = 99: the last prize of each game (100 PA, 3 sachets, the chest at its maximum).
	res, err := Scratch(&s, c, cfg, constRNG{99}, "grattageAventure", now)
	if err != nil || s.AP != 100 || len(res.Messages) != 2 {
		t.Fatalf("stèle: AP %d, %v, %v", s.AP, res.Messages, err)
	}
	if _, err := Scratch(&s, c, cfg, constRNG{99}, "grattageRessource", now); err != nil {
		t.Fatal(err)
	}
	pool := c.Tickets.Games[0].Prizes[1].Pool[0]
	if s.Inventory[pool] != 50 {
		t.Errorf("chest: %v", s.Inventory)
	}
	// Intn = 0: the losing ticket.
	s2 := NewState(c, cfg, start, now)
	res, err = Scratch(&s2, c, cfg, constRNG{0}, "grattageAventure", now)
	if err != nil || s2.AP != 0 || len(res.Messages) != 1 || res.Found != nil {
		t.Errorf("losing ticket: AP %d, %+v, %v", s2.AP, res, err)
	}
	// An AP balance at the limit is refused, untouched.
	s3 := NewState(c, cfg, start, now)
	s3.AP = math.MaxInt
	if _, err := Scratch(&s3, c, cfg, constRNG{99}, "grattageAventure", now); !errors.Is(err, ErrRefused) || len(s3.DailyDone) != 0 {
		t.Errorf("overflow: %v", err)
	}
}

// The draws follow the weights of the data, within 2 points over 10 000 tickets.
func TestSteleDistribution(t *testing.T) {
	c := ticketsMini(t)
	cfg := config.Default()
	g, _ := c.Tickets.Game("grattageAventure")
	r := NewRNG(42)
	counts := map[int]int{}
	const n = 10000
	for i := 0; i < n; i++ {
		counts[drawPrize(g.Prizes, r).AP]++
	}
	total := 0
	for _, p := range g.Prizes {
		total += p.Weight
	}
	for _, p := range g.Prizes {
		got, want := float64(counts[p.AP])/n, float64(p.Weight)/float64(total)
		if math.Abs(got-want) > 0.02 {
			t.Errorf("%d PA: %.3f, want %.3f", p.AP, got, want)
		}
	}
	s := NewState(c, cfg, start, paris(2026, 12, 1, 12, 0))
	day := paris(2026, 12, 1, 12, 0)
	sum := 0
	for i := 0; i < 1000; i++ {
		if _, err := Scratch(&s, c, cfg, r, "grattageAventure", day.AddDate(0, 0, i)); err != nil {
			t.Fatal(err)
		}
		sum = s.AP
	}
	if want := 1000 * (35*10 + 12*50 + 3*100) / 100; math.Abs(float64(sum-want)) > float64(want)/5 {
		t.Errorf("1000 days of stèle: %d PA, expected about %d", sum, want)
	}
}

func TestTicketsDataFile(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"grattageRessource": 2, "grattageSachet": 4, "grattageAventure": 4}
	if len(c.Tickets.Games) != 3 {
		t.Fatalf("%d games", len(c.Tickets.Games))
	}
	for id, n := range want {
		g, ok := c.Tickets.Game(id)
		if !ok || len(g.Prizes) != n {
			t.Errorf("%s: %+v", id, g)
		}
	}
	g, _ := c.Tickets.Game("grattageAventure")
	for i, ap := range []int{0, 10, 50, 100} {
		if g.Prizes[i].AP != ap {
			t.Errorf("stèle prize %d: %d PA, want %d (wiki)", i, g.Prizes[i].AP, ap)
		}
	}
}
