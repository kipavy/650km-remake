package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
)

// ErrMotif refuses a correction without a reason of 3 to 200 characters.
var ErrMotif = errors.New("store: the motif must be 3 to 200 characters")

// CorrectPlayer fixes a player's state for the admin adminID: in the player's lock and one immediate transaction,
// Repair, Advance to now, fn, then the state and the player.correct audit line ({motif, diff}) are written together.
// A refusal of fn, or a failed audit insert, leaves the stored state unchanged.
func (s *Store) CorrectPlayer(uid, adminID int64, motif string, c *content.Content, cfg config.Config, now time.Time,
	fn func(*game.State) (map[string][2]any, error)) error {
	motif = strings.TrimSpace(motif)
	if n := utf8.RuneCountInString(motif); n < 3 || n > 200 {
		return ErrMotif
	}
	m := s.userLock(uid)
	m.Lock()
	defer m.Unlock()
	return s.immediate(func(ctx context.Context, conn *sql.Conn) error {
		var raw string
		err := conn.QueryRowContext(ctx, `SELECT state_json FROM players WHERE user_id = ?`, uid).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNoPlayer
		}
		if err != nil {
			return err
		}
		st, err := decodeState(raw)
		if err != nil {
			return err
		}
		game.Repair(st, c)
		game.Advance(st, c, cfg, now)
		diff, err := fn(st)
		if err != nil {
			return err
		}
		out, err := json.Marshal(st)
		if err != nil {
			return err
		}
		at := s.now()
		if _, err := conn.ExecContext(ctx, `UPDATE players SET state_json = ?, updated_at = ? WHERE user_id = ?`,
			string(out), at.Unix(), uid); err != nil {
			return err
		}
		return insertAudit(ctx, conn, at, adminID, uid, AuditPlayerFix, map[string]any{"motif": motif, "diff": diff})
	})
}

// RawPlayerState returns the stored JSON of a player's state as is (for unreadable states).
func (s *Store) RawPlayerState(uid int64) (string, error) {
	var raw string
	err := s.db.QueryRow(`SELECT state_json FROM players WHERE user_id = ?`, uid).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNoPlayer
	}
	return raw, err
}
