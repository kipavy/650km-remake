package content

import (
	"fmt"
	"sort"
	"strings"
)

// CellTerrain returns the terrain id of a cell, honouring the island's per-cell overrides.
func (c *Content) CellTerrain(island string, row, col int) (string, bool) {
	is, ok := c.Islands[island]
	if !ok || row < 0 || row > 8 || col < 0 || col > 8 {
		return "", false
	}
	if sp, ok := is.Special[CellLabel(row, col)]; ok {
		return sp, true
	}
	return is.Grid[row][col], true
}

// CellView returns the terrain of a cell as the player sees it: the terrain of CellTerrain with the island's cell
// name and the water of its Water cells.
func (c *Content) CellView(island string, row, col int) (Terrain, bool) {
	id, ok := c.CellTerrain(island, row, col)
	if !ok {
		return Terrain{}, false
	}
	t, ok := c.Terrains[id]
	if !ok {
		return Terrain{}, false
	}
	is := c.Islands[island]
	label := CellLabel(row, col)
	if n, ok := is.Names[label]; ok && n.Name != "" {
		t.Name = n.Name
	}
	for _, w := range is.Water {
		if w == label {
			t.Marine = true
		}
	}
	return t, true
}

// UnderView returns the terrain under the place of a cell (Island.Under), as CellView would show it, and whether the
// cell has one.
func (c *Content) UnderView(island string, row, col int) (Terrain, bool) {
	is, ok := c.Islands[island]
	if !ok {
		return Terrain{}, false
	}
	u, ok := is.Under[CellLabel(row, col)]
	if !ok {
		return Terrain{}, false
	}
	t, ok := c.Terrains[u.Terrain]
	return t, ok
}

// StartPos is where new players appear: the first camp-allowed plage cell, in reading
// order, of the start islands taken by id (guess). Validate requires it to exist.
func (c *Content) StartPos() (island string, row, col int, err error) {
	ids := make([]string, 0, len(c.Islands))
	for id, is := range c.Islands {
		if is.Start {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		for row := 0; row < 9; row++ {
			for col := 0; col < 9; col++ {
				tid, _ := c.CellTerrain(id, row, col)
				if t, ok := c.Terrains[tid]; ok && t.ID == "plage" && t.CampAllowed {
					return id, row, col, nil
				}
			}
		}
	}
	return "", 0, 0, fmt.Errorf("no camp-allowed plage cell on start island(s) %s", strings.Join(ids, ", "))
}
