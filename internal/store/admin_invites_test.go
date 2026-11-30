package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestRevokeInvite(t *testing.T) {
	s := openTest(t)
	code, err := s.CreateInviteNote(1, "pour Paul")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RevokeInvite(code, 1); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := s.Register("Paul", "secret1", code, ""); !errors.Is(err, ErrInviteInvalid) {
		t.Errorf("register with a revoked code: %v, want ErrInviteInvalid", err)
	}
	if err := s.RevokeInvite(code, 1); !errors.Is(err, ErrInviteInvalid) {
		t.Errorf("second revoke: %v, want ErrInviteInvalid", err)
	}
	if err := s.RevokeInvite("INCONNU", 1); !errors.Is(err, ErrInviteInvalid) {
		t.Errorf("unknown code: %v, want ErrInviteInvalid", err)
	}
	invs, err := s.ListInvites()
	if err != nil || len(invs) != 1 {
		t.Fatalf("invites %v, %v", invs, err)
	}
	if invs[0].Note != "pour Paul" || invs[0].RevokedAt.IsZero() {
		t.Errorf("listed invite %+v", invs[0])
	}
}

func TestRevokeUsedInviteRefused(t *testing.T) {
	s := openTest(t)
	code, err := s.CreateInviteNote(1, "")
	if err != nil {
		t.Fatal(err)
	}
	uid, err := s.Register("Paul", "secret1", code, "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RevokeInvite(code, 1); !errors.Is(err, ErrInviteInvalid) {
		t.Errorf("revoke of a used invite: %v", err)
	}
	invs, _ := s.ListInvites()
	if len(invs) != 1 || invs[0].UsedBy != uid || !invs[0].RevokedAt.IsZero() {
		t.Errorf("used invite changed: %+v", invs)
	}
}

func TestCreateInviteNoteTooLong(t *testing.T) {
	s := openTest(t)
	if _, err := s.CreateInviteNote(1, strings.Repeat("é", 61)); !errors.Is(err, ErrNoteTooLong) {
		t.Errorf("61-char note: %v", err)
	}
	if _, err := s.CreateInviteNote(1, strings.Repeat("é", 60)); err != nil {
		t.Errorf("60-char note: %v", err)
	}
}

func TestInviteAudited(t *testing.T) {
	s := openTest(t)
	code, err := s.CreateInviteNote(42, "pour Paul")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RevokeInvite(code, 42); err != nil {
		t.Fatal(err)
	}
	if err := s.RevokeInvite(code, 42); err == nil {
		t.Fatal("second revoke accepted")
	}
	lines, err := s.ListAudit(0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("%d audit lines, want 2: %+v", len(lines), lines)
	}
	// newest first
	if lines[0].Kind != "invite.revoke" || lines[1].Kind != "invite.create" {
		t.Errorf("kinds %q, %q", lines[0].Kind, lines[1].Kind)
	}
	for _, l := range lines {
		if l.AdminID != 42 || !strings.Contains(l.Detail, code) {
			t.Errorf("line %+v", l)
		}
	}
}

func TestAdminSchemaMigratesOldDB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(oldSchema + `INSERT INTO invites (code, created_by, created_at) VALUES ('ANCIENCODE23', 0, 1);`); err != nil {
		t.Fatal(err)
	}
	raw.Close()
	s, err := Open(path)
	if err != nil {
		t.Fatalf("old database does not open: %v", err)
	}
	defer s.Close()
	if !tableExists(t, s, "admin_audit") {
		t.Error("admin_audit missing")
	}
	invs, err := s.ListInvites()
	if err != nil || len(invs) != 1 || invs[0].Note != "" || !invs[0].RevokedAt.IsZero() {
		t.Fatalf("old invite %+v, %v", invs, err)
	}
	if _, err := s.Register("Nouveau", "secret1", "ANCIENCODE23", ""); err != nil {
		t.Errorf("old invite no longer valid: %v", err)
	}
	// reopening applies nothing twice
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	s2.Close()
}

func TestMultiUseInvite(t *testing.T) {
	s := openTest(t)
	code, err := s.CreateInviteUses(1, "amis", 2)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Register("Paul", "secret1", code, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Register("Marie", "secret1", code, ""); err != nil {
		t.Fatalf("second use: %v", err)
	}
	if _, err := s.Register("Jean", "secret1", code, ""); !errors.Is(err, ErrInviteInvalid) {
		t.Errorf("third use: %v, want ErrInviteInvalid", err)
	}
	invs, _ := s.ListInvites()
	if len(invs) != 1 || invs[0].Uses != 2 || invs[0].MaxUses != 2 || !invs[0].Exhausted() || invs[0].UsedBy != a ||
		strings.Join(invs[0].Logins, ",") != "Paul,Marie" {
		t.Errorf("listed %+v", invs)
	}
	if err := s.RevokeInvite(code, 1); !errors.Is(err, ErrInviteInvalid) {
		t.Errorf("revoke of an exhausted invite: %v", err)
	}
}

func TestUnlimitedInvite(t *testing.T) {
	s := openTest(t)
	code, err := s.CreateInviteUses(1, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range []string{"Paul", "Marie", "Jean", "Lucie"} {
		if _, err := s.Register(l, "secret1", code, ""); err != nil {
			t.Fatalf("%s: %v", l, err)
		}
	}
	if err := s.RevokeInvite(code, 1); err != nil {
		t.Fatalf("revoke of a used unlimited invite: %v", err)
	}
	if _, err := s.Register("Luc", "secret1", code, ""); !errors.Is(err, ErrInviteInvalid) {
		t.Errorf("after revocation: %v", err)
	}
	invs, _ := s.ListInvites()
	if invs[0].Uses != 4 || invs[0].Exhausted() || len(invs[0].Logins) != 4 {
		t.Errorf("listed %+v", invs[0])
	}
	for _, n := range []int{-1, MaxInviteUses + 1} {
		if _, err := s.CreateInviteUses(1, "", n); !errors.Is(err, ErrInviteUses) {
			t.Errorf("uses %d: %v", n, err)
		}
	}
}
