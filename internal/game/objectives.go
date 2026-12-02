package game

import (
	"encoding/binary"
	"hash/fnv"
	"log"
	"math"
	"math/rand"
	"slices"
	"sort"

	"km650/internal/content"
)

// Generator of the objectives of the levels beyond the data (research §6, all values guess).
const (
	resourceChance = 0.7
	killChance     = 0.2
	craftChance    = 0.3
	vitalChance    = 0.1
	apChance       = 0.2
	apPerLevel     = 15
	minObjectives  = 2
	maxObjectives  = 6
	minAPAnimals   = 3 // AP objectives only where that many AP-giving animals are huntable
	// VitalObjectivePercent is the value a vital objective asks for (guess).
	VitalObjectivePercent = 80
)

type baseResource struct {
	id string
	k  int // amount per level
}

// baseResources are the resources a generated objective may ask for.
var baseResources = []baseResource{
	{"bois", 40}, {"feuille", 40}, {"pierre", 40}, {"tole", 40}, {"silex", 40}, {"os", 40},
	{"fruits_et_legumes", 40}, {"viande", 40}, {"poisson", 40}, {"coquillage", 120}, {"tissu", 120},
}

var objectiveVitals = []content.Vital{content.Faim, content.Soif, content.Hygiene, content.Sante}

// HasLevelData reports whether data/levels.yaml lists level n.
func HasLevelData(c *content.Content, n int) bool {
	_, ok := findLevel(c, n)
	return ok
}

// GeneratedLevel reports whether the objectives of level n are generated: n lies beyond the levels of the data.
func GeneratedLevel(c *content.Content, n int) bool {
	if len(c.Levels) == 0 || HasLevelData(c, n) {
		return false
	}
	top := 0
	for _, l := range c.Levels {
		top = max(top, l.N)
	}
	return n > top
}

// HasLevel reports whether level n exists, from the data or generated.
func HasLevel(c *content.Content, n int) bool { return HasLevelData(c, n) || GeneratedLevel(c, n) }

// ensureObjectives stores the generated objectives of the current level when it lies beyond the
// data, keeping those already stored for it, and drops stored objectives otherwise.
func ensureObjectives(s *State, c *content.Content) {
	if !GeneratedLevel(c, s.Level) {
		s.Objectives, s.ObjectivesLevel, s.ObjectivesIsland = nil, 0, ""
		return
	}
	if s.ObjectivesLevel == s.Level && len(s.Objectives) > 0 {
		island := s.ObjectivesIsland
		if island == "" { // saves from before the island was stored
			island = s.Pos.Island
		}
		if !slices.ContainsFunc(s.Objectives, func(o content.Objective) bool { return !objectiveValid(c, island, s.Level, o) }) {
			s.ObjectivesIsland = island
			return
		}
		log.Printf("repair: generated objectives %v cannot be met on %s, regenerated", s.Objectives, island)
	}
	s.Objectives = generateObjectives(s, c, s.Level)
	s.ObjectivesLevel = s.Level
	s.ObjectivesIsland = s.Pos.Island
}

// objectiveValid reports whether a generated objective of level n drawn for island can still be
// met: known targets, kills huntable on island, AP only where enough AP-giving animals live.
func objectiveValid(c *content.Content, island string, n int, o content.Objective) bool {
	switch o.Kind {
	case "own_resource", "own_item":
		_, res := c.Resources[o.Target]
		_, item := c.Items[o.Target]
		return res || item
	case "kill":
		return slices.Contains(islandAnimals(c, island, n), o.Target)
	case "ap":
		return apAllowed(c, island, n)
	case "vital":
		return slices.Contains(objectiveVitals, content.Vital(o.Target))
	}
	return false
}

// levelRNG draws the objectives of level n from the player's seed, so they do not depend on the request.
func levelRNG(s *State, n int) *rand.Rand {
	if s.Seed == 0 {
		s.Seed = playerSeed(s)
	}
	h := fnv.New64a()
	var b [16]byte
	binary.LittleEndian.PutUint64(b[:8], uint64(s.Seed))
	binary.LittleEndian.PutUint64(b[8:], uint64(n))
	h.Write(b[:])
	return rand.New(rand.NewSource(int64(h.Sum64())))
}

// around returns round(base × U(0.8, 1.2)).
func around(r *rand.Rand, base int) int {
	return int(math.Round(float64(base) * (0.8 + 0.4*r.Float64())))
}

// generateObjectives draws 2 to 6 objectives for level n. Every category is drawn independently;
// resources are amounts to gather during the level; crafts, kills and AP add to the current stock, kills and AP. Books are never asked.
func generateObjectives(s *State, c *content.Content, n int) []content.Objective {
	r := levelRNG(s, n)
	var bases []baseResource
	for _, b := range baseResources {
		if _, ok := c.Resources[b.id]; ok {
			bases = append(bases, b)
		}
	}
	animals := islandAnimals(c, s.Pos.Island, n)
	crafts := craftables(s, c)

	var out []content.Objective
	used := map[string]bool{}
	addResource := func(b baseResource) {
		used[b.id] = true
		out = append(out, content.Objective{Kind: "own_resource", Target: b.id, Count: max(around(r, b.k*n), 1)}) // to gather during the level (addGathered)
	}
	pickRes, pickKill, pickCraft, pickVital, pickAP := r.Float64() < resourceChance, r.Float64() < killChance,
		r.Float64() < craftChance, r.Float64() < vitalChance, r.Float64() < apChance
	order := r.Perm(len(bases))
	if pickRes {
		for _, i := range order[:min(1+r.Intn(4), len(order))] {
			addResource(bases[i])
		}
	}
	if pickKill && len(animals) > 0 {
		a := animals[r.Intn(len(animals))]
		out = append(out, content.Objective{Kind: "kill", Target: a, Count: s.Kills[a] + 1 + r.Intn(1+n/10)})
	}
	if pickCraft && len(crafts) > 0 {
		for _, i := range r.Perm(len(crafts))[:min(1+r.Intn(3), len(crafts))] {
			id := crafts[i]
			if used[id] {
				continue
			}
			used[id] = true
			// own_item even for a crafted resource: crafting does not count as gathering (addGathered)
			out = append(out, content.Objective{Kind: "own_item", Target: id, Count: s.Inventory[id] + 1})
		}
	}
	addVital := func() {
		v := objectiveVitals[r.Intn(len(objectiveVitals))]
		out = append(out, content.Objective{Kind: "vital", Target: string(v), Count: VitalObjectivePercent})
	}
	addAP := func() {
		out = append(out, content.Objective{Kind: "ap", Count: s.AP + max(around(r, apPerLevel*n), 1)})
	}
	if pickVital {
		addVital()
	}
	apOK := apAllowed(c, s.Pos.Island, n)
	if pickAP && apOK {
		addAP()
	} else if pickAP {
		// too few AP-giving animals here: a resource instead
		for _, i := range order {
			if !used[bases[i].id] {
				addResource(bases[i])
				break
			}
		}
	}
	// top up to the minimum with unused base resources, then AP and a vital
	for _, i := range order {
		if len(out) >= minObjectives {
			break
		}
		if !used[bases[i].id] {
			addResource(bases[i])
		}
	}
	if len(out) < minObjectives && !pickAP && apOK {
		addAP()
	}
	if len(out) < minObjectives && !pickVital {
		addVital()
	}
	for _, v := range objectiveVitals { // no AP and no resource to ask for
		if len(out) >= minObjectives {
			break
		}
		if !slices.ContainsFunc(out, func(o content.Objective) bool { return o.Kind == "vital" && o.Target == string(v) }) {
			out = append(out, content.Objective{Kind: "vital", Target: string(v), Count: VitalObjectivePercent})
		}
	}
	if len(out) > maxObjectives {
		keep := r.Perm(len(out))[:maxObjectives]
		sort.Ints(keep)
		trimmed := make([]content.Objective, len(keep))
		for i, k := range keep {
			trimmed[i] = out[k]
		}
		out = trimmed
	}
	return out
}

// apAnimals lists the AP-giving animals of level <= n huntable on island, sorted.
func apAnimals(c *content.Content, island string, n int) []string {
	var out []string
	for _, id := range islandAnimals(c, island, n) {
		if c.Animals[id].AP > 0 {
			out = append(out, id)
		}
	}
	return out
}

// apAllowed reports whether an AP objective can be drawn at level n on island.
func apAllowed(c *content.Content, island string, n int) bool {
	return len(apAnimals(c, island, n)) >= minAPAnimals
}

// huntableOn reports whether a can be hunted on t: land animals with « Chasser », marine ones
// with its marine variant.
func huntableOn(c *content.Content, t content.Terrain, a content.Animal) bool {
	for _, id := range t.Actions {
		if k := c.Actions[id].Kind; (k == "hunt" && !a.Marine) || (k == "hunt_marine" && a.Marine) {
			return true
		}
	}
	return false
}

// islandAnimals lists the animals of level <= n huntable on island, sorted.
func islandAnimals(c *content.Content, island string, n int) []string {
	set := map[string]bool{}
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			t, ok := terrainAt(c, Pos{Island: island, Row: row, Col: col})
			if !ok {
				continue
			}
			for _, id := range t.Animals {
				if a, ok := c.Animals[id]; ok && a.Level <= n && huntableOn(c, t, a) {
					set[id] = true
				}
			}
		}
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// craftables lists the non-book products of the recipes whose book the player owns, sorted, that the player can really
// get: a camp element must be offered by Build (buildable), anything else must be made by Craft (canMake: every
// ingredient a resource or an item with a recipe whose book is owned). Book-less recipes are left out.
func craftables(s *State, c *content.Content) []string {
	set := map[string]bool{}
	for _, rc := range c.Recipes {
		if rc.Book == "" || s.Inventory[rc.Book] <= 0 || isBook(c, rc.Item) {
			continue
		}
		_, res := c.Resources[rc.Item]
		_, item := c.Items[rc.Item]
		if !res && !item {
			continue
		}
		if isMonument(c, rc.Item) { // needs devotion points, never a level objective (guess, plan 4c)
			continue
		}
		if c.Items[rc.Item].Category == "camp" {
			if buildable(s, c, rc.Item) && canMakeNeeds(s, c, rc, 0) {
				set[rc.Item] = true
			}
		} else if canMake(s, c, rc.Item, 0) {
			set[rc.Item] = true
		}
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// canMake reports whether Craft can make item from raw resources alone, building the intermediates on the way.
func canMake(s *State, c *content.Content, item string, depth int) bool {
	rec, ok := recipeOf(c, item)
	if !ok || c.Items[item].Category == "camp" || !owns(s, rec.Book) || depth > maxIntermediateDepth {
		return false
	}
	return canMakeNeeds(s, c, rec, depth)
}

func canMakeNeeds(s *State, c *content.Content, rec content.Recipe, depth int) bool {
	for id := range rec.Needs {
		if _, res := c.Resources[id]; !res && !canMake(s, c, id, depth+1) {
			return false
		}
	}
	return true
}
