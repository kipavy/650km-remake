package store

import (
	"errors"
	"testing"
)

func TestOptionsToggle(t *testing.T) {
	s := openTest(t)
	a := registerUser(t, s, "Robinson", "vendredi")
	if o, err := s.Options(a); err != nil || o != (UserOptions{}) {
		t.Fatalf("default: %+v %v", o, err)
	}
	for _, name := range []string{"flash", "bulles", "amitie", "moderne"} {
		if on, err := s.ToggleOption(a, name); err != nil || !on {
			t.Fatalf("%s on: %v %v", name, on, err)
		}
	}
	if o, _ := s.Options(a); o != (UserOptions{NoFlash: true, NoBulles: true, BlockInvites: true, Modern: true}) {
		t.Errorf("all on: %+v", o)
	}
	if on, err := s.ToggleOption(a, "bulles"); err != nil || on {
		t.Fatalf("bulles off: %v %v", on, err)
	}
	if o, _ := s.Options(a); o != (UserOptions{NoFlash: true, BlockInvites: true, Modern: true}) {
		t.Errorf("after: %+v", o)
	}
	if _, err := s.ToggleOption(a, "no_flash = 0, is_admin"); !errors.Is(err, ErrUnknownOption) {
		t.Errorf("unknown: %v", err)
	}
}

func TestBlockInvitesOption(t *testing.T) {
	s := openTest(t)
	a := registerUser(t, s, "Robinson", "vendredi")
	b := registerUser(t, s, "Vendredi", "robinson")
	s.ToggleOption(b, "amitie")
	if _, err := s.Invite(a, b, 3, socialNow); !errors.Is(err, ErrNotAllowed) {
		t.Fatalf("A invites B: %v", err)
	}
	if _, err := s.Invite(b, a, 3, socialNow); err != nil {
		t.Fatalf("B invites A: %v", err)
	}
}

func TestChangePassword(t *testing.T) {
	s := openTest(t)
	a := registerUser(t, s, "Robinson", "vendredi")
	keep, _, _ := s.NewSession(a, false)
	other, _, _ := s.NewSession(a, true)
	var hash string
	s.db.QueryRow(`SELECT pass_hash FROM users WHERE id = ?`, a).Scan(&hash)
	if err := s.ChangePassword(a, "mauvais", "nouveau-mdp", keep); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("bad old password: %v", err)
	}
	if err := s.ChangePassword(a, "vendredi", "court", keep); !errors.Is(err, ErrPasswordTooShort) {
		t.Fatalf("short: %v", err)
	}
	var after string
	s.db.QueryRow(`SELECT pass_hash FROM users WHERE id = ?`, a).Scan(&after)
	if after != hash {
		t.Fatal("hash changed by a refusal")
	}
	if err := s.ChangePassword(a, "vendredi", "nouveau-mdp", keep); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate("Robinson", "nouveau-mdp"); err != nil {
		t.Errorf("new password: %v", err)
	}
	if _, err := s.Authenticate("Robinson", "vendredi"); !errors.Is(err, ErrBadCredentials) {
		t.Errorf("old password: %v", err)
	}
	if _, err := s.SessionUser(keep); err != nil {
		t.Errorf("current session: %v", err)
	}
	if _, err := s.SessionUser(other); !errors.Is(err, ErrNoSession) {
		t.Errorf("other session: %v", err)
	}
}

func TestDeleteUserCascades(t *testing.T) {
	s := openTest(t)
	a, b, c := traders(t, s)
	befriend(t, s, b, c)
	if _, err := s.SendMessage(b, a, "Adieu", "x", socialNow); err != nil {
		t.Fatal(err)
	}
	s.SendMessage(a, b, "Salut", "x", socialNow)
	if _, err := s.ProposeTrade(a, b, map[string]int{"bois": 1}, nil, here, socialNow.Add(-1), socialNow); err != nil {
		t.Fatal(err)
	}
	s.AddBlacklist(b, registerUser(t, s, "Selkirk", "motdepasse"), socialNow)
	s.ToggleOption(b, "flash")
	s.NewSession(b, false)
	d := registerUser(t, s, "Gulliver", "motdepasse")
	s.Invite(d, b, 3, socialNow)
	if err := s.DeleteUser(b); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`SELECT COUNT(*) FROM friends WHERE owner = ? OR friend = ?`,
		`SELECT COUNT(*) FROM friend_invites WHERE from_uid = ? OR to_uid = ?`,
		`SELECT COUNT(*) FROM blacklist WHERE owner = ? OR blocked = ?`,
		`SELECT COUNT(*) FROM trades WHERE from_uid = ? OR to_uid = ?`,
		`SELECT COUNT(*) FROM messages WHERE to_uid = ? OR from_uid = ?`,
		`SELECT COUNT(*) FROM user_options WHERE user_id = ? OR user_id = ?`,
		`SELECT COUNT(*) FROM sessions WHERE user_id = ? OR user_id = ?`,
		`SELECT COUNT(*) FROM players WHERE user_id = ? OR user_id = ?`,
	} {
		if n := countRows(t, s, q, b, b); n != 0 {
			t.Errorf("%s: %d rows", q, n)
		}
	}
	in, _ := s.Inbox(a)
	if len(in) != 1 || in[0].Subject != "Adieu" || in[0].FromID != 0 || in[0].Kind != KindPlayer {
		t.Fatalf("A's inbox: %+v", in)
	}
	if _, err := s.Authenticate("Vendredi", "robinson"); !errors.Is(err, ErrBadCredentials) {
		t.Errorf("B logs in: %v", err)
	}
	if err := s.DeleteUser(b); !errors.Is(err, ErrNoUser) {
		t.Errorf("twice: %v", err)
	}
	if ok, _ := s.AreFriends(a, c); ok {
		t.Error("unrelated friendship")
	}
}
