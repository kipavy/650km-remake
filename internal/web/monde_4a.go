package web

// Plan 4a owns this file: events banner, Pirogue de Haka.

import (
	"net/http"

	"km650/internal/content"
	"km650/internal/game"
)

// monde4aView is the data of plan 4a in pageBase.Monde.A.
type monde4aView struct {
	Events []eventBanner // active events, shown by bloc_monde_bandeau
}

// eventBanner is one line of the banner: the sentence of the event and, for a mini-événement whose effects the remake
// models in full, the description of the wiki (a micro-événement stays a riddle).
type eventBanner struct{ Name, Text string }

// monde4a fills pageBase.Monde.A on every game page; st is nil outside a player's pages.
func (s *server) monde4a(r *http.Request, st *game.State) monde4aView {
	var v monde4aView
	if st == nil {
		return v
	}
	for _, a := range game.WorldAt(s.content, s.cfg, s.now()).Events {
		ev, ok := game.EventByID(s.content, a.ID)
		if !ok {
			continue
		}
		b := eventBanner{Name: ev.Name}
		if ev.Kind == content.EventWeekend && len(ev.Ignored) == 0 {
			b.Text = ev.Text
		}
		v.Events = append(v.Events, b)
	}
	return v
}
