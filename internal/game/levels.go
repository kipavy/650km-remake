package game

import (
	"fmt"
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

// Progress reports the objectives of the current level, in data order.
func Progress(s *State, c *content.Content) []ObjectiveProgress {
	lvl, ok := findLevel(c, s.Level)
	if !ok {
		return nil
	}
	out := make([]ObjectiveProgress, 0, len(lvl.Objectives))
	for _, o := range lvl.Objectives {
		have, need := 0, max(o.Count, 1)
		switch o.Kind {
		case "own_camp":
			if s.Camp != nil {
				have = 1
			}
		case "own_item", "own_resource":
			have = s.Inventory[o.Target]
		case "kill":
			have = s.Kills[o.Target]
		case "equipped":
			for _, id := range s.Equipped {
				if id == o.Target {
					have = 1
					break
				}
			}
		}
		out = append(out, ObjectiveProgress{Objective: o, Have: have, Done: have >= need})
	}
	return out
}

// LevelUp advances the clocks and passes to the next level when every objective is done and the
// next level exists. A refusal leaves s untouched.
func LevelUp(s *State, c *content.Content, cfg config.Config, now time.Time) error {
	return commit(s, c, cfg, now, func(s *State) error { return levelUp(s, c) })
}

func levelUp(s *State, c *content.Content) error {
	ps := Progress(s, c)
	if ps == nil {
		return refuse("Niveau suivant indisponible.")
	}
	if _, ok := findLevel(c, s.Level+1); !ok {
		return refuse("Niveau suivant indisponible.")
	}
	for _, p := range ps {
		if !p.Done {
			return refuse("Les objectifs du niveau ne sont pas atteints.")
		}
	}
	s.Level++
	s.AptitudePoints += AptitudePointsPerLevel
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
