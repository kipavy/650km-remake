package web

import (
	"net/http"
	"net/url"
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

func TestCraftPage(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/fabrication.html")
	if strings.Contains(body, "Ficelle") {
		t.Error("recipe visible without its book")
	}
	e.setState(t, func(s *game.State) { s.Inventory["manuel_de_survie_1"] = 1; s.Inventory["feuille"] = 3 })
	body = e.get(t, c, "/jeu/fabrication.html")
	for _, want := range []string{
		"Manuel de survie 1", "Ficelle", "Feuille", "3 / 5", `name="item" value="ficelle"`,
		`name="n"`, "Fabriquer", `action="/jeu/fabrication.html"`, `/wiki-img/ficelle.png`, " disabled",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("fabrication lacks %q", want)
		}
	}
	e.setState(t, func(s *game.State) { s.Inventory["feuille"] = 10 })
	if strings.Contains(e.get(t, c, "/jeu/fabrication.html"), " disabled") {
		t.Error("button disabled although craftable")
	}
	f := e.postTo(t, c, "/jeu/fabrication.html", "/jeu/fabrication.html", url.Values{"item": {"ficelle"}, "n": {"2"}})
	s := e.state(t)
	if s.Inventory["ficelle"] != 2 || s.Inventory["feuille"] != 0 {
		t.Errorf("inventory %v", s.Inventory)
	}
	if !strings.Contains(e.get(t, c, "/jeu/fabrication.html", f), "Vous fabriquez 2 x Ficelle.") {
		t.Error("craft message not shown")
	}
}

func TestCraftPostForgedItemRefused(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Inventory["feuille"] = 50 })
	before := e.state(t)
	f := e.postTo(t, c, "/jeu/fabrication.html", "/jeu/fabrication.html", url.Values{"item": {"epee_magique"}, "n": {"1"}})
	if fl, ok := decodeFlash(f.Value); !ok || !fl.Error || fl.Messages[0] != "Cette fabrication n'existe pas." {
		t.Errorf("flash %+v", fl)
	}
	// Known recipe without the book is refused too.
	f = e.postTo(t, c, "/jeu/fabrication.html", "/jeu/fabrication.html", url.Values{"item": {"ficelle"}, "n": {"1"}})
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
		f := e.postTo(t, c, "/jeu/fabrication.html", "/jeu/fabrication.html", url.Values{"item": {"ficelle"}, "n": {n}})
		if fl, ok := decodeFlash(f.Value); !ok || !fl.Error {
			t.Errorf("n=%q: not refused: %+v", n, fl)
		}
	}
	if s := e.state(t); s.Inventory["feuille"] != 50 || s.Inventory["ficelle"] != 0 {
		t.Errorf("inventory %v", s.Inventory)
	}
	f := e.postTo(t, c, "/jeu/fabrication.html", "/jeu/fabrication.html", url.Values{"item": {"ficelle"}, "n": {"abc"}})
	if fl, _ := decodeFlash(f.Value); fl.Messages[0] != "Quantité invalide." {
		t.Errorf("message %q", fl.Messages[0])
	}
}

func TestPagesCSRFAndBadFields(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	for _, p := range []string{"/jeu/fabrication.html", "/jeu/inventaire.html", "/jeu/aptitudes.html", "/jeu/niveau.html"} {
		rec := e.do(t, "POST", p, url.Values{"item": {"ficelle"}, "n": {"1"}}, c)
		if rec.Code != http.StatusSeeOther || flashCookie(rec) == nil {
			t.Errorf("%s without csrf: %d", p, rec.Code)
		}
	}
	f := e.postTo(t, c, "/jeu/fabrication.html", "/jeu/fabrication.html", url.Values{"item": {"ficelle"}, "n": {"1"}, "energie": {"100"}})
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Error("extra field accepted")
	}
	if rec := e.do(t, "GET", "/jeu/inventaire.html", nil); rec.Code != http.StatusFound {
		t.Errorf("no session: %d", rec.Code)
	}
}

func TestLevelUpButton(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/aptitudes.html")
	if !strings.Contains(body, "Passer au niveau suivant") || !strings.Contains(body, `id="niveau-suivant" disabled`) {
		t.Error("level-up button missing or enabled too early")
	}
	for _, want := range []string{"Niveau 1", "Feuille", "0 / 5"} {
		if !strings.Contains(body, want) {
			t.Errorf("aptitudes lacks %q", want)
		}
	}
	f := e.postTo(t, c, "/jeu/niveau.html", "/jeu/aptitudes.html", url.Values{})
	if fl, _ := decodeFlash(f.Value); !fl.Error || e.state(t).Level != 1 {
		t.Error("early level-up accepted")
	}
	e.setState(t, func(s *game.State) { s.Inventory["feuille"] = 5 })
	body = e.get(t, c, "/jeu/aptitudes.html")
	if strings.Contains(body, `id="niveau-suivant" disabled`) || !strings.Contains(body, `action="/jeu/niveau.html"`) {
		t.Error("button not enabled with all objectives done")
	}
	f = e.postTo(t, c, "/jeu/niveau.html", "/jeu/aptitudes.html", url.Values{})
	if fl, _ := decodeFlash(f.Value); fl.Error {
		t.Errorf("level-up refused: %v", fl.Messages)
	}
	s := e.state(t)
	if s.Level != 2 || s.AptitudePoints != game.AptitudePointsPerLevel {
		t.Errorf("level %d, points %d", s.Level, s.AptitudePoints)
	}
	if !strings.Contains(e.get(t, c, "/jeu/aptitudes.html", f), "Vous passez au niveau 2") {
		t.Error("level-up message not shown")
	}
}

func TestAllocateForm(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.AptitudePoints = 6 })
	body := e.get(t, c, "/jeu/aptitudes.html")
	for _, want := range []string{
		"Construction", "0 / 30", "Architecture", "Nécessite 15 points en Construction",
		`name="apt" value="construction"`, `name="pts"`, `action="/jeu/aptitudes.html"`, "6 point",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("aptitudes lacks %q", want)
		}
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

func TestInventoryShowsSpoilage(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	if body := e.get(t, c, "/jeu/inventaire.html"); !strings.Contains(body, "Votre inventaire est vide") {
		t.Error("empty inventory not announced")
	}
	e.setState(t, func(s *game.State) { s.Inventory["fruits_et_legumes"] = 3; s.Inventory["feuille"] = 2 })
	body := e.get(t, c, "/jeu/inventaire.html")
	rs := e.h.(*server).content.Resources["fruits_et_legumes"]
	for _, want := range []string{
		rs.Name, "3 en stock", "Périssables : " + strconv.Itoa(rs.SpoilPerDay) + " unités perdues chaque jour.", "/wiki-img/" + rs.Image, "Feuille", "2 en stock", `class="inventaire-element-gauche"`, `class="inventaire-element-droit"`, `<h2 id="ressources">Ressources</h2>`,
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

func TestEquipForm(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.h.(*server).content.Items["canne"] = content.Item{ID: "canne", Name: "Canne à pêche", Image: "canne à pêche.png", Slot: "main"}
	e.setState(t, func(s *game.State) { s.Inventory["canne"] = 1; s.Inventory["ficelle"] = 1 })
	body := e.get(t, c, "/jeu/inventaire.html")
	if n := strings.Count(body, `name="equip"`); n != 1 {
		t.Errorf("%d equip forms, want 1 (only the item with a slot)", n)
	}
	for _, want := range []string{`name="equip" value="canne"`, "Équiper", "/wiki-img/canne%20%C3%A0%20p%C3%AAche.png"} {
		if !strings.Contains(body, want) {
			t.Errorf("inventaire lacks %q", want)
		}
	}
	f := e.postTo(t, c, "/jeu/inventaire.html", "/jeu/inventaire.html", url.Values{"equip": {"canne"}})
	if fl, _ := decodeFlash(f.Value); fl.Error {
		t.Errorf("refused: %v", fl.Messages)
	}
	if e.state(t).Equipped["main"] != "canne" {
		t.Error("not equipped")
	}
	if b := e.get(t, c, "/jeu/inventaire.html"); !strings.Contains(b, "main") || !strings.Contains(b, "Canne à pêche") {
		t.Error("equipped item not shown")
	}
	for _, id := range []string{"ficelle", "inconnu", "manuel_de_survie_1"} {
		f := e.postTo(t, c, "/jeu/inventaire.html", "/jeu/inventaire.html", url.Values{"equip": {id}})
		if fl, _ := decodeFlash(f.Value); !fl.Error {
			t.Errorf("equip %q accepted", id)
		}
	}
}

func TestCampementPage(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/campement.html")
	if !strings.Contains(body, "Vous n'avez pas encore de campement") {
		t.Error("no-camp notice missing")
	}
	e.h.(*server).content.Actions["se_laver"] = content.Action{ID: "se_laver", RetroID: 4000, RetroIDSource: "guess", Name: "Se laver", Kind: "wash", CampOnly: true, Vital: content.Hygiene, Min: 5, Max: 5}
	e.setState(t, func(s *game.State) { p := s.Pos; s.Camp = &p })
	body = e.get(t, c, "/jeu/campement.html")
	for _, want := range []string{"B2", "sont sur la page", `href="/jeu/jouer.html"`} {
		if !strings.Contains(body, want) {
			t.Errorf("campement lacks %q", want)
		}
	}
	if strings.Contains(body, `action="/jeu/action.html"`) {
		t.Error("campement still posts actions")
	}
	// the camp action is an a#id of jouer.html (#actions-objet) at the camp, run by GET /jeu/action.html
	link := `<a id="` + strconv.Itoa(e.h.(*server).content.Actions["se_laver"].RetroID) + `" href="#">`
	if page := e.get(t, c, "/jeu/jouer.html"); !strings.Contains(page, link) {
		t.Errorf("camp action %s missing from jouer.html", link)
	}
	e.setState(t, func(s *game.State) { s.Pos = game.Pos{Island: "test", Row: 3, Col: 3} })
	if strings.Contains(e.get(t, c, "/jeu/jouer.html"), link) {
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

func TestInventoryUseForm(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.h.(*server).content.Items["sachet_de_the"] = content.Item{ID: "sachet_de_the", Name: "Sachet de thé", Use: &content.ItemUse{Vital: map[content.Vital]int{content.Energie: 30}}}
	e.setState(t, func(s *game.State) {
		s.Inventory["sachet_de_the"] = 3
		s.Vitals[content.Energie] = 20
	})
	body := e.get(t, c, "/jeu/inventaire.html")
	for _, want := range []string{`name="use" value="sachet_de_the"`, `name="n"`, "Utiliser"} {
		if !strings.Contains(body, want) {
			t.Errorf("inventaire lacks %q", want)
		}
	}
	f := e.postTo(t, c, "/jeu/inventaire.html", "/jeu/inventaire.html", url.Values{"use": {"sachet_de_the"}, "n": {"2"}})
	s := e.state(t)
	if s.Inventory["sachet_de_the"] != 1 || s.Vitals[content.Energie] < 80 {
		t.Errorf("inventory %v energy %d", s.Inventory, s.Vitals[content.Energie])
	}
	if !strings.Contains(e.get(t, c, "/jeu/inventaire.html", f), "Vous utilisez 2 x Sachet de thé.") {
		t.Error("use message not shown")
	}
}

func TestInventoryUseForgedRefused(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.h.(*server).content.Items["sachet_de_the"] = content.Item{ID: "sachet_de_the", Name: "Sachet de thé", Use: &content.ItemUse{Vital: map[content.Vital]int{content.Energie: 30}}}
	e.setState(t, func(s *game.State) { s.Inventory["sachet_de_the"] = 1 })
	before := e.state(t)
	for _, form := range []url.Values{
		{"use": {"epee_magique"}, "n": {"1"}},
		{"use": {"sachet_de_the"}, "n": {"2"}},
		{"use": {"sachet_de_the"}, "n": {"-1"}},
		{"use": {"sachet_de_the"}, "n": {"abc"}},
		{"use": {"sachet_de_the"}},
		{"use": {"sachet_de_the"}, "n": {"1"}, "extra": {"x"}},
		{"use": {"sachet_de_the", "ficelle"}, "n": {"1"}},
	} {
		f := e.postTo(t, c, "/jeu/inventaire.html", "/jeu/inventaire.html", form)
		if fl, ok := decodeFlash(f.Value); !ok || !fl.Error {
			t.Errorf("form %v accepted: %+v", form, fl)
		}
	}
	if after := e.state(t); after.Inventory["sachet_de_the"] != before.Inventory["sachet_de_the"] {
		t.Errorf("inventory changed: %v", after.Inventory)
	}
}

func TestGeneratedObjectivesMarked(t *testing.T) {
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
	if body := e.get(t, c, "/jeu/aptitudes.html"); strings.Contains(body, "Objectifs générés") {
		t.Error("data level marked as generated")
	}
	e.setState(t, func(s *game.State) {
		s.Level = 3
		s.ObjectivesLevel = 3
		s.Objectives = []content.Objective{
			{Kind: "kill", Target: "crabe", Count: 2},
			{Kind: "ap", Count: 150},
			{Kind: "vital", Target: "faim", Count: 80},
		}
		s.AP = 40
	})
	body := e.get(t, c, "/jeu/aptitudes.html")
	for _, want := range []string{"Niveau 3 *", "Objectifs générés", "Tuer : Crabe : 0 / 2", "Points d&#39;aventure : 40 / 150", "Faim (%) : 100 / 80"} {
		if !strings.Contains(body, want) {
			t.Errorf("aptitudes lacks %q", want)
		}
	}
	if strings.Contains(body, "Niveau maximal atteint") {
		t.Error("generated levels have no maximum")
	}
	// jouer lists the remaining objectives only: Faim 100 / 80 is reached
	// (an objective without an image shows its text instead)
	body = e.get(t, c, "/jeu/jouer.html")
	if !strings.Contains(body, `alt="crabe : 0 / 2"`) || !strings.Contains(body, "points d&#39;aventure : 40 / 150") || strings.Contains(body, "Faim : 100 / 80") {
		t.Error("jouer objectives lack the generated kinds")
	}
}
