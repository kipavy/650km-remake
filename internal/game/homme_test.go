package game

import (
	"strings"
	"testing"

	"km650/internal/content"
)

// inRoom puts a player in the first cell of kind in the ruins of island, on a Sunday.
func inRoom(t *testing.T, c *content.Content, island, kind string, inv map[string]int) State {
	t.Helper()
	s := NewState(c, quietCfg(), shaolanRuine, paris(2026, 12, 6, 15, 0))
	s.Inventory = cloneMap(inv)
	s.Vitals[content.Energie] = 100
	goRoom(t, c, &s, island, kind)
	return s
}

func goRoom(t *testing.T, c *content.Content, s *State, island, kind string) {
	t.Helper()
	for _, cell := range c.Ruins.Plans[island].Cells {
		if cell.Kind == kind {
			s.Ruin = &RuinRun{Island: island, Cell: cell.Cell, Session: "2026-12-06"}
			return
		}
	}
	t.Fatalf("no %s in %s", kind, island)
}

const manInBlack = "salle_derriere_la_porte_bleue_l_homme_en_noir__"

// Salles des ruines.wiki « Il échange ».
func TestManInBlackTrades(t *testing.T) {
	c, cfg, at := loadReal(t), quietCfg(), paris(2026, 12, 6, 15, 0)
	s := inRoom(t, c, "shaolan", "homme_en_noir", map[string]int{"machette_epaisse": 12, "hallebarde": 5})
	do := func(id string) error {
		_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: manInBlack + id}, at)
		return err
	}
	if do("troquer_10_machettes_epaisses") == nil {
		t.Error("a trade before its category")
	}
	if hasAction(Available(&s, c, cfg, at), manInBlack+"ecouter_l_homme_sombre") {
		t.Error("he speaks on Shaolan")
	}
	if err := do("choisir_la_categorie_feu"); err != nil {
		t.Fatal(err)
	}
	if err := do("choisir_la_categorie_air"); err != nil {
		t.Fatalf("another category: %v", err)
	}
	if do("troquer_10_sachets_de_riz") == nil {
		t.Error("a trade without the objects")
	}
	if err := do("troquer_10_machettes_epaisses"); err != nil || s.Inventory["machette_epaisse"] != 2 || s.Inventory["quartz"] != 100 {
		t.Errorf("trade: %v %v", err, s.Inventory)
	}
	if do("troquer_10_machettes_epaisses") == nil || do("choisir_la_categorie_feu") == nil {
		t.Error("a second trade in the same visit")
	}
	trades := 0
	for _, a := range c.Ruins.Rooms[strings.TrimSuffix(manInBlack, "__")].Actions {
		if a.In != "" && a.In != "parle" {
			trades++
		}
		if a.Image == "" {
			t.Errorf("%s: no icon", a.ID)
		}
	}
	if trades != 33 {
		t.Errorf("%d trades", trades)
	}
}

// Quête des papillons.wiki, from the bag to the riddle.
func TestButterflyQuest(t *testing.T) {
	c, cfg, at := loadReal(t), quietCfg(), paris(2026, 12, 6, 15, 0)
	s := inRoom(t, c, "mokona", "papillons_1", map[string]int{"ficelle": 20, "tissu": 400})
	if _, err := Craft(&s, c, cfg, "sac_a_papillons", 2, at); err != nil {
		t.Fatal(err)
	}
	step := func(id string) error {
		_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: content.QuestActionID("quete_des_papillons", id)}, at)
		return err
	}
	if err := step("capturer"); err != nil || s.Inventory["sac_a_papillons_plein"] != 1 || s.Inventory["sac_a_papillons"] != 1 {
		t.Fatalf("capture: %v %v", err, s.Inventory)
	}
	goRoom(t, c, &s, "mokona", "papillons_2")
	if len(RuinExitsOpen(c, cfg, s.Ruin)) != 0 {
		t.Error("the way is open before the butterflies")
	}
	if err := step("instinct"); err != nil || s.Inventory["lettre_h_sur_un_bout_de_tissu"] != 1 || len(RuinExitsOpen(c, cfg, s.Ruin)) == 0 {
		t.Fatalf("lâcher: %v %v", err, RuinExitsOpen(c, cfg, s.Ruin))
	}
	goRoom(t, c, &s, "mokona", "homme_en_noir")
	if step("arche") == nil {
		t.Error("an answer before the riddle")
	}
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: manInBlack + "ecouter_l_homme_sombre"}, at)
	if err != nil || s.Inventory["sac_a_papillons"] != 0 || !strings.Contains(strings.Join(res.Messages, " "), "Qui suis-je") {
		t.Fatalf("listen: %v %v", err, res.Messages)
	}
	wrong := clone(s)
	wrong.Inventory["tole"], wrong.Inventory["viande"] = 100, 4
	if _, err := Do(&wrong, c, cfg, NewRNG(1), Input{Action: manInBlack + "dire_avec_conviction_le_placenta"}, at); err != nil ||
		(wrong.Inventory["tole"] != 24 && wrong.Inventory["viande"] != 0) {
		t.Errorf("wrong answer: %v %v", err, wrong.Inventory)
	}
	if hasAction(Available(&wrong, c, cfg, at), content.QuestActionID("quete_des_papillons", "arche")) {
		t.Error("a second answer after a wrong one")
	}
	if err := step("arche"); err != nil || s.Inventory["lettre_a_sur_un_bout_de_tissu"] != 0 ||
		s.Inventory["hache_de_ceremonie"]+s.Inventory["veste_de_l_elu"]+s.Inventory["opale"] == 0 {
		t.Errorf("answer: %v %v", err, s.Inventory)
	}
}

// forum:22701: « récupérer 2 fois plus d'algues gluantes », and the aptitudes that count for them.
func TestAlgaeScraper(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	harvest := func(item string, points int) int {
		s := NewState(c, cfg, Pos{Island: "karaho", Row: 1, Col: 6}, noon) // B7
		s.Pos = Pos{Island: "karaho", Row: 1, Col: 6}
		s.Quests = map[string]QuestProgress{"mon_reve_etait_trop_beau": {Step: "algues_gluantes"}}
		s.Inventory = map[string]int{}
		s.Aptitudes["maitrise_de_la_terre"] = points
		if item != "" {
			s.Inventory[item] = 1
			if _, err := Use(&s, c, cfg, item, 1, noon); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := Do(&s, c, cfg, NewRNG(1), Input{Action: content.QuestActionID("mon_reve_etait_trop_beau", "algues_gluantes")}, noon); err != nil {
			t.Fatal(err)
		}
		return s.Inventory["algues_gluantes"]
	}
	for item, want := range map[string]int{"": 15, "gratte_algues": 30, "gratte_algues_parfait": 75} {
		if n := harvest(item, 0); n != want {
			t.Errorf("%q: %d algues, want %d", item, n, want)
		}
	}
	if n := harvest("", 10); n != 18 {
		t.Errorf("10 points: %d algues, want 18", n)
	}
}
