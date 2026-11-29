package web

import (
	"net/http"
	"strconv"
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

// As the retro: « Chasser » answers 11, ajax.js goes to combat.html, which shows the sheet once.
func TestHuntGoesToCombatPage(t *testing.T) {
	// lapin attack 1, life 5; r1: player 1, animal 1 (parried; the sagaie breaks); r2: both miss; r3: player 20 -> 21 >= 5
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addHunt, WithRNG(&seqRNG{ints: []int{1, 0, 1, 1, 0, 0, 20}}))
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
	rec := e.ajaxGet(t, c, "/jeu/action.html?id="+strconv.Itoa(e.actionID(t, "chasser"))+"&amp;t=1", sameOrigin)
	if got := parseRawr(rec).Blocks; len(got) != 1 || strings.TrimSpace(got[0]) != "11" {
		t.Fatalf("answer = %q, want 11", got)
	}
	var fl *http.Cookie
	for _, k := range rec.Result().Cookies() {
		if k.Name == flashCookieName {
			fl = k
		}
	}
	if fl == nil {
		t.Fatal("no flash cookie")
	}
	page := e.do(t, "GET", "/jeu/combat.html", nil, c, fl).Body.String()
	for _, want := range []string{
		"Vous combattez un(e) lapin", `/wiki-img/Lapin.gif`, `id="combat-caracteristiques"`,
		`Attaque : </span>1 <span class="caracteristique">- Vie : </span>5`, `- Défense : </span>`,
		`class="combat-round"`, `une puissance de 1</span>`, "vous avez paré l'attaque", "ratez lamentablement votre coup",
		`L'animal frappe mais <span class="combat-info"> rate son coup`, `Votre attaque a coûté <span class="coup-porte">20 point(s) de vie à la bête`,
		"sagaie a été détruit(e).", "L'animal est mort, vous gagnez l'affrontement", "Votre santé est de",
		"Belle chasse, vous récupérez <b>5</b> unité(s) de feuille", "Belle chasse, vous récupérez <b>2</b> unité(s) de point d'aventure",
		`id="combat-resultat-gain"`, `value="retour au jeu"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("combat.html lacks %q", want)
		}
	}
	st := e.state(t)
	if st.Kills["lapin"] != 1 || st.AP != 2 || st.Inventory["sagaie"] != 0 {
		t.Errorf("state kills %v AP %d inv %v", st.Kills, st.AP, st.Inventory)
	}
	if again := e.do(t, "GET", "/jeu/combat.html", nil, c); again.Code != http.StatusFound {
		t.Errorf("combat.html without a fight: %d, want a redirect", again.Code)
	}
}
