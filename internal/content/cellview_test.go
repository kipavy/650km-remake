package content

import "testing"

func TestCellViewNamesAndWater(t *testing.T) {
	c := &Content{
		Terrains: map[string]Terrain{
			"ruine": {ID: "ruine", Name: "Ruine"},
			"plage": {ID: "plage", Name: "Plage"},
		},
		Islands: map[string]Island{"x": {
			ID:      "x",
			Special: map[string]string{"A2": "ruine"},
			Names:   map[string]CellName{"A2": {Name: "Marae huna", Source: "retro"}},
			Water:   []string{"A3"},
		}},
	}
	is := c.Islands["x"]
	for r := range is.Grid {
		for col := range is.Grid[r] {
			is.Grid[r][col] = "plage"
		}
	}
	c.Islands["x"] = is
	if tr, ok := c.CellView("x", 0, 1); !ok || tr.ID != "ruine" || tr.Name != "Marae huna" || tr.Marine {
		t.Errorf("A2 %+v", tr)
	}
	if tr, _ := c.CellView("x", 0, 2); tr.Name != "Plage" || !tr.Marine {
		t.Errorf("A3 %+v", tr)
	}
	if tr, _ := c.CellView("x", 0, 0); tr.Name != "Plage" || tr.Marine {
		t.Errorf("A1 %+v", tr)
	}
	if c.Terrains["ruine"].Name != "Ruine" || c.Terrains["plage"].Marine {
		t.Error("CellView changed the shared terrain")
	}
}
