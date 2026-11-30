package web

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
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
	Code, Note, UsedBy, Created, Revoked string
	MaxUses, Uses                        int
	Logins                               []string
	Done                                 bool // revoked or exhausted: listed under « Invitations terminées »
}

type playerView struct {
	UID                  int64
	Login, Island, Coord string
	ShopPoints           int
	Level                int
	Corrupt              bool
}

type adminData struct {
	pageBase
	Invites  []inviteView // usable
	Done     []inviteView // revoked or exhausted
	MaxUses  int
	Players  []playerView
	GrantMax int
	Reload   *reloadView // nil without a Reloader
	World    worldView
	Backups  []backupView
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
	d := adminData{pageBase: s.base(w, r, nil), GrantMax: s.cfg.Shop.GrantMax, MaxUses: store.MaxInviteUses, Reload: s.reloadView(), World: s.worldView(), Backups: s.backupList()}
	for _, i := range invites {
		v := inviteView{Code: i.Code, Note: i.Note, UsedBy: i.UsedByLogin, Created: i.CreatedAt.In(s.cfg.Location).Format(time.DateTime),
			MaxUses: i.MaxUses, Uses: i.Uses, Logins: i.Logins, Done: i.Exhausted()}
		if !i.RevokedAt.IsZero() {
			v.Revoked = i.RevokedAt.In(s.cfg.Location).Format(time.DateTime)
			v.Done = true
		}
		if v.Done {
			d.Done = append(d.Done, v)
		} else {
			d.Invites = append(d.Invites, v)
		}
	}
	for _, p := range players {
		island := s.content.Islands[p.Island].Name
		if island == "" {
			island = p.Island
		}
		if p.Corrupt {
			d.Players = append(d.Players, playerView{UID: p.UID, Login: p.Login, Corrupt: true})
			continue
		}
		d.Players = append(d.Players, playerView{UID: p.UID, Login: p.Login, Island: island, Coord: content.CellLabel(p.Row, p.Col), Level: p.Level, ShopPoints: s.balanceNow(p.UID, p.ShopPoints)})
	}
	s.render(w, "admin", d)
}

func (s *server) adminInvite(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, "/admin/") {
		return
	}
	uid, _ := currentUser(r)
	note := strings.TrimSpace(r.PostFormValue("note"))
	uses := 1
	if v := strings.TrimSpace(r.PostFormValue("utilisations")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			n = -1
		}
		uses = n
	}
	code, err := s.st.CreateInviteUses(uid, note, uses)
	if errors.Is(err, store.ErrNoteTooLong) {
		redirectFlash(w, r, "/admin/", flash{Error: true, Messages: []string{fmt.Sprintf("La note fait au plus %d caractères.", store.MaxInviteNote)}})
		return
	}
	if errors.Is(err, store.ErrInviteUses) {
		redirectFlash(w, r, "/admin/", flash{Error: true, Messages: []string{fmt.Sprintf("Le nombre d'utilisations va de 0 (illimité) à %d.", store.MaxInviteUses)}})
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	redirectFlash(w, r, "/admin/", flash{Messages: []string{"Invitation créée : " + code}})
}

// adminRevoke revokes a free invitation (field code).
func (s *server) adminRevoke(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, "/admin/") {
		return
	}
	uid, _ := currentUser(r)
	code := strings.ToUpper(strings.TrimSpace(r.PostFormValue("code")))
	err := s.st.RevokeInvite(code, uid)
	switch {
	case errors.Is(err, store.ErrInviteInvalid):
		redirectFlash(w, r, "/admin/", flash{Error: true, Messages: []string{"Invitation inconnue, épuisée ou déjà révoquée."}})
	case err != nil:
		s.serverError(w, err)
	default:
		redirectFlash(w, r, "/admin/", flash{Messages: []string{"Invitation " + code + " révoquée."}})
	}
}

// adminPoints grants shop points to one player (joueur = user id) or to every player (joueur = tous).
func (s *server) adminPoints(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, "/admin/") {
		return
	}
	adminID, _ := currentUser(r)
	fail := func(msg string) { redirectFlash(w, r, "/admin/", flash{Error: true, Messages: []string{msg}}) }
	f, bad := formFields(r.PostForm, "joueur", "points")
	if bad != "" {
		fail(bad)
		return
	}
	points, err := strconv.Atoi(f["points"])
	if err != nil || points < 1 || points > s.cfg.Shop.GrantMax {
		fail(fmt.Sprintf("Montant invalide : entre 1 et %d points.", s.cfg.Shop.GrantMax))
		return
	}
	if f["joueur"] == "tous" {
		n, err := s.st.GrantShopPointsAll(s.content, s.cfg, points, s.now())
		s.audit(adminID, 0, store.AuditShopGrant, map[string]any{"points": points, "joueurs": n})
		if err != nil {
			log.Printf("admin: grant to all: %v", err)
			fail(fmt.Sprintf("%d points donnés à %d joueurs ; certains n'ont rien reçu (voir le journal du serveur).", points, n))
			return
		}
		redirectFlash(w, r, "/admin/", flash{Messages: []string{fmt.Sprintf("%d points donnés à %d joueurs.", points, n)}})
		return
	}
	uid, err := strconv.ParseInt(f["joueur"], 10, 64)
	if err != nil {
		fail("Joueur inconnu.")
		return
	}
	players, err := s.st.ListPlayers()
	if err != nil {
		s.serverError(w, err)
		return
	}
	login := ""
	for _, p := range players {
		if p.UID == uid {
			login = p.Login
		}
	}
	if login == "" {
		fail("Joueur inconnu.")
		return
	}
	err = s.st.GrantShopPointsAudited(uid, adminID, s.content, s.cfg, points, s.now())
	switch {
	case errors.Is(err, game.ErrRefused):
		fail(refusalText(err))
	case err != nil:
		s.serverError(w, err)
	default:
		redirectFlash(w, r, "/admin/", flash{Messages: []string{fmt.Sprintf("%d points donnés à %s.", points, login)}})
	}
}

// balanceNow is a player's shop balance as of now, the allowance due included; the stored state is not
// changed. It falls back to stored when the state cannot be read.
func (s *server) balanceNow(uid int64, stored int) int {
	st, err := s.st.GetPlayer(uid)
	if err != nil {
		return stored
	}
	game.Repair(st, s.content)
	game.Advance(st, s.content, s.cfg, s.now())
	return st.ShopPoints
}

// audit appends a line to the admin journal; a failure is logged, the action it records is already done.
func (s *server) audit(adminID, targetID int64, kind string, detail any) {
	if err := s.st.Audit(adminID, targetID, kind, detail); err != nil {
		log.Printf("admin: audit %s: %v", kind, err)
	}
}
