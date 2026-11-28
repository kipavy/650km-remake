package extract

import (
	"fmt"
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

// questRetro are the object ids and icons of the quest objects as the capture shows them (fabrication.html?id=16:
// objets/280..284/<icon>.gif, copied byte for byte under assets/media/7/data/objets/). 284, the carte au trésor, is also the
// fabricable= of its recipe. The pieces take part in no other recipe.
var questRetro = map[string]struct {
	ID    int
	Image string
}{
	"morceau_de_carte_1": {280, "media/7/data/objets/280/2816365.gif"},
	"morceau_de_carte_2": {281, "media/7/data/objets/281/79719309.gif"},
	"morceau_de_carte_3": {282, "media/7/data/objets/282/14325004.gif"},
	"morceau_de_carte_4": {283, "media/7/data/objets/283/95725900.gif"},
	"carte_au_tresor":    {284, "media/7/data/objets/284/80812319.gif"},
}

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
	log.Add("Non modélisé", "morceaux de carte 1 à 4 : selon le wiki (Objets de quête), ils tombent au hasard en se déplaçant, après le Vieux parchemin pirate ; ni le parchemin ni ce tirage ne sont modélisés, les morceaux sont introuvables en jeu (à suivre : plan 4)")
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
			if q, ok := questRetro[r.item.ID]; ok {
				r.item.Image, r.item.RetroID, r.item.RetroIDSource = q.Image, q.ID, "retro"
			} else {
				return nil, nil, fmt.Errorf("extract: quest object %q has no capture id: add it to questRetro", r.item.ID)
			}
			items = append(items, r.item)
		}
	}
	return items, recipes, nil
}
