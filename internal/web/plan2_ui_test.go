package web

import (
	"html"
	"strings"
	"testing"
	"time"

	"km650/internal/game"
)

func TestInventoryShowsWearAPAndBuffs(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Inventory["fronde"] = 2
		s.Equipped = map[string]string{"arme": "fronde"}
		s.Wear = map[string]int{"fronde": 7}
		s.AP = 12
		s.Buffs = []game.Buff{{Item: "remede", Gather: map[string]float64{"bois": 0.1}, Until: fixedNow.Add(3 * time.Hour)}}
	})
	for page, wants := range map[string][]string{
		"/jeu/equipement.html": {
			`<div id="elements">`, "<h2>Armes</h2>", `<div class="inventaire-bloc">`, `<div class="inventaire-element-quantite">`, "2 en stock",
			`<div class="inventaire-element-description">`, "Attaque : +5 | Chasse : +1 <br> Solidité : 7 / 20 <br> Équipé : Arme",
		},
		"/jeu/objets_quete.html": {"<h2>Objets de quête</h2>", "12 en stock", "Points d'aventure"},
		"/jeu/artefacts.html":    {"<h2>Effets actifs</h2>", "Actif jusqu'au 21/11 à 21h32", "Récolte : +10 % Bois"},
	} {
		body := html.UnescapeString(e.get(t, c, page))
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %q", page, want)
			}
		}
	}
	if strings.Contains(e.get(t, c, "/jeu/equipement.html"), `name="equip" value="fronde"`) {
		t.Error("équiper offered for an item already equipped")
	}
}

func TestInventoryOffersEquipOnlyWhenNotEquipped(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Inventory["fronde"] = 1 })
	if !strings.Contains(e.get(t, c, "/jeu/equipement.html"), `name="equip" value="fronde"`) {
		t.Fatal("équiper not offered for an unequipped weapon")
	}
	e.setState(t, func(s *game.State) { s.Equipped = map[string]string{"arme": "fronde"} })
	if strings.Contains(e.get(t, c, "/jeu/equipement.html"), `name="equip" value="fronde"`) {
		t.Error("équiper still offered once equipped")
	}
}

func TestEquipmentPanelShowsWearGauge(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Inventory["fronde"] = 1
		s.Equipped = map[string]string{"arme": "fronde"}
		s.Wear = map[string]int{"fronde": 5}
	})
	body := e.get(t, c, "/jeu/jouer.html")
	if !strings.Contains(body, `<div class="equipement-jauge" title="Solidité : 5 / 20"><span style="width:12px"></span></div>`) {
		t.Errorf("no wear gauge in #equipement:\n%s", body[strings.Index(body, `id="inventaire-joueur"`):][:800])
	}
}

func TestJouerShowsTrapsOnTheCell(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addTraps)
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "test", Row: 4, Col: 4}
		s.Traps = []game.Trap{{Item: "collet", Island: "test", Cell: "E5", Uses: 4, NextAt: fixedNow.Add(time.Hour)}}
	})
	body := e.get(t, c, "/jeu/jouer.html")
	if !strings.Contains(body, "Piège posé ici : Collet (4 relève(s), prochaine relève à 19h32)") {
		t.Error("placed trap not described on jouer.html")
	}
}

func TestResultatFitsFlashAndCombat(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/jouer.html")
	for _, want := range []string{
		"#resultat { overflow-y: auto; overflow-x: hidden; }",
		"#resultat #message, #resultat #message-information, #resultat #message-erreur { width: auto; }",
		"#resultat #combat-gauche { width: auto; }",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("jouer.html glue lacks %q", want)
		}
	}
}
