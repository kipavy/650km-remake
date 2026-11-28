// Package store persists accounts, invitations, sessions and player states in SQLite.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var (
	ErrInviteInvalid    = errors.New("store: invite unknown or already used")
	ErrLoginTaken       = errors.New("store: login already taken")
	ErrLoginInvalid     = errors.New("store: login must be 3-20 chars [A-Za-z0-9_-]")
	ErrPasswordTooShort = errors.New("store: password shorter than 6 chars")
	ErrPasswordTooLong  = errors.New("store: password longer than 72 bytes")
	ErrBadCredentials   = errors.New("store: bad credentials")
	ErrNoSession        = errors.New("store: no such session")
	ErrNoPlayer         = errors.New("store: no such player")
)

type Store struct {
	db  *sql.DB
	now func() time.Time

	locksMu sync.Mutex
	locks   map[int64]*sync.Mutex
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id         INTEGER PRIMARY KEY,
	login      TEXT NOT NULL UNIQUE COLLATE NOCASE,
	pass_hash  TEXT NOT NULL,
	is_admin   INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS invites (
	code       TEXT PRIMARY KEY,
	created_by INTEGER NOT NULL,
	used_by    INTEGER NULL REFERENCES users(id) ON DELETE SET NULL,
	created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions (
	token      TEXT PRIMARY KEY,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at INTEGER NOT NULL,
	ttl        INTEGER NOT NULL DEFAULT 86400
);
CREATE INDEX IF NOT EXISTS sessions_expires ON sessions(expires_at);
CREATE TABLE IF NOT EXISTS players (
	user_id    INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	state_json TEXT NOT NULL,
	updated_at INTEGER NOT NULL
);
`

// Open opens (or creates) the database at path and applies migrations.
func Open(path string) (*Store, error) {
	dsn := path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)"
	// The switch to WAL on a brand new file ignores busy_timeout when several processes open it at once: retry.
	var db *sql.DB
	var err error
	for attempt := 0; ; attempt++ {
		if db, err = sql.Open("sqlite", dsn); err != nil {
			return nil, err
		}
		if err = migrate(db); err == nil {
			break
		}
		db.Close()
		if attempt >= 100 || !strings.Contains(err.Error(), "SQLITE_BUSY") {
			return nil, fmt.Errorf("store: migrate: %w", err)
		}
		time.Sleep(time.Duration(10+attempt) * time.Millisecond)
	}
	return &Store{db: db, now: time.Now, locks: map[int64]*sync.Mutex{}}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// SetClock overrides the time source (tests). Call before concurrent use.
func (s *Store) SetClock(now func() time.Time) { s.now = now }

// immediate runs fn inside a BEGIN IMMEDIATE transaction on a single connection.
// The transaction is committed only if fn returns nil.
func (s *Store) immediate(fn func(ctx context.Context, c *sql.Conn) error) (err error) {
	ctx := context.Background()
	c, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	if _, err := c.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			if _, rbErr := c.ExecContext(ctx, "ROLLBACK"); rbErr != nil && err != nil {
				err = errors.Join(err, rbErr)
			}
		}
	}()
	if err := fn(ctx, c); err != nil {
		return err
	}
	if _, err := c.ExecContext(ctx, "COMMIT"); err != nil {
		return err
	}
	committed = true
	return nil
}

// migrate creates the base schema (idempotent, so databases older than the named migrations open unchanged) in one
// write transaction, then applies the named migrations. Concurrent Opens serialise on the write lock.
func migrate(db *sql.DB) error {
	ctx := context.Background()
	c, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	if _, err := c.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	if err := baseSchema(ctx, c); err != nil {
		c.ExecContext(ctx, "ROLLBACK")
		return err
	}
	if _, err := c.ExecContext(ctx, "COMMIT"); err != nil {
		return err
	}
	return applyMigrations(db)
}

func baseSchema(ctx context.Context, c *sql.Conn) error {
	if _, err := c.ExecContext(ctx, schema); err != nil {
		return err
	}
	// sessions.ttl was added after the first deployments; users.start_item with the starting gifts.
	for _, col := range []struct{ table, name, ddl string }{
		{"sessions", "ttl", `ALTER TABLE sessions ADD COLUMN ttl INTEGER NOT NULL DEFAULT 86400`},
		{"users", "start_item", `ALTER TABLE users ADD COLUMN start_item TEXT NULL`},
	} {
		var n int
		if err := c.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('`+col.table+`') WHERE name = ?`, col.name).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			if _, err := c.ExecContext(ctx, col.ddl); err != nil {
				return err
			}
		}
	}
	return nil
}
