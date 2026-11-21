package store

import (
	"time"
)

type Invite struct {
	Code        string
	CreatedBy   int64
	UsedBy      int64 // 0 while unused
	UsedByLogin string
	CreatedAt   time.Time
}

type PlayerSummary struct {
	UID      int64
	Login    string
	Level    int
	Island   string
	Row, Col int
}

// ListInvites returns every invitation, newest first.
func (s *Store) ListInvites() ([]Invite, error) {
	rows, err := s.db.Query(`SELECT i.code, i.created_by, COALESCE(i.used_by, 0), COALESCE(u.login, ''), i.created_at
		FROM invites i LEFT JOIN users u ON u.id = i.used_by
		ORDER BY i.created_at DESC, i.rowid DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invite
	for rows.Next() {
		var v Invite
		var at int64
		if err := rows.Scan(&v.Code, &v.CreatedBy, &v.UsedBy, &v.UsedByLogin, &at); err != nil {
			return nil, err
		}
		v.CreatedAt = time.Unix(at, 0)
		out = append(out, v)
	}
	return out, rows.Err()
}

// ListPlayers returns the players that have a game state, sorted by login.
func (s *Store) ListPlayers() ([]PlayerSummary, error) {
	rows, err := s.db.Query(`SELECT u.id, u.login, p.state_json FROM players p JOIN users u ON u.id = p.user_id
		ORDER BY u.login COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlayerSummary
	for rows.Next() {
		var p PlayerSummary
		var raw string
		if err := rows.Scan(&p.UID, &p.Login, &raw); err != nil {
			return nil, err
		}
		st, err := decodeState(raw)
		if err != nil {
			return nil, err
		}
		p.Level, p.Island, p.Row, p.Col = st.Level, st.Pos.Island, st.Pos.Row, st.Pos.Col
		out = append(out, p)
	}
	return out, rows.Err()
}
