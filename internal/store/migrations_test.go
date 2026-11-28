package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// withMigrations replaces the registered migrations for one test.
func withMigrations(t *testing.T, ms ...migration) {
	t.Helper()
	old := migrations
	migrations = ms
	t.Cleanup(func() { migrations = old })
}

func tableExists(t *testing.T, s *Store, name string) bool {
	t.Helper()
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n > 0
}

func TestMigrationsAppliedOnce(t *testing.T) {
	withMigrations(t, migration{"t-001-x", `CREATE TABLE t_x (id INTEGER)`})
	path := filepath.Join(t.TempDir(), "m.db")
	for i := 0; i < 2; i++ { // a second application would fail: CREATE TABLE without IF NOT EXISTS
		s, err := Open(path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		var n int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name='t-001-x'`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("open %d: schema_migrations rows %d, err %v", i, n, err)
		}
		s.Close()
	}
}

func TestMigrationFailureRollsBack(t *testing.T) {
	withMigrations(t, migration{"t-001-bad", `CREATE TABLE t_partial (id INTEGER); THIS IS NOT SQL`})
	path := filepath.Join(t.TempDir(), "m.db")
	if _, err := Open(path); err == nil {
		t.Fatal("Open succeeded with a broken migration")
	}
	withMigrations(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if tableExists(t, s, "t_partial") {
		t.Error("partial table left behind")
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&n); err != nil || n != 0 {
		t.Errorf("schema_migrations rows %d, err %v", n, err)
	}
}

func TestMigrationOrderByName(t *testing.T) {
	// b-x is registered first but must run after a-y, which it reads.
	withMigrations(t,
		migration{"b-x", `INSERT INTO t_order SELECT id + 1 FROM t_order`},
		migration{"a-y", `CREATE TABLE t_order (id INTEGER); INSERT INTO t_order VALUES (1)`},
	)
	s, err := Open(filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM t_order`).Scan(&n); err != nil || n != 2 {
		t.Errorf("rows %d, err %v", n, err)
	}
}

func TestRegisterDuplicatePanics(t *testing.T) {
	withMigrations(t, migration{"dup", `SELECT 1`})
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	register("dup", `SELECT 2`)
}

// oldSchema is the schema of main before the named migrations (plan 3b): no schema_migrations, no sessions.ttl,
// no users.start_item.
const oldSchema = `
CREATE TABLE users (id INTEGER PRIMARY KEY, login TEXT NOT NULL UNIQUE COLLATE NOCASE, pass_hash TEXT NOT NULL, is_admin INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL);
CREATE TABLE invites (code TEXT PRIMARY KEY, created_by INTEGER NOT NULL, used_by INTEGER NULL REFERENCES users(id) ON DELETE SET NULL, created_at INTEGER NOT NULL);
CREATE TABLE sessions (token TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE, expires_at INTEGER NOT NULL);
CREATE TABLE players (user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE, state_json TEXT NOT NULL, updated_at INTEGER NOT NULL);
INSERT INTO users (id, login, pass_hash, created_at) VALUES (7, 'vieux', 'x', 1);
INSERT INTO players (user_id, state_json, updated_at) VALUES (7, '{"Level":4}', 1);
`

func TestOldDatabaseOpens(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(oldSchema); err != nil {
		t.Fatal(err)
	}
	raw.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatalf("old database does not open: %v", err)
	}
	defer s.Close()
	var login string
	if err := s.db.QueryRow(`SELECT login FROM users WHERE id = 7`).Scan(&login); err != nil || login != "vieux" {
		t.Fatalf("user lost: %q, %v", login, err)
	}
	st, err := s.GetPlayer(7)
	if err != nil || st.Level != 4 {
		t.Fatalf("player lost: %+v, %v", st, err)
	}
	if !tableExists(t, s, "schema_migrations") {
		t.Error("schema_migrations missing")
	}
}
