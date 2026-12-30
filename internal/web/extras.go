package web

// Plan 4c owns this file: the scratch tickets of extras.html (« Mini-jeux »).

import (
	"errors"
	"net/http"

	"km650/internal/game"
	"km650/internal/store"
)

// extrasTicket is one ticket of extras.html ([J]extras.html:269-332).
type extrasTicket struct {
	ID, Name, Subtitle, Alt string
	Left                    int // « Parties Restantes »
	First                   bool
}

type extrasData struct {
	pageBase
	Tickets []extrasTicket
	Lapin   lapinView
	Boards  []contestBoard
}

// extras is GET /jeu/extras.html: the three scratch tickets, the rabbit shoot (lapin.go) and the contests
// under way. Reachable in a coma, as in the retro capture.
func (s *server) extras(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := extrasData{pageBase: s.base(w, r, &st)}
	now := s.now()
	for i, g := range s.content.Tickets.Games {
		d.Tickets = append(d.Tickets, extrasTicket{ID: g.ID, Name: g.Name, Subtitle: g.Subtitle, Alt: g.Alt,
			Left: game.TicketsLeft(&st, s.cfg, g.ID, now), First: i == 0})
	}
	uid, _ := currentUser(r)
	var err error
	if d.Lapin, err = s.lapinView(uid, &st); err == nil {
		d.Boards, err = s.contestBoards()
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, "extras", d)
}

// gratterTicket is GET /jeu/gratter_ticket.html?minijeu=<game>: a GET that changes the state, refused cross-site like
// action.html, run in one transaction; the result (guess: the retro result page is not captured) is shown on
// extras.html through a redirect, so a reload does not replay the link.
func (s *server) gratterTicket(w http.ResponseWriter, r *http.Request) {
	if crossSite(r) {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
		return
	}
	const back = "/jeu/extras.html"
	done := func(f flash) { redirectFlash(w, r, back, f) }
	minijeu := r.URL.Query().Get("minijeu")
	uid, _ := currentUser(r)
	var res game.Result
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Repair(p, s.content)
		var err error
		res, err = game.Scratch(p, s.content, s.cfg, s.rng, minijeu, s.now())
		return err
	})
	switch {
	case errors.Is(err, game.ErrRefused):
		done(flash{Error: true, Messages: []string{refusalText(err)}})
	case errors.Is(err, store.ErrNoPlayer):
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusSeeOther)
	case err != nil:
		s.serverError(w, err)
	default:
		done(flash{Messages: res.Messages})
	}
}
