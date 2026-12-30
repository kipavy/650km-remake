package game

import (
	"fmt"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// La grande fête d'Halloween ! (wiki page of that name, « Objets de quête », « Animaux évènement »): ghosts carry the tools
// that pick pumpkins, worth 1, 10 or 100 points. The contest was held on 14 November 2008 for 14 hours; here it runs from
// Halloween to that day, every year (guess). The prize of the first player, a costume drawn to order, is
// left out: see contestLots.

const (
	pumpkinFrom, pumpkinUntil = "10-31", "11-14"

	pumpkinTool, pumpkinCrate = "outils_tres_boooh", "cageot_de_citrouilles"

	// Le défi de PhilouZ (« Objets de quête », forum:58674, 2009): the letter comes with the pumpkins and can be piled up, the ghost of
	// 300 life points has stolen « un gros lot de citrouilles parfaites ». The chance of a letter is a guess.
	philouzLetter, philouzGhost = "defi_de_philouz", "fantome_de_philouz"
	philouzLetterChance         = 0.1

	ghostChance = 0.5 // guess: chance that a hunt meets the ghost instead of the animal it stands for
)

// pumpkins, from the plainest: size of a lot, points, share of the finds (guess).
var pumpkins = []struct {
	id              string
	min, max, value int
	share           float64
}{
	{"citrouille_normale", 70, 100, 1, 0.75},
	{"citrouille_brillante", 20, 40, 10, 0.2},
	{"citrouille_parfaite", 5, 10, 100, 0.05},
}

// ghosts: « correspond à l'ours brun », « au loup », « à l'aigle ».
var ghosts = map[string]string{"ours_brun": "fantome_croquant", "loup": "fantome_hurlant", "aigle": "fantome_flottant"}

// pumpkinPickers are used in this order, the weakest first.
var pumpkinPickers = []string{"gants_a_citrouille", "rateau_a_citrouille", "pelle_a_citrouille"}

var philouzTerrains = map[string]bool{"grotte": true, "grotte_humide": true}

var pumpkinTerrains = map[string]bool{"plaine": true, "lisiere": true, "foret_dense": true, "clairiere": true}

var pumpkinActionsAll = map[string]content.Action{
	"citrouille_ramasser": {ID: "citrouille_ramasser", Name: "Ramasser des citrouilles", Kind: "citrouille_ramasser", Image: "Ramasser_des_citrouilles.gif",
		Energy: 5, RetroID: 4990, RetroIDSource: "guess", Source: "wiki"}, // energy: guess
	"citrouille_brillante": {ID: "citrouille_brillante", Name: "Embellir une citrouille normale", Kind: "citrouille_brillante", Image: "Citrouille_brillante.gif",
		RetroID: 4991, RetroIDSource: "guess", Source: "wiki"},
	"citrouille_parfaite": {ID: "citrouille_parfaite", Name: "Embellir une citrouille brillante", Kind: "citrouille_parfaite", Image: "Citrouille_parfaite.gif",
		RetroID: 4992, RetroIDSource: "guess", Source: "wiki"},
	"citrouille_defi": {ID: "citrouille_defi", Name: "Relever le défi de PhilouZ", Kind: "citrouille_defi", Image: "PhilouZ.gif",
		Energy: 5, RetroID: 4996, RetroIDSource: "guess", Source: "wiki"},
	"citrouille_cageot": {ID: "citrouille_cageot", Name: "Ouvrir un cageot de citrouilles", Kind: "citrouille_cageot", Image: "Cageot.gif",
		RetroID: 4993, RetroIDSource: "guess", Source: "wiki"},
}

// pumpkinRewards add up, by points at the end of the contest.
var pumpkinRewards = []struct {
	points int
	items  map[string]int
}{
	{50000, map[string]int{"bisou_de_yapadesouci": 5}},
	{100000, map[string]int{"citrine": 50, "corindon": 50, "cuivre": 50, "fer": 50, "gres": 50, "houille": 50, "lapis_lazuli": 50, "magnetite": 50,
		"obsidienne": 50, "opale": 50, "plomb": 50, "quartz": 50, "zinc": 50, "argile": 50, "sable_a_vert": 50}},
	{250000, map[string]int{"pet_de_lapin": 20}},
	{500000, map[string]int{"capuche_en_peau_d_ours_blanc": 1, "veste_en_peau_d_ours_blanc": 1, "pantalon_en_peau_d_ours_blanc": 1,
		"bottes_en_peau_d_ours_blanc": 1, "griffe_gauche_d_ours_blanc": 1, "griffe_droite_d_ours_blanc": 1}}, // the malle de rosiesite
	{750000, map[string]int{"pierre_d_affutage": 10, "kit_de_couture": 5}},
}

func pumpkinSeason(cfg config.Config, now time.Time) bool {
	return inSeason(pumpkinFrom, pumpkinUntil, cfg, now)
}

func pumpkinPoints(s *State) int {
	n := 0
	for _, p := range pumpkins {
		n += s.Inventory[p.id] * p.value
	}
	return n
}

func pumpkinPicker(s *State) string {
	for _, id := range pumpkinPickers {
		if s.Inventory[id] > 0 {
			return id
		}
	}
	return ""
}

func pumpkinActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	if s.Ruin != nil || !pumpkinSeason(cfg, now) {
		return nil
	}
	var out []content.Action
	if t, ok := playerTerrain(s, c, s.Pos); ok && pumpkinTerrains[t.ID] && pumpkinPicker(s) != "" {
		out = append(out, pumpkinActionsAll["citrouille_ramasser"])
	}
	if t, ok := playerTerrain(s, c, s.Pos); ok && philouzTerrains[t.ID] && s.Inventory[philouzLetter] > 0 {
		out = append(out, pumpkinActionsAll["citrouille_defi"])
	}
	if s.Inventory[pumpkinTool] > 0 {
		for i := range pumpkins[:len(pumpkins)-1] {
			if s.Inventory[pumpkins[i].id] > 0 {
				out = append(out, pumpkinActionsAll[pumpkins[i+1].id])
			}
		}
	}
	if s.Inventory[pumpkinCrate] > 0 {
		out = append(out, pumpkinActionsAll["citrouille_cageot"])
	}
	return out
}

func pumpkinActionID(_ *content.Content, retroID int) (string, bool) {
	for id, a := range pumpkinActionsAll {
		if a.RetroID == retroID {
			return id, true
		}
	}
	return "", false
}

func doPumpkin(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, _ Input, now time.Time, res *Result) error {
	switch act.ID {
	case "citrouille_defi": // one letter, one fight: « oui, à chaque fois, sinon ça serait trop facile »
		s.Vitals[content.Energie] -= act.Energy
		removeOne(s, philouzLetter)
		res.Reload = s.Inventory[philouzLetter] <= 0
		res.Messages = append(res.Messages, "Vous combattez le fantôme de PhilouZ !")
		fight(s, c, cfg, r, c.Animals[philouzGhost], now, res)
		if s.InComa {
			return nil
		}
	case "citrouille_ramasser":
		s.Vitals[content.Energie] -= act.Energy
		p := pumpkins[0]
		x := r.Float64()
		for _, k := range pumpkins {
			if p = k; x < k.share {
				break
			}
			x -= k.share
		}
		a, b := drawRange(r, p.min, p.max), drawRange(r, p.min, p.max)
		n := min(a, b)
		if t, _ := playerTerrain(s, c, s.Pos); t.ID == "foret_dense" { // « c'est en forêt qu'il est possible d'en récolter le plus »
			n = max(a, b)
		}
		giveFound(s, c, res, p.id, n)
		if r.Float64() < philouzLetterChance {
			giveFound(s, c, res, philouzLetter, 1)
			res.Messages = append(res.Messages, "Une lettre de défi du grand PhilouZ. Il vous attend dans la grotte la plus proche...")
		}
		if tool := pumpkinPicker(s); wearItem(s, c, tool, 1) {
			res.Messages = append(res.Messages, "Détruit : "+strings.ToLower(Name(c, tool))+".")
		}
	case "citrouille_brillante", "citrouille_parfaite":
		from := pumpkins[0].id
		if act.ID == pumpkins[2].id {
			from = pumpkins[1].id
		}
		removeOne(s, pumpkinTool)
		removeOne(s, from)
		giveFound(s, c, res, act.ID, 1)
	case "citrouille_cageot":
		removeOne(s, pumpkinCrate)
		giveFound(s, c, res, pumpkins[0].id, 500)
	default:
		return refuse("Action inconnue.")
	}
	res.Messages = append(res.Messages, fmt.Sprintf("Vous avez %d points citrouille.", pumpkinPoints(s)))
	return nil
}

// ghostOf turns an animal met during the contest into its ghost, half of the time.
func ghostOf(c *content.Content, cfg config.Config, r RNG, a content.Animal, now time.Time) content.Animal {
	if g, ok := c.Animals[ghosts[a.ID]]; ok && pumpkinSeason(cfg, now) && r.Float64() < ghostChance {
		return g
	}
	return a
}

// advancePumpkins ends the contest: the points give their prizes, then the pumpkins rot and the cursed tools vanish.
func advancePumpkins(s *State, cfg config.Config, now time.Time) {
	if pumpkinSeason(cfg, now) {
		return
	}
	points := pumpkinPoints(s)
	for _, w := range pumpkinRewards {
		if points >= w.points {
			for id, n := range w.items {
				s.Inventory[id] += n
			}
		}
	}
	addDue(s, ContestScore{ContestHalloween, lastEdition(pumpkinFrom, cfg, now), points})
	for _, p := range pumpkins {
		delete(s.Inventory, p.id)
	}
	delete(s.Inventory, philouzLetter)
	for _, id := range pumpkinPickers {
		delete(s.Inventory, id)
	}
}
