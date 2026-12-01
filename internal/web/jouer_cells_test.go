package web

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"

	"km650/internal/content"
	"km650/internal/game"
)

// envAnyRe reads a link of #actions-environnement, with its icon (alt) or, without icon, its text.
var envAnyRe = regexp.MustCompile(`<a id="(\d+)" href="#">(?:<img [^>]*alt="([^"]*)"[^>]*>|([^<]*))</a>`)

func envAll(t *testing.T, body string) []string {
	t.Helper()
	i, j := strings.Index(body, `<div id="actions-environnement">`), strings.Index(body, `<div id="actions-objet">`)
	if i < 0 || j < i {
		t.Fatal("no #actions-environnement")
	}
	var out []string
	for _, m := range envAnyRe.FindAllStringSubmatch(body[i:j], -1) {
		out = append(out, m[1]+" "+html.UnescapeString(m[2]+m[3]))
	}
	return out
}

// TestShaolanCellsAsRetro renders jouer.html on the Shaolan cells of the retro (joueur autonome, 2026-11-28 to
// 2026-12-01, captures of /srv/650km/joueur/pages): a level-1 player with his camp in B2, without tools, sees the
// a#id, the names and the order (by name) of #actions-environnement. missing are the retro actions not modelled:
// Chercher des substances chimiques (a#1259, no source on its effect) and the gifts to the ghosts of the wrecks
// (a#1243, a#1244, an exchange of the ruins' quest of the rubis whose refusal and conditions are unseen).
func TestShaolanCellsAsRetro(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	for _, tc := range []struct {
		cell           string
		inv            map[string]int
		retro, missing []string
	}{
		{cell: "B8", retro: []string{"18 Chasser", "1250 Chercher des minéraux", "44 Chercher des oeufs dans le nid", "31 Ramasser des pierres", "24 Ramasser des silex"}},
		{cell: "A7", retro: []string{"18 Chasser", "1250 Chercher des minéraux", "44 Chercher des oeufs dans le nid", "31 Ramasser des pierres", "24 Ramasser des silex"}},
		{cell: "B6", retro: []string{"18 Chasser", "1251 Chercher des minéraux", "3 Ramasser des feuilles", "31 Ramasser des pierres", "32 Récolter des champignons", "17 Recueillir des racines"}},
		{cell: "C5", retro: []string{"75 Attraper des poissons", "34 Boire de l'eau de source", "1252 Chercher des minéraux", "1256 Ramasser du sable à vert", "72 Se baigner en eau vive"}},
		{cell: "F7", retro: []string{"75 Attraper des poissons", "34 Boire de l'eau de source", "1252 Chercher des minéraux", "1256 Ramasser du sable à vert", "72 Se baigner en eau vive"}},
		{cell: "B7", retro: []string{"33 Boire de l'eau fraîche", "18 Chasser", "1259 Chercher des substances chimiques", "35 Plonger dans le lac souterrain", "72 Se baigner en eau vive"},
			missing: []string{"1259 Chercher des substances chimiques"}},
		{cell: "B3", inv: map[string]int{"tissu": 12},
			retro: []string{"19 Chercher des survivants", "26 Rechercher de la tôle", "27 Rechercher du tissu", "28 Rechercher un objet civilisé"}},
		{cell: "B3", inv: map[string]int{"bois": 42, "tissu": 211},
			retro: []string{"65 Allumer une torche (-1 bois, -5 tissu)", "19 Chercher des survivants", "26 Rechercher de la tôle", "27 Rechercher du tissu", "28 Rechercher un objet civilisé"}},
		{cell: "H6", inv: map[string]int{"bois": 42, "tissu": 211},
			retro: []string{"65 Allumer une torche (-1 bois, -5 tissu)", "19 Chercher des survivants", "26 Rechercher de la tôle", "27 Rechercher du tissu", "28 Rechercher un objet civilisé"}},
		{cell: "A2", retro: []string{"1243 Donner une hache de cérémonie au corsaire fantôme", "76 Rechercher du tissu corsair", "16 Récupérer des bouts de bateau"},
			missing: []string{"1243 Donner une hache de cérémonie au corsaire fantôme"}},
		{cell: "I3", retro: []string{"1244 Donner une tenue de pirate au pirate fantôme", "15 Rechercher du vieux tissu pirate", "16 Récupérer des bouts de bateau"},
			missing: []string{"1244 Donner une tenue de pirate au pirate fantôme"}},
		{cell: "B4", retro: []string{"18 Chasser", "3 Ramasser des feuilles", "17 Recueillir des racines"}},
		{cell: "E5", retro: []string{"18 Chasser", "6 Ramasser du bois", "17 Recueillir des racines"}},
		{cell: "C4", retro: []string{"18 Chasser", "8 Cueillir des fruits", "3 Ramasser des feuilles", "25 Ramasser des ossements", "6 Ramasser du bois"}},
		{cell: "G7", retro: []string{"18 Chasser", "8 Cueillir des fruits", "3 Ramasser des feuilles"}},
	} {
		r, col, _ := content.ParseCell(tc.cell)
		e.setState(t, func(s *game.State) {
			s.Pos, s.Level = game.Pos{Island: "shaolan", Row: r, Col: col}, 1
			camp := game.Pos{Island: "shaolan", Row: 1, Col: 1}
			s.Camp = &camp
			s.Inventory = map[string]int{}
			for id, n := range tc.inv {
				s.Inventory[id] = n
			}
		})
		var want []string
		for _, a := range tc.retro {
			if !slices.Contains(tc.missing, a) {
				want = append(want, a)
			}
		}
		if got := envAll(t, e.get(t, c, "/jeu/jouer.html")); !slices.Equal(got, want) {
			t.Errorf("%s %v:\n got %q\nwant %q", tc.cell, tc.inv, got, want)
		}
	}
}

// TestRetroExtrasByAjax runs the new actions through action.html?id=, as ajax.js does: a mineral search at the
// Montagne (a#1250) answers the forum message, Allumer une torche (a#65) takes 1 bois and 5 tissu and gives a torche.
func TestRetroExtrasByAjax(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	c := e.player(t)
	at := func(label string) game.Pos {
		r, col, _ := content.ParseCell(label)
		return game.Pos{Island: "shaolan", Row: r, Col: col}
	}
	e.setState(t, func(s *game.State) {
		s.Pos = at("B8")
		s.Vitals[content.Energie] = 50
	})
	if r := e.ajaxID(t, c, "1250"); r.Err() || !strings.Contains(r.Text(), "Vos connaissances ne sont peut être pas suffisantes") {
		t.Errorf("a#1250: %q", r.Text())
	}
	e.setState(t, func(s *game.State) {
		s.Pos = at("B3")
		s.Inventory = map[string]int{"bois": 1, "tissu": 5}
	})
	if r := e.ajaxID(t, c, "65"); r.Err() || !strings.Contains(r.Text(), "Vous récupérez 1 torche") {
		t.Errorf("a#65: %q", r.Text())
	}
	if s := e.state(t); s.Inventory["torche"] != 1 || s.Inventory["bois"] != 0 || s.Inventory["tissu"] != 0 {
		t.Errorf("after the torch: %v", s.Inventory)
	}
}
