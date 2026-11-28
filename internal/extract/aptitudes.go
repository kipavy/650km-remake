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
		a := content.Aptitude{ID: ID(s.Title), Name: s.Title, Max: aptitudeMax, Source: "wiki"}
		if s.under("Aptitudes des Anciens") {
			// Plan 4: name and effects from the wiki; only an idol raises them (the figures of the bonuses are guesses of 4c).
			a.Ancient = true
			log.Add("Aptitudes", "%s : aptitude des Anciens, montée seulement par son idole ; maximum %d (guess, comme les autres)", a.ID, aptitudeMax)
		}
		if n := len(wikitext.FileLinks(strings.SplitN(s.Body, "*", 2)[0])); n != aptitudeMax && !a.Ancient { // one icon each
			log.Add("Aptitudes", "%s : %d paliers illustrés au lieu de %d", a.ID, n, aptitudeMax)
		}
		a.Description = aptitudeDescription(s.Body)
		if r, ok := retroAptitudes[a.ID]; ok {
			a.Name, a.Description, a.Source = r.Name, r.Description, "retro"
			log.Add("Valeurs observées (retro)", "aptitude %s : nom « %s » et description lus sur aptitudes.html", a.ID, r.Name)
		}
		if i := strings.Index(s.Body, "Se débloque avec"); i >= 0 {
			for _, m := range prereqRe.FindAllStringSubmatch(s.Body[i:], -1) {
				if a.Requires == nil {
					a.Requires = map[string]int{}
				}
				a.Requires[ID(m[1])] = atoi(m[2])
			}
		}
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// retroAptitudes are the six first-rank aptitudes as aptitudes.html shows them (capture 2026-11-28): the name (« Bivouaque »,
// the wiki says Bivouac) and the description. The id stays.
var retroAptitudes = map[string]struct{ Name, Description string }{
	"appel_a_l_aide":        {"Appel à l'aide", "Chaque point de cette compétence augmente les chances de trouver de nouveaux amis survivants."},
	"bivouac":               {"Bivouaque", "Chaque point de cette compétence augmente la solidité des futures constructions mais n’influence pas la solidité de celles déjà construites."},
	"chasse":                {"Chasse", "Chaque point de cette compétence augmente la probabilité de réussir à chasser un animal."},
	"maitrise_de_la_nature": {"Maîtrise de la nature", "Chaque point de cette compétence donne des bonus aux actions des compétences maîtrise du feu, maîtrise de la terre et maîtrise de l’eau."},
	"peche":                 {"Pêche", "Chaque point de cette compétence augmente la probabilité de réussir à pêcher un poisson."},
	"recherche":             {"Recherche", "Chaque point de cette compétence augmente les chances de trouver un artefact civilisé."},
}

// aptitudeDescription joins the bullet lines of a wiki section that precede « Se débloque avec » (the effects).
func aptitudeDescription(body string) string {
	if i := strings.Index(body, "Se débloque avec"); i >= 0 {
		body = body[:i]
	}
	var out []string
	for _, l := range strings.Split(body, "\n") {
		if l = strings.TrimSpace(l); strings.HasPrefix(l, "*") {
			if t := strings.TrimSpace(wikitext.PlainText(templateRe.ReplaceAllString(strings.TrimLeft(l, "* "), ""))); t != "" {
				out = append(out, strings.TrimRight(t, " ."))
			}
		}
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, ". ") + "."
}
