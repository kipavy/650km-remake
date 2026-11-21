package content

import (
	"errors"
	"fmt"
	"sort"
)

var (
	validSources    = map[string]bool{"retro": true, "wiki": true, "forum": true, "guess": true}
	validVitals     = map[Vital]bool{Faim: true, Soif: true, Hygiene: true, Sante: true, Energie: true}
	validActionKind = map[string]bool{"move": true, "gather": true, "drink": true, "wash": true, "nap": true, "camp_install": true}
	validCategory   = map[string]bool{"book": true, "camp": true, "bidouille": true, "clothing": true, "weapon": true, "shield": true, "tool": true}
	validObjective  = map[string]bool{"own_camp": true, "own_item": true, "own_resource": true, "equipped": true}
)

type validator struct {
	c    *Content
	errs []error
}

func (v *validator) add(file, id, format string, args ...any) {
	v.errs = append(v.errs, fmt.Errorf("%s: %s: %s", file, id, fmt.Sprintf(format, args...)))
}

func (v *validator) source(file, id, src string) {
	if !validSources[src] {
		v.add(file, id, "invalid source %q (want retro, wiki, forum or guess)", src)
	}
}

func (v *validator) isResource(id string) bool { _, ok := v.c.Resources[id]; return ok }
func (v *validator) isItem(id string) bool     { _, ok := v.c.Items[id]; return ok }

func sortedKeys[T any](m map[string]T) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Validate checks every cross-reference and value range, returning all
// problems joined, each formatted as "file: id: problem".
func (c *Content) Validate() error {
	v := &validator{c: c}

	for _, id := range sortedKeys(c.Resources) {
		r := c.Resources[id]
		v.source("resources.yaml", id, r.Source)
		for vital := range r.Eat {
			if !validVitals[vital] {
				v.add("resources.yaml", id, "unknown vital %q", vital)
			}
		}
	}

	for _, id := range sortedKeys(c.Terrains) {
		t := c.Terrains[id]
		v.source("terrains.yaml", id, t.Source)
		for _, a := range t.Actions {
			if _, ok := c.Actions[a]; !ok {
				v.add("terrains.yaml", id, "unknown action %q", a)
			}
		}
	}

	starts := 0
	for _, id := range sortedKeys(c.Islands) {
		is := c.Islands[id]
		file := "islands/" + id + ".yaml"
		v.source(file, id, is.Source)
		if is.Start {
			starts++
		}
		for r := range is.Grid {
			for col, t := range is.Grid[r] {
				if _, ok := c.Terrains[t]; !ok {
					v.add(file, id+" "+CellLabel(r, col), "unknown terrain %q", t)
				}
			}
		}
		g := is.MapGrid
		switch {
		case is.MapImage == "" && g != MapGrid{}:
			v.add(file, id, "map_grid without map_image")
		case is.MapImage != "" && (g.Cell <= 0 || g.Width <= 0 || g.Height <= 0):
			v.add(file, id, "map_image %q needs a map_grid with cell, width and height", is.MapImage)
		case is.MapImage != "" && (g.X < 0 || g.Y < 0 || g.X+9*g.Cell > float64(g.Width)+0.5 || g.Y+9*g.Cell > float64(g.Height)+0.5):
			v.add(file, id, "map_grid %+v outside the %dx%d image", g, g.Width, g.Height)
		}
		for _, label := range sortedKeys(is.Special) {
			if _, _, err := ParseCell(label); err != nil {
				v.add(file, id, "special: %v", err)
			}
			if _, ok := c.Terrains[is.Special[label]]; !ok {
				v.add(file, id+" "+label, "unknown terrain %q", is.Special[label])
			}
		}
	}
	if starts == 0 {
		v.add("islands/*.yaml", "-", "no island has start: true")
	} else if _, _, _, err := c.StartPos(); err != nil {
		v.add("islands/*.yaml", "start", "%v", err)
	}

	for _, id := range sortedKeys(c.Actions) {
		a := c.Actions[id]
		v.source("actions.yaml", id, a.Source)
		if !validActionKind[a.Kind] {
			v.add("actions.yaml", id, "invalid kind %q", a.Kind)
		}
		if a.Energy < 0 || a.Energy > 100 {
			v.add("actions.yaml", id, "energy %d out of range 0..100", a.Energy)
		}
		if a.Min > a.Max {
			v.add("actions.yaml", id, "min %d greater than max %d", a.Min, a.Max)
		}
		if a.Yields != "" && !v.isResource(a.Yields) {
			v.add("actions.yaml", id, "yields unknown resource %q", a.Yields)
		}
		if a.Requires != "" && !v.isResource(a.Requires) && !v.isItem(a.Requires) {
			v.add("actions.yaml", id, "requires unknown item or resource %q", a.Requires)
		}
		if a.Vital != "" && !validVitals[a.Vital] {
			v.add("actions.yaml", id, "unknown vital %q", a.Vital)
		}
	}

	for _, id := range sortedKeys(c.Items) {
		i := c.Items[id]
		v.source("items.yaml", id, i.Source)
		if !validCategory[i.Category] {
			v.add("items.yaml", id, "invalid category %q", i.Category)
		}
	}

	for _, r := range c.Recipes {
		v.source("recipes.yaml", r.Item, r.Source)
		if !v.isItem(r.Item) {
			v.add("recipes.yaml", r.Item, "unknown item %q", r.Item)
		}
		if r.Book != "" {
			if b, ok := c.Items[r.Book]; !ok {
				v.add("recipes.yaml", r.Item, "unknown book %q", r.Book)
			} else if b.Category != "book" {
				v.add("recipes.yaml", r.Item, "%q is not a book", r.Book)
			}
		}
		for _, k := range sortedKeys(r.Needs) {
			if !v.isResource(k) && !v.isItem(k) {
				v.add("recipes.yaml", r.Item, "needs unknown item or resource %q", k)
			}
		}
	}

	for _, l := range c.Levels {
		id := fmt.Sprintf("level %d", l.N)
		v.source("levels.yaml", id, l.Source)
		for _, o := range l.Objectives {
			switch {
			case !validObjective[o.Kind]:
				v.add("levels.yaml", id, "invalid objective kind %q", o.Kind)
			case o.Kind == "own_resource" && !v.isResource(o.Target):
				v.add("levels.yaml", id, "objective targets unknown resource %q", o.Target)
			case (o.Kind == "own_item" || o.Kind == "equipped") && !v.isItem(o.Target):
				v.add("levels.yaml", id, "objective targets unknown item %q", o.Target)
			case o.Kind == "own_camp" && o.Target != "":
				v.add("levels.yaml", id, "own_camp objective must have no target, got %q", o.Target)
			}
		}
	}

	for _, id := range sortedKeys(c.Aptitudes) {
		a := c.Aptitudes[id]
		v.source("aptitudes.yaml", id, a.Source)
		if a.RequiresAptitude != "" {
			if _, ok := c.Aptitudes[a.RequiresAptitude]; !ok {
				v.add("aptitudes.yaml", id, "requires unknown aptitude %q", a.RequiresAptitude)
			}
		}
	}

	return errors.Join(v.errs...)
}
