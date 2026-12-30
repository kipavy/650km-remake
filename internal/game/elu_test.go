package game

import (
	"slices"
	"testing"
	"time"

	"km650/internal/content"
)

const chosenRoomAct = "salle_de_l_elu__"

// Salles des ruines.wiki « Salle de l'élu » and « Salle de l'ocarina ».
func TestOcarina(t *testing.T) {
	c, cfg, at := loadReal(t), quietCfg(), paris(2026, 12, 6, 15, 0)
	act := func(s *State, id string, seed int64) error {
		_, err := Do(s, c, cfg, NewRNG(seed), Input{Action: chosenRoomAct + id}, at)
		return err
	}
	clothes := map[string]string{"tete": "bonnet_de_l_elu", "corps": "veste_de_l_elu", "jambes": "pantalon_de_l_elu", "main_droite": "gant_droit_de_l_elu",
		"main_gauche": "gant_gauche_de_l_elu", "pieds": "bottes_de_l_elu"}
	dressed := func() State {
		s := inRoom(t, c, "inaho", "elu", map[string]int{})
		s.Equipped = map[string]string{}
		for slot, id := range clothes {
			if c.Items[id].Slot != slot {
				t.Fatalf("%s: slot %s", id, c.Items[id].Slot)
			}
			s.Equipped[slot], s.Inventory[id] = id, 1
		}
		return s
	}
	for seed := range int64(40) { // never without the clothes
		s := inRoom(t, c, "inaho", "elu", map[string]int{})
		if err := act(&s, "tenter_de_prendre_l_ocarina", seed); err != nil || s.Inventory[content.Ocarina] != 0 {
			t.Fatalf("without the clothes: %v %v", err, s.Inventory)
		}
	}
	s := dressed()
	if act(&s, "jouer_une_note_longue_et_grave", 1) == nil {
		t.Error("a note without the ocarina")
	}
	if err := act(&s, "tenter_de_prendre_l_ocarina", 1); err != nil || s.Inventory[content.Ocarina] != 1 {
		t.Fatalf("with the clothes: %v %v", err, s.Inventory)
	}
	notes := map[rune]string{'R': "jouer_une_note_courte_et_aigue", 'V': "jouer_une_note_courte_et_grave", 'B': "jouer_une_note_longue_et_aigue", 'J': "jouer_une_note_longue_et_grave"}
	play := func(s *State, tune string, seed int64) {
		t.Helper()
		goRoom(t, c, s, "inaho", "elu")
		for i, n := range tune {
			if err := act(s, notes[n], seed); err != nil {
				t.Fatalf("note %d: %v", i+1, err)
			}
		}
	}
	if len(melody) != 30 {
		t.Errorf("%d notes", len(melody))
	}
	good := clone(s)
	ap := good.AP
	play(&good, melody, 1)
	if good.Inventory["bouclier_des_anciens"] != 1 || good.AP != ap+20 || good.Inventory[content.Ocarina] != 0 {
		t.Errorf("the melody: %v, %d points", good.Inventory, good.AP-ap)
	}
	worn := false
	for seed := range int64(30) {
		bad := clone(s)
		play(&bad, "JVR", seed)
		if bad.Inventory[content.Ocarina] != 0 || bad.Inventory["bouclier_des_anciens"] != 0 {
			t.Fatalf("a wrong note: %v", bad.Inventory)
		}
		worn = worn || len(bad.Wear) > 0
	}
	if !worn {
		t.Error("the wrong notes never wear the clothes")
	}
}

// campAt is campState for a player who starts at another date.
func campAt(t *testing.T, c *content.Content, inv map[string]int, at time.Time) State {
	t.Helper()
	old := campState(t, c, inv)
	s := NewState(c, quietCfg(), *old.Camp, at)
	s.Pos, s.Camp, s.Inventory, s.Level = *old.Camp, old.Camp, old.Inventory, old.Level
	return s
}

// La chimère d'os.wiki, from the pavé to the armour.
func TestBoneChimera(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2027, 6, 16, 22, 0)
	q := c.Quests.ByID["la_chimere_d_os"]
	s := campAt(t, c, map[string]int{"masse": 1}, at)
	r := NewRNG(5)
	heal := func() {
		s.InComa, s.Disease = false, nil
		for _, v := range allVitals {
			s.Vitals[v] = 100
		}
	}
	step := func(id string) error {
		heal()
		_, err := Do(&s, c, cfg, r, Input{Action: content.QuestActionID(q.ID, id)}, at)
		return err
	}
	s.Pos, _ = findTerrain(c, "ruine")
	winter := campState(t, c, nil)
	winter.Pos = s.Pos
	Advance(&winter, c, cfg, noon)
	if hasAction(Available(&winter, c, cfg, noon), content.QuestActionID(q.ID, "pave")) {
		t.Error("the quest is open in November")
	}
	if err := step("pave"); err != nil {
		t.Fatal(err)
	}
	if err := step("corne"); err != nil {
		t.Fatal(err)
	}
	for terrain, beast := range q.Steps[2].Beasts {
		pos, ok := findTerrain(c, terrain)
		if !ok {
			t.Fatalf("no %s", terrain)
		}
		tr, _ := terrainAt(c, pos)
		if !slices.Contains(tr.Actions, "chasser") && !slices.Contains(tr.Actions, "chasser_un_animal_marin") && terrain != "source" {
			t.Errorf("%s: no hunt, %s cannot be met", terrain, beast)
		}
		s.Pos = pos
		var res Result
		met := 0
		for range 2000 {
			heal()
			if questBeast(&s, c, cfg, r, terrain, at, &res) {
				met++
			}
		}
		if met < 2 {
			t.Errorf("%s: met %d times, life must last more than a fight", beast, met)
		}
		s.Inventory[beast] = 0
	}
	if s.Quests[q.ID].Step != "fabriquer" {
		t.Fatalf("step %+v, %v", s.Quests[q.ID], s.Inventory)
	}
	s.Pos = *s.Camp
	at = paris(2027, 6, 17, 0, 30) // the season is over, the quest begun can be finished
	if err := step("fabriquer"); err != nil || s.Inventory["chimere_en_os"] != 1 || s.Vitals[content.Energie] != 85 {
		t.Fatalf("chimera: %v", err)
	}
	if err := step("detruire"); err != nil || s.Inventory["plastron_en_os"] != 1 || s.Inventory["masse"] != 1 || s.Inventory["pave"] != 0 {
		t.Fatalf("armour: %v %v", err, s.Inventory)
	}
	Advance(&s, c, cfg, at)
	s.Pos, _ = findTerrain(c, "ruine")
	if hasAction(Available(&s, c, cfg, at), content.QuestActionID(q.ID, "pave")) {
		t.Error("the quest starts again out of its season")
	}
}

// Le trésor de Brigand le bon Jean.wiki.
func TestBrigandTreasure(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	const id = "le_tresor_de_brigand_le_bon_jean"
	s := campAt(t, c, nil, paris(2027, 3, 15, 12, 0))
	r := NewRNG(2)
	step := func(name, terrain string) error {
		s.Pos, _ = findTerrain(c, terrain)
		s.Vitals[content.Energie] = 100
		_, err := Do(&s, c, cfg, r, Input{Action: content.QuestActionID(id, name)}, paris(2027, 3, 15, 12, 0))
		return err
	}
	if err := step("parchemin", "ruine"); err != nil {
		t.Fatal(err)
	}
	for n := 0; s.Inventory["cle_de_la_cale"] == 0; n++ {
		if err := step("mat", "vieille_epave"); err != nil || n > 100 {
			t.Fatalf("mast %d: %v", n, err)
		}
	}
	for range 5 {
		if err := step("cale", "epave_pirate"); err != nil {
			t.Fatal(err)
		}
	}
	found := s.Inventory["casque_de_conquistador"] + s.Inventory["armure_de_conquistador"] + s.Inventory["bottes_de_conquistador"] + s.Inventory["hallebarde"]
	if found+s.Inventory["boite_d_asticots"] == 0 || s.Inventory["cle_de_la_cale"] != 0 || s.Inventory["parchemin_verdatre_de_brigand"] != 0 || !QuestDone(&s, id) {
		t.Errorf("hold: %v, done %v", s.Inventory, QuestDone(&s, id))
	}
	if _, ghost := s.Inventory[""]; ghost {
		t.Error("an object without a name")
	}
}
