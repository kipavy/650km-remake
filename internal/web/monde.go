package web

import (
	"log"
	"net/http"
	"time"

	"km650/internal/config"
	"km650/internal/game"
)

// mondeView is the data of the world fragments (bloc_monde_*.tmpl) in pageBase.Monde, one part per sub-plan of plan 4,
// each filled in its own file (monde_4b.go; plan 4c needs none; plan 4a's event banner was removed: not in the
// retro, and in the page flow it shifted the move arrows' click areas).
type mondeView struct {
	B monde4bView
}

// monde fills pageBase.Monde; st is nil outside a player's pages.
func (s *server) monde(r *http.Request, st *game.State) mondeView {
	return mondeView{B: s.monde4b(r, st)}
}

// worldOverridesAt reads the admin overrides of the world in the store (cfg.World.OverridesAt): game.WorldAt sees an
// override as soon as plan 5 writes it. A read error is logged and leaves the calendar alone.
func (s *server) worldOverridesAt(now time.Time) config.WorldOverrides {
	o, err := s.st.WorldOverrides(now)
	if err != nil {
		log.Printf("web: world overrides: %v", err)
		return config.WorldOverrides{}
	}
	return o
}
