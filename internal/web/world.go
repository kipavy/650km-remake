package web

import (
	"errors"
	"time"
)

// World is what the admin needs from the living world engine (plan 4), which implements or adapts it
// (cmd/server/world.go). The admin holds no rule of the world: it validates its forms and calls this interface.
type World interface {
	Events() []WorldEvent                        // id, name, next scheduled time, active
	TriggerEvent(id string, now time.Time) error // starts it now
	ScheduleEvent(id string, at time.Time) error // one-off override of the calendar
	OpenRuins(now time.Time) error
	Status(now time.Time) WorldStatus // ruins open until, current event
}

// WorldEvent is one event of the world calendar.
type WorldEvent struct {
	ID, Name string
	Next     time.Time // zero when not scheduled
	Active   bool
}

// WorldStatus is the current state of the world.
type WorldStatus struct {
	RuinsOpenUntil time.Time // zero when closed
	CurrentEvent   string    // name, "" when none
}

// ErrWorldUnavailable is returned by every command of noWorld.
var ErrWorldUnavailable = errors.New("monde vivant non disponible (plan 4 non fusionné)")

// noWorld stands for the engine until plan 4 is merged.
type noWorld struct{}

func (noWorld) Events() []WorldEvent                  { return nil }
func (noWorld) TriggerEvent(string, time.Time) error  { return ErrWorldUnavailable }
func (noWorld) ScheduleEvent(string, time.Time) error { return ErrWorldUnavailable }
func (noWorld) OpenRuins(time.Time) error             { return ErrWorldUnavailable }
func (noWorld) Status(time.Time) WorldStatus          { return WorldStatus{} }

// WithWorld connects the admin to the living world engine.
func WithWorld(w World) Option {
	return func(s *server) { s.adm.world = w }
}

// world is the engine, or noWorld without WithWorld.
func (s *server) world() (World, bool) {
	if s.adm.world == nil {
		return noWorld{}, false
	}
	return s.adm.world, true
}
