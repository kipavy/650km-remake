package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

func openTest(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func registerUser(t *testing.T, s *Store, login, pass string) int64 {
	t.Helper()
	code, err := s.CreateInvite(0)
	if err != nil {
		t.Fatalf("CreateInvite: %v", err)
	}
	uid, err := s.Register(login, pass, code, "")
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	return uid
}

func TestOpenIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	for i := 0; i < 2; i++ {
		s, err := Open(path)
		if err != nil {
			t.Fatalf("Open #%d: %v", i, err)
		}
		s.Close()
	}
}

func TestRegisterConsumesInvite(t *testing.T) {
	s := openTest(t)
	code, err := s.CreateInvite(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 12 {
		t.Fatalf("invite code %q: want 12 chars", code)
	}
	if _, err := s.Register("robinson", "secret1", code, ""); err != nil {
		t.Fatalf("first Register: %v", err)
	}
	if _, err := s.Register("vendredi", "secret1", code, ""); !errors.Is(err, ErrInviteInvalid) {
		t.Fatalf("second Register: got %v, want ErrInviteInvalid", err)
	}
	if _, err := s.Register("vendredi", "secret1", "UNKNOWNCODE2", ""); !errors.Is(err, ErrInviteInvalid) {
		t.Fatalf("unknown invite: got %v, want ErrInviteInvalid", err)
	}
	if n, err := s.CountUsers(); err != nil || n != 1 {
		t.Fatalf("CountUsers = %d, %v; want 1", n, err)
	}
}

func TestRegisterValidation(t *testing.T) {
	s := openTest(t)
	registerUser(t, s, "robinson", "secret1")
	cases := []struct {
		login, pass string
		want        error
	}{
		{"ROBINSON", "secret1", ErrLoginTaken},
		{"ab", "secret1", ErrLoginInvalid},
		{"abcdefghijklmnopqrstu", "secret1", ErrLoginInvalid},
		{"bad login", "secret1", ErrLoginInvalid},
		{"été", "secret1", ErrLoginInvalid},
		{"vendredi", "12345", ErrPasswordTooShort},
		{"vendredi", strings.Repeat("é", 37), ErrPasswordTooLong}, // 37 runes, 74 bytes
		{"vendredi", strings.Repeat("a", 73), ErrPasswordTooLong},
	}
	for i, c := range cases {
		code, err := s.CreateInvite(0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.Register(c.login, c.pass, code, ""); !errors.Is(err, c.want) {
			t.Errorf("Register(%q,%q): got %v, want %v", c.login, c.pass, err, c.want)
		}
		// A refused registration must not consume the invite.
		if _, err := s.Register("ok_user-"+string(rune('a'+i)), "secret1", code, ""); err != nil {
			t.Errorf("invite consumed by failed registration (%q): %v", c.login, err)
		}
	}
}

func TestRegisterPassword72BytesAccepted(t *testing.T) {
	s := openTest(t)
	pass := strings.Repeat("é", 36) // 72 bytes
	registerUser(t, s, "robinson", pass)
	if _, err := s.Authenticate("robinson", pass); err != nil {
		t.Fatalf("Authenticate with 72-byte password: %v", err)
	}
}

func TestAuthenticate(t *testing.T) {
	s := openTest(t)
	uid := registerUser(t, s, "Robinson", "secret1")
	got, err := s.Authenticate("robinson", "secret1")
	if err != nil || got != uid {
		t.Fatalf("Authenticate lower-case = %d, %v; want %d", got, err, uid)
	}
	if got, err := s.Authenticate("ROBINSON", "secret1"); err != nil || got != uid {
		t.Fatalf("Authenticate upper-case = %d, %v; want %d", got, err, uid)
	}
	if _, err := s.Authenticate("robinson", "wrong!!"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("wrong password: got %v, want ErrBadCredentials", err)
	}
	if _, err := s.Authenticate("nobody", "secret1"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("unknown login: got %v, want ErrBadCredentials", err)
	}
}

func TestEnsureAdmin(t *testing.T) {
	s := openTest(t)
	if err := s.EnsureAdmin("admin", "first-pass"); err != nil {
		t.Fatal(err)
	}
	uid, err := s.Authenticate("admin", "first-pass")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureAdmin("admin", "second-pass"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate("admin", "first-pass"); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("old admin password still accepted: %v", err)
	}
	uid2, err := s.Authenticate("admin", "second-pass")
	if err != nil || uid2 != uid {
		t.Fatalf("admin after update = %d, %v; want %d", uid2, err, uid)
	}
	if admin, err := s.IsAdmin(uid); err != nil || !admin {
		t.Fatalf("IsAdmin = %v, %v", admin, err)
	}
}

func TestSessionExpiry(t *testing.T) {
	s := openTest(t)
	uid := registerUser(t, s, "robinson", "secret1")
	now := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	s.SetClock(func() time.Time { return now })

	short, exp, err := s.NewSession(uid, false)
	if err != nil {
		t.Fatal(err)
	}
	if !exp.Equal(now.Add(24 * time.Hour)) {
		t.Fatalf("short exp = %v", exp)
	}
	long, exp2, err := s.NewSession(uid, true)
	if err != nil {
		t.Fatal(err)
	}
	if !exp2.Equal(now.Add(30 * 24 * time.Hour)) {
		t.Fatalf("long exp = %v", exp2)
	}
	if len(short) != 64 || short == long {
		t.Fatalf("tokens %q %q", short, long)
	}
	if got, err := s.SessionUser(short); err != nil || got.UserID != uid {
		t.Fatalf("SessionUser = %+v, %v", got, err)
	}
	other := registerUser(t, s, "vendredi", "secret1")
	if _, _, err := s.NewSession(other, false); err != nil {
		t.Fatal(err)
	}
	// Three sessions, two distinct users.
	if n, err := s.CountActiveSessions(now); err != nil || n != 2 {
		t.Fatalf("CountActiveSessions = %d, %v; want 2 distinct users", n, err)
	}
	if _, _, err := s.NewSession(other, true); err != nil {
		t.Fatal(err)
	}
	if n, err := s.CountActiveSessions(now); err != nil || n != 2 {
		t.Fatalf("CountActiveSessions with 4 sessions = %d, %v; want 2 distinct users", n, err)
	}

	now = now.Add(25 * time.Hour)
	if _, err := s.SessionUser(short); !errors.Is(err, ErrNoSession) {
		t.Fatalf("expired short session: got %v", err)
	}
	if got, err := s.SessionUser(long); err != nil || got.UserID != uid {
		t.Fatalf("remembered session = %+v, %v", got, err)
	}
	if n, err := s.CountActiveSessions(now); err != nil || n != 2 {
		t.Fatalf("CountActiveSessions after expiry = %d, %v; want 2", n, err)
	}

	if err := s.DeleteSession(long); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SessionUser(long); !errors.Is(err, ErrNoSession) {
		t.Fatalf("deleted session: got %v", err)
	}
	if _, err := s.SessionUser("nope"); !errors.Is(err, ErrNoSession) {
		t.Fatalf("unknown session: got %v", err)
	}
}

func newState() game.State {
	return game.State{
		Vitals:    map[content.Vital]int{content.Energie: 100, content.Faim: 80},
		Pos:       game.Pos{Island: "ile", Row: 2, Col: 3},
		Start:     game.Pos{Island: "ile", Row: 2, Col: 3},
		Inventory: map[string]int{"noix_de_coco": 2},
		Equipped:  map[string]string{},
		Aptitudes: map[string]int{},
		Level:     1,
	}
}

func TestPlayerRoundTrip(t *testing.T) {
	s := openTest(t)
	uid := registerUser(t, s, "robinson", "secret1")
	if _, err := s.GetPlayer(uid); !errors.Is(err, ErrNoPlayer) {
		t.Fatalf("GetPlayer before create: %v", err)
	}
	if err := s.WithPlayer(uid, func(*game.State) error { return nil }); !errors.Is(err, ErrNoPlayer) {
		t.Fatalf("WithPlayer before create: %v", err)
	}
	st := newState()
	camp := game.Pos{Island: "ile", Row: 1, Col: 1}
	st.Camp = &camp
	if err := s.CreatePlayer(uid, st); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetPlayer(uid)
	if err != nil {
		t.Fatal(err)
	}
	if got.Vitals[content.Faim] != 80 || got.Inventory["noix_de_coco"] != 2 || got.Camp == nil || *got.Camp != camp || got.Pos != st.Pos {
		t.Fatalf("round trip mismatch: %+v", got)
	}
}

func TestPlayerNilMapsNormalised(t *testing.T) {
	s := openTest(t)
	uid := registerUser(t, s, "robinson", "secret1")
	if err := s.CreatePlayer(uid, game.State{Level: 1}); err != nil {
		t.Fatal(err)
	}
	check := func(st *game.State) {
		t.Helper()
		if st.Vitals == nil || st.Inventory == nil || st.Equipped == nil || st.Aptitudes == nil {
			t.Fatalf("nil maps after load: %+v", st)
		}
	}
	got, err := s.GetPlayer(uid)
	if err != nil {
		t.Fatal(err)
	}
	check(got)
	if err := s.WithPlayer(uid, func(st *game.State) error { check(st); return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestWithPlayerSerializes(t *testing.T) {
	s := openTest(t)
	uid := registerUser(t, s, "robinson", "secret1")
	if err := s.CreatePlayer(uid, newState()); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 50)
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- s.WithPlayer(uid, func(st *game.State) error {
				st.Vitals[content.Energie] -= 1
				return nil
			})
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("WithPlayer: %v", err)
		}
	}
	got, err := s.GetPlayer(uid)
	if err != nil {
		t.Fatal(err)
	}
	if got.Vitals[content.Energie] != 50 {
		t.Fatalf("Energie = %d, want 50", got.Vitals[content.Energie])
	}
}

func TestWithPlayerRollbackOnError(t *testing.T) {
	s := openTest(t)
	uid := registerUser(t, s, "robinson", "secret1")
	if err := s.CreatePlayer(uid, newState()); err != nil {
		t.Fatal(err)
	}
	boom := errors.New("boom")
	err := s.WithPlayer(uid, func(st *game.State) error {
		st.Vitals[content.Energie] = 1
		st.Inventory["noix_de_coco"] = 99
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("WithPlayer err = %v, want boom", err)
	}
	got, err := s.GetPlayer(uid)
	if err != nil {
		t.Fatal(err)
	}
	if got.Vitals[content.Energie] != 100 || got.Inventory["noix_de_coco"] != 2 {
		t.Fatalf("state changed after failing fn: %+v", got)
	}
}

func TestListInvites(t *testing.T) {
	s := openTest(t)
	now := time.Unix(1000, 0)
	s.SetClock(func() time.Time { return now })
	free, err := s.CreateInvite(7)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Hour)
	used, err := s.CreateInvite(0)
	if err != nil {
		t.Fatal(err)
	}
	uid, err := s.Register("Vendredi", "secret1", used, "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.ListInvites()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d invites", len(got))
	}
	if got[0].Code != used || got[0].UsedBy != uid || got[0].UsedByLogin != "Vendredi" || got[0].CreatedAt.Unix() != now.Unix() {
		t.Errorf("newest invite %+v", got[0])
	}
	if got[1].Code != free || got[1].CreatedBy != 7 || got[1].UsedBy != 0 || got[1].UsedByLogin != "" {
		t.Errorf("oldest invite %+v", got[1])
	}
}

func TestListPlayers(t *testing.T) {
	s := openTest(t)
	b := registerUser(t, s, "bob", "secret1")
	a := registerUser(t, s, "Alice", "secret1")
	registerUser(t, s, "nostate", "secret1")
	for uid, lvl := range map[int64]int{a: 3, b: 1} {
		st := game.State{Level: lvl, Pos: game.Pos{Island: "ile1", Row: 2, Col: int(uid)}}
		if err := s.CreatePlayer(uid, st); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListPlayers()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Login != "Alice" || got[1].Login != "bob" {
		t.Fatalf("players %+v", got)
	}
	if got[0].UID != a || got[0].Level != 3 || got[0].Island != "ile1" || got[0].Row != 2 || got[0].Col != int(a) {
		t.Errorf("alice %+v", got[0])
	}
}

func TestListPlayersCorruptState(t *testing.T) {
	s := openTest(t)
	a := registerUser(t, s, "Alice", "secret1")
	b := registerUser(t, s, "bob", "secret1")
	if err := s.CreatePlayer(a, game.State{Level: 2}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreatePlayer(b, game.State{Level: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE players SET state_json = '{garbage' WHERE user_id = ?`, a); err != nil {
		t.Fatal(err)
	}
	got, err := s.ListPlayers()
	if err != nil || len(got) != 2 {
		t.Fatalf("ListPlayers: %v, %+v", err, got)
	}
	if !got[0].Corrupt || got[0].UID != a || got[0].Login != "Alice" {
		t.Errorf("corrupt row %+v", got[0])
	}
	if got[1].Corrupt || got[1].Level != 1 {
		t.Errorf("healthy row %+v", got[1])
	}
}

func TestSessionSlides(t *testing.T) {
	s := openTest(t)
	uid := registerUser(t, s, "robinson", "secret1")
	t0 := time.Date(2026, 11, 21, 12, 0, 0, 0, time.UTC)
	now := t0
	s.SetClock(func() time.Time { return now })
	short, _, err := s.NewSession(uid, false)
	if err != nil {
		t.Fatal(err)
	}
	long, _, err := s.NewSession(uid, true)
	if err != nil {
		t.Fatal(err)
	}

	now = t0.Add(30 * time.Minute) // extended less than 1 h ago: unchanged
	got, err := s.SessionUser(short)
	if err != nil || got.Extended || !got.ExpiresAt.Equal(t0.Add(24*time.Hour)) || got.Remember {
		t.Fatalf("after 30 min: %+v, %v", got, err)
	}

	now = t0.Add(2 * time.Hour)
	got, err = s.SessionUser(short)
	if err != nil || !got.Extended || !got.ExpiresAt.Equal(now.Add(24*time.Hour)) {
		t.Fatalf("after 2 h: %+v, %v", got, err)
	}
	got, err = s.SessionUser(long)
	if err != nil || !got.Extended || !got.Remember || !got.ExpiresAt.Equal(now.Add(30*24*time.Hour)) {
		t.Fatalf("remember after 2 h: %+v, %v", got, err)
	}

	now = t0.Add(25 * time.Hour) // past the original 24 h, within the slid one
	if got, err := s.SessionUser(short); err != nil || got.UserID != uid {
		t.Fatalf("slid session: %+v, %v", got, err)
	}
	now = now.Add(25 * time.Hour)
	if _, err := s.SessionUser(short); !errors.Is(err, ErrNoSession) {
		t.Fatalf("idle 25 h: %v", err)
	}
}

func TestSessionsMigratesOldTable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE sessions (token TEXT PRIMARY KEY, user_id INTEGER NOT NULL, expires_at INTEGER NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	uid := registerUser(t, s, "robinson", "secret1")
	tok, _, err := s.NewSession(uid, true)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.SessionUser(tok); err != nil || got.UserID != uid || !got.Remember {
		t.Fatalf("%+v, %v", got, err)
	}
}

func TestEnsureAdminRefusesTakeover(t *testing.T) {
	s := openTest(t)
	registerUser(t, s, "robinson", "secret1")
	if err := s.EnsureAdmin("Robinson", "new-pass"); err == nil {
		t.Fatal("existing player account taken over")
	}
	if _, err := s.Authenticate("robinson", "secret1"); err != nil {
		t.Fatalf("player password changed: %v", err)
	}
	if err := s.EnsureAdmin("ad min!", "new-pass"); !errors.Is(err, ErrLoginInvalid) {
		t.Fatalf("invalid login: %v", err)
	}
}

func TestLogin(t *testing.T) {
	s := openTest(t)
	uid := registerUser(t, s, "Robinson", "vendredi")
	if got, err := s.Login(uid); err != nil || got != "Robinson" {
		t.Errorf("Login = %q, %v", got, err)
	}
	if _, err := s.Login(uid + 99); err == nil {
		t.Error("Login of an unknown user succeeded")
	}
}

func TestStartItemAndMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, login TEXT NOT NULL UNIQUE COLLATE NOCASE, pass_hash TEXT NOT NULL, is_admin INTEGER NOT NULL DEFAULT 0, created_at INTEGER NOT NULL);
INSERT INTO users(id, login, pass_hash, created_at) VALUES(1, 'old', 'x', 0)`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	for i := 0; i < 2; i++ { // reopening must be idempotent
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if v, err := s.StartItem(1); err != nil || v != "" {
			t.Errorf("legacy StartItem = %q, %v", v, err)
		}
		code, _ := s.CreateInvite(0)
		if i == 0 {
			uid, err := s.Register("neuf", "secret1", code, "machette_a_bois")
			if err != nil {
				t.Fatal(err)
			}
			if v, _ := s.StartItem(uid); v != "machette_a_bois" {
				t.Errorf("StartItem = %q", v)
			}
		}
		s.Close()
	}
}
