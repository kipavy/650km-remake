package game

import (
	"slices"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

// The quest offers of Haka (4a) follow the quests (4b): shown at the step that asks for the item, while it is missing.
func TestHakaQuestOffersFollowQuestAt(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	now := paris(2026, 12, 8, 15, 0)
	haka, ok := findTerrain(c, content.HakaTerrain)
	if !ok {
		t.Fatal("no pirogue de Haka")
	}
	s := NewState(c, cfg, haka, now)
	s.Level = 10
	offers := func() []string { return actionIDs(Available(&s, c, cfg, now)) }
	Advance(&s, c, cfg, now)
	if step, _ := QuestAt(&s, "au_voleur"); step != "traces" || !slices.Contains(offers(), "haka_avis_de_recherche") {
		t.Fatalf("au_voleur at %q: avis not offered: %v", step, offers())
	}
	if slices.Contains(offers(), "haka_gant_vert") { // la chasse aux animaux dangereux is at « ramasser »
		t.Error("gant vert offered before the step amanites")
	}
	s.Inventory["avis_de_recherche"] = 1
	if slices.Contains(offers(), "haka_avis_de_recherche") {
		t.Error("avis offered to a player who has one")
	}
	delete(s.Inventory, "avis_de_recherche")
	s.Quests["au_voleur"] = QuestProgress{Step: "molosse"}
	if slices.Contains(offers(), "haka_avis_de_recherche") {
		t.Error("avis offered after the step traces")
	}
	s.Quests["la_chasse_aux_animaux_dangereux"] = QuestProgress{Step: "amanites"}
	if !slices.Contains(offers(), "haka_gant_vert") || !slices.Contains(offers(), "haka_parchemin_tachete_de_rouge") {
		t.Errorf("chasse at amanites: %v", offers())
	}
	// The trade: the price is 10 PA per level shown (Niveau 9 at level 10).
	s.Quests["au_voleur"] = QuestProgress{Step: "traces"}
	s.AP = 90
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: "haka_avis_de_recherche"}, now); err != nil || s.AP != 0 || s.Inventory["avis_de_recherche"] != 1 {
		t.Errorf("trade: %v, AP %d, %v", err, s.AP, s.Inventory)
	}
}
