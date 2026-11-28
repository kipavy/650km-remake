package web

import (
	"net/url"
	"strings"
	"testing"

	"km650/internal/content"
	"km650/internal/game"
)

// seqRNG returns the queued Intn values (clamped to n-1), then 0; Float64 is always 0.
type seqRNG struct{ ints []int }

func (r *seqRNG) Intn(n int) int {
	if len(r.ints) == 0 {
		return 0
	}
	v := r.ints[0]
	r.ints = r.ints[1:]
	return min(v, n-1)
}

func (r *seqRNG) Float64() float64 { return 0 }

func addHunt(c *content.Content) {
	c.Actions["chasser"] = content.Action{ID: "chasser", Name: "Chasser", Image: "Chasser.gif", Kind: "hunt", Energy: 5, Source: "wiki"}
	c.Animals["lapin"] = content.Animal{ID: "lapin", Name: "Lapin", Image: "Lapin.gif", Level: 1, AttackMin: 0, AttackMax: 1, LifeMin: 5, LifeMax: 15,
		Loot: map[string]int{"feuille": 5}, AP: 2, Source: "wiki"}
	c.Items["sagaie"] = content.Item{ID: "sagaie", Name: "Sagaie", Category: "weapon", Slot: "arme", Durability: 1, Attack: 10, WeaponType: "hast", Source: "wiki"}
	pl := c.Terrains["plage"]
	pl.Actions = append(pl.Actions, "chasser")
	pl.Animals = []string{"lapin"}
	c.Terrains["plage"] = pl
}

func TestHuntShowsCombatSheetInResultat(t *testing.T) {
	// lapin attack 1, life 5; r1: hit 1 (parried), player 1; r2: missed, player 20 -> 21 > 5
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addHunt, WithRNG(&seqRNG{ints: []int{1, 0, 1, 0, 0, 19}}))
	c := e.player(t)
	e.setState(t, func(s *game.State) {
		s.Pos = game.Pos{Island: "test", Row: 4, Col: 4}
		s.Inventory["sagaie"] = 1
		s.Equipped = map[string]string{"arme": "sagaie"}
	})
	body := e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String()
	if !strings.Contains(body, `<div id="inventaire-attaque"><p>20</p>`) {
		t.Error("equipment panel attack is not game.Attack (10 + sagaie 10)")
	}
	f := e.post(t, c, url.Values{"_csrf": {e.csrf(t, c)}, "action": {"chasser"}})
	body = e.do(t, "GET", "/jeu/jouer.html", nil, c, f).Body.String()
	i := strings.Index(body, `<div id="resultat">`)
	if i < 0 {
		t.Fatal("no #resultat")
	}
	res := body[i:]
	for _, want := range []string{
		`id="combat-animal"`, `/wiki-img/Lapin.gif`, `id="combat-caracteristiques"`, "Lapin", "Attaque : 1 - Vie : 5",
		`class="combat-round"`, "Round 2", "L'animal attaque avec une puissance de 1", "vous avez paré l'attaque",
		"L'animal a raté son coup", "Votre attaque a coûté 20 point(s) de vie à la bête",
		"Votre Sagaie a été détruit(e).", `id="combat-bilan"`, "Vous avez abattu : Lapin.",
		"5 unité(s) de Feuille", "2 point(s) d'aventure",
	} {
		if !strings.Contains(res, want) {
			t.Errorf("#resultat lacks %q", want)
		}
	}
	st := e.state(t)
	if st.Kills["lapin"] != 1 || st.AP != 2 || st.Inventory["sagaie"] != 0 {
		t.Errorf("state kills %v AP %d inv %v", st.Kills, st.AP, st.Inventory)
	}
	again := e.do(t, "GET", "/jeu/jouer.html", nil, c).Body.String()
	if strings.Contains(again, "combat-bilan") {
		t.Error("combat sheet shown twice")
	}
}
