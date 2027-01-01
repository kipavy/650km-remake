package web

import (
	"fmt"
	"net/http"
	"strings"

	"km650/internal/content"
	"km650/internal/game"
)

// playerChrome is the per-player part of the game layout: terrain banner and mini-map.
type playerChrome struct {
	Banner, Terrain string
	Island          string
	Gauges          []gaugeView // top bar of the modern interface
	Cells           []miniCell  // the 81 div.element of #carte, row by row
}

// miniCell is one div.element of the mini-map. Class is "element", plus "<Île>-<Case>" once the cell is discovered
// (the sprite carte/<île>.gif of carte.css draws it). Here and Camp add the markers that follow the cell.
type miniCell struct {
	Class      string
	Here, Camp bool
}

// playerChrome builds the mini-map after [J]jouer.html:63-405 (carte.css): 81 div.element, then
// div#position-actuelle > img ici.gif right after the current cell. #image-campement after the camp cell is a guess
// (the capture has no camp).
func (s *server) playerChrome(st *game.State) *playerChrome {
	t, _ := game.PlayerTerrainAt(st, s.content, st.Pos)
	is := s.content.Islands[st.Pos.Island]
	pc := &playerChrome{Banner: imgURL(t.Banner), Terrain: t.Name, Island: is.Name, Gauges: gaugesOf(st)}
	for row := 0; row < 9 && st.Ruin == nil; row++ { // no map in the ruins (wiki: Ruines, plan 4b)
		for col := 0; col < 9; col++ {
			p := game.Pos{Island: st.Pos.Island, Row: row, Col: col}
			cell := miniCell{Class: "element", Here: p == st.Pos, Camp: st.Camp != nil && *st.Camp == p}
			if game.IsVisited(st, p) {
				cell.Class += " " + strings.ReplaceAll(is.Name, " ", "") + "-" + content.CellLabel(row, col)
			}
			pc.Cells = append(pc.Cells, cell)
		}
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
				t, _ := game.PlayerTerrainAt(&st, s.content, p)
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
