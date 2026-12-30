package extract

import (
	"image"
	_ "image/jpeg"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

const wikiDir = "../../sources/wiki/pages/Main"

func TestID(t *testing.T) {
	cases := map[string]string{
		"Fruits et légumes":      "fruits_et_legumes",
		"Livre d'armes 1":        "livre_d_armes_1",
		"fruits & légumes":       "fruits_et_legumes",
		"  Îlot  ":               "ilot",
		"Hameçon-grappin":        "hamecon_grappin",
		"Statue de l'ancien":     "statue_de_l_ancien",
		"Récupérateur d'eau":     "recuperateur_d_eau",
		"Barrière de corail !!!": "barriere_de_corail",
	}
	for in, want := range cases {
		if got := ID(in); got != want {
			t.Errorf("ID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTerrainsClairiere(t *testing.T) {
	ts, err := Terrains(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	var c *content.Terrain
	for i := range ts {
		if ts[i].ID == "clairiere" {
			c = &ts[i]
		}
	}
	if c == nil {
		t.Fatal("no clairiere terrain")
	}
	if c.Color != "#c9fd63" || c.Banner != "BG_Clairiere.jpg" || !c.CampAllowed || c.Marine {
		t.Errorf("clairiere = %+v", *c)
	}
	if !contains(c.Actions, "installer_son_campement") || !contains(c.Animals, "aigle") {
		t.Errorf("actions %v animals %v", c.Actions, c.Animals)
	}
	for _, tr := range ts {
		if tr.ID == "lagon" && !tr.Marine {
			t.Error("lagon must be marine")
		}
	}
}

// The Shaolan grid comes from the map image (grids/shaolan.txt). It agrees
// with the Shaolan.wiki table except plage 19/18, jungle 12/13, lagon 9/10 and
// montagne 5/4 (same total; the map wins, see data/CHANGES.md).
func TestIslandShaolan(t *testing.T) {
	is, err := Islands(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	var s *content.Island
	for i := range is {
		if is[i].ID == "shaolan" {
			s = &is[i]
		}
	}
	if s == nil {
		t.Fatal("no shaolan island")
	}
	if !s.Start || s.Name != "Shaolan" {
		t.Errorf("start %v name %q", s.Start, s.Name)
	}
	if s.Grid[3][3] != "pirogue_de_haka" || s.Grid[8][8] != "crique_sauvage" {
		t.Errorf("D4 %q I9 %q", s.Grid[3][3], s.Grid[8][8])
	}
	counts := map[string]int{}
	for _, row := range s.Grid {
		for _, id := range row {
			counts[id]++
		}
	}
	want := map[string]int{
		// classic terrains (map image)
		"plage": 19, "jungle": 13, "lisiere": 10, "lagon": 10, "colline": 4, "montagne": 4, // A9 and H7 read on the retro
		"plaine": 4, "barriere_de_corail": 3, "clairiere": 1, "ilot": 1,
		// rare terrains (Shaolan.wiki "Terrains rares" table, same cells on the map)
		"arbre_creux": 1, "crique_sauvage": 1, "epave_pirate": 1, "grotte": 1, // B7 « Grotte » on the retro
		"pirogue_de_haka": 1, "ruine": 1, "site_de_crash": 2, "source": 2,
		"statue_de_l_ancien": 1, "vieille_epave": 1,
	}
	if s.Source != "wiki" {
		t.Errorf("shaolan source %q, want wiki", s.Source)
	}
	// Shaolan.wiki: C1 looks maritime but is land
	if s.Grid[2][0] != "plage" {
		t.Errorf("C1 = %q", s.Grid[2][0])
	}
	if !reflect.DeepEqual(counts, want) {
		t.Errorf("counts = %v\nwant %v", counts, want)
	}
	wantSpecial := map[string]string{
		"A2": "vieille_epave", "B3": "site_de_crash", "B7": "grotte", "C2": "statue_de_l_ancien",
		"C5": "source", "D4": "pirogue_de_haka",
		"D8": "ruine", "E2": "ilot", "F7": "source", "G7": "arbre_creux",
		"H6": "site_de_crash", "I3": "epave_pirate", "I9": "crique_sauvage",
	}
	if !reflect.DeepEqual(s.Special, wantSpecial) {
		t.Errorf("special = %v", s.Special)
	}
	// capitals and the six brothers do not replace the terrain underneath
	if s.Grid[2][2] != "jungle" || s.Grid[2][5] != "colline" {
		t.Errorf("C3 %q C6 %q", s.Grid[2][2], s.Grid[2][5])
	}
}

func TestIslandsFullyFilled(t *testing.T) {
	is, err := Islands(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range is {
		for r, row := range i.Grid {
			for c, id := range row {
				if id == "" || id == "ocean" {
					t.Errorf("%s %s = %q", i.ID, content.CellLabel(r, c), id)
				}
			}
		}
		if i.Source != "wiki" {
			t.Errorf("%s source %q, want wiki", i.ID, i.Source)
		}
	}
	ts, err := Terrains(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range ts {
		if tr.ID == "ocean" {
			t.Error("ocean placeholder terrain must be gone")
		}
	}
}

// Land/sea counts against the caption of each <Île>_environnement.jpg map.
// Shaolan's caption says 67/14 but its map shows 13 sea cells; Shaolan.wiki
// itself notes that A2 and C1 "look maritime but are land".
func TestIslandMapCaptions(t *testing.T) {
	is, err := Islands(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	ts, err := Terrains(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	marine := map[string]bool{}
	for _, tr := range ts {
		marine[tr.ID] = tr.Marine
	}
	want := map[string][2]int{
		"shaolan": {67, 14}, "mokona": {71, 10}, "inaho": {64, 17},
		"karaho": {75, 6}, "melanah": {73, 8}, "namoha": {62, 19},
	}
	got := map[string][2]int{}
	for _, i := range is {
		var land, sea int
		for _, row := range i.Grid {
			for _, id := range row {
				if marine[id] {
					sea++
				} else {
					land++
				}
			}
		}
		got[i.ID] = [2]int{land, sea}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("land/sea = %v\nwant %v", got, want)
	}
}

func TestIslandMapOverridesWiki(t *testing.T) {
	is, err := Islands(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	cell := map[string]string{}
	special := map[string]string{}
	for _, i := range is {
		for r, row := range i.Grid {
			for c, id := range row {
				cell[i.ID+" "+content.CellLabel(r, c)] = id
			}
		}
		for k, v := range i.Special {
			special[i.ID+" "+k] = v
		}
	}
	for k, want := range map[string]string{
		"inaho A3": "pirogue_de_haka", "inaho A4": "plage", // Terrains.wiki and Inaho.wiki: A4
		"mokona B8": "volcan", "mokona B9": "plage", // Terrains.wiki: B6, B9
		"namoha E3": "temple_des_devs", // Temple des devs.wiki; the map is older
		"karaho C4": "ruine", "karaho G4": "colline",
	} {
		if cell[k] != want {
			t.Errorf("%s = %q, want %q", k, cell[k], want)
		}
	}
	if special["namoha E3"] != "temple_des_devs" {
		t.Errorf("namoha E3 special = %q", special["namoha E3"])
	}
}

func TestIslandKarahoRuinFromIslandPage(t *testing.T) {
	is, err := Islands(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range is {
		if i.ID == "karaho" {
			if i.Grid[2][3] != "ruine" || i.Grid[6][3] != "colline" {
				t.Errorf("C4 %q G4 %q", i.Grid[2][3], i.Grid[6][3])
			}
			return
		}
	}
	t.Fatal("no karaho island")
}

func TestResources(t *testing.T) {
	rs, err := Resources(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Resource{}
	for _, r := range rs {
		byID[r.ID] = r
	}
	f := byID["fruits_et_legumes"]
	if !f.Consumable || f.SpoilPerDay != 5 || !reflect.DeepEqual(f.Eat, map[content.Vital]int{"faim": 1, "soif": 1}) {
		t.Errorf("fruits_et_legumes = %+v", f)
	}
	v := byID["viande"]
	if v.SpoilPerDay != 2 || !reflect.DeepEqual(v.Eat, map[content.Vital]int{"faim": 5, "sante": 2, "hygiene": -2}) {
		t.Errorf("viande = %+v", v)
	}
	if b := byID["bois"]; b.Consumable || b.Name != "Bois" || b.Image != "Bois.gif" {
		t.Errorf("bois = %+v", b)
	}
	if _, ok := byID["fer"]; !ok {
		t.Error("minerals missing")
	}
}

func TestActions(t *testing.T) {
	as, err := Actions(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Action{}
	for _, a := range as {
		byID[a.ID] = a
	}
	check := func(id string, want content.Action) {
		t.Helper()
		got, ok := byID[id]
		if !ok {
			t.Errorf("missing action %s", id)
			return
		}
		want.ID, want.Name, want.Image = got.ID, got.Name, got.Image
		want.RetroID, want.RetroIDSource = got.RetroID, got.RetroIDSource // checked by TestRetroIDs
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %+v\nwant %+v", id, got, want)
		}
	}
	check("se_deplacer", content.Action{Kind: "move", Energy: 2, Source: "retro"})
	check("installer_son_campement", content.Action{Kind: "camp_install", Energy: 5, Source: "retro"})
	check("ramasser_des_feuilles", content.Action{Kind: "gather", Energy: 5, Yields: "feuille", Quantity: "normal", Min: 1, Max: 10, Source: "retro"})
	check("couper_du_bois", content.Action{Kind: "gather", Energy: 5, Yields: "bois", Quantity: "high", Requires: "hache_de_bucheron", Source: "wiki"})
	check("ramasser_des_galets", content.Action{Kind: "gather", Energy: 5, Yields: "pierre", Quantity: "small", Source: "wiki"})
	check("prendre_une_douche", content.Action{Kind: "wash", Energy: 0, Vital: "hygiene", Min: 5, Max: 35, CampOnly: true, Requires: "douche", OncePerDay: true, GainPerLevel: 5, Source: "wiki"})
	check("boire_de_l_eau", content.Action{Kind: "drink", Energy: 0, Vital: "soif", Min: 5, Max: 35, CampOnly: true, Requires: "recuperateur_d_eau", OncePerDay: true, GainPerLevel: 5, Source: "wiki"})
	check("recolter_son_champ", content.Action{Kind: "gather", Energy: 0, Yields: "fruits_et_legumes", Quantity: "normal", Requires: "jardin", CampOnly: true, OncePerDay: true, Source: "guess"})
	check("boire_de_l_eau_fraiche", content.Action{Kind: "drink", Energy: 5, Vital: "soif", Min: 5, Max: 15, Disease: 0.05, Source: "guess"})
	check("boire_de_l_eau_de_source", content.Action{Kind: "drink", Energy: 5, Vital: "soif", Min: 10, Max: 30, Disease: 0.05, Source: "guess"})
	check("se_laver", content.Action{Kind: "wash", Energy: 5, Vital: "hygiene", Min: 5, Max: 20, Disease: 0.05, Source: "guess"})
	check("boire_de_l_eau_salee", content.Action{Kind: "drink", Energy: 5, Vital: "soif", Min: 2, Max: 8, Source: "guess"})
	if a := byID["recolter_des_champignons"]; a.Disease != 0.05 || a.Source != "guess" {
		t.Errorf("recolter_des_champignons = %+v", a)
	}
	check("se_baigner_en_eau_vive", content.Action{Kind: "wash", Energy: 5, Vital: "hygiene", Min: 5, Max: 20, Disease: 0.05, Source: "guess"})
	check("faire_une_sieste", content.Action{Kind: "nap", Energy: 0, CampOnly: true, Requires: "hamac", Source: "wiki"})
	if byID["ramasser_des_feuilles"].Image != "Ramasser_des_feuilles.gif" || byID["boire_de_l_eau"].Name != "Boire de l'eau" {
		t.Errorf("names/images: %+v %+v", byID["ramasser_des_feuilles"], byID["boire_de_l_eau"])
	}
}

func TestRecipesFronde(t *testing.T) {
	_, recipes, err := ItemsAndRecipes(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range recipes {
		if r.Item == "fronde" {
			if r.Book != "livre_d_armes_1" || !reflect.DeepEqual(r.Needs, map[string]int{"bois": 10, "feuille": 5, "pierre": 5}) || r.Source != "wiki" {
				t.Errorf("fronde = %+v", r)
			}
			return
		}
	}
	t.Fatal("no fronde recipe")
}

func TestItems(t *testing.T) {
	items, recipes, err := ItemsAndRecipes(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Item{}
	for _, i := range items {
		byID[i.ID] = i
	}
	want := map[string]struct{ cat, slot string }{
		"barque": {"tool", ""}, "hamac": {"camp", ""}, "fronde": {"weapon", "arme"},
		"livre_d_armes_1": {"book", ""}, "veste_en_tissu": {"clothing", "corps"},
		"abri_de_fortune": {"camp", ""}, "ficelle": {"bidouille", ""},
		"bouclier_en_bois": {"shield", "bouclier"}, "hache_de_bucheron": {"artefact", ""},
	}
	for id, w := range want {
		i, ok := byID[id]
		if !ok {
			t.Errorf("missing item %s", id)
			continue
		}
		if i.Category != w.cat || i.Slot != w.slot {
			t.Errorf("%s = %+v, want category %s slot %s", id, i, w.cat, w.slot)
		}
	}
	if b := byID["livre_d_armes_1"]; b.BookLevel != 3 || b.Name != "Livre d'armes 1" {
		t.Errorf("livre_d_armes_1 = %+v", b)
	}
	if d := byID["abri_de_fortune"].Durability; d != 50 {
		t.Errorf("abri_de_fortune durability %d", d)
	}
	recipe := map[string]content.Recipe{}
	for _, r := range recipes {
		recipe[r.Item] = r
	}
	if r := recipe["barque"]; r.Book != "livre_de_peche_4" || !reflect.DeepEqual(r.Needs, map[string]int{"bois": 350, "tissu": 200, "toile_impermeable": 5}) {
		t.Errorf("barque = %+v", r)
	}
	if r := recipe["fleches"]; r.Count != 5 {
		t.Errorf("fleches = %+v", r)
	}
	if r := recipe["veste_en_tissu"]; r.Book != "manuel_de_couture_1" || r.Needs["tissu"] != 100 {
		t.Errorf("veste_en_tissu = %+v", r)
	}
	if _, ok := recipe["hamac"]; ok {
		t.Error("hamac comes with the camp and has no recipe")
	}
	// Coût de fabrication swaps the two moulds; the item page and Livres.wiki win
	if r := recipe["moule_en_sable_a_vert_pour_gros_fer_de_masse"]; r.Book != "livre_du_forgeron_3" || !reflect.DeepEqual(r.Needs, map[string]int{"argile": 100, "sable_a_vert": 100}) {
		t.Errorf("moule gros fer de masse = %+v", r)
	}
	// book outvoted: Coût de fabrication says manuel 2, the item page and Livres.wiki say 3
	if r := recipe["piece_de_cuir"]; r.Book != "manuel_de_survie_3" {
		t.Errorf("piece_de_cuir = %+v", r)
	}
	// Livres.wiki numbers the second Livre du forgeron "1"
	if r := recipe["acier"]; r.Book != "livre_du_forgeron_2" {
		t.Errorf("acier = %+v", r)
	}
	if i := byID["bottes_de_pirate"]; i.Slot != "pieds" {
		t.Errorf("bottes_de_pirate = %+v", i)
	}
	if i := byID["glaive_de_legionnaire"]; i.Category != "weapon" {
		t.Errorf("glaive_de_legionnaire = %+v", i)
	}
}

func TestLevel1(t *testing.T) {
	ls, err := Levels(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(ls) == 0 || ls[0].N != 1 {
		t.Fatalf("levels = %+v", ls)
	}
	want := []content.Objective{{Kind: "own_camp", Count: 1}, {Kind: "own_resource", Target: "fruits_et_legumes", Count: 50}}
	if !reflect.DeepEqual(ls[0].Objectives, want) {
		t.Errorf("level 1 = %+v", ls[0].Objectives)
	}
	byN := map[int]content.Level{}
	for _, l := range ls {
		byN[l.N] = l
	}
	if got := byN[7].Objectives; len(got) != 3 || got[0] != (content.Objective{Kind: "own_item", Target: "livre_de_peche_1", Count: 1}) || got[2] != (content.Objective{Kind: "equipped", Target: "canne_a_peche", Count: 1}) {
		t.Errorf("level 7 = %+v", got)
	}
	if got := byN[5].Objectives; len(got) != 3 || got[2] != (content.Objective{Kind: "own_item", Target: "hamecon", Count: 5}) {
		t.Errorf("level 5 = %+v", got)
	}
}

// TestRetroLevels: objectives read on the retro objectifs.html by the autonomous player (2026-12-01, « Vous êtes au
// niveau 3 » to « 9 »): levels 4 to 8 as on the wiki but the collet tranchant owned, not equipped; levels 9 and 10, absent
// from the wiki, added; 11 and beyond stay generated.
func TestRetroLevels(t *testing.T) {
	ls, err := Levels(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byN := map[int]content.Level{}
	for _, l := range ls {
		byN[l.N] = l
	}
	for n := 3; n <= 10; n++ {
		if byN[n].Source != "retro" {
			t.Errorf("level %d source %q, want retro", n, byN[n].Source)
		}
	}
	if _, ok := byN[11]; ok || len(ls) != maxScriptedLevel {
		t.Errorf("%d levels, want 1 to %d", len(ls), maxScriptedLevel)
	}
	want := map[int][]content.Objective{
		4:  {{Kind: "own_item", Target: "livre_d_armes_1", Count: 1}, {Kind: "own_resource", Target: "viande", Count: 25}, {Kind: "equipped", Target: "fronde", Count: 1}},
		5:  {{Kind: "own_item", Target: "manuel_de_survie_1", Count: 1}, {Kind: "own_item", Target: "ficelle", Count: 10}, {Kind: "own_item", Target: "hamecon", Count: 5}},
		6:  {{Kind: "own_item", Target: "livre_de_chasse_1", Count: 1}, {Kind: "own_resource", Target: "viande", Count: 50}, {Kind: "own_item", Target: "collet_tranchant", Count: 1}},
		7:  {{Kind: "own_item", Target: "livre_de_peche_1", Count: 1}, {Kind: "own_resource", Target: "poisson", Count: 25}, {Kind: "equipped", Target: "canne_a_peche", Count: 1}},
		8:  {{Kind: "own_resource", Target: "coquillage", Count: 100}, {Kind: "own_resource", Target: "tole", Count: 100}, {Kind: "own_resource", Target: "bois", Count: 100}, {Kind: "friends", Count: 3}},
		9:  {{Kind: "own_resource", Target: "silex", Count: 100}, {Kind: "own_resource", Target: "os", Count: 100}, {Kind: "own_resource", Target: "tissu", Count: 100}},
		10: {{Kind: "own_item", Target: "lingette_parfumee", Count: 1}},
	}
	for n, w := range want {
		if !reflect.DeepEqual(byN[n].Objectives, w) {
			t.Errorf("level %d = %+v, want %+v", n, byN[n].Objectives, w)
		}
	}
}

func TestAptitudes(t *testing.T) {
	as, err := Aptitudes(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Aptitude{}
	for _, a := range as {
		byID[a.ID] = a
	}
	if a := byID["peche"]; a.Max != 30 || len(a.Requires) != 0 {
		t.Errorf("peche = %+v", a)
	}
	if a := byID["architecture"]; !reflect.DeepEqual(a.Requires, map[string]int{"construction": 15}) || a.Max != 30 {
		t.Errorf("architecture = %+v", a)
	}
	if a := byID["maitrise_du_feu"]; !reflect.DeepEqual(a.Requires, map[string]int{"maitrise_de_la_nature": 5}) {
		t.Errorf("maitrise_du_feu = %+v", a)
	}
	want := map[string]int{"chasse": 20, "bivouac": 20, "scout": 10, "maitrise_de_la_terre": 10}
	if a := byID["secret_du_chasseur"]; !reflect.DeepEqual(a.Requires, want) {
		t.Errorf("secret_du_chasseur = %+v", a)
	}
	if a := byID["medecine"]; !reflect.DeepEqual(a.Requires, map[string]int{"premiers_soins": 20, "maitrise_de_l_eau": 30, "maitrise_de_la_nature": 20}) {
		t.Errorf("medecine = %+v", a)
	}
	// Plan 4: the aptitudes of the Ancients are extracted, marked ancient (raised only by their idol).
	if a, ok := byID["colonisation"]; !ok || !a.Ancient || len(a.Requires) != 0 {
		t.Errorf("colonisation = %+v", a)
	}
	for id, a := range byID {
		if a.Ancient && !map[string]bool{"colonisation": true, "genie_logistique": true, "instinct_predateur": true, "main_guerisseuse": true, "symbiose": true}[id] {
			t.Errorf("%s marked ancient", id)
		}
	}
}

func TestDataLoads(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	if c.Items["barque"].ID == "" || c.Items["hamac"].ID == "" {
		t.Error("barque and hamac must exist")
	}
	var ids []string
	for id := range c.Islands {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	if !reflect.DeepEqual(ids, []string{"inaho", "karaho", "melanah", "mokona", "namoha", "nowel", "shaolan"}) {
		t.Errorf("islands = %v", ids)
	}
}

func TestDataStartCell(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	island, row, col, err := c.StartPos()
	if err != nil {
		t.Fatal(err)
	}
	if !c.Islands[island].Start {
		t.Errorf("%s is not a start island", island)
	}
	id := c.Islands[island].Grid[row][col]
	if sp, ok := c.Islands[island].Special[content.CellLabel(row, col)]; ok {
		id = sp
	}
	if tr := c.Terrains[id]; tr.ID != "plage" || !tr.CampAllowed {
		t.Errorf("start cell %s %s is %q (camp_allowed=%v)", island, content.CellLabel(row, col), id, tr.CampAllowed)
	}
}

const imagesDir = "../../sources/wiki/images"

// exactFiles lists the wiki images by exact name (the Windows file system ignores case).
func exactFiles(t *testing.T) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(imagesDir)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]bool{}
	for _, e := range entries {
		m[e.Name()] = true
	}
	return m
}

func TestTerrainImagesExist(t *testing.T) {
	ts, err := Terrains(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	files := exactFiles(t)
	for _, tr := range ts {
		if tr.Image == "" || !files[tr.Image] {
			t.Errorf("%s: image %q not in %s", tr.ID, tr.Image, imagesDir)
		}
	}
}

func TestIslandMaps(t *testing.T) {
	is, err := Islands(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	files := exactFiles(t)
	for _, i := range is {
		want := i.Name + "_environnement.jpg"
		if i.ID == "shaolan" {
			want = "Carte_shaolan.jpg"
		}
		if i.MapImage != want || !files[i.MapImage] {
			t.Errorf("%s: map_image %q, want %q (present: %v)", i.ID, i.MapImage, want, files[i.MapImage])
			continue
		}
		f, err := os.Open(filepath.Join(imagesDir, i.MapImage))
		if err != nil {
			t.Fatal(err)
		}
		cfg, _, err := image.DecodeConfig(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		g := i.MapGrid
		if cfg.Width != g.Width || cfg.Height != g.Height || g.Cell <= 0 {
			t.Errorf("%s: map_grid %+v, image is %dx%d", i.ID, g, cfg.Width, cfg.Height)
		}
	}
}

const assetImagesDir = "../../assets/wiki-img"

func TestResourceImagesExist(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(assetImagesDir)
	if err != nil {
		t.Fatal(err)
	}
	served := map[string]bool{}
	for _, e := range entries {
		served[e.Name()] = true
	}
	for _, id := range sortedKeys(c.Resources) {
		if img := c.Resources[id].Image; img == "" || !served[img] {
			t.Errorf("resource %s: image %q not in %s", id, img, assetImagesDir)
		}
	}
	var missing []string
	for _, id := range sortedKeys(c.Items) {
		if img := c.Items[id].Image; img != "" && !served[img] {
			missing = append(missing, id+" ("+img+")")
		}
	}
	if len(missing) > 0 {
		t.Logf("known gap: %d item image(s) not archived: %v", len(missing), missing)
	}
}

// The default disease config names real actions and diseases, and every random disease has a severity.
func TestDiseaseConfigMatchesData(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	d := config.Default().Disease
	for _, id := range d.HealthSensitive {
		if c.Actions[id].Disease <= 0 {
			t.Errorf("health-sensitive action %q missing or without risk", id)
		}
	}
	for _, id := range d.NotRandom {
		if _, ok := c.Diseases[id]; !ok {
			t.Errorf("not_random disease %q missing", id)
		}
	}
	for _, id := range []string{"recolter_des_champignons", "se_baigner_en_eau_vive", "se_laver"} {
		if c.Actions[id].Disease <= 0 {
			t.Errorf("risky action %q has no risk", id)
		}
	}
	if c.Actions["boire_de_l_eau_salee"].Disease != 0 {
		t.Error("eau salée must be safe")
	}
}

func TestDataBearPants(t *testing.T) {
	c, err := content.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	p := c.Items["pantalon_en_peau_d_ours_blanc"]
	if p.Slot != "jambes" || p.Defense != 15 || p.Durability != 40 || p.Image != "Pantalonours.gif" {
		t.Fatalf("pantalon en peau d'ours blanc: %+v", p)
	}
	if c.Items["veste_en_cuir"].Slot != "corps" {
		t.Fatalf("veste en cuir clobbered: %+v", c.Items["veste_en_cuir"])
	}
}

func TestRetroIDs(t *testing.T) {
	as, err := Actions(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]string{}
	for _, a := range as {
		if a.RetroID <= 0 || a.RetroIDSource != "retro" && a.RetroIDSource != "guess" {
			t.Errorf("%s: retro_id %d (%q)", a.ID, a.RetroID, a.RetroIDSource)
		}
		if a.RetroIDSource == "guess" && a.RetroID < 1000 {
			t.Errorf("%s: guessed retro_id %d below 1000", a.ID, a.RetroID)
		}
		if o, dup := seen[a.RetroID]; dup {
			t.Errorf("retro_id %d for %s and %s", a.RetroID, o, a.ID)
		}
		seen[a.RetroID] = a.ID
	}
	for id := range retroIDs {
		found := false
		for _, a := range as {
			found = found || a.ID == id
		}
		if !found {
			t.Errorf("retroIDs lists %s, which is not extracted", id)
		}
	}
}
