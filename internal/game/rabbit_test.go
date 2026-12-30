package game

import (
	"testing"
	"time"
)

// aimAt gives a perfect shot on target i in the middle of the field.
func aimAt(g RabbitTarget) RabbitShot {
	t := g.At + (RabbitWidth/2+RabbitLanes[g.Lane].Size)*1000/g.Speed
	return RabbitShot{T: t, X: rabbitX(g, t), Y: float64(RabbitLanes[g.Lane].Y)}
}

func TestRabbitScore(t *testing.T) {
	lapin := RabbitTarget{At: 0, Kind: "lapin", Lane: 0, Dir: 1, Speed: 100}
	later := func(g RabbitTarget, at int) RabbitTarget { g.At = at; return g }
	kind := func(g RabbitTarget, k string) RabbitTarget { g.Kind = k; return g }
	shoot := func(gs ...RabbitTarget) []RabbitShot {
		var out []RabbitShot
		for _, g := range gs {
			out = append(out, aimAt(g))
		}
		return out
	}
	two := []RabbitTarget{lapin, later(lapin, 1000)}
	if n := RabbitScore(two, shoot(two...)); n != 30+33 {
		t.Errorf("two rabbits in a row: %d", n)
	}
	if n := RabbitScore(two, append(shoot(two[0]), shoot(two[0])...)); n != 30 {
		t.Errorf("the same rabbit twice: %d", n)
	}
	near := lapin
	near.Lane = 2
	if n := RabbitScore([]RabbitTarget{near}, shoot(near)); n != 10 {
		t.Errorf("near rabbit: %d", n)
	}
	named := []RabbitTarget{kind(lapin, "joueur"), kind(later(lapin, 1000), "bleu")}
	if n := RabbitScore(named, shoot(named...)); n != 800 {
		t.Errorf("named then blue: %d", n)
	}
	late := later(lapin, RabbitTime-1000)
	if n := RabbitScore([]RabbitTarget{late}, shoot(late)); n != 0 {
		t.Errorf("after the end: %d", n)
	}
	pink := []RabbitTarget{kind(lapin, "rose"), late}
	if n := RabbitScore(pink, shoot(pink...)); n != 33 {
		t.Errorf("with the seconds of the pink rabbit: %d", n)
	}
	// 50 silex, 10 more with a messenger
	var many []RabbitTarget
	for i := range 80 {
		many = append(many, later(near, i*300))
	}
	hits := func(gs []RabbitTarget) int {
		n := RabbitScore(gs, shoot(gs...))
		return (n - 10 - 11 - 12 - 13 - 14 - 15 - 16 - 17 - 18 - 19) / 20
	}
	if n := hits(many); n != RabbitAmmo-10 {
		t.Errorf("%d hits after the tenth", n)
	}
	if n := RabbitScore([]RabbitTarget{lapin}, []RabbitShot{{T: 1, X: -34, Y: 190}}); n != 0 {
		t.Errorf("shot out of the field: %d", n)
	}
}

func TestRabbitSchedule(t *testing.T) {
	for seed := range int64(200) {
		gs, named, best := RabbitTargets(seed+1), 0, []RabbitShot{}
		for _, g := range gs {
			if g.Kind == "joueur" {
				named++
			}
			if g.Kind != "bleu" {
				best = append(best, aimAt(g))
			}
			if g.Lane < 3 == (g.Kind == "pigeon" || g.Kind == "messager") || g.Speed < 90 || g.Speed > 340 {
				t.Fatalf("target %+v", g)
			}
		}
		if named != 1 {
			t.Fatalf("seed %d: %d named rabbits", seed, named)
		}
		_ = best
	}
}

func TestRabbitGame(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2026, 12, 2, 12, 0) // a Wednesday
	s := campAt(t, c, nil, at)
	r := NewRNG(1)
	targets, err := StartRabbit(&s, cfg, r, at)
	if err != nil || len(targets) == 0 {
		t.Fatal(err)
	}
	if _, err := StartRabbit(&s, cfg, r, at); err == nil {
		t.Error("two games in a day")
	}
	var shot RabbitShot
	for _, g := range targets {
		if g.Kind == "lapin" {
			shot = aimAt(g)
			break
		}
	}
	x := clone(s)
	if n, _ := FinishRabbit(&x, cfg, []RabbitShot{{T: 30000, X: 1, Y: 1}, shot}, at.Add(time.Second)); n != 0 {
		t.Error("a game faster than the clock counts")
	}
	n, err := FinishRabbit(&s, cfg, []RabbitShot{shot}, at.Add(time.Minute))
	if err != nil || n <= 0 || s.Rabbit.Best != n || s.Rabbit.Week != "2026-11-30" {
		t.Fatalf("score %d, %v, %+v", n, err, s.Rabbit)
	}
	if _, err := FinishRabbit(&s, cfg, []RabbitShot{shot}, at.Add(time.Minute)); err == nil {
		t.Error("a game sent twice")
	}

	advanceRabbit(&s, cfg, paris(2026, 12, 6, 23, 59))
	if len(s.Due) != 0 {
		t.Error("the week ends on Sunday at midnight")
	}
	monday := paris(2026, 12, 7, 0, 1)
	advanceRabbit(&s, cfg, monday)
	advanceRabbit(&s, cfg, monday)
	if len(s.Due) != 1 || s.Due[0] != (ContestScore{ContestRabbit, "2026-11-30", n}) {
		t.Fatalf("due %+v", s.Due)
	}
	ap, tea, due := s.AP, s.Inventory["sachet_de_the"], s.Due[0]
	for range 2 {
		PayContest(&s, c, due, 1)
	}
	if s.AP != ap+200 || s.Inventory["sachet_de_the"] != tea+20 || s.Inventory["pierre_d_affutage"] != 3 || s.Due != nil {
		t.Errorf("first prize: AP %d, %v", s.AP-ap, s.Inventory)
	}
	s.Due = []ContestScore{due}
	ap = s.AP
	if PayContest(&s, c, due, 11); s.AP != ap || s.Due != nil {
		t.Error("the eleventh is paid")
	}
	few := ContestScore{ContestHalloween, "2026", 111}
	s.Due, ap = []ContestScore{few}, s.AP
	if PayContest(&s, c, few, 1); s.AP != ap || s.Due != nil {
		t.Error("a podium for 111 points")
	}
	for contest, lots := range contestLots {
		for _, l := range lots {
			for id := range l.items {
				if c.Items[id].ID == "" && c.Resources[id].ID == "" {
					t.Errorf("%s: unknown lot %q", contest, id)
				}
			}
		}
	}
}

func TestContestDueAtTheEnd(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	s := campAt(t, c, map[string]int{"citrouille_parfaite": 3}, noon)
	advancePumpkins(&s, cfg, paris(2028, 2, 1, 12, 0)) // back long after
	s.Race = &RaceRun{Km: 500}
	advanceRace(&s, cfg, paris(2027, 8, 1, 12, 0))
	if len(s.Due) != 2 || s.Due[0].Contest != ContestHalloween || s.Due[0].Period != "2027" || s.Due[1] != (ContestScore{ContestRace, "2027", 500}) {
		t.Errorf("due %+v", s.Due)
	}
	if advancePumpkins(&s, cfg, paris(2028, 2, 1, 12, 0)); len(s.Due) != 2 {
		t.Error("a contest without a score is due")
	}
}
