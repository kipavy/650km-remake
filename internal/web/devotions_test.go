package web

import (
	"strconv"
	"strings"
	"testing"

	"km650/internal/game"
)

func TestDevotionsPage(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	srv := e.h.(*server)
	if body := e.get(t, c, "/jeu/jouer.html"); !strings.Contains(body, `href="/jeu/devotions.html"`) {
		t.Error("no Dévotions link in #main-menu-div")
	}
	e.setState(t, func(s *game.State) { s.Devotion = map[string]int{"mokona": 7, "shaolan": 3} })
	body := e.get(t, c, "/jeu/devotions.html")
	for _, want := range []string{`id="imageAncien"`, `id="cadreMokona"`, `id="devMokona"><b>7</b> pts`, `id="devShaolan"><b>3</b> pts`,
		`id="detailBas"`, `class="colorAmi">Mokona (7)`, `class="colorEnnemi"`, "Symbiose"} {
		if !strings.Contains(body, want) {
			t.Errorf("devotions.html lacks %q", want)
		}
	}
	// « Proposer son aide » on the statue of Shaolan, through the AJAX route, at level 100 (purchase screen of the journal).
	var statue game.Pos
	for r := 0; r < 9; r++ {
		for col := 0; col < 9; col++ {
			if id, _ := srv.content.CellTerrain("shaolan", r, col); id == "statue_de_l_ancien" {
				statue = game.Pos{Island: "shaolan", Row: r, Col: col}
			}
		}
	}
	e.setState(t, func(s *game.State) { s.Pos, s.Level = statue, 100; s.Inventory[game.AddonItem] = 1 })
	sh, _ := srv.content.Ancients.Ancient("shaolan")
	if r := e.ajaxID(t, c, strconv.Itoa(sh.Help.RetroID)); r.Err() {
		t.Fatalf("help: %s", r.Raw)
	}
	if s := e.state(t); s.Offering == nil || s.Offering.Ancient != "shaolan" {
		t.Fatalf("offering %+v", s.Offering)
	}
	if !strings.Contains(e.get(t, c, "/jeu/devotions.html"), "Offrande en cours : Ancien de Shaolan") {
		t.Error("offering not shown")
	}
}
