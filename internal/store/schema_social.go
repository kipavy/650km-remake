package store

// Tables of the social plan (docs/superpowers/plans/2026-11-28-plan3-social.md): relations between players live here,
// not in game.State. Every table references users(id) ON DELETE CASCADE, except the sender of a message (SET NULL:
// the message stays in the recipient's box, from « Survivant disparu »).
func init() {
	register("3-001-messages", `
CREATE TABLE messages (
	id        INTEGER PRIMARY KEY,
	to_uid    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	from_uid  INTEGER NULL REFERENCES users(id) ON DELETE SET NULL,
	kind      TEXT NOT NULL CHECK (kind IN ('joueur', 'systeme', 'invitation', 'troc')),
	ref_id    INTEGER NULL,
	subject   TEXT NOT NULL,
	body      TEXT NOT NULL,
	sent_at   INTEGER NOT NULL,
	read_at   INTEGER NULL,
	gone_to   INTEGER NOT NULL DEFAULT 0,
	gone_from INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX messages_to ON messages(to_uid, gone_to, sent_at);
CREATE INDEX messages_from ON messages(from_uid, gone_from, sent_at);
`)
}
