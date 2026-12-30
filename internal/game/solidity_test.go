package game

import "testing"

// forum:42408: each aptitude counts for its own constructions, at the time they are built only.
func TestCampSolidity(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	s := campState(t, c, map[string]int{"bois": 5000, "feuille": 5000, "pierre": 5000, "tissu": 5000})
	s.Aptitudes["bivouac"], s.Aptitudes["construction"] = 10, 20
	base := c.Items["abri_de_fortune"].Durability
	if _, err := Build(&s, c, cfg, "abri_de_fortune", noon); err != nil {
		t.Fatal(err)
	}
	if n := CampSolidity(&s, c, "abri_de_fortune"); base == 0 || n != base*110/100 {
		t.Errorf("abri de fortune: %d, want %d + 10 %%", n, base)
	}
	s.Aptitudes["bivouac"] = 30
	if n := CampSolidity(&s, c, "abri_de_fortune"); n != base*110/100 {
		t.Errorf("changed after the construction: %d", n)
	}
	next := c.Items["abri_de_fortune"].EvolvesTo
	if _, err := Evolve(&s, c, cfg, "abri_de_fortune", noon); err != nil {
		t.Fatal(err)
	}
	if n, b := CampSolidity(&s, c, next), c.Items[next].Durability; n != b*120/100 || len(s.CampSolidity) != 1 {
		t.Errorf("%s: %d, want %d + 20 %%", next, n, b)
	}
	s.Aptitudes["architecture"], s.Aptitudes["logistique"] = 5, 5
	if n, b := newSolidity(&s, c, "abri_en_tole_renforce"), c.Items["abri_en_tole_renforce"].Durability; n != b*110/100 {
		t.Errorf("abri en tôle renforcé: %d, want %d + 10 %%", n, b)
	}
}
