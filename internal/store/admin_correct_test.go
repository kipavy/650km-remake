package store

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
)

func correctionFixture(t *testing.T) (*Store, *content.Content, config.Config, int64, time.Time) {
	t.Helper()
	c, err := content.Load("../content/testdata/mini")
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	s := openTest(t)
	uid := registerUser(t, s, "Robinson", "vendredi")
	start := time.Date(2026, 11, 21, 9, 0, 0, 0, time.UTC)
	island, row, col, err := c.StartPos()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.CreatePlayer(uid, game.NewState(c, cfg, game.Pos{Island: island, Row: row, Col: col}, start)); err != nil {
		t.Fatal(err)
	}
	return s, c, cfg, uid, start
}

func setFaim(v int) func(*game.State) (map[string][2]any, error) {
	return func(st *game.State) (map[string][2]any, error) {
		return game.Apply(st, nil, config.Default(), game.Correction{Faim: &v})
	}
}

func TestCorrectionAfterAdvance(t *testing.T) {
	s, c, cfg, uid, start := correctionFixture(t)
	now := start.Add(3 * time.Hour)
	s.SetClock(func() time.Time { return now })
	var before int
	err := s.CorrectPlayer(uid, 1, "faim mal comptée", c, cfg, now, func(st *game.State) (map[string][2]any, error) {
		before = st.Vitals[content.Faim]
		v := 80
		return game.Apply(st, c, cfg, game.Correction{Faim: &v})
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := 100 - 3*cfg.Decay[content.Faim]; before != want {
		t.Errorf("faim seen by the correction %d, want %d (advanced first)", before, want)
	}
	st, _ := s.GetPlayer(uid)
	if st.Vitals[content.Faim] != 80 {
		t.Errorf("faim %d, want 80", st.Vitals[content.Faim])
	}
	if !st.LastHour.Equal(now.Truncate(time.Hour)) {
		t.Errorf("LastHour %v, want %v", st.LastHour, now)
	}
	var updated int64
	s.db.QueryRow(`SELECT updated_at FROM players WHERE user_id = ?`, uid).Scan(&updated)
	if updated != now.Unix() {
		t.Errorf("updated_at %d, want %d", updated, now.Unix())
	}
	// a later read does not decay again the hours already counted
	game.Advance(st, c, cfg, now)
	if st.Vitals[content.Faim] != 80 {
		t.Errorf("faim after a second Advance %d", st.Vitals[content.Faim])
	}
	lines, _ := s.ListAudit(uid, 10)
	if len(lines) != 1 || lines[0].Kind != AuditPlayerFix || lines[0].AdminID != 1 {
		t.Fatalf("audit %+v", lines)
	}
	var detail struct {
		Motif string
		Diff  map[string][2]int
	}
	if err := json.Unmarshal([]byte(lines[0].Detail), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.Motif != "faim mal comptée" || detail.Diff["faim"] != [2]int{before, 80} {
		t.Errorf("detail %s", lines[0].Detail)
	}
}

func TestCorrectPlayerAtomic(t *testing.T) {
	s, c, cfg, uid, start := correctionFixture(t)
	if _, err := s.db.Exec(`ALTER TABLE admin_audit RENAME TO admin_audit_off`); err != nil {
		t.Fatal(err)
	}
	var raw0 string
	s.db.QueryRow(`SELECT state_json FROM players WHERE user_id = ?`, uid).Scan(&raw0)
	err := s.CorrectPlayer(uid, 1, "test", c, cfg, start, func(st *game.State) (map[string][2]any, error) {
		v := 80
		return game.Apply(st, c, cfg, game.Correction{Faim: &v})
	})
	if err == nil {
		t.Fatal("correction committed without its audit line")
	}
	var raw1 string
	s.db.QueryRow(`SELECT state_json FROM players WHERE user_id = ?`, uid).Scan(&raw1)
	if raw0 != raw1 {
		t.Error("state changed although the audit insert failed")
	}
}

func TestCorrectPlayerRefusalNoAudit(t *testing.T) {
	s, c, cfg, uid, start := correctionFixture(t)
	err := s.CorrectPlayer(uid, 1, "test", c, cfg, start, func(st *game.State) (map[string][2]any, error) {
		v := 150
		return game.Apply(st, c, cfg, game.Correction{Sante: &v})
	})
	if !errors.Is(err, game.ErrRefused) {
		t.Fatalf("err %v", err)
	}
	if lines, _ := s.ListAudit(0, 10); len(lines) != 0 {
		t.Errorf("audit lines after a refusal: %+v", lines)
	}
	if err := s.CorrectPlayer(uid, 1, "  ", c, cfg, start, setFaim(10)); !errors.Is(err, ErrMotif) {
		t.Errorf("blank motif: %v", err)
	}
	if err := s.CorrectPlayer(uid, 1, strings.Repeat("x", 201), c, cfg, start, setFaim(10)); !errors.Is(err, ErrMotif) {
		t.Errorf("long motif: %v", err)
	}
}
