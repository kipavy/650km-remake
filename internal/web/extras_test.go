package web

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

// ticketsEnv is the mini data set with the three games of data/tickets.yaml; the stèle always gives 10 PA.
func ticketsEnv(t *testing.T) *testEnv {
	t.Helper()
	return newEnvWith(t, "../../assets", "../content/testdata/mini", nil, func(c *content.Content) {
		c.Tickets = content.Tickets{Games: []content.TicketGame{
			{ID: "grattageRessource", Name: "Le coffre d'abondance.", Subtitle: "(ressources)", Alt: "Gratter pour Ressources", Source: "retro",
				Prizes: []content.TicketPrize{{Weight: 1, Source: "guess"}}},
			{ID: "grattageSachet", Name: "Le thé ça gratte !", Subtitle: "(sachets de thé)", Alt: "Gratter pour Sachets de Thé", Source: "retro",
				Prizes: []content.TicketPrize{{Weight: 1, Source: "wiki"}}},
			{ID: "grattageAventure", Name: "La stèle des aventuriers !", Subtitle: "(points d'aventure)", Alt: "Gratter pour Points d'Aventure", Source: "retro",
				Prizes: []content.TicketPrize{{Weight: 1, AP: 10, Source: "wiki"}}},
		}}
	})
}

func (e *testEnv) scratch(t *testing.T, c *http.Cookie, minijeu string, hdr map[string]string) *http.Response {
	t.Helper()
	return e.ajaxGet(t, c, "/jeu/gratter_ticket.html?minijeu="+minijeu, hdr).Result()
}

func TestExtrasMarkup(t *testing.T) {
	e := ticketsEnv(t)
	c := e.player(t)
	body := e.get(t, c, "/jeu/extras.html")
	for _, want := range []string{
		"<h2>Tickets à gratter</h2>", `<div class="souligne"></div>`, `id="extras-texte-jeux"`, "<b>une fois par jour</b>",
		`class="infos_minijeu_gauche"`, `<p class="soustitre">(ressources)</p>`, `id="minijeu"`, `class="infos_minijeu_droite"`,
		`<p class="titre">Parties Restantes:</p>`, `<p class="normal">1</p>`,
		`href="/jeu/gratter_ticket.html?minijeu=grattageRessource"`, `href="/jeu/gratter_ticket.html?minijeu=grattageSachet"`,
		`href="/jeu/gratter_ticket.html?minijeu=grattageAventure"`, `src="/media/7/images/ticket/sachets/extra_grattertticket.jpg"`,
		"Le coffre d&#39;abondance.", "Le thé ça gratte !", "La stèle des aventuriers !", `alt="Gratter pour Points d&#39;Aventure"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("extras.html lacks %q", want)
		}
	}
	if n := strings.Count(body, `id="minijeu"`); n != 3 {
		t.Errorf("%d tickets", n)
	}
	for _, bad := range []string{"lapin", "Lapin", "classement", "scorePersonnel", "Bientôt", "nemopointisland", "Shotoxy"} {
		if strings.Contains(body, bad) {
			t.Errorf("extras.html shows %q", bad)
		}
	}
	if rec := e.do(t, "GET", "/media/7/images/ticket/sachets/extra_grattertticket.jpg", nil); rec.Code != http.StatusOK {
		t.Errorf("ticket image: %d", rec.Code)
	}
	if !strings.Contains(e.get(t, c, "/jeu/jouer.html"), `href="/jeu/extras.html"`) {
		t.Error("menu lacks Mini-jeux")
	}
}

func TestExtrasScratch(t *testing.T) {
	e := ticketsEnv(t)
	c := e.player(t)
	resp := e.scratch(t, c, "grattageAventure", sameOrigin)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/jeu/extras.html" {
		t.Fatalf("scratch: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if s := e.state(t); s.AP != 10 {
		t.Fatalf("AP %d", s.AP)
	}
	var f *http.Cookie
	for _, k := range resp.Cookies() {
		if k.Name == flashCookieName {
			f = k
		}
	}
	body := e.get(t, c, "/jeu/extras.html", f)
	if !strings.Contains(body, "Vous gagnez 10 points d&#39;aventure.") {
		t.Error("result not shown")
	}
	if strings.Contains(body, `minijeu=grattageAventure"`) || !strings.Contains(body, `<p class="caution">0</p>`) {
		t.Error("the scratched ticket is still offered")
	}
	// Second ticket the same day: refused, nothing more.
	e.scratch(t, c, "grattageAventure", sameOrigin)
	if s := e.state(t); s.AP != 10 {
		t.Errorf("second ticket: AP %d", s.AP)
	}
	// Next day: one more.
	e.clock = e.clock.Add(6 * time.Hour) // 00:32 in Paris, within the session
	e.scratch(t, c, "grattageAventure", sameOrigin)
	if s := e.state(t); s.AP != 20 {
		t.Errorf("next day: AP %d", s.AP)
	}
}

func TestTicketUnknownGameHTTP(t *testing.T) {
	e := ticketsEnv(t)
	c := e.player(t)
	resp := e.scratch(t, c, "autre", sameOrigin)
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("unknown game: %d", resp.StatusCode)
	}
	for _, site := range []string{"cross-site", "same-site", "none"} {
		if resp := e.scratch(t, c, "grattageAventure", map[string]string{"Sec-Fetch-Site": site}); resp.StatusCode != http.StatusForbidden {
			t.Errorf("%s: %d", site, resp.StatusCode)
		}
	}
	if resp := e.scratch(t, c, "grattageAventure", map[string]string{"Referer": "https://ailleurs.example/x"}); resp.StatusCode != http.StatusForbidden {
		t.Errorf("foreign referer: %d", resp.StatusCode)
	}
	if s := e.state(t); s.AP != 0 || len(s.DailyDone) != 0 {
		t.Errorf("state changed: AP %d, %v", s.AP, s.DailyDone)
	}
}

// During a pause, extras.html shows the pause page and a ticket is refused.
func TestExtrasDuringPause(t *testing.T) {
	e := ticketsEnv(t)
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.PausedAt, s.PausedUntil = e.clock, e.clock.Add(72*time.Hour) })
	if body := e.get(t, c, "/jeu/extras.html"); !strings.Contains(body, `value="Reprendre le jeu"`) || strings.Contains(body, "Parties Restantes") {
		t.Error("extras.html shown during a pause")
	}
	e.scratch(t, c, "grattageAventure", sameOrigin)
	if s := e.state(t); s.AP != 0 || len(s.DailyDone) != 0 {
		t.Errorf("ticket scratched during a pause: AP %d, %v", s.AP, s.DailyDone)
	}
}

// The extras page and its tickets stay reachable in a coma, as in the retro capture.
func TestExtrasInComa(t *testing.T) {
	e := ticketsEnv(t)
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.InComa, s.ComaUntil = true, e.clock.Add(time.Hour) })
	if !regexp.MustCompile(`Parties Restantes`).MatchString(e.get(t, c, "/jeu/extras.html")) {
		t.Error("extras.html hidden in a coma")
	}
	e.scratch(t, c, "grattageAventure", sameOrigin)
	if s := e.state(t); s.AP != 10 {
		t.Errorf("coma: AP %d", s.AP)
	}
}
