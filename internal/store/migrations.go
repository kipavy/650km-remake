package store

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sort"
)

// migration is a named, one-shot schema change. The plans declare theirs in their own file
// (schema_<plan>.go) with register("<plan>-<nnn>-<name>", sql) from an init function.
type migration struct{ name, sql string }

var migrations []migration

// migrationName is the format of the names of the plans' migrations: <plan>-<nnn>-<name>. A migration runs in a
// transaction opened by applyOne: its SQL must not contain BEGIN/COMMIT, nor PRAGMA foreign_keys (a no-op inside a
// transaction).
var migrationName = regexp.MustCompile(`^(3|4a|4b|4c|5)-\d{3}-[a-z0-9_]+$`)

// register adds a migration; it panics on a duplicated name. The base schema of db.go (CREATE IF NOT EXISTS and the
// historical ALTERs) is not a named migration: it always runs first, so databases created before the named
// migrations existed open unchanged.
func register(name, sql string) {
	if !migrationName.MatchString(name) {
		panic("store: bad migration name " + name + " (want <plan>-<nnn>-<name>, plan in 3, 4a, 4b, 4c, 5)")
	}
	for _, m := range migrations {
		if m.name == name {
			panic("store: duplicate migration " + name)
		}
	}
	migrations = append(migrations, migration{name, sql})
}

// applyMigrations applies, in name order, the migrations missing from schema_migrations, each in its own
// transaction together with its row in schema_migrations.
func applyMigrations(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY, applied_at INTEGER NOT NULL)`); err != nil {
		return err
	}
	todo := append([]migration(nil), migrations...)
	sort.Slice(todo, func(i, j int) bool { return todo[i].name < todo[j].name })
	for _, m := range todo {
		if err := applyOne(db, m); err != nil {
			return fmt.Errorf("migration %s: %w", m.name, err)
		}
	}
	return nil
}

// applyOne runs m on one connection in a BEGIN IMMEDIATE transaction (the write lock is taken first, as in
// Store.immediate), and checks inside it that no concurrent Open applied m meanwhile.
func applyOne(db *sql.DB, m migration) (err error) {
	ctx := context.Background()
	c, err := db.Conn(ctx)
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
			c.ExecContext(ctx, "ROLLBACK")
		}
	}()
	var n int
	if err := c.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE name = ?`, m.name).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	if _, err := c.ExecContext(ctx, m.sql); err != nil {
		return err
	}
	if _, err := c.ExecContext(ctx, `INSERT INTO schema_migrations (name, applied_at) VALUES (?, strftime('%s','now'))`, m.name); err != nil {
		return err
	}
	if _, err := c.ExecContext(ctx, "COMMIT"); err != nil {
		return err
	}
	committed = true
	return nil
}
