package game

// Les six frères (add-on of 2010): one brother per island trades clothes, weapons or artefacts on his cell.

import (
	"fmt"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// brotherHere is the brother on the player's cell at now, if he is there (content.Brother.Present, local time).
func brotherHere(s *State, c *content.Content, cfg config.Config, now time.Time) (content.Brother, bool) {
	b, ok := c.Brothers.At(s.Pos.Island, content.CellLabel(s.Pos.Row, s.Pos.Col))
	if !ok || !b.Present(now.In(location(cfg))) {
		return content.Brother{}, false
	}
	return b, true
}

// brotherActions is « Négocier avec <Nom> » on the cell of a brother who is there. The retro lists « Négocier avec
// Chuck » (a#1126) on Shaolan C-6 to a level-1 to 3 player who has nothing to trade.
func brotherActions(s *State, c *content.Content, cfg config.Config, now time.Time) []content.Action {
	if s.Ruin != nil {
		return nil
	}
	if b, ok := brotherHere(s, c, cfg, now); ok {
		return []content.Action{b.Action}
	}
	return nil
}

// brotherActionID maps a retro id to the action of a brother.
func brotherActionID(c *content.Content, retroID int) (string, bool) {
	for _, b := range c.Brothers.List {
		if b.Action.RetroID == retroID && retroID > 0 {
			return b.Action.ID, true
		}
	}
	return "", false
}

// doBrother performs « Négocier avec <Nom> » (guess: no result page of the retro was captured). The brother says his
// line of the wiki, then makes the first trade of the wiki whose items the player has; without any, he lists them.
func doBrother(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, in Input, now time.Time, res *Result) error {
	b, ok := c.Brothers.OfAction(act.ID)
	if !ok || act.Kind != "frere_negocier" {
		return refuse("Action inconnue.")
	}
	if here, ok := brotherHere(s, c, cfg, now); !ok || here.ID != b.ID {
		return refuse("%s n'est pas là.", b.Name)
	}
	s.Vitals[content.Energie] -= act.Energy
	res.Messages = append(res.Messages, b.Dialogue)
	for _, t := range b.Trades {
		if !hasAll(s, t.Give) {
			continue
		}
		take(s, t.Give)
		res.Messages = append(res.Messages, fmt.Sprintf("Vous donnez %s à %s.", missing(c, t.Give), b.Name))
		return give(s, c, t.Get, res)
	}
	res.Messages = append(res.Messages, fmt.Sprintf("Vous n'avez rien à échanger avec %s.", b.Name))
	for _, t := range b.Trades {
		res.Messages = append(res.Messages, fmt.Sprintf("%s : %s contre %s.", b.Name, missing(c, t.Give), missing(c, t.Get)))
	}
	return nil
}
