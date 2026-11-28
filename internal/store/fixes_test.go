package store

import (
	"testing"
	"time"
)

func TestEndOfFriendshipCancelsTrades(t *testing.T) {
	for name, end := range map[string]func(s *Store, a, b int64) error{
		"remove":    func(s *Store, a, b int64) error { return s.RemoveFriend(b, a) },
		"blacklist": func(s *Store, a, b int64) error { return s.AddBlacklist(b, a, socialNow) },
	} {
		s := openTest(t)
		a, b, c := traders(t, s)
		befriend(t, s, a, c)
		since := socialNow.Add(-time.Hour)
		ab, _ := s.ProposeTrade(a, b, map[string]int{"bois": 1}, nil, here, since, socialNow)
		ac, _ := s.ProposeTrade(a, c, map[string]int{"bois": 1}, nil, here, since, socialNow)
		if err := end(s, a, b); err != nil {
			t.Fatal(err)
		}
		if st := tradeState(t, s, ab); st != TradeCancelled {
			t.Errorf("%s: trade A→B %s", name, st)
		}
		if st := tradeState(t, s, ac); st != TradePending {
			t.Errorf("%s: trade A→C %s", name, st)
		}
	}
}

func TestDeleteUserDropsMessagesGoneToRecipient(t *testing.T) {
	s := openTest(t)
	a, b, _ := trio(t, s)
	kept, _ := s.SendMessage(b, a, "garde", "x", socialNow)
	gone, _ := s.SendMessage(b, a, "jeté", "x", socialNow)
	if err := s.DeleteMessage(a, gone); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(b); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, s, `SELECT COUNT(*) FROM messages WHERE id = ?`, gone); n != 0 {
		t.Error("message deleted by its recipient left behind")
	}
	if _, err := s.Message(a, kept); err != nil {
		t.Errorf("kept message: %v", err)
	}
}

func TestExpireTradesNothingToDo(t *testing.T) {
	s := openTest(t)
	if err := s.ExpireTrades(socialNow); err != nil {
		t.Fatal(err)
	}
}
