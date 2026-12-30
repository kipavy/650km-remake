package web

import (
	"html"
	"net/http"
	"strings"
	"testing"

	"km650/internal/game"
)

// The timed artefacts read « équiper » (equiper.html?id=), the boxes « utiliser », as on the retro (artefacts.html, 2026-12-30).
func TestTimedArtefactLink(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Inventory["boussole_electronique"], s.Inventory["boite_de_pansements"] = 2, 1 })
	hunting := html.UnescapeString(e.get(t, c, "/jeu/artefacts.html?id=37"))
	for _, want := range []string{`<a href="/jeu/equiper.html?id=67">équiper</a>`,
		"Un petit appareil pouvant aider à se repérer. <br> Chasse : +30 points pendant 3 jours."} {
		if !strings.Contains(hunting, want) {
			t.Errorf("artefacts.html?id=37 lacks %q", want)
		}
	}
	if b := html.UnescapeString(e.get(t, c, "/jeu/artefacts.html?id=8")); !strings.Contains(b, `<a href="/jeu/utiliser.html?id=68">utiliser</a>`) {
		t.Error("the box of plasters lacks its link")
	}
	if rec := e.ajaxGet(t, c, "/jeu/equiper.html?id=67", sameOrigin); rec.Code != http.StatusSeeOther {
		t.Fatalf("equiper: %d", rec.Code)
	}
	if s := e.state(t); s.Inventory["boussole_electronique"] != 1 || len(s.Buffs) != 1 {
		t.Errorf("not active: %v %+v", s.Inventory, s.Buffs)
	}
	if b := html.UnescapeString(e.get(t, c, "/jeu/artefacts.html?id=37")); !strings.Contains(b, "Chasse : +30 points") || !strings.Contains(b, "Actif jusqu'au") {
		t.Error("the active effect is not shown")
	}
	if rec := e.ajaxGet(t, c, "/jeu/equiper.html?id=67", map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Errorf("cross-site: %d", rec.Code)
	}
}
