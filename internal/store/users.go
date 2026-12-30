package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	sessionTTL     = 24 * time.Hour
	rememberTTL    = 30 * 24 * time.Hour
	inviteLen      = 12
	inviteAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	minPassLen     = 6
	maxPassBytes   = 72 // bcrypt limit
)

var loginRe = regexp.MustCompile(`^[A-Za-z0-9_-]{3,20}$`)

// ValidLogin reports whether login can be the name of an account.
func ValidLogin(login string) bool { return loginRe.MatchString(login) }

// dummyHash keeps Authenticate's timing similar for unknown logins.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)

func randomInvite() (string, error) {
	b := make([]byte, inviteLen)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	// 256 is a multiple of len(inviteAlphabet)=32, so modulo is unbiased.
	for i := range b {
		b[i] = inviteAlphabet[int(b[i])%len(inviteAlphabet)]
	}
	return string(b), nil
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CreateInvite returns a fresh 12-char invitation code created by user `by` (0 = system).
func (s *Store) CreateInvite(by int64) (string, error) {
	for range 5 {
		code, err := randomInvite()
		if err != nil {
			return "", err
		}
		res, err := s.db.Exec(`INSERT OR IGNORE INTO invites(code, created_by, created_at) VALUES(?, ?, ?)`,
			code, by, s.now().Unix())
		if err != nil {
			return "", err
		}
		if n, _ := res.RowsAffected(); n == 1 {
			return code, nil
		}
	}
	return "", errors.New("store: could not generate a unique invite code")
}

// Register creates an account and consumes the invitation in the same transaction.
// startItem is the chosen starting item id, or "" for none.
func (s *Store) Register(login, pass, invite, startItem string) (int64, error) {
	if !loginRe.MatchString(login) {
		return 0, ErrLoginInvalid
	}
	if utf8.RuneCountInString(pass) < minPassLen {
		return 0, ErrPasswordTooShort
	}
	if len(pass) > maxPassBytes {
		return 0, ErrPasswordTooLong
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	var uid int64
	err = s.immediate(func(ctx context.Context, c *sql.Conn) error {
		var maxUses, uses int
		err := c.QueryRowContext(ctx, `SELECT max_uses, uses FROM invites WHERE code = ? AND revoked_at IS NULL`, invite).Scan(&maxUses, &uses)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && maxUses > 0 && uses >= maxUses) {
			return ErrInviteInvalid
		}
		if err != nil {
			return err
		}
		var exists int
		if err := c.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE login = ?`, login).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			return ErrLoginTaken
		}
		res, err := c.ExecContext(ctx, `INSERT INTO users(login, pass_hash, is_admin, created_at, start_item) VALUES(?, ?, 0, ?, ?)`,
			login, string(hash), s.now().Unix(), sql.NullString{String: startItem, Valid: startItem != ""})
		if err != nil {
			return err
		}
		if uid, err = res.LastInsertId(); err != nil {
			return err
		}
		if _, err = c.ExecContext(ctx, `UPDATE invites SET uses = uses + 1, used_by = COALESCE(used_by, ?) WHERE code = ?`, uid, invite); err != nil {
			return err
		}
		_, err = c.ExecContext(ctx, `INSERT INTO invite_uses(code, user_id, at) VALUES(?, ?, ?)`, invite, uid, s.now().Unix())
		return err
	})
	if err != nil {
		return 0, err
	}
	return uid, nil
}

// Authenticate checks credentials; the login is case-insensitive.
func (s *Store) Authenticate(login, pass string) (int64, error) {
	var uid int64
	var hash string
	err := s.db.QueryRow(`SELECT id, pass_hash FROM users WHERE login = ?`, login).Scan(&uid, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(pass))
		return 0, ErrBadCredentials
	}
	if err != nil {
		return 0, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) != nil {
		return 0, ErrBadCredentials
	}
	return uid, nil
}

// ErrNotAdmin is returned by EnsureAdmin when the login belongs to a player account.
var ErrNotAdmin = errors.New("store: login belongs to an existing non-admin account")

// EnsureAdmin creates the admin account or resets the password of an existing admin.
// It never promotes an existing player account.
func (s *Store) EnsureAdmin(login, pass string) error {
	if !loginRe.MatchString(login) {
		return ErrLoginInvalid
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		var admin bool
		err := c.QueryRowContext(ctx, `SELECT is_admin FROM users WHERE login = ?`, login).Scan(&admin)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			_, err = c.ExecContext(ctx, `INSERT INTO users(login, pass_hash, is_admin, created_at) VALUES(?, ?, 1, ?)`,
				login, string(hash), s.now().Unix())
			return err
		case err != nil:
			return err
		case !admin:
			return fmt.Errorf("%w: %q", ErrNotAdmin, login)
		}
		_, err = c.ExecContext(ctx, `UPDATE users SET pass_hash = ? WHERE login = ?`, string(hash), login)
		return err
	})
}
func (s *Store) IsAdmin(uid int64) (bool, error) {
	var admin bool
	err := s.db.QueryRow(`SELECT is_admin FROM users WHERE id = ?`, uid).Scan(&admin)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return admin, err
}

func (s *Store) CountUsers() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

// NewSession creates a session lasting 24 h, or 30 days when remember is set.
func (s *Store) NewSession(uid int64, remember bool) (string, time.Time, error) {
	token, err := randomToken()
	if err != nil {
		return "", time.Time{}, err
	}
	now := s.now()
	ttl := sessionTTL
	if remember {
		ttl = rememberTTL
	}
	exp := now.Add(ttl)
	if _, err := s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
		return "", time.Time{}, err
	}
	if _, err := s.db.Exec(`INSERT INTO sessions(token, user_id, expires_at, ttl) VALUES(?, ?, ?, ?)`,
		token, uid, exp.Unix(), int64(ttl/time.Second)); err != nil {
		return "", time.Time{}, err
	}
	return token, exp, nil
}

// Session describes a valid session as returned by SessionUser.
type Session struct {
	UserID    int64
	ExpiresAt time.Time
	Remember  bool // 30-day class
	Extended  bool // ExpiresAt was just pushed back
}

// sessionSlide is how often an active session's expiry is pushed back by its TTL.
const sessionSlide = time.Hour

// SessionUser resolves a token. Sessions slide: when the expiry was last set more than
// an hour ago, it is pushed back to now plus the session's TTL (24 h or 30 days).
func (s *Store) SessionUser(token string) (Session, error) {
	now := s.now()
	var exp, ttl int64
	out := Session{}
	err := s.db.QueryRow(`SELECT user_id, expires_at, ttl FROM sessions WHERE token = ? AND expires_at > ?`,
		token, now.Unix()).Scan(&out.UserID, &exp, &ttl)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrNoSession
	}
	if err != nil {
		return Session{}, err
	}
	out.Remember = ttl >= int64(rememberTTL/time.Second)
	if lastSet := exp - ttl; now.Unix()-lastSet > int64(sessionSlide/time.Second) && now.Unix()+ttl > exp {
		exp = now.Unix() + ttl
		if _, err := s.db.Exec(`UPDATE sessions SET expires_at = ? WHERE token = ?`, exp, token); err != nil {
			return Session{}, err
		}
		out.Extended = true
	}
	out.ExpiresAt = time.Unix(exp, 0)
	return out, nil
}
func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}

// CountActiveSessions counts distinct users holding an unexpired session at now.
func (s *Store) CountActiveSessions(now time.Time) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(DISTINCT user_id) FROM sessions WHERE expires_at > ?`, now.Unix()).Scan(&n)
	return n, err
}

// Login returns the login of a user.
func (s *Store) Login(uid int64) (string, error) {
	var login string
	err := s.db.QueryRow(`SELECT login FROM users WHERE id = ?`, uid).Scan(&login)
	return login, err
}

// StartItem returns the starting item id chosen at registration, or "" when there is none.
func (s *Store) StartItem(uid int64) (string, error) {
	var v sql.NullString
	if err := s.db.QueryRow(`SELECT start_item FROM users WHERE id = ?`, uid).Scan(&v); err != nil {
		return "", err
	}
	return v.String, nil
}

// CheckPassword is nil when pass is the password of uid, ErrBadCredentials otherwise.
func (s *Store) CheckPassword(uid int64, pass string) error {
	var hash string
	err := s.db.QueryRow(`SELECT pass_hash FROM users WHERE id = ?`, uid).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(pass))
		return ErrBadCredentials
	}
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(pass)) != nil {
		return ErrBadCredentials
	}
	return nil
}

// ChangePassword replaces the password of uid after checking the old one (the rules of Register apply to the new one),
// and ends his other sessions: only the session keepToken stays (guess).
func (s *Store) ChangePassword(uid int64, old, pass, keepToken string) error {
	if utf8.RuneCountInString(pass) < minPassLen {
		return ErrPasswordTooShort
	}
	if len(pass) > maxPassBytes {
		return ErrPasswordTooLong
	}
	if err := s.CheckPassword(uid, old); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		if _, err := c.ExecContext(ctx, `UPDATE users SET pass_hash = ? WHERE id = ?`, string(hash), uid); err != nil {
			return err
		}
		_, err := c.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ? AND token <> ?`, uid, keepToken)
		return err
	})
}

// DeleteUser deletes an account. The foreign keys remove his player, sessions and social rows (friends, invitations,
// blacklists, trades, options, received messages); the messages he sent stay, without sender, unless their recipient
// already deleted them. The administration (plan 5) reuses it.
func (s *Store) DeleteUser(uid int64) error {
	return s.immediate(func(ctx context.Context, c *sql.Conn) error {
		// his sent messages already deleted by their recipient would stay forever without sender
		if _, err := c.ExecContext(ctx, `DELETE FROM messages WHERE from_uid = ? AND gone_to = 1`, uid); err != nil {
			return err
		}
		res, err := c.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, uid)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return ErrNoUser
		}
		return nil
	})
}
