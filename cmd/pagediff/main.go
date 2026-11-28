// Command pagediff compares the structure (tags, ids, classes) of our game pages with the captures of the retro and
// writes a Markdown report. It never copies the text of a page: the captures hold personal data (§19).
//
//	go run ./cmd/pagediff > docs/pagediff.md
//	go run ./cmd/pagediff -strict           # status 1 when a page marked seuil: 1.0 lacks ids
//	go run ./cmd/pagediff -seed relecture.db # a database with the fixture player, for a local instance
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/store"
)

// Config is pages.yaml.
type Config struct {
	Exclude []struct {
		Selector string `yaml:"selector"`
		Ref      string `yaml:"ref"`
	} `yaml:"exclude"`
	// Admis are capture ids we decided not to have (a sourced decision, not §19): they do not count in the score and
	// are listed apart.
	Admis []struct {
		ID  string `yaml:"id"`
		Ref string `yaml:"ref"`
	} `yaml:"admis"`
	Pages []PageDef `yaml:"pages"`
}

// PageDef maps one of our pages to its capture and the fixture state it needs.
type PageDef struct {
	Name    string  `yaml:"name"`
	Path    string  `yaml:"path"`
	Capture string  `yaml:"capture"`
	State   string  `yaml:"state"`
	Seuil   float64 `yaml:"seuil"` // 1.0: every id of the capture must be ours (-strict); 0: informative
	Note    string  `yaml:"note"`
}

func loadConfig(path string) (Config, []Selector, error) {
	var cfg Config
	b, err := os.ReadFile(path)
	if err != nil {
		return cfg, nil, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return cfg, nil, fmt.Errorf("%s: %w", path, err)
	}
	var sels []Selector
	for _, e := range cfg.Exclude {
		s, err := ParseSelector(e.Selector)
		if err != nil {
			return cfg, nil, err
		}
		sels = append(sels, s)
	}
	return cfg, sels, nil
}

// Result is the comparison of one page.
type Result struct {
	Page PageDef
	Diff Diff
	Err  error
}

// comparePages renders every page of cfg on the fixture and diffs it against its capture (paths relative to root).
func comparePages(f *fixture, cfg Config, sels []Selector, root string) []Result {
	var out []Result
	for _, p := range cfg.Pages {
		r := Result{Page: p}
		raw, err := os.ReadFile(filepath.Join(root, p.Capture))
		if err != nil {
			r.Err = err
			out = append(out, r)
			continue
		}
		capture, err := Normalize(strings.NewReader(DecodeISO885915(raw)), sels)
		for i := range capture {
			for _, a := range cfg.Admis {
				if capture[i].ID == a.ID {
					capture[i].ID = "" // its subtree still counts
				}
			}
		}
		if err == nil {
			var ours string
			if ours, err = f.page(p.Path, p.State); err == nil {
				var mine []Element
				if mine, err = Normalize(strings.NewReader(ours), sels); err == nil {
					r.Diff = Compare(capture, mine)
				}
			}
		}
		r.Err = err
		out = append(out, r)
	}
	return out
}

// Report renders the Markdown report: one score line per page, then the details. Only tags, ids and classes appear.
func Report(cfg Config, results []Result) string {
	var b strings.Builder
	b.WriteString("# Diff de structure des pages\n\n")
	b.WriteString("Rapport généré par `go run ./cmd/pagediff > docs/pagediff.md` (correspondances dans `cmd/pagediff/pages.yaml`) : ne pas l'éditer à la main. " +
		"Seule la structure est comparée (balises, `id`, classes) ; aucun texte des captures n'est recopié. " +
		"Sous-arbres exclus (capture-ecarts §19) :")
	for i, e := range cfg.Exclude {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, " `%s`", e.Selector)
	}
	b.WriteString(".\n\n")
	if len(cfg.Admis) > 0 {
		b.WriteString("Écarts admis (ids de la capture que le remake n'a pas, par décision sourcée ; hors score) :\n\n")
		for _, a := range cfg.Admis {
			fmt.Fprintf(&b, "- `%s` : %s\n", a.ID, a.Ref)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Scores\n\n| Page | Capture | ids communs | Score | Seuil | Statut |\n|---|---|---:|---:|---:|---|\n")
	for _, r := range results {
		if r.Err != nil {
			fmt.Fprintf(&b, "| %s | `%s` | — | — | %s | erreur : %s |\n", r.Page.Name, r.Page.Capture, seuil(r.Page.Seuil), r.Err)
			continue
		}
		status := "informatif"
		if r.Page.Seuil > 0 {
			status = "✓"
			if r.Diff.Score() < r.Page.Seuil {
				status = "✗"
			}
		}
		fmt.Fprintf(&b, "| %s | `%s` | %d / %d | %.2f | %s | %s |\n", r.Page.Name, r.Page.Capture, r.Diff.CommonIDs, r.Diff.CaptureIDs, r.Diff.Score(), seuil(r.Page.Seuil), status)
	}
	for _, r := range results {
		if r.Err != nil {
			continue
		}
		d := r.Diff
		fmt.Fprintf(&b, "\n## %s (`%s`, état %s)\n\n", r.Page.Name, r.Page.Path, stateName(r.Page.State))
		if r.Page.Note != "" {
			b.WriteString(r.Page.Note + "\n\n")
		}
		list := func(title string, items []string) {
			if len(items) == 0 {
				return
			}
			fmt.Fprintf(&b, "%s (%d) :\n\n", title, len(items))
			for _, it := range items {
				fmt.Fprintf(&b, "- `%s`\n", it)
			}
			b.WriteString("\n")
		}
		list("ids de la capture absents du remake", d.OnlyCapture)
		list("ids du remake absents de la capture", d.OnlyOurs)
		list("Classes différentes", d.Classes)
		list("ids communs hors d'ordre", d.OutOfOrder)
		var kids []string
		for _, id := range sortedKeys(d.Children) {
			for _, line := range d.Children[id] {
				kids = append(kids, id+" > "+line)
			}
		}
		list("Éléments sans id sous un id commun (comptes différents)", kids)
		if len(d.OnlyCapture)+len(d.OnlyOurs)+len(d.Classes)+len(d.OutOfOrder)+len(kids) == 0 {
			b.WriteString("Aucun écart.\n")
		}
	}
	return b.String()
}

func seuil(v float64) string {
	if v == 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f", v)
}

func stateName(s string) string {
	if s == "" {
		return "capture"
	}
	return s
}

func sortedKeys(m map[string][]string) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func main() {
	code, err := run(os.Args[1:], os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(code)
}

func run(args []string, w io.Writer) (int, error) {
	fl := flag.NewFlagSet("pagediff", flag.ContinueOnError)
	pagesPath := fl.String("pages", "cmd/pagediff/pages.yaml", "pages and exclusions")
	root := fl.String("root", ".", "repository root (captures, data, assets)")
	strict := fl.Bool("strict", false, "status 1 when a page with seuil 1.0 lacks some of the capture's ids")
	seed := fl.String("seed", "", "write a database with the fixture player to this path and exit")
	state := fl.String("state", "capture", "with -seed: state of the fixture player (capture, coma, campement)")
	if err := fl.Parse(args); err != nil {
		return 2, err
	}
	data := filepath.Join(*root, "data")
	if *seed != "" {
		return seedDB(*seed, data, *state)
	}
	cfg, sels, err := loadConfig(filepath.Join(*root, *pagesPath))
	if err != nil {
		return 2, err
	}
	dir, err := os.MkdirTemp("", "pagediff-")
	if err != nil {
		return 2, err
	}
	defer os.RemoveAll(dir)
	f, err := newFixture(filepath.Join(dir, "pagediff.db"), data, filepath.Join(*root, "assets"))
	if err != nil {
		return 2, err
	}
	defer f.Close()
	results := comparePages(f, cfg, sels, *root)
	io.WriteString(w, Report(cfg, results))
	for _, r := range results {
		if r.Err != nil {
			return 2, fmt.Errorf("%s: %w", r.Page.Name, r.Err)
		}
		if *strict && r.Page.Seuil > 0 && r.Diff.Score() < r.Page.Seuil {
			return 1, fmt.Errorf("%s: score %.2f < %.1f", r.Page.Name, r.Diff.Score(), r.Page.Seuil)
		}
	}
	return 0, nil
}

// seedDB writes a new database holding the fixture player (login Relecture, password relecture), for a local
// instance used by scripts/relecture.mjs. It refuses an existing file.
func seedDB(path, data, state string) (int, error) {
	if _, err := os.Stat(path); err == nil {
		return 2, fmt.Errorf("%s exists; the seed only creates a new database", path)
	}
	c, err := content.Load(data)
	if err != nil {
		return 2, err
	}
	st, err := store.Open(path)
	if err != nil {
		return 2, err
	}
	defer st.Close()
	st.SetClock(time.Now)
	if _, err := seedPlayer(st, c, config.Default(), state, time.Now()); err != nil {
		return 2, err
	}
	fmt.Fprintf(os.Stderr, "fixture player %s / %s in %s (state %s)\n", fixtureLogin, fixturePassword, path, state)
	return 0, nil
}
