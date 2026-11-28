package store

import (
	"errors"
	"testing"
	"time"

	"km650/internal/game"
)

var socialNow = time.Date(2026, 11, 21, 17, 32, 56, 0, time.UTC)

// trio registers Robinson, Vendredi and Crusoe; Robinson and Vendredi are friends.
func trio(t *testing.T, s *Store) (a, b, c int64) {
	t.Helper()
	a = registerUser(t, s, "Robinson", "vendredi")
	b = registerUser(t, s, "Vendredi", "robinson")
	c = registerUser(t, s, "Crusoe", "naufrage")
	befriend(t, s, a, b)
	return
}

func TestSendAndReadMessage(t *testing.T) {
	s := openTest(t)
	a, b, _ := trio(t, s)
	id, err := s.SendMessage(a, b, "Bonjour", "Il fait beau.", socialNow)
	if err != nil {
		t.Fatal(err)
	}
	in, err := s.Inbox(b)
	if err != nil || len(in) != 1 || in[0].ID != id || in[0].Read || in[0].From != "Robinson" || in[0].Subject != "Bonjour" {
		t.Fatalf("inbox of B: %+v, %v", in, err)
	}
	out, err := s.Outbox(a)
	if err != nil || len(out) != 1 || out[0].To != "Vendredi" {
		t.Fatalf("outbox of A: %+v, %v", out, err)
	}
	if in, _ := s.Inbox(a); len(in) != 0 {
		t.Errorf("inbox of A: %+v", in)
	}
	if err := s.MarkRead(b, id, socialNow); err != nil {
		t.Fatal(err)
	}
	if m, err := s.Message(b, id); err != nil || !m.Read || m.Body != "Il fait beau." {
		t.Fatalf("after reading: %+v, %v", m, err)
	}
	if n, _ := s.BoxCount(b); n != 1 {
		t.Errorf("BoxCount(B) = %d", n)
	}
}

func TestInboxCap50(t *testing.T) {
	s := openTest(t)
	a, b, _ := trio(t, s)
	for i := range game.MessageBoxCap {
		if _, err := s.SendMessage(a, b, "n", "x", socialNow.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("message %d: %v", i+1, err)
		}
	}
	if _, err := s.SendMessage(a, b, "n", "x", socialNow); !errors.Is(err, ErrBoxFull) {
		t.Fatalf("51st message: %v", err)
	}
	if err := s.Notify(b, KindSystem, 0, "Info", "x", socialNow); err != nil {
		t.Fatalf("Notify to a full box: %v", err)
	}
	if n, _ := s.BoxCount(b); n != game.MessageBoxCap {
		t.Fatalf("BoxCount = %d", n)
	}
}

func TestMessageOwnership(t *testing.T) {
	s := openTest(t)
	a, b, c := trio(t, s)
	id, err := s.SendMessage(a, b, "Secret", "x", socialNow)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Message(c, id); !errors.Is(err, ErrNoMessage) {
		t.Errorf("C reads: %v", err)
	}
	if _, err := s.Message(c, id+100); !errors.Is(err, ErrNoMessage) {
		t.Errorf("unknown id: %v", err)
	}
	if err := s.DeleteMessage(c, id); !errors.Is(err, ErrNoMessage) {
		t.Errorf("C deletes: %v", err)
	}
	if err := s.DeleteMessage(c, id+100); !errors.Is(err, ErrNoMessage) {
		t.Errorf("C deletes an unknown id: %v", err)
	}
	if err := s.MarkRead(c, id, socialNow); err != nil {
		t.Fatal(err)
	}
	if m, _ := s.Message(b, id); m.Read {
		t.Error("C marked B's message read")
	}
}

func TestDeleteBothSides(t *testing.T) {
	s := openTest(t)
	a, b, _ := trio(t, s)
	id1, _ := s.SendMessage(a, b, "un", "x", socialNow)
	id2, _ := s.SendMessage(a, b, "deux", "x", socialNow)
	if err := s.DeleteMessage(a, id1); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteMessage(b, id1); err != nil {
		t.Fatal(err)
	}
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM messages WHERE id = ?`, id1).Scan(&n)
	if n != 0 {
		t.Error("row deleted by both sides is still there")
	}
	if err := s.DeleteMessage(b, id2); err != nil {
		t.Fatal(err)
	}
	if out, _ := s.Outbox(a); len(out) != 1 || out[0].ID != id2 {
		t.Errorf("outbox of A after B deleted: %+v", out)
	}
	if in, _ := s.Inbox(b); len(in) != 0 {
		t.Errorf("inbox of B: %+v", in)
	}
	if err := s.DeleteMessage(b, id2); !errors.Is(err, ErrNoMessage) {
		t.Errorf("second delete: %v", err)
	}
	// an automatic message goes when its recipient deletes it
	s.Notify(b, KindSystem, 0, "Info", "x", socialNow)
	in, _ := s.Inbox(b)
	if err := s.DeleteMessage(b, in[0].ID); err != nil {
		t.Fatal(err)
	}
	s.db.QueryRow(`SELECT COUNT(*) FROM messages WHERE from_uid IS NULL`).Scan(&n)
	if n != 0 {
		t.Error("deleted automatic message is still there")
	}
}

func TestSendMessageRefused(t *testing.T) {
	s := openTest(t)
	a, _, _ := trio(t, s)
	if _, err := s.SendMessage(a, a, "x", "x", socialNow); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("to oneself: %v", err)
	}
	if _, err := s.SendMessage(a, 999, "x", "x", socialNow); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("to nobody: %v", err)
	}
}
