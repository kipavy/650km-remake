package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWorldSeedLoads(t *testing.T) {
	if Default().World.Seed != DefaultWorldSeed {
		t.Fatalf("default seed %d", Default().World.Seed)
	}
	p := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(p, []byte("world:\n  seed: 42\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(p)
	if err != nil || c.World.Seed != 42 {
		t.Fatalf("seed %d, err %v", c.World.Seed, err)
	}
}

// The world sections belong to the sub-plans: until one declares a key, it is unknown.
func TestWorldSectionsStrict(t *testing.T) {
	for _, sec := range []string{"world", "events", "haka", "ruins", "tickets", "nowel", "ancients"} {
		p := filepath.Join(t.TempDir(), "c.yaml")
		if err := os.WriteFile(p, []byte(sec+":\n  nope: 1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(p); err == nil {
			t.Errorf("%s.nope accepted", sec)
		}
	}
}

func TestWorldOverridesAt(t *testing.T) {
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	w := Window{From: t0, Until: t0.Add(time.Hour), Open: true}
	if !w.Contains(t0) || w.Contains(t0.Add(time.Hour)) || w.Contains(t0.Add(-time.Second)) {
		t.Fatal("Contains: want [From, Until)")
	}
	cfg := Default().World
	cfg.Overrides = WorldOverrides{Ruins: []Window{w}, HakaReroll: 1}
	calls := 0
	cfg.OverridesAt = func(now time.Time) WorldOverrides {
		calls++
		return WorldOverrides{Nowel: []Window{w}, HakaReroll: 2}
	}
	got := cfg.At(t0)
	if calls != 1 || len(got.Ruins) != 1 || len(got.Nowel) != 1 || got.HakaReroll != 3 {
		t.Fatalf("At = %+v (calls %d)", got, calls)
	}
	if len(cfg.Overrides.Nowel) != 0 {
		t.Fatal("At changed the fixed overrides")
	}
}
