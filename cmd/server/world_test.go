package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/store"
)

func TestWorldAdapter(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "w.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	w := newWorldAdapter(st, c, config.Default())
	if len(c.Events.Events) < 2 {
		t.Fatal("data has fewer than 2 events")
	}
	first, second := c.Events.Events[0], c.Events.Events[1]
	now := time.Now()

	if err := w.TriggerEvent("inconnu", now); err == nil {
		t.Error("unknown event triggered")
	}
	if err := w.TriggerEvent(first.ID, now); err != nil {
		t.Fatal(err)
	}
	if s := w.Status(now); !strings.Contains(s.CurrentEvent, first.Name) {
		t.Errorf("status %+v lacks %q", s, first.Name)
	}
	at := now.Add(48 * time.Hour).Truncate(time.Minute)
	if err := w.ScheduleEvent(second.ID, at); err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, e := range w.Events() {
		switch e.ID {
		case first.ID:
			found++
			if !e.Active {
				t.Errorf("%s not active after its trigger", e.ID)
			}
		case second.ID:
			found++
			if !e.Next.Equal(at) {
				t.Errorf("%s next %v, want %v", e.ID, e.Next, at)
			}
		}
	}
	if found != 2 {
		t.Errorf("events %+v", w.Events())
	}

	// ruins: opened by the admin unless the calendar already opens them now
	if w.Status(now).RuinsOpenUntil.IsZero() {
		if err := w.OpenRuins(now); err != nil {
			t.Fatal(err)
		}
		if until := w.Status(now).RuinsOpenUntil; !until.Equal(now.Add(adminRuinsLength).Truncate(time.Second)) && !until.Equal(now.Add(adminRuinsLength)) {
			t.Errorf("ruins open until %v", until)
		}
	}
	if err := w.OpenRuins(now); err == nil || !strings.Contains(err.Error(), "déjà ouvertes") {
		t.Errorf("second opening: %v", err)
	}
	list, _ := st.ListWorldOverrides()
	if len(list) < 2 {
		t.Errorf("overrides %+v", list)
	}
}

func TestLiveHandlerHasWorld(t *testing.T) {
	e := newReloadEnv(t)
	body := e.do(t, "GET", "/admin/", nil, e.admin).Body.String()
	if strings.Contains(body, "non disponible (plan 4 non fusionné)") || !strings.Contains(body, "Monde vivant") {
		t.Error("the admin of the live handler has no world")
	}
}
