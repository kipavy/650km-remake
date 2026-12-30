package config

// WeatherConfig is the weather of the archipelago (weather: section of config.yaml).
type WeatherConfig struct {
	// DiseaseFactor multiplies the risk to fall ill of a bad weather at the daily update; 0 leaves the weather without effect, as in
	// the V2 of the game (forum:46409).
	DiseaseFactor float64
}

func DefaultWeather() WeatherConfig { return WeatherConfig{DiseaseFactor: 1} }

type rawWeather struct {
	DiseaseFactor *float64 `yaml:"disease_factor"`
}

func applyWeather(dst *WeatherConfig, r rawWeather, bad func(format string, args ...any)) {
	if r.DiseaseFactor == nil {
		return
	}
	if *r.DiseaseFactor < 0 || *r.DiseaseFactor > 5 {
		bad("weather.disease_factor must be between 0 and 5")
		return
	}
	dst.DiseaseFactor = *r.DiseaseFactor
}
