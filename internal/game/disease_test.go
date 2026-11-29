package game

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

const champignons = "recolter_des_champignons"

// diseaseMini adds the §4 diseases, a risky gather action and remedies to the mini content.
func diseaseMini(t *testing.T) *content.Content {
	t.Helper()
	c := useMini(t)
	add := func(id, name string, sev, hours int, per map[content.Vital]float64) {
		c.Diseases[id] = content.Disease{ID: id, Name: name, Severity: sev, PerHour: per, DurationHours: hours, Source: "guess"}
	}
	add("fievre", "Fièvre", 2, 15, map[content.Vital]float64{content.Hygiene: -5, content.Sante: -1})
	add("rhume", "Rhume", 1, 20, map[content.Vital]float64{content.Sante: -1, content.Faim: -1, content.Soif: -5})
	add("tuberculose", "Tuberculose", 4, 48, map[content.Vital]float64{content.Sante: -5, content.Faim: -10})
	add("grippe", "Grippe", 4, 48, map[content.Vital]float64{content.Hygiene: -10, content.Sante: -5})
	add("poison_leger", "Poison léger", 1, 8, map[content.Vital]float64{content.Sante: -2})
	c.Actions[champignons] = content.Action{ID: champignons, Name: "Récolter des champignons", Kind: "gather", Energy: 5,
		Yields: "feuille", Quantity: "normal", Disease: 0.05, Source: "guess"}
	tr := c.Terrains["plage"]
	tr.Actions = append(tr.Actions, champignons)
	c.Terrains["plage"] = tr
	c.Items["anti_fievre_leger"] = content.Item{ID: "anti_fievre_leger", Name: "Anti fièvre léger",
		Use: &content.ItemUse{Cures: []string{"fievre"}, ReduceDiseaseHours: 10}}
	c.Items["tube_d_aspirine"] = content.Item{ID: "tube_d_aspirine", Name: "Tube d'aspirine",
		Use: &content.ItemUse{Cures: []string{"fievre", "infection"}}}
	return c
}

// calmCfg has no gauge decay, so only diseases change the vitals.
func calmCfg() config.Config {
	cfg := config.Default()
	cfg.Decay = map[content.Vital]int{content.Faim: 0, content.Soif: 0, content.Hygiene: 0}
	return cfg
}

type fixedRNG struct {
	f float64
	n int
}

func (r fixedRNG) Intn(n int) int   { return min(r.n, n-1) }
func (r fixedRNG) Float64() float64 { return r.f }

func TestFeverFifteenHoursThenGone(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c) // noon is 12:10 UTC
	CatchDisease(&s, c, cfg, "fievre", noon)
	if s.Disease == nil || !s.Disease.Until.Equal(noon.Add(15*time.Hour)) {
		t.Fatalf("disease %+v", s.Disease)
	}
	Advance(&s, c, cfg, noon.Add(15*time.Hour-time.Minute)) // 15 ticks: 13:00 .. 03:00
	if s.Vitals[content.Hygiene] != 25 || s.Vitals[content.Sante] != 85 || s.Disease == nil {
		t.Fatalf("hygiene %d sante %d disease %+v", s.Vitals[content.Hygiene], s.Vitals[content.Sante], s.Disease)
	}
	Advance(&s, c, cfg, noon.Add(15*time.Hour))
	if s.Disease != nil {
		t.Fatalf("disease still active at Until: %+v", s.Disease)
	}
	Advance(&s, c, cfg, noon.Add(20*time.Hour))
	if s.Vitals[content.Hygiene] != 25 || s.Vitals[content.Sante] != 85 {
		t.Errorf("effects after expiry: hygiene %d sante %d", s.Vitals[content.Hygiene], s.Vitals[content.Sante])
	}
	if !slicesContain(s.Log, "Vous n'êtes plus malade : Fièvre.") {
		t.Errorf("log %v", s.Log)
	}
}

func slicesContain(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

func TestDiarrheaHalfPointAccumulates(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c)
	CatchDisease(&s, c, cfg, "diarrhee", noon)
	want := []int{100, 99, 99, 98}
	for h, w := range want {
		Advance(&s, c, cfg, noon.Add(time.Duration(h+1)*time.Hour))
		if s.Vitals[content.Sante] != w {
			t.Fatalf("after %d h sante %d, want %d", h+1, s.Vitals[content.Sante], w)
		}
	}
	if s.Vitals[content.Soif] != 80 {
		t.Errorf("soif %d, want 80", s.Vitals[content.Soif])
	}
	if s.Disease.Frac[content.Sante] != 0 {
		t.Errorf("frac %v", s.Disease.Frac)
	}
}

func TestStackHigherSeverityReplaces(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c)
	CatchDisease(&s, c, cfg, "rhume", noon)
	later := noon.Add(8 * time.Hour) // 12 h of rhume left
	Advance(&s, c, cfg, later)
	CatchDisease(&s, c, cfg, "tuberculose", later)
	if s.Disease.ID != "tuberculose" || !s.Disease.Until.Equal(later.Add(54*time.Hour)) {
		t.Errorf("got %s until %v, want tuberculose until +54h", s.Disease.ID, s.Disease.Until.Sub(later))
	}
	if len(s.Disease.Frac) != 0 {
		t.Errorf("frac kept from the old disease: %v", s.Disease.Frac)
	}
}

func TestStackEqualOrLowerKeepsCurrent(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c)
	CatchDisease(&s, c, cfg, "grippe", noon)
	later := noon.Add(10 * time.Hour) // 38 h left
	CatchDisease(&s, c, cfg, "tuberculose", later)
	if s.Disease.ID != "grippe" || !s.Disease.Until.Equal(later.Add(62*time.Hour)) {
		t.Errorf("equal: %s until +%v, want grippe +62h", s.Disease.ID, s.Disease.Until.Sub(later))
	}
	CatchDisease(&s, c, cfg, "rhume", later)
	if s.Disease.ID != "grippe" || !s.Disease.Until.Equal(later.Add(72*time.Hour)) {
		t.Errorf("lower: %s until +%v, want grippe +72h", s.Disease.ID, s.Disease.Until.Sub(later))
	}
}

func TestWaterMasteryShortensDisease(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c)
	s.Aptitudes["maitrise_de_l_eau"] = 30
	CatchDisease(&s, c, cfg, "fievre", noon)
	if got := s.Disease.Until.Sub(noon); got != 630*time.Minute {
		t.Errorf("duration %v, want 10h30", got)
	}
}

func TestDiseaseRisk(t *testing.T) {
	cfg := config.Default()
	base := content.Action{ID: "action_risquee", Disease: 0.05}
	water := content.Action{ID: "boire_de_l_eau_fraiche", Disease: 0.05} // health sensitive: no risk at full health
	shrooms := content.Action{ID: champignons, Disease: 0.05}
	cases := []struct {
		name            string
		act             content.Action
		sante, hyg, med int
		want            float64
	}{
		{"clean", base, 100, 100, 0, 0.05},
		{"hygiene 50", base, 100, 50, 0, 0.05},
		{"hygiene 49", base, 100, 49, 0, 0.075},
		{"hygiene 25", base, 100, 25, 0, 0.075},
		{"hygiene 24", base, 100, 24, 0, 0.1},
		{"medecine 30", base, 100, 100, 30, 0.025},
		{"water full health", water, 100, 100, 0, 0},
		{"champignons full health", shrooms, 100, 100, 0, 0},
		{"champignons hurt", shrooms, 99, 100, 0, 0.05},
		{"water hurt", water, 99, 100, 0, 0.05},
		{"safe action", content.Action{ID: "boire_de_l_eau_salee"}, 50, 0, 0, 0},
	}
	for _, tc := range cases {
		s := State{Vitals: map[content.Vital]int{content.Sante: tc.sante, content.Hygiene: tc.hyg}, Aptitudes: map[string]int{"medecine": tc.med}}
		if got := DiseaseRisk(&s, cfg, tc.act); got < tc.want-1e-9 || got > tc.want+1e-9 {
			t.Errorf("%s: risk %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestRiskyActionCatchesDisease(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c)
	s.Vitals[content.Sante] = 90 // champignons are only risky below full health (forum:46409.17)
	res, err := Do(&s, c, cfg, fixedRNG{f: 0, n: 0}, Input{Action: champignons}, noon)
	if err != nil {
		t.Fatal(err)
	}
	// Severity 1 first (weight 60); poison_leger is never drawn; diarrhee sorts first.
	if s.Disease == nil || s.Disease.ID != "diarrhee" || !s.Disease.Until.Equal(noon.Add(20*time.Hour)) {
		t.Fatalf("disease %+v", s.Disease)
	}
	if !slicesContain(res.Messages, "Vous tombez malade : Diarrhée.") {
		t.Errorf("messages %v", res.Messages)
	}
	// A high roll catches nothing.
	s = newBeach(c)
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0.99}, Input{Action: champignons}, noon); err != nil || s.Disease != nil {
		t.Errorf("disease %+v err %v", s.Disease, err)
	}
}

func TestDiseaseDrawBySeverityExcludesPoisons(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	cfg.Disease.SeverityWeights = [4]float64{0, 0, 0, 1}
	s := newBeach(c)
	s.Vitals[content.Sante] = 90
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0, n: 1}, Input{Action: champignons}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Disease == nil || s.Disease.ID != "tuberculose" { // grippe, tuberculose: index 1
		t.Fatalf("disease %+v", s.Disease)
	}
	for _, id := range []string{"diarrhee", "rhume"} {
		cfg.Disease.NotRandom = append(cfg.Disease.NotRandom, id)
	}
	cfg.Disease.SeverityWeights = [4]float64{1, 0, 0, 0}
	s = newBeach(c)
	if _, err := Do(&s, c, cfg, fixedRNG{f: 0}, Input{Action: champignons}, noon); err != nil {
		t.Fatal(err)
	}
	if s.Disease != nil {
		t.Errorf("drew an excluded disease: %+v", s.Disease)
	}
}

func TestThirtyDaysAbsenceNoDrift(t *testing.T) {
	c := diseaseMini(t)
	cfg := config.Default()
	a := newBeach(c)
	CatchDisease(&a, c, cfg, "diarrhee", noon)
	b := clone(a)
	end := noon.Add(30 * 24 * time.Hour)
	Advance(&a, c, cfg, end)
	for at := noon.Add(17 * time.Minute); at.Before(end); at = at.Add(37 * time.Minute) {
		Advance(&b, c, cfg, at)
		if at.Before(noon.Add(20*time.Hour)) != (b.Disease != nil) {
			t.Fatalf("at +%v disease %+v", at.Sub(noon), b.Disease)
		}
	}
	Advance(&b, c, cfg, end)
	if a.Disease != nil || b.Disease != nil {
		t.Errorf("disease still active: %+v %+v", a.Disease, b.Disease)
	}
	for _, v := range allVitals {
		if a.Vitals[v] != b.Vitals[v] {
			t.Errorf("%s: one shot %d, stepwise %d", v, a.Vitals[v], b.Vitals[v])
		}
	}
	if a.InComa != b.InComa {
		t.Errorf("coma %v %v", a.InComa, b.InComa)
	}
}

func TestDiseaseExpiryTickExact(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c)
	CatchDisease(&s, c, cfg, "diarrhee", noon) // until 08:10 the next day
	Advance(&s, c, cfg, noon.Add(20*time.Hour-time.Second))
	if s.Disease == nil || s.Vitals[content.Soif] != 0 { // 20 ticks x -5
		t.Fatalf("disease %+v soif %d", s.Disease, s.Vitals[content.Soif])
	}
	Advance(&s, c, cfg, noon.Add(20*time.Hour))
	if s.Disease != nil {
		t.Fatal("not expired at Until")
	}
}

func TestDiseaseTimeMultiplier(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	cfg.TimeMultiplier = 2
	s := newBeach(c)
	CatchDisease(&s, c, cfg, "fievre", noon)
	if got := s.Disease.Until.Sub(noon); got != 450*time.Minute {
		t.Errorf("duration %v, want 7h30", got)
	}
	Advance(&s, c, cfg, noon.Add(10*time.Hour))
	if s.Vitals[content.Sante] != 86 || s.Disease != nil { // 7 ticks x -2
		t.Errorf("sante %d disease %+v", s.Vitals[content.Sante], s.Disease)
	}
}

func TestDiseaseCanCauseComaAndComaDoesNotCure(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c)
	s.Vitals[content.Sante] = 9
	CatchDisease(&s, c, cfg, "tuberculose", noon)
	Advance(&s, c, cfg, noon.Add(2*time.Hour))
	if !s.InComa || s.Vitals[content.Sante] != 0 {
		t.Fatalf("coma %v sante %d", s.InComa, s.Vitals[content.Sante])
	}
	if s.Disease == nil || s.Disease.ID != "tuberculose" {
		t.Fatalf("coma cured the disease: %+v", s.Disease)
	}
	if _, err := Do(&s, c, cfg, zeroRNG{}, Input{Action: ActionComaExit}, noon.Add(8*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if s.Disease == nil {
		t.Error("waking cured the disease")
	}
}

func TestRemedies(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c)
	CatchDisease(&s, c, cfg, "fievre", noon)
	s.Inventory["anti_fievre_leger"] = 2
	s.Inventory["tube_d_aspirine"] = 1
	s.Inventory["aspirine"] = 1 // cures "migraine" only
	res, err := Use(&s, c, cfg, "anti_fievre_leger", 1, noon)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Disease.Until.Equal(noon.Add(5*time.Hour)) || !slicesContain(res.Messages, "Votre maladie (Fièvre) dure 10 h de moins.") {
		t.Errorf("until +%v messages %v", s.Disease.Until.Sub(noon), res.Messages)
	}
	res, err = Use(&s, c, cfg, "aspirine", 1, noon)
	if err != nil || s.Disease == nil || !slicesContain(res.Messages, "Ce remède ne soigne pas votre maladie.") {
		t.Errorf("wrong remedy: %v %+v %v", err, s.Disease, res.Messages)
	}
	res, err = Use(&s, c, cfg, "anti_fievre_leger", 1, noon) // 10 h > 5 h left
	if err != nil || s.Disease != nil || !slicesContain(res.Messages, "Vous êtes guéri : Fièvre.") {
		t.Errorf("reduce past end: %v %+v %v", err, s.Disease, res.Messages)
	}
	CatchDisease(&s, c, cfg, "fievre", noon)
	res, err = Use(&s, c, cfg, "tube_d_aspirine", 1, noon)
	if err != nil || s.Disease != nil || !slicesContain(res.Messages, "Vous êtes guéri : Fièvre.") {
		t.Errorf("full cure: %v %+v %v", err, s.Disease, res.Messages)
	}
}

func TestDiseaseCloneAndJSON(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c)
	b, _ := json.Marshal(s)
	if strings.Contains(string(b), "Disease") {
		t.Errorf("healthy state serializes Disease: %s", b)
	}
	CatchDisease(&s, c, cfg, "diarrhee", noon)
	Advance(&s, c, cfg, noon.Add(time.Hour))
	w := clone(s)
	w.Disease.Frac[content.Sante] = -0.9
	w.Disease.Until = noon
	if s.Disease.Frac[content.Sante] != -0.5 || s.Disease.Until.Equal(noon) {
		t.Errorf("clone shares the disease: %+v", s.Disease)
	}
	b, _ = json.Marshal(s)
	var back State
	if err := json.Unmarshal(b, &back); err != nil || back.Disease == nil || back.Disease.Frac[content.Sante] != -0.5 {
		t.Errorf("round trip: %v %+v", err, back.Disease)
	}
}

func TestRepairDropsUnknownDisease(t *testing.T) {
	c := diseaseMini(t)
	s := newBeach(c)
	s.Disease = &ActiveDisease{ID: "peste", Until: noon.Add(time.Hour)}
	Repair(&s, c)
	if s.Disease != nil {
		t.Errorf("unknown disease kept: %+v", s.Disease)
	}
}

// A full cure needs one unit: the others stay; a reducing remedy keeps using n units.
func TestFullCureConsumesOneUnit(t *testing.T) {
	c := diseaseMini(t)
	cfg := calmCfg()
	s := newBeach(c)
	CatchDisease(&s, c, cfg, "fievre", noon)
	s.Inventory["tube_d_aspirine"] = 3
	res, err := Use(&s, c, cfg, "tube_d_aspirine", 3, noon)
	if err != nil || s.Disease != nil {
		t.Fatalf("full cure: %v %+v", err, s.Disease)
	}
	if s.Inventory["tube_d_aspirine"] != 2 || !slicesContain(res.Messages, "Vous utilisez 1 x Tube d'aspirine.") {
		t.Errorf("inventory %d, messages %v", s.Inventory["tube_d_aspirine"], res.Messages)
	}
	CatchDisease(&s, c, cfg, "fievre", noon)
	s.Inventory["anti_fievre_leger"] = 2
	if _, err := Use(&s, c, cfg, "anti_fievre_leger", 2, noon); err != nil {
		t.Fatal(err)
	}
	if s.Inventory["anti_fievre_leger"] != 0 {
		t.Errorf("reducing remedy: %d left, want 0", s.Inventory["anti_fievre_leger"])
	}
}
