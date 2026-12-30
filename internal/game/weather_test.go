package game

import (
	"testing"
	"time"
)

func TestWeatherOfTheDay(t *testing.T) {
	cfg := quietCfg()
	seen := map[string]int{}
	const days = 2000
	for d := range days {
		at := paris(2026, 1, 1, 12, 0).AddDate(0, 0, d)
		w := WeatherAt(cfg, at)
		if WeatherAt(cfg, at.Add(5*time.Hour)).ID != w.ID {
			t.Fatal("two weathers in a day")
		}
		seen[w.ID]++
	}
	total := 0.0
	for _, w := range weathers {
		total += w.share
		if got := float64(seen[w.ID]) / days; got < w.share-0.04 || got > w.share+0.04 {
			t.Errorf("%s: %.3f of the days, want %.2f", w.ID, got, w.share)
		}
	}
	if total < 0.999 || total > 1.001 {
		t.Errorf("shares add up to %f", total)
	}
}

func TestWeatherDisease(t *testing.T) {
	c, cfg := loadReal(t), quietCfg()
	cfg.World.Weather.DiseaseFactor = 5
	bad := noon
	for WeatherAt(cfg, bad).ID != "tornade" {
		bad = bad.AddDate(0, 0, 1)
	}
	for _, w := range weathers {
		if w.disease != "" && c.Diseases[w.disease].ID == "" {
			t.Errorf("%s: unknown disease %q", w.ID, w.disease)
		}
	}
	s := campAt(t, c, nil, bad)
	s.Level = 10
	camp := weatherRisk(&s, c, cfg, WeatherAt(cfg, bad), bad)
	s.Pos, _ = findTerrain(c, "foret_dense")
	if out := weatherRisk(&s, c, cfg, WeatherAt(cfg, bad), bad); out <= camp || camp <= 0 {
		t.Errorf("risk %.2f outside, %.2f in the camp", out, camp)
	}

	ill := func(factor float64, level int, day string) bool {
		x := clone(s)
		cfg := cfg
		cfg.World.Weather.DiseaseFactor, x.Level, x.WeatherDay = factor, level, day
		advanceWeather(&x, c, cfg, bad)
		if x.WeatherDay != gameDay(cfg, bad) {
			t.Error("weather not applied")
		}
		return x.Disease != nil
	}
	if !ill(5, 10, "2026-01-01") {
		t.Error("a certain risk makes nobody ill")
	}
	if ill(0, 10, "2026-01-01") || ill(5, 2, "2026-01-01") || ill(5, 10, "") || ill(5, 10, gameDay(cfg, bad)) {
		t.Error("ill with a factor of 0, at level 2, on the first day or twice a day")
	}
}
