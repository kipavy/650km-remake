package store

import (
	"database/sql"
	"fmt"
	"sort"
)

// migration is a named, one-shot schema change. The plans declare theirs in their own file
// (schema_<plan>.go) with register("<plan>-<nnn>-<name>", sql) from an init function.
type migration struct{ name, sql string }

var migrations []migration

// register adds a migration; it panics on a duplicated name. The base schema of db.go (CREATE IF NOT EXISTS and the
// historical ALTERs) is not a named migration: it always runs first, so databases created before the named
// migrations existed open unchanged.
func register(name, sql string) {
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
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name = ?`, m.name).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		if err := applyOne(db, m); err != nil {
			return fmt.Errorf("migration %s: %w", m.name, err)
		}
	}
	return nil
}

func applyOne(db *sql.DB, m migration) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(m.sql); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations (name, applied_at) VALUES (?, strftime('%s','now'))`, m.name); err != nil {
		return err
	}
	return tx.Commit()
}
