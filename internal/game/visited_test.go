package game

import (
	"encoding/json"
	"testing"
	"time"

	"km650/internal/config"
)

func TestNewStateRecordsCreationAndStartCell(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	if !s.Created.Equal(noon) {
		t.Errorf("Created %v, want %v", s.Created, noon)
	}
	if !IsVisited(&s, beach) {
		t.Errorf("start cell not visited: %v", s.Visited)
	}
	if IsVisited(&s, Pos{Island: "test", Row: 4, Col: 5}) {
		t.Error("neighbour marked visited")
	}
}

func TestMoveMarksDestinationVisited(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "e"}, noon); err != nil {
		t.Fatal(err)
	}
	if !IsVisited(&s, Pos{Island: "test", Row: 4, Col: 5}) {
		t.Errorf("destination not visited: %v", s.Visited)
	}
	if got := s.Visited["test"]; len(got) != 2 {
		t.Errorf("visited %v, want 2 cells", got)
	}
	// Moving back does not duplicate the entry.
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "o"}, noon); err != nil {
		t.Fatal(err)
	}
	if got := s.Visited["test"]; len(got) != 2 {
		t.Errorf("visited %v after moving back, want 2 cells", got)
	}
}

func TestRefusedMoveDoesNotMarkVisited(t *testing.T) {
	c := richMini(t)
	s := NewState(c, config.Default(), Pos{Island: "test", Row: 1, Col: 1}, noon)
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "se_deplacer", Dir: "no"}, noon); err == nil {
		t.Fatal("move into the lagoon without a boat accepted")
	}
	if IsVisited(&s, Pos{Island: "test", Row: 0, Col: 0}) {
		t.Error("refused destination marked visited")
	}
}

func TestInstallCampMarksCampVisited(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	s.Visited = nil
	if _, err := Do(&s, c, config.Default(), NewRNG(1), Input{Action: "installer_son_campement"}, noon); err != nil {
		t.Fatal(err)
	}
	if !IsVisited(&s, *s.Camp) {
		t.Errorf("camp cell not visited: %v", s.Visited)
	}
}

func TestOldStateGetsCurrentCellOnAdvance(t *testing.T) {
	c := richMini(t)
	old := []byte(`{"Vitals":{"faim":100},"Pos":{"Island":"test","Row":2,"Col":3},"Level":1}`)
	var s State
	if err := json.Unmarshal(old, &s); err != nil {
		t.Fatal(err)
	}
	if !s.Created.IsZero() || s.Visited != nil {
		t.Fatalf("old state decoded with Created %v, Visited %v", s.Created, s.Visited)
	}
	Advance(&s, c, config.Default(), noon.Add(time.Minute))
	if !IsVisited(&s, s.Pos) {
		t.Errorf("current cell not visited after Advance: %v", s.Visited)
	}
}

func TestStateJSONRoundTripKeepsDiscovery(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var back State
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if !back.Created.Equal(s.Created) || !IsVisited(&back, beach) {
		t.Errorf("round trip lost Created/Visited: %+v", back)
	}
}
