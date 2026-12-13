package web

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"km650/internal/game"
)

var jetonRe = regexp.MustCompile(`var JETON = "([0-9a-f]{64})";`)

// climb posts the climb of presence.html like poster() of the retro script and decodes the JSON answer.
func (e *testEnv) climb(t *testing.T, c *http.Cookie, jeton, sauver string) presenceAnswer {
	t.Helper()
	form := url.Values{"action": {"recuperer"}, "jeton": {jeton}}
	if sauver != "" {
		form.Set("sauver", sauver)
	}
	rec := e.do(t, "POST", "/jeu/presence.html", form, c)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("POST presence.html: %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	var a presenceAnswer
	if err := json.Unmarshal(rec.Body.Bytes(), &a); err != nil {
		t.Fatalf("answer %q: %v", rec.Body.String(), err)
	}
	return a
}

func (e *testEnv) presenceEtat(t *testing.T, c *http.Cookie) presenceState {
	t.Helper()
	var st presenceState
	if err := json.Unmarshal([]byte(e.get(t, c, "/jeu/presence.html?action=etat")), &st); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestPresencePage(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	body := e.get(t, c, "/jeu/presence.html")
	for _, want := range []string{
		`<div id="npi-pr">`, `<h2 id="pr-titre">⛰️ La montagne de la fidélité</h2>`,
		"Une case par jour de présence. Nouvelle journée chaque matin à 6 h (heure de France), minuit au Québec.",
		`<div class="carte" id="pr-carte"><div id="pr-pion" class="pion">`, `id="pr-panneau"`, `id="pr-stats"`, `id="pr-aide"`,
		`"aRecuperer":true`, `"prochaine":1`, `"position":0`, `"serieFlamme":7`, `"prixRachat":300`, `"numero":1`,
		`"image":"/media/7/data/presence/fond_decembre.jpg"`, `"cases":[[10.62,93.18],[17.4,94.04]`, `[55,13.64]]`,
		`{"num":1,"type":"ressource","q":50,"etape":null,"nom":"coquillage","img":"/wiki-img/Coquillage.gif"}`,
		`"etape":"artefact rare","nom":"boussole électronique","img":"/wiki-img/Boussole_%C3%A9lectronique.gif"`,
		`{"num":14,"type":"pa","q":150,"etape":"150 PA","nom":"point d'aventure"`,
		`"etape":"sommet","nom":"boîte de thé"`, "Grimper d\\u2019une case", "Racheter ma s\\u00e9rie", "Grimper sans sauver",
		"un rachat \\u00e0 ' + E.prixRachat + ' PA par jour manqu\\u00e9 (jusqu\\u2019\\u00e0 3 jours).",
		"/media/7/data/presence/pion.png", "IMG + 'trophee.png'", "IMG + 'mi_parcours.png'",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("presence.html lacks %q", want)
		}
	}
	for _, bad := range []string{"joker", "Jokers", "M\\u00e9c\\u00e8nes", "Mécènes", "Fondateurs", "portrait.html", "Crackvignoule", "nemopointisland"} {
		if strings.Contains(body, bad) {
			t.Errorf("presence.html shows %q", bad)
		}
	}
	m := jetonRe.FindStringSubmatch(body)
	if m == nil || m[1] != e.csrf(t, c) {
		t.Fatalf("JETON: %v", m)
	}
	for _, f := range []string{"fond_decembre.jpg", "pion.png", "flamme.png", "mi_parcours.png", "trophee.png", "menu_montagne.png"} {
		if rec := e.do(t, "GET", "/media/7/data/presence/"+f, nil); rec.Code != http.StatusOK {
			t.Errorf("%s: %d", f, rec.Code)
		}
	}
	// the Montagne link and its script on every page
	jouer := e.get(t, c, "/jeu/jouer.html")
	for _, want := range []string{`<li><a id="npi-montagne" href="/jeu/presence.html">Montagne</a></li>`,
		"'/jeu/presence.html?action=etat'", "Ta case du jour t\\u2019attend sur la montagne", "/media/7/data/presence/menu_montagne.png",
		`id="claude-fleches-montagne"`} {
		if !strings.Contains(jouer, want) {
			t.Errorf("jouer.html lacks %q", want)
		}
	}
	if st := e.presenceEtat(t, c); !st.OK || !st.ARecuperer || st.Serie != 0 || len(st.Parcours) != 30 {
		t.Errorf("etat: %+v", st)
	}
}

func TestPresenceClimbHTTP(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	jeton := e.csrf(t, c)
	if a := e.climb(t, c, strings.Repeat("0", 64), "rien"); a.OK || a.Erreur == "" {
		t.Errorf("bad jeton: %+v", a)
	}
	if s := e.state(t); s.Presence != nil {
		t.Fatal("bad jeton: climbed")
	}
	a := e.climb(t, c, jeton, "rien")
	if !a.OK || a.Num != 1 || a.Quantite != 50 || a.Sommet || a.Flamme || a.Etat == nil || a.Etat.ARecuperer || a.Etat.Position != 1 ||
		a.Etat.Serie != 1 || a.Etat.Total != 1 {
		t.Fatalf("climb: %+v %+v", a, a.Etat)
	}
	s := e.state(t)
	if s.Inventory["coquillage"] != 50 || s.Presence.Position != 1 || s.Presence.LastDay != "2026-11-21" {
		t.Errorf("state: %v %+v", s.Inventory, s.Presence)
	}
	if a := e.climb(t, c, jeton, "rien"); a.OK || !a.Deja {
		t.Errorf("second climb: %+v", a)
	}
	if st := e.presenceEtat(t, c); st.ARecuperer || st.Prochaine != 2 {
		t.Errorf("etat after the climb: %+v", st)
	}
	// 5-day streak, then 2026-11-27 and 11-28 missed: the rescue costs 600 PA
	e.setState(t, func(s *game.State) {
		s.Presence.Streak, s.Presence.LastDay, s.AP = 5, "2026-11-26", 650
	})
	e.clock = time.Date(2026, 11, 29, 8, 0, 0, 0, time.UTC) // 9 h in Paris
	c = e.player2(t)
	if st := e.presenceEtat(t, c); !st.ARecuperer || !st.Sauvetage || st.Manques != 2 || st.SerieAvant != 5 || st.Serie != 0 || st.PA != 650 {
		t.Fatalf("rescue: %+v", st)
	}
	a = e.climb(t, c, e.jeton(t, c), "pa") // eight days without eating: a coma, where the page stays open (guess)
	if !a.OK || a.Sauvetage != "600 PA" || a.Num != 2 || a.Etat.Serie != 6 {
		t.Fatalf("buyback: %+v %+v", a, a.Etat)
	}
	if s := e.state(t); s.AP != 50 || s.Inventory["bois"] != 50 {
		t.Errorf("after the buyback: AP %d, %v", s.AP, s.Inventory)
	}
}

// jeton is the JETON of presence.html.
func (e *testEnv) jeton(t *testing.T, c *http.Cookie) string {
	t.Helper()
	m := jetonRe.FindStringSubmatch(e.get(t, c, "/jeu/presence.html"))
	if m == nil {
		t.Fatal("no JETON on presence.html")
	}
	return m[1]
}

// player2 logs Robinson in again (the session of player may have expired when the clock moved).
func (e *testEnv) player2(t *testing.T) *http.Cookie {
	t.Helper()
	c := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	if c == nil {
		t.Fatal("no session cookie")
	}
	return c
}
