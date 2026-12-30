package game

import (
	"fmt"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// The Temple des devs of Namoha (Temple des devs.wiki, Salle du Temple des devs.wiki): ruins open all week, behind mud. On the
// original the players cleared the mud together, for everyone; here each player clears his own entrance (guess).

const (
	templeIsland, templeTerrain = "namoha", "temple_des_devs"

	devPoint = "point_de_developpement"

	templeEnergy        = 30  // « 30% d'énergie (au lieu des 60% des autres ruines) »
	templeMud           = 200 // kilos: guess
	mudEnergy           = 10  // guess
	mudMin, mudMax      = 10, 30
	mudPerPoint         = 20 // « Un point de développement est offert pour chaque 20 kilos de boue déblayée »
	bowsPerGift, bowing = 50, 5
)

// TempleState is what the player did for the devs (State.Temple).
type TempleState struct {
	Mud  int `json:",omitempty"` // kilos cleared
	Devs int `json:",omitempty"` // development points thrown in the fountain
	Bows int `json:",omitempty"` // prostrations
}

// devLevels are the levels of the fountain.
var devLevels = []struct {
	points int
	name   string
}{{0, "INAMICAL"}, {500, "NEUTRE"}, {2000, "AMICAL"}, {5000, "HONORE"}, {10000, "REVERE"}}

var templeActionsAll = map[string]content.Action{
	"temple_deblayer": {ID: "temple_deblayer", Name: "Déblayer le Temple des devs", Kind: "temple_deblayer", Image: "Deplayer_temple_devs.gif",
		Energy: mudEnergy, RetroID: 4994, RetroIDSource: "guess", Source: "wiki"},
	"temple_entrer": {ID: "temple_entrer", Name: "Entrer dans le Temple des devs", Kind: "temple_entrer", Image: "Temple_devs.png",
		Energy: templeEnergy, RetroID: 4995, RetroIDSource: "guess", Source: "wiki"},
}

func templeState(s *State) TempleState {
	if s.Temple == nil {
		return TempleState{}
	}
	return *s.Temple
}

func templeActions(s *State, c *content.Content, _ config.Config, _ time.Time) []content.Action {
	if s.Ruin != nil || s.Pos.Island != templeIsland || c.Ruins.Plans[templeIsland].Island == "" {
		return nil
	}
	if t, ok := terrainAt(c, s.Pos); !ok || t.ID != templeTerrain {
		return nil
	}
	if templeState(s).Mud < templeMud {
		return []content.Action{templeActionsAll["temple_deblayer"]}
	}
	return []content.Action{templeActionsAll["temple_entrer"]}
}

func templeActionID(_ *content.Content, retroID int) (string, bool) {
	for id, a := range templeActionsAll {
		if a.RetroID == retroID {
			return id, true
		}
	}
	return "", false
}

func doTemple(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, _ Input, now time.Time, res *Result) error {
	s.Vitals[content.Energie] -= act.Energy
	switch act.ID {
	case "temple_deblayer":
		t := templeState(s)
		n := min(drawRange(r, mudMin, mudMax), templeMud-t.Mud)
		points := (t.Mud+n)/mudPerPoint - t.Mud/mudPerPoint
		t.Mud += n
		s.Temple = &t
		res.Messages = append(res.Messages, fmt.Sprintf("Vous retirez %d kilos de boue.", n))
		giveFound(s, c, res, devPoint, points)
		if t.Mud >= templeMud {
			res.Messages = append(res.Messages, "L'entrée du temple est dégagée !")
			res.Reload = true
		} else {
			res.Messages = append(res.Messages, fmt.Sprintf("Il reste %d kilos de boue devant l'entrée.", templeMud-t.Mud))
		}
	case "temple_entrer":
		s.Ruin = &RuinRun{Island: templeIsland, Cell: content.RuinEntrance, Session: gameDay(cfg, now), Seed: now.UnixNano()}
		res.Messages = append(res.Messages, "Vous entrez dans le Temple des devs.")
		res.Reload = true
	default:
		return refuse("Action inconnue.")
	}
	return nil
}

// ruinPlace names the place the player leaves.
func ruinPlace(s *State) string {
	if s.Ruin != nil && s.Ruin.Island == templeIsland {
		return "du Temple des devs"
	}
	return "des ruines"
}

// exitTo is the cell behind exit dir: some doors of the temple lead to one cell or another, drawn at each passage (guess).
func exitTo(s *State, cfg config.Config, cell content.RuinCell, dir string, now time.Time) string {
	to := cell.Exit(dir)
	if other := cell.Or[dir]; other != "" && NewRNG(WorldSeed(cfg, fmt.Sprintf("porte:%d:%d", s.Seed, now.UnixNano()))).Intn(2) == 1 {
		to = other
	}
	return to
}

// riddlePiece is the piece of the white bear outfit the riddle asks for: another one at each game.
func riddlePiece(run *RuinRun, pieces []string) string {
	return pieces[int(uint64(run.Seed)/1000%uint64(len(pieces)))]
}

// RuinRiddle is the answer of the riddle once the inscription is read, "" otherwise: the page hides it in its source, as the
// original did (« rendez-vous à la source »).
func RuinRiddle(c *content.Content, cfg config.Config, run *RuinRun) string {
	if run == nil || run.Choice == "" || run.Done[run.Cell] {
		return ""
	}
	for _, a := range c.Ruins.Rooms[RuinRoom(c, cfg, run, run.Cell)].Actions {
		if len(a.Riddle) > 0 && a.In == run.Choice {
			return "Pour résoudre l'énigme, soyez équipé de : " + strings.ToLower(Name(c, riddlePiece(run, a.Riddle))) + "."
		}
	}
	return ""
}

// throwDevPoints throws all the development points in the fountain.
func throwDevPoints(s *State, res *Result) {
	t := templeState(s)
	t.Devs += s.Inventory[devPoint]
	delete(s.Inventory, devPoint)
	s.Temple = &t
	i := 0
	for i+1 < len(devLevels) && t.Devs >= devLevels[i+1].points {
		i++
	}
	res.Messages = append(res.Messages, fmt.Sprintf("Vous avez donné aux Dieux %d points de développement, ce qui fait de vous une personne de niveau %s à leurs yeux.", t.Devs, devLevels[i].name))
	if i+1 < len(devLevels) {
		res.Messages = append(res.Messages, fmt.Sprintf("Vous devez jeter encore %d points de développement pour accéder au niveau %s.", devLevels[i+1].points-t.Devs, devLevels[i+1].name))
	}
}

// bow counts a prostration: « 5 points de développement (toutes les 50 prosternations) ».
func bow(s *State, c *content.Content, res *Result) {
	t := templeState(s)
	t.Bows++
	s.Temple = &t
	if t.Bows%bowsPerGift == 0 {
		giveFound(s, c, res, devPoint, bowing)
	}
}

// strip takes off everything the player wears but his weapon: the clothes stay in his bag.
func strip(s *State, c *content.Content) {
	for slot, id := range s.Equipped {
		if c.Items[id].Category == "clothing" {
			delete(s.Equipped, slot)
		}
	}
}

// duel is a fight decided by a draw (the werewolf): beaten, the player keeps 1 % of health and his weapon wears.
func duel(s *State, c *content.Content, r RNG, st content.QuestStep, res *Result) bool {
	if r.Float64() < st.Duel {
		return true
	}
	s.Vitals[content.Sante] = min(s.Vitals[content.Sante], 1)
	res.Messages = append(res.Messages, st.DuelLost)
	var rd CombatRound
	wearSlot(s, c, WeaponSlot, 1+r.Intn(10), &rd)
	for _, id := range rd.Broken {
		res.Messages = append(res.Messages, "Détruit : "+strings.ToLower(Name(c, id))+".")
	}
	return false
}
