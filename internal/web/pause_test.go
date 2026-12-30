package web

import (
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"km650/internal/game"
	"km650/internal/store"
)

func TestPausedActionsRefused(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, nil, WithRNG(minRNG{}))
	ca, a := e.robinson(t)
	cb, b := e.survivor(t, "Vendredi")
	e.friends(t, a, b)
	e.stateOf(t, a, func(s *game.State) { openTrades(s); s.Inventory = map[string]int{"bois": 10}; s.Pos = s.Start })
	e.stateOf(t, b, func(s *game.State) { openTrades(s); s.Inventory = map[string]int{"feuille": 10}; s.Pos = s.Start })
	if rec := e.ajaxGet(t, ca, "/jeu/options.html?action=pause", map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site: %d", rec.Code)
	}
	if game.Paused(e.state(t)) {
		t.Fatal("paused by a cross-site request")
	}
	// B proposes before the pause
	e.propose(t, cb, a, url.Values{"donne_feuille": {"2"}})
	tr := onlyTrade(t, e, a)
	resp := e.sameSite(t, ca, "/jeu/options.html?action=pause")
	if resp.Header.Get("Location") != optionsPage || !strings.Contains(flashText(resp), "Votre compte est en pause") {
		t.Fatalf("pause: %q %q", resp.Header.Get("Location"), flashText(resp))
	}
	if st := e.state(t); !game.Paused(st) || st.Pos != st.Start {
		t.Fatalf("not paused at the start cell: %+v", st.Pos)
	}
	body := e.get(t, ca, "/jeu/jouer.html")
	if !strings.Contains(body, "Votre compte est en pause.") || !strings.Contains(body, `value="Reprendre le jeu"`) {
		t.Fatal("jouer.html does not show the pause")
	}
	for _, p := range []string{"/jeu/inventaire.html", "/jeu/amis.html", "/jeu/trocs.html"} {
		if !strings.Contains(e.get(t, ca, p), `value="Reprendre le jeu"`) {
			t.Errorf("%s: no pause page", p)
		}
	}
	for _, p := range []string{"/jeu/boutique.html", "/jeu/options.html", "/jeu/profil.html", "/jeu/messagerie.html"} {
		if strings.Contains(e.get(t, ca, p), `value="Reprendre le jeu"`) {
			t.Errorf("%s: pause page", p)
		}
	}
	if r := e.act(t, ca, "ramasser_des_feuilles"); !r.Err() || !strings.Contains(r.Text(), game.PausedMessage) {
		t.Errorf("action: %q", r.Text())
	}
	if r := e.act(t, ca, "se_deplacer", "e"); !r.Err() || e.state(t).Pos != e.state(t).Start {
		t.Errorf("move: %q", r.Text())
	}
	if got := e.answer(t, ca, tr.ID, "accepter"); got != game.PausedMessage {
		t.Errorf("trade: %q", got)
	}
	if got := flashText(e.propose(t, ca, b, url.Values{"donne_bois": {"1"}})); got != game.PausedMessage {
		t.Errorf("proposal: %q", got)
	}
	// the exit, not before 3 days
	resume := func() *http.Response {
		return e.form(t, ca, "/jeu/options.html", url.Values{"action": {"reprendre"}})
	}
	if got := html.UnescapeString(flashText(resume())); !strings.Contains(got, "Vous pourrez reprendre le jeu le") {
		t.Errorf("too early: %q", got)
	}
	e.clock = e.clock.Add(72 * time.Hour)
	ca = sessionCookie(e.login(t, "Robinson", "vendredi", false)) // the session lasted 24 h
	if resp := resume(); resp.Header.Get("Location") != "/jeu/jouer.html" || game.Paused(e.state(t)) {
		t.Fatalf("exit: %q", flashText(resp))
	}
	if body := e.get(t, ca, "/jeu/jouer.html"); strings.Contains(body, `value="Reprendre le jeu"`) {
		t.Error("still the pause page")
	}
	if tr2, _ := e.st.Trade(a, tr.ID); tr2.State != store.TradePending {
		t.Errorf("trade: %s", tr2.State)
	}
	if got := e.answer(t, ca, tr.ID, "accepter"); got != "Le troc est fait." {
		t.Errorf("trade after the pause: %q", got)
	}
}

func TestPausedNotFoundBySurvivors(t *testing.T) {
	e, _ := survivorsEnv(t, 0)
	ca, a := e.robinson(t)
	cb, b := e.survivor(t, "Vendredi")
	e.stateOf(t, a, func(s *game.State) { s.Pos = s.Start })
	e.stateOf(t, b, func(s *game.State) { s.Pos = s.Start })
	e.sameSite(t, cb, "/jeu/options.html?action=pause")
	if f := found(e.act(t, ca, searchAction)); f != "" {
		t.Errorf("found a paused player: %q", f)
	}
}
