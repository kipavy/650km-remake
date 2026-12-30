package web

// Plan 4b owns this file: ruins and quests.

import (
	"net/http"

	"km650/internal/game"
)

// monde4bView is the data of plan 4b in pageBase.Monde.B.
type monde4bView struct {
	InRuin bool
	// Arrows are the three arrows of #deplacement-fleche-ruine (NO, N, NE = gauche, centre, droite), active when the
	// exit exists and is open.
	Arrows []ruinArrow
	// Riddle is hidden in the source of the page, as on the original (Temple des devs, « rendez-vous à la source »).
	Riddle string
}

type ruinArrow struct {
	ID     int    // a#d36, a#d37, a#d38 (ids of the move arrows, guess for the ruins)
	Name   string // tooltip
	Active bool
}

var ruinArrows = []struct {
	id         int
	exit, name string
}{{36, "G", "À gauche"}, {37, "C", "Tout droit"}, {38, "D", "À droite"}}

// monde4b fills pageBase.Monde.B on every game page; st is nil outside a player's pages.
func (s *server) monde4b(r *http.Request, st *game.State) monde4bView {
	if st == nil || st.Ruin == nil || st.InComa {
		return monde4bView{}
	}
	open := map[string]bool{}
	for _, e := range game.RuinExitsOpen(s.content, s.cfg, st.Ruin) {
		open[e] = true
	}
	v := monde4bView{InRuin: true, Riddle: game.RuinRiddle(s.content, s.cfg, st.Ruin)}
	for _, a := range ruinArrows {
		v.Arrows = append(v.Arrows, ruinArrow{ID: a.id, Name: a.name, Active: open[a.exit]})
	}
	return v
}
