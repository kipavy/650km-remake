package store

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"unicode/utf8"
)

// MaxInviteNote is the longest note of an invitation, in characters.
const MaxInviteNote = 60

// MaxInviteUses is the largest finite number of uses of an invitation (0 means unlimited).
const MaxInviteUses = 1000

var (
	ErrNoteTooLong = errors.New("store: invite note longer than 60 characters")
	ErrInviteUses  = errors.New("store: invite uses out of range")
)

// CreateInviteNote creates a single-use invitation for the admin `by` with an optional note, and audits it in the
// same transaction.
func (s *Store) CreateInviteNote(by int64, note string) (string, error) {
	return s.CreateInviteUses(by, note, 1)
}

// CreateInviteUses is CreateInviteNote for an invitation usable maxUses times (0 = unlimited).
func (s *Store) CreateInviteUses(by int64, note string, maxUses int) (string, error) {
	if utf8.RuneCountInString(note) > MaxInviteNote {
		return "", ErrNoteTooLong
	}
	if maxUses < 0 || maxUses > MaxInviteUses {
		return "", ErrInviteUses
	}
	var code string
	err := s.immediate(func(ctx context.Context, c *sql.Conn) error {
		for range 5 {
			k, err := randomInvite()
			if err != nil {
				return err
			}
			now := s.now()
			res, err := c.ExecContext(ctx, `INSERT OR IGNORE INTO invites(code, created_by, created_at, note, max_uses) VALUES(?, ?, ?, ?, ?)`,
				k, by, now.Unix(), sql.NullString{String: note, Valid: note != ""}, maxUses)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 1 {
				code = k
				return insertAudit(ctx, c, now, by, 0, AuditInviteCreate, map[string]string{"code": k, "note": note, "max_uses": strconv.Itoa(maxUses)})
			}
		}
		return errors.New("store: could not generate a unique invite code")
	})
	return code, err
}

// RevokeInvite revokes an invitation that can still be used, and audits it. An exhausted, already revoked or unknown code gives
// ErrInviteInvalid and changes nothing.
func (s *Store) RevokeInvite(code string, by int64) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		now := s.now()
		res, err := c.ExecContext(ctx, `UPDATE invites SET revoked_at = ? WHERE code = ? AND revoked_at IS NULL AND (max_uses = 0 OR uses < max_uses)`,
			now.Unix(), code)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return ErrInviteInvalid
		}
		return insertAudit(ctx, c, now, by, 0, AuditInviteRevoke, map[string]string{"code": code})
	})
}
