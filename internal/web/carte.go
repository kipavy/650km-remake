package web

import (
	"fmt"
	"net/http"
	"strings"

	"km650/internal/content"
	"km650/internal/game"
)

// miniMapSize is the side of the mini-map box (the commented-out #carte rule of style.css).
const miniMapSize = 90

// playerChrome is the per-player part of the game layout: terrain banner and mini-map.
type playerChrome struct {
	Banner, Terrain string
	Island          string
	MapImage        string
	Map             *miniMapView
	Here, Camp      *marker
}

// miniMapView scales and shifts the map image so that its 9x9 grid exactly fills the box (px).
type miniMapView struct{ W, H, X, Y string }

// marker is the centre of a cell on the mini-map, in percent of the grid.
type marker struct{ Left, Top string }

func cellMarker(p game.Pos) *marker {
	return &marker{
		Left: fmt.Sprintf("%.2f", (float64(p.Col)+0.5)*100/9),
		Top:  fmt.Sprintf("%.2f", (float64(p.Row)+0.5)*100/9),
	}
}

// miniMap crops the island image to its grid area; nil without a usable map.
func miniMap(is content.Island) *miniMapView {
	g := is.MapGrid
	if is.MapImage == "" || g.Cell <= 0 {
		return nil
	}
	k := miniMapSize / (9 * g.Cell)
	px := func(v float64) string { return fmt.Sprintf("%.1f", v) }
	return &miniMapView{W: px(float64(g.Width) * k), H: px(float64(g.Height) * k), X: px(-g.X * k), Y: px(-g.Y * k)}
}

func (s *server) playerChrome(st *game.State) *playerChrome {
	t, _ := game.TerrainAt(s.content, st.Pos)
	is := s.content.Islands[st.Pos.Island]
	pc := &playerChrome{Banner: imgURL(t.Banner), Terrain: t.Name, Island: is.Name, MapImage: imgURL(is.MapImage), Map: miniMap(is)}
	if pc.Map == nil {
		return pc
	}
	pc.Here = cellMarker(st.Pos)
	if st.Camp != nil && st.Camp.Island == st.Pos.Island {
		pc.Camp = cellMarker(*st.Camp)
	}
	return pc
}

// ---- grande carte ----

type bigMapCell struct {
	Label, Name, Tile string
	Here, Camp        bool
	Trap              *trapMarker
}

// trapMarker draws the traps of a cell with the original .objet-deposes box (icon of the first one).
type trapMarker struct{ Image, Name, Title string }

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
			cell.Trap = s.trapMarker(game.TrapsAt(&st, p), cell.Label)
			d.Cells = append(d.Cells, cell)
		}
	}
	s.render(w, "carte", d)
}

func (s *server) trapMarker(traps []game.Trap, label string) *trapMarker {
	if len(traps) == 0 {
		return nil
	}
	var parts []string
	for _, t := range traps {
		parts = append(parts, fmt.Sprintf("%s (%s) : %d relève(s)", s.name(t.Item), label, t.Uses))
	}
	return &trapMarker{Image: s.image(traps[0].Item), Name: s.name(traps[0].Item), Title: strings.Join(parts, ", ")}
}
