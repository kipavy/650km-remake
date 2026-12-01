package extract

import (
	"testing"

	"km650/internal/content"
)

// TestQuestsExtracted: the hand-read quests are written with retro ids in 4000-4999, under the ids 4a expects.
func TestQuestsExtracted(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, id := range []string{"mon_reve_etait_trop_beau", "omelette", "preparer_un_cafe_chaud", "la_carte_au_tresor",
		"la_chasse_aux_animaux_dangereux", "juan_sebastian_devient_fou", "au_voleur", "le_chemin_du_pirate", "le_tombeau_perdu"} {
		v, ok := b.Files["quests/"+id+".yaml"]
		if !ok {
			t.Errorf("%s not extracted", id)
			continue
		}
		for _, st := range v.(content.Quest).Steps {
			if st.Find {
				continue
			}
			if r := st.Action.RetroID; (st.Action.RetroIDSource != "retro" && (r < 4000 || r > 4999)) || seen[r] {
				t.Errorf("%s/%s: retro id %d", id, st.ID, r)
			}
			seen[st.Action.RetroID] = true
		}
	}
	tomb := b.Files["quests/le_tombeau_perdu.yaml"].(content.Quest)
	if last := tomb.Steps[len(tomb.Steps)-1]; last.AP != 1220 || tomb.Requires[0] != "le_chemin_du_pirate" {
		t.Errorf("tombeau perdu: %+v", last)
	}
}
