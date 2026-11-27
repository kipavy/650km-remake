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

// diseaseSeverity gives the severity level (1..4) of each disease. Only
// diarrhée (1) and tuberculose (4) are sourced (forum:46409); the rest follows
// the research recommendation (docs/research/2026-11-27-mecaniques.md §4).
var diseaseSeverity = map[string]int{
	"diarrhee": 1, "tuberculose": 4,
	"rhume": 1, "abces": 1,
	"fievre": 2, "angine": 2, "infection": 2,
	"bronchite": 3, "asthme": 3,
	"grippe":       4,
	"poison_leger": 1, "poison_virulent": 3,
}

var sourcedSeverity = map[string]bool{"diarrhee": true, "tuberculose": true}

// diseaseEffectGuess fills effects the wiki leaves as "???".
var diseaseEffectGuess = map[string]map[content.Vital]float64{
	"poison_leger": {content.Sante: -2},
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
	if len(d.PerHour) == 0 {
		if g, ok := diseaseEffectGuess[d.ID]; ok {
			d.PerHour, d.Source = g, "guess"
			log.Add("Valeurs devinées", "%s : effet %v par heure (guess), le wiki indique « %s »", d.ID, g, strings.TrimSpace(row[1]))
		} else {
			log.Add("Maladies", "%s : effet illisible « %s »", d.ID, strings.TrimSpace(row[1]))
		}
	}
	if m := diseaseDurationRe.FindStringSubmatch(row[2]); m != nil {
		d.DurationHours = atoi(m[1])
	}
	for _, ref := range fileLinkRe.FindAllString(row[3], -1) {
		d.Remedies = appendUnique(d.Remedies, ID(refNames(ref)[0]))
	}
	d.Severity = diseaseSeverity[d.ID]
	if !sourcedSeverity[d.ID] {
		d.Source = "guess"
		log.Add("Valeurs devinées", "%s : gravité %d (guess, recherche §4)", d.ID, d.Severity)
	}
	return d
}
