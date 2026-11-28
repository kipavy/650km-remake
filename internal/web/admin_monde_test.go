package web

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

type worldCall struct {
	op, id string
	at     time.Time
}

type fakeWorld struct {
	calls []worldCall
	err   error
}

func (f *fakeWorld) Events() []WorldEvent {
	return []WorldEvent{{ID: "tempete", Name: "Tempête", Next: fixedNow.Add(48 * time.Hour)}, {ID: "maree", Name: "Grande marée", Active: true}}
}
func (f *fakeWorld) TriggerEvent(id string, now time.Time) error {
	f.calls = append(f.calls, worldCall{"trigger", id, now})
	return f.err
}
func (f *fakeWorld) ScheduleEvent(id string, at time.Time) error {
	f.calls = append(f.calls, worldCall{"schedule", id, at})
	return f.err
}
func (f *fakeWorld) OpenRuins(now time.Time) error {
	f.calls = append(f.calls, worldCall{"ruins", "", now})
	return f.err
}
func (f *fakeWorld) Status(time.Time) WorldStatus {
	return WorldStatus{CurrentEvent: "Grande marée", RuinsOpenUntil: fixedNow.Add(time.Hour)}
}

func TestAdminMondeStub(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.admin(t)
	body := e.get(t, c, "/admin/")
	if !strings.Contains(body, "Monde vivant non disponible (plan 4 non fusionné)") || !strings.Contains(body, "disabled") {
		t.Error("stub notice or disabled buttons missing")
	}
	for path, form := range map[string]url.Values{
		"/admin/monde/evenement":  {"id": {"tempete"}},
		"/admin/monde/programmer": {"id": {"tempete"}, "quand": {"2026-12-01T18:00"}},
		"/admin/monde/ruines":     {},
	} {
		f := e.adminPost(t, c, path, "/admin/", form)
		if fl, _ := decodeFlash(f.Value); !fl.Error || !strings.Contains(fl.Messages[0], "non disponible") {
			t.Errorf("%s: flash %+v", path, fl)
		}
	}
	if lines, _ := e.st.ListAudit(0, 10); len(lines) != 0 {
		t.Errorf("audit lines for refused commands: %+v", lines)
	}
}

func TestAdminMondeTrigger(t *testing.T) {
	fw := &fakeWorld{}
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithWorld(fw))
	pc := e.player(t)
	c := e.admin(t)
	body := e.get(t, c, "/admin/")
	for _, want := range []string{"Tempête", "2026-11-23 18:32", "Grande marée", `action="/admin/monde/evenement"`} {
		if !strings.Contains(body, want) {
			t.Errorf("admin page lacks %q", want)
		}
	}
	if rec := e.do(t, "POST", "/admin/monde/evenement", url.Values{"id": {"tempete"}, "_csrf": {e.csrf(t, pc)}}, pc); rec.Code != http.StatusForbidden {
		t.Errorf("player: status %d", rec.Code)
	}
	expectExpired(t, e.do(t, "POST", "/admin/monde/evenement", url.Values{"id": {"tempete"}, "_csrf": {"bad"}}, c), "/admin/")
	e.adminPost(t, c, "/admin/monde/evenement", "/admin/", url.Values{"id": {"tempete"}})
	if len(fw.calls) != 1 || fw.calls[0] != (worldCall{"trigger", "tempete", fixedNow}) {
		t.Fatalf("calls %+v", fw.calls)
	}
	lines, _ := e.st.ListAudit(0, 10)
	if len(lines) != 1 || lines[0].Kind != "world.trigger" || !strings.Contains(lines[0].Detail, "tempete") {
		t.Errorf("audit %+v", lines)
	}
}

func TestAdminMondeSchedulePast(t *testing.T) {
	fw := &fakeWorld{}
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithWorld(fw))
	c := e.admin(t)
	for _, quand := range []string{"2026-11-20T18:00", "2026-11-21T18:30", "demain", "2026-13-01T18:00", ""} {
		f := e.adminPost(t, c, "/admin/monde/programmer", "/admin/", url.Values{"id": {"tempete"}, "quand": {quand}})
		if fl, _ := decodeFlash(f.Value); !fl.Error {
			t.Errorf("%q accepted", quand)
		}
	}
	if len(fw.calls) != 0 {
		t.Fatalf("world called: %+v", fw.calls)
	}
	e.adminPost(t, c, "/admin/monde/programmer", "/admin/", url.Values{"id": {"tempete"}, "quand": {"2026-12-01T18:00"}})
	want := time.Date(2026, 12, 1, 17, 0, 0, 0, time.UTC) // 18:00 in Paris, winter time
	if len(fw.calls) != 1 || fw.calls[0].op != "schedule" || !fw.calls[0].at.Equal(want) {
		t.Errorf("calls %+v", fw.calls)
	}
	if lines, _ := e.st.ListAudit(0, 10); len(lines) != 1 || lines[0].Kind != "world.schedule" {
		t.Errorf("audit %+v", lines)
	}
}

func TestAdminMondeUnknownEvent(t *testing.T) {
	fw := &fakeWorld{}
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithWorld(fw))
	c := e.admin(t)
	for _, path := range []string{"/admin/monde/evenement", "/admin/monde/programmer"} {
		f := e.adminPost(t, c, path, "/admin/", url.Values{"id": {"inconnu"}, "quand": {"2026-12-01T18:00"}})
		if fl, _ := decodeFlash(f.Value); !fl.Error || !strings.Contains(fl.Messages[0], "inconnu") {
			t.Errorf("%s: flash %+v", path, fl)
		}
	}
	if len(fw.calls) != 0 {
		t.Errorf("calls %+v", fw.calls)
	}
}

func TestAdminMondeRuins(t *testing.T) {
	fw := &fakeWorld{}
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithWorld(fw))
	c := e.admin(t)
	e.adminPost(t, c, "/admin/monde/ruines", "/admin/", url.Values{})
	if len(fw.calls) != 1 || fw.calls[0].op != "ruins" {
		t.Fatalf("calls %+v", fw.calls)
	}
	fw.err = errors.New("les ruines sont déjà ouvertes jusqu'à 19:32")
	f := e.adminPost(t, c, "/admin/monde/ruines", "/admin/", url.Values{})
	if fl, _ := decodeFlash(f.Value); !fl.Error || fl.Messages[0] != "les ruines sont déjà ouvertes jusqu'à 19:32" {
		t.Errorf("flash %+v", fl)
	}
	lines, _ := e.st.ListAudit(0, 10)
	if len(lines) != 2 || lines[0].Kind != "world.ruins" || !strings.Contains(lines[0].Detail, `"ok":false`) {
		t.Errorf("audit %+v", lines)
	}
}
