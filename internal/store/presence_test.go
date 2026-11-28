package store

import (
	"testing"
	"time"

	"km650/internal/game"
)

func TestPlayersOn(t *testing.T) {
	s := openTest(t)
	s.SetClock(func() time.Time { return socialNow })
	a, b, c := trio(t, s)
	d := registerUser(t, s, "Selkirk", "motdepasse")
	e := registerUser(t, s, "Gulliver", "motdepasse")
	at := func(uid int64, island string, row, col int) {
		st := newState()
		st.Pos = game.Pos{Island: island, Row: row, Col: col}
		if err := s.CreatePlayer(uid, st); err != nil {
			t.Fatal(err)
		}
	}
	at(a, "ile", 1, 2)
	at(b, "ile", 1, 2)
	at(c, "ile", 1, 3)
	at(d, "ile", 1, 2)
	at(e, "autre", 1, 2)
	if _, err := s.db.Exec(`UPDATE players SET state_json = json_set(state_json, '$.PausedUntil', ?) WHERE user_id = ?`,
		socialNow.Add(72*time.Hour).Format(time.RFC3339Nano), d); err != nil {
		t.Fatal(err)
	}
	got, err := s.PlayersOn(a, "ile")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].ID != b || got[1].ID != c || got[2].ID != d {
		t.Fatalf("PlayersOn: %+v", got)
	}
	if !got[0].Friend || got[1].Friend || got[0].Login != "Vendredi" || got[1].Pos.Col != 3 || got[0].UpdatedAt.Unix() != socialNow.Unix() {
		t.Errorf("fields: %+v", got)
	}
	if !got[2].PausedUntil.Equal(socialNow.Add(72*time.Hour)) || !got[0].PausedUntil.IsZero() {
		t.Errorf("PausedUntil: %v, %v", got[2].PausedUntil, got[0].PausedUntil)
	}
	// blacklist, either way
	if err := s.AddBlacklist(c, a, socialNow); err != nil {
		t.Fatal(err)
	}
	if err := s.AddBlacklist(a, d, socialNow); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.PlayersOn(a, "ile"); len(got) != 1 || got[0].ID != b {
		t.Fatalf("with blacklists: %+v", got)
	}
}
