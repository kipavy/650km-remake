package web

// Plan 4a owns this file: events banner, Pirogue de Haka.

import (
	"net/http"

	"km650/internal/game"
)

// monde4aView is the data of plan 4a in pageBase.Monde.A.
type monde4aView struct{}

// monde4a fills pageBase.Monde.A on every game page; st is nil outside a player's pages.
func (s *server) monde4a(r *http.Request, st *game.State) monde4aView { return monde4aView{} }
