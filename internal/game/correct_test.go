package game

import (
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func ptr[T any](v T) *T { return &v }

func TestCorrectionApplyBounds(t *testing.T) {
	c := richMini(t)
	cfg := config.Default()
	s := newBeach(c)
	before := clone(s)
	for name, corr := range map[string]Correction{
		"sante 150":    {Sante: ptr(150)},
		"faim -1":      {Faim: ptr(-1)},
		"unknown item": {Item: ptr("licorne"), Qty: ptr(1)},
		"qty -1":       {Item: ptr("bois"), Qty: ptr(-1)},
		"qty 10000":    {Item: ptr("bois"), Qty: ptr(10000)},
		"item no qty":  {Item: ptr("bois")},
		"empty":        {},
		"not in coma":  {WakeComa: true},
		"no disease":   {Cure: ptr("diarrhee")},
		"mixed":        {Energie: ptr(0), Sante: ptr(101)}, // one bad field refuses the whole correction
	} {
		if _, err := Apply(&s, c, cfg, corr); err == nil {
			t.Errorf("%s: accepted", name)
		} else {
			refused(t, err)
		}
		if !reflect.DeepEqual(s, before) {
			t.Fatalf("%s: state changed by a refusal", name)
		}
	}
	diff, err := Apply(&s, c, cfg, Correction{Energie: ptr(0)})
	if err != nil || s.Vitals[content.Energie] != 0 {
		t.Fatalf("energie 0: %v, %d", err, s.Vitals[content.Energie])
	}
	if !reflect.DeepEqual(diff, map[string][2]any{"energie": {100, 0}}) {
		t.Errorf("diff %v", diff)
	}
	diff, err = Apply(&s, c, cfg, Correction{Item: ptr("bois"), Qty: ptr(7)})
	if err != nil || s.Inventory["bois"] != 7 || diff["objet bois"] != [2]any{0, 7} {
		t.Errorf("bois 7: %v, %v, %v", err, s.Inventory, diff)
	}
	if _, err = Apply(&s, c, cfg, Correction{Item: ptr("bois"), Qty: ptr(0)}); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Inventory["bois"]; ok {
		t.Error("quantity 0 kept the item")
	}
}

func TestCorrectionMoveRequiresCell(t *testing.T) {
	c := richMini(t)
	cfg := config.Default()
	s := newBeach(c)
	camp := s.Pos
	s.Camp = &camp
	for _, corr := range []Correction{
		{Island: ptr("disparue"), Cell: ptr("B3")},
		{Island: ptr("test"), Cell: ptr("J3")},
		{Island: ptr("test"), Cell: ptr("B0")},
		{Island: ptr("test")},
		{Cell: ptr("B3")},
	} {
		if _, err := Apply(&s, c, cfg, corr); err == nil {
			t.Errorf("%+v accepted", corr)
		}
	}
	diff, err := Apply(&s, c, cfg, Correction{Island: ptr("test"), Cell: ptr("C-4")})
	if err != nil {
		t.Fatal(err)
	}
	if s.Pos != (Pos{Island: "test", Row: 2, Col: 3}) || s.Camp == nil || *s.Camp != camp {
		t.Errorf("pos %+v camp %+v", s.Pos, s.Camp)
	}
	if _, ok := diff["position"]; !ok {
		t.Errorf("diff %v", diff)
	}
}

func TestCorrectionComaAndCure(t *testing.T) {
	c := richMini(t)
	cfg := config.Default()
	s := newBeach(c)
	enterComa(&s, cfg, noon)
	s.Disease = &ActiveDisease{ID: "diarrhee", Until: noon.Add(time.Hour)}
	if _, err := Apply(&s, c, cfg, Correction{WakeComa: true, Cure: ptr("rhume")}); err == nil {
		t.Fatal("cure of another disease accepted")
	}
	if !s.InComa {
		t.Fatal("refusal woke the player")
	}
	diff, err := Apply(&s, c, cfg, Correction{WakeComa: true, Cure: ptr("diarrhee"), Faim: ptr(80)})
	if err != nil {
		t.Fatal(err)
	}
	if s.InComa || s.Disease != nil || s.Vitals[content.Sante] != cfg.ComaWakeVitals || s.Vitals[content.Energie] != 100 || s.Vitals[content.Faim] != 80 {
		t.Errorf("state %+v", s)
	}
	if diff["coma"] != [2]any{true, false} || diff["maladie"] != [2]any{"diarrhee", ""} {
		t.Errorf("diff %v", diff)
	}
}
