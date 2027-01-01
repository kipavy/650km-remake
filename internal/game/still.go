package game

// The stills (news of the retro of 2026-12-31): the iron and copper stills work, each with its own must, made in the pot
// of the same metal; « Plus ton alambic est noble, plus il te donne d'alcool ». The retro gives no figure.

import (
	"fmt"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

const (
	stillBottle = "bouteille_en_terre_cuite"
	stillGives  = "alcool"
)

// stills are the three stills, from the plainest: the must each takes and the flasks it gives (1 for the first: wiki).
var stills = []struct {
	item, must string
	gives      int // 2 and 3: guess
	retroID    int // guess
}{
	{"alambic_en_tole", "mout_dans_une_marmite_en_tole", 1, 4953},
	{"alambic_en_fer", "mout_dans_une_marmite_en_fer", 2, 4954},
	{"alambic_en_cuivre", "mout_dans_une_marmite_en_cuivre", 3, 4955},
}

// stillActions is « Fabriquer de l'alcool », one per still of the camp; its name says what it takes, as on the retro.
func stillActions(s *State, c *content.Content, _ config.Config, _ time.Time) []content.Action {
	if !atCamp(s) {
		return nil
	}
	var out []content.Action
	for _, a := range stills {
		if s.Inventory[a.item] <= 0 {
			continue
		}
		out = append(out, content.Action{ID: "alambic_" + a.item, Kind: "alambic_distiller", CampOnly: true, Image: c.Items[stillGives].Image,
			Name:    fmt.Sprintf("Fabriquer de l'alcool (-1 %s, -1 %s)", strings.ToLower(Name(c, a.must)), strings.ToLower(Name(c, stillBottle))),
			RetroID: a.retroID, RetroIDSource: "guess", Source: "guess"})
	}
	return out
}

func stillActionID(_ *content.Content, retroID int) (string, bool) {
	for _, a := range stills {
		if a.retroID == retroID {
			return "alambic_" + a.item, true
		}
	}
	return "", false
}

func doStill(s *State, c *content.Content, _ config.Config, _ RNG, act content.Action, _ Input, _ time.Time, res *Result) error {
	for _, a := range stills {
		if "alambic_"+a.item != act.ID {
			continue
		}
		var missing []string
		for _, id := range []string{a.must, stillBottle} {
			if s.Inventory[id] <= 0 {
				missing = append(missing, "1 "+strings.ToLower(Name(c, id)))
			}
		}
		if len(missing) > 0 {
			return refuse("Il vous manque %s.", strings.Join(missing, " et "))
		}
		for _, id := range []string{a.must, stillBottle} {
			if s.Inventory[id]--; s.Inventory[id] <= 0 {
				delete(s.Inventory, id)
			}
		}
		s.Inventory[stillGives] += a.gives
		res.Found = map[string]int{stillGives: a.gives}
		res.Messages = append(res.Messages, fmt.Sprintf("Vous trouvez %d x %s.", a.gives, Name(c, stillGives)))
		return nil
	}
	return refuse("Action inconnue.")
}
