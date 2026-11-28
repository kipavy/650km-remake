package web

// Plan 4c owns this file: scratch tickets (extras.html), Nowel, Réveil des Anciens (devotions.html).

import (
	"net/http"

	"km650/internal/game"
)

// monde4cView is the data of plan 4c in pageBase.Monde.C.
type monde4cView struct{}

// monde4c fills pageBase.Monde.C on every game page; st is nil outside a player's pages.
func (s *server) monde4c(r *http.Request, st *game.State) monde4cView { return monde4cView{} }
