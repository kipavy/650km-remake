package web

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"km650/internal/game"
)

// fabMenu is the #menu-fabrication of a page: the (id, label) pairs of its links.
func fabMenu(t *testing.T, src string) (ids []int, labels []string) {
	t.Helper()
	a := strings.Index(src, `<div id="menu-fabrication">`)
	if a < 0 {
		t.Fatal("no #menu-fabrication")
	}
	end := strings.Index(src[a:], "</div>")
	for _, m := range menuLinkRe.FindAllStringSubmatch(html.UnescapeString(src[a:a+end]), -1) {
		n, _ := strconv.Atoi(m[2])
		ids, labels = append(ids, n), append(labels, m[3])
	}
	return ids, labels
}

// TestFabricationMenuMatchesCapture: the sub-menu (ids, labels, order) is the capture's, on every section.
func TestFabricationMenuMatchesCapture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(capturesDetails, "fabrication.html"))
	if err != nil {
		t.Fatal(err)
	}
	wantIDs, wantLabels := fabMenu(t, decodeLatin9(string(raw)))
	if len(wantIDs) != 6 {
		t.Fatalf("capture menu: %v %q", wantIDs, wantLabels)
	}
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	pages := []string{"/jeu/fabrication.html"}
	for _, id := range wantIDs {
		pages = append(pages, "/jeu/fabrication.html?id="+strconv.Itoa(id))
	}
	for _, p := range pages {
		ids, labels := fabMenu(t, e.get(t, c, p))
		if len(ids) != len(wantIDs) {
			t.Errorf("%s: menu %v", p, ids)
			continue
		}
		for i := range ids {
			if ids[i] != wantIDs[i] || labels[i] != wantLabels[i] {
				t.Errorf("%s: entry %d is %d %q, capture %d %q", p, i, ids[i], labels[i], wantIDs[i], wantLabels[i])
			}
		}
	}
}

var (
	classRe    = regexp.MustCompile(`class="([^"]+)"`)
	capObjetsH = regexp.MustCompile(`<h2>([^<]+)</h2>`)
)

// TestFabricationObjetsMatchesCapture: the Objets section carries the capture's h2 and the classes of its blocks, and posts to
// fabriquer_objet.html with the capture's fabricable id (284); crafting the map from its four pieces works.
func TestFabricationObjetsMatchesCapture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(capturesDetails, "fabrication.html__id=16"))
	if err != nil {
		t.Fatal(err)
	}
	cap := decodeLatin9(string(raw))
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		for i := 1; i <= 4; i++ {
			s.Inventory["morceau_de_carte_"+strconv.Itoa(i)] = 1
		}
	})
	body := e.get(t, c, "/jeu/fabrication.html?id=16")
	if got, want := capObjetsH.FindStringSubmatch(body)[1], capObjetsH.FindStringSubmatch(cap)[1]; got != want {
		t.Errorf("h2 %q, capture %q", got, want)
	}
	seen := func(src string) map[string]bool {
		out := map[string]bool{}
		for _, m := range classRe.FindAllStringSubmatch(src[strings.Index(src, `<div id="menu-fabrication">`):], -1) {
			out[m[1]] = true
		}
		return out
	}
	got := seen(body)
	for cl := range seen(cap) {
		if cl != "submit" && !got[cl] {
			t.Errorf("class %q of the capture is missing", cl)
		}
	}
	for _, want := range []string{`action="/jeu/fabriquer_objet.html"`, `name="fabricable" value="284"`, `name="quantite"`, `alt="carte au trésor"`, `alt="morceau de carte 3"`, "unité(s)", "0 en stock"} {
		if !strings.Contains(body, want) {
			t.Errorf("Objets lacks %q", want)
		}
	}
	f := e.postTo(t, c, "/jeu/fabriquer_objet.html", "/jeu/fabrication.html?id=16", craftForm("284", "1"))
	if s := e.state(t); s.Inventory["carte_au_tresor"] != 1 || s.Inventory["morceau_de_carte_1"] != 0 {
		t.Errorf("inventory %v", s.Inventory)
	}
	if !strings.Contains(e.get(t, c, "/jeu/fabrication.html?id=16", f), "Vous avez fabriqué 1 unité(s) de carte au trésor") {
		t.Error("craft message not shown")
	}
	// without the pieces: the confirmation is asked, the refusal changes nothing
	f = e.postTo(t, c, "/jeu/fabriquer_objet.html", "/jeu/fabrication.html?id=16", craftForm("284", "1"))
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Error("craft without the pieces accepted")
	}
	if !strings.Contains(e.get(t, c, "/jeu/fabrication.html?id=16"), `onClick="return confirmation();"`) {
		t.Error("no confirmation with the pieces missing")
	}
}

// retroFabClothes is the capture of the Vêtements section with the manuel de couture 1.
const retroFabClothes = "/srv/650km/joueur/pages/2026-11-29T23-00-26-145Z-goto-jeu_fabrication.html_id_15"

// TestFabricationClothesTissu: the Vêtements section carries the h2 of the capture, and the icon of the tissu in the
// ingredient rows, a 60x60 wiki image where the retro has a small icon (objets/7/61507078.gif, not archived), is bounded
// to 25 px so that it does not cover « 0 en stock » and the quantity.
func TestFabricationClothesTissu(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Inventory["manuel_de_couture_1"], s.Inventory["tissu"] = 1, 211 })
	body := e.get(t, c, "/jeu/fabrication.html?id=15")
	if !strings.Contains(body, "<h2>Fabriquer des vêtements en tissu</h2>") {
		t.Error("h2 of the capture missing")
	}
	if b, err := os.ReadFile(retroFabClothes); err == nil && !strings.Contains(string(b), "<h2>Fabriquer des vêtements en tissu</h2>") {
		t.Error("the capture has another h2")
	}
	tissu := regexp.MustCompile(`(?s)<div class="element-unite">\s*<img class="fabrication-img" [^>]*src="/wiki-img/Tissu.gif" alt="tissu"`)
	if !tissu.MatchString(body) {
		t.Fatal("tissu icon not in an ingredient row")
	}
	if !strings.Contains(body, `.element-unite img[src^="/wiki-img/"], .campement-element-sous-unite img[src^="/wiki-img/"] { max-width: 25px; max-height: 25px; }`) {
		t.Error("the wiki icons of the ingredient rows are not bounded")
	}
}
