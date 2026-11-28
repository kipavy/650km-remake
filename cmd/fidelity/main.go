// Command fidelity prints a Markdown report of data and config provenance.
package main

import (
	"flag"
	"fmt"
	"os"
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

func files(c *content.Content) []file {
	var fs []file
	add := func(name string, es []entry) {
		sort.Slice(es, func(i, j int) bool { return es[i].id < es[j].id })
		fs = append(fs, file{name, es})
	}
	var es []entry
	for id, v := range c.Resources {
		es = append(es, entry{id, v.Source})
	}
	add("resources", es)
	es = nil
	for id, v := range c.Terrains {
		es = append(es, entry{id, v.Source})
	}
	add("terrains", es)
	es = nil
	for id, v := range c.Islands {
		es = append(es, entry{id, v.Source})
	}
	add("islands", es)
	es = nil
	for id, v := range c.Actions {
		es = append(es, entry{id, v.Source})
	}
	add("actions", es)
	es = nil
	for id, v := range c.Items {
		es = append(es, entry{id, v.Source})
	}
	add("items", es)
	es = nil
	for _, v := range c.Recipes {
		es = append(es, entry{v.Item, v.Source})
	}
	add("recipes", es)
	es = nil
	for _, v := range c.Levels {
		es = append(es, entry{fmt.Sprintf("level %d", v.N), v.Source})
	}
	add("levels", es)
	es = nil
	for id, v := range c.Aptitudes {
		es = append(es, entry{id, v.Source})
	}
	add("aptitudes", es)
	es = nil
	for id, v := range c.Animals {
		es = append(es, entry{id, v.Source})
	}
	add("animals", es)
	es = nil
	for id, v := range c.Diseases {
		es = append(es, entry{id, v.Source})
	}
	add("diseases", es)
	return fs
}

// Report renders the provenance report for the content and configuration.
func Report(c *content.Content, cfg config.Config) string {
	var b strings.Builder
	fs := files(c)

	b.WriteString("# Rapport de fidélité\n\n")
	b.WriteString("Ce rapport compte les sources par entrée. Le détail des estimations au niveau des champs, " +
		"les rapprochements carte/wiki des îles et les données ignorées sont dans " +
		"`data/extract-log.md` (journal de l'extraction) et `data/CHANGES.md` (relecture et corrections).\n\n")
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

	b.WriteString("## Config (guess)\n\n| Clé | Valeur effective |\n|---|---|\n")
	rows := [][2]string{
		{"gather.mastery_per_point", fmt.Sprint(cfg.GatherMasteryPerPoint)},
		{"gather.high / high_per_point", fmt.Sprintf("%v / %v", cfg.GatherHigh, cfg.GatherHighPerPoint)},
		{"gather.small", fmt.Sprint(cfg.GatherSmall)},
		{"books.other_chance", fmt.Sprint(cfg.BookOtherChance)},
		{"travel.energy", fmt.Sprint(cfg.Travel.Energy)},
		{"craft_energy", fmt.Sprint(cfg.CraftEnergy)},
		{"energy.mode (retro : palier ; continu = V2)", cfg.EnergyMode},
		{"energy.tick (durée et alignement du palier, deviné)", cfg.EnergyTick.String()},
		{"energy.every (mode continu seulement)", cfg.EnergyRegenEvery.String()},
		{"gain « campement » de l'installation (sans image)", "aucune"},
		{"se_deplacer hors jungle (2 %)", fmt.Sprint(c.Actions["se_deplacer"].Energy)},
		{"vieille épave : renommage rechercher_du_tissu", "deviné"},
		{"ceuillir_des_fruits : minimum 1 (observé 4)", fmt.Sprintf("%d à %d", c.Actions["ceuillir_des_fruits"].Min, c.Actions["ceuillir_des_fruits"].Max)},
		{"decay.faim / soif / hygiene (alignement heure / demi-heure)", fmt.Sprintf("%d / %d / %d", cfg.Decay[content.Faim], cfg.Decay[content.Soif], cfg.Decay[content.Hygiene])},
	}
	for _, r := range rows {
		fmt.Fprintf(&b, "| %s | %s |\n", r[0], r[1])
	}
	return b.String()
}

func main() {
	dir := flag.String("data", "data", "data directory")
	cfgPath := flag.String("config", "", "optional config file")
	flag.Parse()

	c, err := content.Load(*dir)
	if err == nil {
		err = c.Validate()
	}
	cfg := config.Default()
	if err == nil && *cfgPath != "" {
		cfg, err = config.Load(*cfgPath)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(Report(c, cfg))
}
