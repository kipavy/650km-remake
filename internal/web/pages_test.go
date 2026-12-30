package web

import (
	"html"
	"net/http"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"km650/internal/content"
	"km650/internal/game"
)

func (e *testEnv) setState(t *testing.T, fn func(s *game.State)) {
	t.Helper()
	uid, err := e.st.Authenticate("Robinson", "vendredi")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.st.WithPlayer(uid, func(s *game.State) error { fn(s); return nil }); err != nil {
		t.Fatal(err)
	}
}

func (e *testEnv) get(t *testing.T, c *http.Cookie, page string, extra ...*http.Cookie) string {
	t.Helper()
	rec := e.do(t, "GET", page, nil, append([]*http.Cookie{c}, extra...)...)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d", page, rec.Code)
	}
	b := rec.Body.String()
	if strings.Contains(b, "ZgotmplZ") {
		t.Errorf("%s: ZgotmplZ", page)
	}
	return b
}

// postTo posts a form and returns the flash cookie; the redirect must go to want.
func (e *testEnv) postTo(t *testing.T, c *http.Cookie, path, want string, form url.Values) *http.Cookie {
	t.Helper()
	form.Set("_csrf", e.csrf(t, c))
	rec := e.do(t, "POST", path, form, c)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != want {
		t.Fatalf("POST %s: status %d, Location %q", path, rec.Code, rec.Header().Get("Location"))
	}
	f := flashCookie(rec)
	if f == nil {
		t.Fatalf("POST %s: no flash", path)
	}
	return f
}

// craftForm is the form of fabriquer_objet.html for the recipe of item (fabricable = its retro id, 5001 for ficelle in mini).
func craftForm(fabricable, quantite string) url.Values {
	return url.Values{"fabricable": {fabricable}, "quantite": {quantite}}
}

const ficelleSection = "/jeu/fabrication.html?id=12" // ficelle is a bidouille: Bidouilles (12)

func TestCraftPage(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, ficelleSection)
	if strings.Contains(body, "ficelle") {
		t.Error("recipe visible without its book")
	}
	e.setState(t, func(s *game.State) { s.Inventory["manuel_de_survie_1"] = 1; s.Inventory["feuille"] = 3 })
	if body := e.get(t, c, "/jeu/fabrication.html"); strings.Contains(body, "fabrication-element") || !strings.Contains(body, `id="menu-fabrication"`) {
		t.Error("without ?id= the retro shows the sub-menu alone")
	}
	body = e.get(t, c, ficelleSection)
	for _, want := range []string{
		`class="fabrication-element-gauche"`, `class="nbr_fabrication"`, `class="nbr_ingredients"`, `class="element-unite"`, `class="presentation-element"`,
		`action="/jeu/fabriquer_objet.html"`, `name="quantite"`, `name="fabricable" value="5001"`, `value="fabriquer"`,
		`onClick="return confirmation();"`, "unité(s)", "0 en stock", `/wiki-img/ficelle.png`, "<h2>Fabriquer des bidouilles d&#39;outillage</h2>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("fabrication lacks %q", want)
		}
	}
	e.setState(t, func(s *game.State) { s.Inventory["feuille"] = 10 })
	if strings.Contains(e.get(t, c, ficelleSection), "confirmation();") {
		t.Error("confirmation asked although nothing is missing")
	}
	f := e.postTo(t, c, "/jeu/fabriquer_objet.html", ficelleSection, craftForm("5001", "2"))
	s := e.state(t)
	if s.Inventory["ficelle"] != 2 || s.Inventory["feuille"] != 0 {
		t.Errorf("inventory %v", s.Inventory)
	}
	body = e.get(t, c, ficelleSection, f)
	if !strings.Contains(body, "Vous avez fabriqué <b>2 unité(s) de ficelle</b>") || !strings.Contains(body, "2 en stock") {
		t.Error("craft message not shown")
	}
}

func TestCraftPostForgedItemRefused(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Inventory["feuille"] = 50 })
	before := e.state(t)
	for _, id := range []string{"9999", "0", "-1", "ficelle", ""} {
		form := craftForm(id, "1")
		f := e.postTo(t, c, "/jeu/fabriquer_objet.html", "/jeu/fabrication.html", form)
		if fl, ok := decodeFlash(f.Value); !ok || !fl.Error {
			t.Errorf("fabricable %q accepted: %+v", id, fl)
		}
	}
	// Known recipe without the book is refused too.
	f := e.postTo(t, c, "/jeu/fabriquer_objet.html", ficelleSection, craftForm("5001", "1"))
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Error("craft without book accepted")
	}
	after := e.state(t)
	if after.Inventory["feuille"] != before.Inventory["feuille"] || len(after.Inventory) != len(before.Inventory) || after.Vitals[content.Energie] != before.Vitals[content.Energie] {
		t.Errorf("state changed: %v -> %v", before.Inventory, after.Inventory)
	}
}

func TestCraftPostNegativeRefused(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Inventory["manuel_de_survie_1"] = 1; s.Inventory["feuille"] = 50 })
	for _, n := range []string{"-1", "0", "abc", "", "1001", "99999999999999999999"} {
		f := e.postTo(t, c, "/jeu/fabriquer_objet.html", ficelleSection, craftForm("5001", n))
		if fl, ok := decodeFlash(f.Value); !ok || !fl.Error {
			t.Errorf("quantite=%q: not refused: %+v", n, fl)
		}
	}
	if s := e.state(t); s.Inventory["feuille"] != 50 || s.Inventory["ficelle"] != 0 {
		t.Errorf("inventory %v", s.Inventory)
	}
	f := e.postTo(t, c, "/jeu/fabriquer_objet.html", ficelleSection, craftForm("5001", "abc"))
	if fl, _ := decodeFlash(f.Value); fl.Messages[0] != "Quantité invalide." {
		t.Errorf("message %q", fl.Messages[0])
	}
}

func TestPagesCSRFAndBadFields(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	for _, p := range []string{"/jeu/fabriquer_objet.html", "/jeu/equipement.html", "/jeu/aptitudes.html", "/jeu/niveau_suivant.html"} {
		rec := e.do(t, "POST", p, url.Values{"item": {"ficelle"}, "n": {"1"}}, c)
		if rec.Code != http.StatusSeeOther || flashCookie(rec) == nil {
			t.Errorf("%s without csrf: %d", p, rec.Code)
		}
	}
	f := e.postTo(t, c, "/jeu/fabriquer_objet.html", "/jeu/fabrication.html", url.Values{"fabricable": {"5001"}, "quantite": {"1"}, "energie": {"100"}})
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Error("extra field accepted")
	}
	if rec := e.do(t, "GET", "/jeu/inventaire.html", nil); rec.Code != http.StatusFound {
		t.Errorf("no session: %d", rec.Code)
	}
}

func TestAllocateForm(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.AptitudePoints = 6 })
	body := e.get(t, c, "/jeu/aptitudes.html")
	for _, want := range []string{
		`class="niveau-aptitude"`, `class="bold_vert">Construction<`, "Niveau 0", `name="apt" value="construction"`, `name="pts"`,
		`name="_csrf"`, `action="/jeu/aptitudes.html"`, "6 point(s) d'ermitage", "Améliorer",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("aptitudes lacks %q", want)
		}
	}
	if strings.Contains(body, "Passer au niveau suivant") || strings.Contains(body, "niveau-suivant") {
		t.Error("aptitudes.html carries the level-up: it is on objectifs.html")
	}
	f := e.postTo(t, c, "/jeu/aptitudes.html", "/jeu/aptitudes.html", url.Values{"apt": {"construction"}, "pts": {"4"}})
	if fl, _ := decodeFlash(f.Value); fl.Error {
		t.Errorf("refused: %v", fl.Messages)
	}
	if s := e.state(t); s.Aptitudes["construction"] != 4 || s.AptitudePoints != 2 {
		t.Errorf("aptitudes %v, points %d", s.Aptitudes, s.AptitudePoints)
	}
	for _, form := range []url.Values{
		{"apt": {"architecture"}, "pts": {"1"}},
		{"apt": {"construction"}, "pts": {"9"}},
		{"apt": {"construction"}, "pts": {"-1"}},
		{"apt": {"construction"}, "pts": {"x"}},
		{"apt": {"inconnue"}, "pts": {"1"}},
	} {
		f := e.postTo(t, c, "/jeu/aptitudes.html", "/jeu/aptitudes.html", form)
		if fl, _ := decodeFlash(f.Value); !fl.Error {
			t.Errorf("%v accepted", form)
		}
	}
	if s := e.state(t); s.Aptitudes["construction"] != 4 || s.AptitudePoints != 2 || s.Aptitudes["architecture"] != 0 {
		t.Errorf("state changed: %v, %d", s.Aptitudes, s.AptitudePoints)
	}
}

// TestAptitudesOnlyUnlocked: aptitudes.html lists only the unlocked aptitudes (§6: the retro shows the six first-rank ones);
// the others appear once their prerequisites are reached, with description, « Niveau N » and the name « Bivouaque ».
func TestAptitudesOnlyUnlocked(t *testing.T) {
	t.Run("mini", func(t *testing.T) {
		e := newEnv(t, "../../assets")
		c := e.player(t)
		body := e.get(t, c, "/jeu/aptitudes.html")
		if !strings.Contains(body, "Construction") || strings.Contains(body, "Architecture") {
			t.Error("a locked aptitude is listed, or an unlocked one missing")
		}
		e.setState(t, func(s *game.State) { s.Aptitudes = map[string]int{"construction": 15} })
		if body := e.get(t, c, "/jeu/aptitudes.html"); !strings.Contains(body, "Architecture") || !strings.Contains(body, "Niveau 15") {
			t.Error("Architecture not unlocked at 15 points of Construction")
		}
	})
	t.Run("real data", func(t *testing.T) {
		e := newEnvData(t, "../../assets", "../../data")
		c := e.player(t)
		body := e.get(t, c, "/jeu/aptitudes.html")
		var names []string
		for _, m := range regexp.MustCompile(`<span class="bold_vert">([^<]+)</span>`).FindAllStringSubmatch(body, -1) {
			names = append(names, html.UnescapeString(m[1]))
		}
		want := []string{"Appel à l'aide", "Bivouaque", "Chasse", "Maîtrise de la nature", "Pêche", "Recherche"} // aptitudes.html
		if !reflect.DeepEqual(names, want) {
			t.Errorf("aptitudes %q, want %q", names, want)
		}
		if n := strings.Count(body, `class="niveau-aptitude-description">Chaque point de cette compétence`); n != 6 {
			t.Errorf("%d retro descriptions, want 6", n)
		}
		if strings.Count(body, "Niveau 0 <br />") != 6 || strings.Contains(body, "Bivouac<") {
			t.Error("levels or name of Bivouaque wrong")
		}
	})
}

func TestInventoryShowsSpoilage(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	if body := e.get(t, c, "/jeu/inventaire.html"); strings.Contains(body, "inventaire-element-") {
		t.Error("an element in an empty inventory (the capture shows an empty #elements)")
	}
	e.setState(t, func(s *game.State) { s.Inventory["fruits_et_legumes"] = 3; s.Inventory["feuille"] = 2 })
	body := html.UnescapeString(e.get(t, c, "/jeu/inventaire.html") + e.get(t, c, "/jeu/inventaire.html?id=30"))
	rs := e.h.(*server).content.Resources["fruits_et_legumes"]
	for _, want := range []string{
		rs.Name, "3 en stock", "Périssables : " + strconv.Itoa(rs.SpoilPerDay) + " unités perdues chaque jour.", "/wiki-img/" + rs.Image, "Feuille", "2 en stock", `class="inventaire-element-gauche"`, "Soif : +1% | Faim : +1%", "<h2>Ressources de base</h2>", "<h2>Ressources végétales</h2>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("inventaire lacks %q", want)
		}
	}
	if rs.SpoilPerDay == 0 {
		t.Fatal("test resource does not spoil")
	}
	if strings.Count(body, "perdues chaque jour") != 1 {
		t.Errorf("%d spoilage notes, want 1", strings.Count(body, "perdues chaque jour"))
	}
}

func TestCampementPage(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.h.(*server).content.Actions["se_laver"] = content.Action{ID: "se_laver", RetroID: 4000, RetroIDSource: "guess", Name: "Se laver", Kind: "wash", CampOnly: true, Vital: content.Hygiene, Min: 5, Max: 5}
	e.setState(t, func(s *game.State) { p := s.Pos; s.Camp = &p })
	body := e.get(t, c, "/jeu/campement.html")
	for _, want := range []string{`<div id="campement-informations">`, "Résistance aux maladies :", "Durée du feu de camp :", "Sécurité du campement :", `<div id="actions-disponibles">`, `<a href="/jeu/actionner.html?id=4000">`} {
		if !strings.Contains(body, want) {
			t.Errorf("campement lacks %q", want)
		}
	}
	if strings.Contains(body, `action="/jeu/action.html"`) || strings.Contains(body, "pasdecampement.jpg") {
		t.Error("campement still posts actions, or shows the no-camp image")
	}
	e.setState(t, func(s *game.State) { s.Pos = game.Pos{Island: "test", Row: 3, Col: 3} })
	if strings.Contains(e.get(t, c, "/jeu/campement.html"), `actionner.html`) {
		t.Error("camp action offered away from the camp")
	}
}

func TestPagesNoStateRedirect(t *testing.T) {
	e := newEnv(t, "../../assets")
	e.register(t, "Robinson", "vendredi")
	c := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	for _, p := range []string{"inventaire", "fabrication", "campement", "aptitudes", "carte"} {
		rec := e.do(t, "GET", "/jeu/"+p+".html", nil, c)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/jeu/jouer.html" {
			t.Errorf("%s: %d %q", p, rec.Code, rec.Header().Get("Location"))
		}
	}
}

func TestMenuLinks(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/jouer.html")
	for _, p := range []string{"inventaire", "fabrication", "campement", "aptitudes", "carte"} {
		if !strings.Contains(body, `href="/jeu/`+p+`.html"`) {
			t.Errorf("menu lacks %s", p)
		}
	}
}

func TestGeneratedObjectivesOnJouer(t *testing.T) {
	// crabe must be huntable and AP objectives need three AP-giving animals on the island
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, func(c *content.Content) {
		c.Actions["chasser"] = content.Action{ID: "chasser", Name: "Chasser", Kind: "hunt", Source: "wiki"}
		pl := c.Terrains["plage"]
		pl.Actions = append(pl.Actions, "chasser")
		for _, id := range []string{"crabe", "lapin", "renard"} {
			a := c.Animals["crabe"]
			a.ID, a.AP = id, 1
			c.Animals[id] = a
			if id != "crabe" {
				pl.Animals = append(pl.Animals, id)
			}
		}
		c.Terrains["plage"] = pl
	})
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Level = 3
		s.ObjectivesRules, s.ObjectivesLevel = 2, 3
		s.Objectives = []content.Objective{
			{Kind: "kill", Target: "crabe", Count: 2},
			{Kind: "ap", Count: 150},
			{Kind: "vital", Target: "faim", Count: 80},
		}
		s.AP = 40
	})
	// jouer lists the remaining objectives only: Faim 100 / 80 is reached
	// (an objective without an image shows its text instead)
	body := e.get(t, c, "/jeu/jouer.html")
	if !strings.Contains(body, `alt="crabe : 0 / 2"`) || !strings.Contains(body, "points d&#39;aventure : 40 / 150") || strings.Contains(body, "Faim : 100 / 80") {
		t.Error("jouer objectives lack the generated kinds")
	}
}
