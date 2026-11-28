package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"km650/internal/game"
)

var (
	ErrBoxFull    = errors.New("store: the recipient's mailbox is full")
	ErrNotAllowed = errors.New("store: not allowed")
	ErrNoMessage  = errors.New("store: no such message")
)

// Kinds of message: written by a player, or automatic (system, friend invitation, trade).
const (
	KindPlayer = "joueur"
	KindSystem = "systeme"
	KindInvite = "invitation"
	KindTrade  = "troc"
)

// Message is a row of the messages table seen by one of its two ends.
type Message struct {
	ID       int64
	ToID     int64
	FromID   int64  // 0: automatic message, or the sender's account was deleted
	From, To string // logins, "" when there is none
	Kind     string
	RefID    int64 // invitation or trade id
	Subject  string
	Body     string
	SentAt   time.Time
	Read     bool
}

// querier is what the helpers need from a *sql.Conn in a transaction (or from *sql.DB).
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

const messageSelect = `SELECT m.id, m.to_uid, COALESCE(m.from_uid, 0), COALESCE(uf.login, ''), COALESCE(ut.login, ''), m.kind,
	COALESCE(m.ref_id, 0), m.subject, m.body, m.sent_at, m.read_at IS NOT NULL
	FROM messages m LEFT JOIN users uf ON uf.id = m.from_uid LEFT JOIN users ut ON ut.id = m.to_uid `

func scanMessage(sc interface{ Scan(...any) error }) (Message, error) {
	var m Message
	var sent int64
	err := sc.Scan(&m.ID, &m.ToID, &m.FromID, &m.From, &m.To, &m.Kind, &m.RefID, &m.Subject, &m.Body, &sent, &m.Read)
	m.SentAt = time.Unix(sent, 0)
	return m, err
}

func (s *Store) messages(where string, args ...any) ([]Message, error) {
	rows, err := s.db.Query(messageSelect+where+` ORDER BY m.sent_at DESC, m.id DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// Inbox lists the messages uid received and kept, newest first.
func (s *Store) Inbox(uid int64) ([]Message, error) {
	return s.messages(`WHERE m.to_uid = ? AND m.gone_to = 0`, uid)
}

// Outbox lists the messages uid wrote and kept, newest first.
func (s *Store) Outbox(uid int64) ([]Message, error) {
	return s.messages(`WHERE m.from_uid = ? AND m.gone_from = 0`, uid)
}

// visibleTo is the condition for a message that uid may see: he received or wrote it and did not delete it.
const visibleTo = `((m.to_uid = ? AND m.gone_to = 0) OR (m.from_uid = ? AND m.gone_from = 0))`

// Message returns message id when uid is its recipient or its sender; any other id is ErrNoMessage.
func (s *Store) Message(uid, id int64) (Message, error) {
	m, err := scanMessage(s.db.QueryRow(messageSelect+`WHERE m.id = ? AND `+visibleTo, id, uid, uid))
	if errors.Is(err, sql.ErrNoRows) {
		return Message{}, ErrNoMessage
	}
	return m, err
}

// MarkRead marks a received message as read; it is a no-op for a message already read or not received by uid.
func (s *Store) MarkRead(uid, id int64, now time.Time) error {
	_, err := s.db.Exec(`UPDATE messages SET read_at = ? WHERE id = ? AND to_uid = ? AND gone_to = 0 AND read_at IS NULL`,
		now.Unix(), id, uid)
	return err
}

// DeleteMessage removes the message from uid's side; the row goes when both sides deleted it (or the recipient deleted
// a message without sender).
func (s *Store) DeleteMessage(uid, id int64) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		res, err := c.ExecContext(ctx, `UPDATE messages SET
			gone_to = CASE WHEN to_uid = ? THEN 1 ELSE gone_to END,
			gone_from = CASE WHEN from_uid = ? THEN 1 ELSE gone_from END
			WHERE id = ? AND ((to_uid = ? AND gone_to = 0) OR (from_uid = ? AND gone_from = 0))`, uid, uid, id, uid, uid)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return ErrNoMessage
		}
		_, err = c.ExecContext(ctx, `DELETE FROM messages WHERE id = ? AND gone_to = 1 AND (gone_from = 1 OR from_uid IS NULL)`, id)
		return err
	})
}

// BoxCount is the number of messages uid received and kept.
func (s *Store) BoxCount(uid int64) (int, error) {
	return boxCount(context.Background(), s.db, uid)
}

func boxCount(ctx context.Context, q querier, uid int64) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM messages WHERE to_uid = ? AND gone_to = 0`, uid).Scan(&n)
	return n, err
}

// SendMessage writes a message from a player to another. ErrNotAllowed: unknown recipient, oneself, or a rule of the
// social pages (canWrite); ErrBoxFull: the recipient keeps MessageBoxCap messages.
func (s *Store) SendMessage(from, to int64, subject, body string, now time.Time) (int64, error) {
	var id int64
	err := s.immediate(func(ctx context.Context, c *sql.Conn) error {
		if from == to {
			return ErrNotAllowed
		}
		var n int
		if err := c.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ?`, to).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			return ErrNotAllowed
		}
		ok, err := canWrite(ctx, c, from, to)
		if err != nil {
			return err
		}
		if !ok {
			return ErrNotAllowed
		}
		if n, err = boxCount(ctx, c, to); err != nil {
			return err
		}
		if n >= game.MessageBoxCap {
			return ErrBoxFull
		}
		res, err := c.ExecContext(ctx, `INSERT INTO messages(to_uid, from_uid, kind, subject, body, sent_at) VALUES(?, ?, ?, ?, ?, ?)`,
			to, from, KindPlayer, subject, body, now.Unix())
		if err != nil {
			return err
		}
		id, err = res.LastInsertId()
		return err
	})
	return id, err
}

// canWrite applies the rules of the social pages to a message from a player to another: only between friends
// (650km.wiki:59), never to someone who put the sender in his blacklist.
func canWrite(ctx context.Context, q querier, from, to int64) (bool, error) {
	ok, err := areFriends(ctx, q, from, to)
	if err != nil || !ok {
		return false, err
	}
	bl, err := blacklisted(ctx, q, to, from)
	return !bl, err
}

// Notify sends an automatic message (no sender). Nothing is sent, without error, to a box of MessageBoxCap messages or
// more (forum:46409).
func (s *Store) Notify(to int64, kind string, refID int64, subject, body string, now time.Time) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		return notify(ctx, c, to, kind, refID, subject, body, now)
	})
}

func notify(ctx context.Context, q querier, to int64, kind string, refID int64, subject, body string, now time.Time) error {
	n, err := boxCount(ctx, q, to)
	if err != nil || n >= game.MessageBoxCap {
		return err
	}
	ref := sql.NullInt64{Int64: refID, Valid: refID != 0}
	_, err = q.ExecContext(ctx, `INSERT INTO messages(to_uid, from_uid, kind, ref_id, subject, body, sent_at) VALUES(?, NULL, ?, ?, ?, ?, ?)`,
		to, kind, ref, subject, body, now.Unix())
	return err
}
