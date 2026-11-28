package web

import (
	"html"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

// hakaWeb puts a Pirogue de Haka on B2 of the test island with three offers; the player stands on it with ap points.
func hakaWeb(t *testing.T, ap int) (*testEnv, *http.Cookie) {
	t.Helper()
	edit := func(c *content.Content) {
		c.Terrains[content.HakaTerrain] = content.Terrain{ID: content.HakaTerrain, Name: "Pirogue de Haka", Source: "wiki"}
		is := c.Islands["test"]
		is.Grid[1][1] = content.HakaTerrain
		c.Islands["test"] = is
		for i, id := range []string{"ficelle", "loupe", "boite_de_the"} {
			c.Items[id] = content.Item{ID: id, Name: map[string]string{"ficelle": "Ficelle", "loupe": "Loupe", "boite_de_the": "Boîte de thé"}[id],
				Image: "Ficelle.gif", Category: "artefact", Subcategory: "ressource", Source: "wiki"}
			c.Haka.Offers = append(c.Haka.Offers, content.HakaOffer{ID: "haka_" + id, Item: id, Qty: 2, Price: 20 * (i + 1), Image: "83968792.gif",
				RetroID: 2000 + i, RetroIDSource: "guess", Source: "wiki"})
		}
	}
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", quietWorld, edit, WithRNG(minRNG{}))
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Pos = game.Pos{Island: "test", Row: 1, Col: 1}; s.AP = ap })
	return e, c
}

func TestHakaAjax(t *testing.T) {
	e, c := hakaWeb(t, 20)
	body := e.get(t, c, "/jeu/jouer.html")
	for i, want := range []string{`<a id="2000" href="#"><img`, `src="/wiki-img/83968792.gif"`, "Troquer 2 x Ficelle contre 20 points d&#39;aventure"} {
		if !strings.Contains(body, want) {
			t.Errorf("jouer.html lacks %d %q", i, want)
		}
	}

	// cross-site: 403, nothing traded
	if rec := e.ajaxGet(t, c, "/jeu/action.html?id=2000", map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Errorf("cross-site: status %d", rec.Code)
	}
	if st := e.state(t); st.AP != 20 || st.Inventory["ficelle"] != 0 {
		t.Fatalf("cross-site traded: AP %d, %v", st.AP, st.Inventory)
	}

	got := e.ajaxID(t, c, "2000")
	if len(got.Blocks) != 18 || got.Err() {
		t.Fatalf("%d blocks, error %v: %s", len(got.Blocks), got.Err(), got.Raw)
	}
	if txt := html.UnescapeString(got.Text()); !strings.Contains(txt, "Vous récupérez 2 unités de ficelle") || !strings.Contains(txt, "20 points d'aventure") {
		t.Errorf("result %q", txt)
	}
	if st := e.state(t); st.AP != 0 || st.Inventory["ficelle"] != 2 {
		t.Errorf("after the trade: AP %d, %v", st.AP, st.Inventory)
	}
	// Not enough points: an error message, nothing changes.
	got = e.ajaxID(t, c, "2001")
	if len(got.Blocks) != 18 || !got.Err() || !strings.Contains(html.UnescapeString(got.Text()), "points d'aventure") {
		t.Errorf("refusal: %q", got.Text())
	}
	if st := e.state(t); st.AP != 0 || st.Inventory["loupe"] != 0 {
		t.Errorf("after the refusal: AP %d, %v", st.AP, st.Inventory)
	}
	// An id out of the catalogue.
	if got = e.ajaxID(t, c, "2099"); !got.Err() {
		t.Errorf("unknown offer: %q", got.Text())
	}
}

// An offer of the catalogue out of this week's stock is refused.
func TestHakaAjaxOutOfStock(t *testing.T) {
	e, c := hakaWeb(t, 1000)
	srv := e.h.(*server)
	srv.cfg.World.Haka.OffersPerWeek = 1
	stock := game.WorldAt(srv.content, srv.cfg, e.clock).HakaStock
	for _, o := range srv.content.Haka.Offers {
		if o.ID == stock[0] {
			continue
		}
		if got := e.ajaxID(t, c, strconv.Itoa(o.RetroID)); !got.Err() {
			t.Errorf("%s out of stock: %q", o.ID, got.Text())
		}
	}
	if st := e.state(t); st.AP != 1000 || len(st.Inventory) != 0 {
		t.Errorf("AP %d, %v", st.AP, st.Inventory)
	}
}

// quietWorld leaves only the overrides of the test: no event from the calendar.
func quietWorld(cfg *config.Config) {
	cfg.World.Events.WeekendChance = 0
	cfg.World.Events.MicroPerDay = 0
}

func TestEventBanner(t *testing.T) {
	edit := func(c *content.Content) {
		c.Events.Events = []content.Event{
			{ID: "crocs", Name: "Ca pique les crocs de Loulou depuis qu'ils sont affutés", Kind: content.EventMicro, Text: "Les loups mis KO laissaient tomber 1 pierre d'affutage.",
				Effects: []content.EventEffect{{Type: content.EffectGatherMult, Mult: 2}}, Source: "wiki"},
			{ID: "tempete", Name: "Opération tempête de feuilles", Kind: content.EventWeekend, Text: "Le nombre de Feuilles que les joueurs obtiennent est doublé.",
				Effects: []content.EventEffect{{Type: content.EffectGatherMult, Mult: 2}}, Source: "wiki"},
		}
	}
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", quietWorld, edit)
	c := e.player(t)
	body := e.get(t, c, "/jeu/jouer.html")
	if strings.Contains(body, `id="evenement"`) {
		t.Fatal("banner without event")
	}
	now := e.clock
	for _, id := range []string{"crocs", "tempete"} {
		if _, err := e.st.PutWorldOverride(store.WorldOverride{Kind: store.OverrideEvent, Event: id, Open: true, From: now.Add(-time.Minute), Until: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	body = e.get(t, c, "/jeu/jouer.html")
	ban := strings.Index(body, `id="evenement"`)
	if ban < 0 || ban > strings.Index(body, `id="environnement"`) {
		t.Fatalf("no banner above the environment:\n%s", body)
	}
	for _, want := range []string{"Ca pique les crocs de Loulou depuis qu&#39;ils sont affutés", "Opération tempête de feuilles", "Le nombre de Feuilles que les joueurs obtiennent est doublé."} {
		if !strings.Contains(body, want) {
			t.Errorf("banner without %q", want)
		}
	}
	if strings.Contains(body, "pierre d&#39;affutage") {
		t.Error("the riddle of a micro-event is given away")
	}
	if b := e.get(t, c, "/jeu/objectifs.html"); !strings.Contains(b, "Opération tempête de feuilles") {
		t.Error("objectifs.html without the banner")
	}
	e.clock = now.Add(time.Hour)
	if body := e.get(t, c, "/jeu/jouer.html"); strings.Contains(body, `id="evenement"`) {
		t.Error("banner after the end of the events")
	}
}
