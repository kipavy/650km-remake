package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

func (s *Store) userLock(uid int64) *sync.Mutex {
	s.locksMu.Lock()
	defer s.locksMu.Unlock()
	m, ok := s.locks[uid]
	if !ok {
		m = &sync.Mutex{}
		s.locks[uid] = m
	}
	return m
}

func decodeState(raw string) (*game.State, error) {
	var st game.State
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return nil, err
	}
	if st.Vitals == nil {
		st.Vitals = map[content.Vital]int{}
	}
	if st.Inventory == nil {
		st.Inventory = map[string]int{}
	}
	if st.Equipped == nil {
		st.Equipped = map[string]string{}
	}
	if st.Aptitudes == nil {
		st.Aptitudes = map[string]int{}
	}
	return &st, nil
}

func (s *Store) CreatePlayer(uid int64, st game.State) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO players(user_id, state_json, updated_at) VALUES(?, ?, ?)`,
		uid, string(raw), s.now().Unix())
	return err
}

func (s *Store) GetPlayer(uid int64) (*game.State, error) {
	var raw string
	err := s.db.QueryRow(`SELECT state_json FROM players WHERE user_id = ?`, uid).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoPlayer
	}
	if err != nil {
		return nil, err
	}
	return decodeState(raw)
}

// WithPlayer loads the player's state, calls fn and saves the result only if fn returns nil.
// Calls for the same player are serialised.
func (s *Store) WithPlayer(uid int64, fn func(*game.State) error) error {
	m := s.userLock(uid)
	m.Lock()
	defer m.Unlock()
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		var raw string
		err := c.QueryRowContext(ctx, `SELECT state_json FROM players WHERE user_id = ?`, uid).Scan(&raw)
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
		if err := fn(st); err != nil {
			return err
		}
		out, err := json.Marshal(st)
		if err != nil {
			return err
		}
		_, err = c.ExecContext(ctx, `UPDATE players SET state_json = ?, updated_at = ? WHERE user_id = ?`,
			string(out), s.now().Unix(), uid)
		return err
	})
}

// ErrSamePlayer is returned by WithPlayers for a single player.
var ErrSamePlayer = errors.New("store: WithPlayers needs two players")

// WithPlayers loads the states of two different players, calls fn and saves both only if fn returns nil, in a single
// BEGIN IMMEDIATE transaction: fn may also change social rows on c, which are committed or rolled back with the
// states. The player locks are taken in ascending uid order, so WithPlayers(a, b) and WithPlayers(b, a) cannot
// deadlock. fn must not call WithPlayer or WithPlayers (the locks are not reentrant).
func (s *Store) WithPlayers(a, b int64, fn func(ctx context.Context, c *sql.Conn, sa, sb *game.State) error) error {
	if a == b {
		return ErrSamePlayer
	}
	lo, hi := min(a, b), max(a, b)
	ml, mh := s.userLock(lo), s.userLock(hi)
	ml.Lock()
	defer ml.Unlock()
	mh.Lock()
	defer mh.Unlock()
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		sa, err := loadStateTx(ctx, c, a)
		if err != nil {
			return err
		}
		sb, err := loadStateTx(ctx, c, b)
		if err != nil {
			return err
		}
		if err := fn(ctx, c, sa, sb); err != nil {
			return err
		}
		if err := saveStateTx(ctx, c, a, sa, s.now()); err != nil {
			return err
		}
		return saveStateTx(ctx, c, b, sb, s.now())
	})
}

func loadStateTx(ctx context.Context, c *sql.Conn, uid int64) (*game.State, error) {
	var raw string
	err := c.QueryRowContext(ctx, `SELECT state_json FROM players WHERE user_id = ?`, uid).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNoPlayer
	}
	if err != nil {
		return nil, err
	}
	return decodeState(raw)
}

func saveStateTx(ctx context.Context, c *sql.Conn, uid int64, st *game.State, now time.Time) error {
	out, err := json.Marshal(st)
	if err != nil {
		return err
	}
	_, err = c.ExecContext(ctx, `UPDATE players SET state_json = ?, updated_at = ? WHERE user_id = ?`, string(out), now.Unix(), uid)
	return err
}
