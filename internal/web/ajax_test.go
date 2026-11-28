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
	rec := e.ajaxGet(t, c, "/jeu/action.html?id="+id+"&amp;t=1795867314275", map[string]string{"Sec-Fetch-Site": "same-origin"})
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

// TestAjaxActionBlocks compares our answers with the raw answers of the retro: same number of blocks, same first block,
// same shape of the result text, and in each block the ids of the fixture (the markup that ajax.js and the CSS rely on).
func TestAjaxActionBlocks(t *testing.T) {
	cases := []struct {
		fixture string
		act     func(e *testEnv, c *http.Cookie) ajaxResp
		text    *regexp.Regexp
		guess   bool
	}{
		{"ramassage_pluriel.txt", func(e *testEnv, c *http.Cookie) ajaxResp { return e.act(t, c, "ramasser_des_feuilles") },
			regexp.MustCompile(`^Vous récupérez \d+ unités de feuille$`), false},
		{"ramassage_singulier.txt", func(e *testEnv, c *http.Cookie) ajaxResp { return e.act(t, c, "ramasser_des_feuilles") },
			regexp.MustCompile(`^Vous récupérez 1 feuille$`), false},
		{"deplacement.guess.txt", func(e *testEnv, c *http.Cookie) ajaxResp { return e.act(t, c, "se_deplacer", "se") },
			regexp.MustCompile(`^Vous vous déplacez`), true},
	}
	for _, tc := range cases {
		t.Run(tc.fixture, func(t *testing.T) {
			var rng game.RNG = maxRNG{}
			if strings.Contains(tc.fixture, "singulier") {
				rng = minRNG{}
			}
			e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithRNG(rng))
			c := e.player(t)
			want := readFixture(t, tc.fixture)
			got := tc.act(e, c)
			if len(want) != 18 {
				t.Fatalf("fixture has %d blocks", len(want))
			}
			if len(got.Blocks) != len(want) {
				t.Fatalf("%d blocks, the retro sends %d", len(got.Blocks), len(want))
			}
			if strings.TrimSpace(got.Blocks[0]) != strings.TrimSpace(want[0]) || strings.TrimSpace(got.Blocks[1]) != "false" {
				t.Errorf("blocks 0 and 1: %q %q, want %q %q", got.Blocks[0], got.Blocks[1], want[0], want[1])
			}
			if !tc.text.MatchString(got.Text()) {
				t.Errorf("result text %q does not match %s", got.Text(), tc.text)
			}
			if !tc.guess {
				// the text of the fixture itself has the same shape
				if !tc.text.MatchString(plain(want[2])) && !strings.Contains(tc.fixture, "pluriel") {
					t.Errorf("fixture text %q", plain(want[2]))
				}
			}
			// ids the retro has in each block (the remake adds none to the blocks it replaces, bar its own error and journal ids)
			ours := map[string]bool{"message": true, "message-erreur": true}
			for i := 2; i < len(want); i++ {
				if i == 2 && tc.guess {
					continue
				}
				have := blockIDs(got.Blocks[i])
				for id := range blockIDs(want[i]) {
					if _, err := strconv.Atoi(id); err == nil || id == "image-campement" || id == "banniereobj" || id == "resultat-image" || id == "resultat-quantite" && strings.Contains(tc.fixture, "deplacement") {
						continue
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
	// same-origin passes; so does a request without the header (old browsers, curl, these tests)
	for _, hdr := range []map[string]string{{"Sec-Fetch-Site": "same-origin"}, nil} {
		if rec := e.ajaxGet(t, c, "/jeu/action.html?id="+id, hdr); rec.Code != http.StatusOK {
			t.Errorf("hdr %v: status %d", hdr, rec.Code)
		}
	}
	if s := e.state(t); s.Inventory["feuille"] == 0 {
		t.Error("allowed requests did not act")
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
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addHunt, WithRNG(&seqRNG{ints: []int{1, 0, 20, 0, 20, 0}}))
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "test", Row: 4, Col: 4}
		s.Vitals[content.Sante] = 1
	})
	r := e.act(t, c, "chasser")
	if len(r.Blocks) != 2 || strings.TrimSpace(r.Blocks[0]) != "1" || !strings.Contains(r.Blocks[1], "true") {
		t.Fatalf("answer %q", r.Raw)
	}
	if !e.state(t).InComa {
		t.Fatal("not in a coma")
	}
	if body := e.get(t, c, "/jeu/jouer.html"); !strings.Contains(body, "dans le coma") {
		t.Error("jouer.html does not show the coma")
	}
}

func TestRefreshObjectif(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	rec := e.ajaxGet(t, c, "/jeu/refresh_objectif.html?t=1", map[string]string{"Sec-Fetch-Site": "same-origin"})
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

// TestChoixPost: the dolphin and the trap need a choice, so they have a small POST form instead of an a#id.
func TestAjaxRefusesChoiceActions(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	r := e.ajaxID(t, c, strconv.Itoa(content.BuiltinRetroIDMin))
	if !r.Err() || !strings.Contains(r.Text(), "Choisissez") {
		t.Errorf("dolphin by id: %q", r.Text())
	}
}
