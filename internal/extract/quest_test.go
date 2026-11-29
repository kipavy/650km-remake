package extract

import "testing"

// TestRecipeRetroIDs: every recipe that is not a camp element has a frozen fabricable id, unique, clear of the ids of the
// usable objects; the treasure map and its pieces carry the ids of the capture (objets/280-284).
func TestRecipeRetroIDs(t *testing.T) {
	items, recipes, err := ItemsAndRecipes(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	cat := map[string]string{}
	used := map[int]string{}
	for _, i := range items {
		cat[i.ID] = i.Category
		if i.RetroID != 0 {
			used[i.RetroID] = i.ID
		}
	}
	seen := map[int]string{}
	for _, r := range recipes {
		switch {
		case cat[r.Item] == "camp":
			if r.RetroID != 0 {
				t.Errorf("%s: camp element with id %d", r.Item, r.RetroID)
			}
		case r.RetroID == 0:
			t.Errorf("%s: no fabricable id", r.Item)
		case seen[r.RetroID] != "":
			t.Errorf("id %d used by %s and %s", r.RetroID, seen[r.RetroID], r.Item)
		case used[r.RetroID] != "" && used[r.RetroID] != r.Item:
			t.Errorf("%s: id %d is the object %s", r.Item, r.RetroID, used[r.RetroID])
		case recipeRetroCaptured[r.Item] != 0:
			if r.RetroID != recipeRetroCaptured[r.Item] || r.RetroIDSource != "retro" {
				t.Errorf("%s: %d %q, want the captured id", r.Item, r.RetroID, r.RetroIDSource)
			}
		case r.Item != "carte_au_tresor" && (r.RetroIDSource != "guess" || r.RetroID < 5000):
			t.Errorf("%s: %d %q", r.Item, r.RetroID, r.RetroIDSource)
		}
		seen[r.RetroID] = r.Item
	}
	for id, n := range map[string]int{"morceau_de_carte_1": 280, "morceau_de_carte_2": 281, "morceau_de_carte_3": 282, "morceau_de_carte_4": 283, "carte_au_tresor": 284} {
		if used[n] != id {
			t.Errorf("object %d is %q, want %s", n, used[n], id)
		}
	}
	if seen[284] != "carte_au_tresor" {
		t.Error("the map recipe is not fabricable=284")
	}
	for id := range recipeRetroIDs {
		if recipeRetroCaptured[id] != 0 {
			continue // the old guess, frozen
		}
		if _, ok := seen[recipeRetroIDs[id]]; !ok {
			t.Errorf("recipeRetroIDs has %s, which has no recipe", id)
		}
	}
}
