package game

import (
	"fmt"
	"math"
	"slices"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// Le mariage d'Hina (wiki page of that name, forum:42905 and 30237): from 17 to 30 September 2008, Haka asked for wild
// butterflies for the wedding of his daughter. Every year at the same dates here (guess). The contest between players,
// with its costume drawn to order, is left out.

// HinaRun is what the player did for the wedding (State.Hina, nil outside the season).
type HinaRun struct {
	Bag   bool // Haka gives one bag
	Given int
}

const (
	hinaFrom, hinaUntil = "09-17", "09-30"

	hinaBag, hinaBigBag, hinaButterfly = "sac_a_papillons", "grand_sac_a_papillons", "papillons_blancs"

	hinaBagSize, hinaBigBagSize = 1000, 2000
	hinaMin, hinaMax, hinaTop   = 80, 120, 500 // by hand, and « jusqu'à 500 papillons par action » with the net
)

var hinaActionsAll = map[string]content.Action{
	"hina_sac": {ID: "hina_sac", Name: "Prendre le sac à papillons", Kind: "hina_sac", Image: "Prendre_le_sac_à_papillon.gif",
		RetroID: 4997, RetroIDSource: "guess", Source: "wiki"},
	"hina_attraper": {ID: "hina_attraper", Name: "Attraper des papillons à la main", Kind: "hina_attraper", Image: "Attraper_des_papillons_à_la_main.gif",
		Energy: 5, RetroID: 4998, RetroIDSource: "guess", Source: "wiki"}, // forum:42905: « 15% soit 3 actions par heure »
	"hina_donner": {ID: "hina_donner", Name: "Donner les papillons à Haka", Kind: "hina_donner", Image: "Donner_les_papillons_à_Haka.gif",
		RetroID: 4999, RetroIDSource: "guess", Source: "wiki"},
}

// hinaRewards add up (« de manière cumulative »), each once, above so many butterflies.
var hinaRewards = []struct {
	above int
	items map[string]int
}{
	{10000, map[string]int{"pet_de_lapin": 3}},
	{30000, map[string]int{"tube_en_acier": 1}},
	{50000, map[string]int{"calot_en_cuir": 1, "veste_en_cuir": 1, "pantalon_en_cuir": 1, "chaussettes_en_cuir": 1, "gant_droit_en_cuir": 1,
		"gant_gauche_en_cuir": 1, "hache_rudimentaire": 1}}, // the valise of the shop
	{80000, map[string]int{"touillette_a_cafe": 1, "gobelet_a_cafe": 1, "sucre": 1}},
	{100000, map[string]int{"alcool": 100}},
	{250000, map[string]int{"haka_menu_1": 1}},
	{500000, map[string]int{"bonnet_de_l_elu": 1, "veste_de_l_elu": 1, "pantalon_de_l_elu": 1, "gant_droit_de_l_elu": 1, "gant_gauche_de_l_elu": 1,
		"bottes_de_l_elu": 1, "epee_de_l_elu": 1, "bouclier_de_l_elu": 1}},
}

// hinaPlace reports whether the butterflies fly over p: Melanah B7, C7 and C8 from midnight to noon, Mokona B7 after.
func hinaPlace(p Pos, cfg config.Config, now time.Time) bool {
	cell := content.CellLabel(p.Row, p.Col)
	if now.In(location(cfg)).Hour() < 12 {
		return p.Island == "melanah" && slices.Contains([]string{"B7", "C7", "C8"}, cell)
	}
	return p.Island == "mokona" && cell == "B7"
}

func hinaRoom(s *State) int {
	return hinaBagSize*min(s.Inventory[hinaBag], 1) + hinaBigBagSize*s.Inventory[hinaBigBag] - s.Inventory[hinaButterfly]
}

func hinaActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	if s.Ruin != nil || !inSeason(hinaFrom, hinaUntil, cfg, now) {
		return nil
	}
	var out []content.Action
	if t, ok := terrainAt(c, s.Pos); ok && t.ID == content.HakaTerrain {
		if s.Inventory[hinaBag] == 0 && (s.Hina == nil || !s.Hina.Bag) {
			out = append(out, hinaActionsAll["hina_sac"])
		}
		if s.Inventory[hinaButterfly] > 0 {
			out = append(out, hinaActionsAll["hina_donner"])
		}
	}
	if hinaPlace(s.Pos, cfg, now) && s.Inventory[hinaBag]+s.Inventory[hinaBigBag] > 0 {
		out = append(out, hinaActionsAll["hina_attraper"])
	}
	return out
}

func hinaActionID(_ *content.Content, retroID int) (string, bool) {
	for id, a := range hinaActionsAll {
		if a.RetroID == retroID {
			return id, true
		}
	}
	return "", false
}

func doHina(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, _ Input, now time.Time, res *Result) error {
	run := HinaRun{}
	if s.Hina != nil {
		run = *s.Hina
	}
	switch act.ID {
	case "hina_sac":
		run.Bag = true
		giveFound(s, c, res, hinaBag, 1)
	case "hina_attraper":
		room := hinaRoom(s)
		if room <= 0 {
			return refuse("Votre sac est plein : portez vos papillons à Haka.")
		}
		s.Vitals[content.Energie] -= act.Energy
		q := float64(hinaMin + r.Intn(hinaMax-hinaMin+1))
		for _, b := range s.Buffs {
			q *= 1 + b.Gather[hinaButterfly]
		}
		giveFound(s, c, res, hinaButterfly, min(int(math.Round(q)), hinaTop, room))
	case "hina_donner":
		n, before := s.Inventory[hinaButterfly], run.Given
		delete(s.Inventory, hinaButterfly)
		run.Given += n
		res.Messages = append(res.Messages, fmt.Sprintf("« Toi avoir apporté %d papillons chez Haka. Toi avoir %d papillons en tout. Toi devoir continuer pour offrir beau mariage à Hina et grande fierté à Haka. Si toi faire ça pour moi, recevoir grande récompense. »", n, run.Given))
		for _, w := range hinaRewards {
			if before <= w.above && run.Given > w.above {
				for _, id := range sortedIDs(w.items) {
					giveFound(s, c, res, id, w.items[id])
				}
			}
		}
	default:
		return refuse("Action inconnue.")
	}
	s.Hina = &run
	return nil
}

// advanceHina ends the season: the butterflies fly away, the next wedding starts from nothing.
func advanceHina(s *State, cfg config.Config, now time.Time) {
	if s.Hina != nil && !inSeason(hinaFrom, hinaUntil, cfg, now) {
		s.Hina = nil
		delete(s.Inventory, hinaButterfly)
	}
}

// EventSurvivorMult multiplies the chance to find a player passing by (« Week-end criage »).
func EventSurvivorMult(c *content.Content, cfg config.Config, now time.Time) float64 {
	m := 1.0
	for _, e := range eventEffects(c, cfg, now) {
		if e.Type == content.EffectSurvivorMult {
			m *= e.Mult
		}
	}
	return m
}
