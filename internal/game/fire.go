package game

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// The camp fire (Campement.wiki, « Allumer un feu de camp »; forum:41550): 30 bois light it, 10 more feed it, the
// protège feu is needed and its level makes it last longer. The forum players read 9 to 20 hours, « plus de 48h » at
// the maximum of Maîtrise du feu, and 250 hours after feeding it many times (forum:32533): the durations below are
// guesses that fit those readings.
const (
	fireBaseHours     = 10 // per level of the protège feu
	fireHoursPerPoint = 1  // per point of Maîtrise du feu, Maîtrise de la nature and Symbiose
	fireResistance    = 2  // wiki: « Résistance aux maladies : +2 % »; shown only, the V2 has no night disease
	secretFishery     = "secret_du_pecheur"
	fishFarm          = "pecher_des_poissons_d_elevage"
)

// FireLit reports whether the camp fire burns at now.
func FireLit(s *State, now time.Time) bool { return s.Camp != nil && now.Before(s.FireUntil) }

// FireHours is the time left to the camp fire, in hours rounded up, 0 when it is out.
func FireHours(s *State, cfg config.Config, now time.Time) int {
	if !FireLit(s, now) {
		return 0
	}
	return int(math.Ceil(s.FireUntil.Sub(now).Hours() * timeMult(cfg)))
}

// CampResistance is the « Résistance aux maladies » of campement.html: the sum of the elements owned and the lit fire.
func CampResistance(s *State, c *content.Content, now time.Time) int {
	n := 0
	for id, q := range s.Inventory {
		if it := c.Items[id]; q > 0 && it.Category == "camp" {
			n += it.Resistance
		}
	}
	if FireLit(s, now) {
		n += fireResistance
	}
	return n
}

// firepitLevel is the level of the protège feu owned, 0 without one.
func firepitLevel(s *State, c *content.Content) int {
	level := 0
	for id, it := range c.Items {
		if it.Firepit && s.Inventory[id] > 0 {
			level = max(level, it.Level, 1)
		}
	}
	return level
}

// feedFire adds hours to the fire, lit now if it was out.
func feedFire(s *State, cfg config.Config, hours float64, now time.Time) {
	from := now
	if FireLit(s, now) {
		from = s.FireUntil
	}
	s.FireUntil = from.Add(time.Duration(hours * float64(time.Hour) / timeMult(cfg)))
}

// fireShown lists the lighting while the fire is out and the feeding while it burns, with a protège feu only.
func fireShown(s *State, c *content.Content, a content.Action, now time.Time) bool {
	return firepitLevel(s, c) > 0 && FireLit(s, now) == (a.Kind == "fire_feed")
}

func doFire(s *State, c *content.Content, cfg config.Config, act content.Action, now time.Time, res *Result) error {
	if !fireShown(s, c, act, now) {
		return refuse("Cette action n'est pas possible ici.")
	}
	for _, id := range sortedIDs(act.Costs) {
		if s.Inventory[id] < act.Costs[id] {
			return refuse("Il vous manque %d %s.", act.Costs[id]-s.Inventory[id], Name(c, id))
		}
	}
	for id, n := range act.Costs {
		if s.Inventory[id] -= n; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
	}
	s.Vitals[content.Energie] -= act.Energy
	feedFire(s, cfg, float64(fireBaseHours*firepitLevel(s, c)+fireHoursPerPoint*(Aptitude(s, "maitrise_du_feu")+Aptitude(s, "maitrise_de_la_nature")+Aptitude(s, "symbiose"))), now)
	res.Messages = append(res.Messages, fmt.Sprintf("Votre feu de camp brûlera encore %d heures.", FireHours(s, cfg, now)))
	return nil
}

// campHarvest is a daily gift of a camp element: the graines de guarana (two per arbuste owned, wiki) and the hunt of
// the petit dino, who may leave for good (forum:41324; the chance is a guess).
func campHarvest(s *State, c *content.Content, r RNG, act content.Action, res *Result) error {
	if s.Inventory[act.Requires] <= 0 || act.Max < act.Min {
		return refuse("Action indisponible.")
	}
	n := act.Min + r.Intn(act.Max-act.Min+1)
	if act.Fail <= 0 {
		n *= s.Inventory[act.Requires]
	}
	s.Vitals[content.Energie] -= act.Energy
	s.Inventory[act.Yields] += n
	res.Found = map[string]int{act.Yields: n}
	res.Messages = append(res.Messages, fmt.Sprintf("Vous trouvez %d x %s.", n, Name(c, act.Yields)))
	if act.Fail > 0 && r.Float64() < act.Fail {
		if s.Inventory[act.Requires]--; s.Inventory[act.Requires] <= 0 {
			delete(s.Inventory, act.Requires)
		}
		res.Messages = append(res.Messages, act.FailMessage)
	}
	return nil
}

// questTurn ends a step whose item grows (QuestStep.Turns). It reports false when the change fails: the item is lost
// and the quest starts over.
func questTurn(s *State, c *content.Content, r RNG, st content.QuestStep, res *Result) bool {
	if len(st.Turns) == 0 {
		return true
	}
	failed := st.Fail > 0 && r.Float64() < st.Fail
	for _, id := range slices.Sorted(maps.Keys(st.Turns)) {
		if s.Inventory[id]--; s.Inventory[id] <= 0 {
			delete(s.Inventory, id)
		}
		if to := st.Turns[id]; !failed && to != "" {
			s.Inventory[to]++
			res.Messages = append(res.Messages, "Vous avez maintenant : "+strings.ToLower(Name(c, to))+".")
		}
	}
	if failed {
		res.Messages = append(res.Messages, st.FailText)
	}
	return !failed
}

// repairOmelette moves the saves of before version 1.5, where the egg stayed the same item to the end of the quest.
func repairOmelette(s *State, c *content.Content) {
	const id, egg, coloured, baby, dino = "omelette", "oeuf_geant", "oeuf_geant_colore", "oeuf_de_bebe_dino", "petit_dino"
	p, ok := s.Quests[id]
	if _, known := c.Quests.ByID[id]; !ok || !known || s.Inventory[egg] <= 0 {
		return
	}
	swap := func(to string) {
		if s.Inventory[egg]--; s.Inventory[egg] <= 0 {
			delete(s.Inventory, egg)
		}
		s.Inventory[to]++
	}
	switch {
	case p.Step == "rechauffer" && p.Count >= 3:
		swap(coloured)
		p.Step, p.Count = "rechauffer_colore", p.Count-3
	case p.Step == "nourrir" && s.Inventory[baby] <= 0:
		swap(baby)
	case p.Step == "petit_dino":
		swap(dino)
		delete(s.Quests, id)
		return
	default:
		return
	}
	s.Quests[id] = p
}
