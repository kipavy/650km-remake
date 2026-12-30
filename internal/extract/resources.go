package extract

import (
	"regexp"
	"sort"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

var (
	spoilRe = regexp.MustCompile(`(\d+)\s*unités? perdues? par jour`)
	eatRe   = regexp.MustCompile(`(?i)(Faim|Soif|Santé|Hygiène|Énergie)\s*:\s*([+-]?\d+)\s*%`)
	vitals  = map[string]content.Vital{
		"faim": content.Faim, "soif": content.Soif, "sante": content.Sante,
		"hygiene": content.Hygiene, "energie": content.Energie,
	}
)

// resourcePages are read in order; the first page defining an id wins.
var resourcePages = []string{"Ressources de base", "Ressources minérales", "Ressources végétales", "Ressources chimiques"}

// resourceCategories gives the retro inventory category (inventaire.html?id=2|58|30|74) of each resource page.
var resourceCategories = map[string]string{
	"Ressources de base": "base", "Ressources minérales": "minerale", "Ressources végétales": "vegetale", "Ressources chimiques": "chimique",
}

// Resources extracts base, mineral, plant and chemical resources.
func Resources(dir string) ([]content.Resource, error) {
	return resources(dir, nil)
}

func resources(dir string, log *Log) ([]content.Resource, error) {
	seen := map[string]bool{}
	var out []content.Resource
	for _, title := range resourcePages {
		src, err := readPage(dir, title)
		if err != nil {
			return nil, err
		}
		for _, s := range sections(src) {
			for _, table := range wikitext.Tables(s.Body) {
				for _, row := range table {
					r, ok := resourceRow(row, s.Title == "Consommables")
					if !ok {
						continue
					}
					r.Category = resourceCategories[title]
					if s.Title != "Evènements" && title != "Ressources de base" {
						r.Found, r.Book = whereFound(row)
					}
					if seen[r.ID] {
						log.Add("Ressources", "%s présente deux fois (%s) ; première occurrence gardée", r.ID, title)
						continue
					}
					seen[r.ID] = true
					out = append(out, r)
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

var (
	terrainRefRe = regexp.MustCompile(`\{\{terrain\|([^}|]+)`)
	mineralRefRe = regexp.MustCompile(`Livre de minéralogie (\d)`)
)

// whereFound reads the « Location » and « Livre nécessaire » of a plant or a mineral; the Labyrinthe des Ruines is not a
// terrain (its rooms give the resource).
func whereFound(row []string) (terrains []string, book string) {
	for _, cell := range row {
		for _, m := range terrainRefRe.FindAllStringSubmatch(cell, -1) {
			if id := ID(m[1]); id != "labyrinthe_des_ruines" {
				terrains = appendUnique(terrains, id)
			}
		}
		if m := mineralRefRe.FindStringSubmatch(cell); m != nil {
			book = "livre_de_mineralogie_" + m[1]
		}
	}
	return terrains, book
}

func resourceRow(row []string, consumable bool) (content.Resource, bool) {
	all := strings.Join(row, "\n")
	m := itemNameRe.FindStringSubmatch(all)
	if m == nil || len(row) == 0 {
		return content.Resource{}, false
	}
	name := wikitext.PlainText(m[1])
	r := content.Resource{ID: ID(name), Name: name, Image: firstFile(row[0]), Consumable: consumable, Source: "wiki"}
	if f, ok := resourceImageFix[r.ID]; ok {
		r.Image = f
	}
	if sm := spoilRe.FindStringSubmatch(all); sm != nil {
		r.SpoilPerDay = atoi(sm[1])
	}
	for _, em := range eatRe.FindAllStringSubmatch(all, -1) {
		if r.Eat == nil {
			r.Eat = map[content.Vital]int{}
		}
		r.Eat[vitals[ID(em[1])]] = atoi(strings.TrimPrefix(em[2], "+"))
	}
	if r.Eat != nil {
		r.Consumable = true
	}
	return r, true
}

// resourceImageFix replaces resource icons whose file (an uploaded number such as
// 71125274.gif) was not archived by the archived icon named after the resource.
var resourceImageFix = map[string]string{
	"bois":              "Bois.gif",
	"fruits_et_legumes": "Fruits_et_légumes.gif",
	"scabieuse_succise": "Scabieuse_Succise.gif",
	"silex":             "Silex.gif",
	"tissu":             "Tissu.gif",
}
