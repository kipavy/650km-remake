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

func init() {
	// two rows per friendship, so that each one ranks the other (0 star = « Nouveau »)
	register("3-002-amis", `
CREATE TABLE friends (
	owner  INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	friend INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	stars  INTEGER NOT NULL DEFAULT 0 CHECK (stars BETWEEN 0 AND 5),
	since  INTEGER NOT NULL,
	PRIMARY KEY (owner, friend)
);
CREATE INDEX friends_friend ON friends(friend);
CREATE TABLE friend_invites (
	id         INTEGER PRIMARY KEY,
	from_uid   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	to_uid     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	created_at INTEGER NOT NULL,
	UNIQUE (from_uid, to_uid)
);
CREATE INDEX friend_invites_to ON friend_invites(to_uid);
CREATE TABLE blacklist (
	owner   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	blocked INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	since   INTEGER NOT NULL,
	PRIMARY KEY (owner, blocked)
);
CREATE INDEX blacklist_blocked ON blacklist(blocked);
`)
}

func init() {
	// cell: the proposer's cell at creation, the « Position » column of trocs.html
	register("3-003-trocs", `
CREATE TABLE trades (
	id         INTEGER PRIMARY KEY,
	from_uid   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	to_uid     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	give_json  TEXT NOT NULL,
	want_json  TEXT NOT NULL,
	island     TEXT NOT NULL,
	cell       TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	expires_at INTEGER NOT NULL,
	state      TEXT NOT NULL DEFAULT 'en_attente' CHECK (state IN ('en_attente', 'acceptee', 'refusee', 'annulee', 'expiree')),
	decided_at INTEGER NULL
);
CREATE INDEX trades_to ON trades(to_uid, state);
CREATE INDEX trades_from ON trades(from_uid, created_at);
`)
}

func init() {
	// options.html: no_flash (« désactiver les en-têtes flash »), no_bulles (« désactiver les infobulles »),
	// block_invites (« bloquer les demandes d'amitié »)
	register("3-004-options", `
CREATE TABLE user_options (
	user_id       INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	no_flash      INTEGER NOT NULL DEFAULT 0,
	no_bulles     INTEGER NOT NULL DEFAULT 0,
	block_invites INTEGER NOT NULL DEFAULT 0
);
`)
}
