package extract

import (
	"reflect"
	"sort"
	"testing"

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

// Shaolan.wiki terrain table versus the Terrains.wiki coordinates: plage (18)
// and plaine (4) have no coordinates anywhere on the wiki and fill the empty
// cells (heuristic, source guess). Terrains.wiki lists 5 montagnes where the
// table says 4, so with 23 empty cells for 24 missing ones the table's 13th
// jungle cannot be placed (see data/CHANGES.md).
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
		// classic terrains (Shaolan.wiki table; montagne 5 / jungle 12 as documented)
		"plage": 18, "jungle": 12, "lisiere": 11, "lagon": 10, "colline": 4, "montagne": 5,
		"plaine": 4, "barriere_de_corail": 3, "clairiere": 1, "ilot": 1,
		// rare terrains (Shaolan.wiki "Terrains rares" table)
		"arbre_creux": 1, "crique_sauvage": 1, "epave_pirate": 1, "grotte_humide": 1,
		"pirogue_de_haka": 1, "ruine": 1, "site_de_crash": 2, "source": 2,
		"statue_de_l_ancien": 1, "vieille_epave": 1,
	}
	if s.Source != "guess" {
		t.Errorf("shaolan source %q, want guess (heuristic fill)", s.Source)
	}
	// Shaolan.wiki: C1 looks maritime but is land
	if s.Grid[2][0] != "plage" {
		t.Errorf("C1 = %q", s.Grid[2][0])
	}
	if !reflect.DeepEqual(counts, want) {
		t.Errorf("counts = %v\nwant %v", counts, want)
	}
	wantSpecial := map[string]string{
		"A2": "vieille_epave", "B3": "site_de_crash", "B7": "grotte_humide", "C2": "statue_de_l_ancien",
		"C3": "capitale", "C5": "source", "C6": "les_six_freres", "D4": "pirogue_de_haka",
		"D8": "ruine", "E2": "ilot", "F6": "capitale", "F7": "source", "G7": "arbre_creux",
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
		// Inaho: only plage is short, by exactly the number of empty cells
		if i.ID == "inaho" && i.Source != "wiki" {
			t.Errorf("inaho source %q, want wiki", i.Source)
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
	if b := byID["bois"]; b.Consumable || b.Name != "Bois" || b.Image != "45343258.gif" {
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
		if got != want {
			t.Errorf("%s = %+v\nwant %+v", id, got, want)
		}
	}
	check("se_deplacer", content.Action{Kind: "move", Energy: 2, Source: "wiki"})
	check("installer_son_campement", content.Action{Kind: "camp_install", Energy: 0, Source: "wiki"})
	check("ramasser_des_feuilles", content.Action{Kind: "gather", Energy: 5, Yields: "feuille", Quantity: "normal", Source: "wiki"})
	check("couper_du_bois", content.Action{Kind: "gather", Energy: 5, Yields: "bois", Quantity: "high", Requires: "hache_de_bucheron", Source: "wiki"})
	check("ramasser_des_galets", content.Action{Kind: "gather", Energy: 5, Yields: "pierre", Quantity: "normal", Source: "guess"})
	check("prendre_une_douche", content.Action{Kind: "wash", Energy: 5, Vital: "hygiene", Min: 5, Max: 35, CampOnly: true, Requires: "douche", Source: "wiki"})
	check("boire_de_l_eau", content.Action{Kind: "drink", Energy: 5, Vital: "soif", Min: 5, Max: 35, CampOnly: true, Requires: "recuperateur_d_eau", Source: "wiki"})
	check("se_laver", content.Action{Kind: "wash", Energy: 5, Vital: "hygiene", Min: 5, Max: 20, Source: "guess"})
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
		"bouclier_en_bois": {"shield", "bouclier"}, "hache_de_bucheron": {"tool", ""},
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

func TestAptitudes(t *testing.T) {
	as, err := Aptitudes(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Aptitude{}
	for _, a := range as {
		byID[a.ID] = a
	}
	if a := byID["peche"]; a.Max != 30 || a.RequiresAptitude != "" {
		t.Errorf("peche = %+v", a)
	}
	if a := byID["architecture"]; a.RequiresAptitude != "construction" || a.RequiresPoints != 15 || a.Max != 30 {
		t.Errorf("architecture = %+v", a)
	}
	if a := byID["maitrise_du_feu"]; a.RequiresAptitude != "maitrise_de_la_nature" || a.RequiresPoints != 5 {
		t.Errorf("maitrise_du_feu = %+v", a)
	}
	if _, ok := byID["colonisation"]; ok {
		t.Error("aptitudes des Anciens are not modeled")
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
	if !reflect.DeepEqual(ids, []string{"inaho", "karaho", "melanah", "mokona", "namoha", "shaolan"}) {
		t.Errorf("islands = %v", ids)
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
