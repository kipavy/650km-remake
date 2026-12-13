// Command fidelity prints a Markdown report of data and config provenance, and of the gaps with the readings made
// on the retro (sources/retro/releves.yaml).
package main

import (
	"flag"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"

	"km650/internal/config"
	"km650/internal/content"
)

var sources = []string{"retro", "wiki", "forum", "guess"}

type entry struct{ id, source string }

type file struct {
	name    string
	entries []entry
}

// entryID names an element of a content slice: its ID, else its Item, else "level N".
func entryID(v reflect.Value) string {
	for _, f := range []string{"ID", "Item"} {
		if fv := v.FieldByName(f); fv.IsValid() && fv.Kind() == reflect.String {
			return fv.String()
		}
	}
	if fv := v.FieldByName("N"); fv.IsValid() && fv.Kind() == reflect.Int {
		return fmt.Sprintf("level %d", fv.Int())
	}
	return "?"
}

// files walks, by reflection and in field order, every map and slice of content.Content whose elements have a
// Source string field: a content type added by a plan appears without changing this function.
func files(c *content.Content) []file {
	var fs []file
	cv := reflect.ValueOf(c).Elem()
	ct := cv.Type()
	for i := 0; i < ct.NumField(); i++ {
		f := ct.Field(i)
		elem := f.Type
		if elem.Kind() != reflect.Map && elem.Kind() != reflect.Slice {
			continue
		}
		elem = elem.Elem()
		if elem.Kind() != reflect.Struct {
			continue
		}
		if sf, ok := elem.FieldByName("Source"); !ok || sf.Type.Kind() != reflect.String {
			continue
		}
		var es []entry
		v := cv.Field(i)
		if v.Kind() == reflect.Map {
			iter := v.MapRange()
			for iter.Next() {
				es = append(es, entry{fmt.Sprint(iter.Key().Interface()), iter.Value().FieldByName("Source").String()})
			}
		} else {
			for j := 0; j < v.Len(); j++ {
				es = append(es, entry{entryID(v.Index(j)), v.Index(j).FieldByName("Source").String()})
			}
		}
		sort.Slice(es, func(i, j int) bool { return es[i].id < es[j].id })
		fs = append(fs, file{strings.ToLower(f.Name), es})
	}
	// the living world (plan 4) keeps its tables inside structs, which the walk above does not enter
	return append(fs, worldFiles(c)...)
}

// worldFiles are the files of plan 4 (living world): events, haka, ruins/*, quests/*, tickets, nowel, ancients, and
// presence (la montagne de la fidélité). A
// file absent from the data directory has no row.
func worldFiles(c *content.Content) []file {
	var fs []file
	add := func(name string, es []entry) {
		if len(es) == 0 {
			return
		}
		sort.Slice(es, func(i, j int) bool { return es[i].id < es[j].id })
		fs = append(fs, file{name, es})
	}
	var es []entry
	for _, v := range c.Events.Events {
		es = append(es, entry{v.ID, v.Source})
	}
	add("events", es)
	es = nil
	for _, v := range c.Haka.Offers {
		es = append(es, entry{v.ID, v.Source})
	}
	add("haka", es)
	es = nil
	for id, v := range c.Ruins.Plans {
		es = append(es, entry{"plan " + id, v.Source})
	}
	for _, v := range c.Ruins.Categories {
		es = append(es, entry{"catégorie " + v.ID, v.Source})
	}
	for id, v := range c.Ruins.Rooms {
		es = append(es, entry{"salle " + id, v.Source})
	}
	for id, v := range c.Ruins.Actions {
		es = append(es, entry{"action " + id, v.Source})
	}
	add("ruins", es)
	es = nil
	for _, q := range c.Quests.List {
		es = append(es, entry{q.ID, q.Source})
		for _, st := range q.Steps {
			es = append(es, entry{q.ID + " / " + st.ID, st.Source})
		}
	}
	add("quests", es)
	es = nil
	for _, g := range c.Tickets.Games {
		es = append(es, entry{g.ID, g.Source})
		for i, p := range g.Prizes {
			es = append(es, entry{fmt.Sprintf("%s / lot %d", g.ID, i+1), p.Source})
		}
	}
	add("tickets", es)
	es = nil
	if n := c.Nowel; n.Island != "" {
		es = append(es, entry{"nowel", n.Source}, entry{"grinch", n.Grinch.Source}, entry{"moderators", n.Moderators.Source})
		for _, g := range n.Gifts {
			es = append(es, entry{g.Action.ID, g.Source})
		}
		for _, a := range n.Actions() {
			es = append(es, entry{"action " + a.ID, a.Source})
		}
	}
	add("nowel", es)
	es = nil
	for _, a := range c.Ancients.List {
		es = append(es, entry{a.ID, a.Source}, entry{a.ID + " / alliés et ennemis", a.RelationsSource},
			entry{a.ID + " / offrande", a.OfferingSource})
	}
	add("ancients", es)
	es = nil
	if p := c.Presence; len(p.Cells) > 0 {
		es = append(es, entry{"presence", p.Source})
		for _, cell := range p.Cells {
			es = append(es, entry{fmt.Sprintf("case %02d", cell.Num), cell.Source})
		}
		for _, it := range p.Items {
			es = append(es, entry{"objet " + it.ID, it.Source})
		}
	}
	add("presence", es)
	return fs
}

// Options are the inputs of the report besides the content.
type Options struct {
	Example []byte     // config.example.yaml: where "# guess" marks the estimated keys
	Config  configView // effective configuration values
	Releves []Releve
	Log     *LogStats // optional: the autonomous player's log
}

// Report renders the provenance report and the gaps with the retro.
func Report(c *content.Content, cfg config.Config, opt Options) string {
	var b strings.Builder
	fs := files(c)

	b.WriteString("# Rapport de fidélité\n\n")
	b.WriteString("Rapport généré par `go run ./cmd/fidelity -config config.example.yaml > docs/fidelity.md` : ne pas l'éditer à la main.\n\n")
	b.WriteString("Ce rapport compte les sources par entrée. Le détail des estimations au niveau des champs, " +
		"les rapprochements carte/wiki des îles et les données ignorées sont dans " +
		"`data/extract-log.md` (journal de l'extraction) et `data/CHANGES.md` (relecture et corrections). " +
		"Les relevés faits sur le rétro sont dans `sources/retro/releves.yaml`.\n\n")

	gaps := CheckReleves(opt.Releves, c, cfg, opt.Config)
	b.WriteString("## Écarts avec le rétro\n\n")
	if len(gaps) == 0 {
		b.WriteString("Aucun relevé.\n\n")
	} else {
		bad := 0
		for _, g := range gaps {
			if !g.OK {
				bad++
			}
		}
		fmt.Fprintf(&b, "%d relevés, %d écarts.\n\n| id | attendu | remake | statut |\n|---|---|---|---|\n", len(gaps), bad)
		for _, g := range gaps {
			status := "✓"
			if !g.OK {
				status = "✗"
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", g.ID, cell(g.Expected), cell(g.Remake), status)
		}
		b.WriteString("\n")
	}
	if opt.Log != nil {
		b.WriteString("### Journal du joueur autonome\n\n")
		fmt.Fprintf(&b, "%d observations, %d hors plage ou hors coût.\n\n", opt.Log.Observations, opt.Log.OutOfRange)
		var ids []string
		for id := range opt.Log.PerAction {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		if len(ids) > 0 {
			b.WriteString("| action | observations | hors plage |\n|---|---:|---:|\n")
			for _, id := range ids {
				p := opt.Log.PerAction[id]
				fmt.Fprintf(&b, "| %s | %d | %d |\n", id, p[0], p[1])
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("## Provenance par fichier\n\n")
	b.WriteString("| Fichier | " + strings.Join(sources, " | ") + " | Total |\n")
	b.WriteString("|---|" + strings.Repeat("---:|", len(sources)+1) + "\n")
	totals := map[string]int{}
	all := 0
	for _, f := range fs {
		counts := map[string]int{}
		for _, e := range f.entries {
			counts[e.source]++
			totals[e.source]++
		}
		all += len(f.entries)
		fmt.Fprintf(&b, "| %s |", f.name)
		for _, s := range sources {
			fmt.Fprintf(&b, " %d |", counts[s])
		}
		fmt.Fprintf(&b, " %d |\n", len(f.entries))
	}
	b.WriteString("| **Total** |")
	for _, s := range sources {
		fmt.Fprintf(&b, " %d |", totals[s])
	}
	fmt.Fprintf(&b, " %d |\n", all)

	guessKeys := GuessKeys(opt.Example)
	b.WriteString("\n## Part des estimations\n\nObjectif de la spec (§5.7) : la part de `guess` baisse à chaque relevé.\n\n| Fichier | guess | Total | Part |\n|---|---:|---:|---:|\n")
	for _, f := range fs {
		n := 0
		for _, e := range f.entries {
			if e.source == "guess" {
				n++
			}
		}
		fmt.Fprintf(&b, "| %s | %d | %d | %s |\n", f.name, n, len(f.entries), percent(n, len(f.entries)))
	}
	fmt.Fprintf(&b, "| **Total des données** | %d | %d | %s |\n", totals["guess"], all, percent(totals["guess"], all))
	fmt.Fprintf(&b, "| config (clés `# guess`) | %d | — | — |\n", len(guessKeys))

	b.WriteString("\n## Valeurs devinées (guess)\n\n")
	for _, f := range fs {
		var ids []string
		for _, e := range f.entries {
			if e.source == "guess" {
				ids = append(ids, e.id)
			}
		}
		if len(ids) == 0 {
			continue
		}
		fmt.Fprintf(&b, "### %s (%d)\n\n", f.name, len(ids))
		for _, id := range ids {
			fmt.Fprintf(&b, "- %s\n", id)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Config (guess)\n\nClés marquées `guess` dans `config.example.yaml` (elles-mêmes ou leur bloc), avec leur valeur effective.\n\n| Clé | Valeur effective |\n|---|---|\n")
	for _, k := range guessKeys {
		v, _ := opt.Config.value(k)
		fmt.Fprintf(&b, "| %s | %s |\n", k, cell(v))
	}
	return b.String()
}

func percent(n, total int) string {
	if total == 0 {
		return "—"
	}
	return fmt.Sprintf("%.1f %%", 100*float64(n)/float64(total))
}

// cell escapes a value for a Markdown table cell.
func cell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run(args []string) error {
	fl := flag.NewFlagSet("fidelity", flag.ContinueOnError)
	dir := fl.String("data", "data", "data directory")
	cfgPath := fl.String("config", "", "optional config file")
	example := fl.String("example", "config.example.yaml", "example config, where # guess marks the estimated keys")
	releves := fl.String("releves", "sources/retro/releves.yaml", "readings made on the retro")
	logPath := fl.String("log", "", "optional log.jsonl of the autonomous player (deploy/joueur)")
	strict := fl.Bool("strict", false, "exit with status 1 when a reading differs from the remake")
	if err := fl.Parse(args); err != nil {
		return err
	}
	c, err := content.Load(*dir)
	if err == nil {
		err = c.Validate()
	}
	if err != nil {
		return err
	}
	cfg := config.Default()
	var opt Options
	if *cfgPath != "" {
		if cfg, err = config.Load(*cfgPath); err != nil {
			return err
		}
		if opt.Config.file, err = parseYAMLFile(*cfgPath); err != nil {
			return err
		}
	}
	if opt.Example, err = os.ReadFile(*example); err != nil {
		return err
	}
	if opt.Config.example, err = parseYAMLFile(*example); err != nil {
		return err
	}
	if opt.Releves, err = LoadReleves(*releves); err != nil {
		return err
	}
	if *logPath != "" {
		f, err := os.Open(*logPath)
		if err != nil {
			return err
		}
		st, err := ReadJoueurLog(f, c, cfg)
		f.Close()
		if err != nil {
			return err
		}
		opt.Log = &st
	}
	fmt.Print(Report(c, cfg, opt))
	if *strict {
		for _, g := range CheckReleves(opt.Releves, c, cfg, opt.Config) {
			if !g.OK {
				fmt.Fprintf(os.Stderr, "écart : %s\n", g.ID)
				os.Exit(1)
			}
		}
	}
	return nil
}
