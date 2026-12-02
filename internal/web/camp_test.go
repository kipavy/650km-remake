package web

import (
	"html"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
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
	if !strings.Contains(body, `action="/jeu/niveau_suivant.html"`) || strings.Count(body, `class="objectif-atteint"`) != 5 || !strings.Contains(flat(body), "Bravo vous avez rempli cet objectif.") {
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
	// without camp element: the abri de fortune (73) and the free hamac (405) alone (retro crawl-jeu_campement.html)
	if strings.Join(order, ",") != "feuille,pierre,bois" {
		t.Errorf("cost order %v", order)
	}
	links := regexp.MustCompile(`fabriquer_campement\.html\?id=(\d+)">Construire`).FindAllStringSubmatch(body, -1)
	if len(links) != 2 || links[0][1] != "73" || links[1][1] != "405" {
		t.Errorf("constructions %v, want 73 and 405", links)
	}
}

// retroCampAfterShelter is the capture of campement.html once the abri de fortune and the hamac are built.
const retroCampAfterShelter = "/srv/650km/joueur/pages/2026-11-28T18-22-26-220Z-goto-jeu_campement.html"

// retroCampEvolution is the capture of campement.html with the abri de fortune, the douche, the hamac and the
// récupérateur d'eau built (« Evoluer »).
const retroCampEvolution = "/srv/650km/joueur/pages/2026-11-29T22-59-38-622Z-goto-jeu_campement.html"

// constructionsOf returns the names (alt) of the « Constructions disponibles » of a camp page.
func constructionsOf(body string) []string {
	i := strings.Index(body, "Constructions disponibles")
	if i < 0 {
		return nil
	}
	var out []string
	for _, m := range regexp.MustCompile(`(?s)<div class="campement-element-(?:gauche|droit)">\s*<img[^>]*alt="([^"]*)"`).FindAllStringSubmatch(body[i:], -1) {
		out = append(out, html.UnescapeString(m[1]))
	}
	return out
}

// TestCampementAfterShelter: the abri de fortune and the hamac built, the constructions are the seven of the retro, in
// its order; the owned elements are listed with « Evoluer » (abri de fortune → abri en bois) as in the capture.
func TestCampementAfterShelter(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		p := s.Pos
		s.Camp = &p
		s.Inventory["abri_de_fortune"], s.Inventory["hamac"] = 1, 1
		s.Inventory["feuille"], s.Inventory["pierre"], s.Inventory["bois"] = 55, 81, 42
	})
	body := e.get(t, c, "/jeu/campement.html")
	want := []string{"barrière en bois", "digue de retenue", "douche", "muret de pierre", "protège feu", "récupérateur d'eau", "toit de feuilles"}
	if got := constructionsOf(body); !slices.Equal(got, want) {
		t.Errorf("constructions %q, want %q", got, want)
	}
	if b, err := os.ReadFile(retroCampAfterShelter); err == nil { // the capture itself, when the archive is there
		if got := constructionsOf(string(b)); !slices.Equal(got, want) {
			t.Errorf("capture: constructions %q", got)
		}
	}
	// the owned abri de fortune: tooltip with its solidity, costs of the abri en bois, « Evoluer » with its own id
	for _, frag := range []string{
		`onmouseover="affiche('','<b>abri de fortune</b><br />Solidité: 50')"`,
		`<div class="lien-evoluer">`,
		`<a href="/jeu/evoluer_campement.html?id=73">Evoluer</a>`,
		`<img style="display: block; float: right; margin-right: 0; margin-left: 5px; margin-top: 5px;" title="" onmouseover="affiche('','abri en bois')"`,
		`onmouseover="affiche('','<b>feuille</b><br/>55 en stock')" onmouseout="affiche('cache')" src="/wiki-img/Feuille.gif" alt="feuille" title="">100`,
		`affiche('','<b>hamac</b>')`,
	} {
		if !strings.Contains(body, frag) {
			t.Errorf("campement lacks %s", frag)
		}
	}
	// the hamac has neither cost nor evolution; « Evoluer » appears once (the abri)
	if n := strings.Count(body, "Evoluer</a>"); n != 1 {
		t.Errorf("%d Evoluer links, want 1", n)
	}
	// the floats are cleared after each list, as on the retro
	if !strings.Contains(body, "</div>\n<div style=\"clear: both;\"></div>\n<h2>Constructions disponibles</h2>") {
		t.Error("no clear after the elements")
	}
}

// TestCampementEvolutionMarkup: the owned elements of the capture (abri de fortune, douche, hamac, récupérateur d'eau)
// give the same « Elements de votre campement » as the retro: order, evolution ids, next elements and costs.
func TestCampementEvolutionMarkup(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		p := s.Pos
		s.Camp = &p
		for _, id := range []string{"abri_de_fortune", "douche", "hamac", "recuperateur_d_eau"} {
			s.Inventory[id] = 1
		}
		s.Inventory["feuille"], s.Inventory["pierre"], s.Inventory["bois"], s.Inventory["tissu"] = 55, 81, 42, 211
	})
	body := e.get(t, c, "/jeu/campement.html")
	summary := func(page string) string {
		i, j := strings.Index(page, "Elements de votre campement"), strings.Index(page, "Constructions disponibles")
		if i < 0 || j < i {
			return ""
		}
		re := regexp.MustCompile(`alt="([^"]*)"|evoluer_campement\.html\?id=(\d+)|title="">(\d+)|alt="[^"]*" title="">(\d+)`)
		var out []string
		for _, m := range re.FindAllStringSubmatch(page[i:j], -1) {
			out = append(out, html.UnescapeString(m[1]+m[2]+m[3]+m[4]))
		}
		return strings.Join(out, "|")
	}
	got := summary(body)
	want := "abri de fortune|feuille|100|pierre|100|bois|100|73|abri en bois|douche|feuille|20|pierre|10|bois|50|74|douche fermée|hamac|récupérateur d'eau|tissu|50|pierre|20|bois|50|75|récupérateur d'eau propre"
	if got != want {
		t.Errorf("elements\n got %s\nwant %s", got, want)
	}
	if b, err := os.ReadFile(retroCampEvolution); err == nil {
		retro := regexp.MustCompile(`src="[^"]*"`).ReplaceAllString(string(b), "")
		retro = regexp.MustCompile(`\s+title="">`).ReplaceAllString(retro, ` title="">`)
		if r := summary(retro); r != want {
			t.Errorf("capture\n got %s\nwant %s", r, want)
		}
	}
	if !strings.Contains(flat(body), "Sécurité du campement : 5") {
		t.Error("security of the capture (5) not shown")
	}
}

// TestEvoluerCampement: « Evoluer » replaces the element with the next one and takes its recipe; refusals change nothing.
func TestEvoluerCampement(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	const link = "/jeu/evoluer_campement.html?id=73"
	for _, hdr := range []map[string]string{nil, {"Sec-Fetch-Site": "cross-site"}} {
		if rec := e.ajaxGet(t, c, link, hdr); rec.Code != http.StatusForbidden {
			t.Errorf("hdr %v: status %d", hdr, rec.Code)
		}
	}
	e.setState(t, func(s *game.State) {
		p := s.Pos
		s.Camp = &p
		s.Inventory["abri_de_fortune"] = 1
		s.Inventory["feuille"], s.Inventory["pierre"], s.Inventory["bois"] = 100, 100, 99
	})
	rec := e.ajaxGet(t, c, link, sameOrigin)
	f := flashCookie(rec)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/jeu/campement.html" || f == nil {
		t.Fatalf("refusal: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if fl, _ := decodeFlash(f.Value); !fl.Error || fl.Messages[0] != "Il vous manque des ingrédients." {
		t.Errorf("one wood short: %v", fl)
	}
	if s := e.state(t); s.Inventory["abri_de_fortune"] != 1 || s.Inventory["bois"] != 99 || s.Inventory["abri_en_bois"] != 0 {
		t.Errorf("refusal changed the state: %v", s.Inventory)
	}
	if body := e.get(t, c, "/jeu/campement.html", f); !strings.Contains(flat(body[strings.Index(body, `id="information"`):]), "Il vous manque des ingrédients.") {
		t.Error("refusal not shown")
	}
	for _, id := range []string{"", "abc", "999", "74"} { // 74: a douche not owned
		rec := e.ajaxGet(t, c, "/jeu/evoluer_campement.html?id="+id, sameOrigin)
		if fl, _ := decodeFlash(flashCookie(rec).Value); !fl.Error {
			t.Errorf("id %q accepted", id)
		}
	}
	e.setState(t, func(s *game.State) { s.Inventory["bois"] = 100 })
	f = flashCookie(e.ajaxGet(t, c, link, sameOrigin))
	s := e.state(t)
	if s.Inventory["abri_de_fortune"] != 0 || s.Inventory["abri_en_bois"] != 1 || s.Inventory["bois"] != 0 || s.Inventory["feuille"] != 0 {
		t.Errorf("after the evolution: %v", s.Inventory)
	}
	body := e.get(t, c, "/jeu/campement.html", f)
	if !strings.Contains(body, "<b>1 abri en bois</b>") || !strings.Contains(flat(body), "Sécurité du campement : 10") {
		t.Error("evolution not shown")
	}
	// the abri en pierre (level 3) needs the other base elements at level 2 (wiki): no « Evoluer » yet
	if strings.Contains(body, "evoluer_campement.html?id=78") {
		t.Error("abri en bois evolvable without the wiki conditions")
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
	// the refusal is shown on the page without camp (guess: above pasdecampement.jpg)
	if body := e.get(t, c, "/jeu/campement.html", flashCookie(rec)); !strings.Contains(body, "Vous n&#39;avez pas de campement.") || !strings.Contains(body, "pasdecampement.jpg") {
		t.Error("refusal without camp not shown")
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
	// the collector is offered once the abri de fortune is built (retro)
	if body := e.get(t, c, "/jeu/campement.html"); strings.Contains(body, "fabriquer_campement.html?id=75") {
		t.Error("collector offered before the abri de fortune")
	}
	e.setState(t, func(s *game.State) { s.Inventory["abri_de_fortune"] = 1 })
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

// TestEveryCampRecipeReachableFromCampement: every recipe of category camp is reached from campement.html with its id:
// the first element of a chain built by fabriquer_campement.html, the next ones by evoluer_campement.html from the
// previous one (the wiki conditions met: every aptitude, the base elements at level 4); the douche then gives
// prendre_une_douche through actionner/action.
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
		s.Inventory["abri_de_fortune"] = 1
	}
	root := func(id string) string {
		for data.Items[id].EvolvesFrom != "" {
			id = data.Items[id].EvolvesFrom
		}
		return id
	}
	// ready meets the wiki conditions of item: every aptitude at its maximum, every other base chain at level 4
	ready := func(item string) func(s *game.State) {
		return func(s *game.State) {
			rich(s)
			s.Aptitudes = map[string]int{}
			for id, a := range data.Aptitudes {
				s.Aptitudes[id] = a.Max
			}
			delete(s.Inventory, "abri_de_fortune")
			for id, it := range data.Items {
				if !it.CampBase || it.EvolvesFrom != "" || id == root(item) {
					continue
				}
				for data.Items[id].Level < 4 && data.Items[id].EvolvesTo != "" {
					id = data.Items[id].EvolvesTo
				}
				s.Inventory[id] = 1
			}
			if root(item) == "abri_de_fortune" && item != "abri_de_fortune" {
				s.Inventory["abri_de_fortune"] = 0
			}
			if from := data.Items[item].EvolvesFrom; from != "" {
				s.Inventory[from] = 1
			}
		}
	}
	n := 0
	for _, r := range data.Recipes {
		it := data.Items[r.Item]
		if it.Category != "camp" {
			continue
		}
		n++
		e.setState(t, ready(r.Item))
		link := "/jeu/fabriquer_campement.html?id=" + strconv.Itoa(it.BuildID)
		if it.EvolvesFrom != "" {
			link = "/jeu/evoluer_campement.html?id=" + strconv.Itoa(data.Items[it.EvolvesFrom].BuildID)
		}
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

// The cards of the retro objectifs.html captured by the autonomous player (joueur/pages *-goto-jeu_objectifs.html,
// « niveau 2 » to « niveau 10 »): title, hint and state line, gathered here on a single level.
func TestObjectifCardsRetro(t *testing.T) {
	objs := []content.Objective{
		{Kind: "own_item", Target: "manuel_de_couture_1", Count: 1},
		{Kind: "equipped", Target: "canne_a_peche", Count: 1},
		{Kind: "own_item", Target: "ficelle", Count: 10},
		{Kind: "own_item", Target: "hamecon", Count: 5},
		{Kind: "own_item", Target: "collet_tranchant", Count: 1},
		{Kind: "own_item", Target: "lingette_parfumee", Count: 1},
		{Kind: "own_resource", Target: "poisson", Count: 25},
		{Kind: "ap", Count: 99},
	}
	e := newEnvWith(t, "../../assets", "../../data", nil, func(c *content.Content) { c.Levels[0].Objectives = objs })
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Inventory["manuel_de_couture_1"], s.Inventory["hamecon"], s.Inventory["poisson"] = 1, 5, 6
		s.AP = 85
	})
	body := e.get(t, c, "/jeu/objectifs.html")
	text := flat(body)
	for _, want := range []string{
		"Posséder 1 manuel de couture 1. Les livres se trouvent au hasard de vos déplacements sur l'île. Bravo vous avez rempli cet objectif.",
		"Etre équipé d'un(e) canne à pêche. Vous pouvez trouver cet objet ou le fabriquer si vous possédez le livre adéquat. Vous n'avez pas encore rempli cet objectif.",
		"Posséder 10 unités de ficelle. Il vous manque encore 10 unité(s) de ficelle pour remplir cet objectif.",
		"Posséder 5 unités de hameçon. Bravo vous avez rempli cet objectif.",
		"Posséder 1 collet tranchant. Vous pouvez construire cet élément si vous possédez le livre adéquat. Vous n'avez pas encore rempli cet objectif.",
		"Posséder 1 lingette parfumée. Vous n'avez pas encore rempli cet objectif.",
		"Posséder 25 unités de poisson. Certaines compétences et artefacts peuvent vous aider à ramasser cette ressource. Il vous manque encore 19 unité(s) de poisson pour remplir cet objectif.",
		"Posséder 99 unités de point d'aventure. Il vous manque encore 14 unité(s) de point d'aventure pour remplir cet objectif.",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("objectifs.html lacks %q", want)
		}
	}
	// the retro markup of an equipment title and of a done state line
	for _, want := range []string{
		`<p> Etre équipé d'un(e) <span class="bold_vert">canne à pêche</span>. </p>`,
		`<p> <span class="bold_vert"> Bravo vous avez rempli cet objectif. </span> </p>`,
		`<p> Il vous manque encore <span class="bold-orange"> 10 unité(s)</span> de ficelle pour remplir cet objectif.</p>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("objectifs.html lacks the markup %q", want)
		}
	}
	if strings.Count(body, `class="objectif-atteint"`) != 2 {
		t.Error("done cards wrong")
	}
}
