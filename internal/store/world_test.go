package store

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"km650/internal/config"
)

func TestWorldOverridesMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(oldSchema); err != nil {
		t.Fatal(err)
	}
	raw.Close()
	for i := 0; i < 2; i++ {
		s, err := Open(path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		var n int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name = '4a-001-world_overrides'`).Scan(&n); err != nil || n != 1 {
			t.Fatalf("open %d: migration rows %d, err %v", i, n, err)
		}
		if !tableExists(t, s, "world_overrides") {
			t.Fatal("world_overrides missing")
		}
		if st, err := s.GetPlayer(7); err != nil || st.Level != 4 {
			t.Fatalf("player lost: %+v, %v", st, err)
		}
		s.Close()
	}
}

func TestWorldOverridesStore(t *testing.T) {
	s, err := Open(filepath.Join(t.TempDir(), "w.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	t0 := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	s.SetClock(func() time.Time { return t0 })
	put := func(o WorldOverride) int64 {
		t.Helper()
		id, err := s.PutWorldOverride(o)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	ruins := put(WorldOverride{Kind: OverrideRuins, Open: true, From: t0, Until: t0.Add(2 * time.Hour)})
	put(WorldOverride{Kind: OverrideNowel, Open: true, From: t0.Add(-time.Hour), Until: t0.Add(time.Hour)})
	put(WorldOverride{Kind: OverrideEvent, Event: "tempete_de_feuilles", Open: true, From: t0, Until: t0.Add(time.Hour)})
	put(WorldOverride{Kind: OverrideHakaReroll, From: t0, Until: t0.Add(24 * time.Hour)})
	put(WorldOverride{Kind: OverrideRuins, Open: false, From: t0.Add(5 * time.Hour), Until: t0.Add(6 * time.Hour)}) // later window

	for _, bad := range []WorldOverride{
		{Kind: "nope", From: t0, Until: t0.Add(time.Hour)},
		{Kind: OverrideRuins, From: t0, Until: t0},
		{Kind: OverrideEvent, From: t0, Until: t0.Add(time.Hour)}, // no event id
	} {
		if _, err := s.PutWorldOverride(bad); err == nil {
			t.Errorf("%+v accepted", bad)
		}
	}

	got, err := s.WorldOverrides(t0.Add(30 * time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	want := config.WorldOverrides{
		Events:     []config.EventWindow{{ID: "tempete_de_feuilles", Window: config.Window{From: t0, Until: t0.Add(time.Hour), Open: true}}},
		Ruins:      []config.Window{{From: t0, Until: t0.Add(2 * time.Hour), Open: true}},
		Nowel:      []config.Window{{From: t0.Add(-time.Hour), Until: t0.Add(time.Hour), Open: true}},
		HakaReroll: 1,
	}
	if !equalOverrides(got, want) {
		t.Fatalf("WorldOverrides =\n%+v\nwant\n%+v", got, want)
	}
	if got, _ := s.WorldOverrides(t0.Add(5*time.Hour + time.Minute)); len(got.Ruins) != 1 || got.Ruins[0].Open || len(got.Events) != 0 || got.HakaReroll != 1 {
		t.Errorf("at +5h: %+v", got)
	}

	list, err := s.ListWorldOverrides()
	if err != nil || len(list) != 5 || list[0].ID != ruins || list[0].Created != t0 {
		t.Fatalf("list %+v, err %v", list, err)
	}
	if err := s.DeleteWorldOverride(ruins); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.WorldOverrides(t0.Add(30 * time.Minute)); len(got.Ruins) != 0 {
		t.Errorf("deleted override still read: %+v", got)
	}
	if err := s.DeleteWorldOverride(ruins); err == nil {
		t.Error("deleting twice succeeded")
	}
}

func equalOverrides(a, b config.WorldOverrides) bool {
	eqW := func(x, y config.Window) bool {
		return x.From.Equal(y.From) && x.Until.Equal(y.Until) && x.Open == y.Open
	}
	if len(a.Events) != len(b.Events) || len(a.Ruins) != len(b.Ruins) || len(a.Nowel) != len(b.Nowel) || a.HakaReroll != b.HakaReroll {
		return false
	}
	for i := range a.Events {
		if a.Events[i].ID != b.Events[i].ID || !eqW(a.Events[i].Window, b.Events[i].Window) {
			return false
		}
	}
	for i := range a.Ruins {
		if !eqW(a.Ruins[i], b.Ruins[i]) {
			return false
		}
	}
	for i := range a.Nowel {
		if !eqW(a.Nowel[i], b.Nowel[i]) {
			return false
		}
	}
	return true
}
