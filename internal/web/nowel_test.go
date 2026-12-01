package web

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"km650/internal/game"
)

// The flight to Nowel goes through the AJAX route by its retro id, and jouer.html draws the island.
func TestNowelAjaxFlight(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	e.clock = time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	c := e.player(t)
	srv := e.h.(*server)
	var crique game.Pos
	for r := 0; r < 9; r++ {
		for col := 0; col < 9; col++ {
			if id, _ := srv.content.CellTerrain("shaolan", r, col); id == game.CriqueTerrain {
				crique = game.Pos{Island: "shaolan", Row: r, Col: col}
			}
		}
	}
	e.setState(t, func(s *game.State) { s.Pos = crique })
	flight := srv.content.Nowel.Flight
	if body := e.get(t, c, "/jeu/jouer.html"); !strings.Contains(body, `id="`+strconv.Itoa(flight.RetroID)+`"`) {
		t.Fatal("flight not offered on the crique")
	}
	if r := e.ajaxID(t, c, strconv.Itoa(flight.RetroID)); r.Err() {
		t.Fatalf("flight: %s", r.Raw)
	}
	if s := e.state(t); s.Pos.Island != "nowel" {
		t.Fatalf("pos %+v", s.Pos)
	}
	body := e.get(t, c, "/jeu/jouer.html")
	for _, want := range []string{"Nowel-I9", "Repère des dauphins", `id="` + strconv.Itoa(srv.content.Nowel.Return.RetroID) + `"`} {
		if !strings.Contains(body, want) {
			t.Errorf("jouer.html on Nowel lacks %q", want)
		}
	}
	if strings.Contains(body, `id="1990"`) {
		t.Error("dolphin offered on Nowel")
	}
}
