package game

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// ActiveDisease is the player's current disease. Frac keeps the fractional part of the
// hourly effects (diarrhée: -0.5 santé/h) until it adds up to a whole point.
type ActiveDisease struct {
	ID    string
	Until time.Time
	Frac  map[content.Vital]float64 `json:",omitempty"`
}

func cloneDisease(d *ActiveDisease) *ActiveDisease {
	if d == nil {
		return nil
	}
	out := *d
	out.Frac = cloneMap(d.Frac)
	return &out
}

// DiseaseRisk is the probability that act makes the player ill (research §4, guess):
// base x health factor x hygiene factor x (1 - médecine / divisor).
func DiseaseRisk(s *State, cfg config.Config, act content.Action) float64 {
	if act.Disease <= 0 {
		return 0
	}
	dc := cfg.Disease
	p := act.Disease
	if slices.Contains(dc.HealthSensitive, act.ID) && s.Vitals[content.Sante] >= 100 {
		p *= dc.FullHealthFactor
	}
	switch h := s.Vitals[content.Hygiene]; {
	case h < 25:
		p *= dc.HygieneLow
	case h < 50:
		p *= dc.HygieneMid
	}
	if dc.MedicineDivisor > 0 {
		// maîtrise du feu « Augmente la résistance aux maladies » too (its own factor: guess)
		p *= max(0, 1-float64(Aptitude(s, "medecine"))/dc.MedicineDivisor) * max(0, 1-float64(Aptitude(s, "maitrise_du_feu"))/dc.MedicineDivisor)
	}
	return p
}

// rollDisease draws the disease risk of act; risk is computed on the vitals before the action.
func rollDisease(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, risk float64, now time.Time, res *Result) {
	if risk <= 0 || r.Float64() >= risk {
		return
	}
	id := drawDisease(c, cfg, r)
	if id == "" {
		return
	}
	res.Messages = append(res.Messages, CatchDisease(s, c, cfg, id, now))
}

// drawDisease picks a severity by cfg weights among those that have candidates, then a
// disease of that severity uniformly. Diseases in cfg.Disease.NotRandom are never drawn.
func drawDisease(c *content.Content, cfg config.Config, r RNG) string {
	var bySev [4][]string
	for id, d := range c.Diseases {
		if d.Severity < 1 || d.Severity > 4 || slices.Contains(cfg.Disease.NotRandom, id) {
			continue
		}
		bySev[d.Severity-1] = append(bySev[d.Severity-1], id)
	}
	total := 0.0
	for i, ids := range bySev {
		if len(ids) > 0 {
			total += cfg.Disease.SeverityWeights[i]
		}
	}
	if total <= 0 {
		return ""
	}
	x := r.Float64() * total
	acc := 0.0
	for i, ids := range bySev {
		if len(ids) == 0 {
			continue
		}
		acc += cfg.Disease.SeverityWeights[i]
		if x < acc {
			sort.Strings(ids)
			return ids[r.Intn(len(ids))]
		}
	}
	return ""
}

// diseaseDuration is the real-time length of disease id for this player: the data
// duration shortened by maîtrise de l'eau, divided by the time multiplier.
func diseaseDuration(s *State, cfg config.Config, d content.Disease) time.Duration {
	hours := float64(d.DurationHours) * max(0, 1-cfg.Disease.WaterMasteryPerPoint*float64(Aptitude(s, "maitrise_de_l_eau")))
	return time.Duration(hours * float64(time.Hour) / timeMult(cfg))
}

// CatchDisease gives the player disease id at now and returns the message to show.
// Stacking (forum:46409, wiki:Maladies): the higher severity is kept, ties keep the current one;
// the kept disease lasts its remaining time plus half the other one's time, where the other
// one counts its full duration if new and its remaining time if current
// (rhume with 12 h left, then tuberculose: 48 + 6 = 54 h).
func CatchDisease(s *State, c *content.Content, cfg config.Config, id string, now time.Time) string {
	nd, ok := c.Diseases[id]
	if !ok {
		return ""
	}
	dur := diseaseDuration(s, cfg, nd)
	cur := s.Disease
	if cur == nil {
		s.Disease = &ActiveDisease{ID: id, Until: now.Add(dur)}
		return "Vous tombez malade : " + nd.Name + "."
	}
	left := max(cur.Until.Sub(now), 0)
	if od, known := c.Diseases[cur.ID]; known && od.Severity >= nd.Severity {
		cur.Until = now.Add(left + dur/2)
		return fmt.Sprintf("Votre maladie (%s) se prolonge.", od.Name)
	}
	s.Disease = &ActiveDisease{ID: id, Until: now.Add(dur + left/2)}
	return "Vous tombez malade : " + nd.Name + "."
}

// diseaseTick applies one hourly tick at t. A tick at or after Until ends the disease
// without applying its effect, so a disease caught between two ticks gets exactly
// DurationHours ticks (one fewer when caught exactly on the hour).
func diseaseTick(s *State, c *content.Content, mult float64, t time.Time) {
	d := s.Disease
	if d == nil {
		return
	}
	dis, ok := c.Diseases[d.ID]
	if !ok || !t.Before(d.Until) {
		endDisease(s, c)
		return
	}
	for _, v := range allVitals {
		per, ok := dis.PerHour[v]
		if !ok {
			continue
		}
		f := math.Round((d.Frac[v]+per*mult)*1e9) / 1e9
		whole := math.Trunc(f)
		addVital(s, v, int(whole))
		if rest := f - whole; rest != 0 {
			if d.Frac == nil {
				d.Frac = map[content.Vital]float64{}
			}
			d.Frac[v] = rest
		} else {
			delete(d.Frac, v)
		}
	}
}

// endDisease removes the disease and logs it.
func endDisease(s *State, c *content.Content) {
	if s.Disease == nil {
		return
	}
	name := s.Disease.ID
	if d, ok := c.Diseases[name]; ok {
		name = d.Name
	}
	s.Disease = nil
	appendLog(s, "Vous n'êtes plus malade : "+name+".")
}

// applyCure applies the cure effects of n units and returns the message to show.
// Cures with no ReduceDiseaseHours heal outright; otherwise each unit shortens the disease.
func applyCure(s *State, c *content.Content, cfg config.Config, u *content.ItemUse, n int, now time.Time) string {
	d := s.Disease
	if d == nil {
		return "Vous n'êtes pas malade."
	}
	if !slices.Contains(u.Cures, d.ID) {
		return "Ce remède ne soigne pas votre maladie."
	}
	name := d.ID
	if dis, ok := c.Diseases[d.ID]; ok {
		name = dis.Name
	}
	cured := "Vous êtes guéri : " + name + "."
	if u.ReduceDiseaseHours <= 0 {
		s.Disease = nil
		return cured
	}
	h := u.ReduceDiseaseHours * n
	d.Until = d.Until.Add(-time.Duration(float64(h) * float64(time.Hour) / timeMult(cfg)))
	if !now.Before(d.Until) {
		s.Disease = nil
		return cured
	}
	return fmt.Sprintf("Votre maladie (%s) dure %d h de moins.", name, h)
}

func timeMult(cfg config.Config) float64 {
	if cfg.TimeMultiplier <= 0 {
		return 1
	}
	return cfg.TimeMultiplier
}
