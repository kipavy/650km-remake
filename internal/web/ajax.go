package web

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

// GET /jeu/action.html?id=<n>&t=<ms> and GET /jeu/refresh_objectif.html are the XHR routes of the original ajax.js
// (sources/retro/2026-11-28-jeu/assets/javascript/ajax.js__v=3, docs/research/2026-11-28-capture-ecarts.md §1.6).
// The raw answers of the retro are the fixtures of testdata/rawr/.

// actionHook adds HTML blocks to the result block (#resultat) after a successful action; the plans register theirs
// in actionHooks, keyed by the action id (game.Input.Action), from an init function. A hook runs outside the
// player's lock, on a copy of the state, and never changes the number of blocks of the answer.
type actionHook func(s *server, r *http.Request, uid int64, st *game.State, res *game.Result) []string

var actionHooks = map[string]actionHook{}

const rawrSep = "###RAWR###"

// moveDirByID maps the ids of the arrows a#d36..a#d43 to the directions of game.Input.
var moveDirByID = func() map[int]string {
	m := map[int]string{}
	for dir, id := range content.MoveRetroIDs {
		m[id] = dir
	}
	return m
}()

// crossSite refuses the requests a cross-site page could trigger: a GET that changes the state is exposed to CSRF
// (an <img src> would do), so the browser's Sec-Fetch-Site must say same-origin (Review Focus 1 of the plan). "none"
// (typed URL, bookmark) and "same-site" (a sibling subdomain) are refused as well: the page itself only ever fetches
// from its own origin. Browsers send Sec-Fetch-* only to secure origins (HTTPS, localhost): over plain HTTP on the LAN
// the header is absent, so a request without it is accepted only when its Referer is a page of this same host (the
// game's own links and ajax.js send one). The session cookie is SameSite=Strict as a second guard.
func crossSite(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin":
		return false
	case "":
		ref, err := url.Parse(r.Referer())
		return err != nil || r.Referer() == "" || ref.Host != r.Host
	default:
		return true
	}
}

// resolveAction turns a retro id into a game input. msg is the error shown in #resultat when it cannot.
func (s *server) resolveAction(raw string) (in game.Input, msg string) {
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return in, "Action inconnue."
	}
	if dir, ok := moveDirByID[id]; ok {
		return game.Input{Action: "se_deplacer", Dir: dir}, ""
	}
	switch id {
	case content.BuiltinRetroIDMin:
		return in, "Choisissez l'île de destination." // the dolphin needs a choice: form of #actions-choix
	case content.BuiltinRetroIDMin + 1:
		return game.Input{Action: game.ActionComaExit}, ""
	}
	for _, a := range s.content.Actions {
		if a.RetroID == id && a.Kind != "move" {
			return game.Input{Action: a.ID}, ""
		}
	}
	return in, "Action inconnue."
}

// gain reads a gathering result: one resource found, shown like the retro. The "Vous trouvez" line it replaces is dropped.
func (s *server) gain(res game.Result) (*gainView, []string) {
	if len(res.Found) != 1 {
		return nil, res.Messages
	}
	var g gainView
	for id, q := range res.Found {
		g = gainView{Image: s.image(id), Name: strings.ToLower(s.name(id)), Qty: q}
	}
	var rest []string
	for _, m := range res.Messages {
		if !strings.HasPrefix(m, "Vous trouvez ") {
			rest = append(rest, m)
		}
	}
	return &g, rest
}

func (s *server) ajaxAction(w http.ResponseWriter, r *http.Request) {
	if crossSite(r) {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
		return
	}
	uid, _ := currentUser(r)
	in, bad := s.resolveAction(r.URL.Query().Get("id"))
	var (
		st      game.State
		res     game.Result
		lines   []string
		refused string
	)
	if bad != "" {
		refused = bad
	} else {
		err := s.st.WithPlayer(uid, func(p *game.State) error {
			game.Repair(p, s.content)
			var err error
			if res, err = game.Do(p, s.content, s.cfg, s.rng, in, s.now()); err != nil {
				return err
			}
			lines = game.TakeLog(p)
			st = *p
			return nil
		})
		switch {
		case errors.Is(err, game.ErrRefused):
			refused = refusalText(err)
		case errors.Is(err, store.ErrNoPlayer):
			s.rawr(w, "1", "true")
			return
		case err != nil:
			s.serverError(w, err)
			return
		}
	}
	if refused != "" { // nothing changed: show the current state next to the message
		var ok bool
		if st, ok = s.stateForAjax(w, r); !ok {
			return
		}
		if st.InComa {
			s.rawr(w, "1", "true") // already in a coma: the page reloads and goes to coma.html
			return
		}
	} else if st.InComa {
		s.rawr(w, "1", "true") // the page reloads and shows the coma (jouer.html, then coma.html)
		return
	}
	d := s.jeuData(r, &st)
	// guess: the retro answers 11 (then combat.html) when an animal is met; the remake settles the fight in the same
	// request and shows the fight sheet in #resultat (block 2) with a first block of 1, since it has no combat.html page.
	if refused != "" {
		d.Flash = &flash{Error: true, Messages: []string{refused}}
	} else {
		var msgs []string
		d.Gain, msgs = s.gain(res)
		if len(msgs) == 0 && d.Gain == nil {
			msgs = []string{"C'est fait."}
		}
		if len(msgs) > 0 {
			d.Flash = &flash{Messages: msgs}
		}
		d.Combat = s.combatView(res.Combat)
		d.Journal = lines
	}
	blocks := []string{"1", "false"}
	render := func(name string, data any) {
		var buf bytes.Buffer
		if err := s.pages["blocs"].ExecuteTemplate(&buf, name, data); err != nil {
			panic(fmt.Errorf("ajax block %s: %w", name, err))
		}
		blocks = append(blocks, buf.String())
	}
	defer func() {
		if e := recover(); e != nil {
			s.serverError(w, fmt.Errorf("%v", e))
		}
	}()
	// The order and the number of the blocks are those of showSuccessAction (ajax.js): [2] to [17].
	render("bloc_resultat", d)
	if hook := actionHooks[in.Action]; hook != nil && bad == "" && refused == "" {
		if extra := hook(s, r, uid, &st, &res); len(extra) > 0 {
			blocks[len(blocks)-1] += "\n" + strings.Join(extra, "\n") // inside the same block
		}
	}
	render("bloc_energie", d)
	for _, v := range d.Vitals { // sante, faim, hygiene, soif
		render("bloc_vital", v)
	}
	render("bloc_maladie", d)
	render("bloc_case", d)
	render("bloc_texte", d)
	render("bloc_environnement", d)
	render("bloc_actions_env", d)
	render("bloc_actions_obj", d)
	render("bloc_manger", d)
	render("bloc_inventaire", d)
	render("bloc_carte", d)
	blocks = append(blocks, template.HTMLEscapeString(d.Island))
	s.rawr(w, blocks...)
}

// stateForAjax is the current state (clocks advanced) for an answer that changed nothing.
func (s *server) stateForAjax(w http.ResponseWriter, r *http.Request) (game.State, bool) {
	st, _, ok := s.load(w, r, func(int64) { s.rawr(w, "1", "true") }, false)
	return st, ok
}

// rawr writes the blocks the way the retro does, each on its own lines between separators.
func (s *server) rawr(w http.ResponseWriter, blocks ...string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte("\n" + strings.Join(blocks, "\n"+rawrSep+"\n") + "\n"))
}

// refreshObjectif answers rafraichirObjectifs()/ajax_objectif: the content of #objectifs.
func (s *server) refreshObjectif(w http.ResponseWriter, r *http.Request) {
	if crossSite(r) {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
		return
	}
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := s.jeuData(r, &st)
	var buf bytes.Buffer
	if err := s.pages["blocs"].ExecuteTemplate(&buf, "bloc_objectifs", d); err != nil {
		s.serverError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(buf.Bytes())
}

// actionner is the camp action link of campement.html (GET /jeu/actionner.html?id=<n>, as the retro,
// joueur/pages/…actionner.html_id_6644). It acts like action.html, then goes back to campement.html with the result in
// the flash. guess: <n> is our retro_id of the action (the retro uses the id of the camp element, e.g. 6644), and the
// result text is shown in the flash block above the page (the retro prints it in a #information block).
func (s *server) actionner(w http.ResponseWriter, r *http.Request) {
	if crossSite(r) {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
		return
	}
	done := func(f flash) { redirectFlash(w, r, "/jeu/campement.html", f) }
	in, bad := s.resolveAction(r.URL.Query().Get("id"))
	if bad != "" {
		done(flash{Error: true, Messages: []string{bad}})
		return
	}
	uid, _ := currentUser(r)
	var res game.Result
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Repair(p, s.content)
		var err error
		res, err = game.Do(p, s.content, s.cfg, s.rng, in, s.now())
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
		if g, msgs := s.gain(res); g != nil {
			res.Messages = append([]string{fmt.Sprintf("Vous récupérez %d %s", g.Qty, g.Name)}, msgs...)
		}
		if len(res.Messages) == 0 {
			res.Messages = []string{"C'est fait."}
		}
		done(flash{Messages: res.Messages})
	}
}
