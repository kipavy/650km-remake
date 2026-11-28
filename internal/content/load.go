package content

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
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
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil && !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func indexBy[T any](file string, list []T, id func(T) string, errs *[]error) map[string]T {
	m := make(map[string]T, len(list))
	for i, v := range list {
		k := id(v)
		switch _, dup := m[k]; {
		case k == "":
			*errs = append(*errs, fmt.Errorf("%s: #%d: empty id", file, i))
		case dup:
			*errs = append(*errs, fmt.Errorf("%s: %s: duplicate id", file, k))
		default:
			m[k] = v
		}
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
		animals   []Animal
		diseases  []Disease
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
	add("animals.yaml", &animals)
	add("diseases.yaml", &diseases)
	if err := readYAML(dir, "shop.yaml", &c.Shop); err != nil && !errors.Is(err, fs.ErrNotExist) {
		errs = append(errs, err)
	}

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
		switch _, dup := c.Islands[is.ID]; {
		case is.ID == "":
			errs = append(errs, fmt.Errorf("%s: #0: empty id", name))
		case dup:
			errs = append(errs, fmt.Errorf("%s: %s: duplicate id", name, is.ID))
		default:
			c.Islands[is.ID] = is
		}
	}

	c.Resources = indexBy("resources.yaml", resources, func(r Resource) string { return r.ID }, &errs)
	c.Terrains = indexBy("terrains.yaml", terrains, func(t Terrain) string { return t.ID }, &errs)
	c.Actions = indexBy("actions.yaml", actions, func(a Action) string { return a.ID }, &errs)
	c.Items = indexBy("items.yaml", items, func(i Item) string { return i.ID }, &errs)
	c.Aptitudes = indexBy("aptitudes.yaml", aptitudes, func(a Aptitude) string { return a.ID }, &errs)
	c.Animals = indexBy("animals.yaml", animals, func(a Animal) string { return a.ID }, &errs)
	c.Diseases = indexBy("diseases.yaml", diseases, func(d Disease) string { return d.ID }, &errs)
	errs = append(errs, loadWorld(dir, c)...)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return c, nil
}
