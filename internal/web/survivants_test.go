package web

import (
	"bytes"
	"database/sql"
	"html"
	"strings"
	"testing"
	"time"

	"km650/internal/content"
	"km650/internal/game"
)

// varRNG returns F for every probability and 0 for every index; F can change during a test.
type varRNG struct{ F float64 }

func (r *varRNG) Intn(int) int     { return 0 }
func (r *varRNG) Float64() float64 { return r.F }

// addCrash gives the test island the action « Chercher des survivants » (retro id 19) on the beach and a crash site
// in F-6.
func addCrash(c *content.Content) {
	c.Actions[searchAction] = content.Action{ID: searchAction, RetroID: 19, RetroIDSource: "retro", Name: "Chercher des survivants",
		Kind: "search", Energy: 5, Message: "Vous n'avez trouvé aucun survivant", Source: "guess"}
	pl := c.Terrains["plage"]
	pl.Actions = append(pl.Actions, searchAction)
	c.Terrains["plage"] = pl
	c.Terrains["site_de_crash"] = content.Terrain{ID: "site_de_crash", Name: "Site de crash", Actions: []string{searchAction, "se_deplacer"}}
	is := c.Islands["test"]
	sp := map[string]string{"F6": "site_de_crash"}
	for k, v := range is.Special {
		sp[k] = v
	}
	is.Special = sp
	c.Islands["test"] = is
}

var (
	cellB3 = game.Pos{Island: "test", Row: 1, Col: 2}
	cellB4 = game.Pos{Island: "test", Row: 1, Col: 3}
	cellF6 = game.Pos{Island: "test", Row: 5, Col: 5}
)

func survivorsEnv(t *testing.T, draw float64) (*testEnv, *varRNG) {
	t.Helper()
	rng := &varRNG{F: draw}
	return newEnvWith(t, "../../assets", "../content/testdata/mini", nil, addCrash, WithRNG(rng)), rng
}

// found is the survivors block of the result (block 2), "" when nobody was found.
func found(r ajaxResp) string {
	if len(r.Blocks) < 3 {
		return ""
	}
	b := r.Blocks[2]
	i := strings.Index(b, `id="survivants-trouves"`)
	if i < 0 {
		return ""
	}
	return b[i:]
}

func TestSurvivorsOnSameCell(t *testing.T) {
	e, _ := survivorsEnv(t, 0.999)
	ca, a := e.robinson(t)
	_, b := e.survivor(t, "Vendredi")
	_, c := e.survivor(t, "Crusoe")
	e.stateOf(t, a, func(s *game.State) { s.Pos = cellB3 })
	e.stateOf(t, b, func(s *game.State) { s.Pos = cellB3 })
	e.stateOf(t, c, func(s *game.State) { s.Pos = cellB4 })
	r := e.act(t, ca, searchAction)
	f := found(r)
	if !strings.Contains(f, "Vendredi") || strings.Contains(f, "Crusoe") || strings.Contains(f, "Robinson") {
		t.Fatalf("found: %q", f)
	}
	if !strings.Contains(r.Text(), "Vous avez trouvé 1 survivant(s) !") || strings.Contains(r.Text(), "aucun survivant") {
		t.Errorf("message: %q", r.Text())
	}
	if !strings.Contains(f, `action="/jeu/inviter_ami.html"`) || !csrfRe.MatchString(f) || !strings.Contains(f, `name="depuis" value="jouer"`) {
		t.Errorf("no invitation form: %q", f)
	}
	e.friends(t, a, b)
	if f := found(e.act(t, ca, searchAction)); !strings.Contains(f, "déjà votre ami") || strings.Contains(f, "inviter_ami") {
		t.Errorf("friend: %q", f)
	}
}

// setPaused writes PausedUntil in a saved state with SQL (the field of game.State comes with the pause task).
func setPaused(t *testing.T, e *testEnv, uid int64, until time.Time) {
	t.Helper()
	db, err := sql.Open("sqlite", e.path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE players SET state_json = json_set(state_json, '$.PausedUntil', ?) WHERE user_id = ?`,
		until.UTC().Format(time.RFC3339Nano), uid); err != nil {
		t.Fatal(err)
	}
}

func TestSurvivorsExcludeBlacklistAndPause(t *testing.T) {
	e, _ := survivorsEnv(t, 0)
	ca, a := e.robinson(t)
	_, b := e.survivor(t, "Vendredi")
	_, d := e.survivor(t, "Crusoe")
	_, x := e.survivor(t, "Selkirk")
	for _, uid := range []int64{a, b, d} {
		e.stateOf(t, uid, func(s *game.State) { s.Pos = cellB3 })
	}
	e.stateOf(t, x, func(s *game.State) { s.Pos = cellF6 }) // passing by, blocks A
	if err := e.st.AddBlacklist(a, b, e.clock); err != nil {
		t.Fatal(err)
	}
	if err := e.st.AddBlacklist(x, a, e.clock); err != nil {
		t.Fatal(err)
	}
	setPaused(t, e, d, e.clock.Add(72*time.Hour))
	r := e.act(t, ca, searchAction)
	if f := found(r); f != "" {
		t.Fatalf("found: %q", f)
	}
	if !strings.Contains(html.UnescapeString(r.Text()), "Vous n'avez trouvé aucun survivant") {
		t.Errorf("message: %q", r.Text())
	}
}

func TestSurvivorChanceDraw(t *testing.T) {
	e, rng := survivorsEnv(t, 0.149) // under 0,05 + 0,01 × 10
	ca, a := e.robinson(t)
	_, d := e.survivor(t, "Vendredi")
	e.stateOf(t, a, func(s *game.State) { s.Pos = cellB3; s.Aptitudes[game.AppelALAide] = 10 })
	e.stateOf(t, d, func(s *game.State) { s.Pos = cellF6 })
	f := found(e.act(t, ca, searchAction))
	if !strings.Contains(f, "Vendredi") || !strings.Contains(f, "de passage") {
		t.Fatalf("under the chance: %q", f)
	}
	rng.F = 0.151
	if f := found(e.act(t, ca, searchAction)); f != "" {
		t.Fatalf("over the chance: %q", f)
	}
	// seen 25 h ago: never
	e.clock = e.clock.Add(-25 * time.Hour)
	e.stateOf(t, d, func(s *game.State) {})
	e.clock = e.clock.Add(25 * time.Hour)
	rng.F = 0
	e.stateOf(t, a, func(s *game.State) { s.Vitals[content.Energie] = 100 })
	if f := found(e.act(t, ca, searchAction)); f != "" {
		t.Fatalf("seen 25 h ago: %q", f)
	}
}

func TestSurvivorsAjaxBlockCount(t *testing.T) {
	e, _ := survivorsEnv(t, 0.999)
	ca, a := e.robinson(t)
	_, b := e.survivor(t, "Vendredi")
	e.stateOf(t, a, func(s *game.State) { s.Pos = cellB3 })
	e.stateOf(t, b, func(s *game.State) { s.Pos = cellB3 })
	r := e.act(t, ca, searchAction)
	if want := len(readFixture(t, "ramassage_singulier.txt")); len(r.Blocks) != want {
		t.Fatalf("%d blocks, the retro has %d", len(r.Blocks), want)
	}
	if found(r) == "" {
		t.Fatal("nobody found")
	}
	// the logins are escaped by html/template (the login rule of the accounts forbids markup: tested on the block itself)
	var buf bytes.Buffer
	err := e.h.(*server).pages["blocs"].ExecuteTemplate(&buf, "bloc_social_survivants",
		survivorsData{CSRF: "x", Survivors: []survivorView{{ID: 2, Login: `<script>alert(1)</script>`}}})
	if err != nil || strings.Contains(buf.String(), "<script>") || !strings.Contains(buf.String(), "&lt;script&gt;") {
		t.Fatalf("not escaped: %v %s", err, buf.String())
	}
}

func TestSurvivorsNoneMessage(t *testing.T) {
	e, _ := survivorsEnv(t, 0)
	ca, a := e.robinson(t)
	e.stateOf(t, a, func(s *game.State) { s.Pos = cellB3 })
	r := e.act(t, ca, searchAction)
	if found(r) != "" || !strings.Contains(html.UnescapeString(r.Text()), "Vous n'avez trouvé aucun survivant") || r.Err() {
		t.Fatalf("alone: %q", r.Text())
	}
}

func TestInviteFromSurvivorsGoesBackToJouer(t *testing.T) {
	e, _ := survivorsEnv(t, 0)
	ca, _ := e.robinson(t)
	_, b := e.survivor(t, "Vendredi")
	resp := e.form(t, ca, "/jeu/inviter_ami.html", map[string][]string{"ami": {itoa(int(b))}, "depuis": {"jouer"}})
	if resp.Header.Get("Location") != "/jeu/jouer.html" || flashText(resp) != msgInviteSent {
		t.Fatalf("%q %q", resp.Header.Get("Location"), flashText(resp))
	}
}
