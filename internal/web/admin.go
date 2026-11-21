package web

import (
	"net/http"
	"time"

	"km650/internal/content"
)

func (s *server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid, _ := currentUser(r)
		admin, err := s.st.IsAdmin(uid)
		if err != nil {
			s.serverError(w, err)
			return
		}
		if !admin {
			http.Error(w, "Accès réservé aux administrateurs.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type inviteView struct {
	Code, UsedBy, Created string
}

type playerView struct {
	Login, Island, Coord string
	Level                int
	Corrupt              bool
}

type adminData struct {
	pageBase
	Invites []inviteView
	Players []playerView
}

func (s *server) admin(w http.ResponseWriter, r *http.Request) {
	invites, err := s.st.ListInvites()
	if err != nil {
		s.serverError(w, err)
		return
	}
	players, err := s.st.ListPlayers()
	if err != nil {
		s.serverError(w, err)
		return
	}
	d := adminData{pageBase: s.base(w, r, nil)}
	for _, i := range invites {
		d.Invites = append(d.Invites, inviteView{
			Code: i.Code, UsedBy: i.UsedByLogin, Created: i.CreatedAt.In(s.cfg.Location).Format(time.DateTime),
		})
	}
	for _, p := range players {
		island := s.content.Islands[p.Island].Name
		if island == "" {
			island = p.Island
		}
		if p.Corrupt {
			d.Players = append(d.Players, playerView{Login: p.Login, Corrupt: true})
			continue
		}
		d.Players = append(d.Players, playerView{Login: p.Login, Island: island, Coord: content.CellLabel(p.Row, p.Col), Level: p.Level})
	}
	s.render(w, "admin", d)
}

func (s *server) adminInvite(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, "/admin/") {
		return
	}
	uid, _ := currentUser(r)
	code, err := s.st.CreateInvite(uid)
	if err != nil {
		s.serverError(w, err)
		return
	}
	redirectFlash(w, r, "/admin/", flash{Messages: []string{"Invitation créée : " + code}})
}
