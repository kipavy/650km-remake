package extract

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const adventurePoints = "point_d_aventure"

// lootRe matches "30 {{objet|Viande|Ressources de base}}" in a ficheanimal "donne" field.
var (
	lootRe  = regexp.MustCompile(`(\d+)\s*(\{\{[Oo]bjet\|[^}]*\}\})`)
	objetRe = regexp.MustCompile(`\{\{[Oo]bjet\|([^|}]*)[^}]*\}\}`)
)

// animalRetroAP are the adventure points read on the retro combat.html (« Belle chasse, vous récupérez 2 unité(s) de point
// d'aventure », joueur/pages 2026-11-29T23-26-02-004Z-combat), where the wiki loot gives none.
var animalRetroAP = map[string]int{
	"araignee_matoutou": 2,
}

// Animals extracts the animal sheets of Animaux.wiki (Modèle:Ficheanimal and
// Modèle:Ficheanimal marin). Adventure points found in the loot go to AP.
func Animals(dir string) ([]content.Animal, error) {
	return animals(dir, nil)
}

func animals(dir string, log *Log) ([]content.Animal, error) {
	src, err := readPage(dir, "Animaux")
	if err != nil {
		return nil, err
	}
	var out []content.Animal
	for _, tmpl := range []string{"ficheanimal", "ficheanimal marin"} {
		for _, t := range wikitext.Templates(src, tmpl) {
			p := t.Params
			name := strings.TrimSpace(p["nom"])
			a := content.Animal{
				ID: ID(name), Name: name, Image: fileName(name + ".gif"),
				Level:     atoi(p["niveau"]),
				AttackMin: atoi(p["minattaque"]), AttackMax: atoi(p["maxattaque"]),
				LifeMin: atoi(p["minvie"]), LifeMax: atoi(p["maxvie"]),
				Loot:   map[string]int{},
				Marine: tmpl == "ficheanimal marin",
				Source: "wiki",
			}
			for _, m := range lootRe.FindAllStringSubmatch(p["donne"], -1) {
				id := ID(refNames(m[2])[0])
				if id == adventurePoints {
					a.AP += atoi(m[1])
					continue
				}
				a.Loot[id] += atoi(m[1])
			}
			if ap, ok := animalRetroAP[a.ID]; ok {
				a.AP = ap
			}
			if len(a.Loot) == 0 {
				log.Add("Animaux", "%s : aucun butin lisible dans « %s »", a.ID, p["donne"])
			}
			if hunt, bait := animalPlaces(p, "chasselieu"), animalPlaces(p, "appatlieu"); len(hunt) > 0 || len(bait) > 0 {
				if a.Bait = ID(strings.TrimSpace(p["appat"])); a.Bait != "" {
					for i := range bait {
						if bait[i] == "temple" { // the terrain of Namoha
							bait[i] = "temple_des_devs"
						}
					}
					a.BaitPlaces = bait
				}
				log.Add("Animaux : lieux de chasse non modélisés", "%s : %s", a.ID, strings.Join(hunt, ", "))
			}
			if note := strings.TrimSpace(p["note"]); note != "" {
				log.Add("Non modélisé", "animal %s : note « %s »", a.ID, wikitext.PlainText(objetRe.ReplaceAllString(note, "$1")))
			}
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// animalPlaces returns the terrain ids of the numbered fields prefix1, prefix2…
func animalPlaces(p map[string]string, prefix string) []string {
	var out []string
	for i := 1; ; i++ {
		v, ok := p[prefix+strconv.Itoa(i)]
		if !ok {
			return out
		}
		if id := ID(v); id != "" {
			out = append(out, id)
		}
	}
}
