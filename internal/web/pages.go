package web

import (
	"errors"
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

// Camp actions on campement.html post to /jeu/action.html, which redirects to jouer.html;
// no redirect target is ever taken from the request.

const sansLivre = "Sans livre"

type pageBase struct {
	Heure, Mn, Sec int
	CSRF           string
	Flash          *flash
	IsAdmin        bool
	Player         *playerChrome // nil outside a player's pages (admin)
}

// chrome fills the clock and CSRF token shared by every game page.
func (s *server) chrome(r *http.Request) pageBase {
	paris := s.now().In(s.cfg.Location)
	b := pageBase{Heure: paris.Hour(), Mn: paris.Minute(), Sec: paris.Second(), CSRF: csrfToken(r)}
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

type stockView struct {
	ID, Name, Image string
	Qty             int
	Spoil           int
	Equippable      bool
	Usable          bool
	Equipped        bool
}

type slotView struct{ Slot, Name, Image, Silhouette string }

type inventaireData struct {
	pageBase
	Resources, Items []stockView
	Equipped         []slotView
}

func (s *server) inventaire(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := inventaireData{pageBase: s.base(w, r, &st)}
	equipped := map[string]bool{}
	for slot, id := range st.Equipped {
		equipped[id] = true
		d.Equipped = append(d.Equipped, slotView{Slot: slot, Name: s.name(id), Image: s.image(id)})
	}
	sort.Slice(d.Equipped, func(i, j int) bool { return d.Equipped[i].Slot < d.Equipped[j].Slot })
	for id, q := range st.Inventory {
		if q <= 0 {
			continue
		}
		v := stockView{ID: id, Name: s.name(id), Image: s.image(id), Qty: q}
		if rs, ok := s.content.Resources[id]; ok {
			if rs.Consumable {
				v.Spoil = rs.SpoilPerDay
			}
			d.Resources = append(d.Resources, v)
			continue
		}
		v.Equippable = s.content.Items[id].Slot != ""
		v.Usable = s.content.Items[id].Use != nil
		v.Equipped = equipped[id]
		d.Items = append(d.Items, v)
	}
	for _, l := range [][]stockView{d.Resources, d.Items} {
		sort.Slice(l, func(i, j int) bool { return l[i].Name < l[j].Name })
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

type campAction struct {
	ID, Name, Image string
	Energy          int
}

type campGear struct {
	Name, Image string
	Owned       bool
}

type campementData struct {
	pageBase
	HasCamp, AtCamp bool
	CampCoord       string
	Gear            []campGear
	Actions         []campAction
}

func (s *server) campement(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	c := s.content
	d := campementData{pageBase: s.base(w, r, &st)}
	if st.Camp != nil {
		d.HasCamp = true
		d.CampCoord = content.CellLabel(st.Camp.Row, st.Camp.Col)
		d.AtCamp = *st.Camp == st.Pos
	}
	seen := map[string]bool{}
	addGear := func(id string) {
		if id != "" && !seen[id] {
			seen[id] = true
			d.Gear = append(d.Gear, campGear{Name: s.name(id), Image: s.image(id), Owned: st.Inventory[id] > 0})
		}
	}
	addGear(game.NapItem)
	for _, a := range c.Actions {
		if a.CampOnly {
			addGear(a.Requires)
		}
	}
	sort.Slice(d.Gear, func(i, j int) bool { return d.Gear[i].Name < d.Gear[j].Name })
	if d.AtCamp {
		for _, a := range game.Available(&st, c, s.cfg, s.now()) {
			if a.CampOnly || a.Kind == "nap" {
				d.Actions = append(d.Actions, campAction{ID: a.ID, Name: a.Name, Image: imgURL(a.Image), Energy: a.Energy})
			}
		}
	}
	s.render(w, "campement", d)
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

func (s *server) levelUpPost() http.HandlerFunc {
	return s.postHandler("/jeu/aptitudes.html", func(form url.Values) (mutation, string) {
		if _, bad := formFields(form); bad != "" {
			return nil, bad
		}
		return func(st *game.State) (game.Result, error) {
			if err := game.LevelUp(st, s.content, s.cfg, s.now()); err != nil {
				return game.Result{}, err
			}
			return game.Result{Messages: []string{"Vous passez au niveau " + strconv.Itoa(st.Level) + " !"}}, nil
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
