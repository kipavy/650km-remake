package game

import (
	"fmt"
	"math"
	"strings"

	"km650/internal/config"
	"km650/internal/content"
)

// gatherAptitudes lists, per aptitude, the resources whose normal and small
// quantities it boosts. Scout is sourced (forum:19402.100); the masteries are a
// guess (forum:42408 names the resources, not the amount).
var gatherAptitudes = []struct {
	aptitude  string
	resources []string
	scout     bool // per point is cfg.GatherScoutPerPoint, else cfg.GatherMasteryPerPoint
}{
	{"scout", []string{"bois", "feuille", "pierre"}, true},
	{"maitrise_de_la_terre", []string{"fruits_et_legumes", "os"}, false},
	{"maitrise_de_l_eau", []string{"coquillage"}, false},
}

// highAptitudes maps an action id prefix to the aptitude that scales its high quantity.
var highAptitudes = map[string]string{"couper_": "bucheronnage", "excaver_": "excavation"}

// GatherBonus is the summed quantity bonus (0.6 = +60 %) for gathering resource,
// capped at cfg.GatherBonusCap. Active artefact bonuses belong here too.
func GatherBonus(s *State, c *content.Content, cfg config.Config, resource string) float64 {
	bonus := 0.0
	for _, g := range gatherAptitudes {
		for _, r := range g.resources {
			if r != resource {
				continue
			}
			per := cfg.GatherMasteryPerPoint
			if g.scout {
				per = cfg.GatherScoutPerPoint
			}
			bonus += per * float64(s.Aptitudes[g.aptitude])
		}
	}
	for _, b := range s.Buffs {
		bonus += b.Gather[resource]
	}
	return min(bonus, cfg.GatherBonusCap)
}

// gatherQuantity draws the amount found by act. An empty Quantity counts as normal.
func gatherQuantity(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action) (int, bool) {
	draw := func(rng [2]int) (float64, bool) {
		if rng[1] < rng[0] {
			return 0, false
		}
		return float64(rng[0] + r.Intn(rng[1]-rng[0]+1)), true
	}
	var q float64
	var ok bool
	switch act.Quantity {
	case "high":
		// No artefact bonus on high quantities (forum:32859).
		points := 0
		for prefix, apt := range highAptitudes {
			if strings.HasPrefix(act.ID, prefix) {
				points = s.Aptitudes[apt]
			}
		}
		q, ok = draw(cfg.GatherHigh)
		q *= 1 + cfg.GatherHighPerPoint*float64(points)
	case "small":
		q, ok = draw(cfg.GatherSmall)
		q *= 1 + GatherBonus(s, c, cfg, act.Yields)
	default:
		base := cfg.GatherBase
		if act.Min > 0 && act.Max >= act.Min {
			base = [2]int{act.Min, act.Max} // range observed on the retro for this action
		}
		q, ok = draw(base)
		q *= 1 + GatherBonus(s, c, cfg, act.Yields)
	}
	n := int(math.Round(q))
	if act.CampOnly && act.Requires != "" {
		// Jardin ×1, jardin botanique ×2 (+100 %), potager ×3 (+200 %).
		n *= max(EquipmentLevel(s, c, act), 1)
	}
	return n, ok
}

func gather(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, res *Result) error {
	if act.Yields == "" {
		return refuse("Action indisponible.")
	}
	q, ok := gatherQuantity(s, c, cfg, r, act)
	if !ok {
		return refuse("Action indisponible.")
	}
	s.Vitals[content.Energie] -= act.Energy
	s.Inventory[act.Yields] += q
	res.Found = map[string]int{act.Yields: q}
	res.Messages = append(res.Messages, fmt.Sprintf("Vous trouvez %d x %s.", q, Name(c, act.Yields)))
	return nil
}

// hasRequired reports whether the player owns the item act requires, or any
// camp equipment that grants act (an upgrade such as the douche fermée).
func hasRequired(s *State, c *content.Content, act content.Action) bool {
	return owns(s, act.Requires) || EquipmentLevel(s, c, act) > 0
}

// EquipmentLevel is the highest level among the owned items that provide act
// (its required item or camp equipment granting it); 0 when none is owned.
// An item without a level counts as level 1.
func EquipmentLevel(s *State, c *content.Content, act content.Action) int {
	level := 0
	for id, n := range s.Inventory {
		if n <= 0 {
			continue
		}
		it, known := c.Items[id]
		grants := known && it.Grants != "" && it.Grants == act.ID
		if id != act.Requires && !grants {
			continue
		}
		level = max(level, it.Level, 1)
	}
	return level
}
