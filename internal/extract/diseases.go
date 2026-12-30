package extract

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

var (
	diseaseEffectRe   = regexp.MustCompile(`([+-]\s*\d+(?:,\d+)?)\s*%\s*(Faim|Soif|Hygiène|Santé|Énergie)`)
	diseaseDurationRe = regexp.MustCompile(`(\d+)\s*heures?`)
)

// diseaseSeverity gives the severity level (1..4) of each disease, from the official help « Les Maladies » (Le Vieux Sage,
// 03/09/2008, forum:42189.1); the wiki gives none.
var diseaseSeverity = map[string]int{
	"abces": 2, "angine": 2, "asthme": 3, "bronchite": 3, "diarrhee": 1, "fievre": 1,
	"grippe": 4, "infection": 2, "poison_leger": 2, "poison_virulent": 4, "rhume": 1, "tuberculose": 4, "venin": 3,
}

// diseaseForum replaces a wiki row that is incomplete: the wiki gives « ??? » for the effect of poison léger and
// 8 heures, the duration of poison virulent on the next row; the official help gives -2 % Santé per hour for 48h
// (forum:42189.1). The other gaps between the wiki and that help (angine, asthme, fièvre, rhume) keep the wiki, more
// recent, and are listed in data/CHANGES.md.
var diseaseForum = map[string]struct {
	perHour  map[content.Vital]float64
	duration int
}{
	"poison_leger": {map[content.Vital]float64{content.Sante: -2}, 48},
}

// Diseases extracts the disease table of Maladies.wiki. Remedies are item ids
// taken from the remedy icons; Extract drops those that are not items.
func Diseases(dir string) ([]content.Disease, error) {
	return diseases(dir, nil)
}

func diseases(dir string, log *Log) ([]content.Disease, error) {
	src, err := readPage(dir, "Maladies")
	if err != nil {
		return nil, err
	}
	var out []content.Disease
	for _, s := range sections(src) {
		if s.Title != "Liste des maladies" {
			continue
		}
		for _, table := range wikitext.Tables(s.Body) {
			for _, row := range table {
				if len(row) < 4 {
					continue
				}
				m := itemNameRe.FindStringSubmatch(row[0])
				if m == nil {
					continue
				}
				out = append(out, diseaseRow(wikitext.PlainText(m[1]), row, log))
			}
		}
	}
	// « Venin », the « morsure venimeuse » of the retro (news of 2026-12-19), is missing from the wiki table; the official
	// help has its sheet (forum:42189.1: niveau 3, 10h, « Aucun [remède] connu à ce jour »).
	out = append(out, content.Disease{ID: "venin", Name: "Venin", Severity: diseaseSeverity["venin"], DurationHours: 10,
		PerHour: map[content.Vital]float64{content.Sante: -5, content.Soif: -10, content.Hygiene: -20}, Remedies: []string{}, Source: "forum"})
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func diseaseRow(name string, row []string, log *Log) content.Disease {
	d := content.Disease{ID: ID(name), Name: name, PerHour: map[content.Vital]float64{}, Remedies: []string{}, Source: "wiki"}
	for _, em := range diseaseEffectRe.FindAllStringSubmatch(row[1], -1) {
		n := strings.NewReplacer(" ", "", ",", ".", "+", "").Replace(em[1])
		f, _ := strconv.ParseFloat(n, 64)
		d.PerHour[vitals[ID(em[2])]] = f
	}
	if m := diseaseDurationRe.FindStringSubmatch(row[2]); m != nil {
		d.DurationHours = atoi(m[1])
	}
	if f, ok := diseaseForum[d.ID]; ok {
		d.PerHour, d.DurationHours, d.Source = f.perHour, f.duration, "forum"
	} else if len(d.PerHour) == 0 {
		log.Add("Maladies", "%s : effet illisible « %s »", d.ID, strings.TrimSpace(row[1]))
	}
	for _, ref := range fileLinkRe.FindAllString(row[3], -1) {
		d.Remedies = appendUnique(d.Remedies, ID(refNames(ref)[0]))
	}
	d.Severity = diseaseSeverity[d.ID]
	if d.Severity == 0 {
		d.Source = "guess"
		log.Add("Valeurs devinées", "%s : gravité inconnue (absente de forum:42189.1)", d.ID)
	}
	return d
}
