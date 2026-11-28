package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

func (e *testEnv) inComa(t *testing.T, left time.Duration) {
	t.Helper()
	e.setState(t, func(s *game.State) {
		s.InComa = true
		s.ComaUntil = e.clock.Add(left)
		s.Vitals[content.Energie] = 0
	})
}

// TestComaRedirectsEverywhere: during a coma every /jeu/ page but the shop (and the XHR routes) goes to coma.html with a 302.
func TestComaRedirectsEverywhere(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.inComa(t, time.Hour)
	pages := []string{"jouer", "inventaire", "fabrication", "campement", "aptitudes", "carte", "objectifs", "artefacts", "livres", "equipement", "bidouilles", "outils", "objets_quete", "actionner", "fabriquer_campement"}
	pages = append(pages, bientotPages...)
	for _, p := range pages {
		rec := e.do(t, "GET", "/jeu/"+p+".html", nil, c)
		if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/jeu/coma.html" {
			t.Errorf("%s: status %d, Location %q, want 302 /jeu/coma.html", p, rec.Code, rec.Header().Get("Location"))
		}
	}
	for _, p := range []string{"boutique", "coma"} {
		if rec := e.do(t, "GET", "/jeu/"+p+".html", nil, c); rec.Code != http.StatusOK {
			t.Errorf("%s: status %d, want 200", p, rec.Code)
		}
	}
	// the XHR routes keep answering: ajax.js reloads jouer.html itself
	if r := e.ajaxID(t, c, "37"); len(r.Blocks) != 2 || !strings.Contains(r.Blocks[1], "true") {
		t.Errorf("action.html in a coma: %q", r.Raw)
	}
	if rec := e.ajaxGet(t, c, "/jeu/refresh_objectif.html", sameOrigin); rec.Code != http.StatusOK {
		t.Errorf("refresh_objectif: status %d", rec.Code)
	}
	// out of the coma, coma.html goes back to the game
	e.setState(t, func(s *game.State) { s.InComa = false })
	if rec := e.do(t, "GET", "/jeu/coma.html", nil, c); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/jeu/jouer.html" {
		t.Errorf("coma.html outside a coma: %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

// TestComaPage: the texts of [C]coma.html:268-309, then the exit link once the delay is over.
func TestComaPage(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.inComa(t, 30*time.Minute)
	body := e.get(t, c, "/jeu/coma.html")
	text := flat(body)
	for _, want := range []string{
		"Coma", "Vous êtes dans le coma suite à une attaque puissante ou à une maladie. La durée du coma est d'une heure.",
		"Quand vous vous réveillerez, vous aurez les statistiques suivantes:",
		"Energie: 100% | Santé: 50% | Faim: 50% | Soif: 50% | Hygiène: 50%",
		"De plus, votre coma ne vous aura fait perdre aucune ressource", "Avancement de la phase de réveil",
		"Vous pourrez sortir du coma dans 30 minutes",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("coma.html lacks %q", want)
		}
	}
	if strings.Contains(body, "/jeu/sortir_coma.html") || !strings.Contains(body, "/media/7/images/combat_mort_joueur.gif") || !strings.Contains(body, "clic_carte.jpg") {
		t.Error("exit link before the delay, or images missing")
	}
	e.clock = e.clock.Add(31 * time.Minute)
	body = e.get(t, c, "/jeu/coma.html")
	if !strings.Contains(body, "<b>Vous pouvez à présent sortir du coma</b>") || !strings.Contains(body, `<a href="/jeu/sortir_coma.html">`) || !strings.Contains(body, "/media/7/images/sortir_coma.jpg") {
		t.Error("exit link missing once the delay is over")
	}
}

// TestSortirComaTooEarly: before the end of the delay nothing changes and the page shows the time left.
func TestSortirComaTooEarly(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.inComa(t, 20*time.Minute)
	rec := e.ajaxGet(t, c, "/jeu/sortir_coma.html", sameOrigin)
	if rec.Code != http.StatusOK || !strings.Contains(flat(rec.Body.String()), "Vous pourrez sortir du coma dans 20 minutes") {
		t.Fatalf("status %d: %s", rec.Code, flat(rec.Body.String()))
	}
	if s := e.state(t); !s.InComa || s.Vitals[content.Energie] != 0 {
		t.Errorf("state changed: coma %v, energy %d", s.InComa, s.Vitals[content.Energie])
	}
	// a GET that changes the state: same guard as the AJAX
	e.clock = e.clock.Add(time.Hour)
	for _, hdr := range []map[string]string{nil, {"Sec-Fetch-Site": "cross-site"}, {"Sec-Fetch-Site": "none"}} {
		if rec := e.ajaxGet(t, c, "/jeu/sortir_coma.html", hdr); rec.Code != http.StatusForbidden {
			t.Errorf("hdr %v: status %d", hdr, rec.Code)
		}
	}
	if !e.state(t).InComa {
		t.Fatal("a refused request woke the player")
	}
	rec = e.ajaxGet(t, c, "/jeu/sortir_coma.html", sameOrigin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/jeu/jouer.html" {
		t.Fatalf("exit: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if s := e.state(t); s.InComa || s.Vitals[content.Energie] != 100 || s.Vitals[content.Sante] != 50 {
		t.Errorf("after the exit: coma %v, energy %d, health %d", s.InComa, s.Vitals[content.Energie], s.Vitals[content.Sante])
	}
	if rec := e.ajaxGet(t, c, "/jeu/sortir_coma.html", sameOrigin); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/jeu/jouer.html" {
		t.Errorf("exit outside a coma: %d", rec.Code)
	}
}
