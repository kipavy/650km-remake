package extract

import (
	"reflect"
	"testing"

	"km650/internal/content"
)

func TestHakaCatalogExtracted(t *testing.T) {
	b, _, err := Extract(wikiDir)
	if err != nil {
		t.Fatal(err)
	}
	h, ok := b.Files["haka.yaml"].(content.Haka)
	if !ok {
		t.Fatalf("haka.yaml: %T", b.Files["haka.yaml"])
	}
	byItem := map[string]content.HakaOffer{}
	common, retro := 0, map[int]bool{}
	bait := map[string]int{} // the seasonal dishes (forum:29833), paid in boîtes d'asticots
	for _, o := range h.Offers {
		byItem[o.Item] = o
		if o.Item == "cageot_de_citrouilles" { // the Halloween contest
			if o.Price != 200 || o.Bait != 0 || o.From != "10-31" || o.Until != "11-14" {
				t.Errorf("pumpkin crate %+v", o)
			}
		} else if o.From == "07-15" { // the race
			if o.Bait != 0 || o.Price == 0 || o.Until != "07-29" {
				t.Errorf("race offer %+v", o)
			}
		} else if o.From != "" {
			bait[o.Item] = o.Bait
			if o.Source != "forum" || o.Price != 0 {
				t.Errorf("seasonal offer %+v", o)
			}
		} else if o.Quest == "" {
			common++
		}
		if o.RetroID < 2000 || o.RetroID > 2099 || o.RetroIDSource != "guess" || retro[o.RetroID] {
			t.Errorf("%s: retro id %d (%s)", o.ID, o.RetroID, o.RetroIDSource)
		}
		retro[o.RetroID] = true
		if (o.Source != "wiki" && o.Source != "retro" && o.Source != "guess" && o.From == "") || o.Image == "" || o.ID != "haka_"+o.Item || o.Qty < 1 {
			t.Errorf("offer %+v", o)
		}
	}
	// The table « Objets communs » of Pirogue de Haka.wiki has 24 rows; with the chariot vide of forum:45560 and the
	// 8 articles of the retro shop that are not there.
	if common != 33 {
		t.Errorf("%d common offers, want 33", common)
	}
	if want := map[string]int{"haka_menu_1": 160, "haka_burger": 90, "haka_soda": 60, "haka_frites": 40}; !reflect.DeepEqual(bait, want) {
		t.Errorf("seasonal offers %v, want %v", bait, want)
	}
	for _, want := range []struct {
		item       string
		qty, price int
		image      string
	}{{"ficelle", 1, 10, "83968792.gif"}, {"boite_de_the", 1, 3000, ""}, {"scie_a_metaux", 1, 500, "64844713.gif"}, {"obsidienne", 1, 1000, ""},
		{"sac_de_plantes", 1, 100, "3215322.gif"}} {
		o := byItem[want.item]
		if o.Qty != want.qty || o.Price != want.price || (want.image != "" && o.Image != want.image) {
			t.Errorf("%s: %+v", want.item, o)
		}
	}
	always := 0
	for _, r := range hakaRetro {
		o := byItem[r.item]
		if o.ShopID != r.id || o.Price != r.price || o.Always != r.always || o.Source != "retro" {
			t.Errorf("%s: %+v, want the shop of the retro %+v", r.item, o, r)
		}
		if o.Always {
			always++
		}
	}
	if always != 16 || len(hakaRetro) != 22 {
		t.Errorf("%d permanent articles of %d", always, len(hakaRetro))
	}
	// The quest offers: only while the quest is under way.
	if o := byItem["avis_de_recherche"]; o.Quest != "au_voleur" || o.PricePerLevel != 10 || o.Price != 0 {
		t.Errorf("avis de recherche: %+v", o)
	}
	for _, id := range []string{"gant_vert", "parchemin_tachete_de_rouge"} {
		if o := byItem[id]; o.Quest != "la_chasse_aux_animaux_dangereux" || o.Price != 100 {
			t.Errorf("%s: %+v", id, o)
		}
	}
	// Every object traded exists.
	known := knownIDs(b)
	for _, it := range h.Items {
		known[it.ID] = true
		if it.Category != "artefact" || it.Image == "" {
			t.Errorf("haka item %+v", it)
		}
	}
	for _, o := range h.Offers {
		if !known[o.Item] {
			t.Errorf("%s: unknown object %s", o.ID, o.Item)
		}
	}
}
