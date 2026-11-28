package web

import (
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/store"
)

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
