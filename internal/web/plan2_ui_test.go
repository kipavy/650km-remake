package web

import (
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
	body := e.get(t, c, "/jeu/inventaire.html")
	for _, want := range []string{
		"Arme : <img", "Solidité : 7 / 20", // equipped panel
		"Fronde x2 (équipé) <span class=\"solidite\">(solidité 7 / 20)</span>",
		"<legend>Objets de quête</legend>", "Points d'aventure : 12",
		"<legend>Effets actifs</legend>", "Remède : &#43;10 % Bois jusqu'au 21/11 à 21h32",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("inventaire.html lacks %q", want)
		}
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
	if !strings.Contains(body, `<div class="equipement-jauge" title="Solidité : 5 / 20"><span class="jauge" style="width:12px`) {
		t.Errorf("no wear gauge in #equipement:\n%s", body[strings.Index(body, `id="equipement"`):][:800])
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
