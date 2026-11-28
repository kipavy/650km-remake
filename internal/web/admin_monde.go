package web

import (
	"net/http"
	"strings"
	"time"

	"km650/internal/store"
)

// worldTimeLayout is the format of the "quand" field, in the game's time zone.
const worldTimeLayout = "2006-01-02T15:04"

type worldEventView struct {
	ID, Name, Next string
	Active         bool
}

type worldView struct {
	Available      bool
	Events         []worldEventView
	CurrentEvent   string
	RuinsOpenUntil string
	MinSchedule    string // earliest value of the datetime-local field
}

func (s *server) worldView() worldView {
	w, ok := s.world()
	now := s.now()
	v := worldView{Available: ok, MinSchedule: now.In(s.cfg.Location).Format(worldTimeLayout)}
	if !ok {
		return v
	}
	for _, e := range w.Events() {
		ev := worldEventView{ID: e.ID, Name: e.Name, Active: e.Active}
		if !e.Next.IsZero() {
			ev.Next = e.Next.In(s.cfg.Location).Format("2006-01-02 15:04")
		}
		v.Events = append(v.Events, ev)
	}
	st := w.Status(now)
	v.CurrentEvent = st.CurrentEvent
	if !st.RuinsOpenUntil.IsZero() {
		v.RuinsOpenUntil = st.RuinsOpenUntil.In(s.cfg.Location).Format("2006-01-02 15:04")
	}
	return v
}

// worldCommand runs the common part of the world commands: CSRF, the engine present, then cmd; the engine's error
// is shown as is. Each call of the engine, successful or not, is audited.
func (s *server) worldCommand(kind string, cmd func(w World, r *http.Request, now time.Time) (detail map[string]any, msg string, bad string, err error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !guardPost(w, r, "/admin/") {
			return
		}
		fail := func(msg string) { redirectFlash(w, r, "/admin/", flash{Error: true, Messages: []string{msg}}) }
		world, ok := s.world()
		if !ok {
			fail("Monde vivant non disponible (plan 4 non fusionné).")
			return
		}
		adminID, _ := currentUser(r)
		detail, msg, bad, err := cmd(world, r, s.now())
		if bad != "" {
			fail(bad)
			return
		}
		detail["ok"] = err == nil
		if err != nil {
			detail["erreur"] = err.Error()
		}
		s.audit(adminID, 0, kind, detail)
		if err != nil {
			fail(shorten(err.Error(), 300))
			return
		}
		redirectFlash(w, r, "/admin/", flash{Messages: []string{msg}})
	}
}

// knownEvent returns the event of the form's id, or a French refusal.
func knownEvent(w World, id string) (WorldEvent, string) {
	for _, e := range w.Events() {
		if e.ID == id {
			return e, ""
		}
	}
	return WorldEvent{}, "Événement inconnu : « " + id + " »."
}

func (s *server) adminWorldTrigger() http.HandlerFunc {
	return s.worldCommand(store.AuditWorldTrigger, func(w World, r *http.Request, now time.Time) (map[string]any, string, string, error) {
		ev, bad := knownEvent(w, strings.TrimSpace(r.PostFormValue("id")))
		if bad != "" {
			return nil, "", bad, nil
		}
		err := w.TriggerEvent(ev.ID, now)
		return map[string]any{"evenement": ev.ID}, "Événement « " + ev.Name + " » déclenché.", "", err
	})
}

func (s *server) adminWorldSchedule() http.HandlerFunc {
	return s.worldCommand(store.AuditWorldPlan, func(w World, r *http.Request, now time.Time) (map[string]any, string, string, error) {
		ev, bad := knownEvent(w, strings.TrimSpace(r.PostFormValue("id")))
		if bad != "" {
			return nil, "", bad, nil
		}
		at, err := time.ParseInLocation(worldTimeLayout, strings.TrimSpace(r.PostFormValue("quand")), s.cfg.Location)
		if err != nil {
			return nil, "", "Date invalide : format attendu 2026-12-01T18:00 (heure de Paris).", nil
		}
		if !at.After(now) {
			return nil, "", "La date est passée.", nil
		}
		err = w.ScheduleEvent(ev.ID, at)
		when := at.In(s.cfg.Location).Format("2006-01-02 15:04")
		return map[string]any{"evenement": ev.ID, "quand": when}, "Événement « " + ev.Name + " » programmé le " + when + ".", "", err
	})
}

func (s *server) adminWorldRuins() http.HandlerFunc {
	return s.worldCommand(store.AuditWorldRuins, func(w World, r *http.Request, now time.Time) (map[string]any, string, string, error) {
		return map[string]any{}, "Ruines ouvertes.", "", w.OpenRuins(now)
	})
}
