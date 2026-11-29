package extract

import (
	"reflect"
	"strings"
	"testing"

	"km650/internal/content"
)

func TestAnimals(t *testing.T) {
	as, err := Animals(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Animal{}
	for _, a := range as {
		byID[a.ID] = a
	}
	if len(as) != 47 {
		t.Errorf("%d animals, want 47", len(as))
	}
	ours := byID["ours_blanc"]
	want := content.Animal{ID: "ours_blanc", Name: "Ours Blanc", Image: "Ours_Blanc.gif", Level: 30,
		AttackMin: 30, AttackMax: 90, LifeMin: 60, LifeMax: 120,
		Loot: map[string]int{"viande": 30, "os": 25, "graisse_animale": 5, "fourrure_d_ours_blanc": 4},
		AP:   40, Source: "wiki"}
	if !reflect.DeepEqual(ours, want) {
		t.Errorf("ours_blanc = %+v\nwant %+v", ours, want)
	}
	// AP: 2 read on the retro combat.html (animalRetroAP), none in the wiki loot
	if a := byID["araignee_matoutou"]; a.AP != 2 || a.Loot["viande"] != 1 || a.Marine {
		t.Errorf("araignee_matoutou = %+v", a)
	}
	if a := byID["calamar_geant"]; !a.Marine || a.AP != 50 {
		t.Errorf("calamar_geant = %+v", a)
	}
}

func TestDiseases(t *testing.T) {
	ds, err := Diseases(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Disease{}
	for _, d := range ds {
		byID[d.ID] = d
	}
	if len(ds) != 12 {
		t.Errorf("%d diseases, want 12", len(ds))
	}
	f := byID["fievre"]
	if !reflect.DeepEqual(f.PerHour, map[content.Vital]float64{content.Hygiene: -5, content.Sante: -1}) || f.DurationHours != 15 || f.Name != "Fièvre" {
		t.Errorf("fievre = %+v", f)
	}
	if !reflect.DeepEqual(f.Remedies, []string{"anti_fievre_leger", "anti_fievre_moyen", "anti_fievre_fort", "tube_d_aspirine"}) {
		t.Errorf("fievre remedies = %v", f.Remedies)
	}
	if d := byID["diarrhee"]; d.Severity != 1 || d.Source != "wiki" || d.PerHour[content.Sante] != -0.5 {
		t.Errorf("diarrhee = %+v", d)
	}
	if d := byID["tuberculose"]; d.Severity != 4 || d.Source != "wiki" || d.DurationHours != 48 {
		t.Errorf("tuberculose = %+v", d)
	}
	if d := byID["rhume"]; d.Severity != 1 || d.Source != "wiki" || d.Remedies[0] != "anti_rhume_leger" {
		t.Errorf("rhume = %+v", d)
	}
	// severities and the poison léger row of the official help (forum:42189.1)
	if d := byID["abces"]; d.Severity != 2 || d.Source != "wiki" {
		t.Errorf("abces = %+v", d)
	}
	if d := byID["poison_leger"]; d.Severity != 2 || d.Source != "forum" || d.DurationHours != 48 || d.PerHour[content.Sante] != -2 {
		t.Errorf("poison_leger = %+v", d)
	}
	if d := byID["poison_virulent"]; d.Severity != 4 {
		t.Errorf("poison_virulent severity = %d", d.Severity)
	}
	if d := byID["poison_virulent"]; len(d.Remedies) != 0 || d.PerHour[content.Energie] != -5 {
		t.Errorf("poison_virulent = %+v", d)
	}
}

func TestItemStats(t *testing.T) {
	items, _, err := ItemsAndRecipes(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Item{}
	for _, i := range items {
		byID[i.ID] = i
	}
	type stats struct {
		Attack, Defense, Hunt, Fish, Durability int
		TwoHanded                               bool
		Ammo, WeaponType                        string // Ammo joined by ","
	}
	want := map[string]stats{
		"coutelas_en_os":             {Attack: 7, Hunt: 1, Durability: 15, WeaponType: "corps_a_corps"},
		"hache_rudimentaire":         {Attack: 10, Hunt: 5, Defense: 10, Durability: 30, WeaponType: "corps_a_corps"},
		"sagaie":                     {Attack: 7, Hunt: 1, Defense: 6, Durability: 20, TwoHanded: true, WeaponType: "hast"},
		"hache_de_ceremonie":         {Attack: 80, Hunt: 10, Defense: -25, Durability: 30, TwoHanded: true, WeaponType: "corps_a_corps"},
		"boomerang_en_os":            {Attack: 50, Hunt: 2, Durability: 3, WeaponType: "distance"},
		"fronde":                     {Attack: 5, Hunt: 1, Durability: 20, TwoHanded: true, Ammo: "silex", WeaponType: "distance"},
		"arc_rudimentaire":           {Attack: 2, Hunt: 5, Defense: -2, Durability: 60, TwoHanded: true, Ammo: "fleches,fleches_doum_doum,fleches_des_anciens", WeaponType: "distance"},
		"arc_des_anciens":            {Attack: 5, Durability: 80, TwoHanded: true, Ammo: "fleches,fleches_doum_doum,fleches_des_anciens", WeaponType: "distance"},
		"griffe_droite_d_ours_blanc": {Attack: 25, Defense: 6, Durability: 100},
		"fleches":                    {Attack: 10},
		"bouclier_en_os":             {Defense: 15, Attack: -1, Durability: 50},
		"calot_en_tissu":             {Defense: 2, Durability: 10},
		"canne_a_peche":              {Fish: 5, Durability: 15},
	}
	for id, w := range want {
		i, ok := byID[id]
		if !ok {
			t.Errorf("missing item %s", id)
			continue
		}
		got := stats{i.Attack, i.Defense, i.Hunt, i.Fish, i.Durability, i.TwoHanded, strings.Join(i.Ammo, ","), i.WeaponType}
		if got != w {
			t.Errorf("%s = %+v, want %+v", id, got, w)
		}
	}
}

func TestUsableItems(t *testing.T) {
	items, _, err := ItemsAndRecipes(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Item{}
	for _, i := range items {
		byID[i.ID] = i
	}
	want := map[string]content.ItemUse{
		"sachet_de_the":             {Vital: map[content.Vital]int{content.Energie: 30}},
		"graines_de_guarana":        {Vital: map[content.Vital]int{content.Energie: 50}, MaxEnergy: 50},
		"barre_de_cereales":         {Vital: map[content.Vital]int{content.Faim: 30}},
		"cafe_chaud":                {Vital: map[content.Vital]int{content.Sante: 100, content.Faim: 100, content.Soif: 100, content.Hygiene: 100}},
		"baril_de_vin":              {Vital: map[content.Vital]int{content.Sante: 50, content.Soif: 50, content.Hygiene: -50}},
		"tube_d_aspirine":           {Cures: []string{"fievre", "infection"}},
		"fiole_d_anti_poison_leger": {Cures: []string{"poison_leger"}, ReduceDiseaseHours: 2},
		"pet_de_lapin":              {LeaveComa: true},
		"machette_a_bois":           {Gather: map[string]float64{"bois": 0.10}, DurationHours: 120},
		"escabeau":                  {Gather: map[string]float64{"bois": 0.5, "feuille": 0.5, "fruits_et_legumes": 0.5}, DurationHours: 72},
		"anti_fievre_leger":         {Cures: []string{"fievre"}, ReduceDiseaseHours: 10},
		"baume_de_soins_leger":      {Vital: map[content.Vital]int{content.Sante: 5}},
		"anti_abces_leger":          {Cures: []string{"abces"}, ReduceDiseaseHours: 4},
		"vaccin":                    {Cures: []string{"grippe", "tuberculose"}},
	}
	for id, w := range want {
		i, ok := byID[id]
		if !ok || i.Use == nil {
			t.Errorf("item %s missing or not usable: %+v", id, i)
			continue
		}
		if !reflect.DeepEqual(*i.Use, w) {
			t.Errorf("%s use = %+v, want %+v", id, *i.Use, w)
		}
	}
	if i := byID["sachet_de_the"]; i.Category != "artefact" || i.Source != "wiki" || i.Image != "Sachet_de_thé.gif" {
		t.Errorf("sachet_de_the = %+v", i)
	}
	for _, id := range []string{"coutelas_en_os", "hache_de_bucheron", "canne_a_peche", "douche"} {
		if byID[id].Use != nil {
			t.Errorf("%s must not be usable: %+v", id, *byID[id].Use)
		}
	}
}

func TestExtractReconciles(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	animals := map[string]bool{}
	for _, a := range b.Animals {
		animals[a.ID] = true
	}
	for _, tr := range b.Terrains {
		for _, a := range tr.Animals {
			if !animals[a] {
				t.Errorf("terrain %s: unknown animal %s", tr.ID, a)
			}
		}
	}
	if len(b.Diseases) == 0 || len(b.Animals) == 0 {
		t.Error("no diseases or animals in the bundle")
	}
}

func TestReconcileDropsEmptyUse(t *testing.T) {
	b := &Bundle{
		Items:    []content.Item{{ID: "potion", Use: &content.ItemUse{Cures: []string{"peste"}}}, {ID: "the", Use: &content.ItemUse{Cures: []string{"peste"}, Vital: map[content.Vital]int{content.Energie: 30}}}},
		Diseases: []content.Disease{{ID: "rhume"}},
	}
	reconcileAnimalsAndDiseases(b, &Log{})
	if b.Items[0].Use != nil {
		t.Errorf("potion use = %+v, want nil", *b.Items[0].Use)
	}
	if u := b.Items[1].Use; u == nil || u.Cures != nil || u.Vital[content.Energie] != 30 {
		t.Errorf("the use = %+v", u)
	}
}

func TestCampEquipmentLevels(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Item{}
	for _, it := range b.Items {
		byID[it.ID] = it
	}
	for id, want := range map[string]struct {
		level  int
		grants string
	}{
		"douche":                       {1, "prendre_une_douche"},
		"douche_fermee":                {2, "prendre_une_douche"},
		"douche_en_pierre":             {3, "prendre_une_douche"},
		"douche_en_brique":             {7, "prendre_une_douche"},
		"recuperateur_d_eau":           {1, "boire_de_l_eau"},
		"recuperateur_d_eau_propre":    {2, "boire_de_l_eau"},
		"recuperateur_d_eau_en_brique": {7, "boire_de_l_eau"},
		"jardin":                       {1, "recolter_son_champ"},
		"jardin_botanique":             {2, "recolter_son_champ"},
		"potager":                      {3, "recolter_son_champ"},
		"abri_de_fortune":              {1, ""},
		"toit_en_tuile":                {7, ""},
	} {
		it := byID[id]
		if it.Level != want.level || it.Grants != want.grants {
			t.Errorf("%s: level %d grants %q, want %d %q", id, it.Level, it.Grants, want.level, want.grants)
		}
	}
	if it := byID["fronde"]; it.Level != 0 || it.Grants != "" {
		t.Errorf("fronde = level %d grants %q", it.Level, it.Grants)
	}
}

// « Chasser » and « Chasser un animal marin » come from Chasse.wiki (5 % like every action,
// Actions.wiki) and stay on the terrains that list them in Terrains.wiki.
func TestHuntActions(t *testing.T) {
	as, err := Actions(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]content.Action{}
	for _, a := range as {
		a.RetroID, a.RetroIDSource = 0, "" // checked by TestRetroIDs
		byID[a.ID] = a
	}
	want := map[string]content.Action{
		"chasser":                 {ID: "chasser", Name: "Chasser", Image: "Chasser.gif", Kind: "hunt", Energy: 5, Source: "wiki"},
		"chasser_un_animal_marin": {ID: "chasser_un_animal_marin", Name: "Chasser un animal marin", Image: "Chasser_un_animal_marin.gif", Kind: "hunt_marine", Energy: 5, Source: "wiki"},
	}
	for id, w := range want {
		if got := byID[id]; !reflect.DeepEqual(got, w) {
			t.Errorf("%s = %+v\nwant %+v", id, got, w)
		}
	}
	ts, err := Terrains(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tr := range ts {
		switch tr.ID {
		case "plaine":
			if !contains(tr.Actions, "chasser") {
				t.Errorf("plaine actions %v lack chasser", tr.Actions)
			}
		case "lagon":
			if !contains(tr.Actions, "chasser_un_animal_marin") {
				t.Errorf("lagon actions %v lack chasser_un_animal_marin", tr.Actions)
			}
		}
	}
}

func TestTrapAndFishActions(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	acts := map[string]content.Action{}
	for _, a := range b.Actions {
		a.RetroID, a.RetroIDSource = 0, "" // checked by TestRetroIDs
		acts[a.ID] = a
	}
	want := map[string]content.Action{
		"poser_un_piege":   {ID: "poser_un_piege", Name: "Poser un collet", Image: "Poser_un_collet.gif", Kind: "trap_place", Yields: "viande", Items: []string{"collet", "collet_tranchant"}, Source: "wiki"},
		"relever_un_piege": {ID: "relever_un_piege", Name: "Relever un collet", Image: "Relever_un_collet.gif", Kind: "trap_collect", Yields: "viande", Items: []string{"collet", "collet_tranchant"}, Source: "wiki"},
		"poser_un_piege_a_loup": {ID: "poser_un_piege_a_loup", Name: "Poser un piège à loup", Image: "Poser_un_piège_à_loup.gif", Kind: "trap_place", Yields: "viande",
			Items: []string{"piege_a_loup", "piege_a_loup_acere"}, Source: "wiki"},
		"verifier_le_contenu_de_votre_fosse_a_ours": {ID: "verifier_le_contenu_de_votre_fosse_a_ours", Name: "Vérifier le contenu de votre fosse à ours", Kind: "trap_collect", Yields: "viande",
			Items: []string{"fosse_a_ours"}, Source: "wiki"},
		"poser_un_filet": {ID: "poser_un_filet", Name: "Poser un filet", Image: "Poser_un_filet.gif", Kind: "trap_place", Yields: "poisson",
			Items: []string{"petit_filet_de_peche", "grand_filet_de_peche"}, Source: "wiki"},
		"verifier_le_contenu_de_votre_panier_de_crabes": {ID: "verifier_le_contenu_de_votre_panier_de_crabes", Name: "Vérifier le contenu de votre panier de crabes",
			Image: "Vérifier_le_contenu_de_votre_panier_de_crabes.gif", Kind: "trap_collect", Yields: "coquillage", Items: []string{"panier_de_crabes", "panier_a_huitres"}, Source: "wiki"},
		"pecher": {ID: "pecher", Name: "Pêcher", Image: "Pêcher.gif", Kind: "fish", Energy: 5, Yields: "poisson",
			Items: []string{"canne_a_peche", "lance_de_peche", "harpon", "lance_de_peche_etrange"}, Source: "guess"},
	}
	for id, w := range want {
		if got := acts[id]; !reflect.DeepEqual(got, w) {
			t.Errorf("%s = %+v\nwant %+v", id, got, w)
		}
	}
	uses := map[string]int{"collet": 10, "collet_tranchant": 15, "piege_a_loup": 30, "piege_a_loup_acere": 50, "fosse_a_ours": 50,
		"petit_filet_de_peche": 30, "grand_filet_de_peche": 50, "panier_de_crabes": 25, "panier_a_huitres": 50}
	items := map[string]content.Item{}
	for _, it := range b.Items {
		items[it.ID] = it
	}
	for id, n := range uses {
		if got := items[id].TrapUses; got != n {
			t.Errorf("%s trap_uses %d, want %d", id, got, n)
		}
	}
	terrains := map[string]content.Terrain{}
	for _, tr := range b.Terrains {
		terrains[tr.ID] = tr
	}
	for id, acts := range map[string][]string{
		"clairiere":      {"poser_un_piege", "relever_un_piege", "poser_un_piege_a_loup", "creuser_votre_fosse_a_ours", "verifier_le_contenu_de_votre_fosse_a_ours"},
		"ruine":          {"creuser_votre_fosse_a_ours"},
		"cimetiere":      {"poser_un_piege_a_loup", "relever_un_piege_a_loup"},
		"rocher_pourpre": {"poser_un_filet", "poser_votre_panier_de_crabes", "verifier_le_contenu_de_votre_panier_de_crabes", "pecher"},
		"plage":          {"poser_un_filet", "relever_un_filet", "pecher"},
	} {
		for _, a := range acts {
			if !contains(terrains[id].Actions, a) {
				t.Errorf("%s actions %v lack %s", id, terrains[id].Actions, a)
			}
		}
	}
}

// TestSubcategories: the sub-menus of the retro inventory pages come from the wiki page of each item, the resources'
// category from their wiki page, and the usable items get an object id (13 and 18 read in the captures, the rest guessed).
func TestSubcategories(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	items := map[string]content.Item{}
	for _, i := range b.Items {
		items[i.ID] = i
	}
	for id, want := range map[string]string{
		"sachet_de_the": "caracteristique", "graines_de_guarana": "caracteristique", "tube_d_aspirine": "sante",
		"fronde": "armes", "corde": "outillage", "abri_de_fortune": "",
	} {
		if got, ok := items[id]; ok && got.Subcategory != want {
			t.Errorf("%s: subcategory %q, want %q", id, got.Subcategory, want)
		}
	}
	for _, i := range b.Items {
		switch i.Category {
		case "weapon", "shield":
			if i.Subcategory != "armes" {
				t.Errorf("%s: %q", i.ID, i.Subcategory)
			}
		case "clothing":
			if i.Subcategory != "vetements" {
				t.Errorf("%s: %q", i.ID, i.Subcategory)
			}
		case "book", "camp", "tool":
			if i.Subcategory != "" {
				t.Errorf("%s (%s) has subcategory %q", i.ID, i.Category, i.Subcategory)
			}
		}
		if (i.Use != nil) != (i.RetroID != 0) && i.Category != "quete" {
			t.Errorf("%s: use %v, retro_id %d", i.ID, i.Use != nil, i.RetroID)
		}
	}
	if items["sachet_de_the"].RetroID != 13 || items["sachet_de_the"].RetroIDSource != "retro" || items["tube_d_aspirine"].RetroID != 18 {
		t.Errorf("retro ids: tea %d, aspirin %d", items["sachet_de_the"].RetroID, items["tube_d_aspirine"].RetroID)
	}
	cats := map[string]string{}
	for _, r := range b.Resources {
		cats[r.ID] = r.Category
	}
	for id, want := range map[string]string{"tissu": "base", "tole": "base", "fruits_et_legumes": "base"} {
		if cats[id] != want {
			t.Errorf("resource %s: category %q, want %q", id, cats[id], want)
		}
	}
	seen := map[string]bool{}
	for _, c := range cats {
		seen[c] = true
	}
	for _, c := range []string{"base", "chimique", "minerale", "vegetale"} {
		if !seen[c] {
			t.Errorf("no %s resource", c)
		}
	}
}

// TestDataRetroIDs: every usable item has an id from the explicit table (none is numbered automatically), the table holds
// no other item, the ids are unique, and the guesses are >= 3000.
func TestDataRetroIDs(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	usable := map[string]bool{}
	seen := map[int]string{}
	for _, i := range b.Items {
		if i.Use == nil {
			continue
		}
		usable[i.ID] = true
		r, ok := itemRetroIDs[i.ID]
		if !ok || i.RetroID != r.ID || i.RetroIDSource != r.Source {
			t.Errorf("%s: retro id %d %q, table %v", i.ID, i.RetroID, i.RetroIDSource, r)
		}
		if r.Source == "guess" && r.ID < 3000 || r.Source != "guess" && r.Source != "retro" {
			t.Errorf("%s: %v", i.ID, r)
		}
		if prev := seen[r.ID]; prev != "" {
			t.Errorf("id %d used by %s and %s", r.ID, prev, i.ID)
		}
		seen[r.ID] = i.ID
	}
	for id := range itemRetroIDs {
		if !usable[id] {
			t.Errorf("itemRetroIDs has %s, which is not a usable item", id)
		}
	}
	if len(usable) != len(itemRetroIDs) {
		t.Errorf("%d usable items, %d ids", len(usable), len(itemRetroIDs))
	}
}

// campBuildIDs covers every camp recipe and the hamac, with unique ids: 73, 75, 405 retro, the others guess >= 6000.
func TestCampBuildIDsTable(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"hamac": true}
	for _, r := range b.Recipes {
		for _, i := range b.Items {
			if i.ID == r.Item && i.Category == "camp" {
				want[i.ID] = true
			}
		}
	}
	seen := map[int]string{}
	for id, e := range campBuildIDs {
		if !want[id] {
			t.Errorf("campBuildIDs has %s, which cannot be built", id)
		}
		if e.Source == "retro" == (e.ID >= 6000) || e.Source != "retro" && e.Source != "guess" {
			t.Errorf("%s: %v", id, e)
		}
		if prev := seen[e.ID]; prev != "" {
			t.Errorf("id %d used by %s and %s", e.ID, prev, id)
		}
		seen[e.ID] = id
	}
	for id := range want {
		if _, ok := campBuildIDs[id]; !ok {
			t.Errorf("%s has no construction id", id)
		}
	}
	for _, i := range b.Items {
		if e, ok := campBuildIDs[i.ID]; ok && (i.BuildID != e.ID || i.BuildIDSource != e.Source) {
			t.Errorf("%s: build_id %d (%s), table %v", i.ID, i.BuildID, i.BuildIDSource, e)
		}
	}
}
