package web

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"

	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

// Camp actions are listed on jouer.html (#actions-objet), run by GET /jeu/action.html (ajax.go);
// no redirect target is ever taken from the request.

const sansLivre = "Sans livre"

type pageBase struct {
	Heure, Mn, Sec int
	CSRF           string
	Flash          *flash
	IsAdmin        bool
	Active         string        // id of the current #menu-jeu icon, "" when none
	Player         *playerChrome // nil outside a player's pages (admin)
	ComaMap        bool          // coma.html: clic_carte.jpg instead of the mini-map
}

// menuIcons maps a page to its #menu-jeu icon; jouer.html has none (capture of the retro, jouer.html).
var menuIcons = map[string]string{
	"/jeu/objectifs.html":    "aobjectifs",
	"/jeu/campement.html":    "acampement",
	"/jeu/aptitudes.html":    "aaptitudes",
	"/jeu/inventaire.html":   "aressources",
	"/jeu/artefacts.html":    "aartefacts",
	"/jeu/livres.html":       "alivres",
	"/jeu/equipement.html":   "aequipment",
	"/jeu/bidouilles.html":   "abidouilles",
	"/jeu/outils.html":       "aoutils",
	"/jeu/objets_quete.html": "aobjets_quete",
	"/jeu/fabrication.html":  "afabrication",
}

// chrome fills the clock and CSRF token shared by every game page.
func (s *server) chrome(r *http.Request) pageBase {
	paris := s.now().In(s.cfg.Location)
	b := pageBase{Heure: paris.Hour(), Mn: paris.Minute(), Sec: paris.Second(), CSRF: csrfToken(r), Active: menuIcons[r.URL.Path]}
	if uid, ok := currentUser(r); ok {
		b.IsAdmin, _ = s.st.IsAdmin(uid)
	}
	return b
}

// base is chrome plus the pending flash, which it consumes, and the player's banner and mini-map when st is set.
func (s *server) base(w http.ResponseWriter, r *http.Request, st *game.State) pageBase {
	b := s.chrome(r)
	if st != nil {
		b.Player = s.playerChrome(st)
	}
	b.Flash = takeFlash(w, r)
	return b
}

// loadState applies Advance, saves, and returns a copy; ok is false when a response was already written.
// A player without state goes to onNew, or is redirected to jouer.html when onNew is nil.
func (s *server) loadState(w http.ResponseWriter, r *http.Request, onNew func(uid int64)) (game.State, bool) {
	st, _, ok := s.load(w, r, onNew, false)
	return st, ok
}

// load is loadState; with takeLog it also returns the log lines not shown yet and marks them seen.
func (s *server) load(w http.ResponseWriter, r *http.Request, onNew func(uid int64), takeLog bool) (game.State, []string, bool) {
	var lines []string
	uid, _ := currentUser(r)
	var st game.State
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Repair(p, s.content)
		game.Advance(p, s.content, s.cfg, s.now())
		if takeLog {
			lines = game.TakeLog(p)
		}
		st = *p
		return nil
	})
	if errors.Is(err, store.ErrNoPlayer) {
		if onNew != nil {
			onNew(uid)
		} else {
			http.Redirect(w, r, "/jeu/jouer.html", http.StatusSeeOther)
		}
		return st, nil, false
	}
	if err != nil {
		s.serverError(w, err)
		return st, nil, false
	}
	return st, lines, true
}

type mutation func(st *game.State) (game.Result, error)

// guardPost caps the body and checks the CSRF token; it writes the refusal and returns false on failure.
// With a valid session, a bad token (e.g. issued before a restart) sends the player back to page,
// a fixed handler constant, with a "page expired" flash; without one it answers 403.
func guardPost(w http.ResponseWriter, r *http.Request, page string) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxActionBody)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Requête refusée.", http.StatusBadRequest)
		return false
	}
	if checkCSRF(r) {
		return true
	}
	if _, ok := sessionFrom(r); ok {
		redirectFlash(w, r, page, flash{Error: true, Messages: []string{"La page avait expiré, réessayez."}})
	} else {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
	}
	return false
}

// redirectFlash stores f and sends the browser back to page with a 303.
func redirectFlash(w http.ResponseWriter, r *http.Request, page string, f flash) {
	setFlash(w, r, f)
	http.Redirect(w, r, page, http.StatusSeeOther)
}

// postHandler runs the common POST pipeline; parse validates the form before the player lock is taken.
func (s *server) postHandler(page string, parse func(form url.Values) (mutation, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !guardPost(w, r, page) {
			return
		}
		done := func(f flash) { redirectFlash(w, r, page, f) }
		fn, bad := parse(r.PostForm)
		if bad != "" {
			done(flash{Error: true, Messages: []string{bad}})
			return
		}
		uid, _ := currentUser(r)
		var res game.Result
		err := s.st.WithPlayer(uid, func(st *game.State) error {
			game.Repair(st, s.content) // as loadState, so the mutation sees what a GET shows
			var err error
			res, err = fn(st)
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
			if len(res.Messages) == 0 {
				res.Messages = []string{"C'est fait."}
			}
			done(flash{Messages: res.Messages, Combat: res.Combat})
		}
	}
}

// formFields returns the single value of each allowed field; unknown, repeated or missing fields give badRequest.
func formFields(form url.Values, allowed ...string) (map[string]string, string) {
	out := map[string]string{}
	for k, vs := range form {
		if k == "_csrf" {
			continue
		}
		if len(vs) != 1 || !slices.Contains(allowed, k) {
			return nil, badRequest
		}
		out[k] = strings.TrimSpace(vs[0])
	}
	for _, k := range allowed {
		if _, ok := out[k]; !ok {
			return nil, badRequest
		}
	}
	return out, ""
}

func (s *server) name(id string) string { return game.Name(s.content, id) }

// imgURL returns the /wiki-img URL of an image file name, or "" when there is none.
func imgURL(file string) string {
	if file == "" {
		return ""
	}
	return "/wiki-img/" + url.PathEscape(file)
}

func (s *server) image(id string) string {
	if rs, ok := s.content.Resources[id]; ok {
		return imgURL(rs.Image)
	}
	if a, ok := s.content.Animals[id]; ok {
		return imgURL(a.Image)
	}
	return imgURL(s.content.Items[id].Image)
}

// ---- inventaire ----

// invElement is one .inventaire-element-gauche/droit block (forum:22157 markup): icon,
// « N en stock » line with the forms, description lines.
type invElement struct {
	ID, Name, Image string
	Side            string // gauche or droit
	Stock           string
	Desc            []string
	Equippable      bool // and not equipped
	Usable          bool
	Qty             int
}

// invSection is an <h2> of #elements and its .inventaire-bloc; ID is the anchor of the
// matching #menu-jeu icon.
type invSection struct {
	ID, Title string
	Elements  []invElement
}

// invSections follows the #menu-jeu icons (Ressources ... Objets de quête); the category of
// each item section is a guess (no original inventory listing survives).
var invSections = []struct{ id, title string }{
	{"ressources", "Ressources"}, {"effets", "Effets actifs"}, {"artefacts", "Artefacts"}, {"livres", "Livres"},
	{"equipements", "Équipement"}, {"bidouilles", "Bidouilles"}, {"outils", "Outils"}, {"objets-quete", "Objets de quête"},
}

var categorySection = map[string]string{
	"artefact": "artefacts", "book": "livres", "weapon": "equipements", "clothing": "equipements", "shield": "equipements",
	"bidouille": "bidouilles", "tool": "outils", "camp": "outils",
}

// vitalEffects formats vital changes as in the original descriptions: « Santé : +1% | Faim : +2% ».
func vitalEffects[N int | float64](m map[content.Vital]N) string {
	var parts []string
	for _, vn := range diseaseVitals {
		if x, ok := m[vn.v]; ok && x != 0 {
			sign := "+"
			if x < 0 {
				sign = "-"
			}
			parts = append(parts, vn.name+" : "+sign+strings.Replace(strconv.FormatFloat(math.Abs(float64(x)), 'f', -1, 64), ".", ",", 1)+"%")
		}
	}
	return strings.Join(parts, " | ")
}

// itemDesc describes an item: stats, solidity, slot, use effects (guess: the wiki
// descriptions are not extracted).
func (s *server) itemDesc(st *game.State, it content.Item, slot string) []string {
	var out []string
	var stats []string
	for _, p := range []struct {
		name string
		v    int
	}{{"Attaque", it.Attack}, {"Défense", it.Defense}, {"Chasse", it.Hunt}, {"Pêche", it.Fish}} {
		if p.v != 0 {
			stats = append(stats, fmt.Sprintf("%s : %+d", p.name, p.v))
		}
	}
	if len(stats) > 0 {
		out = append(out, strings.Join(stats, " | "))
	}
	if left, total, ok := s.solidity(st, it.ID); ok {
		out = append(out, fmt.Sprintf("Solidité : %d / %d", left, total))
	}
	if slot != "" {
		out = append(out, "Équipé : "+slotLabel(slot))
	}
	if it.TrapUses > 0 {
		out = append(out, fmt.Sprintf("Relevable %d fois", it.TrapUses))
	}
	if u := it.Use; u != nil {
		if v := vitalEffects(u.Vital); v != "" {
			out = append(out, v)
		}
		if len(u.Cures) > 0 {
			names := make([]string, len(u.Cures))
			for i, id := range u.Cures {
				names[i] = s.content.Diseases[id].Name
			}
			if u.ReduceDiseaseHours > 0 {
				out = append(out, fmt.Sprintf("Raccourcit de %d h : %s", u.ReduceDiseaseHours, strings.Join(names, ", ")))
			} else {
				out = append(out, "Soigne : "+strings.Join(names, ", "))
			}
		}
		if u.LeaveComa {
			out = append(out, "Fait sortir du coma")
		}
		if g := s.gatherEffects(u.Gather); g != "" {
			out = append(out, fmt.Sprintf("Récolte : %s pendant %d h", g, u.DurationHours))
		}
	}
	return out
}

// gatherEffects formats gathering bonuses: « +10 % Os, +5 % Bois ».
func (s *server) gatherEffects(g map[string]float64) string {
	ids := make([]string, 0, len(g))
	for id := range g {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = "+" + percent(g[id]) + " % " + s.name(id)
	}
	return strings.Join(parts, ", ")
}

func slotLabel(slot string) string {
	if l := slotLabels[slot]; l != "" {
		return l
	}
	return slot
}

// percent formats a fraction as a French percentage number (0.1 -> "10", 0.125 -> "12,5").
func percent(x float64) string {
	return strings.Replace(strconv.FormatFloat(math.Round(x*1000)/10, 'f', -1, 64), ".", ",", 1)
}

type slotView struct {
	Slot, Name, Image, Silhouette string
	Solidity                      string // "Solidité : 7 / 20", "" for items that never wear
	WearWidth                     int    // px of the #equipement gauge
}

// slotLabels names the equipment slots.
var slotLabels = map[string]string{
	"arme": "Arme", "bouclier": "Bouclier", "corps": "Corps", "jambes": "Jambes", "main_droite": "Main droite",
	"main_gauche": "Main gauche", "outil": "Outil", "pieds": "Pieds", "tete": "Tête",
}

const wearGaugeWidth = 48 // px, under a 60 px #equipement slot

// solidity is the durability left of the worn exemplar of id and its maximum; ok is false
// for items that never wear.
func (s *server) solidity(st *game.State, id string) (left, total int, ok bool) {
	it, known := s.content.Items[id]
	if !known || it.Durability <= 0 {
		return 0, 0, false
	}
	left = it.Durability
	if w, worn := st.Wear[id]; worn {
		left = min(max(w, 0), it.Durability)
	}
	return left, it.Durability, true
}

// equippedView describes the item id equipped in slot, with its solidity.
func (s *server) equippedView(st *game.State, slot, id string) slotView {
	v := slotView{Slot: slot, Name: s.name(id), Image: s.image(id)}
	if left, total, ok := s.solidity(st, id); ok {
		v.Solidity = fmt.Sprintf("Solidité : %d / %d", left, total)
		v.WearWidth = left * wearGaugeWidth / total
	}
	return v
}

// apImage is the wiki icon of an adventure point.
const apImage = "Point_d'aventure.gif"

type inventaireData struct {
	pageBase
	Sections []invSection // non-empty sections only
}

func (s *server) inventaire(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := inventaireData{pageBase: s.base(w, r, &st)}
	bySection := map[string][]invElement{}
	slotOf := map[string]string{}
	for slot, id := range st.Equipped {
		slotOf[id] = slot
	}
	for id, q := range st.Inventory {
		if q <= 0 {
			continue
		}
		e := invElement{ID: id, Name: s.name(id), Image: s.image(id), Qty: q, Stock: fmt.Sprintf("%d en stock", q)}
		if rs, ok := s.content.Resources[id]; ok {
			if rs.Consumable && rs.SpoilPerDay > 0 {
				e.Desc = append(e.Desc, fmt.Sprintf("Périssables : %d unités perdues chaque jour.", rs.SpoilPerDay))
			}
			if v := vitalEffects(rs.Eat); v != "" {
				e.Desc = append(e.Desc, v)
			}
			bySection["ressources"] = append(bySection["ressources"], e)
			continue
		}
		it := s.content.Items[id]
		e.Equippable = it.Slot != "" && slotOf[id] == ""
		e.Usable = it.Use != nil
		e.Desc = s.itemDesc(&st, it, slotOf[id])
		sec := categorySection[it.Category]
		if sec == "" {
			sec = "bidouilles"
		}
		bySection[sec] = append(bySection[sec], e)
	}
	for _, b := range st.Buffs {
		if s.now().Before(b.Until) {
			bySection["effets"] = append(bySection["effets"], invElement{ID: b.Item, Name: s.name(b.Item), Image: s.image(b.Item),
				Stock: "Actif jusqu'au " + b.Until.In(s.cfg.Location).Format("02/01 à 15h04"),
				Desc:  []string{"Récolte : " + s.gatherEffects(b.Gather)}})
		}
	}
	if st.AP > 0 {
		bySection["objets-quete"] = append(bySection["objets-quete"], invElement{ID: "points_d_aventure", Name: "Points d'aventure",
			Image: imgURL(apImage), Stock: fmt.Sprintf("%d en stock", st.AP), Desc: []string{"Points d'aventure gagnés à la chasse."}})
	}
	for _, sec := range invSections {
		els := bySection[sec.id]
		if len(els) == 0 {
			continue
		}
		sort.SliceStable(els, func(i, j int) bool { return els[i].Name < els[j].Name })
		for i := range els {
			els[i].Side = "gauche"
			if i%2 == 1 {
				els[i].Side = "droit"
			}
		}
		d.Sections = append(d.Sections, invSection{ID: sec.id, Title: sec.title, Elements: els})
	}
	s.render(w, "inventaire", d)
}

func (s *server) equipPost() http.HandlerFunc {
	return s.postHandler("/jeu/inventaire.html", func(form url.Values) (mutation, string) {
		if _, ok := form["use"]; ok {
			f, bad := formFields(form, "use", "n")
			if bad != "" {
				return nil, bad
			}
			n, err := strconv.Atoi(f["n"])
			if err != nil {
				return nil, "Quantité invalide."
			}
			return func(st *game.State) (game.Result, error) {
				return game.Use(st, s.content, s.cfg, f["use"], n, s.now())
			}, ""
		}
		f, bad := formFields(form, "equip")
		if bad != "" {
			return nil, bad
		}
		return func(st *game.State) (game.Result, error) {
			if err := game.Equip(st, s.content, s.cfg, f["equip"], s.now()); err != nil {
				return game.Result{}, err
			}
			return game.Result{Messages: []string{"Vous équipez : " + s.name(f["equip"]) + "."}}, nil
		}, ""
	})
}

// ---- fabrication ----

type ingredientView struct {
	Name       string
	Have, Need int
}

type recipeView struct {
	Item, Name, Image string
	Count             int
	Ingredients       []ingredientView
	Max               int
}

type bookGroup struct {
	Name    string
	Recipes []recipeView
}

type fabricationData struct {
	pageBase
	Groups []bookGroup
}

func (s *server) fabrication(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := fabricationData{pageBase: s.base(w, r, &st)}
	groups := map[string]*bookGroup{}
	for _, rec := range game.Craftable(&st, s.content) {
		rv := recipeView{Item: rec.Item, Name: s.name(rec.Item), Image: s.image(rec.Item), Count: max(rec.Count, 1), Max: -1}
		ids := make([]string, 0, len(rec.Needs))
		for id := range rec.Needs {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			need, have := rec.Needs[id], st.Inventory[id]
			rv.Ingredients = append(rv.Ingredients, ingredientView{Name: s.name(id), Have: have, Need: need})
			if need > 0 && (rv.Max < 0 || have/need < rv.Max) {
				rv.Max = have / need
			}
		}
		if e := s.cfg.CraftEnergy; e > 0 && (rv.Max < 0 || st.Vitals[content.Energie]/e < rv.Max) {
			rv.Max = st.Vitals[content.Energie] / e
		}
		rv.Max = max(rv.Max, 0)
		if st.InComa {
			rv.Max = 0
		}
		gname := sansLivre
		if rec.Book != "" {
			gname = s.name(rec.Book)
		}
		g := groups[gname]
		if g == nil {
			g = &bookGroup{Name: gname}
			groups[gname] = g
		}
		g.Recipes = append(g.Recipes, rv)
	}
	for _, g := range groups {
		sort.Slice(g.Recipes, func(i, j int) bool { return g.Recipes[i].Name < g.Recipes[j].Name })
		d.Groups = append(d.Groups, *g)
	}
	sort.Slice(d.Groups, func(i, j int) bool {
		a, b := d.Groups[i].Name, d.Groups[j].Name
		if (a == sansLivre) != (b == sansLivre) {
			return a == sansLivre
		}
		return a < b
	})
	s.render(w, "fabrication", d)
}

func (s *server) craftPost() http.HandlerFunc {
	return s.postHandler("/jeu/fabrication.html", func(form url.Values) (mutation, string) {
		f, bad := formFields(form, "item", "n")
		if bad != "" {
			return nil, bad
		}
		n, err := strconv.Atoi(f["n"])
		if err != nil {
			return nil, "Quantité invalide."
		}
		return func(st *game.State) (game.Result, error) {
			return game.Craft(st, s.content, s.cfg, f["item"], n, s.now())
		}, ""
	})
}

// ---- campement ----

// campement.html, after sources/retro/2026-11-28-jeu/pages/jeu/campement.html (no camp: pasdecampement.jpg alone) and the
// pages of the autonomous player (joueur/pages crawl-jeu_campement.html, …goto-jeu_fabriquer_campement.html_id_405).

type campElement struct {
	ID          int // retro id of the construction (fabriquer_campement.html?id=)
	Name, Image string
	Desc        []string
	Side        string // gauche or droit
	Costs       []campCost
}

type campCost struct {
	Name, Image string
	Qty         int
	Stock       int
}

// campInfoLine is a line of #information: the fabrication result (« Vous avez fabriqué <b>1 abri de fortune</b> »).
type campInfoLine struct {
	Text, Bold string
	Error      bool
}

type campementData struct {
	pageBase
	HasCamp, AtCamp bool
	Security        int
	Info            []campInfoLine
	Actions         []actionView
	Elements        []campElement
	Builds          []campElement
}

const builtPrefix = "Vous avez fabriqué "

// campDescriptions are the retro texts of the camp elements seen in a capture; the others have none (guess).
var campDescriptions = map[string][]string{
	"hamac":           {"Cet élément de campement débloque une action qui vous permet de récupérer 100% d'énergie une fois par jour."},
	"abri_de_fortune": {"Un abri rudimentaire.", "Sécurité du campement : +5 points."},
}

var campCostOrder = []string{"feuille", "pierre", "bois"}

func campCostRank(id string) int {
	if i := slices.Index(campCostOrder, id); i >= 0 {
		return i
	}
	return len(campCostOrder)
}

// levelUpMessage is the retro text (#information of joueur/pages crawl-jeu_campement.html).
const levelUpMessage = "Bravo, vous avez passé un niveau !"

// campSecurity is the security of the camp. guess: only the abri de fortune (+5 points, retro text) counts.
func campSecurity(st *game.State) int {
	if st.Inventory["abri_de_fortune"] > 0 {
		return 5
	}
	return 0
}

func (s *server) campement(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	c := s.content
	d := campementData{pageBase: s.base(w, r, &st)}
	if f := d.Flash; f != nil {
		d.Flash = nil
		for _, m := range f.Messages {
			l := campInfoLine{Text: m, Error: f.Error}
			if rest, ok := strings.CutPrefix(m, builtPrefix); ok {
				l.Text, l.Bold = builtPrefix, rest
			}
			d.Info = append(d.Info, l)
		}
	}
	if st.Camp == nil {
		s.render(w, "campement", d)
		return
	}
	d.HasCamp = true
	d.AtCamp = *st.Camp == st.Pos
	d.Security = campSecurity(&st)
	var ids []string
	for id, it := range c.Items {
		if it.Category == "camp" && st.Inventory[id] > 0 {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		d.Elements = append(d.Elements, campElement{Name: strings.ToLower(s.name(id)), Image: s.image(id), Desc: campDescriptions[id]})
	}
	var builds []string
	for id := range content.CampBuildRetroIDs {
		builds = append(builds, id)
	}
	sort.Slice(builds, func(i, j int) bool {
		return content.CampBuildRetroIDs[builds[i]] < content.CampBuildRetroIDs[builds[j]]
	})
	for _, id := range builds {
		if st.Inventory[id] > 0 {
			continue
		}
		var found bool
		var rec content.Recipe
		for _, r := range c.Recipes {
			if r.Item == id {
				rec, found = r, true
				break
			}
		}
		if found || id == game.NapItem { // the hamac is free
			e := campElement{ID: content.CampBuildRetroIDs[id], Name: strings.ToLower(s.name(id)), Image: s.image(id), Desc: campDescriptions[id]}
			var needs []string
			for need := range rec.Needs {
				needs = append(needs, need)
			}
			slices.SortFunc(needs, func(a, b string) int { // the retro lists feuille, pierre, bois
				ra, rb := campCostRank(a), campCostRank(b)
				if ra != rb {
					return ra - rb
				}
				return strings.Compare(a, b)
			})
			for _, need := range needs {
				e.Costs = append(e.Costs, campCost{Name: strings.ToLower(s.name(need)), Image: s.image(need), Qty: rec.Needs[need], Stock: st.Inventory[need]})
			}
			d.Builds = append(d.Builds, e)
		}
	}
	for _, list := range [][]campElement{d.Elements, d.Builds} {
		for i := range list {
			list[i].Side = "gauche"
			if i%2 == 1 {
				list[i].Side = "droit"
			}
		}
	}
	if d.AtCamp {
		for _, a := range game.Available(&st, c, s.cfg, s.now()) {
			if a.CampOnly || a.Kind == "nap" {
				d.Actions = append(d.Actions, actionView{ID: a.ID, Name: a.Name, Image: imgURL(a.Image), Energy: a.Energy, RetroID: a.RetroID})
			}
		}
	}
	s.render(w, "campement", d)
}

// fabriquerCampement is GET /jeu/fabriquer_campement.html?id=<n>, the « Construire » link of campement.html (as the retro).
// A GET that changes the state: refused cross-site like action.html. It builds the element and goes back to the camp page,
// which shows the result (the retro prints it on the answer itself; a redirect keeps a reload from replaying the link).
func (s *server) fabriquerCampement(w http.ResponseWriter, r *http.Request) {
	if crossSite(r) {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
		return
	}
	done := func(f flash) { redirectFlash(w, r, "/jeu/campement.html", f) }
	item, id := "", 0
	if n, err := strconv.Atoi(r.URL.Query().Get("id")); err == nil {
		id = n
	}
	for it, rid := range content.CampBuildRetroIDs {
		if rid == id {
			item = it
		}
	}
	if item == "" {
		done(flash{Error: true, Messages: []string{"Construction inconnue."}})
		return
	}
	uid, _ := currentUser(r)
	var res game.Result
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Repair(p, s.content)
		var err error
		res, err = game.Build(p, s.content, s.cfg, item, s.now())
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

// ---- aptitudes ----

type aptitudeView struct {
	ID, Name    string
	Have, Max   int
	Prereq      string
	PrereqMet   bool
	CanAllocate bool
}

type aptitudesData struct {
	pageBase
	Level      int
	Objectives []objectiveView
	CanLevelUp bool
	NoNext     bool
	Generated  bool // objectives drawn by the generator (guess)
	Points     int
	Aptitudes  []aptitudeView
}

func (s *server) aptitudes(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	c := s.content
	d := aptitudesData{pageBase: s.base(w, r, &st), Level: st.Level, Points: st.AptitudePoints}
	allDone := false
	for _, p := range game.Progress(&st, c) {
		allDone = true
		d.Objectives = append(d.Objectives, objectiveView{Text: s.objectiveText(p.Objective), Have: p.Have, Need: max(p.Objective.Count, 1), Done: p.Done})
	}
	for _, o := range d.Objectives {
		allDone = allDone && o.Done
	}
	hasNext := game.HasLevel(c, st.Level+1)
	d.Generated = game.GeneratedLevel(c, st.Level)
	d.NoNext = !hasNext
	d.CanLevelUp = allDone && hasNext
	for id, a := range c.Aptitudes {
		v := aptitudeView{ID: id, Name: a.Name, Have: st.Aptitudes[id], Max: a.Max, PrereqMet: true}
		if ps := game.Prerequisites(c, id); len(ps) > 0 {
			texts := make([]string, len(ps))
			for i, p := range ps {
				texts[i] = p.String()
				v.PrereqMet = v.PrereqMet && st.Aptitudes[p.ID] >= p.Points
			}
			v.Prereq = "Nécessite " + strings.Join(texts, ", ")
		}
		v.CanAllocate = v.PrereqMet && v.Have < v.Max && st.AptitudePoints > 0
		d.Aptitudes = append(d.Aptitudes, v)
	}
	sort.Slice(d.Aptitudes, func(i, j int) bool { return d.Aptitudes[i].Name < d.Aptitudes[j].Name })
	s.render(w, "aptitudes", d)
}

// levelUpPost passes the level from the aptitudes page (/jeu/niveau.html) or from the objectives of jouer.html, which
// has the retro name /jeu/niveau_suivant.html; page is where the player goes back to.
func (s *server) levelUpPost(page string) http.HandlerFunc {
	return s.postHandler(page, func(form url.Values) (mutation, string) {
		if _, bad := formFields(form); bad != "" {
			return nil, bad
		}
		return func(st *game.State) (game.Result, error) {
			if err := game.LevelUp(st, s.content, s.cfg, s.now()); err != nil {
				return game.Result{}, err
			}
			return game.Result{Messages: []string{levelUpMessage}}, nil
		}, ""
	})
}

func (s *server) allocatePost() http.HandlerFunc {
	return s.postHandler("/jeu/aptitudes.html", func(form url.Values) (mutation, string) {
		f, bad := formFields(form, "apt", "pts")
		if bad != "" {
			return nil, bad
		}
		pts, err := strconv.Atoi(f["pts"])
		if err != nil {
			return nil, "Quantité invalide."
		}
		return func(st *game.State) (game.Result, error) {
			if err := game.Allocate(st, s.content, s.cfg, f["apt"], pts, s.now()); err != nil {
				return game.Result{}, err
			}
			return game.Result{Messages: []string{strconv.Itoa(pts) + " point(s) investi(s) en " + s.content.Aptitudes[f["apt"]].Name + "."}}, nil
		}, ""
	})
}

// bientotPages are the pages of the retro menus that the remake does not have yet; they show a placeholder (guess).
var bientotPages = []string{"amis", "messagerie", "trocs", "extras", "goodies", "options", "profil"}

// pageRedirects sends the retro pages whose content already exists elsewhere to its section, until tasks 5 and 6
// give them their own page (302, fixed targets).
var pageRedirects = map[string]string{
	"/jeu/artefacts.html":    "/jeu/inventaire.html#artefacts",
	"/jeu/livres.html":       "/jeu/inventaire.html#livres",
	"/jeu/equipement.html":   "/jeu/inventaire.html#equipements",
	"/jeu/bidouilles.html":   "/jeu/inventaire.html#bidouilles",
	"/jeu/outils.html":       "/jeu/inventaire.html#outils",
	"/jeu/objets_quete.html": "/jeu/inventaire.html#objets-quete",
}

func (s *server) bientot(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	s.render(w, "bientot", struct{ pageBase }{s.base(w, r, &st)})
}
