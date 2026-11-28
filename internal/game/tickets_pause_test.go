package game

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
)

func TestTicketRefusedDuringPause(t *testing.T) {
	c := ticketsMini(t)
	cfg := config.Default()
	now := paris(2026, 12, 1, 12, 0)
	s := NewState(c, cfg, start, now)
	if err := Pause(&s, c, cfg, now); err != nil {
		t.Fatal(err)
	}
	later := now.Add(time.Hour)
	Advance(&s, c, cfg, later)
	before := clone(s)
	_, err := Scratch(&s, c, cfg, NewRNG(1), "grattageAventure", later)
	if !errors.Is(err, ErrRefused) || !strings.HasSuffix(err.Error(), PausedMessage) {
		t.Fatalf("scratch during a pause: %v", err)
	}
	if !reflect.DeepEqual(s, before) {
		t.Error("the refusal changed the state")
	}
}
