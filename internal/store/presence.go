package store

import (
	"database/sql"
	"time"

	"km650/internal/game"
)

// Presence is another player of an island, as « Chercher des survivants » sees him.
type Presence struct {
	ID          int64
	Login       string
	Pos         game.Pos
	PausedUntil time.Time // zero when he is not in pause
	UpdatedAt   time.Time // last change of his state
	Friend      bool      // already a friend of the searcher
}

// PlayersOn lists the players whose position is on island, except uid and the players in a blacklist relation with
// him (either way), by id. It reads the saved states without any player lock.
func (s *Store) PlayersOn(uid int64, island string) ([]Presence, error) {
	rows, err := s.db.Query(`SELECT p.user_id, u.login,
		COALESCE(json_extract(p.state_json, '$.Pos.Row'), 0), COALESCE(json_extract(p.state_json, '$.Pos.Col'), 0),
		json_extract(p.state_json, '$.PausedUntil'), p.updated_at,
		EXISTS (SELECT 1 FROM friends f WHERE f.owner = ? AND f.friend = p.user_id)
		FROM players p JOIN users u ON u.id = p.user_id
		WHERE json_extract(p.state_json, '$.Pos.Island') = ? AND p.user_id <> ?
		AND NOT EXISTS (SELECT 1 FROM blacklist b WHERE (b.owner = ? AND b.blocked = p.user_id) OR (b.owner = p.user_id AND b.blocked = ?))
		ORDER BY p.user_id`, uid, island, uid, uid, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Presence
	for rows.Next() {
		p := Presence{Pos: game.Pos{Island: island}}
		var paused sql.NullString
		var updated int64
		if err := rows.Scan(&p.ID, &p.Login, &p.Pos.Row, &p.Pos.Col, &paused, &updated, &p.Friend); err != nil {
			return nil, err
		}
		if paused.Valid {
			p.PausedUntil, _ = time.Parse(time.RFC3339Nano, paused.String)
		}
		p.UpdatedAt = time.Unix(updated, 0)
		out = append(out, p)
	}
	return out, rows.Err()
}
