package game

import (
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// under returns quietCfg with an event of the real catalogue forced around noon.
func under(id string) config.Config {
	cfg := quietCfg()
	forceEvent(&cfg, id, noon.Add(-time.Hour), noon.Add(time.Hour))
	return cfg
}

// Mini-évènements.wiki: « La fabrication des vêtements en tissu coûte deux fois moins de ressources. Les frondes, sagaies
// et collets ne coûtent qu'une unité de chaque ressource. »
func TestCraftOffers(t *testing.T) {
	c := loadReal(t)
	quiet, cfg := quietCfg(), under("week_end_pour_les_petits_niveaux")
	if EventContent(c, quiet, noon) != c {
		t.Error("the content changes without an event")
	}
	offer := EventContent(c, cfg, noon)
	for item, half := range map[string]bool{"veste_en_tissu": true, "collet": false} {
		full, _ := recipeOf(c, item)
		cut, _ := recipeOf(offer, item)
		if len(full.Needs) == 0 || len(cut.Needs) != len(full.Needs) {
			t.Fatalf("%s: %v %v", item, full.Needs, cut.Needs)
		}
		for id, n := range full.Needs {
			want := 1
			if half {
				want = (n + 1) / 2
			}
			if cut.Needs[id] != want {
				t.Errorf("%s: %d %s, want %d (full price %d)", item, cut.Needs[id], id, want, n)
			}
		}
		s := campState(t, c, cut.Needs)
		s.Inventory[full.Book] = 1
		if _, err := Craft(&s, c, cfg, item, 1, noon); err != nil {
			t.Errorf("%s at the reduced price: %v", item, err)
		}
	}
	s := campState(t, c, map[string]int{"abri_de_fortune": 1})
	needs, _ := recipeOf(EventContent(c, under("rahan"), noon), "douche")
	for id, n := range needs.Needs {
		s.Inventory[id] = n
	}
	if _, err := Build(&s, c, quiet, "douche", noon); err == nil {
		t.Error("douche at half price without the event")
	}
	if _, err := Build(&s, c, under("rahan"), "douche", noon); err != nil {
		t.Errorf("douche under Rahan: %v", err)
	}
}

func TestEventFishBathFindAP(t *testing.T) {
	c := loadReal(t)
	// baths x 3 and x 6
	act := c.Actions["se_baigner_en_eau_vive"]
	if m := eventNamedMult(c, under("l_or_est_present_sur_l_ile"), noon, act); m != 3 {
		t.Errorf("bath x %v", m)
	}
	if m := eventNamedMult(c, under("un_service_pas_comme_les_autres"), noon, c.Actions["pecher"]); m != 3 {
		t.Errorf("fishing x %v", m)
	}
	if m := eventNamedMult(c, under("vive_2008"), noon, c.Actions["pecher"]); m != 1 {
		t.Errorf("fishing under a gathering event x %v", m)
	}
	// findable objects, on the crash site only
	found := map[string]int{}
	for seed := range int64(300) {
		s := campState(t, c, nil)
		s.Pos = shaolanAt("B3")
		res, err := Do(&s, c, under("a_la_recherche_du_fruit_autorise"), NewRNG(seed), Input{Action: "rechercher_un_objet_civilise"}, noon)
		if err != nil {
			t.Fatal(err)
		}
		for id := range res.Found {
			found[id]++
		}
	}
	if found["pomme_bleue"] < 3 || found["escabeau"] < 3 {
		t.Errorf("found %v", found)
	}
	// adventure points on every animal
	cfg := under("l_aventure_c_est_encore_l_aventure")
	if n := eventAP(c, cfg, noon, content.Animal{}); n != 2 {
		t.Errorf("%d points for an animal without", n)
	}
	if n := eventAP(c, cfg, noon, content.Animal{AP: 5}); n != 5 {
		t.Errorf("%d points for an animal with 5", n)
	}
}

func TestSeasonGifts(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	s := campState(t, c, map[string]int{"cadeau_de_la_saint_valentin": 1, "castor_aux_longues_dents": 1, "souvenir_du_printemps": 1, "poisson_d_avril": 2})
	const wood = "ramassage_de_bois"
	if hasAction(Available(&s, c, cfg, noon), wood) {
		t.Error("the castor works before it is used")
	}
	use := func(id string, n int) Result {
		res, err := Use(&s, c, cfg, id, n, noon)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		return res
	}
	total := 0
	for id, n := range use("poisson_d_avril", 2).Found {
		if c.Resources[id].Category != "minerale" || n%100 != 0 {
			t.Errorf("poisson d'avril: %d %s", n, id)
		}
		total += n
	}
	if total != 200 {
		t.Errorf("poisson d'avril: %d minerals", total)
	}
	use("castor_aux_longues_dents", 1)
	s.Vitals[content.Energie] = 50
	res, err := Do(&s, c, cfg, NewRNG(1), Input{Action: wood}, noon)
	if err != nil || res.Found["bois"] < 25 || res.Found["bois"] > 50 || s.Vitals[content.Energie] != 48 {
		t.Errorf("castor: %v %v, energy %d", err, res.Found, s.Vitals[content.Energie])
	}
	if hasAction(Available(&s, c, cfg, noon.Add(25*time.Hour)), wood) && func() bool { w := clone(s); Advance(&w, c, cfg, noon.Add(25*time.Hour)); return len(w.Buffs) > 0 }() {
		t.Error("the castor stays more than a day")
	}
	plain, _ := gatherQuantity(&s, c, cfg, NewRNG(3), c.Actions["ramasser_des_feuilles"], noon)
	use("souvenir_du_printemps", 1)
	if q, _ := gatherQuantity(&s, c, cfg, NewRNG(3), c.Actions["ramasser_des_feuilles"], noon); q != 3*plain {
		t.Errorf("souvenir du printemps: %d, want 3 x %d", q, plain)
	}

	// 4 hours of gifts, against the same player without it
	a := campState(t, c, map[string]int{"cadeau_de_la_saint_valentin": 1})
	for _, v := range allVitals {
		a.Vitals[v] = 50
	}
	b := clone(a)
	if _, err := Use(&a, c, cfg, "cadeau_de_la_saint_valentin", 1, noon); err != nil {
		t.Fatal(err)
	}
	later := noon.Add(8 * time.Hour)
	b.LastEnergy, a.LastEnergy = later, later
	Advance(&a, c, cfg, later)
	Advance(&b, c, cfg, later)
	for v, want := range map[content.Vital]int{content.Energie: 40, content.Hygiene: 8, content.Faim: 4, content.Soif: 4} {
		if d := a.Vitals[v] - b.Vitals[v]; d != want {
			t.Errorf("%s: +%d in all, want +%d", v, d, want)
		}
	}
}

func TestShopSeason(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	for _, tc := range []struct {
		at time.Time
		ok bool
	}{{paris(2027, 2, 9, 23, 59), false}, {paris(2027, 2, 10, 0, 1), true}, {paris(2027, 2, 16, 23, 59), true}, {paris(2027, 2, 17, 0, 1), false}} {
		s := NewState(c, cfg, shaolanAt("B4"), tc.at)
		s.ShopPoints = 1000
		if _, err := Buy(&s, c, cfg, "cadeau_de_la_saint_valentin", 1, tc.at); (err == nil) != tc.ok {
			t.Errorf("%s: %v", tc.at.Format("02/01 15:04"), err)
		}
	}
}

// forum:30237: the spring quest, from 20 to 31 March, and its blessing as often as wanted.
func TestSpringQuest(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	at := paris(2027, 3, 25, 12, 0)
	s := NewState(c, cfg, shaolanAt("B7"), at) // grotte
	s.Pos = shaolanAt("B7")
	camp := shaolanAt("B4")
	s.Camp = &camp
	step := func(id string) error {
		s.Vitals[content.Energie] = 100
		_, err := Do(&s, c, cfg, NewRNG(1), Input{Action: content.QuestActionID("quete_du_printemps", id)}, at)
		return err
	}
	early := clone(s)
	early.LastDay = ""
	if hasAction(Available(&early, c, cfg, at), content.QuestActionID("quete_du_printemps", "piaillements")) {
		t.Error("listed before the clock opened the quest")
	}
	if err := step("piaillements"); err != nil || s.Inventory["hirondelle_blessee"] != 1 {
		t.Fatalf("grotte: %v", err)
	}
	s.Pos = camp
	for _, id := range []string{"bois", "feuille", "myrte", "bourrache", "lierre_terrestre", "quintefeuille", "saponaire"} {
		s.Inventory[id] = 50
	}
	if err := step("nid"); err != nil || s.Inventory["nid_douillet"] != 1 || s.Inventory["hirondelle_blessee"] != 0 {
		t.Fatalf("nid: %v", err)
	}
	if err := step("offrande"); err != nil || s.Inventory["myrte"] != 30 || !buffActive(&s, "souvenir_du_printemps") {
		t.Fatalf("offrande: %v", err)
	}
	if step("offrande") == nil {
		t.Error("two blessings at once")
	}
	at = at.Add(121 * time.Minute)
	if err := step("offrande"); err != nil {
		t.Errorf("second offering, two hours later: %v", err)
	}
	at = paris(2027, 4, 1, 0, 5)
	Advance(&s, c, cfg, at)
	if _, on := s.Quests["quete_du_printemps"]; on || s.Inventory["nid_d_hirondelle"] != 1 || s.Inventory["nid_douillet"] != 0 {
		t.Errorf("after the season: %v %v", s.Quests, s.Inventory["nid_d_hirondelle"])
	}
}

// forum:30237 and 51037: one poisson a day on the coast, the first days of April.
func TestAprilFish(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	id := content.QuestActionID("poisson_d_avril", "chasser")
	try := func(s *State, at time.Time) error {
		s.InComa = false
		for _, v := range allVitals {
			s.Vitals[v] = 100
		}
		_, err := Do(s, c, cfg, NewRNG(1), Input{Action: id}, at)
		return err
	}
	var beachPos Pos
	for r := range 9 {
		for col := range 9 {
			if tid, _ := c.CellTerrain("shaolan", r, col); tid == "plage" {
				beachPos = Pos{Island: "shaolan", Row: r, Col: col}
			}
		}
	}
	at := paris(2027, 4, 1, 10, 0)
	s := NewState(c, cfg, beachPos, at)
	s.Pos = beachPos
	if err := try(&s, at); err != nil || s.Inventory["poisson_d_avril"] != 1 {
		t.Fatalf("1 April: %v", err)
	}
	if try(&s, at.Add(time.Hour)) == nil {
		t.Error("two on the same day")
	}
	if err := try(&s, at.AddDate(0, 0, 1)); err != nil {
		t.Errorf("2 April: %v", err)
	}
	if try(&s, at.AddDate(0, 0, 5)) == nil {
		t.Error("still there on 6 April")
	}
}
