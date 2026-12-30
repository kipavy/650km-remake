package game

import (
	"fmt"
	"math"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// La météo (Météo.wiki; forum:18034, 46409): « La météo change chaque jour à l'heure de la MAJ », the same for the whole archipelago, and
// the same one can come twice. A mechanic of the V1: one falls ill « soit parce qu'il fait mauvais et qu'on est peu protégé lorsque le
// temps change »; better be « dans son campement à l'heure de la MAJ, avec un bon feu de camp ». The V2 only showed it. The
// frequencies, the risks and the disease of each weather are guesses (a tornado gave a bronchitis, forum:11077).

// Weather is the weather of a day.
type Weather struct {
	ID, Name, Image string
	share           float64 // of the days
	risk            float64 // to fall ill, away from the camp
	disease         string
}

const (
	weatherMinLevel   = 3   // guess: the first levels are spared
	weatherCampFactor = 0.4 // guess: what is left of the risk in one's camp, before its « Résistance aux maladies »
)

var weathers = []Weather{
	{"beau", "Beau temps", "/media/7/data/meteo/1/69980579.gif", 0.62, 0, ""},
	{"pluie", "Pluie", "/wiki-img/Meteo_Pluie.png", 0.14, 0.12, "rhume"},
	{"secheresse", "Sécheresse", "/wiki-img/Meteo_Secheresse.gif", 0.08, 0.08, "fievre"},
	{"mousson", "Mousson", "/wiki-img/Meteo_Mousson.gif", 0.07, 0.16, "fievre"},
	{"tempete", "Tempête", "/wiki-img/Meteo_Pluie.png", 0.06, 0.16, "angine"}, // no picture of its own
	{"tornade", "Tornade", "/wiki-img/Meteo_Tornarde.gif", 0.03, 0.2, "bronchite"},
}

// WeatherAt is the weather of the game day of now.
func WeatherAt(cfg config.Config, now time.Time) Weather {
	x := NewRNG(WorldSeed(cfg, "meteo:"+gameDay(cfg, now))).Float64()
	for _, w := range weathers {
		if x -= w.share; x < 0 {
			return w
		}
	}
	return weathers[0]
}

// weatherRisk is the chance to fall ill when the weather w sets in.
func weatherRisk(s *State, c *content.Content, cfg config.Config, w Weather, now time.Time) float64 {
	p := w.risk * cfg.World.Weather.DiseaseFactor
	if s.Camp != nil && *s.Camp == s.Pos {
		p *= weatherCampFactor * max(0, 1-float64(CampResistance(s, c, now))/100)
	}
	if d := cfg.Disease.MedicineDivisor; d > 0 { // « Maîtrise de l'eau et Maîtrise du feu » reinforce the resistance (Maladies.wiki)
		for _, id := range []string{"medecine", "maitrise_du_feu", "maitrise_de_l_eau"} {
			p *= max(0, 1-float64(Aptitude(s, id))/d)
		}
	}
	return math.Min(p, 1)
}

// advanceWeather applies the weather of the day, once, to a player outside: an absence of several days counts for one.
func advanceWeather(s *State, c *content.Content, cfg config.Config, now time.Time) {
	day := gameDay(cfg, now)
	if s.WeatherDay != "" && day <= s.WeatherDay { // applied, or a clock set back
		return
	}
	first := s.WeatherDay == ""
	s.WeatherDay = day
	if first || s.InComa || s.Disease != nil || s.Ruin != nil || s.Level < weatherMinLevel || onNowel(s, c) {
		return
	}
	w := WeatherAt(cfg, now)
	p := weatherRisk(s, c, cfg, w, now)
	if p <= 0 || NewRNG(WorldSeed(cfg, fmt.Sprintf("meteo:%s:%d", day, s.Seed))).Float64() >= p {
		return
	}
	if msg := CatchDisease(s, c, cfg, w.disease, now); msg != "" {
		appendLog(s, w.Name+" sur l'archipel. "+msg)
	}
}
