package store

// Migrations of plan 4 (living world). The sub-plans add theirs in their own file (schema_monde_4a.go,
// schema_monde_4b.go, schema_monde_4c.go) with their prefix: 4a-002-..., 4b-001-..., 4c-001-...

func init() {
	// world_overrides: the admin overrides of the world calendar (plan 5 writes them), see world.go.
	register("4a-001-world_overrides", `
CREATE TABLE world_overrides (
	id           INTEGER PRIMARY KEY,
	kind         TEXT NOT NULL,
	payload_json TEXT NOT NULL DEFAULT '{}',
	from_at      INTEGER NOT NULL,
	until_at     INTEGER NOT NULL,
	created_at   INTEGER NOT NULL
);
CREATE INDEX world_overrides_until ON world_overrides(until_at);
`)
}
