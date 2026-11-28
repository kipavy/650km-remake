package store

import (
	"database/sql"
	"path/filepath"
	"sync"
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
	withMigrations(t, migration{"3-001-x", `CREATE TABLE t_x (id INTEGER)`})
	path := filepath.Join(t.TempDir(), "m.db")
	for i := 0; i < 2; i++ { // a second application would fail: CREATE TABLE without IF NOT EXISTS
		s, err := Open(path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		var n int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name='3-001-x'`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("open %d: schema_migrations rows %d, err %v", i, n, err)
		}
		s.Close()
	}
}

func TestMigrationFailureRollsBack(t *testing.T) {
	withMigrations(t, migration{"3-001-bad", `CREATE TABLE t_partial (id INTEGER); THIS IS NOT SQL`})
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
	// 3-002-x is registered first but must run after 3-001-y, which it reads.
	withMigrations(t,
		migration{"3-002-x", `INSERT INTO t_order SELECT id + 1 FROM t_order`},
		migration{"3-001-y", `CREATE TABLE t_order (id INTEGER); INSERT INTO t_order VALUES (1)`},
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
	withMigrations(t, migration{"3-002-dup", `SELECT 1`})
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	register("3-002-dup", `SELECT 2`)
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

func TestRegisterNameFormat(t *testing.T) {
	withMigrations(t)
	for _, ok := range []string{"3-001-messages", "4a-001-events", "4b-012-x_y", "5-001-audit"} {
		register(ok, `SELECT 1`)
	}
	for _, bad := range []string{"", "social-001-messages", "3-1-x", "3-001-Messages", "3-001-", "6-001-x", "3-001-a-b", "x3-001-a"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%q accepted", bad)
				}
			}()
			register(bad, `SELECT 1`)
		}()
	}
}

// Several servers (or tests) opening the same existing database while a migration is pending: all succeed, once.
func TestConcurrentOpenAppliesOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.db")
	withMigrations(t)
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	withMigrations(t, migration{"3-001-conc", `CREATE TABLE t_conc (id INTEGER); INSERT INTO t_conc VALUES (1)`})
	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	stores := make([]*Store, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			stores[i], errs[i] = Open(path)
		}()
	}
	wg.Wait()
	for i := range errs {
		if errs[i] != nil {
			t.Errorf("open %d: %v", i, errs[i])
			continue
		}
		defer stores[i].Close()
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var rows, applied int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM t_conc`).Scan(&rows); err != nil || rows != 1 {
		t.Errorf("t_conc rows %d, err %v", rows, err)
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name='3-001-conc'`).Scan(&applied); err != nil || applied != 1 {
		t.Errorf("applied %d, err %v", applied, err)
	}
}

// Concurrent Open on a brand new file: the switch to WAL must wait for the lock instead of failing with SQLITE_BUSY.
func TestConcurrentOpenNewDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new.db")
	withMigrations(t, migration{"3-001-new", `CREATE TABLE t_new (id INTEGER)`})
	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, err := Open(path)
			if err == nil {
				s.Close()
			}
			errs[i] = err
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("open %d: %v", i, err)
		}
	}
}
