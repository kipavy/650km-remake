package extract

import (
	"reflect"
	"strings"
	"testing"

	"km650/internal/content"
)

func TestEventsExtracted(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	ev, ok := b.Files["events.yaml"].(content.Events)
	if !ok {
		t.Fatalf("events.yaml: %T", b.Files["events.yaml"])
	}
	byID := map[string]content.Event{}
	kinds := map[string]int{}
	for _, e := range ev.Events {
		byID[e.ID] = e
		kinds[e.Kind]++
		if e.Source != "wiki" || e.Name == "" || e.Text == "" || e.Date == "" || len(e.Effects) == 0 {
			t.Errorf("%s: %+v", e.ID, e)
		}
	}
	if kinds[content.EventWeekend] < 10 || kinds[content.EventMicro] < 10 {
		t.Errorf("kinds %v", kinds)
	}
	tempete := byID["operation_tempete_de_feuilles"]
	if want := []content.EventEffect{{Type: content.EffectGatherMult, Resources: []string{"feuille"}, Mult: 2}}; !reflect.DeepEqual(tempete.Effects, want) ||
		tempete.Kind != content.EventWeekend || !strings.Contains(tempete.Text, "doublé") {
		t.Errorf("tempête de feuilles: %+v", tempete)
	}
	if e := byID["de_l_huile_de_coude_dans_les_semelles"]; len(e.Effects) != 1 || e.Effects[0].Type != content.EffectEnergyMult || e.Effects[0].Mult != 0.5 {
		t.Errorf("huile de coude: %+v", e)
	}
	loulou := byID["crocs_de_loulou"]
	if loulou.Kind != content.EventMicro || loulou.Effects[0].Animal != "loup" || loulou.Effects[0].Loot["pierre_d_affutage"] != 1 ||
		loulou.Name != "Ca pique les crocs de Loulou depuis qu'ils sont affutés" {
		t.Errorf("crocs de Loulou: %+v", loulou)
	}
	// The objects an event gives exist: in items.yaml, resources.yaml or events.yaml (artefacts without a modelled use).
	known := knownIDs(b)
	for _, e := range ev.Events {
		for _, f := range e.Effects {
			for id := range f.Loot {
				if !known[id] {
					t.Errorf("%s: unknown loot %s", e.ID, id)
				}
			}
		}
	}
	for _, it := range ev.Items {
		if it.Category != "artefact" || it.Subcategory == "" || it.Image == "" || it.Source != "wiki" {
			t.Errorf("event item %+v", it)
		}
	}
}
