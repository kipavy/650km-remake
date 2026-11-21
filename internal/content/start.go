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
