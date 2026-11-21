package content

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

func readYAML(dir, name string, out any) error {
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if err := yaml.Unmarshal(b, out); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func indexBy[T any](list []T, id func(T) string) map[string]T {
	m := make(map[string]T, len(list))
	for _, v := range list {
		m[id(v)] = v
	}
	return m
}

// Load reads every content file under dir and validates the result.
func Load(dir string) (*Content, error) {
	var (
		resources []Resource
		terrains  []Terrain
		actions   []Action
		items     []Item
		aptitudes []Aptitude
		errs      []error
	)
	c := &Content{Islands: map[string]Island{}}
	add := func(name string, out any) {
		if err := readYAML(dir, name, out); err != nil {
			errs = append(errs, err)
		}
	}
	add("resources.yaml", &resources)
	add("terrains.yaml", &terrains)
	add("actions.yaml", &actions)
	add("items.yaml", &items)
	add("recipes.yaml", &c.Recipes)
	add("levels.yaml", &c.Levels)
	add("aptitudes.yaml", &aptitudes)

	files, err := filepath.Glob(filepath.Join(dir, "islands", "*.yaml"))
	if err != nil {
		errs = append(errs, err)
	}
	sort.Strings(files)
	if len(files) == 0 {
		errs = append(errs, errors.New("islands/*.yaml: no island file found"))
	}
	for _, f := range files {
		name := "islands/" + filepath.Base(f)
		var is Island
		if err := readYAML(dir, name, &is); err != nil {
			errs = append(errs, err)
			continue
		}
		c.Islands[is.ID] = is
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	c.Resources = indexBy(resources, func(r Resource) string { return r.ID })
	c.Terrains = indexBy(terrains, func(t Terrain) string { return t.ID })
	c.Actions = indexBy(actions, func(a Action) string { return a.ID })
	c.Items = indexBy(items, func(i Item) string { return i.ID })
	c.Aptitudes = indexBy(aptitudes, func(a Aptitude) string { return a.ID })
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return c, nil
}
