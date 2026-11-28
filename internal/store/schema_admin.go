package store

// Tables of plan 5 (admin and audit). invites gains the note and the revocation of an invitation; admin_audit is the
// append-only journal of the admin actions: no code path updates or deletes its rows.
func init() {
	register("5-001-invites_note_revoked", `
ALTER TABLE invites ADD COLUMN note TEXT NULL;
ALTER TABLE invites ADD COLUMN revoked_at INTEGER NULL;
`)
	register("5-002-admin_audit", `
CREATE TABLE admin_audit (
	id          INTEGER PRIMARY KEY,
	at          INTEGER NOT NULL,
	admin_id    INTEGER NOT NULL,
	target_id   INTEGER NULL,
	kind        TEXT NOT NULL,
	detail_json TEXT NOT NULL
);
CREATE INDEX admin_audit_target ON admin_audit(target_id, id);
`)
	// the journal is append-only, in the database too: a line can be neither changed nor removed
	register("5-003-admin_audit_append_only", `
CREATE TRIGGER admin_audit_no_update BEFORE UPDATE ON admin_audit BEGIN SELECT RAISE(ABORT, 'append-only'); END;
CREATE TRIGGER admin_audit_no_delete BEFORE DELETE ON admin_audit BEGIN SELECT RAISE(ABORT, 'append-only'); END;
`)
}
