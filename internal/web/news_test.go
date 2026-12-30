package web

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"km650/internal/game"
)

// The news page, and the « Nouveau » badge that leaves once the last news is read.
func TestNewsPage(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	badge := func() bool {
		body := e.get(t, c, "/jeu/jouer.html")
		if !strings.Contains(body, `<a id="mma1" href="/jeu/accueil.html"><i>News</i>`) {
			t.Fatal("no News link")
		}
		return strings.Contains(body, ">Nouveau</span></a>")
	}
	if !badge() {
		t.Error("no badge before reading")
	}
	body := e.get(t, c, "/jeu/accueil.html")
	for _, want := range []string{`<div id="npi-news">`, `<span class="etiquette">NEWS DU JEU</span>`, "J&#39;ai lu, retour au jeu", "/jeu/news-lue.jsp?id="} {
		if !strings.Contains(body, want) && !strings.Contains(body, strings.ReplaceAll(want, "&#39;", "'")) {
			t.Errorf("accueil.html lacks %q", want)
		}
	}
	for _, bad := range []string{"discord", "Discord", "nemopointisland", "Patreon"} {
		if strings.Contains(body, bad) {
			t.Errorf("accueil.html shows %q", bad)
		}
	}
	if rec := e.ajaxGet(t, c, "/jeu/news-lue.jsp?id=17", map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Errorf("cross-site: %d", rec.Code)
	}
	e.ajaxGet(t, c, "/jeu/news-lue.jsp?id=179999", sameOrigin)
	if !badge() {
		t.Error("an unknown news counts as read")
	}
	if rec := e.ajaxGet(t, c, "/jeu/news-lue.jsp?id=17", sameOrigin); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/jeu/jouer.html" {
		t.Errorf("read: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if badge() {
		t.Error("badge after reading")
	}
}

// The friends objective of the shown level 7, with a friend or without: lines of the retro.
func TestFriendsObjectivePage(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c, a := e.robinson(t)
	_, b := e.survivor(t, "Vendredi")
	e.stateOf(t, a, func(s *game.State) { s.Level = 8 })
	body := flat(e.get(t, c, "/jeu/objectifs.html"))
	if !strings.Contains(body, "Posséder 3 ami(s).") || !strings.Contains(body, "Vous pouvez trouver des amis en faisant un appel à l'aide sur les sites de crash.") {
		t.Errorf("friends card: %s", body)
	}
	done := strings.Count(body, "Bravo vous avez rempli cet objectif.")
	e.friends(t, a, b) // the only other survivor of the server
	if got := strings.Count(flat(e.get(t, c, "/jeu/objectifs.html")), "Bravo vous avez rempli cet objectif."); got != done+1 {
		t.Errorf("filled objectives %d -> %d", done, got)
	}
}

// The news stay open during a coma; « retour au jeu » then goes on to the coma.
func TestNewsInComa(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.InComa, s.ComaUntil = true, e.clock.Add(time.Hour) })
	if rec := e.ajaxGet(t, c, "/jeu/jouer.html", sameOrigin); rec.Header().Get("Location") != comaPage {
		t.Errorf("not in a coma: %d", rec.Code)
	}
	if body := e.get(t, c, "/jeu/accueil.html"); !strings.Contains(body, `<div id="npi-news">`) {
		t.Error("no news")
	}
}
