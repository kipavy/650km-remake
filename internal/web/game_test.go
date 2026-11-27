package web

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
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

// post sends an action and returns the redirect target and the flash cookie.
func (e *testEnv) post(t *testing.T, c *http.Cookie, form url.Values) *http.Cookie {
	t.Helper()
	rec := e.do(t, "POST", "/jeu/action.html", form, c)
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
		"Énergie", "Faim", "Soif", "Hygiène", "Santé",
		"Ventre plein", "Bien hydraté", "Sent la rose", "En pleine forme",
		`value="ramasser_des_feuilles"`, "Ramasser des feuilles",
		`class="coord">B-2<`, "Plage", "Île de test", "Robinson", "sur Île de test depuis 0 jour(s)",
		`src="/wiki-img/Plage.png"`, `src="/wiki-img/Sant%C3%A9.gif"`, `id="equipement-attaque"><p>10<`, `id="equipement-defense"><p>10<`,
		"Se nourrir", `action="/jeu/action.html"`,
		`id="main-menu-div"`, `id="menu-jeu"`, "/j_acegi_logout",
		`src="/wiki-img/Pieds_grand.gif"`, `src="/wiki-img/Arme_grand.gif"`, `href="/jeu/jouer.html">Actualiser<`,
		`background:#8cec7b`, `background:#b6e67c`,
		`id="objectifs"`, "Niveau 1 - Objectifs restants", `src="/wiki-img/feuille.png"`, "Feuille : 0 / 5",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("jouer lacks %q", want)
		}
	}
	if n := strings.Count(body, `name="dir" value="`); n != 8 {
		t.Errorf("%d direction buttons, want 8", n)
	}
	for _, d := range []string{"n", "ne", "e", "se", "s", "so", "o", "no"} {
		if !strings.Contains(body, `name="dir" value="`+d+`"`) {
			t.Errorf("missing direction %q", d)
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
	f := e.post(t, c, url.Values{"_csrf": {e.csrf(t, c)}, "action": {"se_deplacer"}, "dir": {"se"}})
	if s := e.state(t); s.Pos.Row != 2 || s.Pos.Col != 2 || s.Vitals[content.Energie] != 98 {
		t.Errorf("after move: Pos %+v, energy %d", s.Pos, s.Vitals[content.Energie])
	}
	body := e.do(t, "GET", "/jeu/jouer.html", nil, c, f).Body.String()
	if !strings.Contains(body, `class="coord">C-3<`) {
		t.Error("new coordinate C3 not shown")
	}
	if !strings.Contains(body, "Vous vous déplacez : Plage.") || !strings.Contains(body, `id="message-information"`) {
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
	f := e.post(t, c, url.Values{"_csrf": {e.csrf(t, c)}, "action": {"ramasser_des_feuilles"}})
	s := e.state(t)
	if s.Vitals[content.Energie] != 95 || s.Inventory["feuille"] != 10 {
		t.Errorf("energy %d, inventory %v", s.Vitals[content.Energie], s.Inventory)
	}
	body := e.do(t, "GET", "/jeu/jouer.html", nil, c, f).Body.String()
	if !strings.Contains(body, "Vous trouvez") {
		t.Error("gather message not shown")
	}
}

func TestActionRefusedFlash(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	tok := e.csrf(t, c)
	before := e.state(t)
	for _, form := range []url.Values{
		{"_csrf": {tok}, "action": {"boire_de_l_eau"}},
		{"_csrf": {tok}, "action": {"ramasser_des_feuilles"}, "energie": {"100"}},
		{"_csrf": {tok}, "action": {"ramasser_des_feuilles", "se_deplacer"}},
		{"_csrf": {tok}, "action": {"manger"}, "eat[fruits_et_legumes]": {"abc"}},
	} {
		f := e.post(t, c, form)
		body := e.do(t, "GET", "/jeu/jouer.html", nil, c, f)
		if !strings.Contains(body.Body.String(), `id="message-erreur"`) {
			t.Errorf("%v: no error flash", form)
		}
		if after := e.state(t); after.Vitals[content.Energie] != before.Vitals[content.Energie] || len(after.Inventory) != 0 {
			t.Errorf("%v: state changed", form)
		}
	}

	f := e.post(t, c, url.Values{"_csrf": {tok}, "action": {"boire_de_l_eau"}})
	rec := e.do(t, "GET", "/jeu/jouer.html", nil, c, f)
	msg := html.EscapeString("Cette action n'est pas possible ici.")
	if !strings.Contains(rec.Body.String(), msg) {
		t.Error("refusal message not shown")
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
	if strings.Contains(e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String(), msg) {
		t.Error("flash shown twice")
	}
}

func TestActionCSRF(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	tok := e.csrf(t, c)
	expectExpired(t, e.do(t, "POST", "/jeu/action.html", url.Values{"action": {"ramasser_des_feuilles"}}, c), "/jeu/jouer.html")
	if tok[:2] != "00" {
		expectExpired(t, e.do(t, "POST", "/jeu/action.html", url.Values{"_csrf": {"00" + tok[2:]}, "action": {"ramasser_des_feuilles"}}, c), "/jeu/jouer.html")
	}
	expectExpired(t, e.do(t, "POST", "/jeu/action.html?_csrf="+tok, url.Values{"action": {"ramasser_des_feuilles"}}, c), "/jeu/jouer.html")
	if s := e.state(t); s.Vitals[content.Energie] != 100 {
		t.Errorf("energy %d after forged posts", s.Vitals[content.Energie])
	}
	if rec := e.do(t, "POST", "/jeu/action.html", url.Values{"_csrf": {tok}}); rec.Code != http.StatusFound {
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
	if !strings.Contains(body, `name="eat[fruits_et_legumes]"`) {
		t.Fatal("eat form lacks the consumable")
	}
	f := e.post(t, c, url.Values{"_csrf": {e.csrf(t, c)}, "action": {"manger"}, "eat[fruits_et_legumes]": {"2"}})
	s := e.state(t)
	if s.Inventory["fruits_et_legumes"] != 1 || s.Vitals[content.Faim] != 52 {
		t.Errorf("inventory %v, faim %d", s.Inventory, s.Vitals[content.Faim])
	}
	if !strings.Contains(e.do(t, "GET", "/jeu/jouer.html", nil, c, f).Body.String(), "Vous mangez 2 x Fruits et légumes.") {
		t.Error("eat message not shown")
	}
}

func TestConcurrentActions(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	tok := e.csrf(t, c)
	const n = 20
	var wg sync.WaitGroup
	results := make(chan *http.Cookie, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := e.do(t, "POST", "/jeu/action.html", url.Values{"_csrf": {tok}, "action": {"ramasser_des_feuilles"}}, c)
			if rec.Code != http.StatusSeeOther {
				t.Errorf("status %d", rec.Code)
			}
			results <- flashCookie(rec)
		}()
	}
	wg.Wait()
	close(results)
	accepted := 0
	for f := range results {
		if f == nil {
			t.Error("missing flash")
			continue
		}
		fl, ok := decodeFlash(f.Value)
		if ok && !fl.Error {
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
	f := e.post(t, c, url.Values{"_csrf": {tok}, "action": {"ramasser_des_feuilles"}})
	if fl, ok := decodeFlash(f.Value); !ok || !fl.Error {
		t.Errorf("21st gather not refused: %+v", fl)
	}
}

func TestJouerMiniMap(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/jouer.html")
	for _, want := range []string{
		`<a href="/jeu/carte.html"`, `id="carte"`, `src="/wiki-img/Carte_shaolan.jpg"`,
		// The 500x525 map is scaled by 90/(9*53.33) and shifted by its (20, 20) grid origin.
		`style="width:93.8px;height:98.4px;left:-3.8px;top:-3.8px"`,
		// markers are placed over the grid only: B2 is the centre of row 1, column 1.
		`class="marqueur-position" style="left:16.67%;top:16.67%"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("jouer lacks %q", want)
		}
	}
	if strings.Contains(body, `class="marqueur-campement"`) {
		t.Error("camp marker without a camp")
	}
	uid, _ := e.st.Authenticate("Robinson", "vendredi")
	if err := e.st.WithPlayer(uid, func(s *game.State) error {
		s.Camp = &game.Pos{Island: "test", Row: 8, Col: 8}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if body := e.get(t, c, "/jeu/jouer.html"); !strings.Contains(body, `class="marqueur-campement" style="left:94.44%;top:94.44%"`) {
		t.Error("camp marker missing or misplaced")
	}
}

func TestCarteShowsDiscoveredCells(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/carte.html")
	if !strings.Contains(body, `id="grande-carte"`) || !strings.Contains(body, `id="zecarte"`) {
		t.Fatal("no big map")
	}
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
	e.post(t, c, url.Values{"_csrf": {e.csrf(t, c)}, "action": {"se_deplacer"}, "dir": {"se"}})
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
	if strings.Contains(body, "Pieds_grand.gif") || !strings.Contains(body, `src="/wiki-img/ficelle.png" alt="Ficelle"`) {
		t.Error("equipped item does not replace the feet silhouette")
	}
	if !strings.Contains(body, "Arme_grand.gif") {
		t.Error("empty weapon slot lost its silhouette")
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
	i := strings.Index(body, `<div id="resultat">`)
	if i < 0 || !strings.Contains(body[i:], "Vous êtes dans le coma jusqu'au") || !strings.Contains(body[i:], "Vous sombrez dans le coma.") {
		t.Fatalf("coma message or log line not in #resultat")
	}
	if strings.Contains(body[:i], "jusqu'au") {
		t.Error("coma message still outside #resultat")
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
	i := strings.Index(body, `<div id="maladie"`)
	if i < 0 {
		t.Fatal("no #maladie area")
	}
	want := "Vous êtes malade : Diarrhée (−0,5 % Santé, −5 % Soif par heure) jusqu'au 22/11 à 08h10."
	if !strings.Contains(body[i:], want) {
		t.Errorf("disease text missing: %s", body[i:min(len(body), i+400)])
	}
	e.setState(t, func(s *game.State) { s.Disease = nil })
	if body := e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String(); strings.Contains(body, `id="maladie"`) {
		t.Error("#maladie shown while healthy")
	}
}

func TestPostRepairsBeforeMutation(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	tok := e.csrf(t, c) // the GET repairs, so break the state after it
	e.setState(t, func(s *game.State) { s.Pos = game.Pos{Island: "disparue", Row: 3, Col: 3} })
	e.post(t, c, url.Values{"_csrf": {tok}, "action": {"se_deplacer"}, "dir": {"se"}})
	if p := e.state(t).Pos; p.Island == "disparue" || p.Row != 2 || p.Col != 2 {
		t.Errorf("pos %+v, want the start then one move south-east", p)
	}
}
