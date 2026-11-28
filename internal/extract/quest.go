package extract

import (
	"strings"

	"km650/internal/content"
	"km650/internal/wikitext"
)

const (
	questPage    = "Objets de quête"
	questSection = "La carte au trésor"
	// questCategory is the category of the quest objects (fabrication.html?id=16, objets_quete.html).
	questCategory = "quete"
)

// treasureMapID is the item whose fabricable id is read in the capture (fabrication.html?id=16: hidden fabricable=284).
const (
	treasureMapID      = "carte_au_tresor"
	treasureMapRetroID = 284
	// guessRecipeRetroIDMin is where the ids we gave to the other recipes start (guess: they change when a recipe is added).
	guessRecipeRetroIDMin = 5000
)

// questItems extracts the treasure map and its four pieces from « Objets de quête » (section « La carte au trésor »):
// each row is an object (image, <h3> name); the « Se Fabrique » cell of the map lists the pieces. Only the objects that
// take part in that recipe are kept (the parchment and the chest cannot be held in the remake yet).
func questItems(dir string, log *Log) ([]content.Item, []content.Recipe, error) {
	src, err := readPage(dir, questPage)
	if err != nil {
		return nil, nil, err
	}
	type row struct {
		item content.Item
		made string // the « Effet » and « Note » cells, with « Se Fabrique : »
	}
	var rows []row
	known := map[string]string{} // image file or id -> item id
	for _, s := range sections(src) {
		if s.Title != questSection {
			continue
		}
		for _, r := range wikitext.Table(s.Body) {
			if len(r) < 3 {
				continue
			}
			m := itemNameRe.FindStringSubmatch(r[1])
			if m == nil {
				continue
			}
			name := wikitext.PlainText(m[1])
			it := content.Item{ID: ID(name), Name: name, Image: firstFile(r[0]), Category: questCategory, Source: "wiki"}
			rows = append(rows, row{it, strings.Join(r[2:], "\n")})
			known[it.Image], known[it.ID] = it.ID, it.ID
		}
	}
	var items []content.Item
	var recipes []content.Recipe
	keep := map[string]bool{}
	for _, r := range rows {
		if !strings.Contains(r.made, "Se Fabrique") {
			continue
		}
		rec := content.Recipe{Item: r.item.ID, Needs: map[string]int{}, Count: 1, Source: "wiki"}
		ok := true
		for _, in := range ingredients(r.made) {
			id := ""
			for _, n := range in.Names {
				if i := known[ID(n)]; i != "" {
					id = i
				} else if i := known[fileName(n)+".gif"]; i != "" {
					id = i
				}
			}
			if id == "" {
				log.Add(topicItems, "recette %s ignorée : ingrédient %q inconnu", r.item.ID, strings.Join(in.Names, " / "))
				ok = false
				break
			}
			rec.Needs[id] += in.Qty
		}
		if ok && len(rec.Needs) > 0 {
			recipes = append(recipes, rec)
			keep[r.item.ID] = true
			for id := range rec.Needs {
				keep[id] = true
			}
		}
	}
	for _, r := range rows {
		if keep[r.item.ID] {
			items = append(items, r.item)
		}
	}
	return items, recipes, nil
}
