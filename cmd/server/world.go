package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
	"km650/internal/web"
)

// Lengths of the windows the admin opens (the calendar of plan 4 has no notion of "now"): a week-end event lasts its
// calendar length, Friday 12:00 to Monday 12:00 (wiki); a micro-event its longest calendar length; the ruins one day
// (the calendar opens them for the Sunday). Guesses for the admin, not rules of the game.
const (
	weekendEventLength = 72 * time.Hour
	adminRuinsLength   = 24 * time.Hour
)

// worldAdapter is web.World on the living world engine of plan 4: the commands write store overrides
// (store.PutWorldOverride), which game.WorldAt reads through cfg.World.OverridesAt. One adapter per handler version,
// on that version's content and configuration.
type worldAdapter struct {
	st  *store.Store
	c   *content.Content
	cfg config.Config
}

func newWorldAdapter(st *store.Store, c *content.Content, cfg config.Config) *worldAdapter {
	if cfg.World.OverridesAt == nil {
		cfg.World.OverridesAt = func(now time.Time) config.WorldOverrides {
			o, err := st.WorldOverrides(now)
			if err != nil {
				return config.WorldOverrides{}
			}
			return o
		}
	}
	return &worldAdapter{st: st, c: c, cfg: cfg}
}

var _ web.World = (*worldAdapter)(nil)

// eventLength is the window of an event the admin starts or schedules.
func (w *worldAdapter) eventLength(ev content.Event) time.Duration {
	if ev.Kind == content.EventMicro {
		return time.Duration(max(w.cfg.World.Events.MicroMaxMinutes, 1)) * time.Minute
	}
	return weekendEventLength
}

// Events lists the catalogue events: active now (calendar or override), and the next start the admin scheduled.
func (w *worldAdapter) Events() []web.WorldEvent {
	now := time.Now()
	active := map[string]bool{}
	for _, e := range game.WorldAt(w.c, w.cfg, now).Events {
		active[e.ID] = true
	}
	next := map[string]time.Time{}
	if list, err := w.st.ListWorldOverrides(); err == nil {
		for _, o := range list {
			if o.Kind == store.OverrideEvent && o.Open && o.From.After(now) && (next[o.Event].IsZero() || o.From.Before(next[o.Event])) {
				next[o.Event] = o.From
			}
		}
	}
	out := make([]web.WorldEvent, 0, len(w.c.Events.Events))
	for _, e := range w.c.Events.Events {
		out = append(out, web.WorldEvent{ID: e.ID, Name: e.Name, Next: next[e.ID], Active: active[e.ID]})
	}
	return out
}

func (w *worldAdapter) event(id string) (content.Event, error) {
	ev, ok := game.EventByID(w.c, id)
	if !ok {
		return ev, fmt.Errorf("événement inconnu : %q", id)
	}
	return ev, nil
}

// TriggerEvent forces the event from now over its length.
func (w *worldAdapter) TriggerEvent(id string, now time.Time) error {
	ev, err := w.event(id)
	if err != nil {
		return err
	}
	_, err = w.st.PutWorldOverride(store.WorldOverride{Kind: store.OverrideEvent, Event: ev.ID, Open: true, From: now, Until: now.Add(w.eventLength(ev))})
	return err
}

// ScheduleEvent forces the event from at over its length (a one-off addition to the calendar).
func (w *worldAdapter) ScheduleEvent(id string, at time.Time) error {
	ev, err := w.event(id)
	if err != nil {
		return err
	}
	_, err = w.st.PutWorldOverride(store.WorldOverride{Kind: store.OverrideEvent, Event: ev.ID, Open: true, From: at, Until: at.Add(w.eventLength(ev))})
	return err
}

// OpenRuins opens the ruins from now for a day; it refuses when they are already open.
func (w *worldAdapter) OpenRuins(now time.Time) error {
	if st := w.Status(now); !st.RuinsOpenUntil.IsZero() {
		return fmt.Errorf("les ruines sont déjà ouvertes jusqu'au %s", st.RuinsOpenUntil.In(w.cfg.Location).Format("2006-01-02 15:04"))
	}
	_, err := w.st.PutWorldOverride(store.WorldOverride{Kind: store.OverrideRuins, Open: true, From: now, Until: now.Add(adminRuinsLength)})
	return err
}

// Status is the world at now: ruins open until (the end of the override in force, else the end of the calendar day),
// and the names of the active events.
func (w *worldAdapter) Status(now time.Time) web.WorldStatus {
	world := game.WorldAt(w.c, w.cfg, now)
	var st web.WorldStatus
	if world.RuinsOpen {
		for _, o := range w.cfg.World.At(now).Ruins {
			if o.Contains(now) && o.Open {
				st.RuinsOpenUntil = o.Until
			}
		}
		if st.RuinsOpenUntil.IsZero() {
			y, m, d := now.In(w.cfg.Location).Date()
			st.RuinsOpenUntil = time.Date(y, m, d+1, 0, 0, 0, 0, w.cfg.Location)
		}
	}
	var names []string
	for _, e := range world.Events {
		if ev, ok := game.EventByID(w.c, e.ID); ok {
			names = append(names, ev.Name)
		}
	}
	sort.Strings(names)
	st.CurrentEvent = strings.Join(names, ", ")
	return st
}
