package web

// La montagne de la fidélité: GET /jeu/presence.html (the page, or its state in JSON with ?action=etat, read by the
// « Montagne » link of every page) and POST /jeu/presence.html (action=recuperer, the climb), after the retro capture
// of 2026-12-13 (joueur/raw/presence-2026-12-13.html). The retro script draws the page from the object E; the remake
// fills E the same way (presenceState) and keeps the script.

import (
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net/http"

	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

func init() { routeGroups = append(routeGroups, routesPresence) }

func routesPresence(s *server) {
	// guess: reachable in a coma, like the shop and the tickets (the page is outside the island); the pause page
	// stands for it during a pause, and game.Climb refuses there too.
	s.handle("GET /jeu/presence.html", s.requireUser(s.pauseGuard(http.HandlerFunc(s.presence))))
	s.handle("POST /jeu/presence.html", s.requireUser(http.HandlerFunc(s.presencePost)))
}

// presenceCell is one entry of E.parcours.
type presenceCell struct {
	Num   int     `json:"num"`
	Type  string  `json:"type"`
	Q     int     `json:"q"`
	Etape *string `json:"etape"` // null without a milestone, as in the retro
	Nom   string  `json:"nom"`
	Img   string  `json:"img"`
}

// presenceState is the object E of the retro script, without the jokers of the patrons (Mécènes, Fondateurs: tied to
// real-money patronage, left out).
type presenceState struct {
	OK          bool           `json:"ok"`
	ARecuperer  bool           `json:"aRecuperer"`
	Position    int            `json:"position"`
	Prochaine   int            `json:"prochaine"`
	Serie       int            `json:"serie"`
	SerieAvant  int            `json:"serieAvant"`
	Flamme      bool           `json:"flamme"`
	ResetDans   int            `json:"resetDans"`
	Jour        string         `json:"jour"`
	Numero      int            `json:"numero"`
	Meilleure   int            `json:"meilleure"`
	Total       int            `json:"total"`
	Sommets     int            `json:"sommets"`
	Manques     int            `json:"manques"`
	Sauvetage   bool           `json:"sauvetage"`
	PA          int            `json:"pa"`
	PrixRachat  int            `json:"prixRachat"`
	SerieFlamme int            `json:"serieFlamme"`
	Test        bool           `json:"test"` // the retro's pre-production tools, always off
	Nom         string         `json:"nom"`
	Image       string         `json:"image"`
	Cases       [][2]float64   `json:"cases"`
	Parcours    []presenceCell `json:"parcours"`
}

// presenceAnswer is the JSON answer of the climb (the fields read by recuperer() and toast() of the retro script).
type presenceAnswer struct {
	OK        bool           `json:"ok"`
	Erreur    string         `json:"erreur,omitempty"`
	Deja      bool           `json:"deja,omitempty"` // already climbed today: the page reloads
	Num       int            `json:"num,omitempty"`
	Quantite  int            `json:"quantite,omitempty"`
	Sommet    bool           `json:"sommet,omitempty"`
	Flamme    bool           `json:"flamme,omitempty"`
	Sauvetage string         `json:"sauvetage,omitempty"`
	Etat      *presenceState `json:"etat,omitempty"`
}

type presenceData struct {
	pageBase
	E presenceState
}

// presenceState fills E for st at now; OK is false when data/presence.yaml has no path.
func (s *server) presenceState(st *game.State) presenceState {
	p := s.content.Presence
	if len(p.Cells) == 0 {
		return presenceState{}
	}
	v := game.PresenceView(st, s.content, s.cfg, s.now())
	e := presenceState{OK: true, ARecuperer: v.Due, Position: v.Position, Prochaine: v.Next, Serie: v.Streak,
		SerieAvant: v.StreakBefore, Flamme: v.Flame, ResetDans: v.ResetIn, Jour: v.Day, Numero: v.Mountain,
		Meilleure: v.Best, Total: v.Total, Sommets: v.Summits, Manques: v.Missed, Sauvetage: v.Rescue, PA: v.AP,
		PrixRachat: p.BuybackAP, SerieFlamme: p.FlameDays, Nom: p.Name, Image: p.Image}
	for _, c := range p.Cells {
		e.Cases = append(e.Cases, [2]float64{c.X, c.Y})
		pc := presenceCell{Num: c.Num, Type: c.Type, Q: c.Q, Nom: c.Name, Img: s.presenceImage(c)}
		if c.Step != "" {
			step := c.Step
			pc.Etape = &step
		}
		e.Parcours = append(e.Parcours, pc)
	}
	return e
}

// presenceImage is the icon of a cell: the remake's image of the object (the retro shows its own objets/N/ icons),
// the wiki icon of the adventure points for "pa".
func (s *server) presenceImage(c content.PresenceCell) string {
	if c.Type == content.PresenceAP {
		return imgURL(apImage)
	}
	return s.image(c.ID)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

// presence is GET /jeu/presence.html; ?action=etat answers E in JSON (the « ! » of the Montagne link and the banner
// of jouer.html).
func (s *server) presence(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("action") == "etat" {
		uid, _ := currentUser(r)
		st, err := s.st.GetPlayer(uid)
		switch {
		case errors.Is(err, store.ErrNoPlayer):
			writeJSON(w, presenceState{})
		case err != nil:
			s.serverError(w, err)
		default:
			writeJSON(w, s.presenceState(st))
		}
		return
	}
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	s.render(w, "presence", presenceData{pageBase: s.base(w, r, &st), E: s.presenceState(&st)})
}

// presencePost is POST /jeu/presence.html: action=recuperer&jeton=<token>[&sauver=pa|rien], sent by poster() of the
// retro script; jeton is the page's CSRF token. The answer is always JSON.
func (s *server) presencePost(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxActionBody)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Requête refusée.", http.StatusBadRequest)
		return
	}
	want := csrfToken(r)
	if want == "" || !hmac.Equal([]byte(r.PostFormValue("jeton")), []byte(want)) {
		writeJSON(w, presenceAnswer{Erreur: "La page avait expiré, recharge-la."}) // guess
		return
	}
	if r.PostFormValue("action") != "recuperer" {
		writeJSON(w, presenceAnswer{Erreur: "Action inconnue."}) // guess
		return
	}
	uid, _ := currentUser(r)
	var (
		g   game.PresenceGain
		now game.State
	)
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Repair(p, s.content)
		var err error
		if g, err = game.Climb(p, s.content, s.cfg, r.PostFormValue("sauver"), s.now()); err != nil {
			return err
		}
		now = *p
		return nil
	})
	switch {
	case game.IsPresenceDone(err):
		writeJSON(w, presenceAnswer{Erreur: refusalText(err), Deja: true})
	case errors.Is(err, game.ErrRefused):
		writeJSON(w, presenceAnswer{Erreur: refusalText(err)})
	case errors.Is(err, store.ErrNoPlayer):
		writeJSON(w, presenceAnswer{Erreur: "Impossible de charger ta montagne. Recharge la page."})
	case err != nil:
		s.serverError(w, err)
	default:
		e := s.presenceState(&now)
		writeJSON(w, presenceAnswer{OK: true, Num: g.Num, Quantite: g.Quantity, Sommet: g.Summit, Flamme: g.Doubled,
			Sauvetage: g.Rescued, Etat: &e})
	}
}
