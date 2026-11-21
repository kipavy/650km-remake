package extract

import (
	"regexp"
	"sort"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const aptitudeMax = 30 // Aptitudes.wiki: "Une aptitude s'améliore jusqu'à 30 fois."

var prereqRe = regexp.MustCompile(`(?m)^\*\s*(.+?)\s*:\s*(\d+)\s*$`)

// Aptitudes extracts the base, improved and evolved aptitudes.
func Aptitudes(dir string) ([]content.Aptitude, error) {
	return aptitudes(dir, nil)
}

func aptitudes(dir string, log *Log) ([]content.Aptitude, error) {
	src, err := readPage(dir, "Aptitudes")
	if err != nil {
		return nil, err
	}
	var out []content.Aptitude
	for _, s := range sections(src) {
		if s.Level != 3 {
			continue
		}
		if s.under("Aptitudes des Anciens") {
			log.Add("Non modélisé", "aptitude %s (des Anciens) ignorée : se débloque au niveau 100 avec le Journal des Anciens", ID(s.Title))
			continue
		}
		a := content.Aptitude{ID: ID(s.Title), Name: s.Title, Max: aptitudeMax, Source: "wiki"}
		if n := len(wikitext.FileLinks(strings.SplitN(s.Body, "*", 2)[0])); n != aptitudeMax {
			log.Add("Aptitudes", "%s : %d paliers illustrés au lieu de %d", a.ID, n, aptitudeMax)
		}
		if i := strings.Index(s.Body, "Se débloque avec"); i >= 0 {
			pre := prereqRe.FindAllStringSubmatch(s.Body[i:], -1)
			for k, m := range pre {
				if k == 0 {
					a.RequiresAptitude, a.RequiresPoints = ID(m[1]), atoi(m[2])
					continue
				}
				log.Add("Aptitudes", "%s : prérequis supplémentaire %s %s non modélisable (un seul prérequis)", a.ID, ID(m[1]), m[2])
			}
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}
