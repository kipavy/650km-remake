package extract

import (
	"reflect"
	"slices"
	"testing"

	"km650/internal/content"
)

// Shaolan as the retro shows it (joueur autonome, 2026-12-01): B-7 « Grotte », D-8 « Marae huna », I-3 « Epave
// pirate », I-9 « Repère des dauphins », and D-4 refused on foot.
func TestRetroShaolanCells(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	islands := map[string]content.Island{}
	for _, is := range b.Islands {
		islands[is.ID] = is
	}
	s := islands["shaolan"]
	if s.Grid[1][6] != "grotte" || s.Special["B7"] != "grotte" {
		t.Errorf("B7 grid %q special %q, want grotte", s.Grid[1][6], s.Special["B7"])
	}
	if got := s.Names["D8"]; got != (content.CellName{Name: "Marae huna", Source: "retro"}) {
		t.Errorf("D8 name %+v", got)
	}
	if !reflect.DeepEqual(s.Water, []string{"D4"}) || s.Grid[3][3] != "pirogue_de_haka" {
		t.Errorf("water %v, D4 %q", s.Water, s.Grid[3][3])
	}
	// the other islands name their ruins after Terrains.wiki (guess), on the ruine cell of the map
	want := map[string]map[string]content.CellName{
		"mokona":  {"D8": {Name: "La crypte du Krak", Source: "guess"}},
		"inaho":   {"F3": {Name: "Dédale d'Omphalos", Source: "guess"}},
		"karaho":  {"C4": {Name: "Karakula", Source: "guess"}},
		"melanah": {"G8": {Name: "Mit-Rahina", Source: "guess"}},
	}
	for id, w := range want {
		if !reflect.DeepEqual(islands[id].Names, w) {
			t.Errorf("%s names %v, want %v", id, islands[id].Names, w)
		}
		if islands[id].Water != nil {
			t.Errorf("%s water %v", id, islands[id].Water)
		}
	}
	if n := islands["namoha"].Names; n != nil {
		t.Errorf("namoha has no ruins, names %v", n)
	}
	terrains := map[string]content.Terrain{}
	for _, tr := range b.Terrains {
		terrains[tr.ID] = tr
	}
	for id, name := range map[string]string{"epave_pirate": "Epave pirate", "crique_sauvage": "Repère des dauphins"} {
		if tr := terrains[id]; tr.Name != name || tr.Source != "retro" {
			t.Errorf("%s: %q (%s), want %q (retro)", id, tr.Name, tr.Source, name)
		}
	}
	// the cove: the four actions of the plage seen on the retro (a#63, a#5, a#9, a#12), « Se laver » shown « Se baigner »
	if got, want := terrains["crique_sauvage"].Actions, []string{"boire_de_l_eau_salee", "ramasser_des_coquillages", "ramasser_des_galets", "se_laver"}; !slices.Equal(got, want) {
		t.Errorf("crique_sauvage actions %v, want %v", got, want)
	}
	actions := map[string]content.Action{}
	for _, a := range b.Actions {
		actions[a.ID] = a
	}
	for id, w := range map[string]struct {
		id   int
		name string
	}{"boire_de_l_eau_salee": {63, "Boire de l'eau salée"}, "ramasser_des_coquillages": {5, "Ramasser des coquillages"}, "ramasser_des_galets": {9, "Ramasser des galets"}, "se_laver": {12, "Se baigner"}} {
		if a := actions[id]; a.RetroID != w.id || a.RetroIDSource != "retro" || a.Name != w.name {
			t.Errorf("%s: a#%d %q (%s), want a#%d %q (retro)", id, a.RetroID, a.Name, a.RetroIDSource, w.id, w.name)
		}
	}
	if tr := terrains["pirogue_de_haka"]; tr.Marine {
		t.Error("the pirogue terrain stays land; only Shaolan D4 is water")
	}
}
