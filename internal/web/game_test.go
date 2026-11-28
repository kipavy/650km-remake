package web

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

var csrfRe = regexp.MustCompile(`name="_csrf" value="([0-9a-f]{64})"`)

// player registers, logs in and opens the game page once (which creates the state).
func (e *testEnv) player(t *testing.T) *http.Cookie {
	t.Helper()
	e.register(t, "Robinson", "vendredi")
	c := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	if c == nil {
		t.Fatal("no session cookie")
	}
	if rec := e.do(t, "GET", "/jeu/jouer.html", nil, c); rec.Code != http.StatusOK {
		t.Fatalf("first visit: status %d", rec.Code)
	}
	e.setState(t, func(s *game.State) { s.Inventory = map[string]int{} }) // tests start without the starting gifts
	return c
}

func (e *testEnv) csrf(t *testing.T, c *http.Cookie) string {
	t.Helper()
	m := csrfRe.FindStringSubmatch(e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String())
	if m == nil {
		t.Fatal("no _csrf field on jouer.html")
	}
	return m[1]
}

func flashCookie(rec interface{ Result() *http.Response }) *http.Cookie {
	for _, k := range rec.Result().Cookies() {
		if k.Name == flashCookieName && k.Value != "" {
			return k
		}
	}
	return nil
}

func (e *testEnv) state(t *testing.T) *game.State {
	t.Helper()
	uid, err := e.st.Authenticate("Robinson", "vendredi")
	if err != nil {
		t.Fatal(err)
	}
	s, err := e.st.GetPlayer(uid)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// post sends the small POST form of an action with a choice (dolphin island, trap) and returns the flash cookie.
func (e *testEnv) post(t *testing.T, c *http.Cookie, form url.Values) *http.Cookie {
	t.Helper()
	rec := e.do(t, "POST", "/jeu/action_choix.html", form, c)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/jeu/jouer.html" {
		t.Fatalf("action: status %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
	f := flashCookie(rec)
	if f == nil {
		t.Fatal("action set no flash cookie")
	}
	if !f.HttpOnly || f.SameSite != http.SameSiteLaxMode || f.Path != "/jeu/" {
		t.Errorf("flash cookie attributes: %+v", f)
	}
	return f
}

func TestFirstVisitCreatesPlayer(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	c := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	rec := e.do(t, "GET", "/jeu/jouer.html", nil, c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `id="nouveau"`) {
		t.Error("first visit does not show the welcome page")
	}
	s := e.state(t)
	// B2 is the first camp-allowed plage cell of the test island in reading order.
	want := game.Pos{Island: "test", Row: 1, Col: 1}
	if s.Pos != want || s.Start != want {
		t.Errorf("Pos %+v, Start %+v, want %+v", s.Pos, s.Start, want)
	}
	if s.Vitals[content.Energie] != 100 {
		t.Errorf("energy %d", s.Vitals[content.Energie])
	}
	rec = e.do(t, "GET", "/jeu/jouer.html", nil, c)
	if strings.Contains(rec.Body.String(), `id="nouveau"`) || !strings.Contains(rec.Body.String(), `id="jouer-top"`) {
		t.Error("second visit does not show the game page")
	}
}

func TestJouerShowsVitalsAndActions(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	rec := e.do(t, "GET", "/jeu/jouer.html", nil, c)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type %q", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Energie", `id="survivant-faim"`, `id="survivant-soif"`, `id="survivant-hygiene"`, `id="survivant-sante"`,
		"Ventre plein", "Bien hydraté", "Sent la rose", "En pleine forme",
		`<a id="3" href="#">`, "Ramasser des feuilles",
		`<br/>(B-2)`, "Plage", "Robinson", `sur <span id="info-joueur-nom-ile">Île de test</span> depuis 0 jour(s)`,
		`src="/wiki-img/Plage.png"`, `id="inventaire-attaque"><p>10<`, `id="inventaire-defense"><p>10<`,
		"Se nourrir", `action="/jeu/se_nourrir.html"`,
		`id="main-menu-div"`, `id="menu-jeu"`, "/j_acegi_logout",
		`id="icone-inventaire-bottes"`, `id="icone-inventaire-arme"`, `barre_etat_verte_02.gif" height="14" width="240.0"`,
		`id="objectifs"`, "Niveau 0 - Objectifs restants", `src="/wiki-img/feuille.png"`, `affiche('','feuille')`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("jouer lacks %q", want)
		}
	}
	for _, id := range []string{"d36", "d37", "d38", "d39", "d40", "d41", "d42", "d43"} { // the 8 arrows of ajax.js
		if !strings.Contains(body, `<a id="`+id+`" href="#">`) {
			t.Errorf("missing arrow %s", id)
		}
	}
	if strings.Contains(body, "ZgotmplZ") {
		t.Error("template produced ZgotmplZ")
	}
}

func TestVitalLabels(t *testing.T) {
	cases := []struct {
		v     content.Vital
		n     int
		label string
		level string
	}{
		{content.Faim, 100, "Ventre plein", "vert"},
		{content.Faim, 76, "Ventre plein", "vert"},
		{content.Faim, 75, "Petit creux", "jaune"},
		{content.Faim, 50, "Fringale", "orange"},
		{content.Faim, 25, "Affamé", "rouge"},
		{content.Soif, 60, "Légère soif", "jaune"},
		{content.Soif, 26, "Gorge sèche", "orange"},
		{content.Soif, 0, "Mort de soif", "rouge"},
		{content.Hygiene, 51, "Pue un peu", "jaune"},
		{content.Hygiene, 40, "Attire les mouches", "orange"},
		{content.Hygiene, 3, "Nauséabond", "rouge"},
		{content.Sante, 80, "En pleine forme", "vert"},
		{content.Sante, 70, "Légèrement blessé", "jaune"},
		{content.Sante, 30, "Amoché", "orange"},
		{content.Sante, 10, "Mal en point", "rouge"},
	}
	for _, c := range cases {
		label, level := vitalLevel(c.v, c.n)
		if label != c.label || level != c.level {
			t.Errorf("%s %d: %q/%q, want %q/%q", c.v, c.n, label, level, c.label, c.level)
		}
	}
}

func TestActionMoveRedirects(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	r := e.act(t, c, "se_deplacer", "se")
	if s := e.state(t); s.Pos.Row != 2 || s.Pos.Col != 2 || s.Vitals[content.Energie] != 98 {
		t.Errorf("after move: Pos %+v, energy %d", s.Pos, s.Vitals[content.Energie])
	}
	if !strings.Contains(r.Blocks[10], `<br/>(C-3)`) || !strings.Contains(e.get(t, c, "/jeu/jouer.html"), `<br/>(C-3)`) {
		t.Error("new coordinate C3 not shown")
	}
	if !strings.Contains(r.Blocks[2], `<div id="resultat-texte">Vous vous déplacez : Plage.</div>`) {
		t.Error("move message not shown")
	}
}

// maxRNG draws the top of every Intn range and never triggers a probability (disease, book, encounter).
type maxRNG struct{}

func (maxRNG) Intn(n int) int   { return n - 1 }
func (maxRNG) Float64() float64 { return 0.999 }

func TestActionGather(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithRNG(maxRNG{}))
	c := e.player(t)
	r := e.act(t, c, "ramasser_des_feuilles")
	s := e.state(t)
	if s.Vitals[content.Energie] != 95 || s.Inventory["feuille"] != 10 {
		t.Errorf("energy %d, inventory %v", s.Vitals[content.Energie], s.Inventory)
	}
	if r.Text() != "Vous récupérez 10 unités de feuille" || !strings.Contains(r.Blocks[3], `id="energie">95 %</p>`) {
		t.Errorf("gather answer %q, energy block %q", r.Text(), r.Blocks[3])
	}
}

func TestActionRefusedFlash(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	before := e.state(t)
	for _, id := range []string{"", "abc", "99999", "3.5", "3x"} {
		r := e.ajaxID(t, c, id)
		if !r.Err() || len(r.Blocks) != 18 {
			t.Errorf("id %q: no error in the result block (%d blocks)", id, len(r.Blocks))
		}
		if after := e.state(t); after.Vitals[content.Energie] != before.Vitals[content.Energie] || len(after.Inventory) != 0 {
			t.Errorf("id %q: state changed", id)
		}
	}
	// the eat form refuses a bad quantity without touching the state
	f := e.postTo(t, c, "/jeu/se_nourrir.html", "/jeu/jouer.html", url.Values{"fruits": {"abc"}, "coquillages": {""}, "poissons": {""}, "viandes": {""}})
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Error("eat with a bad quantity accepted")
	}

	e.h.(*server).content.Actions["boire_de_l_eau"] = content.Action{ID: "boire_de_l_eau", RetroID: 4100, RetroIDSource: "guess", Name: "Boire", Kind: "gather", Energy: 5, Yields: "feuille", Quantity: "normal", Source: "wiki"}
	r := e.act(t, c, "boire_de_l_eau")
	msg := html.EscapeString("Cette action n'est pas possible ici.")
	if !r.Err() || !strings.Contains(r.Blocks[2], msg) {
		t.Error("refusal message not shown")
	}
	if strings.Contains(r.Raw, "refused") {
		t.Error("refusal prefix leaked")
	}
	if after := e.state(t); after.Vitals[content.Energie] != before.Vitals[content.Energie] {
		t.Error("state changed by a refusal")
	}
}

func TestActionCSRF(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	tok := e.csrf(t, c)
	expectExpired(t, e.do(t, "POST", "/jeu/action_choix.html", url.Values{"action": {"ramasser_des_feuilles"}}, c), "/jeu/jouer.html")
	if tok[:2] != "00" {
		expectExpired(t, e.do(t, "POST", "/jeu/action_choix.html", url.Values{"_csrf": {"00" + tok[2:]}, "action": {"ramasser_des_feuilles"}}, c), "/jeu/jouer.html")
	}
	expectExpired(t, e.do(t, "POST", "/jeu/action_choix.html?_csrf="+tok, url.Values{"action": {"ramasser_des_feuilles"}}, c), "/jeu/jouer.html")
	if s := e.state(t); s.Vitals[content.Energie] != 100 {
		t.Errorf("energy %d after forged posts", s.Vitals[content.Energie])
	}
	if rec := e.do(t, "POST", "/jeu/action_choix.html", url.Values{"_csrf": {tok}}); rec.Code != http.StatusFound {
		t.Errorf("no session: status %d", rec.Code)
	}
}

func TestEatForm(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	uid, _ := e.st.Authenticate("Robinson", "vendredi")
	if err := e.st.WithPlayer(uid, func(s *game.State) error {
		s.Inventory["fruits_et_legumes"] = 3
		s.Vitals[content.Faim] = 50
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	body := e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String()
	if !regexp.MustCompile(`(?s)id="icone-fruit".*?3\s*<br />\s*<input name="fruits"`).MatchString(body) {
		t.Fatal("eat form lacks the consumable stock")
	}
	f := e.postTo(t, c, "/jeu/se_nourrir.html", "/jeu/jouer.html", url.Values{"coquillages": {""}, "fruits": {"2"}, "poissons": {""}, "viandes": {""}})
	s := e.state(t)
	if s.Inventory["fruits_et_legumes"] != 1 || s.Vitals[content.Faim] != 52 {
		t.Errorf("inventory %v, faim %d", s.Inventory, s.Vitals[content.Faim])
	}
	if !strings.Contains(e.do(t, "GET", "/jeu/jouer.html", nil, c, f).Body.String(), "Vos caractéristiques ont été modifiées :") {
		t.Error("eat message not shown")
	}
}

func TestConcurrentActions(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	id := strconv.Itoa(e.h.(*server).content.Actions["ramasser_des_feuilles"].RetroID)
	const n = 20
	var wg sync.WaitGroup
	results := make(chan ajaxResp, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := e.ajaxGet(t, c, "/jeu/action.html?id="+id, sameOrigin)
			if rec.Code != http.StatusOK {
				t.Errorf("status %d", rec.Code)
			}
			results <- parseRawr(rec)
		}()
	}
	wg.Wait()
	close(results)
	accepted := 0
	for r := range results {
		if len(r.Blocks) == 18 && !r.Err() {
			accepted++
		}
	}
	if accepted != n {
		t.Errorf("%d accepted, want %d", accepted, n)
	}
	s := e.state(t)
	if s.Vitals[content.Energie] != 0 {
		t.Errorf("energy %d, want 0", s.Vitals[content.Energie])
	}
	if s.Inventory["feuille"] < 2*n {
		t.Errorf("feuille %d, want >= %d", s.Inventory["feuille"], 2*n)
	}
	if r := e.act(t, c, "ramasser_des_feuilles"); !r.Err() {
		t.Errorf("21st gather not refused: %q", r.Text())
	}
}
func TestJouerMiniMap(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/jouer.html")
	// 81 div.element, the discovered cells carrying <Île>-<Case>; #position-actuelle follows the current cell (B2, index 10)
	i := strings.Index(body, `<div id="carte">`)
	j := i + strings.Index(body[i:], `</a>`)
	minimap := body[i:j]
	if n := strings.Count(minimap, `<div class="element`); n != 81 {
		t.Errorf("%d div.element, want 81", n)
	}
	if want := `<div class="element Îledetest-B2"></div><div id="position-actuelle"><img src="/media/7/images/ici.gif"`; !strings.Contains(minimap, want) {
		t.Errorf("mini-map lacks the current cell followed by #position-actuelle:\n%s", minimap[:600])
	}
	if n := strings.Count(minimap, `Îledetest-`); n != 1 {
		t.Errorf("%d discovered cells, want 1 (start cell only)", n)
	}
	if !strings.Contains(body, `onclick="oc();`) {
		t.Error("the mini-map does not open the popup")
	}
	if strings.Contains(minimap, `id="image-campement"`) {
		t.Error("camp marker without a camp")
	}
	uid, _ := e.st.Authenticate("Robinson", "vendredi")
	if err := e.st.WithPlayer(uid, func(s *game.State) error {
		s.Camp = &game.Pos{Island: "test", Row: 8, Col: 8}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	body = e.get(t, c, "/jeu/jouer.html")
	i = strings.Index(body, `<div id="carte">`)
	minimap = body[i : i+strings.Index(body[i:], `</a>`)]
	cells := strings.Split(minimap, `<div class="element`)
	if len(cells) != 82 || !strings.Contains(cells[81], `id="image-campement"`) {
		t.Error("camp marker missing or not after the last cell (I9)")
	}
}

func TestCarteShowsDiscoveredCells(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/carte.html")
	if !strings.Contains(body, `id="grande-carte"`) || !strings.Contains(body, `id="zecarte"`) {
		t.Fatal("no big map")
	}
	body = body[strings.Index(body, `id="grande-carte"`):]
	if n := strings.Count(body, `class="element"`); n != 81 {
		t.Errorf("%d cells, want 81", n)
	}
	if n := strings.Count(body, `src="/wiki-img/Plage.png"`); n != 1 {
		t.Errorf("%d discovered plage tiles, want 1 (start cell only)", n)
	}
	if strings.Contains(body, `src="/wiki-img/Lagon.png"`) {
		t.Error("undiscovered lagoon shown")
	}
	if n := strings.Count(body, `id="position-actuelle"`); n != 1 {
		t.Errorf("%d position markers", n)
	}
	if strings.Contains(body, `id="image-campement"`) {
		t.Error("camp marker without a camp")
	}
	e.act(t, c, "se_deplacer", "se")
	if !game.IsVisited(e.state(t), game.Pos{Island: "test", Row: 2, Col: 2}) {
		t.Error("moving did not mark C3 visited")
	}
	body = e.get(t, c, "/jeu/carte.html")
	if n := strings.Count(body, `src="/wiki-img/Plage.png"`); n != 2 {
		t.Errorf("%d discovered plage tiles after a move, want 2", n)
	}
	if strings.Contains(body, "ZgotmplZ") {
		t.Error("template produced ZgotmplZ")
	}
}

func TestEquippedItemReplacesSilhouette(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	uid, _ := e.st.Authenticate("Robinson", "vendredi")
	if err := e.st.WithPlayer(uid, func(s *game.State) error {
		s.Equipped["pieds"] = "ficelle"
		s.Inventory["ficelle"] = max(s.Inventory["ficelle"], 1) // unowned items leave their slot
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	body := e.get(t, c, "/jeu/jouer.html")
	if strings.Contains(body, `id="icone-inventaire-bottes"`) || !strings.Contains(body, `<div id="inventaire-bottes"><img src="/wiki-img/ficelle.png" alt="Ficelle"`) {
		t.Error("equipped item does not replace the feet icon")
	}
	if !strings.Contains(body, `id="icone-inventaire-arme"`) {
		t.Error("empty weapon slot lost its icon")
	}
}

func TestComaMessageInResultAreaAndLogShownOnce(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.InComa = true
		s.ComaUntil = e.clock.Add(3 * time.Hour)
		s.Log = []string{"Vous sombrez dans le coma."}
	})
	body := e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String()
	i := strings.Index(body, `<div id="maladie">`)
	j := strings.Index(body, `<div id="resultat">`)
	if i < 0 || j < i || !strings.Contains(body[i:j], "Vous êtes dans le coma jusqu'au") {
		t.Fatalf("coma message not in #maladie")
	}
	if !strings.Contains(body[j:], "Vous sombrez dans le coma.") {
		t.Error("log line not in #resultat")
	}
	again := e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String()
	if strings.Contains(again, "Vous sombrez dans le coma.") {
		t.Error("log line shown twice")
	}
	if got := e.state(t); got.LogSeen != len(got.Log) {
		t.Errorf("LogSeen %d, Log %v", got.LogSeen, got.Log)
	}
}

func TestLoadRepairsPosition(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Pos = game.Pos{Island: "disparue", Row: 3, Col: 3} })
	body := e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String()
	if !strings.Contains(body, "Vous vous réveillez ailleurs") {
		t.Error("repair not announced")
	}
	if p := e.state(t).Pos; p.Island == "disparue" {
		t.Errorf("pos %+v", p)
	}
}

func TestDiseaseShownInMaladieArea(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	until := time.Date(2026, 11, 22, 7, 10, 0, 0, time.UTC) // 08h10 in Paris
	e.setState(t, func(s *game.State) {
		s.Disease = &game.ActiveDisease{ID: "diarrhee", Until: until}
		s.LastHour = e.clock.UTC().Truncate(time.Hour)
	})
	body := e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String()
	i := strings.Index(body, `<div id="maladie">`)
	if i < 0 {
		t.Fatal("no #maladie area")
	}
	want := "Vous êtes malade : Diarrhée (−0,5 % Santé, −5 % Soif par heure) jusqu'au 22/11 à 08h10."
	if !strings.Contains(body[i:], want) {
		t.Errorf("disease text missing: %s", body[i:min(len(body), i+400)])
	}
	e.setState(t, func(s *game.State) { s.Disease = nil })
	if body := e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String(); strings.Contains(body, "Vous êtes malade") {
		t.Error("disease shown while healthy")
	}
}

func TestPostRepairsBeforeMutation(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Pos = game.Pos{Island: "disparue", Row: 3, Col: 3} })
	e.act(t, c, "se_deplacer", "se")
	if p := e.state(t).Pos; p.Island == "disparue" || p.Row != 2 || p.Col != 2 {
		t.Errorf("pos %+v, want the start then one move south-east", p)
	}
}
