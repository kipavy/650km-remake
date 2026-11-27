package game

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func TestLogIsCappedAndTaken(t *testing.T) {
	s := newBeach(richMini(t))
	for i := 0; i < 25; i++ {
		appendLog(&s, fmt.Sprintf("m%d", i))
	}
	if len(s.Log) != LogCap || s.Log[0] != "m5" || s.Log[LogCap-1] != "m24" {
		t.Fatalf("log %v", s.Log)
	}
	got := TakeLog(&s)
	if len(got) != LogCap || got[0] != "m5" {
		t.Errorf("first take %v", got)
	}
	if again := TakeLog(&s); len(again) != 0 {
		t.Errorf("second take %v", again)
	}
	appendLog(&s, "neuf")
	if got := TakeLog(&s); !reflect.DeepEqual(got, []string{"neuf"}) {
		t.Errorf("take after append %v", got)
	}
}

func TestComaLogGoesThroughAppendLog(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	s.Vitals["sante"] = 1
	s.Vitals["faim"], s.Vitals["soif"] = 0, 0
	Advance(&s, c, config.Default(), noon.Add(3*time.Hour))
	if got := TakeLog(&s); len(got) != 1 || got[0] != comaLog {
		t.Errorf("log %v", got)
	}
}

func TestRepairInvalidPosition(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	s.Pos = Pos{Island: "disparue", Row: 1, Col: 1}
	camp := Pos{Island: "test", Row: 4, Col: 4}
	s.Camp = &camp
	Repair(&s, c)
	if s.Pos != camp {
		t.Errorf("pos %+v, want camp", s.Pos)
	}
	if got := TakeLog(&s); len(got) < 1 || got[0] != repairLog {
		t.Errorf("log %v", got)
	}

	s = newBeach(c)
	s.Pos = Pos{Island: "test", Row: 9, Col: 0}
	Repair(&s, c)
	if s.Pos != s.Start {
		t.Errorf("pos %+v, want start %+v", s.Pos, s.Start)
	}

	s = newBeach(c)
	s.Pos = Pos{Island: "test", Row: 9, Col: 0}
	s.Start = Pos{Island: "nulle", Row: 0, Col: 0}
	Repair(&s, c)
	if _, ok := terrainAt(c, s.Pos); !ok {
		t.Errorf("pos %+v still invalid", s.Pos)
	}
}

func TestRepairLeavesValidStateAlone(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	before := clone(s)
	Repair(&s, c)
	if !reflect.DeepEqual(s, before) {
		t.Errorf("changed: %+v", s)
	}
}

func TestRepairBackfillsHammock(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	p := s.Pos
	s.Camp = &p
	Repair(&s, c)
	if s.Inventory[NapItem] != 1 {
		t.Fatalf("hamac = %d", s.Inventory[NapItem])
	}
	Repair(&s, c)
	if s.Inventory[NapItem] != 1 {
		t.Errorf("granted twice: %d", s.Inventory[NapItem])
	}
	s = newBeach(c) // no camp: nothing
	Repair(&s, c)
	if s.Inventory[NapItem] != 0 {
		t.Error("hamac without camp")
	}
	delete(c.Items, NapItem) // content without hamac: nothing
	s = newBeach(c)
	s.Camp = &p
	Repair(&s, c)
	if s.Inventory[NapItem] != 0 {
		t.Error("hamac granted although undefined")
	}
}

func TestRepairTrimsOldLog(t *testing.T) {
	s := newBeach(richMini(t))
	for i := 0; i < 30; i++ {
		s.Log = append(s.Log, fmt.Sprint("m", i))
	}
	Repair(&s, richMini(t))
	if len(s.Log) != LogCap || s.Log[0] != "m10" {
		t.Errorf("log len %d first %q", len(s.Log), s.Log[0])
	}
}

func TestRepairClearsInvalidCamp(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	s.Camp = &Pos{Island: "disparue", Row: 1, Col: 1}
	Repair(&s, c)
	if s.Camp != nil {
		t.Errorf("camp %+v", s.Camp)
	}
	if got := TakeLog(&s); len(got) == 0 {
		t.Error("no journal line")
	}
}

func TestRepairNoLogWhenNotMoved(t *testing.T) {
	c := richMini(t)
	s := newBeach(c)
	s.Pos = Pos{Island: "x", Row: 0, Col: 0}
	s.Start = s.Pos
	empty := &content.Content{Islands: nil, Terrains: c.Terrains, Items: c.Items}
	Repair(&s, empty)
	for _, l := range s.Log {
		if l == repairLog {
			t.Error("logged although position unchanged")
		}
	}
}
