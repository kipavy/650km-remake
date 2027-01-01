package store

import (
	"context"
	"database/sql"
	"time"
)

// The one-to-one chat between friends (news of the retro of 2026-12-31). Its lines are apart from the mailbox: they do not
// count in the MessageBoxCap messages of a survivor. The automatic messages stay in messagerie.html.

// ChatKeep is how many lines a conversation keeps (guess).
const ChatKeep = 300

func init() {
	register("5-006-chat", `
CREATE TABLE chat_lines (
	id       INTEGER PRIMARY KEY,
	from_uid INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	to_uid   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	body     TEXT NOT NULL,
	sent_at  INTEGER NOT NULL,
	read_at  INTEGER NULL
);
CREATE INDEX chat_lines_from ON chat_lines(from_uid, to_uid, id);
CREATE INDEX chat_lines_unread ON chat_lines(to_uid, read_at);
`)
}

// ChatLine is one line of a conversation seen by one of its two ends.
type ChatLine struct {
	ID     int64
	Mine   bool
	Body   string
	SentAt time.Time
	Read   bool // by its recipient
}

// ChatPeer is what the list of conversations shows for a friend.
type ChatPeer struct {
	Last   ChatLine
	Unread int // lines received and not read yet
}

// ChatSend adds a line from a player to a friend; ErrNotAllowed as SendMessage. The oldest lines beyond ChatKeep go.
func (s *Store) ChatSend(from, to int64, body string, now time.Time) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		if ok, err := canWrite(ctx, c, from, to); err != nil || !ok || from == to {
			if err == nil {
				err = ErrNotAllowed
			}
			return err
		}
		if _, err := c.ExecContext(ctx, `INSERT INTO chat_lines(from_uid, to_uid, body, sent_at) VALUES(?, ?, ?, ?)`, from, to, body, now.Unix()); err != nil {
			return err
		}
		_, err := c.ExecContext(ctx, `DELETE FROM chat_lines WHERE id IN (SELECT id FROM chat_lines
			WHERE (from_uid = ? AND to_uid = ?) OR (from_uid = ? AND to_uid = ?) ORDER BY id DESC LIMIT -1 OFFSET ?)`, from, to, to, from, ChatKeep)
		return err
	})
}

// Chat lists the conversation of uid with other, oldest first.
func (s *Store) Chat(uid, other int64) ([]ChatLine, error) {
	rows, err := s.db.Query(`SELECT id, from_uid = ?, body, sent_at, read_at IS NOT NULL FROM chat_lines
		WHERE (from_uid = ? AND to_uid = ?) OR (from_uid = ? AND to_uid = ?) ORDER BY id`, uid, uid, other, other, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ChatLine
	for rows.Next() {
		var l ChatLine
		var at int64
		if err := rows.Scan(&l.ID, &l.Mine, &l.Body, &at, &l.Read); err != nil {
			return nil, err
		}
		l.SentAt = time.Unix(at, 0)
		out = append(out, l)
	}
	return out, rows.Err()
}

// ChatRead marks as read the lines uid received from other.
func (s *Store) ChatRead(uid, other int64, now time.Time) error {
	_, err := s.db.Exec(`UPDATE chat_lines SET read_at = ? WHERE to_uid = ? AND from_uid = ? AND read_at IS NULL`, now.Unix(), uid, other)
	return err
}

// ChatUnread is the number of lines uid has not read, from the friends of uid only.
func (s *Store) ChatUnread(uid int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM chat_lines l WHERE l.to_uid = ? AND l.read_at IS NULL
		AND EXISTS (SELECT 1 FROM friends f WHERE f.owner = l.to_uid AND f.friend = l.from_uid)`, uid).Scan(&n)
	return n, err
}

// ChatPeers maps each player uid talked with to the last line and the unread count.
func (s *Store) ChatPeers(uid int64) (map[int64]ChatPeer, error) {
	rows, err := s.db.Query(`SELECT other, id, mine, body, sent_at, seen, unread FROM (
		SELECT CASE WHEN from_uid = ?1 THEN to_uid ELSE from_uid END AS other, id, from_uid = ?1 AS mine, body, sent_at,
			read_at IS NOT NULL AS seen,
			SUM(to_uid = ?1 AND read_at IS NULL) OVER (PARTITION BY CASE WHEN from_uid = ?1 THEN to_uid ELSE from_uid END) AS unread,
			ROW_NUMBER() OVER (PARTITION BY CASE WHEN from_uid = ?1 THEN to_uid ELSE from_uid END ORDER BY id DESC) AS rank
		FROM chat_lines WHERE from_uid = ?1 OR to_uid = ?1) WHERE rank = 1`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]ChatPeer{}
	for rows.Next() {
		var other, at int64
		var p ChatPeer
		if err := rows.Scan(&other, &p.Last.ID, &p.Last.Mine, &p.Last.Body, &at, &p.Last.Read, &p.Unread); err != nil {
			return nil, err
		}
		p.Last.SentAt = time.Unix(at, 0)
		out[other] = p
	}
	return out, rows.Err()
}
