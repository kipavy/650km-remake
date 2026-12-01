package web

import (
	"html"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

// captured is the directory of the retro captures read by the tests (the menus are compared with the pages themselves).
const (
	capturesDetails = "../../sources/retro/2026-11-28-details/pages/jeu/"
	capturesJeu     = "../../sources/retro/2026-11-28-jeu/pages/jeu/"
)

var menuLinkRe = regexp.MustCompile(`<a href="/jeu/(\w+)\.html\?id=(\d+)">([^<]+)</a>`)

// captureMenu reads the #menu-fabrication entries of a capture (ISO-8859-15, decoded here for the accents).
func captureMenu(t *testing.T, dir, file string) (ids []int, labels []string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	a, b := strings.Index(src, `<div id="menu-fabrication">`), strings.Index(src, `<div id="elements">`)
	if a < 0 || b < a {
		t.Fatalf("%s: no #menu-fabrication", file)
	}
	for _, m := range menuLinkRe.FindAllStringSubmatch(decodeLatin9(src[a:b]), -1) {
		n, _ := strconv.Atoi(m[2])
		ids, labels = append(ids, n), append(labels, m[3])
	}
	return ids, labels
}

// latin9 are the code points of ISO-8859-15 that differ from ISO-8859-1.
var latin9 = map[byte]rune{0xA4: '€', 0xA6: 'Š', 0xA8: 'š', 0xB4: 'Ž', 0xB8: 'ž', 0xBC: 'Œ', 0xBD: 'œ', 0xBE: 'Ÿ'}

func decodeLatin9(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if r, ok := latin9[c]; ok {
			b.WriteRune(r)
		} else {
			b.WriteRune(rune(c))
		}
	}
	return b.String()
}

func countRows(body string) int {
	return strings.Count(body, `class="inventaire-element-gauche"`) + strings.Count(body, `class="inventaire-element-droit"`)
}

// TestInventoryCategoryPages: every ?id= of the captures answers 200 with its own section: the menu of each page is the
// capture's (ids, labels, order), and the section lists exactly the owned objects of its subcategory.
func TestInventoryCategoryPages(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	ct := e.h.(*server).content
	e.setState(t, func(s *game.State) {
		for id := range ct.Resources {
			s.Inventory[id] = 1
		}
		for id := range ct.Items {
			s.Inventory[id] = 1
		}
	})
	captures := map[string]struct{ dir, file string }{
		"inventaire": {capturesDetails, "inventaire.html"}, "artefacts": {capturesDetails, "artefacts.html"},
		"bidouilles": {capturesDetails, "bidouilles.html"}, "equipement": {capturesJeu, "equipement.html"},
	}
	for _, def := range invPages {
		cap, hasMenu := captures[def.Tmpl]
		if hasMenu {
			ids, labels := captureMenu(t, cap.dir, cap.file)
			if len(ids) != len(def.Subs) {
				t.Fatalf("%s: %d entries in the capture, %d in invPages", def.Path, len(ids), len(def.Subs))
			}
			for i, sub := range def.Subs {
				if sub.ID != ids[i] || sub.Label != labels[i] {
					t.Errorf("%s entry %d: %d %q, the capture has %d %q", def.Path, i, sub.ID, sub.Label, ids[i], labels[i])
				}
			}
		} else if len(def.Subs) != 0 {
			t.Errorf("%s has a sub-menu, its capture has none", def.Path)
		}
		urls := map[string]*invSub{def.Path: nil}
		for i := range def.Subs {
			urls[def.Path+"?id="+itoa(def.Subs[i].ID)] = &def.Subs[i]
		}
		if len(def.Subs) > 0 {
			urls[def.Path] = &def.Subs[def.Default]
		}
		for target, sub := range urls {
			body := e.get(t, c, target)
			if hasMenu {
				for _, s := range def.Subs {
					if !strings.Contains(body, `<a href="`+def.Path+`?id=`+itoa(s.ID)+`">`+s.Label+`</a>`) {
						t.Errorf("%s: no menu link %d %s", target, s.ID, s.Label)
					}
				}
			}
			want := 0
			for id := range e.state(t).Inventory {
				p, sb := e.h.(*server).invPageOf(id)
				if p == def && sb == sub {
					want++
					if name := html.EscapeString(e.h.(*server).name(id)); !strings.Contains(body, `alt="`+name+`"`) {
						t.Errorf("%s lacks %q", target, name)
					}
				}
			}
			if got := countRows(body); got != want {
				t.Errorf("%s: %d rows, want %d", target, got, want)
			}
			if sub != nil && want > 0 && !strings.Contains(body, "<h2>"+html.EscapeString(sub.Title)+"</h2>") {
				t.Errorf("%s lacks <h2>%s</h2>", target, sub.Title)
			}
		}
	}
	// the sections that must not be empty with the extracted data
	for _, target := range []string{"/jeu/inventaire.html?id=2", "/jeu/inventaire.html?id=74", "/jeu/inventaire.html?id=58", "/jeu/inventaire.html?id=30",
		"/jeu/artefacts.html?id=8", "/jeu/artefacts.html?id=1", "/jeu/artefacts.html?id=6", "/jeu/bidouilles.html?id=47", "/jeu/bidouilles.html?id=32",
		"/jeu/equipement.html?id=11", "/jeu/equipement.html?id=15", "/jeu/livres.html", "/jeu/outils.html"} {
		if countRows(e.get(t, c, target)) == 0 {
			t.Errorf("%s is empty with a full inventory", target)
		}
	}
	// an unknown id shows the default section, an object of another section is not listed
	if a, b := e.get(t, c, "/jeu/artefacts.html?id=99999"), e.get(t, c, "/jeu/artefacts.html"); countRows(a) != countRows(b) {
		t.Error("unknown ?id= is not the default section")
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// TestEquipmentPageMatchesCapture: the paperdoll has the capture's boxes in order, with their original images (byte for byte).
func TestEquipmentPageMatchesCapture(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	body := e.get(t, c, "/jeu/equipement.html")
	last := -1
	for _, slot := range []string{"tete", "arme", "veste", "bouclier", "maind", "pantalon", "maing", "pieds"} {
		i := strings.Index(body, "/media/7/images/equipement/"+slot+"_grand.gif")
		if i < last || i < 0 {
			t.Errorf("slot %s missing or out of order", slot)
		}
		last = i
		got, err := os.ReadFile("../../assets/media/7/images/equipement/" + slot + "_grand.gif")
		want, err2 := os.ReadFile("../../sources/retro/2026-11-28-jeu/assets/media/7/images/equipement/" + slot + "_grand.gif")
		if err != nil || err2 != nil || string(got) != string(want) {
			t.Errorf("%s_grand.gif is not the captured file", slot)
		}
	}
	for _, want := range []string{`id="equipement-perso"`, `id="attaque-equipement"`, `id="defense-equipement"`, `<a href="/jeu/equipement.html?id=11">Armes</a>`, `<a href="/jeu/equipement.html?id=15">Vêtements</a>`, `id="aequipment" class="active"`} {
		if !strings.Contains(body, want) {
			t.Errorf("equipement.html lacks %q", want)
		}
	}
}

// TestUtiliserLink: « utiliser » is a GET link guarded like action.html; it uses one unit in one transaction.
func TestUtiliserLink(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Inventory["sachet_de_the"], s.Inventory["tube_d_aspirine"] = 3, 2
		s.Vitals[content.Energie] = 20
	})
	body := html.UnescapeString(e.get(t, c, "/jeu/artefacts.html"))
	for _, want := range []string{
		`<a href="/jeu/utiliser.html?id=13">utiliser</a>`, "3 en stock",
		"Un sachet contenant du très bon thé. <br> A usage unique. <br> Energie : +30%",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("artefacts.html lacks %q", want)
		}
	}
	if b := html.UnescapeString(e.get(t, c, "/jeu/artefacts.html?id=1")); !strings.Contains(b, `<a href="/jeu/utiliser.html?id=18">utiliser</a>`) ||
		!strings.Contains(b, "Un tube de petits comprimés de paracétamol. <br> A usage unique. <br> Soigne la fièvre et les infections.") {
		t.Errorf("artefacts.html?id=1 lacks the aspirin as the capture words it:\n%s", b)
	}
	before := e.state(t)
	unchanged := func(what string) {
		t.Helper()
		if after := e.state(t); after.Inventory["sachet_de_the"] != before.Inventory["sachet_de_the"] || after.Vitals[content.Energie] != before.Vitals[content.Energie] {
			t.Errorf("%s changed the state: %v energy %d", what, after.Inventory, after.Vitals[content.Energie])
		}
	}
	// the guard: Sec-Fetch-Site same-origin only
	for _, hdr := range []map[string]string{nil, {"Sec-Fetch-Site": "cross-site"}, {"Sec-Fetch-Site": "same-site"}, {"Sec-Fetch-Site": "none"}} {
		if rec := e.ajaxGet(t, c, "/jeu/utiliser.html?id=13", hdr); rec.Code != http.StatusForbidden {
			t.Errorf("hdr %v: status %d", hdr, rec.Code)
		}
	}
	unchanged("a cross-site link")
	if rec := e.do(t, "POST", "/jeu/utiliser.html", url.Values{"id": {"13"}}, c); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST utiliser: %d", rec.Code)
	}
	// unknown ids: an error in the result block, nothing changed
	for _, id := range []string{"", "abc", "0", "-13", "999999", "13x", "5"} {
		rec := e.ajaxGet(t, c, "/jeu/utiliser.html?id="+id, sameOrigin)
		f := flashCookie(rec)
		if rec.Code != http.StatusSeeOther || f == nil {
			t.Errorf("id %q: status %d", id, rec.Code)
			continue
		}
		if fl, _ := decodeFlash(f.Value); !fl.Error || fl.Messages[0] != "Objet inconnu." {
			t.Errorf("id %q: flash %+v", id, fl)
		}
	}
	unchanged("an unknown id")
	// an object that is not owned: refused
	e.setState(t, func(s *game.State) { delete(s.Inventory, "sachet_de_the") })
	rec := e.ajaxGet(t, c, "/jeu/utiliser.html?id=13", sameOrigin)
	if fl, _ := decodeFlash(flashCookie(rec).Value); !fl.Error {
		t.Error("an item that is not owned was used")
	}
	// the effect: one unit, +30 % energy, back to the section with the message
	e.setState(t, func(s *game.State) { s.Inventory["sachet_de_the"] = 3 })
	rec = e.ajaxGet(t, c, "/jeu/utiliser.html?id=13", sameOrigin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/jeu/artefacts.html?id=8" {
		t.Fatalf("use: status %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
	if s := e.state(t); s.Inventory["sachet_de_the"] != 2 || s.Vitals[content.Energie] != 50 {
		t.Errorf("after the tea: %d sachets, energy %d, want 2 and 50", s.Inventory["sachet_de_the"], s.Vitals[content.Energie])
	}
	if !strings.Contains(e.get(t, c, "/jeu/artefacts.html?id=8", flashCookie(rec)), "Vous utilisez 1 x Sachet de thé.") {
		t.Error("use message not shown")
	}
}

// TestGuaranaText: the inventory words the guarana as the retro shop does (boutique.html:300).
func TestGuaranaText(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Inventory["graines_de_guarana"] = 4 })
	body := html.UnescapeString(e.get(t, c, "/jeu/artefacts.html?id=8"))
	if want := "Energie : +50% (quand son énergie est à 50 % ou moins)"; !strings.Contains(body, want) {
		t.Errorf("artefacts.html lacks %q", want)
	}
	if !strings.Contains(body, "4 en stock") {
		t.Error("no stock")
	}
	// the tea, which has no condition, does not get the note
	e.setState(t, func(s *game.State) { s.Inventory["sachet_de_the"] = 1 })
	if b := html.UnescapeString(e.get(t, c, "/jeu/artefacts.html?id=8")); strings.Count(b, "quand son énergie") != 1 {
		t.Errorf("%d notes, want 1 (the guarana only)", strings.Count(b, "quand son énergie"))
	}
}

// TestEquipReplaces: equipping replaces the item worn in the slot at once, and the old one stays in the inventory.
func TestEquipReplaces(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	ct := e.h.(*server).content
	ct.Items["lance"] = content.Item{ID: "lance", Name: "Lance", Image: "lance.png", Category: "weapon", Subcategory: "armes", Slot: "arme", Attack: 8, Source: "wiki"}
	ct.Items["veste"] = content.Item{ID: "veste", Name: "Veste", Image: "veste.png", Category: "clothing", Subcategory: "vetements", Slot: "corps", Defense: 2, Source: "wiki"}
	e.setState(t, func(s *game.State) {
		s.Inventory["fronde"], s.Inventory["lance"], s.Inventory["veste"], s.Inventory["ficelle"] = 1, 1, 1, 1
	})
	body := e.get(t, c, "/jeu/equipement.html")
	if n := strings.Count(body, `name="equip"`); n != 2 {
		t.Errorf("%d équiper buttons in the weapons section, want 2", n)
	}
	if strings.Contains(body, `value="veste"`) || strings.Contains(body, `value="ficelle"`) {
		t.Error("a garment or a bidouille offered in the weapons section")
	}
	post := func(item, sec string) *http.Cookie {
		return e.postTo(t, c, "/jeu/equipement.html?id="+sec, "/jeu/equipement.html?id="+sec, url.Values{"equip": {item}})
	}
	post("fronde", "11")
	if got := e.state(t).Equipped["arme"]; got != "fronde" {
		t.Fatalf("equipped %q", got)
	}
	f := post("lance", "11")
	s := e.state(t)
	if s.Equipped["arme"] != "lance" || s.Inventory["fronde"] != 1 || s.Inventory["lance"] != 1 {
		t.Errorf("after the swap: equipped %v inventory %v", s.Equipped, s.Inventory)
	}
	if fl, _ := decodeFlash(f.Value); fl.Error || fl.Messages[0] != "Vous équipez : Lance." {
		t.Errorf("flash %+v", fl)
	}
	b := e.get(t, c, "/jeu/equipement.html", f)
	if !strings.Contains(b, `src="/wiki-img/lance.png"`) || !strings.Contains(b, `value="fronde"`) || strings.Contains(b, `value="lance"`) {
		t.Error("the page does not show the lance worn and the fronde offered")
	}
	post("veste", "15") // goes back to the garments section
	if e.state(t).Equipped["corps"] != "veste" || e.state(t).Equipped["arme"] != "lance" {
		t.Errorf("equipped %v", e.state(t).Equipped)
	}
	for _, item := range []string{"ficelle", "inconnu"} {
		f := e.postTo(t, c, "/jeu/equipement.html", "/jeu/equipement.html", url.Values{"equip": {item}})
		if fl, _ := decodeFlash(f.Value); !fl.Error {
			t.Errorf("equip %q accepted", item)
		}
	}
	// ?id= other than a section: the default redirect
	e.postTo(t, c, "/jeu/equipement.html?id=%22%3E", "/jeu/equipement.html", url.Values{"equip": {"lance"}})
}

// TestInventoryPagesNoForbiddenContent: the new pages and their sections carry nothing of what the plan forbids.
func TestInventoryPagesNoForbiddenContent(t *testing.T) {
	forbidden := regexp.MustCompile(`(?i)patreon|stripe|€|nemopointisland|nemo point|dekronia|discord`)
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	ct := e.h.(*server).content
	e.setState(t, func(s *game.State) {
		for id := range ct.Resources {
			s.Inventory[id] = 1
		}
		for id := range ct.Items {
			s.Inventory[id] = 1
		}
		s.AP = 3
	})
	for _, def := range invPages {
		targets := []string{def.Path}
		for _, sub := range def.Subs {
			targets = append(targets, def.Path+"?id="+itoa(sub.ID))
		}
		for _, target := range targets {
			if m := forbidden.FindString(e.get(t, c, target)); m != "" {
				t.Errorf("%s contains %q", target, m)
			}
		}
	}
}

// TestInventoryCoversContent: every object and resource of the real data has a page, and a section when the page has a sub-menu.
func TestInventoryCoversContent(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	s := e.h.(*server)
	for id, it := range s.content.Items {
		if def, sub := s.invPageOf(id); def == nil || (len(def.Subs) > 0 && sub == nil) {
			t.Errorf("item %s (%s/%s) has no page or section", id, it.Category, it.Subcategory)
		}
	}
	for id := range s.content.Resources {
		if def, sub := s.invPageOf(id); def == nil || sub == nil {
			t.Errorf("resource %s has no page or section", id)
		}
	}
}

// TestEquipFromEveryPage: an item with slot « outil » (canne à pêche, objective of levels.yaml; the collet tranchant is
// owned, not equipped, on the retro) is equipped from the page that lists it, whichever it is, through a form whose target and token are filled.
func TestEquipFromEveryPage(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	s := e.h.(*server)
	formRe := regexp.MustCompile(`<form action="([^"]*)" method="post"[^>]*><input type="hidden" name="_csrf" value="([^"]*)" /><button type="submit" name="equip" value="(\w+)"`)
	for _, item := range []string{"canne_a_peche"} {
		def, sub := s.invPageOf(item)
		if def == nil {
			t.Fatalf("%s has no page", item)
		}
		page := def.Path
		if sub != nil {
			page += "?id=" + itoa(sub.ID)
		}
		e.setState(t, func(st *game.State) { st.Inventory[item] = 1; st.Equipped = nil })
		var action, token string
		for _, m := range formRe.FindAllStringSubmatch(e.get(t, c, page), -1) {
			if m[3] == item {
				action, token = html.UnescapeString(m[1]), m[2]
			}
		}
		if action == "" || token == "" {
			t.Fatalf("%s: no équiper form with target and token on %s", item, page)
		}
		rec := e.do(t, "POST", action, url.Values{"_csrf": {token}, "equip": {item}}, c)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != page {
			t.Errorf("%s: POST %s -> %d %q, want 303 %q", item, action, rec.Code, rec.Header().Get("Location"), page)
		}
		if got := e.state(t).Equipped[s.content.Items[item].Slot]; got != item {
			t.Errorf("%s not equipped (%q)", item, got)
		}
	}
	// a forged page name goes to the default return page
	if rec := e.do(t, "POST", "/jeu/equipement.html?p=%22evil&id=1", url.Values{"_csrf": {e.csrf(t, c)}, "equip": {"canne_a_peche"}}, c); rec.Header().Get("Location") != "/jeu/equipement.html" {
		t.Errorf("forged p: Location %q", rec.Header().Get("Location"))
	}
}

// TestUtiliserInComa: in a coma the tea is refused and nothing changes; the pet de lapin leaves the coma.
func TestUtiliserInComa(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	ct := e.h.(*server).content
	e.setState(t, func(s *game.State) { s.Inventory["pet_de_lapin"], s.Inventory["sachet_de_the"] = 1, 2 })
	e.inComa(t, time.Hour)
	before := e.state(t)
	rec := e.ajaxGet(t, c, "/jeu/utiliser.html?id="+itoa(ct.Items["sachet_de_the"].RetroID), sameOrigin)
	if fl, _ := decodeFlash(flashCookie(rec).Value); !fl.Error {
		t.Errorf("tea in a coma accepted: %+v", fl)
	}
	if after := e.state(t); after.Inventory["sachet_de_the"] != 2 || !after.InComa || after.Vitals[content.Energie] != before.Vitals[content.Energie] {
		t.Errorf("tea in a coma changed the state: %v coma %v", after.Inventory, after.InComa)
	}
	rec = e.ajaxGet(t, c, "/jeu/utiliser.html?id="+itoa(ct.Items["pet_de_lapin"].RetroID), sameOrigin)
	if fl, _ := decodeFlash(flashCookie(rec).Value); fl.Error {
		t.Errorf("pet de lapin refused: %+v", fl)
	}
	if after := e.state(t); after.InComa || after.Inventory["pet_de_lapin"] != 0 {
		t.Errorf("pet de lapin: coma %v, %d left", after.InComa, after.Inventory["pet_de_lapin"])
	}
}
