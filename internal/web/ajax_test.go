package web

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"km650/internal/content"
	"km650/internal/game"
)

// minRNG draws the bottom of every range and never triggers a probability (no disease, no encounter).
type minRNG struct{}

func (minRNG) Intn(int) int     { return 0 }
func (minRNG) Float64() float64 { return 0.999 }

var sameOrigin = map[string]string{"Sec-Fetch-Site": "same-origin"}

// ajaxResp is the answer of GET /jeu/action.html split on ###RAWR###, as ajax.js does.
type ajaxResp struct {
	Code   int
	Raw    string
	Blocks []string
}

// plain strips the tags and folds the spaces of a block.
func plain(b string) string { return strings.Join(strings.Fields(tagRe.ReplaceAllString(b, " ")), " ") }

// Text is the readable text of #resultat (block 2).
func (r ajaxResp) Text() string {
	if len(r.Blocks) < 3 {
		return ""
	}
	return plain(r.Blocks[2])
}

// Err reports an error message in the result block.
func (r ajaxResp) Err() bool {
	return len(r.Blocks) > 2 && strings.Contains(r.Blocks[2], `id="message-erreur"`)
}

func parseRawr(rec *httptest.ResponseRecorder) ajaxResp {
	raw := rec.Body.String()
	return ajaxResp{Code: rec.Code, Raw: raw, Blocks: strings.Split(raw, "###RAWR###")}
}

func (e *testEnv) ajaxGet(t *testing.T, c *http.Cookie, target string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", target, nil)
	req.AddCookie(c)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

// ajaxID runs GET /jeu/action.html?id=<id>&amp;t=… exactly like ajax.js (literal &amp;).
func (e *testEnv) ajaxID(t *testing.T, c *http.Cookie, id string) ajaxResp {
	t.Helper()
	rec := e.ajaxGet(t, c, "/jeu/action.html?id="+id+"&amp;t=1795867314275", sameOrigin)
	if rec.Code != http.StatusOK {
		t.Fatalf("action id=%s: status %d", id, rec.Code)
	}
	return parseRawr(rec)
}

// act runs an action of the game by its slug (or a move: slug se_deplacer and the direction) through the AJAX route.
// A test action without retro id gets one.
func (e *testEnv) act(t *testing.T, c *http.Cookie, slug string, dir ...string) ajaxResp {
	t.Helper()
	ct := e.h.(*server).content
	var id int
	switch {
	case slug == "se_deplacer" && len(dir) == 1:
		id = content.MoveRetroIDs[dir[0]]
	case slug == game.ActionComaExit:
		id = content.BuiltinRetroIDMin + 1
	default:
		a, ok := ct.Actions[slug]
		if !ok {
			t.Fatalf("unknown action %q", slug)
		}
		if a.RetroID == 0 {
			a.RetroID = 5000 + len(ct.Actions)
			ct.Actions[slug] = a
		}
		id = a.RetroID
	}
	return e.ajaxID(t, c, strconv.Itoa(id))
}

// actionID is the retro id of an action of the test content (see act).
func (e *testEnv) actionID(t *testing.T, slug string) int {
	t.Helper()
	ct := e.h.(*server).content
	a, ok := ct.Actions[slug]
	if !ok {
		t.Fatalf("unknown action %q", slug)
	}
	if a.RetroID == 0 {
		a.RetroID = 5000 + len(ct.Actions)
		ct.Actions[slug] = a
	}
	return a.RetroID
}

// readFixture reads a raw answer of the retro (testdata/rawr).
func readFixture(t *testing.T, name string) []string {
	t.Helper()
	b, err := os.ReadFile("testdata/rawr/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(string(b), "###RAWR###")
}

var blockIDRe = regexp.MustCompile(`\bid="([^"]+)"`)

func blockIDs(b string) map[string]bool {
	m := map[string]bool{}
	for _, x := range blockIDRe.FindAllStringSubmatch(b, -1) {
		m[x[1]] = true
	}
	return m
}

// addFruits gives the test island the retro action « Cueillir des fruits » (id 8, yields fruits et légumes).
func addFruits(c *content.Content) {
	c.Actions["ceuillir_des_fruits"] = content.Action{ID: "ceuillir_des_fruits", RetroID: 8, RetroIDSource: "retro", Name: "Cueillir des fruits",
		Kind: "gather", Energy: 5, Yields: "fruits_et_legumes", Quantity: "normal", Source: "retro"}
	pl := c.Terrains["plage"]
	pl.Actions = append(pl.Actions, "ceuillir_des_fruits")
	c.Terrains["plage"] = pl
}

// TestAjaxActionBlocks compares our answers with the raw answers of the retro: same number of blocks, same first block,
// same shape of the result text, in each block the ids of the fixture (the markup that ajax.js and the CSS rely on),
// and the played action among the links of block 12.
func TestAjaxActionBlocks(t *testing.T) {
	cases := []struct {
		fixture string
		slug    string // played
		dir     string
		rng     game.RNG
		text    *regexp.Regexp
		guess   bool
	}{
		{"ramassage_pluriel.txt", "ceuillir_des_fruits", "", maxRNG{}, regexp.MustCompile(`^Vous récupérez \d+ unités de fruits et légumes$`), false},
		{"ramassage_singulier.txt", "ramasser_des_feuilles", "", minRNG{}, regexp.MustCompile(`^Vous récupérez 1 feuille$`), false},
		{"deplacement.guess.txt", "se_deplacer", "se", maxRNG{}, regexp.MustCompile(`^Vous vous déplacez`), true},
	}
	for _, tc := range cases {
		t.Run(tc.fixture, func(t *testing.T) {
			e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addFruits, WithRNG(tc.rng))
			c := e.player(t)
			want := readFixture(t, tc.fixture)
			var got ajaxResp
			if tc.dir != "" {
				got = e.act(t, c, tc.slug, tc.dir)
			} else {
				got = e.act(t, c, tc.slug)
			}
			if len(want) != 18 || len(got.Blocks) != 18 {
				t.Fatalf("%d blocks, the retro sends %d", len(got.Blocks), len(want))
			}
			if strings.TrimSpace(got.Blocks[0]) != strings.TrimSpace(want[0]) || strings.TrimSpace(got.Blocks[1]) != "false" {
				t.Errorf("blocks 0 and 1: %q %q, want %q %q", got.Blocks[0], got.Blocks[1], want[0], want[1])
			}
			if !tc.text.MatchString(got.Text()) {
				t.Errorf("result text %q does not match %s", got.Text(), tc.text)
			}
			if !tc.guess && !tc.text.MatchString(plain(want[2])) && tc.slug != "ceuillir_des_fruits" {
				t.Errorf("fixture text %q", plain(want[2]))
			}
			if tc.slug == "ceuillir_des_fruits" && got.Text() != plain(want[2]) {
				t.Errorf("text %q, the retro says %q", got.Text(), plain(want[2])) // same 10 units, same words
			}
			// block 12 links the played action (the move: another action of the cell)
			slug := tc.slug
			if slug == "se_deplacer" {
				slug = "ramasser_des_feuilles"
			}
			if link := `<a id="` + strconv.Itoa(e.h.(*server).content.Actions[slug].RetroID) + `"`; !strings.Contains(got.Blocks[12], link) {
				t.Errorf("block 12 lacks %s", link)
			}
			// ids the retro has in each block (the remake adds none to the blocks it replaces, bar its own error and journal ids)
			ours := map[string]bool{"message": true, "message-erreur": true}
			for i := 2; i < len(want); i++ {
				if i == 2 && tc.guess {
					continue
				}
				have := blockIDs(got.Blocks[i])
				for id := range blockIDs(want[i]) {
					if _, err := strconv.Atoi(id); err == nil || id == "image-campement" || id == "banniereobj" || id == "resultat-image" || id == "resultat-quantite" && tc.guess {
						continue // action links of other actions, camp marker, flash banner of the retro
					}
					if !have[id] && !ours[id] {
						t.Errorf("block %d lacks id %q of the retro", i, id)
					}
				}
			}
			if !strings.Contains(plain(got.Blocks[10]), "(") || !strings.Contains(got.Blocks[9], "<img") {
				t.Errorf("blocks 9 and 10: %q %q", got.Blocks[9], got.Blocks[10])
			}
			if got.Blocks[17] = strings.TrimSpace(got.Blocks[17]); got.Blocks[17] != "Île de test" {
				t.Errorf("block 17 %q", got.Blocks[17])
			}
		})
	}
}

// TestAjaxNothingFoundShape checks the markup of a result without gain against the guessed fixture of « rien trouvé »
// (no such answer is captured, and no action of the game yields nothing yet).
func TestAjaxNothingFoundShape(t *testing.T) {
	want := readFixture(t, "rien_trouve.guess.txt")
	if len(want) != 18 || plain(want[2]) != "Vous n'avez rien trouvé" {
		t.Fatalf("fixture: %d blocks, %q", len(want), plain(want[2]))
	}
	e := newEnv(t, "../../assets")
	e.player(t)
	var buf strings.Builder
	d := jeuData{Flash: &flash{Messages: []string{"Vous n'avez rien trouvé"}}}
	if err := e.h.(*server).pages["blocs"].ExecuteTemplate(&buf, "bloc_resultat", d); err != nil {
		t.Fatal(err)
	}
	if html.UnescapeString(plain(buf.String())) != "Vous n'avez rien trouvé" || !strings.Contains(buf.String(), `id="bloc-resultat-message"`) {
		t.Errorf("result block: %s", buf.String())
	}
}

// TestAjaxSingular covers « Vous récupérez 1 … » (no « unités de »), against the captured answers « 1 feuille » and « 1 bois ».
func TestAjaxSingular(t *testing.T) {
	for _, f := range []string{"ramassage_singulier.txt", "ramassage_bois_singulier.txt"} {
		if got := plain(readFixture(t, f)[2]); !regexp.MustCompile(`^Vous récupérez 1 [a-z]+$`).MatchString(got) {
			t.Errorf("%s: %q", f, got)
		}
	}
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithRNG(minRNG{}))
	c := e.player(t)
	r := e.act(t, c, "ramasser_des_feuilles")
	if r.Text() != "Vous récupérez 1 feuille" || strings.Contains(r.Blocks[2], "unités") {
		t.Errorf("singular: %q", r.Text())
	}
	if !strings.Contains(r.Blocks[2], `<div id="resultat-quantite">1</div>`) {
		t.Error("no #resultat-quantite")
	}
	e2 := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithRNG(maxRNG{}))
	c2 := e2.player(t)
	if r := e2.act(t, c2, "ramasser_des_feuilles"); r.Text() != "Vous récupérez 10 unités de feuille" {
		t.Errorf("plural: %q", r.Text())
	}
}

// TestAjaxCrossSiteRefused: a GET that changes the state is refused unless the browser says same-origin.
func TestAjaxCrossSiteRefused(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	id := strconv.Itoa(e.h.(*server).content.Actions["ramasser_des_feuilles"].RetroID)
	for _, site := range []string{"cross-site", "same-site", "none", "bogus"} {
		rec := e.ajaxGet(t, c, "/jeu/action.html?id="+id, map[string]string{"Sec-Fetch-Site": site})
		if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), "###RAWR###") {
			t.Errorf("%s: status %d", site, rec.Code)
		}
		if rec := e.ajaxGet(t, c, "/jeu/refresh_objectif.html", map[string]string{"Sec-Fetch-Site": site}); rec.Code != http.StatusForbidden {
			t.Errorf("refresh_objectif %s: status %d", site, rec.Code)
		}
	}
	if s := e.state(t); s.Vitals[content.Energie] != 100 || len(s.Inventory) != 0 {
		t.Errorf("state changed: energy %d, inventory %v", s.Vitals[content.Energie], s.Inventory)
	}
	// a request without the header is refused too (the plan: absent or not same-origin gives 403)
	if rec := e.ajaxGet(t, c, "/jeu/action.html?id="+id, nil); rec.Code != http.StatusForbidden {
		t.Errorf("no header: status %d", rec.Code)
	}
	// plain HTTP on the LAN: no Sec-Fetch-Site, so the Referer must be a page of this host
	for _, ref := range []string{"http://evil.example/jeu/jouer.html", "http://example.com.evil/x", "not a url\x7f"} {
		if rec := e.ajaxGet(t, c, "/jeu/action.html?id="+id, map[string]string{"Referer": ref}); rec.Code != http.StatusForbidden {
			t.Errorf("no header, Referer %q: status %d", ref, rec.Code)
		}
	}
	if s := e.state(t); len(s.Inventory) != 0 {
		t.Errorf("refused requests acted: %v", s.Inventory)
	}
	if rec := e.ajaxGet(t, c, "/jeu/action.html?id="+id, map[string]string{"Referer": "http://example.com/jeu/jouer.html"}); rec.Code != http.StatusOK {
		t.Errorf("no header, same-host Referer: status %d", rec.Code)
	}
	if rec := e.ajaxGet(t, c, "/jeu/action.html?id="+id, sameOrigin); rec.Code != http.StatusOK {
		t.Errorf("same-origin: status %d", rec.Code)
	}
	if s := e.state(t); s.Inventory["feuille"] == 0 {
		t.Error("the same-origin request did not act")
	}
	// without a session there is no action at all
	if rec := e.do(t, "GET", "/jeu/action.html?id="+id, nil); rec.Code != http.StatusFound {
		t.Errorf("no session: status %d", rec.Code)
	}
}

func TestSessionCookieStrict(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	c := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	if c == nil || c.SameSite != http.SameSiteStrictMode || !c.HttpOnly {
		t.Errorf("session cookie %+v", c)
	}
}

// TestAjaxBadID: an unknown or non-numeric id gives an error in the result block and changes nothing.
func TestAjaxBadID(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	before := e.state(t)
	for _, id := range []string{"", "abc", "999999", "-3", "0", "3x", "1990", url.QueryEscape("3;4")} {
		r := e.ajaxID(t, c, id)
		if len(r.Blocks) != 18 || !r.Err() || strings.TrimSpace(r.Blocks[1]) != "false" {
			t.Errorf("id %q: %d blocks, text %q", id, len(r.Blocks), r.Text())
		}
	}
	if after := e.state(t); after.Vitals[content.Energie] != before.Vitals[content.Energie] || len(after.Inventory) != 0 || after.Pos != before.Pos {
		t.Error("state changed")
	}
	// an action the cell does not offer is refused with its message
	e.h.(*server).content.Actions["boire_de_l_eau"] = content.Action{ID: "boire_de_l_eau", RetroID: 4100, RetroIDSource: "guess", Name: "Boire", Kind: "gather", Energy: 5, Yields: "feuille", Quantity: "normal", Source: "wiki"}
	r := e.act(t, c, "boire_de_l_eau")
	if !r.Err() || !strings.Contains(html.UnescapeString(r.Text()), "Cette action n'est pas possible ici.") {
		t.Errorf("refusal: %q", r.Text())
	}
}

// TestAjaxComaRedirect: an action that ends in a coma answers "true" in block 1, which makes ajax.js reload the page
// (jouer.html, which shows the coma) instead of repainting the blocks.
func TestAjaxComaRedirect(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addHunt, WithRNG(&seqRNG{ints: []int{1, 0, 0, 1}})) // lapin attack 1, life 5; r1: the player misses, the lapin hits 1
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "test", Row: 4, Col: 4}
		s.Vitals[content.Sante] = 1
	})
	// as the retro (2026-11-29T23-45-50-068Z-combat): the fight answers 11, combat.html tells the coma, then the game
	// (« retour au jeu ») goes to coma.html
	rec := e.ajaxGet(t, c, "/jeu/action.html?id="+strconv.Itoa(e.actionID(t, "chasser"))+"&amp;t=1", sameOrigin)
	if r := parseRawr(rec); len(r.Blocks) != 1 || strings.TrimSpace(r.Blocks[0]) != "11" {
		t.Fatalf("answer %q", r.Raw)
	}
	if !e.state(t).InComa {
		t.Fatal("not in a coma")
	}
	var fl *http.Cookie
	for _, k := range rec.Result().Cookies() {
		if k.Name == flashCookieName {
			fl = k
		}
	}
	page := e.do(t, "GET", "/jeu/combat.html", nil, c, fl).Body.String()
	for _, want := range []string{"Votre adversaire a été trop puissant cette fois", "dans un délai de <b>1 heure</b>", "combat_mort_joueur.gif"} {
		if !strings.Contains(page, want) {
			t.Errorf("combat.html lacks %q", want)
		}
	}
	if rec := e.do(t, "GET", "/jeu/jouer.html", nil, c); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/jeu/coma.html" {
		t.Errorf("jouer.html: status %d, Location %q, want 302 /jeu/coma.html", rec.Code, rec.Header().Get("Location"))
	}
	if body := e.get(t, c, "/jeu/coma.html"); !strings.Contains(body, "Vous êtes dans le coma") {
		t.Error("coma.html does not show the coma")
	}
}

func TestRefreshObjectif(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	rec := e.ajaxGet(t, c, "/jeu/refresh_objectif.html?t=1", sameOrigin)
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, "Objectifs restants") || strings.Contains(body, `id="objectifs"`) || strings.Contains(body, "###RAWR###") {
		t.Fatalf("status %d: %s", rec.Code, body)
	}
	// the same fragment as the one inside #objectifs of jouer.html
	page := e.get(t, c, "/jeu/jouer.html")
	i := strings.Index(page, `<div id="objectifs">`)
	if i < 0 || !strings.Contains(plain(page[i:i+len(body)+200]), plain(body)) {
		t.Error("the refresh does not match the block of jouer.html")
	}
	want := readFixture2(t, "refresh_objectif_restants.html")
	if !strings.Contains(want, "<legend>Niveau 0 - Objectifs restants</legend>") || !strings.Contains(body, "<legend>Niveau 0 - Objectifs restants</legend>") {
		t.Error("legend differs from the retro")
	}
}

func readFixture2(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/rawr/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestAjaxDolphinOffTheCrique: a trip id sent from another cell is refused, nothing changes.
func TestAjaxDolphinOffTheCrique(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addCriques, WithRNG(maxRNG{}))
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Inventory[game.FishResource] = 400 })
	before := e.state(t).Pos
	r := e.ajaxID(t, c, "144") // Mokona
	if !r.Err() || !strings.Contains(html.UnescapeString(r.Text()), "Cette action n'est pas possible ici.") {
		t.Errorf("trip off the crique: %q", r.Text())
	}
	if s := e.state(t); s.Pos != before || s.Inventory[game.FishResource] != 400 {
		t.Errorf("state changed: %+v, poissons %d", s.Pos, s.Inventory[game.FishResource])
	}
}

// TestJouerActionLinksAreBound: ajax.js only binds '#deplacement-fleche a' and '#actions-environnement a', so every a#<id>
// of an action on jouer.html must be inside one of them; the camp actions are on campement.html, reached by actionner.html.
func TestJouerActionLinksAreBound(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, func(c *content.Content) {
		c.Actions["se_laver"] = content.Action{ID: "se_laver", RetroID: 4000, RetroIDSource: "guess", Name: "Se laver", Kind: "wash", CampOnly: true, Vital: content.Hygiene, Min: 5, Max: 5}
	})
	c := e.player(t)
	e.setState(t, func(s *game.State) { p := s.Pos; s.Camp = &p })
	body := e.get(t, c, "/jeu/jouer.html")
	cut := func(open, next string) string {
		i := strings.Index(body, open)
		j := i + strings.Index(body[i:], next)
		if i < 0 || j < i {
			t.Fatalf("no %s", open)
		}
		return body[i:j]
	}
	bound := cut(`<div id="deplacement-fleche">`, `<div id="deplacement-texte">`) + cut(`<div id="actions-environnement">`, `<div id="actions-objet">`)
	linkRe := regexp.MustCompile(`<a id="(d?\d+)" href="#">`)
	all := linkRe.FindAllStringSubmatch(body, -1)
	if len(all) < 9 {
		t.Fatalf("%d action links", len(all))
	}
	for _, m := range all {
		if !strings.Contains(bound, m[0]) {
			t.Errorf("%s is not inside #deplacement-fleche or #actions-environnement: ajax.js would not bind it", m[0])
		}
	}
	if strings.Contains(body, `<a id="4000"`) {
		t.Error("a camp action is on jouer.html")
	}
	// every camp action is reachable from campement.html by actionner.html
	camp := e.get(t, c, "/jeu/campement.html")
	if !strings.Contains(camp, `<div id="actions-disponibles">`) || !strings.Contains(camp, `<h2>Actions disponibles</h2>`) {
		t.Fatal("campement.html lacks the action block of the retro")
	}
	link := `<a href="/jeu/actionner.html?id=4000">`
	if !strings.Contains(camp, link) {
		t.Fatalf("campement.html lacks %s", link)
	}
	rec := e.ajaxGet(t, c, "/jeu/actionner.html?id=4000", sameOrigin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/jeu/campement.html" {
		t.Fatalf("actionner: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	// same guard as the AJAX: cross-site, no header, unknown id
	for _, hdr := range []map[string]string{nil, {"Sec-Fetch-Site": "cross-site"}} {
		if rec := e.ajaxGet(t, c, "/jeu/actionner.html?id=4000", hdr); rec.Code != http.StatusForbidden {
			t.Errorf("hdr %v: status %d", hdr, rec.Code)
		}
	}
	before := e.state(t)
	for _, id := range []string{"", "abc", "99999"} {
		rec := e.ajaxGet(t, c, "/jeu/actionner.html?id="+id, sameOrigin)
		f := flashCookie(rec)
		if rec.Code != http.StatusSeeOther || f == nil {
			t.Fatalf("id %q: %d", id, rec.Code)
		}
		if fl, _ := decodeFlash(f.Value); !fl.Error {
			t.Errorf("id %q accepted", id)
		}
	}
	if after := e.state(t); after.Vitals[content.Energie] != before.Vitals[content.Energie] {
		t.Error("state changed by a bad id")
	}
	// the result is shown on campement.html
	rec = e.ajaxGet(t, c, "/jeu/actionner.html?id=4000", sameOrigin)
	if f := flashCookie(rec); f != nil {
		if body := e.do(t, "GET", "/jeu/campement.html", nil, c, f).Body.String(); !strings.Contains(body, `id="information"`) || !strings.Contains(plain(body[strings.Index(body, `id="information"`):]), ".") {
			t.Error("campement.html does not show the result")
		}
	}
}

// TestNapMessage: the retro text of the nap (joueur/pages, actionner.html).
func TestNapMessage(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		p := s.Pos
		s.Camp = &p
		s.Inventory[game.NapItem] = 1
		s.Vitals[content.Energie] = 30
	})
	ct := e.h.(*server).content
	var id string
	for _, a := range ct.Actions {
		if a.Kind == "nap" {
			id = strconv.Itoa(a.RetroID)
		}
	}
	rec := e.ajaxGet(t, c, "/jeu/actionner.html?id="+id, sameOrigin)
	fl, _ := decodeFlash(flashCookie(rec).Value)
	if fl.Error || len(fl.Messages) != 1 || fl.Messages[0] != "Une bonne sieste enfin ! Vous récupérez 100% d'énergie et 20% de santé." {
		t.Errorf("nap: %+v", fl)
	}
}

// TestAjaxRefreshesTrips: the trips are a#ids of #actions-environnement (block 12), so they follow the player: after a
// move onto a crique the answer lists them, and they disappear when the player leaves.
func TestAjaxRefreshesTrips(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addCriques, WithRNG(maxRNG{}))
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "test", Row: 0, Col: 0}
		s.Inventory[game.FishResource] = 400
	})
	r := e.act(t, c, "se_deplacer", "se") // B2 is the crique
	if !strings.Contains(r.Blocks[12], `<a id="144" href="#">`) || !strings.Contains(r.Blocks[12], `alt="Voyager vers Mokona (-300 poissons)"`) {
		t.Errorf("block 12 lacks the trip to Mokona: %q", r.Blocks[12])
	}
	if strings.Contains(r.Blocks[13], "<form") || strings.Contains(r.Blocks[13], "<select") {
		t.Errorf("block 13 still has a choice form: %q", r.Blocks[13])
	}
	r = e.act(t, c, "se_deplacer", "se")
	if strings.Contains(r.Blocks[12], "Voyager vers") {
		t.Error("the trips stay after leaving the crique")
	}
}

// TestPostRefusedFlash: a refused POST of jouer.html (form#seNourrir) shows its error once, then the flash cookie is cleared.
func TestPostRefusedFlash(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	post := e.do(t, "POST", "/jeu/se_nourrir.html", url.Values{"_csrf": {e.csrf(t, c)}, "coquillages": {"999"}, "fruits": {""}, "poissons": {""}, "viandes": {""}}, c)
	f := flashCookie(post)
	if post.Code != http.StatusSeeOther || f == nil {
		t.Fatalf("status %d, flash %v", post.Code, f)
	}
	if !f.HttpOnly || f.SameSite != http.SameSiteLaxMode || f.Path != "/jeu/" {
		t.Errorf("flash cookie attributes: %+v", f)
	}
	rec := e.do(t, "GET", "/jeu/jouer.html", nil, c, f)
	if !strings.Contains(rec.Body.String(), `id="message-erreur"`) {
		t.Error("refusal not shown")
	}
	if strings.Contains(rec.Body.String(), "refused") {
		t.Error("refusal prefix leaked")
	}
	var cleared bool
	for _, k := range rec.Result().Cookies() {
		if k.Name == flashCookieName && k.MaxAge < 0 && k.Path == "/jeu/" {
			cleared = true
		}
	}
	if !cleared {
		t.Error("flash cookie not cleared after display")
	}
	if strings.Contains(e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String(), `id="message-erreur"`) {
		t.Error("flash shown twice")
	}
}

// TestAjaxCrashSiteSearches plays the two searches of the crash site B3 through action.html, as the retro's page does:
// the message is in block 2 and each costs 5 % of energy.
func TestAjaxCrashSiteSearches(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../../data", nil, nil)
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "shaolan", Row: 1, Col: 2} // B3
		s.Vitals[content.Energie] = 100
	})
	for _, tc := range []struct {
		id     string
		text   string
		energy int
	}{{"28", "Vous n'avez rien trouvé", 95}, {"19", "Vous n'avez trouvé aucun survivant", 90}} {
		r := e.ajaxID(t, c, tc.id)
		if r.Err() || !strings.Contains(html.UnescapeString(r.Text()), tc.text) {
			t.Errorf("id %s: %q (error %v)", tc.id, r.Text(), r.Err())
		}
		if got := e.state(t).Vitals[content.Energie]; got != tc.energy {
			t.Errorf("id %s: energy %d, want %d", tc.id, got, tc.energy)
		}
	}
}
