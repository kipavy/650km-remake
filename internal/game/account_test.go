package game

import (
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func TestRepairAccount(t *testing.T) {
	c := loadMini(t)
	s := NewState(c, config.Default(), Pos{Island: "test", Row: 1, Col: 2}, time.Date(2026, 11, 21, 17, 0, 0, 0, time.UTC))
	Repair(&s, c)
	if RepairAccount(&s, c) {
		t.Fatal("a valid state was changed")
	}
	s.Inventory["bois"] = -3
	s.Inventory["feuille"] = 0
	s.Vitals[content.Faim] = 140
	if !RepairAccount(&s, c) {
		t.Fatal("not repaired")
	}
	if _, ok := s.Inventory["bois"]; ok || s.Vitals[content.Faim] != 100 {
		t.Errorf("inventory %v, faim %d", s.Inventory, s.Vitals[content.Faim])
	}
}
