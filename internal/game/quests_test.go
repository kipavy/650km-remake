package game

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"km650/internal/config"
	"km650/internal/content"
)

func questPlayer(t *testing.T, c *content.Content, cfg config.Config, island, cell string) State {
	t.Helper()
	row, col, err := content.ParseCell(cell)
	if err != nil {
		t.Fatal(err)
	}
	now := paris(2026, 12, 8, 15, 0)
	s := NewState(c, cfg, Pos{Island: island, Row: row, Col: col}, now)
	s.Level = 30
	return s
}

func hasQuestAction(acts []content.Action, id string) bool {
	return slices.ContainsFunc(acts, func(a content.Action) bool { return a.ID == id })
}

func TestQuestStepOrder(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	now := paris(2026, 12, 8, 15, 0)
	s := questPlayer(t, c, cfg, "namoha", "A9")
	step2 := content.QuestActionID("le_tombeau_perdu", "lieu_cache")
	// Locked until « Le chemin du pirate » is done, then step 2 is absent while step 1 is not done.
	s.Quests = map[string]QuestProgress{"le_chemin_du_pirate": {Done: true}}
	if hasQuestAction(Available(&s, c, cfg, now), step2) {
		t.Fatal("step 2 offered before step 1")
	}
	before := clone(s)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: step2}, now); !errors.Is(err, ErrRefused) || !reflect.DeepEqual(s, before) {
		t.Fatalf("forged step 2: %v", err)
	}
	if id, ok := WorldActionID(c, c.Quests.ByID["le_tombeau_perdu"].Steps[1].Action.RetroID); !ok || id != step2 {
		t.Errorf("retro id of step 2: %q %v", id, ok)
	}
	s.Quests["le_tombeau_perdu"] = QuestProgress{Step: "lieu_cache"}
	if !hasQuestAction(Available(&s, c, cfg, now), step2) {
		t.Fatal("step 2 not offered at its step")
	}
	if step, ok := QuestAt(&s, "le_tombeau_perdu"); !ok || step != "lieu_cache" {
		t.Errorf("QuestAt: %q %v", step, ok)
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: step2}, now); !errors.Is(err, ErrRefused) {
		t.Errorf("step 2 without the loupe: %v", err)
	}
	s.Inventory["loupe"] = 1 // lost at this step (wiki)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: step2}, now); err != nil || s.Quests["le_tombeau_perdu"].Step != "panneau_secret" || s.Inventory["loupe"] != 0 {
		t.Errorf("step 2: %v, %+v", err, s.Quests["le_tombeau_perdu"])
	}
}

func TestQuestAtomicConsume(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	now := paris(2026, 12, 8, 15, 0)
	s := questPlayer(t, c, cfg, "namoha", "A9")
	s.Quests = map[string]QuestProgress{"le_chemin_du_pirate": {Done: true}, "le_tombeau_perdu": {Step: "panneau_secret"}}
	id := content.QuestActionID("le_tombeau_perdu", "panneau_secret")
	before := clone(s)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, now); !errors.Is(err, ErrRefused) || !reflect.DeepEqual(s, before) {
		t.Fatalf("without marteau-pointe: %v, state changed %v", err, !reflect.DeepEqual(s, before))
	}
	s.Inventory["marteau_pointe"] = 1
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, now); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["marteau_pointe"] != 0 || s.Inventory["panneau_en_bois_grave"] != 1 || s.Vitals[content.Energie] != 70 {
		t.Errorf("after: %v energy %d", s.Inventory, s.Vitals[content.Energie])
	}
}

func TestMonReveUnlocksNamoha(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	cfg.Travel.NamohaOpen = false
	now := paris(2026, 12, 8, 15, 0)
	s := questPlayer(t, c, cfg, "melanah", "I5")
	s.Quests = map[string]QuestProgress{"mon_reve_etait_trop_beau": {Step: "ile_mysterieuse"}}
	s.Inventory["radeau_creux"] = 1
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: content.QuestActionID("mon_reve_etait_trop_beau", "ile_mysterieuse")}, now); err != nil {
		t.Fatal(err)
	}
	if !QuestDone(&s, "mon_reve_etait_trop_beau") || s.Inventory["radeau_creux"] != 0 {
		t.Fatalf("quest: %+v", s.Quests)
	}
	crique, ok := criquePos(c, "melanah")
	if !ok {
		t.Fatal("no crique")
	}
	s.Pos = crique
	if !slices.Contains(DolphinDestinations(&s, c, cfg), "namoha") {
		t.Errorf("Namoha not offered: %v", DolphinDestinations(&s, c, cfg))
	}
	// Without the quest, Namoha stays closed (namoha_open: false).
	s2 := questPlayer(t, c, cfg, "melanah", "I5")
	s2.Pos, s2.Islands = crique, append(s2.Islands, "namoha")
	if slices.Contains(DolphinDestinations(&s2, c, cfg), "namoha") {
		t.Error("Namoha open without the quest")
	}
	// Once only.
	if _, ok := questStep(&s, cfg, c.Quests.ByID["mon_reve_etait_trop_beau"]); ok {
		t.Error("once-quest open again")
	}
}

func TestTombeauPerduReward(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	now := paris(2026, 12, 8, 15, 0)
	s := questPlayer(t, c, cfg, "shaolan", "B7")
	s.Quests = map[string]QuestProgress{"le_chemin_du_pirate": {Done: true}, "le_tombeau_perdu": {Step: "tombeau"}}
	s.Inventory["panneau_en_bois_grave"] = 1
	id := content.QuestActionID("le_tombeau_perdu", "tombeau")
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, now); err != nil {
		t.Fatal(err)
	}
	if s.AP != 1220 || !QuestDone(&s, "le_tombeau_perdu") {
		t.Fatalf("AP %d, %+v", s.AP, s.Quests)
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, now); !errors.Is(err, ErrRefused) || s.AP != 1220 {
		t.Errorf("second time: %v, AP %d", err, s.AP)
	}
	if hasQuestAction(Available(&s, c, cfg, now), content.QuestActionID("le_tombeau_perdu", "tube_en_bois")) {
		t.Error("finished once-quest starts again")
	}
}

func TestJuanSebastianLoss(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	now := paris(2026, 12, 8, 15, 0)
	haka, ok := findTerrain(c, "pirogue_de_haka")
	if !ok {
		t.Fatal("no pirogue")
	}
	s := NewState(c, cfg, haka, now)
	s.Level = 30
	s.AP = 300
	s.Quests = map[string]QuestProgress{"juan_sebastian_devient_fou": {Step: "miroir"}}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: content.QuestActionID("juan_sebastian_devient_fou", "miroir")}, now); err != nil {
		t.Fatal(err)
	}
	if s.AP != 0 || s.Inventory["miroir_reflechissant"] != 1 {
		t.Errorf("AP %d, inventory %v", s.AP, s.Inventory)
	}
}

// The parchemin ensanglanté is picked up on the ruine terrain, « et non à l'intérieur » (wiki): only there.
func TestQuestInRuin(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	sun := paris(2026, 12, 6, 15, 0)
	id := content.QuestActionID("la_chasse_aux_animaux_dangereux", "ramasser")
	s := ruinPlayer(t, c, cfg, sun, 100)
	if !hasQuestAction(Available(&s, c, cfg, sun), id) {
		t.Fatal("not offered on the ruine terrain")
	}
	in := enterShaolan(t, c, cfg, sun)
	if hasQuestAction(Available(&in, c, cfg, sun), id) {
		t.Error("offered inside the ruins")
	}
	if _, err := Do(&in, c, cfg, NewRNG(1), Input{Action: id}, sun); !errors.Is(err, ErrRefused) {
		t.Errorf("done inside the ruins: %v", err)
	}
	plage, _ := findTerrain(c, "plage")
	p := NewState(c, cfg, plage, sun)
	if hasQuestAction(Available(&p, c, cfg, sun), id) {
		t.Error("offered on a beach")
	}
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, sun); err != nil || s.Inventory["parchemin_ensanglante"] != 1 {
		t.Fatalf("on the ruine terrain: %v %v", err, s.Inventory)
	}
	if step, ok := QuestAt(&s, "la_chasse_aux_animaux_dangereux"); !ok || step != "amanites" {
		t.Errorf("QuestAt: %q %v", step, ok)
	}
}

// The pieces of the treasure map are found while moving, then the chest opens at the cell of the map.
func TestTreasureMapPieces(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	cfg.World.Ruins.TreasureFindChance = 1
	now := paris(2026, 12, 8, 15, 0)
	plage, _ := findTerrain(c, "plage")
	s := NewState(c, cfg, plage, now)
	for i := 0; i < 5; i++ {
		res := Result{}
		questOnMove(&s, c, cfg, now, &res)
	}
	for _, id := range []string{"vieux_parchemin_pirate", "morceau_de_carte_1", "morceau_de_carte_4"} {
		if s.Inventory[id] != 1 {
			t.Errorf("%s: %d", id, s.Inventory[id])
		}
	}
	if step, ok := QuestAt(&s, "la_carte_au_tresor"); !ok || step != "coffre" {
		t.Fatalf("after the 5 finds: %q %v", step, ok)
	}
	s.Inventory["carte_au_tresor"] = 1
	s.Pos, _ = TreasureCell(&s, c)
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: content.QuestActionID("la_carte_au_tresor", "coffre")}, now); err != nil {
		t.Fatal(err)
	}
	if !QuestDone(&s, "la_carte_au_tresor") || s.Inventory["boomerang_en_ivoire"] != 1 || s.Inventory["boite_de_the"] != 1 {
		t.Errorf("chest: %+v %v", s.Quests, s.Inventory)
	}
}

// QuestAt (Haka offers of 4a): a quest open to the player is under way at its first step; locked or finished, it is not.
func TestQuestAtForHaka(t *testing.T) {
	c, cfg := loadReal(t), config.Default()
	now := paris(2026, 12, 8, 15, 0)
	s := questPlayer(t, c, cfg, "shaolan", "A1")
	s.Level = 9
	Advance(&s, c, cfg, now)
	if _, ok := QuestAt(&s, "au_voleur"); ok {
		t.Error("au_voleur under way below level 10")
	}
	s.Level = 10
	Advance(&s, c, cfg, now)
	if step, ok := QuestAt(&s, "au_voleur"); !ok || step != "traces" {
		t.Errorf("au_voleur: %q %v", step, ok)
	}
	if step, ok := QuestAt(&s, "la_chasse_aux_animaux_dangereux"); !ok || step != "ramasser" {
		t.Errorf("chasse: %q %v", step, ok)
	}
	if _, ok := QuestAt(&s, "le_tombeau_perdu"); ok {
		t.Error("tombeau under way before the chemin du pirate")
	}
}

func findTerrain(c *content.Content, terrain string) (Pos, bool) {
	for _, is := range []string{"shaolan", "inaho", "mokona", "karaho", "melanah", "namoha"} {
		for row := 0; row < 9; row++ {
			for col := 0; col < 9; col++ {
				p := Pos{Island: is, Row: row, Col: col}
				if t, ok := terrainAt(c, p); ok && t.ID == terrain {
					return p, true
				}
			}
		}
	}
	return Pos{}, false
}
