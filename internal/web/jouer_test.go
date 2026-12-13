package web

import (
	"html"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
)

var idRe = regexp.MustCompile(`\bid="([^"]+)"`)

// ids lists the id attributes of a page in document order.
func ids(page string) []string {
	var out []string
	for _, m := range idRe.FindAllStringSubmatch(page, -1) {
		out = append(out, m[1])
	}
	return out
}

// orderedIDs reports the first id of want that is missing or out of order in have.
func orderedIDs(have, want []string) (string, bool) {
	i := 0
	for _, w := range want {
		for i < len(have) && have[i] != w {
			i++
		}
		if i == len(have) {
			return w, false
		}
		i++
	}
	return "", true
}

// jouerIDs is the skeleton of [J]jouer.html (blocs of the game page, in document order).
var jouerIDs = []string{
	"jouer-top", "deplacer-stats-maladie", "deplacement", "deplacement-fleche",
	"d36", "d37", "d38", "d40", "deplacement-case", "d39", "d41", "d42", "d43",
	"deplacement-texte", "meteo",
	"stats-joueur", "info-joueur", "info-joueur-nom", "info-joueur-ile", "info-joueur-nom-ile",
	"stats-energie", "energie-texte", "icone-energie", "energie-barre", "energie",
	"etat-sante", "survivant-sante", "icone-sante", "survivant-faim", "icone-faim",
	"survivant-hygiene", "icone-hygiene", "survivant-soif", "icone-soif", "maladie",
	"inventaire-joueur", "inventaire-attaque", "inventaire-tete", "inventaire-defense", "inventaire-arme",
	"inventaire-torse", "inventaire-bouclier", "inventaire-main-droite", "inventaire-jambes",
	"inventaire-main-gauche", "inventaire-bottes",
	"jouer-bottom", "actions", "actions-environnement", "actions-objet",
	"resultat", "loading", "bloc-resultat-message",
	"jouer-middle", "objectifs", "manger", "seNourrir", "manger-icone", "manger-champs", "icone-coquillage",
	"icone-fruit", "icone-poisson", "icone-viande",
}

// ourIDs are the ids of jouer.html that the capture of jouer.html does not have: the layout's banner image, the result
// markup of the newer pages (resultat-texte), the error box and the no-JS fallback (guess), and the Montagne link and
// its script, added to the retro after the capture of jouer.html (presence-2026-12-13.html).
var ourIDs = map[string]bool{"banniereimg": true, "resultat-texte": true, "message": true, "message-erreur": true, "repli-sans-js": true, "icone-maladie": true,
	"npi-montagne": true, "claude-fleches-montagne": true}

func TestJouerMarkupMatchesCapture(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	body := e.get(t, c, "/jeu/jouer.html")

	have := ids(body)
	if miss, ok := orderedIDs(have, jouerIDs); !ok {
		t.Errorf("jouer.html: id %q missing or out of order", miss)
	}
	// every id above is one of the capture
	captured := map[string]bool{}
	for _, id := range ids(capturedJouer(t)) {
		captured[id] = true
	}
	for _, id := range jouerIDs {
		if !captured[id] {
			t.Errorf("test lists %q, which the capture does not have", id)
		}
	}
	// the jouer-top ids of the remake are all in the capture, apart from the mini-map and the layout
	for _, id := range have {
		if strings.HasPrefix(id, "icone-inventaire-") || id == "position-actuelle" || id == "image-campement" {
			continue
		}
		if !captured[id] && !ourIDs[id] && !regexp.MustCompile(`^\d+$`).MatchString(id) {
			t.Errorf("jouer.html has id %q, absent from the capture", id)
		}
	}

	// the arrows are links to #, labelled like the capture
	for id, label := range map[string]string{"d36": "Nord-Ouest", "d37": "Nord", "d38": "Nord-Est", "d40": "Ouest", "d39": "Est", "d41": "Sud-Ouest", "d42": "Sud", "d43": "Sud-Est"} {
		if want := `<a id="` + id + `" href="#"><i>` + label + `</i></a>`; !strings.Contains(body, want) {
			t.Errorf("jouer.html lacks %s", want)
		}
	}
	if !strings.Contains(body, `alt="case" width="70" height="70"`) {
		t.Error("deplacement-case image lacks the 70x70 case")
	}
	// terrain name, then the cell as in "Site de crash <br/>(B-3)"
	if !regexp.MustCompile(`(?s)id="deplacement-texte">\s*\S[^<]*<br ?/>\(\w-\d\)`).MatchString(body) {
		t.Error("deplacement-texte is not `<name><br/>(X-n)`")
	}
	// energy label without accent, objectives legend without refresh link, 4 eating fields always
	for _, want := range []string{`<div id="icone-energie"></div><p>Energie</p>`, `<legend>Actions disponibles</legend>`, `<legend>Se nourrir</legend>`,
		`method="post" id="seNourrir" action="/jeu/se_nourrir.html"`, `name="coquillages" type="text"`, `name="fruits" type="text"`,
		`name="poissons" type="text"`, `name="viandes" type="text"`, `id="bloc-resultat-message"`} {
		if !strings.Contains(body, want) {
			t.Errorf("jouer.html lacks %q", want)
		}
	}
	for _, bad := range []string{"Actualiser", "refreshObjectif", "position-texte", "petite-barre-image-barre\"><span", "id=\"equipement\""} {
		if strings.Contains(body, bad) {
			t.Errorf("jouer.html still has %q", bad)
		}
	}
	// the first level shows as « Niveau 0 »
	if !strings.Contains(body, "Niveau 0 - Objectifs restants") {
		t.Error("objectives legend is not « Niveau 0 - Objectifs restants »")
	}
	// the explanatory alerts of the gauges
	e.setState(t, func(s *game.State) {
		for _, v := range []content.Vital{content.Sante, content.Faim, content.Hygiene, content.Soif} {
			s.Vitals[v] = 50
		}
	})
	body = e.get(t, c, "/jeu/jouer.html")
	for _, want := range []string{"alert('Vous avez 50% de santé.", "alert('Votre niveau de faim est de 50%.", "alert('Votre hygiène est de 50%.", "alert('Votre niveau de soif est de 50%."} {
		if !strings.Contains(html.UnescapeString(body), want) {
			t.Errorf("jouer.html lacks the alert %q", want)
		}
	}
}

// TestJouerActionLinks checks the action icons: a#<retro id> with the 60x60 icon and the tooltip call.
func TestJouerActionLinks(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	st := e.state(t)
	data, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	var want []content.Action
	for _, a := range game.Available(st, data, config.Default(), fixedNow) {
		if a.Kind != "move" && !a.CampOnly && a.Kind != "nap" && a.Kind != "trap_place" { // camp actions: campement.html; traps: none owned
			want = append(want, a)
		}
	}
	sort.SliceStable(want, func(i, j int) bool { return actionSortKey(want[i].Name) < actionSortKey(want[j].Name) }) // by name, as the retro
	var wantIDs []int
	for _, a := range want {
		wantIDs = append(wantIDs, a.RetroID)
	}
	body := e.get(t, c, "/jeu/jouer.html")
	links := regexp.MustCompile(`<div class="action-icone"><a id="(\d+)" href="#">`).FindAllStringSubmatch(body, -1)
	if len(links) == 0 || len(links) != len(wantIDs) {
		t.Fatalf("%d action links, want %d", len(links), len(wantIDs))
	}
	for i, m := range links {
		if m[1] != strconv.Itoa(wantIDs[i]) {
			t.Errorf("action link %d is a#%s, want a#%d", i, m[1], wantIDs[i])
		}
	}
	if !strings.Contains(body, `onMouseOver="affiche('','`) || !strings.Contains(body, `width="60" height="60"`) {
		t.Error("action icons lack the infobulle or the 60x60 size")
	}
	// the POST action route is gone: no form posts to it, and no fallback for players without JavaScript
	if strings.Contains(body, `action="/jeu/action.html"`) || strings.Contains(body, "repli-sans-js") {
		t.Error("jouer.html still has the POST action forms")
	}
}

func TestEnergyBarWidths(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	// the energy bar and the small ones share the thresholds of vitalLevel: > 75 verte, > 50 jaune, > 25 orange, else rouge
	for _, tc := range []struct {
		energy, vital   int
		w240, w160      string
		eColour, colour string
	}{
		{100, 100, "240.0", "160.0", "verte", "verte"},
		{76, 76, "182.4", "121.6", "verte", "verte"},
		{75, 75, "180.0", "120.0", "jaune", "jaune"},
		{51, 51, "122.4", "81.6", "jaune", "jaune"},
		{50, 50, "120.0", "80.0", "orange", "orange"},
		{26, 26, "62.4", "41.6", "orange", "orange"},
		{25, 25, "60.0", "40.0", "rouge", "rouge"},
		{10, 20, "24.0", "32.0", "rouge", "rouge"},
		{50, 60, "120.0", "96.0", "orange", "jaune"},
	} {
		e.setState(t, func(s *game.State) {
			for _, v := range []content.Vital{content.Sante, content.Faim, content.Hygiene, content.Soif} {
				s.Vitals[v] = tc.vital
			}
			s.Vitals[content.Energie] = tc.energy
		})
		body := e.get(t, c, "/jeu/jouer.html")
		if want := `barre_etat_` + tc.eColour + `_02.gif" height="14" width="` + tc.w240 + `"`; !strings.Contains(body, want) {
			t.Errorf("energy %d: lacks %s", tc.energy, want)
		}
		want := `barre_etat_` + tc.colour + `_02.gif" width="` + tc.w160 + `" height="14"`
		if n := strings.Count(body, want); n != 4 {
			t.Errorf("vitals %d: %d small bars match %s, want 4", tc.vital, n, want)
		}
		if !strings.Contains(body, `<p id="energie">`+strconv.Itoa(tc.energy)+` %</p>`) {
			t.Errorf("energy %d: lacks <p id=\"energie\">", tc.energy)
		}
		for _, f := range []string{"01", "03"} {
			if !strings.Contains(body, `barre_etat_`+tc.colour+`_`+f+`.gif" width="5" height="14"`) {
				t.Errorf("vitals %d: lacks the %s end of the %s bar", tc.vital, f, tc.colour)
			}
			if !strings.Contains(body, `barre_etat_`+tc.eColour+`_`+f+`.gif" width="5" height="14"`) {
				t.Errorf("energy %d: lacks the %s end of the %s bar", tc.energy, f, tc.eColour)
			}
		}
	}
	// the three images of every colour exist
	for _, col := range []string{"verte", "jaune", "orange", "rouge"} {
		for _, n := range []string{"01", "02", "03"} {
			if rec := e.do(t, "GET", "/media/7/images/barre_etat_"+col+"_"+n+".gif", nil); rec.Code != 200 {
				t.Errorf("barre_etat_%s_%s.gif: status %d", col, n, rec.Code)
			}
		}
	}
	// mixed: santé 50 shows 80, as in the capture
	e.setState(t, func(s *game.State) { s.Vitals[content.Sante], s.Vitals[content.Energie] = 50, 50 })
	body := e.get(t, c, "/jeu/jouer.html")
	i := strings.Index(body, `id="survivant-sante"`)
	if i < 0 || !strings.Contains(body[i:i+1500], `width="80.0" height="14"`) {
		t.Error("santé 50 % is not 80 px wide")
	}
}

func TestSeNourrirPost(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Inventory["fruits_et_legumes"], s.Inventory["viande"] = 5, 1
		s.Vitals[content.Faim], s.Vitals[content.Soif] = 50, 50
	})
	full := func(kv ...string) url.Values {
		f := url.Values{"coquillages": {""}, "fruits": {""}, "poissons": {""}, "viandes": {""}}
		for i := 0; i < len(kv); i += 2 {
			f.Set(kv[i], kv[i+1])
		}
		return f
	}
	var last *http.Cookie
	flashOf := func(t *testing.T, form url.Values) flash {
		t.Helper()
		last = e.postTo(t, c, "/jeu/se_nourrir.html", "/jeu/jouer.html", form)
		f, ok := decodeFlash(last.Value)
		if !ok {
			t.Fatal("undecodable flash")
		}
		return f
	}

	// the stock is shown above the fields
	if body := e.get(t, c, "/jeu/jouer.html"); !regexp.MustCompile(`(?s)id="icone-fruit".*?5\s*<br />\s*<input name="fruits"`).MatchString(body) {
		t.Error("fruit stock not shown above its field")
	}

	f := flashOf(t, full("fruits", "2"))
	if f.Error || len(f.Messages) != 1 || f.Messages[0] != "Vos caractéristiques ont été modifiées : Faim : 2 Soif : 2" {
		t.Errorf("flash = %+v", f)
	}
	st := e.state(t)
	if st.Inventory["fruits_et_legumes"] != 3 || st.Inventory["viande"] != 1 || st.Vitals[content.Faim] != 52 || st.Vitals[content.Soif] != 52 {
		t.Errorf("inventory %v, vitals %v", st.Inventory, st.Vitals)
	}
	if body := e.get(t, c, "/jeu/jouer.html", last); !strings.Contains(body, `<div id="resultat-texte">Vos caractéristiques ont été modifiées : Faim : 2 Soif : 2</div>`) {
		t.Error("result not shown in #resultat-texte")
	}

	// several kinds at once: the changes are listed in the order of the gauges
	f = flashOf(t, full("fruits", "1", "viandes", "1"))
	if want := "Vos caractéristiques ont été modifiées : Santé : 2 Faim : 6 Hygiène : -2 Soif : 1"; len(f.Messages) != 1 || f.Messages[0] != want {
		t.Errorf("flash = %+v, want %q", f, want)
	}

	// refusals leave the state alone
	before := e.state(t)
	for name, form := range map[string]url.Values{
		"unknown field": full("bananes", "1"),
		"missing field": {"fruits": {"1"}},
		"not a number":  full("fruits", "abc"),
		"negative":      full("fruits", "-1"),
		"too many":      full("fruits", "99"),
		"nothing":       full(),
	} {
		f := flashOf(t, form)
		if !f.Error {
			t.Errorf("%s: not refused (%+v)", name, f)
		}
	}
	after := e.state(t)
	if after.Inventory["fruits_et_legumes"] != before.Inventory["fruits_et_legumes"] || after.Vitals[content.Faim] != before.Vitals[content.Faim] {
		t.Errorf("refused posts changed the state: %v -> %v", before.Inventory, after.Inventory)
	}

	// without a token the post is refused
	rec := e.do(t, "POST", "/jeu/se_nourrir.html", full("fruits", "1"), c)
	if rec.Header().Get("Location") != "/jeu/jouer.html" || e.state(t).Inventory["fruits_et_legumes"] != before.Inventory["fruits_et_legumes"] {
		t.Error("post without _csrf was accepted")
	}
}

// TestJouerLevelUpButton: the objectives only list what is left, and show objectif_passeniveau.jpg once all are done
// (12-02-44-*-apres of the autonomous player); the button posts to /jeu/niveau_suivant.html and comes back to jouer.
func TestJouerLevelUpButton(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/jouer.html")
	if strings.Contains(body, "objectif_passeniveau.jpg") || !strings.Contains(body, "Objectifs restants") {
		t.Error("level-up button shown before the objectives are done")
	}
	e.setState(t, func(s *game.State) { s.Inventory["feuille"] = 5 })
	body = e.get(t, c, "/jeu/jouer.html")
	if !strings.Contains(body, `action="/jeu/niveau_suivant.html"`) || !strings.Contains(body, `src="/media/7/images/objectif_passeniveau.jpg"`) || strings.Contains(body, "Objectifs restants") {
		t.Error("level-up button missing once the objectives are done")
	}
	// the real form: a <button> sends nothing but the token (an <input type="image"> would add x and y, which are refused)
	form := body[strings.Index(body, `action="/jeu/niveau_suivant.html"`):]
	form = form[:strings.Index(form, "</form>")]
	if strings.Contains(form, `type="image"`) || !strings.Contains(form, `<button type="submit"`) || !strings.Contains(form, "objectif_passeniveau.jpg") {
		t.Errorf("level-up form is not a <button> around the image:\n%s", form)
	}
	f := e.postTo(t, c, "/jeu/niveau_suivant.html", "/jeu/objectifs.html", url.Values{})
	if fl, _ := decodeFlash(f.Value); fl.Error || e.state(t).Level != 2 {
		t.Errorf("level-up refused or not done (level %d)", e.state(t).Level)
	}
	if page := e.get(t, c, "/jeu/objectifs.html", f); !strings.Contains(page, "Bravo, vous avez passé un niveau !") || !strings.Contains(page, "<b>niveau 1</b>") {
		t.Error("the objectives page does not show the new level after the passage")
	}
	if !strings.Contains(e.get(t, c, "/jeu/jouer.html"), "Niveau 1 - Objectifs restants") {
		t.Error("the second level is not shown as « Niveau 1 »")
	}
}

// TestMiniMapClassesExistInCSS: the class <Île>-<Case> of every island of the data has its sprite rule in carte.css.
func TestMiniMapClassesExistInCSS(t *testing.T) {
	css, err := os.ReadFile("../../assets/media/7/css/carte/carte.css")
	if err != nil {
		t.Fatal(err)
	}
	data, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	for _, is := range data.Islands {
		for row := 0; row < 9; row++ {
			for col := 0; col < 9; col++ {
				if sel := "." + is.Name + "-" + content.CellLabel(row, col) + " "; !strings.Contains(string(css), sel) {
					t.Fatalf("carte.css has no rule %q", sel)
				}
			}
		}
	}
}
