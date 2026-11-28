package content

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func loadMini(t *testing.T) *Content {
	t.Helper()
	c, err := Load("testdata/mini")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return c
}

func mustContain(t *testing.T, err error, subs ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected an error containing %v, got nil", subs)
	}
	for _, s := range subs {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("error %q does not contain %q", err, s)
		}
	}
}

func TestLoadMini(t *testing.T) {
	c := loadMini(t)
	if len(c.Islands["test"].Grid) != 9 {
		t.Fatal("grid is not 9 rows")
	}
	if c.Resources["fruits_et_legumes"].Eat[Faim] != 1 || c.Islands["test"].Special["D4"] != "lagon" {
		t.Fatalf("unexpected content: %+v", c.Resources["fruits_et_legumes"])
	}
	if len(c.Levels) != 2 || len(c.Recipes) != 1 || len(c.Aptitudes) != 2 {
		t.Fatal("missing levels, recipes or aptitudes")
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load(t.TempDir())
	mustContain(t, err, "resources.yaml")
}

func TestValidateUnknownRef(t *testing.T) {
	c := loadMini(t)
	c.Recipes[0].Needs = map[string]int{"inexistant": 1}
	mustContain(t, c.Validate(), "recipes.yaml", "inexistant")
}

func TestValidateSourceRequired(t *testing.T) {
	c := loadMini(t)
	r := c.Resources["bois"]
	r.Source = ""
	c.Resources["bois"] = r
	mustContain(t, c.Validate(), "resources.yaml: bois:", "source")
}

func TestValidateGridTerrain(t *testing.T) {
	c := loadMini(t)
	is := c.Islands["test"]
	is.Grid[1][6] = "x"
	c.Islands["test"] = is
	mustContain(t, c.Validate(), `islands/test.yaml: test B7: unknown terrain "x"`)
}

func TestValidateOtherRules(t *testing.T) {
	c := loadMini(t)
	a := c.Actions["ramasser_des_feuilles"]
	a.Energy = 101
	a.Min, a.Max = 5, 1
	a.Yields = "nope"
	c.Actions[a.ID] = a
	tr := c.Terrains["plage"]
	tr.Actions = []string{"ghost"}
	c.Terrains["plage"] = tr
	is := c.Islands["test"]
	is.Start = false
	is.Special = map[string]string{"Z9": "plage"}
	c.Islands["test"] = is
	c.Levels[0].Objectives[0].Target = "nope2"
	err := c.Validate()
	mustContain(t, err, "energy", "min", `"nope"`, `"ghost"`, "start", "Z9", `"nope2"`)
}

func copyMini(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	err := filepath.WalkDir("testdata/mini", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel("testdata/mini", p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dir, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func appendFile(t *testing.T, path, s string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(s); err != nil {
		t.Fatal(err)
	}
}

func TestLoadDuplicateID(t *testing.T) {
	dir := copyMini(t)
	appendFile(t, filepath.Join(dir, "resources.yaml"), "- {id: bois, name: Bois2, source: retro}\n")
	b, _ := os.ReadFile(filepath.Join(dir, "islands", "test.yaml"))
	if err := os.WriteFile(filepath.Join(dir, "islands", "copy.yaml"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(dir)
	mustContain(t, err, "resources.yaml: bois: duplicate id", "islands/test.yaml: test: duplicate id")
}

func TestLoadEmptyID(t *testing.T) {
	dir := copyMini(t)
	appendFile(t, filepath.Join(dir, "actions.yaml"), "- {name: Sans id, kind: move, source: retro}\n")
	if err := os.WriteFile(filepath.Join(dir, "islands", "noid.yaml"), []byte("name: x\nsource: guess\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(dir)
	mustContain(t, err, "actions.yaml: #2: empty id", "islands/noid.yaml: #0: empty id")
}

func TestLoadUnknownKey(t *testing.T) {
	dir := copyMini(t)
	appendFile(t, filepath.Join(dir, "actions.yaml"), "- {id: typo, name: Typo, kind: move, requries: bois, source: retro}\n")
	_, err := Load(dir)
	mustContain(t, err, "actions.yaml", "requries")

	dir = copyMini(t)
	appendFile(t, filepath.Join(dir, "islands", "test.yaml"), "camp_alowed: true\n")
	_, err = Load(dir)
	mustContain(t, err, "islands/test.yaml", "camp_alowed")
}

func TestStartPos(t *testing.T) {
	c := loadMini(t)
	island, row, col, err := c.StartPos()
	if err != nil || island != "test" || CellLabel(row, col) != "B2" {
		t.Fatalf("StartPos = %s %s, %v", island, CellLabel(row, col), err)
	}
	is := c.Islands["test"]
	is.Special = map[string]string{"B2": "lagon"}
	c.Islands["test"] = is
	if _, row, col, _ := c.StartPos(); CellLabel(row, col) != "B3" {
		t.Errorf("special override ignored: %s", CellLabel(row, col))
	}
}

func TestValidateStartCell(t *testing.T) {
	c := loadMini(t)
	tr := c.Terrains["plage"]
	tr.CampAllowed = false
	c.Terrains["plage"] = tr
	if _, _, _, err := c.StartPos(); err == nil {
		t.Fatal("StartPos: expected an error")
	}
	mustContain(t, c.Validate(), "test", "camp")
}

func TestLoadMiniMapAndTiles(t *testing.T) {
	c := loadMini(t)
	is := c.Islands["test"]
	want := MapGrid{X: 20, Y: 20, Cell: 53.33, Width: 500, Height: 525}
	if is.MapImage != "Carte_shaolan.jpg" || is.MapGrid != want {
		t.Errorf("map %q %+v, want Carte_shaolan.jpg %+v", is.MapImage, is.MapGrid, want)
	}
	if c.Terrains["plage"].Image != "Plage.png" {
		t.Errorf("plage image %q", c.Terrains["plage"].Image)
	}
}

func TestValidateMapGrid(t *testing.T) {
	cases := []struct {
		image string
		grid  MapGrid
		want  string
	}{
		{"Carte.jpg", MapGrid{}, "map_grid"},
		{"Carte.jpg", MapGrid{X: 20, Y: 20, Cell: 60, Width: 500, Height: 525}, "outside"},
		{"Carte.jpg", MapGrid{X: -1, Y: 20, Cell: 50, Width: 500, Height: 525}, "outside"},
		{"", MapGrid{X: 20, Y: 20, Cell: 50, Width: 500, Height: 525}, "map_image"},
	}
	for _, tc := range cases {
		c := loadMini(t)
		is := c.Islands["test"]
		is.MapImage, is.MapGrid = tc.image, tc.grid
		c.Islands["test"] = is
		mustContain(t, c.Validate(), "islands/test.yaml", tc.want)
	}
}

func TestLoadMiniPlan2(t *testing.T) {
	c := loadMini(t)
	a := c.Animals["crabe"]
	if a.Level != 1 || a.AttackMax != 3 || a.LifeMax != 15 || a.Loot["feuille"] != 1 || a.Source != "wiki" {
		t.Errorf("crabe = %+v", a)
	}
	d := c.Diseases["diarrhee"]
	if d.Severity != 1 || d.PerHour[Sante] != -0.5 || d.DurationHours != 20 || len(d.Remedies) != 1 {
		t.Errorf("diarrhee = %+v", d)
	}
	f := c.Items["fronde"]
	if f.Attack != 5 || f.Hunt != 1 || !f.TwoHanded || !reflect.DeepEqual(f.Ammo, []string{"bois", "ficelle"}) || f.WeaponType != "distance" || f.Use != nil {
		t.Errorf("fronde = %+v", f)
	}
	u := c.Items["remede"].Use
	if u == nil || u.Vital[Sante] != 5 || u.Cures[0] != "diarrhee" || u.ReduceDiseaseHours != 10 || u.Gather["bois"] != 0.1 || u.DurationHours != 120 {
		t.Errorf("remede use = %+v", u)
	}
	if c.Aptitudes["architecture"].Requires["construction"] != 15 {
		t.Errorf("architecture = %+v", c.Aptitudes["architecture"])
	}
	if c.Actions["ramasser_des_feuilles"].Disease != 0.05 {
		t.Errorf("disease chance = %v", c.Actions["ramasser_des_feuilles"].Disease)
	}
}

func TestValidateUnknownAnimalInTerrain(t *testing.T) {
	c := loadMini(t)
	tr := c.Terrains["plage"]
	tr.Animals = []string{"crabe", "dahu"}
	c.Terrains["plage"] = tr
	mustContain(t, c.Validate(), `terrains.yaml: plage: unknown animal "dahu"`)
}

func TestValidateUnknownDiseaseInRemedy(t *testing.T) {
	c := loadMini(t)
	it := c.Items["remede"]
	it.Use = &ItemUse{Cures: []string{"peste"}}
	c.Items["remede"] = it
	mustContain(t, c.Validate(), `items.yaml: remede: cures unknown disease "peste"`)
}

func TestValidateUnknownPrerequisite(t *testing.T) {
	c := loadMini(t)
	a := c.Aptitudes["architecture"]
	a.Requires = map[string]int{"construction": 15, "magie": 5}
	c.Aptitudes["architecture"] = a
	mustContain(t, c.Validate(), `aptitudes.yaml: architecture: requires unknown aptitude "magie"`)
}

func TestValidatePlan2Rules(t *testing.T) {
	c := loadMini(t)
	an := c.Animals["crabe"]
	an.AttackMin, an.LifeMin = 9, 99
	an.Loot = map[string]int{"licorne": 1}
	c.Animals["crabe"] = an
	d := c.Diseases["diarrhee"]
	d.Severity = 5
	d.PerHour = map[Vital]float64{"moral": -1}
	d.Remedies = []string{"potion"}
	c.Diseases["diarrhee"] = d
	it := c.Items["fronde"]
	it.Ammo = []string{"bois", "caillou"}
	it.WeaponType = "magie"
	it.Use = &ItemUse{Vital: map[Vital]int{"moral": 5}, Gather: map[string]float64{"or": 0.1}}
	c.Items["fronde"] = it
	a := c.Actions["ramasser_des_feuilles"]
	a.Quantity = "enorme"
	a.Disease = 1.5
	c.Actions[a.ID] = a
	mustContain(t, c.Validate(),
		"animals.yaml: crabe: attack_min", "life_min", `loot unknown item or resource "licorne"`,
		"diseases.yaml: diarrhee: severity 5", `unknown vital "moral"`, `remedy unknown item "potion"`,
		`ammo unknown item or resource "caillou"`, `invalid weapon_type "magie"`, `gather unknown resource "or"`,
		`invalid quantity "enorme"`, "disease chance 1.5")
}

func TestValidateKillObjective(t *testing.T) {
	c := loadMini(t)
	c.Levels[0].Objectives = []Objective{{Kind: "kill", Target: "crabe", Count: 2}}
	if err := c.Validate(); err != nil {
		t.Fatalf("kill objective refused: %v", err)
	}
	c.Levels[0].Objectives = []Objective{{Kind: "kill", Target: "dragon", Count: 1}}
	mustContain(t, c.Validate(), "levels.yaml", "dragon")
	c.Actions["chasser"] = Action{ID: "chasser", Name: "Chasser", Kind: "hunt", Energy: 5, RetroID: 2001, RetroIDSource: "guess", Source: "wiki"}
	c.Levels[0].Objectives = nil
	if err := c.Validate(); err != nil {
		t.Fatalf("hunt action refused: %v", err)
	}
}

func TestValidateGeneratedObjectiveKinds(t *testing.T) {
	c := loadMini(t)
	c.Levels[0].Objectives = []Objective{{Kind: "ap", Count: 100}, {Kind: "vital", Target: "faim", Count: 80}}
	if err := c.Validate(); err != nil {
		t.Fatalf("ap/vital objectives refused: %v", err)
	}
	c.Levels[0].Objectives = []Objective{{Kind: "ap", Target: "bois", Count: 1}, {Kind: "vital", Target: "moral", Count: 80}, {Kind: "vital", Target: "faim", Count: 120}}
	mustContain(t, c.Validate(), `ap objective must have no target, got "bois"`, `objective targets unknown vital "moral"`, "vital objective count 120")
}

func TestValidateTrapActions(t *testing.T) {
	c := loadMini(t)
	c.Items["collet"] = Item{ID: "collet", Name: "Collet", Category: "tool", TrapUses: 10, Source: "wiki"}
	c.Items["corde"] = Item{ID: "corde", Name: "Corde", Category: "bidouille", Subcategory: "cuisine", Source: "wiki"}
	c.Actions["poser_un_piege"] = Action{ID: "poser_un_piege", Name: "Poser un collet", Kind: "trap_place", Yields: "bois", Items: []string{"collet"}, RetroID: 2002, RetroIDSource: "guess", Source: "wiki"}
	c.Actions["pecher"] = Action{ID: "pecher", Name: "Pêcher", Kind: "fish", Energy: 5, Yields: "bois", Items: []string{"corde"}, RetroID: 2003, RetroIDSource: "guess", Source: "guess"}
	if err := c.Validate(); err != nil {
		t.Fatalf("trap and fish actions refused: %v", err)
	}
	c.Actions["relever_un_piege"] = Action{ID: "relever_un_piege", Name: "Relever", Kind: "trap_collect", Yields: "bois", Items: []string{"corde", "licorne"}, RetroID: 2004, RetroIDSource: "guess", Source: "wiki"}
	c.Actions["pecher"] = Action{ID: "pecher", Name: "Pêcher", Kind: "fish", RetroID: 2005, RetroIDSource: "guess", Source: "guess"}
	it := c.Items["collet"]
	it.TrapUses = -1
	c.Items["collet"] = it
	mustContain(t, c.Validate(), `"corde" is not a trap`, `unknown item "licorne"`, "fish action needs items and yields", "negative trap_uses -1")
}

func TestValidateRetroID(t *testing.T) {
	for name, tc := range map[string]struct {
		edit func(a *Action)
		want string
	}{
		"missing":   {func(a *Action) { a.RetroID = 0 }, "must be positive"},
		"duplicate": {func(a *Action) { a.RetroID = 1001 }, "retro_id 1001 already used by"},
		"move":      {func(a *Action) { a.RetroID = 38 }, "reserved for the move arrows"},
		"builtin":   {func(a *Action) { a.RetroID = 1995 }, "reserved for the built-in actions"},
		"low guess": {func(a *Action) { a.RetroID, a.RetroIDSource = 500, "guess" }, "must be >= 1000"},
		"source":    {func(a *Action) { a.RetroIDSource = "" }, "invalid retro_id_source"},
	} {
		t.Run(name, func(t *testing.T) {
			c := loadMini(t)
			a := c.Actions["ramasser_des_feuilles"]
			tc.edit(&a)
			c.Actions["ramasser_des_feuilles"] = a
			mustContain(t, c.Validate(), "actions.yaml:", tc.want)
		})
	}
}

// TestDataRetroIDs pins the ids read in the retro captures: they are part of the retro URLs.
func TestDataRetroIDs(t *testing.T) {
	c, err := Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]int{
		"chasser": 18, "ceuillir_des_fruits": 8, "ramasser_des_feuilles": 3, "ramasser_des_ossements": 25, "ramasser_du_bois": 6,
		// 169 is the icon actions/169 « Faire une sieste dans le hamac » (the retro starts the nap with actionner.html?id=<élément>);
		// 26 and 27 are the crash site's « Rechercher de la tôle / du tissu » (jouer.html:841).
		"faire_une_sieste": 169, "rechercher_de_la_tole": 26, "rechercher_du_tissu": 27, "chercher_des_survivants": 19, "rechercher_un_objet_civilise": 28,
	} {
		if a := c.Actions[id]; a.RetroID != want || a.RetroIDSource != "retro" {
			t.Errorf("%s: retro_id %d (%s), want %d (retro)", id, a.RetroID, a.RetroIDSource, want)
		}
	}
	seen := map[int]string{}
	for id, a := range c.Actions {
		if other, dup := seen[a.RetroID]; dup {
			t.Errorf("retro_id %d used by %s and %s", a.RetroID, other, id)
		}
		seen[a.RetroID] = id
	}
}

func TestValidateSubcategories(t *testing.T) {
	c := loadMini(t)
	it := c.Items["ficelle"]
	it.Subcategory = "licorne"
	c.Items["ficelle"] = it
	mustContain(t, c.Validate(), `invalid subcategory "licorne" for category bidouille`)
	it.Subcategory = "outillage"
	c.Items["ficelle"] = it
	b := c.Items["manuel_de_survie_1"]
	b.Subcategory = "outillage"
	c.Items["manuel_de_survie_1"] = b
	mustContain(t, c.Validate(), "which has no sub-menu")
	b.Subcategory = ""
	c.Items["manuel_de_survie_1"] = b
	r := c.Resources["bois"]
	r.Category = ""
	c.Resources["bois"] = r
	mustContain(t, c.Validate(), `resources.yaml: bois: invalid category ""`)
}

func TestValidateItemRetroIDs(t *testing.T) {
	c := loadMini(t)
	a := c.Items["remede"]
	a.RetroID = 0
	c.Items["remede"] = a
	mustContain(t, c.Validate(), "usable item needs a positive retro_id")
	a.RetroID, a.RetroIDSource = 13, "guess"
	c.Items["remede"] = a
	mustContain(t, c.Validate(), "invalid retro_id_source")
	a.RetroIDSource = "retro"
	c.Items["remede"] = a
	f := c.Items["ficelle"]
	f.RetroID = 13
	c.Items["ficelle"] = f
	mustContain(t, c.Validate(), "retro_id on an item that cannot be used")
}

// retroIDRanges are the ranges of the guessed retro_id of the ACTIONS (actions.yaml), reserved per plan so that the
// plans can run in parallel without id collisions. Only actions are concerned: the guessed ids of the objects
// (utiliser.html?id=3000..3060) and of the recipes (fabricable, 5000+) are other namespaces, in other URLs, and
// may overlap these numbers without any conflict.
var retroIDRanges = []struct {
	plan     string
	min, max int
}{
	{"base", 1000, 1038},
	{"3 social", 1500, 1989},
	{"builtin", BuiltinRetroIDMin, BuiltinRetroIDMax}, // not for actions.yaml: checked by Validate
	{"4a", 2000, 2499},
	{"4b", 3000, 4999},
	{"4c", 5000, 5999},
}

// TestDataRetroIDRanges fails when a guessed action id of data/actions.yaml leaves every reserved range.
func TestDataRetroIDRanges(t *testing.T) {
	c, err := Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	for id, a := range c.Actions {
		if a.RetroIDSource != "guess" {
			continue
		}
		ok := false
		for _, r := range retroIDRanges {
			ok = ok || r.plan != "builtin" && a.RetroID >= r.min && a.RetroID <= r.max
		}
		if !ok {
			t.Errorf("%s: guessed retro_id %d is outside the reserved ranges %v", id, a.RetroID, retroIDRanges)
		}
	}
}
