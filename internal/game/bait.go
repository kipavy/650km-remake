package game

import (
	"slices"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// « Appâter » (Appâts.wiki, Animaux.wiki): a bait draws one of its animals on the terrains of their sheets, for sure
// (forum:33427, « réussite à 100% »), then the fight is that of a hunt, with any weapon (forum:32213).
const (
	baitPrefix  = "appater_"
	baitRetroID = 4940 // guess
)

// baits are the bait ids, sorted: their rank gives the id of the action.
func baits(c *content.Content) []string {
	var out []string
	for _, a := range c.Animals {
		if a.Bait != "" && !slices.Contains(out, a.Bait) {
			out = append(out, a.Bait)
		}
	}
	slices.Sort(out)
	return out
}

// baited lists the animals the bait draws on the terrain, sorted.
func baited(c *content.Content, bait, terrain string) []string {
	var out []string
	for id, a := range c.Animals {
		if a.Bait == bait && slices.Contains(a.BaitPlaces, terrain) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

func baitActions(s *State, c *content.Content, cfg config.Config, _ time.Time) []content.Action {
	if s.Ruin != nil {
		return nil
	}
	t, ok := playerTerrain(s, c, s.Pos)
	if !ok {
		return nil
	}
	var out []content.Action
	for i, id := range baits(c) {
		if s.Inventory[id] <= 0 || len(baited(c, id, t.ID)) == 0 {
			continue
		}
		out = append(out, content.Action{ID: baitPrefix + id, Name: "Appâter (" + strings.ToLower(Name(c, id)) + ")", Kind: baitPrefix + id, Image: "Appâter.gif",
			Energy: c.Actions["chasser"].Energy, RetroID: baitRetroID + i, RetroIDSource: "guess", Source: "wiki"})
	}
	return out
}

func baitActionID(c *content.Content, retroID int) (string, bool) {
	if all := baits(c); retroID >= baitRetroID && retroID < baitRetroID+len(all) {
		return baitPrefix + all[retroID-baitRetroID], true
	}
	return "", false
}

func doBait(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, _ Input, now time.Time, res *Result) error {
	bait := strings.TrimPrefix(act.ID, baitPrefix)
	t, _ := playerTerrain(s, c, s.Pos)
	ids := baited(c, bait, t.ID)
	if s.Inventory[bait] <= 0 || len(ids) == 0 {
		return refuse("Cette action n'est pas possible ici.")
	}
	s.Vitals[content.Energie] -= act.Energy
	removeOne(s, bait)
	a := ghostOf(c, cfg, r, c.Animals[ids[r.Intn(len(ids))]], now) // « les appats pour ces animaux attirent les fantomes » (forum:58674)
	res.Messages = append(res.Messages, "Votre appât a attiré un animal : "+a.Name+" !")
	res.Reload = s.Inventory[bait] <= 0
	fight(s, c, cfg, r, a, now, res)
	return nil
}
