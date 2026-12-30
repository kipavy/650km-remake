package web

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

var envLinkRe = regexp.MustCompile(`<a id="(\d+)" href="#"><img [^>]*alt="([^"]*)"`)

// envActions lists the a#id and name of the links of #actions-environnement, in page order.
func envActions(t *testing.T, body string) []string {
	t.Helper()
	i, j := strings.Index(body, `<div id="actions-environnement">`), strings.Index(body, `<div id="actions-objet">`)
	if i < 0 || j < i {
		t.Fatal("no #actions-environnement")
	}
	var out []string
	for _, m := range envLinkRe.FindAllStringSubmatch(body[i:j], -1) {
		out = append(out, m[1]+" "+html.UnescapeString(m[2]))
	}
	return out
}

// TestShaolanPlageAsRetro renders jouer.html on Shaolan I8, a Plage of the retro (joueur autonome,
// 2026-11-29T01-05-52 and 2026-12-01T11-58-32, « Plage (I-8) »): a level-1 player with his camp in B2, without
// canne, filet nor panier de crabes posé, sees the four actions of the 24 Plage captures, nothing more (no Pêcher,
// Relever un filet, Vérifier le contenu de votre panier de crabes, nor the Fouiller le sable of the closed quest).
func TestShaolanPlageAsRetro(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	plage := game.Pos{Island: "shaolan", Row: 8, Col: 7}
	e.setState(t, func(s *game.State) {
		s.Pos, s.Level = plage, 1
		camp := game.Pos{Island: "shaolan", Row: 1, Col: 1}
		s.Camp = &camp
	})
	retro := []string{"63 Boire de l'eau salée", "5 Ramasser des coquillages", "9 Ramasser des galets", "12 Se baigner"}
	if got := envActions(t, e.get(t, c, "/jeu/jouer.html")); !slices.Equal(got, retro) {
		t.Errorf("#actions-environnement:\n got %q\nwant %q", got, retro)
	}

	// A canne à pêche owned: Pêcher appears.
	e.setState(t, func(s *game.State) {
		s.Inventory["canne_a_peche"] = 1
		s.Equipped = map[string]string{"outil": "canne_a_peche"}
	})
	if got := envNames(envActions(t, e.get(t, c, "/jeu/jouer.html"))); !slices.Contains(got, "Pêcher") {
		t.Errorf("with a canne: %q, want Pêcher", got)
	}

	// A petit filet posé on the cell: Relever un filet appears, not the panier de crabes.
	e.setState(t, func(s *game.State) {
		delete(s.Inventory, "canne_a_peche")
		s.Traps = append(s.Traps, game.Trap{Item: "petit_filet_de_peche", Island: "shaolan",
			Cell: content.CellLabel(plage.Row, plage.Col), Uses: 3, NextAt: time.Now().Add(-time.Hour)})
	})
	got := envNames(envActions(t, e.get(t, c, "/jeu/jouer.html")))
	if !slices.Contains(got, "Relever un filet") || slices.Contains(got, "Pêcher") ||
		slices.Contains(got, "Vérifier le contenu de votre panier de crabes") {
		t.Errorf("with a filet posé: %q, want Relever un filet only", got)
	}
}

func envNames(acts []string) []string {
	var out []string
	for _, a := range acts {
		_, name, _ := strings.Cut(a, " ")
		out = append(out, name)
	}
	return out
}
