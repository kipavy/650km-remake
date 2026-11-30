package store

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
)

type Invite struct {
	Code        string
	CreatedBy   int64
	UsedBy      int64 // 0 while unused
	UsedByLogin string
	CreatedAt   time.Time
	Note        string    // free text of the admin ("pour Paul")
	RevokedAt   time.Time // zero while not revoked
	MaxUses     int       // 0 = unlimited
	Uses        int
	Logins      []string // accounts registered with the code, in order
}

// Exhausted reports whether the invitation can no longer be used (all its uses taken).
func (i Invite) Exhausted() bool { return i.MaxUses > 0 && i.Uses >= i.MaxUses }

type PlayerSummary struct {
	UID        int64
	Login      string
	Level      int
	Island     string
	Row, Col   int
	ShopPoints int
	Corrupt    bool // state_json could not be decoded
}

// ListInvites returns every invitation, newest first.
func (s *Store) ListInvites() ([]Invite, error) {
	rows, err := s.db.Query(`SELECT i.code, i.created_by, COALESCE(i.used_by, 0), COALESCE(u.login, ''), i.created_at,
		COALESCE(i.note, ''), COALESCE(i.revoked_at, 0), i.max_uses, i.uses,
		COALESCE((SELECT group_concat(login, char(31)) FROM (SELECT uu.login FROM invite_uses iu JOIN users uu ON uu.id = iu.user_id
			WHERE iu.code = i.code ORDER BY iu.at, iu.rowid)), '')
		FROM invites i LEFT JOIN users u ON u.id = i.used_by
		ORDER BY i.created_at DESC, i.rowid DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invite
	for rows.Next() {
		var v Invite
		var at, revoked int64
		var logins string
		if err := rows.Scan(&v.Code, &v.CreatedBy, &v.UsedBy, &v.UsedByLogin, &at, &v.Note, &revoked, &v.MaxUses, &v.Uses, &logins); err != nil {
			return nil, err
		}
		if logins != "" {
			v.Logins = strings.Split(logins, "\x1f")
		}
		v.CreatedAt = time.Unix(at, 0)
		if revoked != 0 {
			v.RevokedAt = time.Unix(revoked, 0)
		}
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
			log.Printf("store: player %d (%s): unreadable state: %v", p.UID, p.Login, err)
			p.Corrupt = true
			out = append(out, p)
			continue
		}
		p.Level, p.Island, p.Row, p.Col, p.ShopPoints = st.Level, st.Pos.Island, st.Pos.Row, st.Pos.Col, st.ShopPoints
		out = append(out, p)
	}
	return out, rows.Err()
}

// GrantShopPoints adds shop points to one player. With content, the state is repaired and advanced to
// now first, so an allowance already due is paid before the gift and not swallowed by it.
func (s *Store) GrantShopPoints(uid int64, c *content.Content, cfg config.Config, points int, now time.Time) error {
	return s.WithPlayer(uid, func(st *game.State) error {
		if c != nil {
			game.Repair(st, c)
			game.Advance(st, c, cfg, now)
		}
		return game.Grant(st, cfg, points)
	})
}

// GrantShopPointsAll grants points to every player, each under its own lock. One failure does not
// stop the others; it returns how many were credited and the joined errors.
func (s *Store) GrantShopPointsAll(c *content.Content, cfg config.Config, points int, now time.Time) (int, error) {
	if points < 1 || points > cfg.Shop.GrantMax {
		return 0, game.ErrRefused
	}
	players, err := s.ListPlayers()
	if err != nil {
		return 0, err
	}
	var errs []error
	n := 0
	for _, p := range players {
		if err := s.GrantShopPoints(p.UID, c, cfg, points, now); err != nil {
			errs = append(errs, fmt.Errorf("player %d (%s): %w", p.UID, p.Login, err))
			continue
		}
		n++
	}
	return n, errors.Join(errs...)
}
