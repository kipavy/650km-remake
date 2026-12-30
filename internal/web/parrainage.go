package web

import (
	"net/http"
	"net/url"
	"time"

	"km650/internal/game"
	"km650/internal/store"
)

// Le parrainage (retro, menu « Parrainage », captured on 2026-12-30): GET /jeu/parrainage.html, and GET /i/<login>, the
// link a player sends. The link only remembers the parrain for 30 days: signing up still needs an invitation code.

const (
	referrerCookieName = "parrain"
	referrerCookieAge  = 30 * 24 * 60 * 60
)

func init() { routeGroups = append(routeGroups, routesReferral) }

func routesReferral(s *server) {
	s.handle("GET /jeu/parrainage.html", s.requireUser(s.pauseGuard(http.HandlerFunc(s.referral))))
	s.handle("GET /i/{login}", http.HandlerFunc(s.referralLink))
}

func referrerCookie(r *http.Request, login string, maxAge int) *http.Cookie {
	return &http.Cookie{Name: referrerCookieName, Value: url.QueryEscape(login), Path: "/public/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secureRequest(r)}
}

// referrerOf is the parrain remembered by the link, "" without one.
func referrerOf(r *http.Request) string {
	c, err := r.Cookie(referrerCookieName)
	if err != nil {
		return ""
	}
	login, err := url.QueryUnescape(c.Value)
	if err != nil || !store.ValidLogin(login) {
		return ""
	}
	return login
}

// referralLink does not tell whether the login exists.
func (s *server) referralLink(w http.ResponseWriter, r *http.Request) {
	if login := r.PathValue("login"); store.ValidLogin(login) {
		http.SetCookie(w, referrerCookie(r, login, referrerCookieAge))
	}
	http.Redirect(w, r, "/public/inscription.html", http.StatusFound)
}

type referralFilleul struct {
	Pseudo  string `json:"pseudo"`
	Etape   int    `json:"etape"`
	Niveau  int    `json:"niveau"`
	Jours   int    `json:"jours"`
	Points  int    `json:"points"`
	Depuis  string `json:"depuis"`
	OverCap bool   `json:"hors_plafond"`
}

type referralParrain struct {
	Pseudo string `json:"pseudo"`
	Etape  int    `json:"etape"`
	Niveau int    `json:"niveau"`
	Jours  int    `json:"jours"`
}

type referralGain struct {
	Quand string `json:"quand"`
	Quoi  string `json:"quoi"`
}

// referralState is the object E of the retro script.
type referralState struct {
	Points   int               `json:"points"`
	Filleuls []referralFilleul `json:"filleuls"`
	Parrain  *referralParrain  `json:"parrain"`
	Gains    []referralGain    `json:"gains"`
}

type referralData struct {
	pageBase
	Login string
	E     referralState
}

// payReferrals gives uid the rewards of the stages passed since the last time, and returns what the page shows.
func (s *server) payReferrals(uid int64) (referralState, error) {
	var e referralState
	list, err := s.st.Referrals(uid)
	if err != nil {
		return e, err
	}
	if e.Parrain, err = s.parrain(uid); err != nil || (len(list) == 0 && e.Parrain == nil) {
		return e, err
	}
	perMonth := map[string]int{}
	var filleuls []game.Filleul
	for _, f := range list {
		month := f.Created.In(s.cfg.Location).Format("2006-01")
		perMonth[month]++
		filleuls = append(filleuls, game.Filleul{ID: f.ID, Login: f.Login, Level: f.Level, Days: f.Days, OverCap: perMonth[month] > game.ReferralMonthlyCap})
	}
	err = s.st.WithPlayer(uid, func(p *game.State) error {
		e.Points = game.RewardReferrals(p, s.content, s.cfg, e.Parrain != nil, filleuls, s.now())
		if e.Parrain != nil {
			e.Parrain.Etape = game.ReferralStage(p.Level, game.PresenceDays(p))
			e.Parrain.Niveau, e.Parrain.Jours = max(p.Level-1, 0), game.PresenceDays(p)
		}
		if p.Referral != nil {
			for _, g := range p.Referral.Gains {
				e.Gains = append(e.Gains, referralGain{g.Day, g.What})
			}
		}
		return nil
	})
	for i, f := range filleuls {
		v := referralFilleul{Pseudo: f.Login, Etape: game.ReferralStage(f.Level, f.Days), Niveau: max(f.Level-1, 0), Jours: f.Days,
			Depuis: list[i].Created.In(s.cfg.Location).Format(time.DateOnly), OverCap: f.OverCap}
		if !f.OverCap {
			v.Points = game.ReferralPoints(v.Etape)
		}
		e.Filleuls = append(e.Filleuls, v)
	}
	return e, err
}

func (s *server) parrain(uid int64) (*referralParrain, error) {
	login, err := s.st.Referrer(uid)
	if login == "" || err != nil {
		return nil, err
	}
	return &referralParrain{Pseudo: login}, nil
}

func (s *server) referral(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.loadState(w, r, nil); !ok { // a player without a state goes to jouer.html
		return
	}
	uid, _ := currentUser(r)
	e, err := s.payReferrals(uid)
	if err != nil {
		s.serverError(w, err)
		return
	}
	login, err := s.st.Login(uid)
	if err != nil {
		s.serverError(w, err)
		return
	}
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	s.render(w, "parrainage", referralData{pageBase: s.base(w, r, &st), Login: login, E: e})
}
