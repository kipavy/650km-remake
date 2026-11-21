package content

import (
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
