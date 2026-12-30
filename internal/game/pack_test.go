package game

import (
	"errors"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

const boarQuest = "la_chasse_aux_animaux_dangereux"

func boarHunter(t *testing.T, c *content.Content) State {
	t.Helper()
	s := NewState(c, config.Default(), Pos{Island: "shaolan"}, noon)
	for row := range 9 {
		for col := range 9 {
			if tr, ok := terrainAt(c, Pos{"shaolan", row, col}); ok && tr.ID == "jungle" {
				s.Pos = Pos{"shaolan", row, col}
			}
		}
	}
	s.Quests = map[string]QuestProgress{boarQuest: {Step: "chasser"}}
	s.Inventory = map[string]int{"lance_empoisonnee": 1, "parchemin_ensanglante": 1, "parchemin_tachete_de_rouge": 1, "gant_vert": 1}
	s.Equipped = map[string]string{WeaponSlot: "lance_empoisonnee"}
	return s
}

// The pack falls animal by animal, the wounds stay from one fight to the next, the boar comes last (retro, 2026-12-22).
func TestBoarPack(t *testing.T) {
	c, cfg := loadData(t), config.Default()
	s := boarHunter(t, c)
	act := Input{Action: content.QuestActionID(boarQuest, "chasser")}
	r := NewRNG(3)
	fights, hurt := 0, map[string]int{}
	for ; !QuestDone(&s, boarQuest) && fights < 300; fights++ {
		s.InComa = false
		for _, v := range []content.Vital{content.Sante, content.Faim, content.Soif, content.Hygiene, content.Energie} {
			s.Vitals[v] = 100
		}
		s.Inventory["lance_empoisonnee"], s.Wear = 1, nil
		s.Equipped = map[string]string{WeaponSlot: "lance_empoisonnee"}
		res, err := Do(&s, c, cfg, r, act, noon)
		if err != nil {
			t.Fatal(err)
		}
		cb := res.Combat
		if left, ok := hurt[cb.Animal]; ok && cb.Life != left {
			t.Fatalf("%s comes back with %d, left with %d", cb.Animal, cb.Life, left)
		}
		if cb.Animal == "sanglier_furieux" && s.Kills["loup_furieux"]+s.Kills["ours_furieux"]+s.Kills["panthere_furieuse"]+s.Kills["tigre_furieux"] != 4 {
			t.Fatal("the boar came before the end of its pack")
		}
		hurt[cb.Animal] = s.Quests[boarQuest].Wounds[cb.Animal]
		if !QuestDone(&s, boarQuest) && s.Inventory["parchemin_ensanglante"] != 1 {
			t.Fatal("the parchment is paid before the death of the boar")
		}
	}
	if !QuestDone(&s, boarQuest) || s.Kills["sanglier_furieux"] != 1 {
		t.Fatalf("not over after %d fights: %+v", fights, s.Quests[boarQuest])
	}
	if s.AP != 4*90+600 || s.Inventory["viande"] != 4*30+500 || s.Inventory["manuel_de_survie_5"] != 1 || s.Inventory["couteau_belge"] != 1 ||
		s.Inventory["fleches_doum_doum"] != 30 || s.Inventory["parchemin_ensanglante"] != 0 {
		t.Errorf("AP %d, %v", s.AP, s.Inventory)
	}
}

// Without the spear the hunt costs no energy, and a broken one can be made again: the amanites come back.
func TestBoarWithoutSpear(t *testing.T) {
	c, cfg := loadData(t), config.Default()
	s := boarHunter(t, c)
	s.Equipped, s.Vitals[content.Energie] = nil, 50
	if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: content.QuestActionID(boarQuest, "chasser")}, noon); !errors.Is(err, ErrRefused) || s.Vitals[content.Energie] != 50 {
		t.Errorf("without a spear: %v, energy %d", err, s.Vitals[content.Energie])
	}
	for row := range 9 {
		for col := range 9 {
			if tr, ok := terrainAt(c, Pos{"shaolan", row, col}); ok && tr.ID == "colline" {
				s.Pos = Pos{"shaolan", row, col}
			}
		}
	}
	id := content.QuestActionID(boarQuest, "amanites")
	for range 5 {
		s.Vitals[content.Energie] = 100
		if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: id}, noon.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if s.Inventory["amanite_phalloide"] != 50 || s.Quests[boarQuest].Step != "chasser" {
		t.Errorf("amanites %d, step %q", s.Inventory["amanite_phalloide"], s.Quests[boarQuest].Step)
	}
	if hasAction(Available(&s, c, cfg, noon.Add(time.Minute)), id) {
		t.Error("the amanites are still offered with 50 of them")
	}
}

// The venom of the ruins (forum:42189.1) and its remedies.
func TestVenom(t *testing.T) {
	c, cfg := loadData(t), config.Default()
	d := c.Diseases["venin"]
	if d.Severity != 3 || d.DurationHours != 10 || len(d.Remedies) != 4 {
		t.Fatalf("venin %+v", d)
	}
	rooms := 0
	for _, a := range c.Ruins.Actions {
		for _, o := range a.Outcomes {
			if o.Disease == "venin" {
				rooms++
			}
		}
	}
	if rooms != 2 {
		t.Errorf("%d issues with a venom, want 2", rooms)
	}
	s := NewState(c, cfg, Pos{Island: "shaolan"}, noon)
	CatchDisease(&s, c, cfg, "venin", noon)
	s.Inventory = map[string]int{"anti_venin_parfait": 1}
	if _, err := Use(&s, c, cfg, "anti_venin_parfait", 1, noon); err != nil || s.Disease != nil {
		t.Errorf("not cured: %v %+v", err, s.Disease)
	}
}
