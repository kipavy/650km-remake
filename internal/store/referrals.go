package store

import (
	"database/sql"
	"errors"
	"time"
)

// Referrals (parrainage.html of the retro, 2026-12): who brought whom. The rewards are in the states of the players
// (game.State.Referral), so that they are paid in the transaction that records them.
func init() {
	register("5-005-referrals", `
CREATE TABLE referrals (
	filleul_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	parrain_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	created_at INTEGER NOT NULL,
	CHECK (filleul_id <> parrain_id)
);
CREATE INDEX referrals_parrain ON referrals(parrain_id, created_at);
`)
}

// Referral is one filleul as its parrain sees it. Level is State.Level, 0 before the first page of the game.
type Referral struct {
	ID          int64
	Login       string
	Created     time.Time
	Level, Days int // Days: climbs of the mountain (game.Presence.Total)
}

// SetReferrer makes the account called parrain the referrer of the new account uid. It reports false, without an
// error, when there is no such account, when it is uid itself, or when uid has a referrer already.
func (s *Store) SetReferrer(uid int64, parrain string) (bool, error) {
	res, err := s.db.Exec(`INSERT OR IGNORE INTO referrals(filleul_id, parrain_id, created_at)
		SELECT ?, id, ? FROM users WHERE login = ? AND id <> ?`, uid, s.now().Unix(), parrain, uid)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// Referrals lists the filleuls of uid, oldest first.
func (s *Store) Referrals(uid int64) ([]Referral, error) {
	rows, err := s.db.Query(`SELECT u.id, u.login, r.created_at,
			COALESCE(json_extract(p.state_json, '$.Level'), 0), COALESCE(json_extract(p.state_json, '$.Presence.Total'), 0)
		FROM referrals r JOIN users u ON u.id = r.filleul_id LEFT JOIN players p ON p.user_id = u.id
		WHERE r.parrain_id = ? ORDER BY r.created_at, u.id`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Referral
	for rows.Next() {
		var r Referral
		var at int64
		if err := rows.Scan(&r.ID, &r.Login, &at, &r.Level, &r.Days); err != nil {
			return nil, err
		}
		r.Created = time.Unix(at, 0)
		out = append(out, r)
	}
	return out, rows.Err()
}

// Referrer is the login of the parrain of uid, "" without one.
func (s *Store) Referrer(uid int64) (string, error) {
	var login string
	err := s.db.QueryRow(`SELECT u.login FROM referrals r JOIN users u ON u.id = r.parrain_id WHERE r.filleul_id = ?`, uid).Scan(&login)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return login, err
}

// ReferredSince reports whether one of a and b is the filleul of the other since a moment after since.
func (s *Store) ReferredSince(a, b int64, since time.Time) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM referrals WHERE created_at > ? AND ((filleul_id = ? AND parrain_id = ?) OR (filleul_id = ? AND parrain_id = ?))`,
		since.Unix(), a, b, b, a).Scan(&n)
	return n > 0, err
}
