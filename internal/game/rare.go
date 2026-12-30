package game

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// The rare items of the official help (forum:45440): chariot vide, clé magique, trèfle à quatre feuilles, compteur
// kilométrique portatif, and the ten days of the hache de bûcheron and of the pioche de mineur (wiki).

// cartItem is taken by « Charger le chariot de TOUT votre campement ».
const cartItem = "chariot_vide"

const unloadCartID = "vider_le_chariot"

// moveCost is the energy of a move, 1 with a compteur kilométrique portatif (« Ils ne coûtent qu'1% d'énergie »).
func moveCost(s *State, base int) int {
	for _, b := range s.Buffs {
		if b.MoveEnergy > 0 {
			base = min(base, b.MoveEnergy)
		}
	}
	return base
}

// loadCart puts the whole camp on the cart: its elements stay with the player, its fire goes out.
func loadCart(s *State, act content.Action, res *Result) error {
	if s.Inventory[act.Requires] <= 0 || !atCamp(s) {
		return refuse("Cette action n'est pas possible ici.")
	}
	if s.Inventory[act.Requires]--; s.Inventory[act.Requires] <= 0 {
		delete(s.Inventory, act.Requires)
	}
	s.Vitals[content.Energie] -= act.Energy
	s.Camp, s.CartLoaded, s.FireUntil = nil, true, time.Time{}
	res.Messages = append(res.Messages, "Tout votre campement est dans le chariot. Il ne reste plus qu'à lui trouver une nouvelle place.")
	return nil
}

func unloadCart(s *State, c *content.Content, act content.Action, res *Result) error {
	if t, _ := playerTerrain(s, c, s.Pos); !s.CartLoaded || !t.CampAllowed {
		return refuse("Impossible d'installer un campement ici.")
	}
	s.Vitals[content.Energie] -= act.Energy
	p := s.Pos
	s.Camp, s.CartLoaded = &p, false
	res.Messages = append(res.Messages, "Votre campement est installé.")
	return nil
}

// openChest spends a clé magique on one of the treasures of forum:47769 (« des trouvailles précieuses, des pommes
// bleues, des cafés chauds… »): first a kind of treasure, common or exceptional, then one item of it (guess: the news
// gives no chance).
func openChest(s *State, c *content.Content, cfg config.Config, r RNG, act content.Action, res *Result) error {
	if s.Inventory[act.Requires] <= 0 {
		return refuse("Il vous manque un objet nécessaire.")
	}
	if s.Inventory[act.Requires]--; s.Inventory[act.Requires] <= 0 {
		delete(s.Inventory, act.Requires)
	}
	s.Vitals[content.Energie] -= act.Energy
	var precious []string
	for id, it := range c.Items {
		if it.Rarity == content.Precieux {
			precious = append(precious, id)
		}
	}
	slices.Sort(precious)
	pool, n := act.Items, 1 // the exceptional ones
	switch k := r.Intn(4); {
	case k < 2 && len(precious) > 0:
		pool = precious
	case k == 2:
		pool, n = []string{"pomme_bleue", "cafe_chaud"}, 5
	}
	res.Messages = append(res.Messages, "La clé magique tourne dans la serrure du coffre.")
	giveFound(s, c, res, pool[r.Intn(len(pool))], n)
	return nil
}

// cloverObjectives takes 15 % off the resources asked by the level where a trèfle was used (rounded up).
func cloverObjectives(s *State, objs []content.Objective) []content.Objective {
	if s.CloverLevel == 0 || s.CloverLevel != s.Level {
		return objs
	}
	out := slices.Clone(objs)
	for i, o := range out {
		if o.Kind == "own_resource" {
			out[i].Count = (o.Count*85 + 99) / 100
		}
	}
	return out
}

func useClover(s *State, c *content.Content) error {
	if s.CloverLevel == s.Level {
		return refuse("Un trèfle réduit déjà vos objectifs de ce niveau.")
	}
	objs, _ := levelObjectives(s, c)
	if !slices.ContainsFunc(objs, func(o content.Objective) bool { return o.Kind == "own_resource" }) {
		return refuse("Votre objectif en cours ne demande aucune ressource.")
	}
	s.CloverLevel = s.Level
	return nil
}

// useTool starts the days of a tool that wears out, at its first use (guess: the original counted from its equipment).
func useTool(s *State, c *content.Content, cfg config.Config, id string, now time.Time) {
	days := c.Items[id].ToolDays
	if _, running := s.Tools[id]; days <= 0 || running || s.Inventory[id] <= 0 {
		return
	}
	if s.Tools == nil {
		s.Tools = map[string]time.Time{}
	}
	s.Tools[id] = now.Add(time.Duration(float64(days*24) * float64(time.Hour) / timeMult(cfg)))
}

// wearTools takes away the tools whose days are over.
func wearTools(s *State, c *content.Content, now time.Time) {
	for _, id := range sortedKeysOf(s.Tools) {
		if s.Inventory[id] > 0 && now.Before(s.Tools[id]) {
			continue
		}
		if s.Inventory[id] > 0 {
			if s.Inventory[id]--; s.Inventory[id] <= 0 {
				delete(s.Inventory, id)
			}
			appendLog(s, fmt.Sprintf("Votre %s est hors d'usage.", strings.ToLower(Name(c, id))))
		}
		delete(s.Tools, id)
	}
}

func sortedKeysOf(m map[string]time.Time) []string {
	out := make([]string, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// ToolDaysLeft is the time left to a tool in use, in days rounded up, 0 when it has not been used yet.
func ToolDaysLeft(s *State, id string, now time.Time) int {
	until, ok := s.Tools[id]
	if !ok || !now.Before(until) {
		return 0
	}
	return int((until.Sub(now) + 24*time.Hour - 1) / (24 * time.Hour))
}
