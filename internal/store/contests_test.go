package store

import (
	"testing"
	"time"

	"km650/internal/game"
)

func TestContestRanking(t *testing.T) {
	s := openTest(t)
	a, b, c := registerUser(t, s, "alpha", "motdepasse1"), registerUser(t, s, "bravo", "motdepasse1"), registerUser(t, s, "charly", "motdepasse1")
	now := time.Unix(1_800_000_000, 0)
	put := func(uid int64, period string, score int, at time.Time) {
		t.Helper()
		if err := s.RecordScore(uid, game.ContestScore{Contest: "lapins", Period: period, Score: score}, at); err != nil {
			t.Fatal(err)
		}
	}
	put(a, "w1", 100, now)
	put(b, "w1", 300, now)
	put(c, "w1", 100, now.Add(time.Hour))
	put(a, "w2", 900, now)
	put(b, "w1", 200, now) // replaced
	top, err := s.Ranking("lapins", "w1", 10)
	if err != nil || len(top) != 3 || top[0].Login != "bravo" || top[0].Score != 200 || top[1].UID != a || top[2].Rank != 3 {
		t.Fatalf("%v %+v", err, top)
	}
	for uid, want := range map[int64]int{a: 2, b: 1, c: 3, 999: 0} {
		if n, err := s.Rank(uid, "lapins", "w1"); err != nil || n != want {
			t.Errorf("rank of %d: %d (%v), want %d", uid, n, err, want)
		}
	}
	if best, err := s.BestEver("lapins", 2); err != nil || len(best) != 2 || best[0].Score != 900 {
		t.Errorf("best ever %v %+v", err, best)
	}
	put(b, "w1", 0, now) // nothing left
	if n, _ := s.Rank(b, "lapins", "w1"); n != 0 {
		t.Error("a score of 0 is ranked")
	}
}
