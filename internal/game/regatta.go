package game

import (
	"fmt"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// Le trophée 650km (wiki page of that name, forum:30237): a raft race from 15 July 2009, noon, to 29 July, noon. Every year from
// 15 to 29 July here. The prizes went to the first 2000 players; here they go by distance (guess), with a lot more for the first three
// (contest.go). The
// recipes, the distances and the prices are guesses: the winner sailed 456 750 km in two weeks.

// RaceRun is the race of the player (State.Race, nil out of the season).
type RaceRun struct {
	Km   int
	Plan bool `json:",omitempty"` // the plan of Haka, given once, fills the energy bar
	Fuel int  `json:",omitempty"` // races left in the engine
}

const (
	raceFrom, raceUntil, raceMotor, raceDark = "07-15", "07-29", "07-22", "07-28" // second week: the engine; 28 July: the dark man

	racePlan, raceMotorPlan = "plan_du_radeau", "plan_du_moteur"
	raft, motorRaft         = "radeau_simple", "radeau_a_moteur"
	petrol                  = "bidon_d_essence"

	racesPerCan = 10 // « 1 bidon d'essence pour 10 actions »
	darkPrice   = 100
	darkKm      = 300
)

// raceKind is a way to race: the sail it needs, its energy (wiki) and its distance (guess).
type raceKind struct {
	id, name, image, needs string
	energy, min, max, id2  int
}

var raceKinds = []raceKind{
	{"regate_course", "Faire la course", "32067418.gif", raft, 10, 80, 120, 4981},
	{"regate_fleur", "Faire la course (voile fleur)", "32067418.gif", "voile_fleur", 5, 45, 70, 4982},
	{"regate_pirate", "Faire la course (voile pirate)", "32067418.gif", "voile_pirate", 15, 140, 200, 4983},
	{"regate_moteur", "Faire la course à moteur", "36392038.gif", motorRaft, 10, 250, 350, 4984},
}

var raceActionsAll = func() map[string]content.Action {
	m := map[string]content.Action{}
	add := func(id, name, image string, energy, retroID int) {
		m[id] = content.Action{ID: id, Name: name, Kind: id, Image: image, Energy: energy, RetroID: retroID, RetroIDSource: "guess", Source: "wiki"}
	}
	add("regate_plan", "Recevoir le plan de la base du radeau", "32067418.gif", 0, 4980)
	for _, k := range raceKinds {
		add(k.id, k.name, k.image, k.energy, k.id2)
	}
	add("regate_plan_moteur", "Ramasser le plan du moteur", "63077534.gif", 0, 4985)
	add("regate_plein", "Faire le plein du moteur", "63077534.gif", 2, 4986)
	add("regate_triche", "100 points pour tricher avec l'homme sombre", "90275199.gif", 1, 4987)
	return m
}()

// racePrizes: the best one reached is given at the end.
var racePrizes = []struct {
	km, ap int
	items  map[string]int
}{
	{100000, 0, map[string]int{"sachet_de_the": 100, "rame_du_maitre_des_marees": 1, "casque_en_ivoire": 1, "plastron_en_ivoire": 1, "jambiere_en_ivoire": 1,
		"gantelet_droit_en_ivoire": 1, "gantelet_gauche_en_ivoire": 1, "bottes_en_ivoire": 1}},
	{30000, 0, map[string]int{"sachet_de_the": 50, "casque_en_os": 1, "plastron_en_os": 1, "jambiere_en_os": 1, "gantelet_droit_en_os": 1, "gantelet_gauche_en_os": 1, "bottes_en_os": 1}},
	{10000, 0, map[string]int{"sachet_de_the": 25, "casque_de_legionnaire": 1, "plastron_de_legionnaire": 1, "ceinturon_de_legionnaire": 1, "sandales_de_legionnaire": 1,
		"poignet_de_force_droit_de_legionnaire": 1, "poignet_de_force_gauche_de_legionnaire": 1, "glaive_de_legionnaire": 1, "bouclier_de_legionnaire": 1}},
	{3000, 1000, map[string]int{"sachet_de_the": 25}},
}

// raceItems belong to the race: they go with it.
var raceItems = []string{racePlan, raceMotorPlan, "base_du_radeau", raft, "moteur", motorRaft, "voile_fleur", "voile_pirate"}

func raceSeason(cfg config.Config, now time.Time) bool {
	return inSeason(raceFrom, raceUntil, cfg, now)
}

func raceRun(s *State) RaceRun {
	if s.Race == nil {
		return RaceRun{}
	}
	return *s.Race
}

func raceActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	if s.Ruin != nil || !raceSeason(cfg, now) {
		return nil
	}
	t, ok := playerTerrain(s, c, s.Pos)
	if !ok {
		return nil
	}
	run := raceRun(s)
	var out []content.Action
	add := func(id string) { out = append(out, raceActionsAll[id]) }
	switch t.ID {
	case content.HakaTerrain:
		if !run.Plan {
			add("regate_plan")
		}
	case "site_de_crash":
		if s.Inventory[racePlan] > 0 && s.Inventory[raceMotorPlan] == 0 && inSeason(raceMotor, raceUntil, cfg, now) {
			add("regate_plan_moteur")
		}
	case "plage":
		hasRaft := s.Inventory[raft]+s.Inventory[motorRaft] > 0
		for _, k := range raceKinds {
			switch {
			case !hasRaft || (k.needs != raft && s.Inventory[k.needs] <= 0):
			case k.needs == motorRaft && run.Fuel <= 0:
			default:
				add(k.id)
			}
		}
		if s.Inventory[motorRaft] > 0 && run.Fuel <= 0 {
			add("regate_plein")
		}
		if hasRaft && inSeason(raceDark, raceUntil, cfg, now) {
			add("regate_triche")
		}
	}
	return out
}

func raceActionID(_ *content.Content, retroID int) (string, bool) {
	for id, a := range raceActionsAll {
		if a.RetroID == retroID {
			return id, true
		}
	}
	return "", false
}

func doRace(s *State, c *content.Content, _ config.Config, r RNG, act content.Action, _ Input, _ time.Time, res *Result) error {
	run := raceRun(s)
	sailed := 0
	switch act.ID {
	case "regate_plan":
		run.Plan = true
		s.Vitals[content.Energie] = 100
		giveFound(s, c, res, racePlan, 1)
		res.Messages = append(res.Messages, "Haka vous souhaite bon vent : vous débordez d'énergie !")
	case "regate_plan_moteur":
		giveFound(s, c, res, raceMotorPlan, 1)
	case "regate_plein":
		if s.Inventory[petrol] <= 0 {
			return refuse("Il vous faut un bidon d'essence.")
		}
		s.Vitals[content.Energie] -= act.Energy
		removeOne(s, petrol)
		run.Fuel, res.Reload = racesPerCan, true
		res.Messages = append(res.Messages, "Le plein est fait.")
	case "regate_triche":
		if s.AP < darkPrice {
			return refuse("Il vous faut %d points d'aventure.", darkPrice)
		}
		s.Vitals[content.Energie] -= act.Energy
		s.AP -= darkPrice
		sailed = darkKm
	default:
		for _, k := range raceKinds {
			if k.id == act.ID {
				s.Vitals[content.Energie] -= act.Energy
				sailed = drawRange(r, k.min, k.max)
				if k.needs == motorRaft {
					run.Fuel--
					res.Reload = run.Fuel == 0
				}
			}
		}
		if sailed == 0 {
			return refuse("Action inconnue.")
		}
	}
	if sailed > 0 {
		run.Km += sailed
		res.Messages = append(res.Messages, fmt.Sprintf("Vous parcourez %d km. Votre compteur : %d km.", sailed, run.Km))
	}
	s.Race = &run
	return nil
}

// advanceRace ends the race: the best prize reached, then the raft goes back to the sea.
func advanceRace(s *State, cfg config.Config, now time.Time) {
	if s.Race == nil || raceSeason(cfg, now) {
		return
	}
	for _, p := range racePrizes {
		if s.Race.Km >= p.km {
			for id, n := range p.items {
				s.Inventory[id] += n
			}
			s.AP += p.ap
			appendLog(s, fmt.Sprintf("Le trophée 650km est terminé : %d km au compteur, votre lot vous attend dans votre inventaire.", s.Race.Km))
			break
		}
	}
	for _, id := range raceItems {
		delete(s.Inventory, id)
	}
	addDue(s, ContestScore{ContestRace, lastEdition(raceFrom, cfg, now), s.Race.Km})
	s.Race = nil
}
