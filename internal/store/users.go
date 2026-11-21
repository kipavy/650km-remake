package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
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
func (s *Store) Register(login, pass, invite string) (int64, error) {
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
		var used sql.NullInt64
		err := c.QueryRowContext(ctx, `SELECT used_by FROM invites WHERE code = ?`, invite).Scan(&used)
		if errors.Is(err, sql.ErrNoRows) || (err == nil && used.Valid) {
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
		res, err := c.ExecContext(ctx, `INSERT INTO users(login, pass_hash, is_admin, created_at) VALUES(?, ?, 0, ?)`,
			login, string(hash), s.now().Unix())
		if err != nil {
			return err
		}
		if uid, err = res.LastInsertId(); err != nil {
			return err
		}
		_, err = c.ExecContext(ctx, `UPDATE invites SET used_by = ? WHERE code = ?`, uid, invite)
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

// EnsureAdmin creates the admin account or resets its password and admin flag.
func (s *Store) EnsureAdmin(login, pass string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(`INSERT INTO users(login, pass_hash, is_admin, created_at) VALUES(?, ?, 1, ?)
		ON CONFLICT(login) DO UPDATE SET pass_hash = excluded.pass_hash, is_admin = 1`,
		login, string(hash), s.now().Unix())
	return err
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
	if _, err := s.db.Exec(`INSERT INTO sessions(token, user_id, expires_at) VALUES(?, ?, ?)`,
		token, uid, exp.Unix()); err != nil {
		return "", time.Time{}, err
	}
	return token, exp, nil
}

func (s *Store) SessionUser(token string) (int64, error) {
	var uid int64
	err := s.db.QueryRow(`SELECT user_id FROM sessions WHERE token = ? AND expires_at > ?`,
		token, s.now().Unix()).Scan(&uid)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNoSession
	}
	return uid, err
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
