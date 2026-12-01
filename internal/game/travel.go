package game

import (
	"fmt"
	"slices"
	"sort"

	"km650/internal/config"
	"km650/internal/content"
)

const (
	// ActionDolphin is the built-in trip between islands from a crique sauvage. It is the internal id of every trip
	// (Input.Island names the destination); the page lists one action « Voyager vers <Île> » per island (DolphinTrips).
	ActionDolphin = "partir_en_dauphin"
	// CriqueTerrain is the terrain id of an island's dolphin cove (one per island, wiki:Terrains).
	CriqueTerrain = "crique_sauvage"
	// FishResource pays the dolphin.
	FishResource = "poisson"

	namohaIsland = "namoha"
)

// dolphinTrip is the a#id and the icon of the trip to an island. Retro (joueur autonome, Shaolan I-9 « Repère des
// dauphins », 2026-12-01): a#143 Inaho, a#144 Mokona, a#145 Melanah, a#146 Karaho, a#161 Namoha; their icons are the
// files media/7/data/actions/<id>/<n>.gif of that capture, which the wiki has under the same names (Terrains.wiki,
// crique sauvage). Shaolan, seen from another island: a#1990 is a guess (the slot of the former single action), its
// icon Shaolan_icon.gif comes from the same wiki line. Nowel has none: never reached by dolphin (wiki:Nowel).
type dolphinTrip struct {
	RetroID int
	Source  string // of RetroID: retro or guess
	Image   string
}

var dolphinTrips = map[string]dolphinTrip{
	"inaho":   {143, "retro", "43613240.gif"},
	"mokona":  {144, "retro", "88511186.gif"},
	"melanah": {145, "retro", "14651835.gif"},
	"karaho":  {146, "retro", "28571061.gif"},
	"namoha":  {161, "retro", "15932414.gif"},
	"shaolan": {content.BuiltinRetroIDMin, "guess", "Shaolan_icon.gif"},
}

// DolphinTrip is one trip offered on a crique: an action of #actions-environnement like the others.
type DolphinTrip struct {
	Island string
	Action content.Action // ID is ActionDolphin
}

// DolphinTrips lists the trips shown on the player's crique, as the retro does: every other island that has a trip
// id and a crique, Namoha included, known or not (the capture lists Namoha to a player who never left Shaolan nor did
// its quest). Whether the dolphin goes there is checked when the trip is taken (travel). Sorted by island id.
func DolphinTrips(s *State, c *content.Content, cfg config.Config) []DolphinTrip {
	if !onCrique(s, c) {
		return nil
	}
	var out []DolphinTrip
	for id := range c.Islands {
		tr, ok := dolphinTrips[id]
		if !ok || id == s.Pos.Island || (c.Nowel.Island != "" && id == c.Nowel.Island) {
			continue
		}
		if _, ok := criquePos(c, id); !ok {
			continue
		}
		name := fmt.Sprintf("Voyager vers %s (-%d poissons)", islandName(c, id), cfg.Travel.Fish)
		out = append(out, DolphinTrip{Island: id, Action: content.Action{ID: ActionDolphin, Name: name, Image: tr.Image,
			Energy: cfg.Travel.Energy, RetroID: tr.RetroID, RetroIDSource: tr.Source}})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Island < out[j].Island })
	return out
}

// DolphinTripByRetroID maps the a#id of a trip to its island.
func DolphinTripByRetroID(retroID int) (string, bool) {
	for id, tr := range dolphinTrips {
		if tr.RetroID == retroID {
			return id, true
		}
	}
	return "", false
}

// discoverIsland records island as discovered, keeping s.Islands sorted.
func discoverIsland(s *State, island string) {
	if island == "" {
		return
	}
	if i, found := slices.BinarySearch(s.Islands, island); !found {
		s.Islands = slices.Insert(s.Islands, i, island)
	}
}

// criquePos is the first crique sauvage cell of island, in reading order.
func criquePos(c *content.Content, island string) (Pos, bool) {
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if id, ok := c.CellTerrain(island, row, col); ok && id == CriqueTerrain {
				return Pos{Island: island, Row: row, Col: col}, true
			}
		}
	}
	return Pos{}, false
}

// onCrique reports whether the player stands on a crique sauvage the dolphin serves: not the one of Nowel, left by
// its own flight (plan 4c).
func onCrique(s *State, c *content.Content) bool {
	id, ok := c.CellTerrain(s.Pos.Island, s.Pos.Row, s.Pos.Col)
	return ok && id == CriqueTerrain && !onNowel(s, c)
}

// islandLocked: Namoha waits for its quest (travel.namoha_open), Nowel (c.Nowel.Island) is never reached by dolphin
// (wiki:Nowel).
func islandLocked(c *content.Content, cfg config.Config, island string) bool {
	return (c.Nowel.Island != "" && island == c.Nowel.Island) || (island == namohaIsland && !cfg.Travel.NamohaOpen)
}

// canReach reports whether the dolphin may take the player from its island to island.
func canReach(s *State, c *content.Content, cfg config.Config, island string) bool {
	if island == s.Pos.Island || (islandLocked(c, cfg, island) && !(island == namohaIsland && questUnlocked(s, c, "namoha"))) { // 4b: the quest opens Namoha
		return false
	}
	if !slices.Contains(s.Islands, island) && !slices.Contains(cfg.Travel.KnownIslands, island) {
		return false
	}
	_, ok := criquePos(c, island)
	return ok
}

// DolphinDestinations lists, sorted, the islands the dolphin can reach from the player's island.
func DolphinDestinations(s *State, c *content.Content, cfg config.Config) []string {
	var out []string
	for id := range c.Islands {
		if canReach(s, c, cfg, id) {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// travel takes the dolphin from a crique to the crique of island (research §8). The refusals are guesses: no trip was
// tried on the retro (Namoha before its quest, an island not known yet, too few poissons).
func travel(s *State, c *content.Content, cfg config.Config, island string, res *Result) error {
	tr := cfg.Travel
	switch {
	case s.InComa:
		return refuse("Vous êtes dans le coma.")
	case !onCrique(s, c):
		return refuse("Cette action n'est pas possible ici.")
	case island == "":
		return refuse("Choisissez une île.")
	case island == s.Pos.Island:
		return refuse("Vous êtes déjà sur cette île.")
	case !canReach(s, c, cfg, island):
		return refuse("Le dauphin ne peut pas vous emmener sur cette île.")
	case s.Inventory[FishResource] < tr.Fish:
		return refuse("Il vous faut %d poissons pour le dauphin.", tr.Fish)
	case s.Vitals[content.Energie] < tr.Energy:
		return refuse("Vous n'avez pas assez d'énergie.")
	}
	dest, _ := criquePos(c, island)
	if s.Inventory[FishResource] -= tr.Fish; s.Inventory[FishResource] <= 0 {
		delete(s.Inventory, FishResource)
	}
	s.Vitals[content.Energie] -= tr.Energy
	s.Pos = dest
	visit(s, dest)
	discoverIsland(s, island)
	res.Messages = append(res.Messages, "Un dauphin vous emmène sur "+islandName(c, island)+".")
	return nil
}

func islandName(c *content.Content, id string) string {
	if is, ok := c.Islands[id]; ok && is.Name != "" {
		return is.Name
	}
	return id
}
