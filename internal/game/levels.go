package game

import (
	"fmt"
	"log"
	"slices"
	"sort"
	"strings"
	"time"

	"km650/internal/config"
	"km650/internal/content"
)

// AptitudePointsPerLevel is granted on each level-up.
const AptitudePointsPerLevel = 6

type ObjectiveProgress struct {
	Objective content.Objective
	Have      int
	Done      bool
}

func findLevel(c *content.Content, n int) (content.Level, bool) {
	for _, l := range c.Levels {
		if l.N == n {
			return l, true
		}
	}
	return content.Level{}, false
}

// levelObjectives returns the objectives of the current level: from the data, or generated and stored in s.
func levelObjectives(s *State, c *content.Content) ([]content.Objective, bool) {
	if lvl, ok := findLevel(c, s.Level); ok {
		return journalObjectives(s, lvl.Objectives), true // Journal des Anciens (4c)
	}
	ensureObjectives(s, c)
	return journalObjectives(s, s.Objectives), s.ObjectivesLevel == s.Level && len(s.Objectives) > 0
}

// Progress reports the objectives of the current level, in data (or generation) order. Beyond the
// data it stores the generated objectives in s when they are missing.
func Progress(s *State, c *content.Content) []ObjectiveProgress {
	objs, ok := levelObjectives(s, c)
	if !ok {
		return nil
	}
	out := make([]ObjectiveProgress, 0, len(objs))
	for _, o := range objs {
		have, need := 0, max(o.Count, 1)
		switch o.Kind {
		case "own_camp":
			if s.Camp != nil {
				have = 1
			}
		case "own_item":
			have = s.Inventory[o.Target]
		case "own_resource":
			have = gathered(s, o.Target)
		case "kill":
			have = s.Kills[o.Target]
		case "ap":
			have = s.AP
		case "vital":
			have = s.Vitals[content.Vital(o.Target)]
		case "equipped":
			for _, id := range s.Equipped {
				if id == o.Target && s.Inventory[id] > 0 {
					have = 1
					break
				}
			}
		}
		out = append(out, ObjectiveProgress{Objective: o, Have: have, Done: have >= need})
	}
	return out
}

// A resource objective counts the units gathered since the level began, not the stock: at retro « Niveau 10 » the
// autonomous player owned 115 tôle while the objective still asked « tôle 95 », and every resource objective went down
// by exactly each « Vous récupérez N unités de … » until it disappeared (joueur, log.jsonl). Only the gains of actions
// count (gathering, fishing, traps, hunting loot); crafting, trades, purchases, quests, tickets and random finds do not
// (guess: never observed either way). The counter starts at 0 on each level (guess: the retro « Niveau 10 » started
// at « fruits et légumes 91, tôle 95, os 86 » for targets of 100, so some earlier gathering carries over by a rule not
// yet understood).

// addGathered counts q units of id gained by an action towards the resource objectives of the current level.
func addGathered(s *State, id string, q int) {
	if q <= 0 {
		return
	}
	if s.GatheredLevel != s.Level {
		s.Gathered, s.GatheredLevel = nil, s.Level
	}
	if s.Gathered == nil {
		s.Gathered = map[string]int{}
	}
	s.Gathered[id] += q
}

// gathered is the amount of id gathered since the current level began.
func gathered(s *State, id string) int {
	if s.GatheredLevel != s.Level {
		return 0
	}
	return s.Gathered[id]
}

// migrateGathered starts the counter of a save from before it (or whose counter belongs to another level). The stock
// of each resource asked by the level, capped at the objective, is taken as already gathered, so the progress shown
// stays what it was under the former stock rule and the player loses nothing; gathering adds from there. Stored
// generated objectives were drawn as stock + amount: they keep that count (the seed covers the stock part), and their
// craft objectives on a resource become own_item, since crafting does not feed the counter. It runs before
// ensureObjectives, which it calls, so objectives drawn afresh under the new rule are not seeded.
func migrateGathered(s *State, c *content.Content) {
	if s.GatheredLevel == s.Level {
		ensureObjectives(s, c)
		return
	}
	stored := GeneratedLevel(c, s.Level) && s.ObjectivesLevel == s.Level && len(s.Objectives) > 0
	if stored {
		for i, o := range s.Objectives {
			if o.Kind == "own_resource" && !slices.ContainsFunc(baseResources, func(b baseResource) bool { return b.id == o.Target }) {
				s.Objectives[i].Kind = "own_item"
			}
		}
	}
	before := slices.Clone(s.Objectives)
	ensureObjectives(s, c)
	s.Gathered, s.GatheredLevel = nil, s.Level
	if !HasLevelData(c, s.Level) && !(stored && slices.Equal(before, s.Objectives)) {
		return
	}
	objs, _ := levelObjectives(s, c)
	for _, o := range objs {
		if o.Kind != "own_resource" {
			continue
		}
		if q := min(s.Inventory[o.Target], max(o.Count, 1)); q > 0 {
			if s.Gathered == nil {
				s.Gathered = map[string]int{}
			}
			s.Gathered[o.Target] = max(s.Gathered[o.Target], q)
		}
	}
	log.Printf("repair: gathering counter started for level %d: %v", s.Level, s.Gathered)
}

// LevelUp advances the clocks and passes to the next level when every objective is done and the
// next level exists (from the data or generated, drawn on entry). Resources are kept (guess, §6). A refusal leaves s untouched.
func LevelUp(s *State, c *content.Content, cfg config.Config, now time.Time) error {
	return commit(s, c, cfg, now, func(s *State) error { return levelUp(s, c) })
}

func levelUp(s *State, c *content.Content) error {
	ps := Progress(s, c)
	if ps == nil {
		return refuse("Niveau suivant indisponible.")
	}
	if !HasLevel(c, s.Level+1) {
		return refuse("Niveau suivant indisponible.")
	}
	for _, p := range ps {
		if !p.Done {
			return refuse("Les objectifs du niveau ne sont pas atteints.")
		}
	}
	s.Level++
	s.Gathered, s.GatheredLevel = nil, s.Level // every level counts its gathering from 0 (guess, see addGathered)
	s.AptitudePoints += AptitudePointsPerLevel
	ensureObjectives(s, c)
	return nil
}

// Allocate advances the clocks and spends pts aptitude points on apt. A refusal leaves s untouched.
func Allocate(s *State, c *content.Content, cfg config.Config, apt string, pts int, now time.Time) error {
	return commit(s, c, cfg, now, func(s *State) error { return allocate(s, c, apt, pts) })
}

func allocate(s *State, c *content.Content, apt string, pts int) error {
	a, ok := c.Aptitudes[apt]
	switch {
	case !ok:
		return refuse("Aptitude inconnue.")
	case a.Ancient:
		return refuse("Seule une idole des Anciens fait progresser cette aptitude.")
	case pts < 1:
		return refuse("Nombre de points invalide.")
	case pts > s.AptitudePoints:
		return refuse("Vous n'avez pas assez de points d'aptitude.")
	case s.Aptitudes[apt]+pts > a.Max:
		return refuse("Cette aptitude ne peut pas dépasser %d.", a.Max)
	}
	var missing []string
	for _, p := range Prerequisites(c, apt) {
		if s.Aptitudes[p.ID] < p.Points {
			missing = append(missing, p.String())
		}
	}
	if len(missing) > 0 {
		return refuse("Prérequis manquant : %s.", strings.Join(missing, ", "))
	}
	if s.Aptitudes == nil {
		s.Aptitudes = map[string]int{}
	}
	s.Aptitudes[apt] += pts
	s.AptitudePoints -= pts
	return nil
}

func aptitudeName(c *content.Content, id string) string {
	if a, ok := c.Aptitudes[id]; ok && a.Name != "" {
		return a.Name
	}
	return id
}

// Prereq is one prerequisite of an aptitude: Points in aptitude ID.
type Prereq struct {
	ID, Name string
	Points   int
}

func (p Prereq) String() string { return fmt.Sprintf("%d points en %s", p.Points, p.Name) }

// Prerequisites lists every prerequisite of apt, sorted by name; all are required.
func Prerequisites(c *content.Content, apt string) []Prereq {
	var out []Prereq
	for id, pts := range c.Aptitudes[apt].Requires {
		out = append(out, Prereq{ID: id, Name: aptitudeName(c, id), Points: pts})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].ID < out[j].ID
	})
	return out
}
