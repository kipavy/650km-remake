package store

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/game"
)

// traders creates Robinson (A, 50 bois) and Vendredi (B, 30 feuilles), friends, with states; Crusoe (C) is a stranger.
func traders(t *testing.T, s *Store) (a, b, c int64) {
	t.Helper()
	a, b, c = trio(t, s)
	for uid, inv := range map[int64]map[string]int{a: {"bois": 50}, b: {"feuille": 30}, c: {}} {
		st := newState()
		st.Inventory = inv
		if err := s.CreatePlayer(uid, st); err != nil {
			t.Fatal(err)
		}
	}
	return
}

var here = game.Pos{Island: "ile", Row: 2, Col: 3}

// swap is an apply that checks the stocks and moves them, like game.ApplyTrade without the rules.
func swap(t Trade, from, to *game.State) error {
	for id, q := range t.Give {
		if from.Inventory[id] < q {
			return errors.New("stock")
		}
	}
	for id, q := range t.Want {
		if to.Inventory[id] < q {
			return errors.New("stock")
		}
	}
	for id, q := range t.Give {
		from.Inventory[id] -= q
		to.Inventory[id] += q
	}
	for id, q := range t.Want {
		to.Inventory[id] -= q
		from.Inventory[id] += q
	}
	return nil
}

func rawState(t *testing.T, s *Store, uid int64) string {
	t.Helper()
	var raw string
	if err := s.db.QueryRow(`SELECT state_json FROM players WHERE user_id = ?`, uid).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	return raw
}

func tradeState(t *testing.T, s *Store, id int64) string {
	t.Helper()
	var st string
	if err := s.db.QueryRow(`SELECT state FROM trades WHERE id = ?`, id).Scan(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestTradeAcceptAndOwnership(t *testing.T) {
	s := openTest(t)
	a, b, c := traders(t, s)
	since := game.TradeDayStart(config.Default(), socialNow)
	if _, err := s.ProposeTrade(a, c, map[string]int{"bois": 1}, nil, here, since, socialNow); !errors.Is(err, ErrNotFriend) {
		t.Fatalf("to a stranger: %v", err)
	}
	id, err := s.ProposeTrade(a, b, map[string]int{"bois": 20}, map[string]int{"feuille": 10}, here, since, socialNow)
	if err != nil {
		t.Fatal(err)
	}
	if in, _ := s.Inbox(b); len(in) != 1 || in[0].Kind != KindTrade || in[0].RefID != id {
		t.Fatalf("trade message: %+v", in)
	}
	tr, err := s.Trade(b, id)
	if err != nil || tr.Cell != "C4" || tr.Island != "ile" || tr.Give["bois"] != 20 || tr.FromLogin != "Robinson" || tr.State != TradePending {
		t.Fatalf("Trade: %+v %v", tr, err)
	}
	for _, f := range []func() error{
		func() error { _, err := s.Trade(c, id); return err },
		func() error { return s.AcceptTrade(c, id, socialNow.Add(-time.Hour), socialNow, swap) },
		func() error { return s.RefuseTrade(c, id, socialNow) },
		func() error { return s.CancelTrade(c, id, socialNow) },
		func() error { return s.AcceptTrade(a, id, socialNow.Add(-time.Hour), socialNow, swap) }, // the proposer cannot accept
	} {
		if err := f(); !errors.Is(err, ErrNoTrade) {
			t.Errorf("not his trade: %v", err)
		}
	}
	if err := s.AcceptTrade(b, id, socialNow.Add(-time.Hour), socialNow, swap); err != nil {
		t.Fatal(err)
	}
	sa, _ := s.GetPlayer(a)
	sb, _ := s.GetPlayer(b)
	if sa.Inventory["bois"] != 30 || sa.Inventory["feuille"] != 10 || sb.Inventory["bois"] != 20 || sb.Inventory["feuille"] != 20 {
		t.Fatalf("A %v, B %v", sa.Inventory, sb.Inventory)
	}
	if tradeState(t, s, id) != TradeAccepted {
		t.Error("not accepted")
	}
	if in, _ := s.Inbox(a); len(in) != 1 || in[0].Subject != "Troc accepté" {
		t.Errorf("proposer's message: %+v", in)
	}
	if err := s.AcceptTrade(b, id, socialNow.Add(-time.Hour), socialNow, swap); !errors.Is(err, ErrTradeClosed) {
		t.Errorf("second acceptance: %v", err)
	}
}

func TestTradeRefusedLeavesBothUntouched(t *testing.T) {
	s := openTest(t)
	a, b, _ := traders(t, s)
	id, err := s.ProposeTrade(a, b, map[string]int{"bois": 10}, map[string]int{"feuille": 31}, here, socialNow.Add(-time.Hour), socialNow)
	if err != nil {
		t.Fatal(err)
	}
	ra, rb := rawState(t, s, a), rawState(t, s, b)
	if err := s.AcceptTrade(b, id, socialNow.Add(-time.Hour), socialNow, swap); err == nil {
		t.Fatal("accepted without the stock")
	}
	if rawState(t, s, a) != ra || rawState(t, s, b) != rb {
		t.Error("a state changed")
	}
	if tradeState(t, s, id) != TradePending {
		t.Error("the trade is no longer pending")
	}
	if in, _ := s.Inbox(a); len(in) != 0 {
		t.Error("the proposer was notified")
	}
	// no longer friends: refused, nothing written
	s.db.Exec(`DELETE FROM friends`) // below RemoveFriend, which also cancels the trade: the check of AcceptTrade itself
	if err := s.AcceptTrade(b, id, socialNow.Add(-time.Hour), socialNow, func(Trade, *game.State, *game.State) error { return nil }); !errors.Is(err, ErrNotFriend) {
		t.Errorf("not friends: %v", err)
	}
	if tradeState(t, s, id) != TradePending || rawState(t, s, a) != ra {
		t.Error("written although not friends")
	}
}

// 2 proposals sent per day (a cancelled one counts) and 4 trades concluded, sent or received, counted anew at 1:00.
func TestTradesPerDay(t *testing.T) {
	s := openTest(t)
	a, b, _ := traders(t, s)
	cfg := config.Default()
	at := func(d, h, m int) time.Time { return time.Date(2026, 12, d, h, m, 0, 0, cfg.Location) }
	nop := func(Trade, *game.State, *game.State) error { return nil }
	propose := func(from, to int64, now time.Time) int64 {
		t.Helper()
		id, err := s.ProposeTrade(from, to, map[string]int{"bois": 1}, nil, here, game.TradeDayStart(cfg, now), now)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	left := func(uid int64, now time.Time) int {
		t.Helper()
		n, err := s.TradesLeft(uid, game.TradeDayStart(cfg, now))
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	eve, now := at(19, 20, 0), at(20, 20, 0)
	extra := propose(a, b, eve) // of the day before, still pending: a fifth trade to conclude
	if err := s.CancelTrade(a, propose(a, b, now), now); err != nil {
		t.Fatal(err)
	}
	if n := left(a, now); n != 1 {
		t.Errorf("left after a cancelled proposal = %d, want 1", n)
	}
	propose(a, b, now)
	if _, err := s.ProposeTrade(a, b, map[string]int{"bois": 1}, nil, here, game.TradeDayStart(cfg, now), now); !errors.Is(err, ErrTradeQuota) {
		t.Fatalf("3rd proposal: %v", err)
	}
	if n, m := left(a, at(21, 0, 59)), left(a, at(21, 1, 0)); n != 0 || m != 2 {
		t.Errorf("left at 0:59 = %d, at 1:00 = %d", n, m)
	}
	// 4 concluded: two of a, two of b, then the one of the eve is refused to both
	since := game.TradeDayStart(cfg, now)
	if _, err := s.db.Exec(`UPDATE trades SET state = ? WHERE state = ?`, TradePending, "annulee"); err != nil {
		t.Fatal(err)
	}
	propose(b, a, now)
	propose(b, a, now)
	for _, uid := range []int64{a, b} {
		list, err := s.Trades(uid)
		if err != nil {
			t.Fatal(err)
		}
		for _, tr := range list {
			if tr.To == uid && tr.ID != extra {
				if err := s.AcceptTrade(uid, tr.ID, since, now, nop); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if err := s.AcceptTrade(b, extra, since, now, nop); !errors.Is(err, ErrTradeQuota) {
		t.Errorf("5th trade: %v", err)
	}
	if err := s.AcceptTrade(b, extra, game.TradeDayStart(cfg, at(21, 1, 0)), at(21, 1, 0), nop); err != nil {
		t.Errorf("the next day: %v", err)
	}
}

func TestTradeExpiresAfter5Days(t *testing.T) {
	s := openTest(t)
	a, b, _ := traders(t, s)
	id, err := s.ProposeTrade(a, b, map[string]int{"bois": 1}, nil, here, socialNow.Add(-time.Hour), socialNow)
	if err != nil {
		t.Fatal(err)
	}
	j5 := socialNow.Add(5 * 24 * time.Hour)
	if err := s.ExpireTrades(j5.Add(-time.Second)); err != nil || tradeState(t, s, id) != TradePending {
		t.Fatalf("before J+5: %v %s", err, tradeState(t, s, id))
	}
	if err := s.AcceptTrade(b, id, j5.Add(-time.Hour), j5, swap); !errors.Is(err, ErrTradeClosed) {
		t.Errorf("acceptance at J+5: %v", err)
	}
	if err := s.ExpireTrades(j5); err != nil || tradeState(t, s, id) != TradeExpired {
		t.Fatalf("at J+5: %v %s", err, tradeState(t, s, id))
	}
	in, _ := s.Inbox(a)
	if len(in) != 1 || in[0].Body != "Votre proposition de troc a expiré." {
		t.Errorf("proposer's message: %+v", in)
	}
	if err := s.ExpireTrades(j5.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if in, _ := s.Inbox(a); len(in) != 1 {
		t.Error("expired twice")
	}
}

func TestAcceptTradeConcurrent(t *testing.T) {
	s := openTest(t)
	a, b, _ := traders(t, s)
	id, err := s.ProposeTrade(a, b, map[string]int{"bois": 20}, map[string]int{"feuille": 10}, here, socialNow.Add(-time.Hour), socialNow)
	if err != nil {
		t.Fatal(err)
	}
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.AcceptTrade(b, id, socialNow.Add(-time.Hour), socialNow, swap); err == nil {
				ok.Add(1)
			} else if !errors.Is(err, ErrTradeClosed) {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 1 {
		t.Fatalf("%d acceptances", ok.Load())
	}
	sa, _ := s.GetPlayer(a)
	sb, _ := s.GetPlayer(b)
	if sa.Inventory["bois"] != 30 || sb.Inventory["feuille"] != 20 || sb.Inventory["bois"] != 20 || sa.Inventory["feuille"] != 10 {
		t.Fatalf("A %v, B %v", sa.Inventory, sb.Inventory)
	}
}

func TestWithPlayersNoDeadlock(t *testing.T) {
	s := openTest(t)
	a, b, _ := traders(t, s)
	if err := s.WithPlayers(a, a, func(context.Context, *sql.Conn, *game.State, *game.State) error { return nil }); !errors.Is(err, ErrSamePlayer) {
		t.Fatalf("WithPlayers(a, a): %v", err)
	}
	const n = 8 // each commit syncs the WAL: ~80 ms on a ZFS disk, the 5 s bound only detects a deadlock
	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		bump := func(st *game.State) { st.Inventory["compteur"]++ }
		for range n {
			wg.Add(3)
			go func() {
				defer wg.Done()
				if err := s.WithPlayers(a, b, func(_ context.Context, _ *sql.Conn, sa, sb *game.State) error { bump(sa); bump(sb); return nil }); err != nil {
					t.Error(err)
				}
			}()
			go func() {
				defer wg.Done()
				if err := s.WithPlayers(b, a, func(_ context.Context, _ *sql.Conn, sb, sa *game.State) error { bump(sa); bump(sb); return nil }); err != nil {
					t.Error(err)
				}
			}()
			go func() { // a gathering of A at the same time
				defer wg.Done()
				if err := s.WithPlayer(a, func(st *game.State) error { bump(st); return nil }); err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("deadlock")
	}
	sa, _ := s.GetPlayer(a)
	sb, _ := s.GetPlayer(b)
	if sa.Inventory["compteur"] != 3*n || sb.Inventory["compteur"] != 2*n {
		t.Fatalf("lost updates: A %d, B %d", sa.Inventory["compteur"], sb.Inventory["compteur"])
	}
}
