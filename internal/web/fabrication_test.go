package web

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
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
	if !strings.Contains(e.get(t, c, "/jeu/fabrication.html?id=16", f), "Vous avez fabriqué <b>1 unité(s) de carte au trésor</b>") {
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

// The Armes and Bidouilles sections (2026-12-01) with livre d'armes 1 and manuel de survie 1, and the crafts of the same
// day: 15 ficelles refused with 95 feuilles, 5 hameçons built with their ficelles (95 -> 45 feuilles, 51 -> 26 os).
const (
	retroFabArmes      = "/srv/650km/joueur/pages/crawl-jeu_fabrication.html__id=11"
	retroFabBidouilles = "/srv/650km/joueur/pages/crawl-jeu_fabrication.html__id=12"
	retroCraftRefused  = "/srv/650km/joueur/pages/2026-12-01T17-31-39-938Z-craft-25"
	retroCraftHamecons = "/srv/650km/joueur/pages/2026-12-01T17-32-07-190Z-craft-30"
)

var (
	fabFormRe   = regexp.MustCompile(`(?s)<input type="submit" class="submit" value="fabriquer"( onClick="return confirmation\(\);")?\s*/>.*?name="fabricable" value="(\d+)"`)
	fabElemRe   = regexp.MustCompile(`(?s)<div class="element-unite">.*?alt="([^"]+)" title=""\s*/?>(\d+)`)
	fabRecipeRe = regexp.MustCompile(`(?s)<div class="fabrication-element-(?:gauche|droit)">(.*?)<div class="presentation-element">`)
	spacesRe    = regexp.MustCompile(`\s+`)
)

// fabPage is what a fabrication page shows, one line per recipe: the h2 of its section, its fabricable id, whether it asks
// for the confirmation and its ingredients (sorted: the retro order, neither alphabetical nor by object id, is not
// modelled). keep, when not nil, limits it to those fabricable ids.
func fabPage(src string, keep map[string]bool) (recipes []string) {
	for _, sec := range strings.Split(src, `<div class="fabrication">`)[1:] {
		h := capObjetsH.FindStringSubmatch(sec)
		if h == nil {
			continue
		}
		for _, r := range fabRecipeRe.FindAllStringSubmatch(sec, -1) {
			f := fabFormRe.FindStringSubmatch(r[1])
			if f == nil || (keep != nil && !keep[f[2]]) {
				continue
			}
			var ins []string
			for _, m := range fabElemRe.FindAllStringSubmatch(r[1], -1) {
				ins = append(ins, html.UnescapeString(m[1])+" "+m[2])
			}
			sort.Strings(ins)
			recipes = append(recipes, html.UnescapeString(h[1])+": "+f[2]+" confirm="+strconv.FormatBool(f[1] != "")+" "+strings.Join(ins, ", "))
		}
	}
	return recipes
}

// TestFabricationArmesBidouillesMatchCaptures: every recipe of the captured Armes and Bidouilles pages is on ours, with the
// same section, fabricable id and quantities (the player of the captures goes up, their stock and books are not fixed: the
// confirmations are not compared); the refusal and the craft message are the retro's.
func TestFabricationArmesBidouillesMatchCaptures(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		for id, it := range e.h.(*server).content.Items {
			if it.Category == "book" {
				s.Inventory[id] = 1
			}
		}
	})
	plain := func(lines []string) []string {
		for i := range lines {
			lines[i] = strings.NewReplacer(" confirm=true", "", " confirm=false", "").Replace(lines[i])
		}
		return lines
	}
	for page, capture := range map[string]string{"/jeu/fabrication.html?id=11": retroFabArmes, "/jeu/fabrication.html?id=12": retroFabBidouilles} {
		raw, err := os.ReadFile(capture)
		if err != nil {
			t.Skip("captures of joueur/pages absent")
		}
		want := plain(fabPage(decodeLatin9(string(raw)), nil))
		got := plain(fabPage(e.get(t, c, page), nil))
		if len(want) < 2 {
			t.Errorf("%s: %d recipes in the capture", page, len(want))
		}
		for _, w := range want {
			if strings.Contains(w, ": 762 ") {
				continue // the fronde à neige belongs to the season of Nowel
			}
			if !slices.Contains(got, w) {
				t.Errorf("%s lacks %q", page, w)
			}
		}
	}
	e.setState(t, func(s *game.State) { s.Inventory["feuille"], s.Inventory["os"] = 95, 51 })
	f := e.postTo(t, c, "/jeu/fabriquer_objet.html", ficelleSection, craftForm("25", "15"))
	body := e.get(t, c, ficelleSection, f)
	if !strings.Contains(body, `<div id="message-erreur"><b>Erreur : </b> Vous ne possédez pas les ressources requises.`) {
		t.Error("refusal of craft-25 not shown")
	}
	if raw, err := os.ReadFile(retroCraftRefused); err == nil && !strings.Contains(spacesRe.ReplaceAllString(string(raw), " "), `<div id="message-erreur"> <b>Erreur : </b> Vous ne possédez pas les ressources requises.`) {
		t.Error("the capture has another refusal")
	}
	if s := e.state(t); s.Inventory["feuille"] != 95 || s.Inventory["ficelle"] != 0 {
		t.Errorf("refusal changed the inventory: %v", s.Inventory)
	}
	f = e.postTo(t, c, "/jeu/fabriquer_objet.html", ficelleSection, craftForm("30", "5"))
	if s := e.state(t); s.Inventory["hamecon"] != 5 || s.Inventory["feuille"] != 45 || s.Inventory["os"] != 26 || s.Inventory["ficelle"] != 0 {
		t.Errorf("5 hameçons: %v", s.Inventory)
	}
	msg := `<div id="message-information">Vous avez fabriqué <b>5 unité(s) de hameçon</b></div>`
	if !strings.Contains(e.get(t, c, ficelleSection, f), msg) {
		t.Error("craft message of craft-30 not shown")
	}
	if raw, err := os.ReadFile(retroCraftHamecons); err == nil && !strings.Contains(spacesRe.ReplaceAllString(string(raw), ""), spacesRe.ReplaceAllString(msg, "")) {
		t.Error("the capture has another craft message")
	}
}
