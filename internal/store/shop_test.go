package store

import (
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
)

func TestGrantShopPointsAll(t *testing.T) {
	s := openTest(t)
	cfg := config.Default()
	var uids []int64
	for _, l := range []string{"alice", "bernard", "carole"} {
		uid := registerUser(t, s, l, "secret1")
		st := newState()
		st.ShopPoints = 10
		if err := s.CreatePlayer(uid, st); err != nil {
			t.Fatal(err)
		}
		uids = append(uids, uid)
	}
	// a player acting at the same time: both writes must survive
	done := make(chan error, 1)
	go func() {
		done <- s.WithPlayer(uids[1], func(st *game.State) error { st.ShopPoints++; return nil })
	}()
	n, err := s.GrantShopPointsAll(nil, cfg, 100, time.Time{})
	if err != nil || n != 3 {
		t.Fatalf("grant all: %d %v", n, err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	want := []int{110, 111, 110}
	for i, uid := range uids {
		st, err := s.GetPlayer(uid)
		if err != nil || st.ShopPoints != want[i] {
			t.Fatalf("player %d: %v %+v", i, err, st)
		}
	}
	if _, err := s.GrantShopPointsAll(nil, cfg, 0, time.Time{}); err == nil {
		t.Error("0 points accepted")
	}
	if err := s.GrantShopPoints(uids[0], nil, cfg, cfg.Shop.GrantMax+1, time.Time{}); err == nil {
		t.Error("over-max grant accepted")
	}
	if err := s.GrantShopPoints(uids[0], nil, cfg, 5, time.Time{}); err != nil {
		t.Fatal(err)
	}
	// a corrupt player does not stop the others
	uid := registerUser(t, s, "casse", "secret1")
	if err := s.CreatePlayer(uid, newState()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE players SET state_json = 'garbage' WHERE user_id = ?`, uid); err != nil {
		t.Fatal(err)
	}
	n, err = s.GrantShopPointsAll(nil, cfg, 1, time.Time{})
	if n != 3 || err == nil {
		t.Fatalf("with a corrupt player: %d %v", n, err)
	}
}

func TestGrantAppliesDueAllowanceFirst(t *testing.T) {
	s := openTest(t)
	cfg := config.Default()
	c, err := content.Load("../content/testdata/mini")
	if err != nil {
		t.Fatal(err)
	}
	uid := registerUser(t, s, "alice", "secret1")
	st := newState()
	st.ShopPoints, st.ShopDay = 480, "2026-11-18"
	if err := s.CreatePlayer(uid, st); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 21, 12, 0, 0, 0, cfg.Location)
	if err := s.GrantShopPoints(uid, c, cfg, 100, now); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetPlayer(uid)
	if got.ShopPoints != 600 || got.ShopDay != "2026-11-21" {
		t.Fatalf("points %d day %s, want 600 on 2026-11-21", got.ShopPoints, got.ShopDay)
	}
}
