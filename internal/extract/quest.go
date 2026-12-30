package extract

import (
	"fmt"
	"regexp"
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
// each row is an object (image, <h3> name); the « Se Fabrique » cell of the map lists the pieces, which carry the ids of
// the capture. The other objects of the page follow, without id nor recipe (questObjects): nothing gives them before plan 4.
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
	// Plan 4: every other object of the page, once and for all, so that the sub-plans (quests, Nowel, Haka) find them.
	for _, it := range questObjects(src) {
		if !keep[it.ID] {
			items = append(items, it)
		}
	}
	items = append(items, templeItems...)
	items = append(items, content.Item{ID: "fleches_de_cupidon", Name: "Flèches de Cupidon", Image: "Flèches.gif", Category: "weapon", Subcategory: "armes",
		Attack: 14, Source: "guess"}) // the page of the ruins and the forum only name them
	return items, recipes, nil
}

// level1Re is a level-1 heading (=Les diapos de vacances=), which sections() keeps in the body of the previous section.
var level1Re = regexp.MustCompile(`(?m)^=[^=].*[^=]=\s*$`)

// solidityRe is the solidity of the tools of a quest (« Solidité : 15 »).
var solidityRe = regexp.MustCompile(`Solidité\s*:\s*(\d+)`)

// questObjects lists every object of « Objets de quête », in page order, first occurrence of an id kept: the rows of
// the tables of a quest section (image, <h3> name) and the sections that are an object themselves (title = name, the
// body an image and a description, as « Gant vert »). The sections that only group objects are skipped.
func questObjects(src string) []content.Item {
	var out []content.Item
	seen := map[string]bool{}
	add := func(name, image string) {
		image = strings.ReplaceAll(image, `\'`, "'") // [[Image:Saucisson_\'Justin_Boudou\'.gif]]
		it := content.Item{ID: ID(name), Name: name, Image: image, Category: questCategory, Source: "wiki"}
		if it.ID != "" && !seen[it.ID] {
			seen[it.ID] = true
			out = append(out, it)
		}
	}
	for _, s := range sections(src) {
		if s.Level < 2 {
			continue
		}
		body := strings.TrimSpace(level1Re.ReplaceAllString(s.Body, ""))
		if itemNameRe.MatchString(body) {
			for _, t := range wikitext.Tables(body) {
				for _, r := range t {
					if len(r) < 2 {
						continue
					}
					if m := itemNameRe.FindStringSubmatch(r[1]); m != nil {
						n := len(out)
						add(strings.TrimSpace(wikitext.PlainText(m[1])), firstFile(r[0]))
						if d := solidityRe.FindStringSubmatch(strings.Join(r, "\n")); d != nil && len(out) > n {
							out[n].Durability = atoi(d[1])
						}
					}
				}
			}
			continue
		}
		if body == "" || strings.HasPrefix(body, "Les objets qui apparaissent") {
			continue
		}
		name := strings.TrimSpace(wikitext.PlainText(s.Title))
		if r := []rune(name); len(r) > 0 {
			name = strings.ToUpper(string(r[0])) + string(r[1:]) // « clé de feu », « saucisson 'Justin Boudou' »
		}
		add(name, firstFile(body))
	}
	return out
}
