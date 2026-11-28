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
