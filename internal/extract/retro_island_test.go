package extract

import (
	"reflect"
	"slices"
	"strings"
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

// The Shaolan fixes of the retro in the extraction: C2 is a jungle under the statue (retro), the other statues have a
// guessed terrain under them; the ruins and the statue offer Chercher des survivants and Fouiller les lieux (a#21);
// « Ramasser ce qui traîne » is a#135; the six brothers are read from Les six frères.wiki, Chuck a#1126 at every hour.
func TestRetroShaolanPlaces(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, is := range b.Islands {
		want := map[string]string{"shaolan": "C2", "mokona": "H7", "inaho": "C5", "karaho": "A1", "melanah": "C7"}[is.ID]
		if want == "" {
			continue
		}
		u, ok := is.Under[want]
		if !ok || len(is.Under) != 1 || (is.ID == "shaolan") != (u.Source == "retro") {
			t.Errorf("%s under %v", is.ID, is.Under)
		}
		if is.ID == "shaolan" && u.Terrain != "jungle" {
			t.Errorf("shaolan C2 under %q", u.Terrain)
		}
	}
	terr := map[string]content.Terrain{}
	for _, tr := range b.Terrains {
		terr[tr.ID] = tr
	}
	for _, id := range []string{ruinTerrain, statueTerrain} {
		if acts := terr[id].Actions; !slices.Contains(acts, "chercher_des_survivants") || !slices.Contains(acts, "fouiller_les_lieux") {
			t.Errorf("%s actions %v", id, acts)
		}
	}
	for _, a := range b.Actions {
		if a.ID == "fouiller_les_lieux" && (a.RetroID != 21 || a.RetroIDSource != "retro" || a.Name != "Fouiller les lieux") {
			t.Errorf("fouiller_les_lieux %+v", a)
		}
	}
	q := b.Files["quests/la_chasse_aux_animaux_dangereux.yaml"].(content.Quest)
	if a := q.Steps[0].Action; a.Name != "Ramasser ce qui traîne" || a.RetroID != 135 || a.RetroIDSource != "retro" {
		t.Errorf("ramasser %+v", a)
	}
	if a := q.Steps[1].Action; a.RetroIDSource != "guess" || a.RetroID < 4000 {
		t.Errorf("amanites %+v", a)
	}
	br := b.Files["brothers.yaml"].(content.Brothers)
	cells := map[string]string{}
	trades := map[string]int{}
	for _, x := range br.List {
		cells[x.ID] = x.Island + " " + x.Cell + " " + strings.Join(x.Hours, ",")
		trades[x.ID] = len(x.Trades)
		if !x.AnyHour || (x.ID == "chuck") != (x.HoursSource == "retro") || (x.ID == "chuck") != (x.Action.RetroID == 1126) {
			t.Errorf("%s: any hour %v, a#%d", x.ID, x.AnyHour, x.Action.RetroID)
		}
	}
	wantCells := map[string]string{"chuck": "shaolan C6 01:00-07:30", "jack": "inaho E5 10:00-16:00",
		"vince": "namoha E6 03:00-04:00,11:00-12:00,19:00-20:00", "zack": "karaho I9 14:00-18:00",
		"buck": "mokona E2 08:00-12:00", "mike": "melanah G7 16:00-22:00"}
	if !reflect.DeepEqual(cells, wantCells) {
		t.Errorf("brothers %v", cells)
	}
	// Zack's hunting artefacts and the sécateur are not extracted: 2 of his 6 trades are kept
	if want := map[string]int{"chuck": 4, "jack": 4, "vince": 6, "zack": 2, "buck": 4, "mike": 7}; !reflect.DeepEqual(trades, want) {
		t.Errorf("trades %v", trades)
	}
}
