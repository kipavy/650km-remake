// Package store persists accounts, invitations, sessions and player states in SQLite.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
	dsn := path + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: migrate: %w", err)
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

func migrate(db *sql.DB) error {
	if _, err := db.Exec(schema); err != nil {
		return err
	}
	// sessions.ttl was added after the first deployments.
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('sessions') WHERE name = 'ttl'`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := db.Exec(`ALTER TABLE sessions ADD COLUMN ttl INTEGER NOT NULL DEFAULT 86400`); err != nil {
			return err
		}
	}
	// users.start_item (registration choice) was added with the starting gifts.
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('users') WHERE name = 'start_item'`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := db.Exec(`ALTER TABLE users ADD COLUMN start_item TEXT NULL`); err != nil {
			return err
		}
	}
	return applyMigrations(db)
}
