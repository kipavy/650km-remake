package game

import (
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func useMini(t *testing.T) *content.Content {
	t.Helper()
	c := richMini(t)
	c.Items["sachet_de_the"] = content.Item{ID: "sachet_de_the", Name: "Sachet de thé", Use: &content.ItemUse{Vital: map[content.Vital]int{content.Energie: 30}}}
	c.Items["pet_de_lapin"] = content.Item{ID: "pet_de_lapin", Name: "Pet de lapin", Use: &content.ItemUse{LeaveComa: true}}
	c.Items["aspirine"] = content.Item{ID: "aspirine", Name: "Aspirine", Use: &content.ItemUse{Cures: []string{"migraine"}}}
	c.Items["machette_a_bois"] = content.Item{ID: "machette_a_bois", Name: "Machette à bois",
		Use: &content.ItemUse{Gather: map[string]float64{"bois": 0.1}, DurationHours: 120}}
	c.Items["caillou"] = content.Item{ID: "caillou", Name: "Caillou"}
	return c
}

func TestUseVitalCapped(t *testing.T) {
	c := useMini(t)
	s := newBeach(c)
	s.Vitals[content.Energie] = 50
	s.Inventory["sachet_de_the"] = 2
	if _, err := Use(&s, c, config.Default(), "sachet_de_the", 2, noon); err != nil {
		t.Fatal(err)
	}
	if s.Vitals[content.Energie] != 100 || s.Inventory["sachet_de_the"] != 0 {
		t.Errorf("energy %d inv %v", s.Vitals[content.Energie], s.Inventory)
	}
	if _, ok := s.Inventory["sachet_de_the"]; ok {
		t.Error("empty stack kept")
	}
}

func TestUseLeaveComa(t *testing.T) {
	c := useMini(t)
	s := comaState(c)
	s.Inventory["pet_de_lapin"] = 1
	if _, err := Use(&s, c, config.Default(), "pet_de_lapin", 1, noon); err != nil {
		t.Fatal(err)
	}
	if s.InComa {
		t.Fatal("still in coma")
	}
	for _, v := range []content.Vital{content.Sante, content.Faim, content.Soif, content.Hygiene} {
		if s.Vitals[v] != 50 {
			t.Errorf("%s = %d", v, s.Vitals[v])
		}
	}
	if s.Vitals[content.Energie] != 100 || s.Inventory["pet_de_lapin"] != 0 {
		t.Errorf("energy %d inv %v", s.Vitals[content.Energie], s.Inventory)
	}
	// Outside a coma it is refused and kept.
	s.Inventory["pet_de_lapin"] = 1
	_, err := Use(&s, c, config.Default(), "pet_de_lapin", 1, noon)
	refused(t, err)
	if s.Inventory["pet_de_lapin"] != 1 {
		t.Error("consumed on refusal")
	}
}

func TestUseCureWithoutDisease(t *testing.T) {
	c := useMini(t)
	s := newBeach(c)
	s.Inventory["aspirine"] = 1
	res, err := Use(&s, c, config.Default(), "aspirine", 1, noon)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, m := range res.Messages {
		found = found || m == "Vous n'êtes pas malade."
	}
	if !found || s.Inventory["aspirine"] != 0 {
		t.Errorf("messages %v inv %v", res.Messages, s.Inventory)
	}
}

func TestUseRefusals(t *testing.T) {
	c := useMini(t)
	cfg := config.Default()
	cases := map[string]func(s *State) (string, int){
		"unknown":    func(s *State) (string, int) { return "nope", 1 },
		"not usable": func(s *State) (string, int) { s.Inventory["caillou"] = 1; return "caillou", 1 },
		"not owned":  func(s *State) (string, int) { return "sachet_de_the", 1 },
		"too many":   func(s *State) (string, int) { s.Inventory["sachet_de_the"] = 1; return "sachet_de_the", 2 },
		"zero":       func(s *State) (string, int) { s.Inventory["sachet_de_the"] = 1; return "sachet_de_the", 0 },
		"negative":   func(s *State) (string, int) { s.Inventory["sachet_de_the"] = 1; return "sachet_de_the", -1 },
		"huge":       func(s *State) (string, int) { s.Inventory["sachet_de_the"] = 5000; return "sachet_de_the", 5000 },
		"coma": func(s *State) (string, int) {
			*s = comaState(c)
			s.Inventory["sachet_de_the"] = 1
			return "sachet_de_the", 1
		},
		"two buffs": func(s *State) (string, int) { s.Inventory["machette_a_bois"] = 2; return "machette_a_bois", 2 },
	}
	for name, mk := range cases {
		s := newBeach(c)
		item, n := mk(&s)
		before := clone(s)
		_, err := Use(&s, c, cfg, item, n, noon)
		refused(t, err)
		if len(s.Inventory) != len(before.Inventory) || s.Vitals[content.Energie] != before.Vitals[content.Energie] || len(s.Buffs) != 0 {
			t.Errorf("%s: state changed", name)
		}
	}
}

func TestUseBuffAppliesThenExpires(t *testing.T) {
	c := useMini(t)
	cfg := config.Default()
	s := newBeach(c)
	s.Inventory["machette_a_bois"] = 2
	base := GatherBonus(&s, c, cfg, "bois")
	if _, err := Use(&s, c, cfg, "machette_a_bois", 1, noon); err != nil {
		t.Fatal(err)
	}
	if got := GatherBonus(&s, c, cfg, "bois"); got != base+0.1 {
		t.Errorf("bonus %v, want %v", got, base+0.1)
	}
	if GatherBonus(&s, c, cfg, "pierre") != 0 {
		t.Error("buff leaked to another resource")
	}
	_, err := Use(&s, c, cfg, "machette_a_bois", 1, noon.Add(time.Hour))
	refused(t, err)
	if s.Inventory["machette_a_bois"] != 1 {
		t.Error("second use consumed")
	}
	Advance(&s, c, cfg, noon.Add(119*time.Hour))
	if len(s.Buffs) != 1 {
		t.Fatalf("buff expired early: %v", s.Buffs)
	}
	Advance(&s, c, cfg, noon.Add(121*time.Hour))
	if len(s.Buffs) != 0 || GatherBonus(&s, c, cfg, "bois") != base {
		t.Errorf("buff not expired: %v", s.Buffs)
	}
	s.InComa = false // 121 h without food; only expiry matters here
	// Usable again once expired.
	if _, err := Use(&s, c, cfg, "machette_a_bois", 1, noon.Add(121*time.Hour)); err != nil {
		t.Fatal(err)
	}
}

func TestBuffBonusStillCapped(t *testing.T) {
	c := useMini(t)
	cfg := config.Default()
	s := newBeach(c)
	s.Buffs = []Buff{{Item: "x", Gather: map[string]float64{"bois": 5}, Until: noon.Add(time.Hour)}}
	if got := GatherBonus(&s, c, cfg, "bois"); got != cfg.GatherBonusCap {
		t.Errorf("bonus %v", got)
	}
}
