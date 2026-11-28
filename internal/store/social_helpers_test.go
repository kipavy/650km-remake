package store

import "testing"

// befriend makes a and b friends.
func befriend(t *testing.T, s *Store, a, b int64) {
	t.Helper()
	id, err := s.Invite(a, b, 300, socialNow)
	if err != nil {
		t.Fatalf("Invite: %v", err)
	}
	if err := s.AcceptInvite(b, id, 300, 300, socialNow); err != nil {
		t.Fatalf("AcceptInvite: %v", err)
	}
}
