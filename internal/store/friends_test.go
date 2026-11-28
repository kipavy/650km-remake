package store

import (
	"errors"
	"testing"
)

func countRows(t *testing.T, s *Store, q string, args ...any) int {
	t.Helper()
	var n int
	if err := s.db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestInviteAcceptCreatesBothSides(t *testing.T) {
	s := openTest(t)
	a := registerUser(t, s, "Robinson", "vendredi")
	b := registerUser(t, s, "Vendredi", "robinson")
	id, err := s.Invite(a, b, 3, socialNow)
	if err != nil {
		t.Fatal(err)
	}
	in, _ := s.Inbox(b)
	if len(in) != 1 || in[0].Kind != KindInvite || in[0].RefID != id || in[0].FromID != 0 {
		t.Fatalf("invitation message: %+v", in)
	}
	if invs, _ := s.Invitations(b); len(invs) != 1 || invs[0].FromLogin != "Robinson" {
		t.Fatalf("Invitations(B): %+v", invs)
	}
	if err := s.AcceptInvite(a, id, 3, 3, socialNow); !errors.Is(err, ErrNoInvite) {
		t.Fatalf("the sender accepts his own invitation: %v", err)
	}
	if err := s.AcceptInvite(b, id, 3, 3, socialNow); err != nil {
		t.Fatal(err)
	}
	for _, p := range [][2]int64{{a, b}, {b, a}} {
		fs, err := s.Friends(p[0], 0)
		if err != nil || len(fs) != 1 || fs[0].ID != p[1] || fs[0].Stars != 0 {
			t.Errorf("Nouveau of %d: %+v, %v", p[0], fs, err)
		}
	}
	if n := countRows(t, s, `SELECT COUNT(*) FROM friend_invites`); n != 0 {
		t.Errorf("%d invitations left", n)
	}
	if in, _ := s.Inbox(b); len(in) != 0 {
		t.Errorf("invitation message left: %+v", in)
	}
}

func TestInviteRefusedWhenFull(t *testing.T) {
	s := openTest(t)
	a := registerUser(t, s, "Robinson", "vendredi")
	b := registerUser(t, s, "Vendredi", "robinson")
	var others []int64
	for _, l := range []string{"Crusoe", "Selkirk", "Gulliver"} {
		others = append(others, registerUser(t, s, l, "motdepasse"))
	}
	id, err := s.Invite(a, b, 3, socialNow)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range others { // B at 3/3
		befriend(t, s, o, b)
	}
	if err := s.AcceptInvite(b, id, 3, 3, socialNow); !errors.Is(err, ErrFriendsFull) {
		t.Fatalf("B at 3/3 accepts: %v", err)
	}
	if ok, _ := s.AreFriends(a, b); ok {
		t.Fatal("friendship created")
	}
	// A at 3/3 cannot invite, and cannot be accepted
	c := registerUser(t, s, "Defoe", "motdepasse")
	idc, err := s.Invite(a, c, 3, socialNow)
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range others {
		befriend(t, s, a, o)
	}
	d := registerUser(t, s, "Swift", "motdepasse")
	if _, err := s.Invite(a, d, 3, socialNow); !errors.Is(err, ErrFriendsFull) {
		t.Fatalf("A at 3/3 invites: %v", err)
	}
	if err := s.AcceptInvite(c, idc, 3, 3, socialNow); !errors.Is(err, ErrOtherFull) {
		t.Fatalf("accepting A at 3/3: %v", err)
	}
	if n := countRows(t, s, `SELECT COUNT(*) FROM friends WHERE owner IN (?, ?) AND friend IN (?, ?, ?)`, c, d, a, b, c); n != 0 {
		t.Errorf("%d friends rows created", n)
	}
}

func TestBlacklistBlocksInviteAndMessage(t *testing.T) {
	s := openTest(t)
	a := registerUser(t, s, "Robinson", "vendredi")
	c := registerUser(t, s, "Crusoe", "naufrage")
	befriend(t, s, a, c)
	if err := s.AddBlacklist(a, c, socialNow); err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.AreFriends(a, c); ok {
		t.Error("blacklisting a friend kept the friendship")
	}
	if _, err := s.Invite(c, a, 3, socialNow); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("C invites A: %v", err)
	}
	if _, err := s.SendMessage(c, a, "x", "x", socialNow); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("C writes to A: %v", err)
	}
	if _, err := s.Invite(a, c, 3, socialNow); !errors.Is(err, ErrBlacklisted) {
		t.Errorf("A invites C in his own blacklist: %v", err)
	}
	if bl, _ := s.Blacklist(a); len(bl) != 1 || bl[0].Login != "Crusoe" {
		t.Errorf("Blacklist(A): %+v", bl)
	}
	if err := s.Unblacklist(a, c); err != nil {
		t.Fatal(err)
	}
	if err := s.Unblacklist(a, c); !errors.Is(err, ErrNotBlacklisted) {
		t.Errorf("second Unblacklist: %v", err)
	}
	if _, err := s.Invite(c, a, 3, socialNow); err != nil {
		t.Errorf("C invites A after: %v", err)
	}
	// a message needs a friendship
	b := registerUser(t, s, "Vendredi", "robinson")
	if _, err := s.SendMessage(a, b, "x", "x", socialNow); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("message to a stranger: %v", err)
	}
	// blacklist from an invitation
	id, _ := s.Invite(b, a, 3, socialNow)
	if from, err := s.BlacklistFromInvite(a, id, socialNow); err != nil || from != b {
		t.Fatalf("BlacklistFromInvite: %d, %v", from, err)
	}
	if _, err := s.Invite(b, a, 3, socialNow); !errors.Is(err, ErrNotAllowed) {
		t.Errorf("B invites A again: %v", err)
	}
}

func TestRemoveFriendBothSides(t *testing.T) {
	s := openTest(t)
	a, b, c := trio(t, s)
	if err := s.RemoveFriend(c, a); !errors.Is(err, ErrNotFriend) {
		t.Errorf("C removes A: %v", err)
	}
	if err := s.RemoveFriend(b, a); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, s, `SELECT COUNT(*) FROM friends`); n != 0 {
		t.Errorf("%d rows left", n)
	}
}

func TestSetStarsBounds(t *testing.T) {
	s := openTest(t)
	a, b, c := trio(t, s)
	if err := s.SetStars(a, b, 6); !errors.Is(err, ErrBadStars) {
		t.Errorf("6 stars: %v", err)
	}
	if err := s.SetStars(a, b, -1); !errors.Is(err, ErrBadStars) {
		t.Errorf("-1 star: %v", err)
	}
	if err := s.SetStars(a, c, 3); !errors.Is(err, ErrNotFriend) {
		t.Errorf("not a friend: %v", err)
	}
	if err := s.SetStars(a, b, 5); err != nil {
		t.Fatal(err)
	}
	if fs, _ := s.Friends(a, 5); len(fs) != 1 {
		t.Errorf("5 étoiles of A: %+v", fs)
	}
	if fs, _ := s.Friends(b, 0); len(fs) != 1 {
		t.Errorf("B's rank of A changed: %+v", fs)
	}
}

func TestFindFriendCaseInsensitive(t *testing.T) {
	s := openTest(t)
	a := registerUser(t, s, "Robinson", "vendredi")
	id, login, err := s.FindByLogin("robinson")
	if err != nil || id != a || login != "Robinson" {
		t.Fatalf("FindByLogin: %d %q %v", id, login, err)
	}
	if _, _, err := s.FindByLogin("Vendredi"); !errors.Is(err, ErrNoUser) {
		t.Errorf("unknown: %v", err)
	}
}

func TestInviteRules(t *testing.T) {
	s := openTest(t)
	a, b, c := trio(t, s)
	if _, err := s.Invite(a, a, 3, socialNow); !errors.Is(err, ErrSelf) {
		t.Errorf("self: %v", err)
	}
	if _, err := s.Invite(a, b, 3, socialNow); !errors.Is(err, ErrAlreadyFriends) {
		t.Errorf("already friends: %v", err)
	}
	if _, err := s.Invite(a, 999, 3, socialNow); !errors.Is(err, ErrNoUser) {
		t.Errorf("nobody: %v", err)
	}
	if _, err := s.Invite(a, c, 3, socialNow); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Invite(a, c, 3, socialNow); !errors.Is(err, ErrAlreadyInvited) {
		t.Errorf("twice: %v", err)
	}
	invs, _ := s.Invitations(c)
	if err := s.RefuseInvite(b, invs[0].ID); !errors.Is(err, ErrNoInvite) {
		t.Errorf("B refuses C's invitation: %v", err)
	}
	if err := s.RefuseInvite(c, invs[0].ID); err != nil {
		t.Fatal(err)
	}
	if in, _ := s.Inbox(c); len(in) != 0 {
		t.Errorf("refused invitation message left: %+v", in)
	}
}
