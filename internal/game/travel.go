package game

import (
	"slices"
	"sort"

	"km650/internal/config"
	"km650/internal/content"
)

const (
	// ActionDolphin is the built-in trip between islands, offered on a crique sauvage.
	ActionDolphin = "partir_en_dauphin"
	// CriqueTerrain is the terrain id of an island's dolphin cove (one per island, wiki:Terrains).
	CriqueTerrain = "crique_sauvage"
	// FishResource pays the dolphin.
	FishResource = "poisson"

	namohaIsland = "namoha"
	nowelIsland  = "nowel" // event island, reached by its own flight, never by dolphin (wiki:Nowel)
)

// dolphinAction is listed on a crique; Kind is "" like the coma exit since it is not a data action.
func dolphinAction(cfg config.Config) content.Action {
	return content.Action{ID: ActionDolphin, Name: "Partir en dauphin", Energy: cfg.Travel.Energy, RetroID: content.BuiltinRetroIDMin, RetroIDSource: "guess"}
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
	return ok && id == CriqueTerrain && s.Pos.Island != nowelIsland
}

// islandLocked: Namoha waits for its quest (travel.namoha_open), Nowel is never reached by dolphin.
func islandLocked(cfg config.Config, island string) bool {
	return island == nowelIsland || (island == namohaIsland && !cfg.Travel.NamohaOpen)
}

// canReach reports whether the dolphin may take the player from its island to island.
func canReach(s *State, c *content.Content, cfg config.Config, island string) bool {
	if island == s.Pos.Island || (islandLocked(cfg, island) && !(island == namohaIsland && questUnlocked(s, c, "namoha"))) { // 4b: the quest opens Namoha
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

// travel takes the dolphin from a crique to the crique of island (research §8).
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
		return refuse("Il vous faut %d %s pour le dauphin.", tr.Fish, Name(c, FishResource))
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
