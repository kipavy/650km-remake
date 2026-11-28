package store

import (
	"context"
	"strings"
	"testing"

	"km650/internal/content"
	"km650/internal/game"
)

func TestCheckStatesOrphans(t *testing.T) {
	s, c, _, uid, _ := correctionFixture(t)
	if err := s.WithPlayer(uid, func(st *game.State) error { st.Inventory["bois"] = 3; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := s.CheckStates(c, c); err != nil {
		t.Fatalf("same content: %v", err)
	}
	next, _ := content.Load("../content/testdata/mini")
	delete(next.Resources, "bois")
	err := s.CheckStates(next, c)
	if err == nil || !strings.Contains(err.Error(), `"bois"`) || !strings.Contains(err.Error(), "1 joueur") {
		t.Fatalf("err %v", err)
	}
	// an id the current content already lacks is not a new break
	cur, _ := content.Load("../content/testdata/mini")
	delete(cur.Resources, "bois")
	if err := s.CheckStates(next, cur); err != nil {
		t.Errorf("old orphan blocks: %v", err)
	}
	// unreadable states are skipped
	s.db.Exec(`UPDATE players SET state_json = '{x' WHERE user_id = ?`, uid)
	if err := s.CheckStates(next, c); err != nil {
		t.Errorf("unreadable state blocks: %v", err)
	}
}

func TestPing(t *testing.T) {
	s := openTest(t)
	if err := s.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if err := s.Ping(context.Background()); err == nil {
		t.Error("closed store pings")
	}
}
