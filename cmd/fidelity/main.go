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
	return append(fs, worldFiles(c)...)
}

// worldFiles are the files of plan 4 (living world): events, haka, ruins/*, quests/*, tickets, nowel, ancients. A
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
		{"energy.tick (palier à chaque heure pleine, relevé)", cfg.EnergyTick.String()},
		{"energy.every (mode continu seulement)", cfg.EnergyRegenEvery.String()},
		{"gain « campement » de l'installation (sans image)", "aucune"},
		{"se_deplacer hors jungle (2 %)", fmt.Sprint(c.Actions["se_deplacer"].Energy)},
		{"vieille épave : renommage rechercher_du_tissu", "deviné"},
		{"ceuillir_des_fruits : minimum 1 (observé 4)", fmt.Sprintf("%d à %d", c.Actions["ceuillir_des_fruits"].Min, c.Actions["ceuillir_des_fruits"].Max)},
		{"decay.faim / soif / hygiene (alignement heure / demi-heure)", fmt.Sprintf("%d / %d / %d", cfg.Decay[content.Faim], cfg.Decay[content.Soif], cfg.Decay[content.Hygiene])},
		// plan 4 (living world): the guess rows of « Sources des valeurs »
		{"world.seed (tirages du monde)", fmt.Sprint(cfg.World.Seed)},
		{"events.weekend_chance / micro_per_day (calendrier)", fmt.Sprintf("%v / %d", cfg.World.Events.WeekendChance, cfg.World.Events.MicroPerDay)},
		{"haka.offers_per_week (rotation du lundi 4:00)", fmt.Sprint(cfg.World.Haka.OffersPerWeek)},
		{"haka.energy (troc)", fmt.Sprint(cfg.World.Haka.Energy)},
		{"avis de recherche : minimum (niveau × 10 PA)", "10 PA"},
		{"ruins.entry_energy (forum 60, wiki 90, FAQ 40 : à relever)", fmt.Sprint(cfg.World.Ruins.EntryEnergy)},
		{"ruins : horaires du dimanche", "00:00 à 24:00"},
		{"ruins : probabilités des issues, tirage des salles par session", "uniformes, graine (île, session, case)"},
		{"ruins : une action de salle par case et par partie", "oui"},
		{"ruins.treasure_find_chance", fmt.Sprint(cfg.World.Ruins.TreasureFindChance)},
		{"tickets : probabilités (tickets.yaml)", "stèle 50/35/12/3 %, thé 40/40/15/5 %, coffre 40 %"},
		{"nowel.season", fmt.Sprintf("%02d/%02d au %02d/%02d", cfg.World.Nowel.From.Day, cfg.World.Nowel.From.Month, cfg.World.Nowel.Until.Day, cfg.World.Nowel.Until.Month)},
		{"nowel : chasse au Grinch", "une par jour"},
		{"ancients.offering_share / bonus_per_point", fmt.Sprintf("%v / %v", cfg.World.Ancients.OfferingShare, cfg.World.Ancients.BonusPerPoint)},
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
