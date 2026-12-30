package game

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// The contests ranked between the players of the server. The scores are kept by the store (contest_scores); a finished contest waits in
// State.Due until the web layer has read the rank of the player and calls PayContest.
const (
	ContestRabbit    = "lapins"
	ContestRace      = "trophee"
	ContestHalloween = "halloween"
)

// ContestScore is the score of a player in one edition of a contest (Period: Monday of the week, or year).
type ContestScore struct {
	Contest, Period string
	Score           int
}

// ContestScores lists the scores of the player in the contests under way.
func ContestScores(s *State, cfg config.Config, now time.Time) []ContestScore {
	var out []ContestScore
	year := now.In(location(cfg)).Format("2006")
	if h := s.Rabbit; h != nil && h.Best > 0 && h.Week == RabbitWeek(cfg, now) {
		out = append(out, ContestScore{ContestRabbit, h.Week, h.Best})
	}
	if s.Race != nil && s.Race.Km > 0 && raceSeason(cfg, now) {
		out = append(out, ContestScore{ContestRace, year, s.Race.Km})
	}
	if pumpkinSeason(cfg, now) {
		out = append(out, ContestScore{ContestHalloween, year, pumpkinPoints(s)}) // the points can go down
	}
	return out
}

// OpenContests names the yearly contests under way, with their period.
func OpenContests(cfg config.Config, now time.Time) []ContestScore {
	var out []ContestScore
	year := now.In(location(cfg)).Format("2006")
	if raceSeason(cfg, now) {
		out = append(out, ContestScore{Contest: ContestRace, Period: year})
	}
	if pumpkinSeason(cfg, now) {
		out = append(out, ContestScore{Contest: ContestHalloween, Period: year})
	}
	return out
}

// lastEdition is the year of the last contest opened on from (MM-DD).
func lastEdition(from string, cfg config.Config, now time.Time) string {
	l := now.In(location(cfg))
	if l.Format("01-02") < from {
		return strconv.Itoa(l.Year() - 1)
	}
	return strconv.Itoa(l.Year())
}

type contestLot struct {
	ap    int
	items map[string]int
}

// rabbitLots are the « lots de la semaine » of the retro (classement_semaine_lapin.html, 2026-11-28).
var rabbitLots = []contestLot{
	{200, map[string]int{"sachet_de_the": 20, "kit_de_couture": 1, "baril_de_vin": 1, "pierre_d_affutage": 3}},
	{150, map[string]int{"sachet_de_the": 15, "kit_de_couture": 1, "pierre_d_affutage": 2}},
	{100, map[string]int{"sachet_de_the": 10, "kit_de_couture": 1, "pierre_d_affutage": 2}},
	{50, map[string]int{"sachet_de_the": 5, "kit_de_couture": 1, "pierre_d_affutage": 2}},
	{25, map[string]int{"sachet_de_the": 5, "kit_de_couture": 1, "pierre_d_affutage": 1}},
	{20, map[string]int{"sachet_de_the": 3, "kit_de_couture": 1}},
	{20, map[string]int{"sachet_de_the": 3, "pierre_d_affutage": 1}},
	{15, map[string]int{"sachet_de_the": 2, "fleches_doum_doum": 100}},
	{15, map[string]int{"sachet_de_the": 2, "fleches": 100}},
	{10, map[string]int{"sachet_de_the": 1}},
}

// contestLots go to the first ranks. The two yearly contests also pay by distance or points (racePrizes, pumpkinRewards), whatever the
// rank; the lots of their podium are guesses, after the prizes of 2009 (forum:30237, 58674).
var contestLots = map[string][]contestLot{
	ContestRabbit:    rabbitLots,
	ContestRace:      {{0, map[string]int{"sachet_de_the": 100}}, {0, map[string]int{"sachet_de_the": 50}}, {0, map[string]int{"sachet_de_the": 25}}},
	ContestHalloween: {{1000, map[string]int{"journal_des_anciens": 1}}, {0, map[string]int{"pet_de_lapin": 15}}, {0, map[string]int{"pierre_d_affutage": 10}}},
}

// podiumMin is the score a yearly contest asks for its podium: that of its smallest prize, so that a lone player has to take part.
var podiumMin = map[string]int{ContestRace: racePrizes[len(racePrizes)-1].km, ContestHalloween: pumpkinRewards[0].points}

var contestNames = map[string]string{ContestRabbit: "Tir aux lapins", ContestRace: "Trophée 650km", ContestHalloween: "La grande fête d'Halloween"}

// ContestName is the name of a contest.
func ContestName(id string) string { return contestNames[id] }

func addDue(s *State, d ContestScore) {
	if d.Score > 0 {
		s.Due = append(slices.Clone(s.Due), d)
	}
}

// PayContest gives the lot of the rank in the finished contest d, once: it does nothing when d is no longer due.
func PayContest(s *State, c *content.Content, d ContestScore, rank int) {
	i := slices.Index(s.Due, d)
	if i < 0 {
		return
	}
	if s.Due = slices.Delete(slices.Clone(s.Due), i, i+1); len(s.Due) == 0 {
		s.Due = nil
	}
	place := fmt.Sprintf("%de", rank)
	if rank == 1 {
		place = "1er"
	}
	msg := fmt.Sprintf("%s : vous terminez %s avec un score de %d.", contestNames[d.Contest], place, d.Score)
	if lots := contestLots[d.Contest]; rank >= 1 && rank <= len(lots) && d.Score >= podiumMin[d.Contest] {
		lot := lots[rank-1]
		if s.Inventory == nil {
			s.Inventory = map[string]int{}
		}
		msg += " Vous gagnez"
		sep := " "
		if lot.ap > 0 {
			s.AP += lot.ap
			msg += fmt.Sprintf(" %d points d'aventure", lot.ap)
			sep = ", "
		}
		for _, id := range slices.Sorted(maps.Keys(lot.items)) {
			s.Inventory[id] += lot.items[id]
			msg += fmt.Sprintf("%s%d %s", sep, lot.items[id], Name(c, id))
			sep = ", "
		}
		msg += "."
	}
	appendLog(s, msg)
}
