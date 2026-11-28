package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

type auditView struct {
	At, Admin, Target, Kind, Detail string
}

type vitalLine struct {
	Name  string
	Value int
}

type invLine struct {
	ID, Name string
	Qty      int
}

type adminJoueurData struct {
	pageBase
	UID              int64
	Login            string
	Corrupt          bool
	Raw              string // stored JSON of an unreadable state
	Level            int    // displayed level (Level-1)
	Island, Coord    string
	Vitals           []vitalLine
	InComa           bool
	ComaUntil        string
	Disease          string
	DiseaseID        string
	ShopPoints       int
	Inventory        []invLine
	JSON             string
	Audit            []auditView
	Islands          []islandOption
	CurrentIsland    string
	AuditLimitPlayer int
}

type adminJournalData struct {
	pageBase
	Audit []auditView
}

const (
	auditPlayerLimit  = 50
	auditJournalLimit = 200
)

func (s *server) auditViews(lines []store.AuditEntry) []auditView {
	out := make([]auditView, 0, len(lines))
	for _, l := range lines {
		v := auditView{At: l.At.In(s.cfg.Location).Format(time.DateTime), Admin: l.AdminLogin, Target: l.TargetLogin, Kind: l.Kind, Detail: l.Detail}
		if l.AdminID == 0 {
			v.Admin = "système"
		} else if v.Admin == "" {
			v.Admin = "#" + strconv.FormatInt(l.AdminID, 10)
		}
		if v.Target == "" && l.TargetID != 0 {
			v.Target = "#" + strconv.FormatInt(l.TargetID, 10)
		}
		out = append(out, v)
	}
	return out
}

// adminTarget parses the id of the player page; ok is false (and a 404 written) for an unknown player.
func (s *server) adminTarget(w http.ResponseWriter, raw string) (int64, string, bool) {
	uid, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || uid <= 0 {
		http.Error(w, "Joueur inconnu.", http.StatusNotFound)
		return 0, "", false
	}
	login, err := s.st.Login(uid)
	if err != nil {
		http.Error(w, "Joueur inconnu.", http.StatusNotFound)
		return 0, "", false
	}
	if _, err := s.st.RawPlayerState(uid); err != nil {
		http.Error(w, "Joueur inconnu.", http.StatusNotFound)
		return 0, "", false
	}
	return uid, login, true
}

// adminJoueur shows a player's state; it never writes it (Repair and Advance run on a copy).
func (s *server) adminJoueur(w http.ResponseWriter, r *http.Request) {
	uid, login, ok := s.adminTarget(w, r.URL.Query().Get("id"))
	if !ok {
		return
	}
	lines, err := s.st.ListAudit(uid, auditPlayerLimit)
	if err != nil {
		s.serverError(w, err)
		return
	}
	d := adminJoueurData{pageBase: s.base(w, r, nil), UID: uid, Login: login, Audit: s.auditViews(lines), AuditLimitPlayer: auditPlayerLimit}
	st, err := s.st.GetPlayer(uid)
	if err != nil {
		raw, rerr := s.st.RawPlayerState(uid)
		if rerr != nil {
			s.serverError(w, err)
			return
		}
		d.Corrupt, d.Raw = true, raw
		s.render(w, "admin_joueur", d)
		return
	}
	game.Repair(st, s.content)
	game.Advance(st, s.content, s.cfg, s.now())
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		s.serverError(w, err)
		return
	}
	d.JSON = string(b)
	d.Level = st.Level - 1
	d.Island = s.content.Islands[st.Pos.Island].Name
	if d.Island == "" {
		d.Island = st.Pos.Island
	}
	d.CurrentIsland = st.Pos.Island
	d.Coord = content.CellLabel(st.Pos.Row, st.Pos.Col)
	for _, v := range []content.Vital{content.Sante, content.Faim, content.Soif, content.Hygiene, content.Energie} {
		d.Vitals = append(d.Vitals, vitalLine{Name: string(v), Value: st.Vitals[v]})
	}
	d.InComa = st.InComa
	if st.InComa {
		d.ComaUntil = st.ComaUntil.In(s.cfg.Location).Format(time.DateTime)
	}
	if st.Disease != nil {
		d.DiseaseID = st.Disease.ID
		d.Disease = s.content.Diseases[st.Disease.ID].Name
		if d.Disease == "" {
			d.Disease = st.Disease.ID
		}
	}
	d.ShopPoints = st.ShopPoints
	for id, q := range st.Inventory {
		d.Inventory = append(d.Inventory, invLine{ID: id, Name: s.name(id), Qty: q})
	}
	sort.Slice(d.Inventory, func(i, j int) bool { return d.Inventory[i].ID < d.Inventory[j].ID })
	for id, is := range s.content.Islands {
		d.Islands = append(d.Islands, islandOption{ID: id, Name: is.Name})
	}
	sort.Slice(d.Islands, func(i, j int) bool { return d.Islands[i].ID < d.Islands[j].ID })
	s.render(w, "admin_joueur", d)
}

// correctionFields are the whitelisted fields of the correction form.
var correctionFields = []string{"id", "motif", "sante", "faim", "soif", "hygiene", "energie", "ile", "case", "objet", "quantite", "sortir_coma", "guerir"}

// parseCorrection reads the non-empty fields of the form; bad is a French message for a malformed field.
func parseCorrection(form map[string][]string) (corr game.Correction, bad string) {
	val := func(k string) string {
		if vs := form[k]; len(vs) == 1 {
			return strings.TrimSpace(vs[0])
		}
		return ""
	}
	num := func(k string, dst **int) {
		v := val(k)
		if v == "" || bad != "" {
			return
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			bad = fmt.Sprintf("%s : nombre attendu.", k)
			return
		}
		*dst = &n
	}
	str := func(k string, dst **string) {
		if v := val(k); v != "" {
			*dst = &v
		}
	}
	num("sante", &corr.Sante)
	num("faim", &corr.Faim)
	num("soif", &corr.Soif)
	num("hygiene", &corr.Hygiene)
	num("energie", &corr.Energie)
	num("quantite", &corr.Qty)
	str("ile", &corr.Island)
	str("case", &corr.Cell)
	str("objet", &corr.Item)
	str("guerir", &corr.Cure)
	corr.WakeComa = val("sortir_coma") != ""
	return corr, bad
}

// adminJoueurPost applies a correction to a player's state, with its audit line.
func (s *server) adminJoueurPost(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, "/admin/") {
		return
	}
	for k, vs := range r.PostForm {
		if k == "_csrf" {
			continue
		}
		if len(vs) != 1 || !slices.Contains(correctionFields, k) {
			http.Error(w, "Requête refusée.", http.StatusBadRequest)
			return
		}
	}
	uid, _, ok := s.adminTarget(w, r.PostFormValue("id"))
	if !ok {
		return
	}
	back := "/admin/joueur?id=" + strconv.FormatInt(uid, 10)
	fail := func(msg string) { redirectFlash(w, r, back, flash{Error: true, Messages: []string{msg}}) }
	corr, bad := parseCorrection(r.PostForm)
	if bad != "" {
		fail(bad)
		return
	}
	adminID, _ := currentUser(r)
	var diff map[string][2]any
	err := s.st.CorrectPlayer(uid, adminID, r.PostFormValue("motif"), s.content, s.cfg, s.now(), func(st *game.State) (map[string][2]any, error) {
		var err error
		diff, err = game.Apply(st, s.content, s.cfg, corr)
		return diff, err
	})
	switch {
	case errors.Is(err, store.ErrMotif):
		fail("Le motif est obligatoire (3 à 200 caractères).")
	case errors.Is(err, game.ErrRefused):
		fail(refusalText(err))
	case err != nil:
		s.serverError(w, err)
	default:
		keys := make([]string, 0, len(diff))
		for k := range diff {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		redirectFlash(w, r, back, flash{Messages: []string{"Correction appliquée : " + strings.Join(keys, ", ") + "."}})
	}
}

// adminJournal shows the newest lines of the audit journal, every kind together.
func (s *server) adminJournal(w http.ResponseWriter, r *http.Request) {
	lines, err := s.st.ListAudit(0, auditJournalLimit)
	if err != nil {
		s.serverError(w, err)
		return
	}
	s.render(w, "admin_journal", adminJournalData{pageBase: s.base(w, r, nil), Audit: s.auditViews(lines)})
}
