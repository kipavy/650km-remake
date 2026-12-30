package extract

import (
	"regexp"
	"slices"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const maxScriptedLevel = 10 // from level 11 on, objectives are random (Niveaux.wiki)

var (
	ownUnitsRe = regexp.MustCompile(`(?i)^Posséder (\d+) unités? (?:de |d'|d’)(.+?)\.?$`)
	ownRe      = regexp.MustCompile(`(?i)^Posséder (\d+) (.+?)\.?$`)
	friendsRe  = regexp.MustCompile(`(?i)^Posséder (\d+) amis?(?:\(s\))?\.?$`)
	equipRe    = regexp.MustCompile(`(?i)^[EÉ]tre équipé d'une? (.+?)\.?$`)
)

// retroObjectiveKind corrects the wiki where the retro objectifs.html says otherwise (level n, target). Level 3
// (« Vous êtes au niveau 2 » on the retro): « Etre équipé d'un(e) pantalon en tissu / veste en tissu », where the wiki
// says « Posséder » (joueur/pages 2026-11-29T23-02-58-832Z-goto-jeu_objectifs.html).
var retroObjectiveKind = map[[2]any]string{
	{3, "pantalon_en_tissu"}: "equipped",
	{3, "veste_en_tissu"}:    "equipped",
	// Level 6 (« Vous êtes au niveau 5 »): « Posséder 1 collet tranchant », where the wiki says « Etre équipé »
	// (joueur/pages 2026-12-01T19-49-08-045Z-goto-jeu_objectifs.html).
	{6, "collet_tranchant"}: "own_item",
}

// retroLevelsSeen are the levels whose objectives the autonomous player read on the retro objectifs.html (« Vous êtes
// au niveau n-1 », 2026-11-29 and 2026-12-01): the wiki values, corrected by retroObjectiveKind, become source retro.
// Level 8 also asks for « Posséder 3 ami(s) » there, as on the wiki.
var retroLevelsSeen = map[int]bool{3: true, 4: true, 5: true, 6: true, 7: true, 8: true}

// retroExtraLevels are levels Niveaux.wiki does not list, read on the retro objectifs.html (joueur/pages
// 2026-12-01T21-18-33-285Z for level 9, « Vous êtes au niveau 8 », and 2026-12-01T21-40-56-275Z for level 10,
// « Vous êtes au niveau 9 »). Levels 11 and beyond stay generated (Niveaux.wiki: random from level 11 on).
var retroExtraLevels = []content.Level{
	{N: 9, Source: "retro", Objectives: []content.Objective{
		{Kind: "own_resource", Target: "silex", Count: 100},
		{Kind: "own_resource", Target: "os", Count: 100},
		{Kind: "own_resource", Target: "tissu", Count: 100},
	}},
	{N: 10, Source: "retro", Objectives: []content.Objective{
		{Kind: "own_item", Target: "lingette_parfumee", Count: 1},
	}},
}

// Levels extracts the scripted objectives of levels 1 to 10.
func Levels(dir string) ([]content.Level, error) {
	return levels(dir, nil)
}

func levels(dir string, log *Log) ([]content.Level, error) {
	src, err := readPage(dir, "Niveaux")
	if err != nil {
		return nil, err
	}
	items, _, err := itemsAndRecipes(dir, nil)
	if err != nil {
		return nil, err
	}
	res, err := resources(dir, nil)
	if err != nil {
		return nil, err
	}
	isResource := map[string]bool{}
	for _, r := range res {
		isResource[r.ID] = true
	}
	itemID := map[string]string{}
	for _, it := range items {
		itemID[it.ID] = it.ID
		if it.Category == "book" {
			itemID[bookKey(it.Name)] = it.ID
		}
	}
	findItem := func(name string) string {
		if id, ok := itemID[ID(name)]; ok {
			return id
		}
		if id, ok := itemID[bookKey(name)]; ok {
			return id
		}
		return ""
	}

	var out []content.Level
	for _, row := range wikitext.Table(src) {
		if len(row) < 2 {
			continue
		}
		head := wikitext.PlainText(row[0])
		n := atoi(head)
		if n < 1 || n > maxScriptedLevel || strings.Contains(head, "*") {
			continue
		}
		l := content.Level{N: n, Objectives: []content.Objective{}, Source: "wiki"}
		for _, line := range strings.Split(row[1], "\n") {
			line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "*"))
			if line == "" {
				continue
			}
			o, ok := objective(line, isResource, findItem)
			if !ok {
				log.Add("Niveaux", "niveau %d : objectif « %s » non modélisé, ignoré", n, line)
				continue
			}
			if k, ok := retroObjectiveKind[[2]any{n, o.Target}]; ok {
				o.Kind = k
				l.Source = "retro"
			}
			l.Objectives = append(l.Objectives, o)
		}
		if retroLevelsSeen[n] {
			l.Source = "retro"
		}
		out = append(out, l)
	}
	for _, l := range retroExtraLevels {
		if slices.ContainsFunc(out, func(o content.Level) bool { return o.N == l.N }) {
			continue // the wiki lists it now: keep the wiki row
		}
		l.Objectives = slices.Clone(l.Objectives)
		log.Add("Niveaux", "niveau %d : objectifs relevés sur le rétro (absents de Niveaux.wiki)", l.N)
		out = append(out, l)
	}
	if len(out) < maxScriptedLevel {
		log.Add("Niveaux", "Niveaux.wiki ne donne que %d niveaux scriptés sur %d", len(out), maxScriptedLevel)
	}
	return out, nil
}

func objective(line string, isResource map[string]bool, findItem func(string) string) (content.Objective, bool) {
	if m := ownUnitsRe.FindStringSubmatch(line); m != nil {
		if id := ID(m[2]); isResource[id] {
			return content.Objective{Kind: "own_resource", Target: id, Count: atoi(m[1])}, true
		}
		if id := findItem(m[2]); id != "" {
			return content.Objective{Kind: "own_item", Target: id, Count: atoi(m[1])}, true
		}
		return content.Objective{}, false
	}
	if m := friendsRe.FindStringSubmatch(line); m != nil {
		return content.Objective{Kind: "friends", Count: atoi(m[1])}, true
	}
	if m := ownRe.FindStringSubmatch(line); m != nil {
		if ID(m[2]) == "campement" {
			return content.Objective{Kind: "own_camp", Count: atoi(m[1])}, true
		}
		if id := findItem(m[2]); id != "" {
			return content.Objective{Kind: "own_item", Target: id, Count: atoi(m[1])}, true
		}
		return content.Objective{}, false
	}
	if m := equipRe.FindStringSubmatch(line); m != nil {
		if id := findItem(m[1]); id != "" {
			return content.Objective{Kind: "equipped", Target: id, Count: 1}, true
		}
	}
	return content.Objective{}, false
}
