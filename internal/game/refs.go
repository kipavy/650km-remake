package game

import (
	"slices"

	"km650/internal/content"
)

// Kinds of content ids a state refers to.
const (
	RefObject   = "objet" // item or resource
	RefIsland   = "île"
	RefAptitude = "aptitude"
	RefDisease  = "maladie"
	RefAnimal   = "animal"
)

// Ref is a content id a stored state refers to.
type Ref struct{ Kind, ID string }

// ReferencedIDs lists, sorted by kind then id and without duplicates, the content ids s refers to. A content reload
// that drops one of them is refused. A plan that adds a State field holding an id adds it here.
func ReferencedIDs(s *State) []Ref {
	seen := map[Ref]bool{}
	add := func(kind, id string) {
		if id != "" {
			seen[Ref{kind, id}] = true
		}
	}
	for id := range s.Inventory {
		add(RefObject, id)
	}
	for _, id := range s.Equipped {
		add(RefObject, id)
	}
	for id := range s.Wear {
		add(RefObject, id)
	}
	for _, t := range s.Traps {
		add(RefObject, t.Item)
		add(RefIsland, t.Island)
	}
	for _, b := range s.Buffs {
		add(RefObject, b.Item)
	}
	add(RefIsland, s.Pos.Island)
	add(RefIsland, s.Start.Island)
	if s.Camp != nil {
		add(RefIsland, s.Camp.Island)
	}
	for id := range s.Aptitudes {
		add(RefAptitude, id)
	}
	if s.Disease != nil {
		add(RefDisease, s.Disease.ID)
	}
	for id := range s.Kills {
		add(RefAnimal, id)
	}
	out := make([]Ref, 0, len(seen))
	for r := range seen {
		out = append(out, r)
	}
	slices.SortFunc(out, func(a, b Ref) int {
		if a.Kind != b.Kind {
			if a.Kind < b.Kind {
				return -1
			}
			return 1
		}
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	return out
}

// RefExists reports whether c defines r.
func RefExists(c *content.Content, r Ref) bool {
	var ok bool
	switch r.Kind {
	case RefObject:
		_, ok = c.Items[r.ID]
		if !ok {
			_, ok = c.Resources[r.ID]
		}
	case RefIsland:
		_, ok = c.Islands[r.ID]
	case RefAptitude:
		_, ok = c.Aptitudes[r.ID]
	case RefDisease:
		_, ok = c.Diseases[r.ID]
	case RefAnimal:
		_, ok = c.Animals[r.ID]
	}
	return ok
}
