package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"km650/internal/config"
)

// Kinds of world override (world_overrides.kind).
const (
	OverrideEvent      = "event"       // forces (Open) or cancels the catalogue event Event over the window
	OverrideRuins      = "ruins"       // opens (Open) or closes the ruins over the window
	OverrideNowel      = "nowel"       // opens (Open) or closes Nowel over the window
	OverrideHakaReroll = "haka_reroll" // a new Haka draw while the window lasts (set it up to the end of the Haka week)
)

var ErrNoWorldOverride = errors.New("store: no such world override")

// WorldOverride is one admin override of the world calendar, over [From, Until).
type WorldOverride struct {
	ID          int64
	Kind        string
	Event       string // catalogue event id (OverrideEvent)
	Open        bool
	From, Until time.Time
	Created     time.Time
}

type overridePayload struct {
	Event string `json:"event,omitempty"`
	Open  bool   `json:"open,omitempty"`
}

// PutWorldOverride records o and returns its id. The times are kept to the second.
func (s *Store) PutWorldOverride(o WorldOverride) (int64, error) {
	switch {
	case o.Kind != OverrideEvent && o.Kind != OverrideRuins && o.Kind != OverrideNowel && o.Kind != OverrideHakaReroll:
		return 0, fmt.Errorf("store: unknown world override kind %q", o.Kind)
	case !o.Until.After(o.From):
		return 0, fmt.Errorf("store: world override ends (%v) before it starts (%v)", o.Until, o.From)
	case o.Kind == OverrideEvent && o.Event == "":
		return 0, errors.New("store: event override without event id")
	}
	payload, err := json.Marshal(overridePayload{Event: o.Event, Open: o.Open})
	if err != nil {
		return 0, err
	}
	r, err := s.db.Exec(`INSERT INTO world_overrides (kind, payload_json, from_at, until_at, created_at) VALUES (?, ?, ?, ?, ?)`,
		o.Kind, string(payload), o.From.Unix(), o.Until.Unix(), s.now().Unix())
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// DeleteWorldOverride removes an override.
func (s *Store) DeleteWorldOverride(id int64) error {
	r, err := s.db.Exec(`DELETE FROM world_overrides WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, err := r.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrNoWorldOverride
	}
	return nil
}

// ListWorldOverrides returns every override, oldest first (admin).
func (s *Store) ListWorldOverrides() ([]WorldOverride, error) {
	return s.worldOverrides(`SELECT id, kind, payload_json, from_at, until_at, created_at FROM world_overrides ORDER BY id`)
}

// WorldOverrides returns the overrides in force at now (From <= now < Until), in creation order (the last one wins),
// as game.WorldAt reads them in cfg.World.
func (s *Store) WorldOverrides(now time.Time) (config.WorldOverrides, error) {
	var out config.WorldOverrides
	list, err := s.worldOverrides(`SELECT id, kind, payload_json, from_at, until_at, created_at FROM world_overrides
		WHERE from_at <= ? AND until_at > ? ORDER BY id`, now.Unix(), now.Unix())
	if err != nil {
		return out, err
	}
	for _, o := range list {
		w := config.Window{From: o.From, Until: o.Until, Open: o.Open}
		if !w.Contains(now) {
			continue // the second boundaries of the query
		}
		switch o.Kind {
		case OverrideEvent:
			out.Events = append(out.Events, config.EventWindow{ID: o.Event, Window: w})
		case OverrideRuins:
			out.Ruins = append(out.Ruins, w)
		case OverrideNowel:
			out.Nowel = append(out.Nowel, w)
		case OverrideHakaReroll:
			out.HakaReroll++
		}
	}
	return out, nil
}

func (s *Store) worldOverrides(query string, args ...any) ([]WorldOverride, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WorldOverride
	for rows.Next() {
		var (
			o                    WorldOverride
			payload              string
			from, until, created int64
		)
		if err := rows.Scan(&o.ID, &o.Kind, &payload, &from, &until, &created); err != nil {
			return nil, err
		}
		var p overridePayload
		if err := json.Unmarshal([]byte(payload), &p); err != nil {
			return nil, fmt.Errorf("store: world override %d: %w", o.ID, err)
		}
		o.Event, o.Open = p.Event, p.Open
		o.From, o.Until, o.Created = time.Unix(from, 0).UTC(), time.Unix(until, 0).UTC(), time.Unix(created, 0).UTC()
		out = append(out, o)
	}
	return out, rows.Err()
}
