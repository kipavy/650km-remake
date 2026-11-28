// Command extract-wiki turns the archived wiki pages into data/*.yaml.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"km650/internal/content"
	"km650/internal/extract"
)

func main() {
	wiki := flag.String("wiki", "sources/wiki/pages/Main", "directory of the wiki pages (*.wiki)")
	out := flag.String("out", "data", "output directory")
	flag.Parse()
	if err := run(*wiki, *out); err != nil {
		fmt.Fprintln(os.Stderr, "extract-wiki:", err)
		os.Exit(1)
	}
}

func run(wiki, out string) error {
	b, log, err := extract.Extract(wiki)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(out, "islands"), 0o755); err != nil {
		return err
	}
	files := map[string]any{
		"resources.yaml": b.Resources,
		"terrains.yaml":  b.Terrains,
		"actions.yaml":   b.Actions,
		"items.yaml":     b.Items,
		"recipes.yaml":   b.Recipes,
		"levels.yaml":    b.Levels,
		"aptitudes.yaml": b.Aptitudes,
		"animals.yaml":   b.Animals,
		"diseases.yaml":  b.Diseases,
	}
	for name, v := range b.Files { // the living world (plan 4): events.yaml, ruins/<île>.yaml...
		if _, dup := files[name]; dup || filepath.IsAbs(name) || !filepath.IsLocal(name) {
			return fmt.Errorf("extract: bad world file name %q", name)
		}
		files[name] = v
	}
	for name, v := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(out, name)), 0o755); err != nil {
			return err
		}
		if err := write(filepath.Join(out, name), v); err != nil {
			return err
		}
	}
	for _, is := range b.Islands {
		if err := writeIsland(filepath.Join(out, "islands", is.ID+".yaml"), is); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(out, "extract-log.md"), []byte(log.Markdown()), 0o644); err != nil {
		return err
	}
	if _, err := content.Load(out); err != nil {
		return fmt.Errorf("generated data does not load: %w", err)
	}
	fmt.Printf("resources %d, terrains %d, islands %d, actions %d, items %d, recipes %d, levels %d, aptitudes %d, animals %d, diseases %d\n",
		len(b.Resources), len(b.Terrains), len(b.Islands), len(b.Actions), len(b.Items), len(b.Recipes), len(b.Levels), len(b.Aptitudes), len(b.Animals), len(b.Diseases))
	return nil
}

func write(path string, v any) error {
	var node yaml.Node
	if err := node.Encode(v); err != nil {
		return err
	}
	return save(path, &node)
}

// writeIsland writes the grid one row per line.
func writeIsland(path string, is content.Island) error {
	var node yaml.Node
	if err := node.Encode(is); err != nil {
		return err
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == "grid" {
			for _, row := range node.Content[i+1].Content {
				row.Style = yaml.FlowStyle
			}
		}
	}
	return save(path, &node)
}

func save(path string, node *yaml.Node) error {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(node); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
