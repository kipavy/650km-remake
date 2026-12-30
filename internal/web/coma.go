package web

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"km650/internal/game"
	"km650/internal/store"
)

// The coma of the retro is a page of its own (capture 2026-11-28-coma, pages/jeu/coma.html:268-309): during a coma
// every /jeu/ page but the shop and the XHR routes sends the player there. ajax.js can only reload jouer.html
// (it answers "1" then "true"), so jouer.html redirects too (docs/research/2026-11-28-capture-ecarts.md §2).

const comaPage = "/jeu/coma.html"

// jeuPage is a /jeu/ page for a logged-in player: a player in a coma goes to coma.html instead (302), a paused one
// sees the pause page (pause.go).
func (s *server) jeuPage(next http.Handler) http.Handler {
	return s.requireUser(s.comaGuard(s.pauseGuard(next)))
}

// sameOriginOnly refuses cross-site requests before anything else (a redirect to coma.html would hide the refusal).
func sameOriginOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if crossSite(r) {
			http.Error(w, "Requête refusée.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *server) comaGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, _ := currentUser(r)
		coma := false
		err := s.st.WithPlayer(uid, func(p *game.State) error {
			game.Repair(p, s.content)
			game.Advance(p, s.content, s.cfg, s.now()) // hunger or a disease can put the player in a coma
			coma = p.InComa
			return nil
		})
		switch {
		case err == nil && coma:
			http.Redirect(w, r, comaPage, http.StatusFound)
		case err == nil || errors.Is(err, store.ErrNoPlayer): // no state: the page itself creates the player
			next.ServeHTTP(w, r)
		default:
			s.serverError(w, err)
		}
	})
}

type comaData struct {
	pageBase
	Duration string // « d'une heure »
	Wake     []comaWake
	Energy   int // least energy at wake-up
	Ready    bool
	Left     string // time left before the player can wake up, when not Ready
}

type comaWake struct {
	Name  string
	Value int
}

// duration phrases a delay the way the retro does (« une heure »), rounded up to the minute.
func frenchDuration(d time.Duration) string {
	m := int((d + time.Minute - 1) / time.Minute)
	switch {
	case m <= 0:
		return "0 minute"
	case m == 60:
		return "une heure"
	case m%60 == 0:
		return fmt.Sprintf("%d heures", m/60)
	case m > 60:
		return fmt.Sprintf("%d h %02d", m/60, m%60)
	case m == 1:
		return "1 minute"
	}
	return fmt.Sprintf("%d minutes", m)
}

// frenchLeft is the time left on coma.html: « 1 heure » (retro, 2026-12-30: whole hours, rounded up).
func frenchLeft(d time.Duration) string {
	if d <= 0 {
		return "0 minute"
	}
	h := int((d + time.Hour - 1) / time.Hour)
	if h > 1 {
		return fmt.Sprintf("%d heures", h)
	}
	return "1 heure"
}

func (s *server) comaView(w http.ResponseWriter, r *http.Request, st *game.State, f *flash) comaData {
	// the real length of a coma: ComaDuration / TimeMultiplier, as enterComa
	mult := s.cfg.TimeMultiplier
	if mult <= 0 {
		mult = 1
	}
	dur := time.Duration(float64(s.cfg.ComaDuration) / mult)
	d := comaData{pageBase: s.base(w, r, st), Duration: "de " + frenchDuration(dur)}
	if dur == time.Hour {
		d.Duration = "d'une heure"
	}
	if f != nil {
		d.Flash = f
	}
	wake := max(s.cfg.ComaWakeVitals, 1)
	d.Energy = s.cfg.ComaWakeEnergy
	d.Wake = []comaWake{{"Santé", wake}, {"Faim", wake}, {"Soif", wake}, {"Hygiène", wake}}
	d.Ready = !s.now().Before(st.ComaUntil)
	if !d.Ready {
		d.Left = frenchLeft(st.ComaUntil.Sub(s.now()))
	}
	d.ComaMap = true
	return d
}

// coma is GET /jeu/coma.html. Outside a coma it goes back to the game.
func (s *server) coma(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	if !st.InComa {
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusFound)
		return
	}
	s.render(w, "coma", s.comaView(w, r, &st, nil))
}

// sortirComa is GET /jeu/sortir_coma.html, the image link of coma.html. As a GET that changes the state it refuses
// cross-site requests like action.html. Too early, it shows the page with the time left and changes nothing.
func (s *server) sortirComa(w http.ResponseWriter, r *http.Request) {
	if crossSite(r) {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
		return
	}
	uid, _ := currentUser(r)
	var res game.Result
	notComa := false
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Repair(p, s.content)
		if !p.InComa {
			game.Advance(p, s.content, s.cfg, s.now())
			notComa = !p.InComa
			if notComa {
				return nil
			}
		}
		var err error
		res, err = game.Do(p, s.content, s.cfg, s.rng, game.Input{Action: game.ActionComaExit}, s.now())
		return err
	})
	switch {
	case errors.Is(err, store.ErrNoPlayer) || (err == nil && notComa):
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusFound)
	case errors.Is(err, game.ErrRefused):
		st, ok := s.loadState(w, r, nil)
		if !ok {
			return
		}
		s.render(w, "coma", s.comaView(w, r, &st, &flash{Error: true, Messages: []string{"Vous ne pouvez pas encore sortir du coma."}}))
	case err != nil:
		s.serverError(w, err)
	default:
		// guess: the retro has no text for the wake-up (the capture is of an already awake account)
		redirectFlash(w, r, "/jeu/jouer.html", flash{Messages: res.Messages})
	}
}
