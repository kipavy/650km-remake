package web

// Plan 4b owns this file: ruins and quests.

import (
	"net/http"

	"km650/internal/game"
)

// monde4bView is the data of plan 4b in pageBase.Monde.B.
type monde4bView struct{}

// monde4b fills pageBase.Monde.B on every game page; st is nil outside a player's pages.
func (s *server) monde4b(r *http.Request, st *game.State) monde4bView { return monde4bView{} }
