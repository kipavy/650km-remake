package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"km650/internal/game"
)

func (e *testEnv) lapinPost(t *testing.T, c *http.Cookie, path, body string, hdr map[string]string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	req := httptest.NewRequest("POST", path, strings.NewReader(body))
	req.AddCookie(c)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	out := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func TestLapinGame(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	if body := e.get(t, c, "/jeu/extras.html"); !strings.Contains(body, `href="/jeu/jouer_tir_lapin.html"`) || !strings.Contains(body, "Personne n&#39;a encore joué") &&
		!strings.Contains(body, "Personne n'a encore joué") {
		t.Error("extras.html lacks the game")
	}
	if body := e.get(t, c, "/jeu/jouer_tir_lapin.html"); !strings.Contains(body, "/javascript/lapins.js") {
		t.Error("no script")
	}
	if rec, _ := e.lapinPost(t, c, "/jeu/tir_lapin_debut.html", "", map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Errorf("cross-site start: %d", rec.Code)
	}
	rec, start := e.lapinPost(t, c, "/jeu/tir_lapin_debut.html", "", sameOrigin)
	if rec.Code != http.StatusOK || start["nom"] == "" {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	if rec, out := e.lapinPost(t, c, "/jeu/tir_lapin_debut.html", "", sameOrigin); rec.Code != http.StatusConflict || out["erreur"] == "" {
		t.Errorf("second game: %d", rec.Code)
	}
	var shots []game.RabbitShot
	for _, g := range game.RabbitTargets(e.state(t).Rabbit.Seed) {
		at := g.At + (game.RabbitWidth/2+game.RabbitLanes[g.Lane].Size)*1000/g.Speed
		if g.Kind == "lapin" && (len(shots) == 0 || at > shots[len(shots)-1].T+200) && at < 50000 {
			shots = append(shots, game.RabbitShot{T: at, X: game.RabbitWidth / 2, Y: float64(game.RabbitLanes[g.Lane].Y)})
		}
	}
	raw, _ := json.Marshal(shots)
	e.clock = e.clock.Add(65 * time.Second)
	_, end := e.lapinPost(t, c, "/jeu/tir_lapin_fin.html", string(raw), sameOrigin)
	if end["score"].(float64) <= 0 || end["place"].(float64) != 1 {
		t.Fatalf("end %v", end)
	}
	if rec, _ := e.lapinPost(t, c, "/jeu/tir_lapin_fin.html", "[]", sameOrigin); rec.Code != http.StatusConflict {
		t.Errorf("sent twice: %d", rec.Code)
	}
	if body := e.get(t, c, "/jeu/classement_semaine_lapin.html"); !strings.Contains(body, `class="column_nom">Robinson<`) || !strings.Contains(body, "Les lots de la semaine") {
		t.Error("weekly ranking")
	}

	ap := e.state(t).AP
	e.clock = e.clock.Add(7 * 24 * time.Hour)
	c = sessionCookie(e.login(t, "Robinson", "vendredi", false))
	if body := e.get(t, c, "/jeu/historique_lapin.html"); !strings.Contains(body, `class="nom">Robinson<`) {
		t.Error("history")
	}
	e.get(t, c, "/jeu/extras.html")
	if s := e.state(t); s.AP != ap+200 || s.Due != nil {
		t.Errorf("first prize: %d AP, due %v", s.AP-ap, s.Due)
	}
	for _, d := range []string{"01-01-1900", "xx", "02-12-2026", "31-12-2099"} {
		e.get(t, c, "/jeu/historique_lapin.html?date="+d)
	}
}

func TestContestBoards(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	if strings.Contains(e.get(t, c, "/jeu/extras.html"), "Trophée 650km") {
		t.Error("a board out of the season")
	}
	e.clock = time.Date(2027, 7, 20, 10, 0, 0, 0, time.UTC)
	c = sessionCookie(e.login(t, "Robinson", "vendredi", false))
	e.setState(t, func(s *game.State) { s.Race = &game.RaceRun{Km: 4321} })
	if body := e.get(t, c, "/jeu/extras.html"); !strings.Contains(body, "Trophée 650km") || !strings.Contains(body, "<b>4321</b>") {
		t.Error("no board of the race")
	}
	e.clock = e.clock.Add(20 * 24 * time.Hour)
	c = sessionCookie(e.login(t, "Robinson", "vendredi", false))
	tea := e.state(t).Inventory["sachet_de_the"]
	e.get(t, c, "/jeu/extras.html")
	if s := e.state(t); s.Due != nil || s.Inventory["sachet_de_the"] != tea+100+25 { // first, and 3 000 km sailed
		t.Errorf("podium: %d sachets", s.Inventory["sachet_de_the"]-tea)
	}
}
