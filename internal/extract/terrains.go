package extract

import (
	"regexp"
	"sort"
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

type terrainKind int

const (
	classic terrainKind = iota
	marine
	rare
	special
)

type terrainSheet struct {
	content.Terrain
	Kind    terrainKind
	Overlay bool              // a location that does not replace the terrain underneath
	Cells   map[string]string // island name -> raw cn<Island> value
}

var islandNames = []string{"Shaolan", "Mokona", "Inaho", "Karaho", "Melanah", "Namoha", "Nowel"}

func terrainSheets(dir string) ([]terrainSheet, error) {
	src, err := readPage(dir, "Terrains")
	if err != nil {
		return nil, err
	}
	alias, err := actionAliases(dir)
	if err != nil {
		return nil, err
	}
	var out []terrainSheet
	for _, s := range sections(src) {
		kind, ok := map[string]terrainKind{
			"Terrains classiques": classic, "Terrains marins": marine,
			"Terrains rares": rare, "Terrains spéciaux": special,
		}[s.Title]
		if !ok {
			continue
		}
		for _, t := range wikitext.Templates(s.Body, "Ficheterrain") {
			p := t.Params
			name := strings.TrimSpace(p["nom"])
			sh := terrainSheet{Kind: kind, Cells: map[string]string{}}
			sh.ID, sh.Name, sh.Source = ID(name), name, "wiki"
			sh.Color = strings.TrimSpace(p["couleur"])
			sh.Banner = firstFile(p["banniere"])
			sh.Image = terrainImage(sh.ID, name)
			sh.Marine = kind == marine || mapMarine[sh.ID] != ""
			sh.CampAllowed = strings.Contains(p["action"], "Installer son campement")
			// Capitale: « ne remplace pas le terrain d'origine » (lieu non officiel de la communauté). Les six frères: un frère
			// n'est sur sa case qu'à certaines heures (wiki:Les six frères) ; le rétro montre « Colline (C-6) » hors de ces
			// heures (joueur, 2026-12-01 11:46). Ni l'un ni l'autre ne remplace le terrain de la case.
			sh.Overlay = strings.Contains(p["action"], "ne remplace pas le terrain d'origine") || sh.ID == "les_six_freres"
			sh.Actions = terrainActions(p["action"], alias)
			sh.Animals = []string{}
			for _, a := range wikitext.Inner(p["bestiaire"], "animal") {
				sh.Animals = appendUnique(sh.Animals, ID(a))
			}
			for _, isl := range islandNames {
				if v, ok := p["cn"+isl]; ok {
					sh.Cells[isl] = v
				}
			}
			out = append(out, sh)
		}
	}
	return out, nil
}

func terrainActions(field string, alias map[string]string) []string {
	acts := []string{}
	add := func(name string) {
		id := ID(name)
		if a, ok := alias[id]; ok {
			id = a
		}
		if id != "" {
			acts = appendUnique(acts, id)
		}
	}
	for _, f := range wikitext.FileLinks(field) {
		add(cleanName(stem(f)))
	}
	for _, a := range wikitext.Inner(field, "action") {
		add(a)
	}
	for _, o := range terrainOtherActions {
		if o.re.MatchString(field) {
			for _, id := range o.ids {
				add(id)
			}
		}
	}
	return acts
}

var actionCellRe = regexp.MustCompile(`\[\[(?:Fichier|File|Image):([^\]|]+)[^\]]*\]\]\s*<br\s*/?>\s*([^\n|]+)`)

// actionAliases maps the id of an action icon file to the id of the action
// name printed under it in Actions.wiki ("Boir_de_l'eau.gif" -> boire_de_l_eau).
func actionAliases(dir string) (map[string]string, error) {
	src, err := readPage(dir, "Actions")
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, mm := range actionCellRe.FindAllStringSubmatch(src, -1) {
		from, to := ID(cleanName(stem(mm[1]))), ID(wikitext.PlainText(mm[2]))
		if from != to && to != "" {
			m[from] = to
		}
	}
	return m, nil
}

// Terrains extracts every terrain sheet of Terrains.wiki.
func Terrains(dir string) ([]content.Terrain, error) {
	sheets, err := terrainSheets(dir)
	if err != nil {
		return nil, err
	}
	var out []content.Terrain
	for _, s := range sheets {
		out = append(out, s.Terrain)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func appendUnique(list []string, s string) []string {
	for _, v := range list {
		if v == s {
			return list
		}
	}
	return append(list, s)
}

// mapMarine lists rare terrains that the island map captions count as
// maritime although Terrains.wiki files them as land.
var mapMarine = map[string]string{
	"ilot":           "Melanah : 7 lagons + l'îlot = 8 maritimes",
	"rocher_pourpre": "Namoha : 18 lagons + le rocher pourpre = 19 maritimes ; « jumeau » du Lagon",
}

// terrainImageFix maps terrains whose Modèle:Ficheterrain icon ([[Fichier:{{{nom}}}.png]])
// has another case in the archived wiki files.
var terrainImageFix = map[string]string{"arbre_creux": "Arbre_Creux.png"}

// terrainImage returns the terrain icon drawn by Modèle:Ficheterrain.
func terrainImage(id, name string) string {
	if f, ok := terrainImageFix[id]; ok {
		return f
	}
	return fileName(name + ".png")
}
