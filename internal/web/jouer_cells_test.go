package web

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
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
		// « Jungle (C-2) »: the statue of the Ancient is hidden below statueLevel (2026-11-28 22:15, 2026-12-01 11:36)
		{cell: "C2", retro: []string{"18 Chasser", "8 Cueillir des fruits", "3 Ramasser des feuilles", "25 Ramasser des ossements", "6 Ramasser du bois"}},
		// « Marae huna (D-8) » on a Tuesday (2026-12-01 11:44; fixedNow is a Saturday): the ruins are closed, no a#176
		{cell: "D8", retro: []string{"19 Chercher des survivants", "21 Fouiller les lieux", "135 Ramasser ce qui traîne", "20 Récupérer des pierres des fondations"}},
		// « Colline (C-6) » with Chuck at 23:33 and 11:41 (2026-11-28, 2026-12-01), outside the 01h00-07h30 of the wiki
		{cell: "C6", retro: []string{"18 Chasser", "1251 Chercher des minéraux", "1126 Négocier avec Chuck", "3 Ramasser des feuilles", "31 Ramasser des pierres", "32 Récolter des champignons", "17 Recueillir des racines"}},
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

// titleRe reads the name and the coordinates of #deplacement-texte.
var titleRe = regexp.MustCompile(`<div id="deplacement-texte">\s*([^<]*?)\s*<br/>\(([A-I]-\d)\)`)

// The fixes of the retro on Shaolan, through jouer.html and action.html?id= as ajax.js calls them:
//   - C2 shows « Jungle (C-2) » below the level where the journal reveals the statue, « Statue de l'ancien » from it;
//   - D8 « Marae huna » lists Entrer dans les ruines as a#176 on a Sunday (retro: 2026-11-29 00:21, ruins open), between a#19
//     and a#21 as on the retro; Fouiller les lieux (a#21) finds nothing; Ramasser ce qui traîne (a#135) gives the
//     parchemin ensanglanté of the quest;
//   - C6 « Négocier avec Chuck » (a#1126) answers with the line of Chuck (wiki) and his trades.
func TestShaolanRetroFixes(t *testing.T) {
	e := newEnvCfg(t, "../../assets", "../../data", func(cfg *config.Config) { cfg.MoveFinds.SearchChance = 0 }) // a#21 may find an artefact since 1.4
	c := e.player(t)
	at := func(label string) game.Pos {
		r, col, _ := content.ParseCell(label)
		return game.Pos{Island: "shaolan", Row: r, Col: col}
	}
	title := func() string {
		m := titleRe.FindStringSubmatch(e.get(t, c, "/jeu/jouer.html"))
		if m == nil {
			t.Fatal("no #deplacement-texte")
		}
		return html.UnescapeString(m[1]) + " (" + m[2] + ")"
	}
	for _, tc := range []struct {
		level int
		want  string
	}{{1, "Jungle (C-2)"}, {10, "Jungle (C-2)"}, {11, "Statue de l'ancien (C-2)"}} {
		e.setState(t, func(s *game.State) { s.Pos, s.Level = at("C2"), tc.level })
		if got := title(); got != tc.want {
			t.Errorf("level %d: %q, want %q", tc.level, got, tc.want)
		}
	}
	if got, want := envAll(t, e.get(t, c, "/jeu/jouer.html")), []string{"19 Chercher des survivants", "21 Fouiller les lieux"}; !slices.Equal(got, want) {
		t.Errorf("statue at level 11: %q, want %q", got, want)
	}

	e.clock = time.Date(2026, 11, 22, 0, 21, 0, 0, time.UTC) // the Sunday after fixedNow, the hour of the retro capture
	e.setState(t, func(s *game.State) {
		s.Pos, s.Level = at("D8"), 2
		s.Inventory = map[string]int{}
	})
	if got := title(); got != "Marae huna (D-8)" {
		t.Errorf("D8: %q", got)
	}
	want := []string{"19 Chercher des survivants", "176 Entrer dans les ruines", "21 Fouiller les lieux", "135 Ramasser ce qui traîne", "20 Récupérer des pierres des fondations"}
	if got := envAll(t, e.get(t, c, "/jeu/jouer.html")); !slices.Equal(got, want) {
		t.Errorf("D8 on Sunday:\n got %q\nwant %q", got, want)
	}
	before := e.state(t).Vitals[content.Energie]
	if r := e.ajaxID(t, c, "21"); r.Err() || !strings.Contains(html.UnescapeString(r.Text()), "Vous n'avez rien trouvé") {
		t.Errorf("a#21: %q", r.Text())
	}
	if s := e.state(t); s.Vitals[content.Energie] != before-5 {
		t.Errorf("a#21: energy %d, want %d", s.Vitals[content.Energie], before-5)
	}
	if r := e.ajaxID(t, c, "135"); r.Err() {
		t.Errorf("a#135: %q", r.Text())
	}
	if s := e.state(t); s.Inventory["parchemin_ensanglante"] != 1 {
		t.Errorf("a#135: %v", s.Inventory)
	}

	e.setState(t, func(s *game.State) { s.Pos = at("C6") })
	if r := e.ajaxID(t, c, "1126"); r.Err() || !strings.Contains(r.Text(), "Salut chez Chuck") || !strings.Contains(html.UnescapeString(r.Text()), "Vous n'avez rien à échanger avec Chuck.") {
		t.Errorf("a#1126: %q", r.Text())
	}
}
