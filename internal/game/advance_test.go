package game

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

func loadMini(t *testing.T) *content.Content {
	t.Helper()
	c, err := content.Load("../content/testdata/mini")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func utc(y int, mo time.Month, d, h, mi int) time.Time {
	return time.Date(y, mo, d, h, mi, 0, 0, time.UTC)
}

func paris(y int, mo time.Month, d, h, mi int) time.Time {
	return time.Date(y, mo, d, h, mi, 0, 0, config.Default().Location)
}

var start = Pos{Island: "ile", Row: 4, Col: 4}

func TestNewState(t *testing.T) {
	c := loadMini(t)
	s := NewState(c, config.Default(), start, utc(2026, 11, 21, 10, 10))
	for _, v := range []content.Vital{content.Faim, content.Soif, content.Hygiene, content.Sante, content.Energie} {
		if s.Vitals[v] != 100 {
			t.Errorf("%s = %d, want 100", v, s.Vitals[v])
		}
	}
	if s.Level != 1 || len(s.Inventory) != 0 || s.Pos != start {
		t.Errorf("bad initial state %+v", s)
	}
}

func TestAdvanceHourlyDecay(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, config.Default(), start, utc(2026, 11, 21, 10, 10))
	Advance(&s, c, cfg, utc(2026, 11, 21, 13, 5))
	if s.Vitals[content.Faim] != 97 || s.Vitals[content.Soif] != 97 || s.Vitals[content.Hygiene] != 94 {
		t.Errorf("vitals = %v, want faim 97 soif 97 hygiene 94", s.Vitals)
	}
	if s.Vitals[content.Sante] != 100 {
		t.Errorf("sante = %d", s.Vitals[content.Sante])
	}
}

// V2-style continuous regeneration (energy.mode: continuous): 30 points every 30 minutes here.
func TestAdvanceEnergyHalfHours(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	cfg.EnergyMode, cfg.EnergyRegenEvery = config.EnergyContinuous, 30*time.Minute
	s := NewState(c, config.Default(), start, utc(2026, 11, 21, 10, 10))
	s.Vitals[content.Energie] = 10
	Advance(&s, c, cfg, utc(2026, 11, 21, 11, 40))
	if got := s.Vitals[content.Energie]; got != 100 {
		t.Errorf("energie = %d, want 100", got)
	}

	s = NewState(c, config.Default(), start, utc(2026, 11, 21, 10, 10))
	s.Vitals[content.Energie] = 10
	Advance(&s, c, cfg, utc(2026, 11, 21, 10, 35))
	if got := s.Vitals[content.Energie]; got != 40 {
		t.Errorf("energie = %d, want 40", got)
	}
}

func TestAdvanceHealthLossAtZero(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, config.Default(), start, utc(2026, 11, 21, 10, 10))
	s.Vitals[content.Soif] = 0
	s.Vitals[content.Faim] = 0
	s.Vitals[content.Hygiene] = 0
	s.Vitals[content.Sante] = 50
	Advance(&s, c, cfg, utc(2026, 11, 21, 14, 5))
	if got := s.Vitals[content.Sante]; got != 36 {
		t.Errorf("sante = %d, want 36", got)
	}
	if s.InComa {
		t.Error("unexpected coma")
	}

	// Hygiene loss only on even UTC hours.
	for _, tc := range []struct {
		from, to time.Time
		want     int
	}{
		{utc(2026, 11, 21, 11, 10), utc(2026, 11, 21, 12, 5), 49},
		{utc(2026, 11, 21, 12, 10), utc(2026, 11, 21, 13, 5), 50},
	} {
		s := NewState(c, config.Default(), start, tc.from)
		s.Vitals[content.Hygiene] = 0
		s.Vitals[content.Sante] = 50
		Advance(&s, c, cfg, tc.to)
		if got := s.Vitals[content.Sante]; got != tc.want {
			t.Errorf("%v→%v: sante = %d, want %d", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestAdvanceComaOnce(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, config.Default(), start, utc(2026, 11, 21, 10, 10))
	s.Vitals[content.Sante] = 3
	s.Vitals[content.Soif] = 0
	Advance(&s, c, cfg, utc(2026, 11, 21, 15, 5))
	if !s.InComa {
		t.Fatal("expected coma")
	}
	if want := utc(2026, 11, 21, 12, 0).Add(time.Hour); !s.ComaUntil.Equal(want) {
		t.Errorf("ComaUntil = %v, want %v", s.ComaUntil, want)
	}
	if got := s.Vitals[content.Sante]; got != 0 {
		t.Errorf("sante = %d, want 0", got)
	}
}

func TestAdvanceSpoilageDaily(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, config.Default(), start, paris(2026, 11, 21, 23, 0))
	s.Inventory["fruits_et_legumes"] = 12
	s.Inventory["bois"] = 7
	Advance(&s, c, cfg, paris(2026, 11, 23, 1, 0))
	if got := s.Inventory["fruits_et_legumes"]; got != 2 {
		t.Errorf("fruits = %d, want 2", got)
	}
	if got := s.Inventory["bois"]; got != 7 {
		t.Errorf("bois = %d, want 7 (not consumable)", got)
	}

	s = NewState(c, config.Default(), start, paris(2026, 11, 21, 12, 0))
	s.Inventory["fruits_et_legumes"] = 3
	Advance(&s, c, cfg, paris(2026, 11, 22, 12, 0))
	if got := s.Inventory["fruits_et_legumes"]; got != 0 {
		t.Errorf("fruits = %d, want 0", got)
	}
}

func TestAdvanceLongAbsence(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	from := utc(2026, 11, 1, 10, 10)
	s := NewState(c, config.Default(), start, from)
	s.Inventory["fruits_et_legumes"] = 50
	begin := time.Now()
	Advance(&s, c, cfg, from.Add(30*24*time.Hour))
	if d := time.Since(begin); d >= 50*time.Millisecond {
		t.Errorf("Advance took %v", d)
	}
	for v, n := range s.Vitals {
		if n < 0 || n > 100 {
			t.Errorf("%s = %d out of bounds", v, n)
		}
	}
	if !s.InComa || s.Vitals[content.Sante] != 0 {
		t.Errorf("expected coma with sante 0, got InComa=%v sante=%d", s.InComa, s.Vitals[content.Sante])
	}
	comas := 0
	for _, l := range s.Log {
		if l == comaLog {
			comas++
		}
	}
	if comas != 1 {
		t.Errorf("comas = %d, want 1", comas)
	}
	if s.Inventory["fruits_et_legumes"] != 0 {
		t.Errorf("fruits = %d", s.Inventory["fruits_et_legumes"])
	}
}

func TestAdvanceDST(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	cases := []struct {
		name     string
		from, to time.Time
		ticks    int
	}{
		{"hiver", paris(2026, 10, 24, 22, 0), paris(2026, 10, 26, 2, 0), 29},
		{"ete", paris(2026, 3, 28, 22, 0), paris(2026, 3, 30, 2, 0), 27},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := hourTicks(tc.from.Truncate(time.Hour), tc.to); got != tc.ticks {
				t.Errorf("hourTicks = %d, want %d", got, tc.ticks)
			}
			s := NewState(c, config.Default(), start, tc.from)
			s.Inventory["fruits_et_legumes"] = 100
			Advance(&s, c, cfg, tc.to)
			if got := s.Vitals[content.Soif]; got != 100-tc.ticks {
				t.Errorf("soif = %d, want %d", got, 100-tc.ticks)
			}
			if got := s.Inventory["fruits_et_legumes"]; got != 100-2*5 {
				t.Errorf("fruits = %d, want 90 (2 spoilages)", got)
			}
		})
	}
}

func TestAdvanceMultiplier(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	cfg.TimeMultiplier = 2
	s := NewState(c, config.Default(), start, utc(2026, 11, 21, 10, 10))
	Advance(&s, c, cfg, utc(2026, 11, 21, 11, 5))
	if got := s.Vitals[content.Faim]; got != 98 {
		t.Errorf("faim = %d, want 98", got)
	}

	s = NewState(c, config.Default(), start, utc(2026, 11, 21, 10, 10))
	s.Vitals[content.Sante] = 1
	s.Vitals[content.Soif] = 0
	Advance(&s, c, cfg, utc(2026, 11, 21, 11, 5))
	if want := utc(2026, 11, 21, 11, 30); !s.InComa || !s.ComaUntil.Equal(want) {
		t.Errorf("coma = %v until %v, want until %v", s.InComa, s.ComaUntil, want)
	}
}

func TestAdvanceIdempotent(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, config.Default(), start, paris(2026, 11, 21, 22, 10))
	s.Vitals[content.Energie] = 10
	s.Inventory["fruits_et_legumes"] = 20
	now := paris(2026, 11, 23, 3, 40)
	Advance(&s, c, cfg, now)
	b1, _ := json.Marshal(s)
	Advance(&s, c, cfg, now)
	b2, _ := json.Marshal(s)
	if string(b1) != string(b2) {
		t.Errorf("second Advance changed state:\n%s\n%s", b1, b2)
	}
}

func TestAdvanceClockBackwards(t *testing.T) {
	c := loadMini(t)
	cfg := config.Default()
	s := NewState(c, config.Default(), start, utc(2026, 11, 21, 10, 10))
	before, _ := json.Marshal(s)
	Advance(&s, c, cfg, utc(2026, 11, 20, 10, 10))
	after, _ := json.Marshal(s)
	if string(before) != string(after) {
		t.Errorf("Advance into the past changed state")
	}
}

func TestStateJSONRoundTrip(t *testing.T) {
	c := loadMini(t)
	s := NewState(c, config.Default(), start, paris(2026, 11, 21, 10, 10))
	s.Camp = &Pos{Island: "ile", Row: 1, Col: 2}
	s.Inventory["bois"] = 3
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var got State
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(normalize(s), normalize(got)) {
		t.Errorf("round trip mismatch:\n%+v\n%+v", s, got)
	}
}

func normalize(s State) State {
	s.LastHour = s.LastHour.UTC()
	s.LastEnergy = s.LastEnergy.UTC()
	s.ComaUntil = s.ComaUntil.UTC()
	return s
}

func TestRNGDeterministic(t *testing.T) {
	a, b := NewRNG(42), NewRNG(42)
	for i := 0; i < 10; i++ {
		if a.Intn(100) != b.Intn(100) || a.Float64() != b.Float64() {
			t.Fatal("same seed gave different sequences")
		}
	}
}
