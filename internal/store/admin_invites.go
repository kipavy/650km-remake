package store

import (
	"context"
	"database/sql"
	"errors"
	"unicode/utf8"
)

// MaxInviteNote is the longest note of an invitation, in characters.
const MaxInviteNote = 60

var ErrNoteTooLong = errors.New("store: invite note longer than 60 characters")

// CreateInviteNote creates an invitation for the admin `by` with an optional note, and audits it in the same
// transaction.
func (s *Store) CreateInviteNote(by int64, note string) (string, error) {
	if utf8.RuneCountInString(note) > MaxInviteNote {
		return "", ErrNoteTooLong
	}
	var code string
	err := s.immediate(func(ctx context.Context, c *sql.Conn) error {
		for range 5 {
			k, err := randomInvite()
			if err != nil {
				return err
			}
			now := s.now()
			res, err := c.ExecContext(ctx, `INSERT OR IGNORE INTO invites(code, created_by, created_at, note) VALUES(?, ?, ?, ?)`,
				k, by, now.Unix(), sql.NullString{String: note, Valid: note != ""})
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 1 {
				code = k
				return insertAudit(ctx, c, now, by, 0, AuditInviteCreate, map[string]string{"code": k, "note": note})
			}
		}
		return errors.New("store: could not generate a unique invite code")
	})
	return code, err
}

// RevokeInvite revokes a free invitation and audits it. A used, already revoked or unknown code gives
// ErrInviteInvalid and changes nothing.
func (s *Store) RevokeInvite(code string, by int64) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		now := s.now()
		res, err := c.ExecContext(ctx, `UPDATE invites SET revoked_at = ? WHERE code = ? AND used_by IS NULL AND revoked_at IS NULL`,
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
