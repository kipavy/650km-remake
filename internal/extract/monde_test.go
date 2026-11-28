package extract

import (
	"strings"
	"testing"

	"km650/internal/content"
)

// TestQuestItemsExtracted: the objects of « Objets de quête » are extracted once, in the category of objets_quete.html
// ("quete"); the idols of the Ancients and their 5 aptitudes too (plan 4, socle).
func TestQuestItemsExtracted(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	items := map[string]content.Item{}
	for _, it := range b.Items {
		items[it.ID] = it
	}
	for _, id := range []string{"sucre_d_orge", "tete_de_grinch", "boule_de_neige", "fronde_a_neige", "morceau_gauche_du_parchemin",
		"morceau_droit_du_parchemin", "parchemin_use", "parchemin_ensanglante", "gant_vert", "parchemin_tachete_de_rouge",
		"lanterne_eternelle", "avis_de_recherche", "verre_kaleidoscopique", "2eme_rouleau_de_rackham", "cle_de_feu"} {
		it, ok := items[id]
		switch {
		case !ok:
			t.Errorf("%s not extracted", id)
		case it.Category != "quete" || it.Source != "wiki" || it.Use != nil || it.RetroID != 0:
			t.Errorf("%s: %+v", id, it)
		}
	}
	// The treasure map keeps its capture ids; an object already known elsewhere keeps its own sheet.
	if it := items["carte_au_tresor"]; it.RetroID != 284 || it.Category != "quete" {
		t.Errorf("carte_au_tresor: %+v", it)
	}
	resources := map[string]bool{}
	for _, r := range b.Resources {
		resources[r.ID] = true
		if items[r.ID].ID != "" {
			t.Errorf("%s is both a resource and an item", r.ID)
		}
	}

	idols := map[string]string{"idole_d_inaho": "genie_logistique", "idole_de_karaho": "main_guerisseuse", "idole_de_melanah": "colonisation",
		"idole_de_mokona": "instinct_predateur", "idole_de_shaolan": "symbiose"}
	apts := map[string]content.Aptitude{}
	for _, a := range b.Aptitudes {
		apts[a.ID] = a
	}
	for id, apt := range idols {
		it := items[id]
		if it.Category != "artefact" || it.Subcategory != "speciaux" || it.Use == nil || len(it.Use.Aptitude) != 1 || it.Use.Aptitude[apt] != 1 ||
			it.RetroIDSource != "guess" || it.RetroID < 3000 {
			t.Errorf("%s: %+v (use %+v)", id, it, it.Use)
		}
		a, ok := apts[apt]
		if !ok || !a.Ancient || a.Source != "wiki" || a.Max != aptitudeMax || a.Description == "" || len(a.Requires) != 0 {
			t.Errorf("aptitude %s: %+v", apt, a)
		}
	}
	n := 0
	for _, a := range b.Aptitudes {
		if a.Ancient {
			n++
		}
	}
	if n != 5 {
		t.Errorf("%d aptitudes of the Ancients, want 5", n)
	}
}

// The world steps of the sub-plans write only the files they own (plan 4, distribution table).
func TestWorldStepsEmpty(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	owned := map[string]bool{"events.yaml": true, "haka.yaml": true, "tickets.yaml": true, "nowel.yaml": true, "ancients.yaml": true}
	for name := range b.Files {
		if !owned[name] && !strings.HasPrefix(name, "ruins/") && !strings.HasPrefix(name, "quests/") {
			t.Errorf("file %s is owned by no sub-plan", name)
		}
	}
}
