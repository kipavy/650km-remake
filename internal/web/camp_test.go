package web

import (
	"html"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"km650/internal/content"
	"km650/internal/game"
)

var (
	inlineTagRe = regexp.MustCompile(`</?(b|span)[^>]*>`)
	onAttrRe    = regexp.MustCompile(` on\w+="[^"]*"`)
)

// flat is the readable text of a page the way the captures read: entities decoded, inline <b>/<span> dropped, tooltips removed.
func flat(b string) string {
	return plain(html.UnescapeString(inlineTagRe.ReplaceAllString(onAttrRe.ReplaceAllString(b, ""), "")))
}

const (
	retroNoCamp = "../../sources/retro/2026-11-28-jeu/assets/media/7/images/pasdecampement.jpg"
)

// TestObjectifsPage: the texts of the retro captures (details/objectifs.html:268-372, joueur crawl-jeu_objectifs.html).
func TestObjectifsPage(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	body := e.get(t, c, "/jeu/objectifs.html")
	text := flat(body)
	for _, want := range []string{
		"Vous êtes au niveau 0. Pour passer au niveau suivant, vous devez :",
		"Posséder 1 campement. Vous pouvez installer votre campement où cela vous semble judicieux. Vous n'avez pas encore rempli cet objectif.",
		"Posséder 50 unités de fruits et légumes. Certaines compétences et artefacts peuvent vous aider à ramasser cette ressource. Il vous manque encore 50 unité(s) de fruits et légumes pour remplir cet objectif.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("objectifs.html lacks %q", want)
		}
	}
	if strings.Count(body, `id="message-information"`) != 1 || !strings.Contains(body, `src="/media/7/data/objets/14/65745265.gif"`) {
		t.Error("message block or camp image wrong")
	}
	if strings.Count(body, `class="objectif-non-atteint"`) != 2 || !strings.Contains(body, `id="aobjectifs" class="active"`) || strings.Contains(body, "objectif_passeniveau") {
		t.Error("cards, active icon or level-up button wrong")
	}
	// level 1 of the retro (displayed « niveau 1 »), with a partial stock
	e.setState(t, func(s *game.State) { s.Level = 2; s.Inventory["feuille"] = 20 })
	text = flat(e.get(t, c, "/jeu/objectifs.html"))
	for _, want := range []string{
		"Vous êtes au niveau 1.",
		"Posséder 50 unités de feuille. Certaines compétences et artefacts peuvent vous aider à ramasser cette ressource. Il vous manque encore 30 unité(s) de feuille pour remplir cet objectif.",
		"Posséder 1 abri de fortune. Vous pouvez construire cet élément dans votre campement. Vous n'avez pas encore rempli cet objectif.",
		"Posséder 1 récupérateur d'eau. Vous pouvez construire cet élément dans votre campement.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("level 1 lacks %q", want)
		}
	}
	// all done: the level-up button, which comes back on this page
	e.setState(t, func(s *game.State) {
		s.Inventory["abri_de_fortune"], s.Inventory["recuperateur_d_eau"] = 1, 1
		s.Inventory["bois"], s.Inventory["feuille"], s.Inventory["pierre"] = 50, 50, 50
	})
	body = e.get(t, c, "/jeu/objectifs.html")
	if !strings.Contains(body, `action="/jeu/niveau_suivant.html"`) || strings.Count(body, `class="objectif-atteint"`) != 5 || !strings.Contains(flat(body), "Vous avez rempli cet objectif.") {
		t.Error("level-up button or done cards missing")
	}
	f := e.postTo(t, c, "/jeu/niveau_suivant.html", "/jeu/objectifs.html", map[string][]string{})
	if fl, _ := decodeFlash(f.Value); fl.Error || e.state(t).Level != 3 {
		t.Errorf("level-up: %v, level %d", fl, e.state(t).Level)
	}
}

// TestCampementEmpty: without a camp the page is the image of the retro alone.
func TestCampementEmpty(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	body := e.get(t, c, "/jeu/campement.html")
	i := strings.Index(body, `<div id="jeu">`)
	j := strings.Index(body[i:], `<div id="footer"`)
	inner := body[i : i+j]
	inner = inner[strings.Index(inner, "</ul>")+len("</ul>"):]
	if !strings.Contains(inner, `<img src="/media/7/images/pasdecampement.jpg"`) {
		t.Fatal("pasdecampement.jpg missing")
	}
	for _, no := range []string{"campement-informations", "Constructions disponibles", "Elements de votre campement", "Actions disponibles", "Construire"} {
		if strings.Contains(inner, no) {
			t.Errorf("no-camp page shows %q", no)
		}
	}
	if strings.Count(inner, "<img") != 1 {
		t.Errorf("more than the image: %s", inner)
	}
	// the image is the retro's, byte for byte
	want := readBytes(t, retroNoCamp)
	got := readBytes(t, "../../assets/media/7/images/pasdecampement.jpg")
	if string(want) != string(got) {
		t.Error("pasdecampement.jpg differs from the capture")
	}
}

func TestCampementConstructions(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) { p := s.Pos; s.Camp = &p; s.Inventory["feuille"] = 4 })
	body := e.get(t, c, "/jeu/campement.html")
	text := flat(body)
	for _, want := range []string{"Résistance aux maladies : 0%", "Durée du feu de camp : éteint", "Sécurité du campement : 0", "Constructions disponibles",
		"Un abri rudimentaire. Sécurité du campement : +5 points.", "10 10 10"} {
		if !strings.Contains(text, want) {
			t.Errorf("campement lacks %q", want)
		}
	}
	if !strings.Contains(body, `<a href="/jeu/fabriquer_campement.html?id=73">Construire</a>`) || !strings.Contains(body, "feuille</b><br/>4 en stock") {
		t.Error("construction link or stock tooltip missing")
	}
	re := regexp.MustCompile(`alt="(feuille|pierre|bois)">`)
	var order []string
	for _, m := range re.FindAllStringSubmatch(body[strings.Index(body, "Constructions disponibles"):], -1) {
		order = append(order, m[1])
	}
	// abri de fortune (73), récupérateur d'eau (75), then the free hamac (405): no cost; the others (guess ids) follow
	if !strings.HasPrefix(strings.Join(order, ","), "feuille,pierre,bois,feuille,pierre,bois,") {
		t.Errorf("cost order %v", order)
	}
	for _, id := range []string{"73", "75", "405"} {
		if !strings.Contains(body, `fabriquer_campement.html?id=`+id+`">Construire`) {
			t.Errorf("no link for %s", id)
		}
	}
	if !strings.Contains(flat(body), "50 5") {
		t.Error("costs of the water collector missing")
	}
}

// TestFabriquerCampement: the construction debits the resources and shows « Vous avez fabriqué 1 X »; a refusal changes nothing.
func TestFabriquerCampement(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	const link = "/jeu/fabriquer_campement.html?id=73"
	// no camp: refused
	rec := e.ajaxGet(t, c, link, sameOrigin)
	if fl, _ := decodeFlash(flashCookie(rec).Value); !fl.Error {
		t.Error("built without a camp")
	}
	e.setState(t, func(s *game.State) {
		p := s.Pos
		s.Camp = &p
		s.Inventory["feuille"], s.Inventory["pierre"], s.Inventory["bois"] = 10, 10, 9
	})
	// the guard of the other GET routes
	for _, hdr := range []map[string]string{nil, {"Sec-Fetch-Site": "cross-site"}, {"Sec-Fetch-Site": "same-site"}} {
		if rec := e.ajaxGet(t, c, link, hdr); rec.Code != http.StatusForbidden {
			t.Errorf("hdr %v: status %d", hdr, rec.Code)
		}
	}
	before := e.state(t)
	// one wood short: atomic refusal
	rec = e.ajaxGet(t, c, link, sameOrigin)
	f := flashCookie(rec)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/jeu/campement.html" || f == nil {
		t.Fatalf("refusal: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Error("short of wood accepted")
	}
	after := e.state(t)
	if after.Inventory["feuille"] != 10 || after.Inventory["pierre"] != 10 || after.Inventory["bois"] != 9 || after.Inventory["abri_de_fortune"] != 0 || after.Vitals[content.Energie] != before.Vitals[content.Energie] {
		t.Errorf("refusal changed the state: %v", after.Inventory)
	}
	for _, id := range []string{"", "abc", "999", "-1"} {
		rec := e.ajaxGet(t, c, "/jeu/fabriquer_campement.html?id="+id, sameOrigin)
		if fl, _ := decodeFlash(flashCookie(rec).Value); !fl.Error {
			t.Errorf("id %q accepted", id)
		}
	}
	// enough: debited, built once
	e.setState(t, func(s *game.State) { s.Inventory["bois"] = 12 })
	rec = e.ajaxGet(t, c, link, sameOrigin)
	f = flashCookie(rec)
	if rec.Code != http.StatusSeeOther || f == nil {
		t.Fatalf("build: %d", rec.Code)
	}
	s := e.state(t)
	if s.Inventory["abri_de_fortune"] != 1 || s.Inventory["feuille"] != 0 || s.Inventory["pierre"] != 0 || s.Inventory["bois"] != 2 {
		t.Errorf("after the build: %v", s.Inventory)
	}
	body := e.get(t, c, "/jeu/campement.html", f)
	text := flat(body[strings.Index(body, `id="information"`):])
	if !strings.Contains(text, "Vous avez fabriqué 1 abri de fortune") || !strings.Contains(body, "<b>1 abri de fortune</b>") {
		t.Errorf("result not shown: %q", text[:min(len(text), 200)])
	}
	if !strings.Contains(body, "<h2>Elements de votre campement</h2>") || strings.Contains(body, "fabriquer_campement.html?id=73") || !strings.Contains(flat(body), "Sécurité du campement : 5") {
		t.Error("the built element is not listed as such")
	}
	// already built: refused, nothing debited
	e.setState(t, func(s *game.State) { s.Inventory["feuille"], s.Inventory["pierre"], s.Inventory["bois"] = 10, 10, 10 })
	rec = e.ajaxGet(t, c, link, sameOrigin)
	if fl, _ := decodeFlash(flashCookie(rec).Value); !fl.Error || e.state(t).Inventory["feuille"] != 10 {
		t.Error("built twice")
	}
}

func readBytes(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestHammockAndCollectorConstructions: the hamac is free (retro), the collector costs its recipe; the built hamac is listed
// with a bold tooltip and unlocks the nap.
func TestHammockAndCollectorConstructions(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		p := s.Pos
		s.Camp = &p
		s.Inventory["bois"], s.Inventory["feuille"], s.Inventory["pierre"] = 10, 50, 5
	})
	f := flashCookie(e.ajaxGet(t, c, "/jeu/fabriquer_campement.html?id=405", sameOrigin))
	body := e.get(t, c, "/jeu/campement.html", f)
	if s := e.state(t); s.Inventory["hamac"] != 1 || s.Inventory["feuille"] != 50 {
		t.Fatalf("hamac not free: %v", s.Inventory)
	}
	if !strings.Contains(flat(body), "Vous avez fabriqué 1 hamac") || !strings.Contains(body, `affiche('','<b>hamac</b>')`) || strings.Contains(body, "fabriquer_campement.html?id=405") {
		t.Error("built hamac not shown as an element")
	}
	if !strings.Contains(body, `href="/jeu/actionner.html?id=169"`) {
		t.Error("nap action missing")
	}
	e.ajaxGet(t, c, "/jeu/fabriquer_campement.html?id=75", sameOrigin)
	if s := e.state(t); s.Inventory["recuperateur_d_eau"] != 1 || s.Inventory["bois"] != 0 || s.Inventory["feuille"] != 0 || s.Inventory["pierre"] != 0 {
		t.Errorf("collector: %v", s.Inventory)
	}
}

// TestCampElementsNotInFabrication: the retro fabrication menu has no camp category; the POST is refused.
func TestCampElementsNotInFabrication(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Inventory["manuel_de_survie_1"], s.Inventory["bois"], s.Inventory["feuille"], s.Inventory["pierre"] = 1, 20, 20, 20
	})
	if body := e.get(t, c, "/jeu/fabrication.html"); strings.Contains(body, "Abri de fortune") || strings.Contains(body, "Toit de feuilles") {
		t.Error("camp element in the fabrication page")
	}
	data, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	fabricable := ""
	for _, r := range data.Recipes {
		if r.Item == "abri_de_fortune" {
			fabricable = strconv.Itoa(r.RetroID)
		}
	}
	f := e.postTo(t, c, "/jeu/fabriquer_objet.html", "/jeu/fabrication.html", url.Values{"fabricable": {fabricable}, "quantite": {"1"}})
	if fl, _ := decodeFlash(f.Value); !fl.Error || e.state(t).Inventory["abri_de_fortune"] != 0 || e.state(t).Inventory["bois"] != 20 {
		t.Errorf("crafted a camp element: %v", fl)
	}
}

// TestEveryCampRecipeReachableFromCampement: every recipe of category camp is built by fabriquer_campement.html with its
// id, listed on campement.html, and the douche then gives prendre_une_douche through actionner/action.
func TestEveryCampRecipeReachableFromCampement(t *testing.T) {
	data, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	rich := func(s *game.State) {
		p := s.Pos
		s.Camp = &p
		s.Inventory = map[string]int{}
		for id := range data.Resources {
			s.Inventory[id] = 100000
		}
		for id, it := range data.Items {
			switch it.Category {
			case "book":
				s.Inventory[id] = 1
			case "camp":
			default:
				s.Inventory[id] = 1000
			}
		}
		s.Devotion = map[string]int{} // the monuments of the Ancients need 40 devotion points (4c)
		for _, a := range data.Ancients.List {
			s.Devotion[a.ID] = 40
		}
	}
	n := 0
	for _, r := range data.Recipes {
		it := data.Items[r.Item]
		if it.Category != "camp" {
			continue
		}
		n++
		e.setState(t, rich)
		link := "/jeu/fabriquer_campement.html?id=" + strconv.Itoa(it.BuildID)
		if body := e.get(t, c, "/jeu/campement.html"); !strings.Contains(body, `href="`+link+`"`) {
			t.Errorf("%s: no link %s on campement.html", r.Item, link)
		}
		rec := e.ajaxGet(t, c, link, sameOrigin)
		if fl, _ := decodeFlash(flashCookie(rec).Value); fl.Error {
			t.Errorf("%s: refused: %v", r.Item, fl.Messages)
		}
		if e.state(t).Inventory[r.Item] != 1 {
			t.Errorf("%s: not built", r.Item)
		}
	}
	if n < 60 {
		t.Fatalf("%d camp recipes", n)
	}

	// douche, then prendre_une_douche
	act := data.Actions["prendre_une_douche"]
	e.setState(t, func(s *game.State) { rich(s); s.Vitals[content.Hygiene] = 10 })
	if body := e.get(t, c, "/jeu/campement.html"); strings.Contains(body, "actionner.html?id="+strconv.Itoa(act.RetroID)) {
		t.Fatal("shower action listed before the douche is built")
	}
	e.ajaxGet(t, c, "/jeu/fabriquer_campement.html?id="+strconv.Itoa(data.Items["douche"].BuildID), sameOrigin)
	if body := e.get(t, c, "/jeu/campement.html"); !strings.Contains(body, "actionner.html?id="+strconv.Itoa(act.RetroID)) {
		t.Fatal("shower action missing once the douche is built")
	}
	if rec := e.ajaxGet(t, c, "/jeu/action.html?id="+strconv.Itoa(act.RetroID), sameOrigin); rec.Code != http.StatusOK {
		t.Fatalf("shower action: %d", rec.Code)
	}
	if h := e.state(t).Vitals[content.Hygiene]; h <= 10 {
		t.Errorf("hygiene %d after the shower", h)
	}
}

// A book objective says where books are found (guess), not that it can be crafted.
func TestObjectifCardBook(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	card := (&server{content: c}).objectifCard(game.ObjectiveProgress{Objective: content.Objective{Kind: "own_item", Target: "manuel_de_survie_1", Count: 1}})
	if card.Hint != "Les livres se trouvent sur l'île." || !card.Guess {
		t.Errorf("book card: %q guess=%v", card.Hint, card.Guess)
	}
}
