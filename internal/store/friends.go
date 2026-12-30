package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"km650/internal/game"
)

var (
	ErrNoUser         = errors.New("store: no such user")
	ErrSelf           = errors.New("store: oneself")
	ErrAlreadyFriends = errors.New("store: already friends")
	ErrAlreadyInvited = errors.New("store: invitation already sent")
	ErrBlacklisted    = errors.New("store: in one's own blacklist")
	ErrFriendsFull    = errors.New("store: friend limit reached")
	ErrOtherFull      = errors.New("store: the other player's friend limit is reached")
	ErrNoInvite       = errors.New("store: no such invitation")
	ErrNotFriend      = errors.New("store: not a friend")
	ErrBadStars       = errors.New("store: stars out of range")
	ErrNotBlacklisted = errors.New("store: not in the blacklist")
)

// Friend is a friend of a player, with his rank and where he is.
type Friend struct {
	ID       int64
	Login    string
	Stars    int
	Since    time.Time
	LastSeen time.Time // players.updated_at: last change of his state (mécaniques §11, « dernière connexion »)
	Pos      game.Pos
}

// Invitation is a pending friend invitation.
type Invitation struct {
	ID, From, To int64
	FromLogin    string
	Created      time.Time
}

// Blocked is an entry of a blacklist.
type Blocked struct {
	ID    int64
	Login string
	Since time.Time
}

// FindByLogin returns the id and the login of an account; the login is case-insensitive (users.login NOCASE).
func (s *Store) FindByLogin(login string) (int64, string, error) {
	var id int64
	var l string
	err := s.db.QueryRow(`SELECT id, login FROM users WHERE login = ?`, login).Scan(&id, &l)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", ErrNoUser
	}
	return id, l, err
}

func areFriends(ctx context.Context, q querier, a, b int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM friends WHERE owner = ? AND friend = ?`, a, b).Scan(&n)
	return n > 0, err
}

// AreFriends reports whether a and b are friends.
func (s *Store) AreFriends(a, b int64) (bool, error) {
	return areFriends(context.Background(), s.db, a, b)
}

func blacklisted(ctx context.Context, q querier, owner, blocked int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM blacklist WHERE owner = ? AND blocked = ?`, owner, blocked).Scan(&n)
	return n > 0, err
}

func friendCount(ctx context.Context, q querier, uid int64) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM friends WHERE owner = ?`, uid).Scan(&n)
	return n, err
}

// FriendCount is the number of friends of uid.
func (s *Store) FriendCount(uid int64) (int, error) {
	return friendCount(context.Background(), s.db, uid)
}

// OtherPlayers is the number of survivors but uid: the accounts that never played (an admin's) are left out.
func (s *Store) OtherPlayers(uid int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM players WHERE user_id <> ?`, uid).Scan(&n)
	return n, err
}

// mustExist is ErrNoUser when there is no account uid.
func mustExist(ctx context.Context, q querier, uid int64) error {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ?`, uid).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return ErrNoUser
	}
	return nil
}

// blocksInvites reports whether uid refuses friend invitations (option of options.html).
func blocksInvites(ctx context.Context, q querier, uid int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_options WHERE user_id = ? AND block_invites = 1`, uid).Scan(&n)
	return n > 0, err
}

// Invite sends a friend invitation from a player to another, with an automatic message. maxFrom is the friend limit of
// the sender (game.MaxFriends of his state). A refusal that depends on the recipient (his blacklist, his option) is the
// neutral ErrNotAllowed.
func (s *Store) Invite(from, to int64, maxFrom int, now time.Time) (int64, error) {
	var id int64
	err := s.immediate(func(ctx context.Context, c *sql.Conn) error {
		if from == to {
			return ErrSelf
		}
		if err := mustExist(ctx, c, to); err != nil {
			return err
		}
		checks := []struct {
			fn  func() (bool, error)
			err error
		}{
			{func() (bool, error) { return areFriends(ctx, c, from, to) }, ErrAlreadyFriends},
			{func() (bool, error) { return blacklisted(ctx, c, from, to) }, ErrBlacklisted},
			{func() (bool, error) { return blacklisted(ctx, c, to, from) }, ErrNotAllowed},
			{func() (bool, error) { return blocksInvites(ctx, c, to) }, ErrNotAllowed},
			{func() (bool, error) { n, err := friendCount(ctx, c, from); return n >= maxFrom, err }, ErrFriendsFull},
		}
		for _, ch := range checks {
			bad, err := ch.fn()
			if err != nil {
				return err
			}
			if bad {
				return ch.err
			}
		}
		res, err := c.ExecContext(ctx, `INSERT OR IGNORE INTO friend_invites(from_uid, to_uid, created_at) VALUES(?, ?, ?)`, from, to, now.Unix())
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return ErrAlreadyInvited
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		var login string
		if err := c.QueryRowContext(ctx, `SELECT login FROM users WHERE id = ?`, from).Scan(&login); err != nil {
			return err
		}
		// guess: the text of the invitation message is not captured
		return notify(ctx, c, to, KindInvite, id, "Demande d'amitié", login+" souhaite devenir votre ami.", now)
	})
	return id, err
}

// Invitation returns a pending invitation received by uid; any other id is ErrNoInvite.
func (s *Store) Invitation(uid, id int64) (Invitation, error) {
	var inv Invitation
	var created int64
	err := s.db.QueryRow(`SELECT i.id, i.from_uid, i.to_uid, u.login, i.created_at FROM friend_invites i JOIN users u ON u.id = i.from_uid
		WHERE i.id = ? AND i.to_uid = ?`, id, uid).Scan(&inv.ID, &inv.From, &inv.To, &inv.FromLogin, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return Invitation{}, ErrNoInvite
	}
	inv.Created = time.Unix(created, 0)
	return inv, err
}

// Invitations lists the pending invitations received by uid, oldest first.
func (s *Store) Invitations(uid int64) ([]Invitation, error) {
	rows, err := s.db.Query(`SELECT i.id, i.from_uid, i.to_uid, u.login, i.created_at FROM friend_invites i JOIN users u ON u.id = i.from_uid
		WHERE i.to_uid = ? ORDER BY i.created_at, i.id`, uid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Invitation
	for rows.Next() {
		var inv Invitation
		var created int64
		if err := rows.Scan(&inv.ID, &inv.From, &inv.To, &inv.FromLogin, &created); err != nil {
			return nil, err
		}
		inv.Created = time.Unix(created, 0)
		out = append(out, inv)
	}
	return out, rows.Err()
}

// takeInvite deletes the invitation id received by uid, and its message; it returns the sender.
func takeInvite(ctx context.Context, q querier, uid, id int64) (int64, error) {
	var from int64
	err := q.QueryRowContext(ctx, `SELECT from_uid FROM friend_invites WHERE id = ? AND to_uid = ?`, id, uid).Scan(&from)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNoInvite
	}
	if err != nil {
		return 0, err
	}
	return from, dropInvites(ctx, q, from, uid)
}

// dropInvites deletes the invitations between a and b, both ways, with their messages.
func dropInvites(ctx context.Context, q querier, a, b int64) error {
	if _, err := q.ExecContext(ctx, `DELETE FROM messages WHERE kind = ? AND ref_id IN
		(SELECT id FROM friend_invites WHERE (from_uid = ? AND to_uid = ?) OR (from_uid = ? AND to_uid = ?))`, KindInvite, a, b, b, a); err != nil {
		return err
	}
	_, err := q.ExecContext(ctx, `DELETE FROM friend_invites WHERE (from_uid = ? AND to_uid = ?) OR (from_uid = ? AND to_uid = ?)`, a, b, b, a)
	return err
}

// AcceptInvite makes uid and the sender of the invitation friends. Both limits are checked (maxOwn for uid, maxOther
// for the sender, computed by the caller from the two states: a soft limit, guess). The invitation and its message go.
func (s *Store) AcceptInvite(uid, inviteID int64, maxOwn, maxOther int, now time.Time) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		var from int64
		err := c.QueryRowContext(ctx, `SELECT from_uid FROM friend_invites WHERE id = ? AND to_uid = ?`, inviteID, uid).Scan(&from)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNoInvite
		}
		if err != nil {
			return err
		}
		ok, err := areFriends(ctx, c, uid, from)
		if err != nil {
			return err
		}
		if ok {
			return dropInvites(ctx, c, from, uid)
		}
		for _, lim := range []struct {
			who int64
			max int
			err error
		}{{uid, maxOwn, ErrFriendsFull}, {from, maxOther, ErrOtherFull}} {
			n, err := friendCount(ctx, c, lim.who)
			if err != nil {
				return err
			}
			if n >= lim.max {
				return lim.err
			}
		}
		if _, err := c.ExecContext(ctx, `INSERT INTO friends(owner, friend, stars, since) VALUES(?, ?, 0, ?), (?, ?, 0, ?)`,
			uid, from, now.Unix(), from, uid, now.Unix()); err != nil {
			return err
		}
		return dropInvites(ctx, c, from, uid)
	})
}

// RefuseInvite deletes an invitation received by uid, and its message.
func (s *Store) RefuseInvite(uid, inviteID int64) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		_, err := takeInvite(ctx, c, uid, inviteID)
		return err
	})
}

// BlacklistFromInvite refuses an invitation and puts its sender in uid's blacklist; it returns the sender.
func (s *Store) BlacklistFromInvite(uid, inviteID int64, now time.Time) (int64, error) {
	var from int64
	err := s.immediate(func(ctx context.Context, c *sql.Conn) error {
		var err error
		if from, err = takeInvite(ctx, c, uid, inviteID); err != nil {
			return err
		}
		return addBlacklist(ctx, c, uid, from, now)
	})
	return from, err
}

// AddBlacklist puts blocked in owner's blacklist. It ends their friendship and their invitations (guess).
func (s *Store) AddBlacklist(owner, blocked int64, now time.Time) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		if owner == blocked {
			return ErrSelf
		}
		if err := mustExist(ctx, c, blocked); err != nil {
			return err
		}
		return addBlacklist(ctx, c, owner, blocked, now)
	})
}

func addBlacklist(ctx context.Context, q querier, owner, blocked int64, now time.Time) error {
	if _, err := q.ExecContext(ctx, `DELETE FROM friends WHERE (owner = ? AND friend = ?) OR (owner = ? AND friend = ?)`,
		owner, blocked, blocked, owner); err != nil {
		return err
	}
	if err := dropInvites(ctx, q, owner, blocked); err != nil {
		return err
	}
	if err := cancelTradesBetween(ctx, q, owner, blocked, now); err != nil {
		return err
	}
	_, err := q.ExecContext(ctx, `INSERT OR IGNORE INTO blacklist(owner, blocked, since) VALUES(?, ?, ?)`, owner, blocked, now.Unix())
	return err
}

// Unblacklist removes blocked from owner's blacklist.
func (s *Store) Unblacklist(owner, blocked int64) error {
	res, err := s.db.Exec(`DELETE FROM blacklist WHERE owner = ? AND blocked = ?`, owner, blocked)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotBlacklisted
	}
	return nil
}

// Blacklist lists owner's blacklist by login.
func (s *Store) Blacklist(owner int64) ([]Blocked, error) {
	rows, err := s.db.Query(`SELECT b.blocked, u.login, b.since FROM blacklist b JOIN users u ON u.id = b.blocked
		WHERE b.owner = ? ORDER BY u.login`, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Blocked
	for rows.Next() {
		var b Blocked
		var since int64
		if err := rows.Scan(&b.ID, &b.Login, &since); err != nil {
			return nil, err
		}
		b.Since = time.Unix(since, 0)
		out = append(out, b)
	}
	return out, rows.Err()
}

// RemoveFriend ends a friendship, on both sides.
func (s *Store) RemoveFriend(uid, friend int64) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		res, err := c.ExecContext(ctx, `DELETE FROM friends WHERE (owner = ? AND friend = ?) OR (owner = ? AND friend = ?)`, uid, friend, friend, uid)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFriend
		}
		return cancelTradesBetween(ctx, c, uid, friend, s.now())
	})
}

// cancelTradesBetween cancels the pending trades between a and b, both ways: a trade needs a friendship.
func cancelTradesBetween(ctx context.Context, q querier, a, b int64, now time.Time) error {
	_, err := q.ExecContext(ctx, `UPDATE trades SET state = ?, decided_at = ? WHERE state = ?
		AND ((from_uid = ? AND to_uid = ?) OR (from_uid = ? AND to_uid = ?))`, TradeCancelled, now.Unix(), TradePending, a, b, b, a)
	return err
}

// SetStars ranks a friend of uid, from 0 (« Nouveau ») to game.MaxStars.
func (s *Store) SetStars(uid, friend int64, stars int) error {
	if stars < 0 || stars > game.MaxStars {
		return ErrBadStars
	}
	res, err := s.db.Exec(`UPDATE friends SET stars = ? WHERE owner = ? AND friend = ?`, stars, uid, friend)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFriend
	}
	return nil
}

// Friends lists the friends of uid ranked stars, or all of them when stars < 0, by login.
func (s *Store) Friends(uid int64, stars int) ([]Friend, error) {
	q := `SELECT f.friend, u.login, f.stars, f.since, COALESCE(p.updated_at, 0),
		COALESCE(json_extract(p.state_json, '$.Pos.Island'), ''), COALESCE(json_extract(p.state_json, '$.Pos.Row'), 0),
		COALESCE(json_extract(p.state_json, '$.Pos.Col'), 0)
		FROM friends f JOIN users u ON u.id = f.friend LEFT JOIN players p ON p.user_id = f.friend
		WHERE f.owner = ?`
	args := []any{uid}
	if stars >= 0 {
		q += ` AND f.stars = ?`
		args = append(args, stars)
	}
	rows, err := s.db.Query(q+` ORDER BY u.login`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Friend
	for rows.Next() {
		var f Friend
		var since, seen int64
		if err := rows.Scan(&f.ID, &f.Login, &f.Stars, &since, &seen, &f.Pos.Island, &f.Pos.Row, &f.Pos.Col); err != nil {
			return nil, err
		}
		f.Since, f.LastSeen = time.Unix(since, 0), time.Unix(seen, 0)
		out = append(out, f)
	}
	return out, rows.Err()
}
