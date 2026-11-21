package web

import (
	"fmt"
	"net/http"

	"km650/internal/content"
	"km650/internal/game"
)

// playerChrome is the per-player part of the game layout: terrain banner and mini-map.
type playerChrome struct {
	Banner, Terrain string
	Island          string
	MapImage        string
	Here, Camp      *marker
}

// marker is a position on the mini-map image, in percent of its size.
type marker struct{ Left, Top string }

// mapMarker centres a marker on cell p of the island's map grid; nil without a map.
func mapMarker(is content.Island, p game.Pos) *marker {
	g := is.MapGrid
	if is.MapImage == "" || g.Width == 0 || g.Height == 0 {
		return nil
	}
	x := g.X + (float64(p.Col)+0.5)*g.Cell
	y := g.Y + (float64(p.Row)+0.5)*g.Cell
	return &marker{
		Left: fmt.Sprintf("%.2f", x*100/float64(g.Width)),
		Top:  fmt.Sprintf("%.2f", y*100/float64(g.Height)),
	}
}

func (s *server) playerChrome(st *game.State) *playerChrome {
	t, _ := game.TerrainAt(s.content, st.Pos)
	is := s.content.Islands[st.Pos.Island]
	pc := &playerChrome{
		Banner: imgURL(t.Banner), Terrain: t.Name, Island: is.Name,
		MapImage: imgURL(is.MapImage), Here: mapMarker(is, st.Pos),
	}
	if st.Camp != nil && st.Camp.Island == st.Pos.Island {
		pc.Camp = mapMarker(is, *st.Camp)
	}
	return pc
}

// ---- grande carte ----

type bigMapCell struct {
	Label, Name, Tile string
	Here, Camp        bool
}

type carteData struct {
	pageBase
	Cells      []bigMapCell
	Discovered int
}

func (s *server) carte(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := carteData{pageBase: s.base(w, r, &st)}
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			p := game.Pos{Island: st.Pos.Island, Row: row, Col: col}
			cell := bigMapCell{Label: content.CellLabel(row, col), Here: p == st.Pos, Camp: st.Camp != nil && *st.Camp == p}
			if game.IsVisited(&st, p) {
				t, _ := game.TerrainAt(s.content, p)
				cell.Name, cell.Tile = t.Name, imgURL(t.Image)
				d.Discovered++
			}
			d.Cells = append(d.Cells, cell)
		}
	}
	s.render(w, "carte", d)
}
