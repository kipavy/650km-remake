package store

import (
	"time"

	"km650/internal/game"
)

// The scores of the contests ranked between players (game/contest.go). The lots are in the states.
func init() {
	register("5-006-contest_scores", `
CREATE TABLE contest_scores (
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	contest TEXT NOT NULL,
	period  TEXT NOT NULL,
	score   INTEGER NOT NULL,
	at      INTEGER NOT NULL,
	PRIMARY KEY (contest, period, user_id)
) WITHOUT ROWID;
`)
}

// Ranked is a line of a ranking. Equal scores: the first to reach it is ahead.
type Ranked struct {
	UID         int64
	Login       string
	Score, Rank int
}

// RecordScore keeps the score of a player, replacing the previous one of the same edition.
func (s *Store) RecordScore(uid int64, d game.ContestScore, now time.Time) error {
	if d.Score <= 0 {
		_, err := s.db.Exec(`DELETE FROM contest_scores WHERE user_id = ? AND contest = ? AND period = ?`, uid, d.Contest, d.Period)
		return err
	}
	_, err := s.db.Exec(`INSERT INTO contest_scores(user_id, contest, period, score, at) VALUES(?, ?, ?, ?, ?)
		ON CONFLICT(contest, period, user_id) DO UPDATE SET score = excluded.score, at = excluded.at WHERE score <> excluded.score`,
		uid, d.Contest, d.Period, d.Score, now.Unix())
	return err
}

// Ranking lists the first players of an edition.
func (s *Store) Ranking(contest, period string, limit int) ([]Ranked, error) {
	return s.ranked(`SELECT c.user_id, u.login, c.score FROM contest_scores c JOIN users u ON u.id = c.user_id
		WHERE c.contest = ? AND c.period = ? ORDER BY c.score DESC, c.at, c.user_id LIMIT ?`, contest, period, limit)
}

// BestEver lists the players with the best scores of all the editions.
func (s *Store) BestEver(contest string, limit int) ([]Ranked, error) {
	return s.ranked(`SELECT c.user_id, u.login, MAX(c.score) AS best FROM contest_scores c JOIN users u ON u.id = c.user_id
		WHERE c.contest = ? GROUP BY c.user_id ORDER BY best DESC, MIN(c.at), c.user_id LIMIT ?`, contest, limit)
}

func (s *Store) ranked(query string, args ...any) ([]Ranked, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Ranked
	for rows.Next() {
		r := Ranked{Rank: len(out) + 1}
		if err := rows.Scan(&r.UID, &r.Login, &r.Score); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Rank is the rank of a player in an edition, 0 without a score.
func (s *Store) Rank(uid int64, contest, period string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM contest_scores o JOIN contest_scores me ON me.contest = o.contest AND me.period = o.period
		WHERE me.user_id = ? AND me.contest = ? AND me.period = ?
		AND (o.score > me.score OR (o.score = me.score AND (o.at < me.at OR (o.at = me.at AND o.user_id <= me.user_id))))`,
		uid, contest, period).Scan(&n)
	return n, err
}

// SomeLogin is the login of a random player other than uid, "" without one: the named rabbit.
func (s *Store) SomeLogin(uid int64) (string, error) {
	var name string
	err := s.db.QueryRow(`SELECT COALESCE((SELECT u.login FROM users u JOIN players p ON p.user_id = u.id WHERE u.id <> ? ORDER BY RANDOM() LIMIT 1), '')`, uid).Scan(&name)
	return name, err
}
