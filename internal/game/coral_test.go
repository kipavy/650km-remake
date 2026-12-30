package game

import "testing"

// Actions.wiki: « Plonger admirer les coraux » finds artefacts on the barrière de corail.
func TestCoralDive(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	reef, ok := findTerrain(c, "barriere_de_corail")
	if !ok {
		t.Fatal("no reef")
	}
	found := 0
	for seed := range int64(400) {
		s := campAt(t, c, nil, noon)
		s.Pos = reef
		res, err := Do(&s, c, cfg, NewRNG(seed), Input{Action: "plonger_admirer_les_coraux"}, noon)
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Found) > 0 {
			found++
		}
	}
	if found == 0 || found > 200 {
		t.Errorf("%d finds in 400 dives", found)
	}
}
