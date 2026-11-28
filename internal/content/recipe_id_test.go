package content

import "testing"

// A recipe that is not a camp element needs a unique fabricable id (retro_id), clear of the ids of the objects.
func TestValidateRecipeRetroID(t *testing.T) {
	c := loadMini(t)
	c.Recipes[0].RetroID, c.Recipes[0].RetroIDSource = 0, ""
	mustContain(t, c.Validate(), "recipes.yaml: ficelle:", "retro_id")

	c = loadMini(t)
	c.Recipes = append(c.Recipes, c.Recipes[0])
	c.Recipes[1].Item = "fronde"
	mustContain(t, c.Validate(), "recipes.yaml: fronde:", "already used by ficelle")

	c = loadMini(t)
	c.Recipes[0].RetroID = 1100 // the retro id of the remede object
	mustContain(t, c.Validate(), "recipes.yaml: ficelle:", "already used by the object remede")

	c = loadMini(t)
	c.Recipes[0].RetroID, c.Recipes[0].RetroIDSource = 500, "guess"
	mustContain(t, c.Validate(), "recipes.yaml: ficelle:", "invalid retro_id_source")
}

func TestValidateCampRecipeHasNoRetroID(t *testing.T) {
	c := loadMini(t)
	it := c.Items["ficelle"]
	it.Category, it.Subcategory = "camp", ""
	c.Items["ficelle"] = it
	mustContain(t, c.Validate(), "recipes.yaml: ficelle:", "camp element with a retro_id")
}

// A camp element that can be built needs a unique build_id: 73, 75, 405 read in the retro, or a guess >= 6000.
func TestValidateBuildID(t *testing.T) {
	camp := func(t *testing.T) *Content {
		c := loadMini(t)
		it := c.Items["ficelle"]
		it.Category, it.Subcategory = "camp", ""
		c.Items["ficelle"] = it
		c.Recipes[0].RetroID, c.Recipes[0].RetroIDSource = 0, ""
		return c
	}
	c := camp(t)
	mustContain(t, c.Validate(), "items.yaml: ficelle:", "without a positive build_id")

	c = camp(t)
	it := c.Items["ficelle"]
	it.BuildID, it.BuildIDSource = 6000, "guess"
	c.Items["ficelle"] = it
	if err := c.Validate(); err != nil {
		t.Fatalf("valid build_id refused: %v", err)
	}

	c = camp(t)
	it.BuildID, it.BuildIDSource = 500, "guess"
	c.Items["ficelle"] = it
	mustContain(t, c.Validate(), "items.yaml: ficelle:", "invalid build_id_source")

	c = camp(t)
	it.BuildID, it.BuildIDSource = 73, "retro"
	c.Items["ficelle"] = it
	other := c.Items["fronde"]
	if other.ID == "" {
		other = it
		other.ID = "fronde"
	}
	other.Category, other.BuildID, other.BuildIDSource = "camp", 73, "retro"
	c.Items["fronde"] = other
	c.Recipes = append(c.Recipes, c.Recipes[0])
	c.Recipes[1].Item = "fronde"
	mustContain(t, c.Validate(), "build_id 73 already used by")

	c = loadMini(t) // not a camp element
	it = c.Items["ficelle"]
	it.BuildID, it.BuildIDSource = 6000, "guess"
	c.Items["ficelle"] = it
	mustContain(t, c.Validate(), "items.yaml: ficelle:", "build_id on an item that cannot be built")
}
