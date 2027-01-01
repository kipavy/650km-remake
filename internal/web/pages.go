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
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

// Camp actions are listed on campement.html (via actionner, ajax.go), run by GET /jeu/action.html;
// no redirect target is ever taken from the request.

type pageBase struct {
	Heure, Mn, Sec int
	CSRF           string
	Flash          *flash
	IsAdmin        bool
	Active         string        // id of the current #menu-jeu icon, "" when none
	Player         *playerChrome // nil outside a player's pages (admin)
	ComaMap        bool          // coma.html: clic_carte.jpg instead of the mini-map
	Monde          mondeView     // plan 4: data of the bloc_monde_* fragments (monde.go)

	NewsNew bool // a news not read yet: « Nouveau » on the News link

	ChatUnread int // chat lines not read yet: the number next to Messagerie

	Options store.UserOptions // options.html of the player (flash headers, tooltips, modern interface)

	Original bool // in the modern interface, show the original content of a page that has a modern one (ruins)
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
		b.Options, _ = s.st.Options(uid)
		b.ChatUnread, _ = s.st.ChatUnread(uid)
	}
	return b
}

// base is chrome plus the pending flash, which it consumes, and the player's banner and mini-map when st is set.
func (s *server) base(w http.ResponseWriter, r *http.Request, st *game.State) pageBase {
	b := s.chrome(r)
	if st != nil {
		b.Player = s.playerChrome(st)
		b.NewsNew = st.NewsSeen < s.lastNews()
	}
	b.Monde = s.monde(r, st)
	b.Flash = takeFlash(w, r)
	return b
}

// loadState applies Advance, saves, and returns a copy; ok is false when a response was already written.
// A player without state goes to onNew, or is redirected to jouer.html when onNew is nil.
func (s *server) loadState(w http.ResponseWriter, r *http.Request, onNew func(uid int64)) (game.State, bool) {
	st, _, ok := s.load(w, r, onNew, false)
	return st, ok
}

// friends is the number of friends of uid, and whether every other survivor is one (game.State.Friends, FriendsAll).
func (s *server) friends(uid int64) (int, bool, error) {
	n, err := s.st.FriendCount(uid)
	if err != nil {
		return 0, false, err
	}
	others, err := s.st.OtherPlayers(uid)
	return n, n >= others, err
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
	if err := s.contests(uid, &st); err != nil {
		s.serverError(w, err)
		return st, nil, false
	}
	if st.Friends, st.FriendsAll, err = s.friends(uid); err != nil {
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
	return s.postHandlerTo(page, func(form url.Values) (mutation, string, string) {
		fn, bad := parse(form)
		return fn, bad, page
	})
}

// postHandlerTo is postHandler where parse also names the page to go back to (a fixed handler constant, as page): the
// sections of fabrication.html have their own ?id=. page is where a bad CSRF token goes.
func (s *server) postHandlerTo(page string, parse func(form url.Values) (mutation, string, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !guardPost(w, r, page) {
			return
		}
		fn, bad, back := parse(r.PostForm)
		done := func(f flash) { redirectFlash(w, r, back, f) }
		if bad != "" {
			done(flash{Error: true, Messages: []string{bad}})
			return
		}
		uid, _ := currentUser(r)
		var res game.Result
		friends, all, err := s.friends(uid)
		if err != nil {
			s.serverError(w, err)
			return
		}
		err = s.st.WithPlayer(uid, func(st *game.State) error {
			game.Repair(st, s.content) // as loadState, so the mutation sees what a GET shows
			st.Friends, st.FriendsAll = friends, all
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
	if strings.HasPrefix(file, "media/7/") {
		return "/" + file // an icon of the capture, served as the retro (assets/media/7/data/objets/…)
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

// ---- inventaire ---- (inventaire.go)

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
	Percent                       int    // solidity left in %, 100 for an item that never wears (guess, equipement.html)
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
	v := slotView{Slot: slot, Name: s.name(id), Image: s.image(id), Percent: 100}
	if left, total, ok := s.solidity(st, id); ok {
		v.Solidity = fmt.Sprintf("Solidité : %d / %d", left, total)
		v.WearWidth = left * wearGaugeWidth / total
		v.Percent = left * 100 / total
	}
	return v
}

// apImage is the wiki icon of an adventure point.
const apImage = "Point_d'aventure.gif"

// apRetroImage is the icon of the adventure points on the retro combat.html (objets/309, 12 px in the bilan).
const apRetroImage = "media/7/data/objets/309/31114649.gif"

// ---- campement ----

// campement.html, after sources/retro/2026-11-28-jeu/pages/jeu/campement.html (no camp: pasdecampement.jpg alone) and the
// pages of the autonomous player (joueur/pages crawl-jeu_campement.html, …goto-jeu_fabriquer_campement.html_id_405).

type campElement struct {
	ID          int // retro id of the element (fabriquer_campement.html?id= / evoluer_campement.html?id=)
	Name, Image string
	Solidity    int // in the tooltip of an owned element: « <b>abri de fortune</b><br />Solidité: 50 »
	Desc        []string
	Side        string // gauche or droit
	Costs       []campCost
	Next        *campNext // the evolution of an owned element, nil when it has none
}

// campNext is the « Evoluer » block of an owned element: the next element of its chain.
type campNext struct {
	Name, Image string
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
	Resistance      int
	Fire            string // « éteint » or the hours left (« 10H », forum:32533)
	Info            []campInfoLine
	Actions         []actionView
	Elements        []campElement
	Builds          []campElement
}

const builtPrefix = "Vous avez fabriqué "

// campDescriptions are the retro texts of the camp elements seen in a capture (joueur/pages
// …2026-11-29T22-59-38-622Z-goto-jeu_campement.html); the others have none (guess).
var campDescriptions = map[string][]string{
	"hamac":              {"Cet élément de campement débloque une action qui vous permet de récupérer 100% d'énergie une fois par jour."},
	"abri_de_fortune":    {"Un abri rudimentaire.", "Sécurité du campement : +5 points."},
	"barriere_en_bois":   {"Une barrière rudimentaire.", "Sécurité du campement : +5 points."},
	"digue_de_retenue":   {"Une digue rudimentaire.", "( permet d'encaisser les inondations )"},
	"douche":             {"Une douche rudimentaire pour se laver.", "Hygiène : +5% utilisable 1 fois par jour."},
	"muret_de_pierre":    {"Un petit muret de pierre contre la faune.", "Sécurité du campement : +5 points."},
	"protege_feu":        {"Permet de maintenir du feu en état.", "Résistance aux maladies : +2%"},
	"recuperateur_d_eau": {"Une réserve d'eau à boire.", "Soif : +5% utilisable 1 fois par jour."},
	"toit_de_feuilles":   {"Un toit protecteur si l'on dort au camp à minuit.  Résistance aux maladies : +5%"},
}

var campCostOrder = []string{"tissu", "feuille", "pierre", "silex", "bois"}

func campCostRank(id string) int {
	if i := slices.Index(campCostOrder, id); i >= 0 {
		return i
	}
	return len(campCostOrder)
}

// levelUpMessage is the retro text (#information of joueur/pages crawl-jeu_campement.html).
const levelUpMessage = "Bravo, vous avez passé un niveau !"

// campSecurity is the security of the camp: the sum of the « Sécurité : +N » (wiki) of the owned elements. The retro
// shows 5 with an abri de fortune (+5), a douche, a hamac and a récupérateur d'eau; the sum is a guess.
func campSecurity(st *game.State, c *content.Content) int {
	n := 0
	for id, q := range st.Inventory {
		if it := c.Items[id]; q > 0 && it.Category == "camp" {
			n += it.Security
		}
	}
	return n
}

// campCosts lists the ingredients of the recipe of item, in the order of the retro (tissu, feuille, pierre, silex, bois).
func (s *server) campCosts(st *game.State, item string) []campCost {
	rec, _ := recipeOf(game.EventContent(s.content, s.cfg, s.now()), item) // the hamac is free: no recipe
	var needs []string
	for need := range rec.Needs {
		needs = append(needs, need)
	}
	slices.SortFunc(needs, func(a, b string) int {
		ra, rb := campCostRank(a), campCostRank(b)
		if ra != rb {
			return ra - rb
		}
		return strings.Compare(a, b)
	})
	var out []campCost
	for _, need := range needs {
		out = append(out, campCost{Name: strings.ToLower(s.name(need)), Image: s.image(need), Qty: rec.Needs[need], Stock: st.Inventory[need]})
	}
	return out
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
	d.Security = campSecurity(&st, c)
	d.Resistance, d.Fire = game.CampResistance(&st, c, s.now()), "éteint"
	if h := game.FireHours(&st, s.cfg, s.now()); h > 0 {
		d.Fire = strconv.Itoa(h) + "H"
	}
	var ids []string
	for id, it := range c.Items {
		if it.Category == "camp" && st.Inventory[id] > 0 {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids) // retro: abri de fortune, douche, hamac, récupérateur d'eau
	for _, id := range ids {
		it := c.Items[id]
		e := campElement{ID: it.BuildID, Name: strings.ToLower(s.name(id)), Image: s.image(id), Desc: campDescriptions[id]}
		e.Solidity = game.CampSolidity(&st, c, id)
		// guess: the evolution is shown only when the wiki conditions of the next level are met (the retro shows it
		// for level 1 → 2, which has none)
		if next := game.Evolvable(&st, c, id); next != "" {
			e.Costs = s.campCosts(&st, next)
			e.Next = &campNext{Name: strings.ToLower(s.name(next)), Image: s.image(next)}
		}
		d.Elements = append(d.Elements, e)
	}
	for _, id := range game.Buildable(&st, c, s.cfg) {
		e := campElement{ID: c.Items[id].BuildID, Name: strings.ToLower(s.name(id)), Image: s.image(id), Desc: campDescriptions[id]}
		e.Costs = s.campCosts(&st, id)
		d.Builds = append(d.Builds, e)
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
	s.campLink(w, r, "Construction inconnue.", game.Build)
}

// evoluerCampement is GET /jeu/evoluer_campement.html?id=<n>, the « Evoluer » link of an owned element of campement.html
// (retro: the id is the one of the owned element, evoluer_campement.html?id=73 for the abri de fortune). Same guards and
// answer as fabriquerCampement.
func (s *server) evoluerCampement(w http.ResponseWriter, r *http.Request) {
	s.campLink(w, r, "Elément inconnu.", game.Evolve)
}

func (s *server) campLink(w http.ResponseWriter, r *http.Request, unknown string,
	act func(*game.State, *content.Content, config.Config, string, time.Time) (game.Result, error)) {
	if crossSite(r) {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
		return
	}
	done := func(f flash) { redirectFlash(w, r, "/jeu/campement.html", f) }
	id := 0
	if n, err := strconv.Atoi(r.URL.Query().Get("id")); err == nil {
		id = n
	}
	item, _ := game.BuildItem(s.content, id)
	if item == "" {
		done(flash{Error: true, Messages: []string{unknown}})
		return
	}
	uid, _ := currentUser(r)
	var res game.Result
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Repair(p, s.content)
		var err error
		res, err = act(p, s.content, s.cfg, item, s.now())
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
	ID, Name, Description string
	Have                  int // « Niveau N »
	CanAllocate           bool
}

type aptitudesData struct {
	pageBase
	Points    int
	Aptitudes []aptitudeView
}

// aptitudes is aptitudes.html, after sources/retro/2026-11-28-details/pages/jeu/aptitudes.html and
// joueur/pages/crawl-jeu_aptitudes.html: only the unlocked aptitudes (the ones without prerequisite at the start, or whose
// prerequisites are reached), each with its description and « Niveau N ». The objectives and the level-up are on
// objectifs.html, not here (§6).
func (s *server) aptitudes(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	c := s.content
	d := aptitudesData{pageBase: s.base(w, r, &st), Points: st.AptitudePoints}
	for id, a := range c.Aptitudes {
		unlocked := true
		for _, p := range game.Prerequisites(c, id) {
			unlocked = unlocked && st.Aptitudes[p.ID] >= p.Points
		}
		if have := st.Aptitudes[id]; (unlocked && !a.Ancient) || have > 0 { // the Ancients' ones come with an idol only

			d.Aptitudes = append(d.Aptitudes, aptitudeView{ID: id, Name: a.Name, Description: a.Description, Have: have,
				CanAllocate: unlocked && !a.Ancient && have < a.Max && st.AptitudePoints > 0 && !st.InComa})
		}
	}
	sort.Slice(d.Aptitudes, func(i, j int) bool { return d.Aptitudes[i].Name < d.Aptitudes[j].Name })
	s.render(w, "aptitudes", d)
}

// levelUpPost passes the level from the objectives (objectifs.html, jouer.html) with the retro name
// /jeu/niveau_suivant.html; page is where the player goes back to.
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

func (s *server) bientot(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	s.render(w, "bientot", struct{ pageBase }{s.base(w, r, &st)})
}

func recipeOf(c *content.Content, item string) (content.Recipe, bool) {
	for _, r := range c.Recipes {
		if r.Item == item {
			return r, true
		}
	}
	return content.Recipe{}, false
}
