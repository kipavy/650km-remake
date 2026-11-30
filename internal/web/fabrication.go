package web

import (
	"html"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"km650/internal/content"
	"km650/internal/game"
)

// ---- fabrication ----
//
// Sources : sources/retro/2026-11-28-details/pages/jeu/fabrication.html (+ ?id=7|11|12|13|15|16) et joueur/pages
// crawl-jeu_fabrication.html. Le sous-menu est par catégorie d'objet ; la seule section vue avec du contenu est Objets (16),
// la carte au trésor. Le formulaire est POST /jeu/fabriquer_objet.html (quantite, fabricable).

// fabCat is one entry of #menu-fabrication: the ?id= of the capture, its label, the <h2> of its section (guess except
// for Objets, [D]fabrication.html?id=16, and Vêtements, joueur/pages …goto-jeu_fabrication.html_id_15) and the item categories it lists. The retro has no camp category.
type fabCat struct {
	ID         int
	Label      string
	Title      string
	Categories []string
}

var fabCats = []fabCat{
	{11, "Armes", "Fabriquer des armes", []string{"weapon", "shield"}},
	{7, "Artefacts", "Fabriquer des artefacts", []string{"artefact"}},
	{12, "Bidouilles", "Fabriquer des bidouilles", []string{"bidouille"}},
	{16, "Objets", "Fabriquer des objets de quête", []string{"quete"}},
	{13, "Outils", "Fabriquer des outils", []string{"tool"}},
	{15, "Vêtements", "Fabriquer des vêtements en tissu", []string{"clothing"}}, // retro: joueur/pages …2026-11-29T23-00-26-145Z-goto-jeu_fabrication.html_id_15
}

// fabDescriptions are the descriptions the captures show in the tooltip of the product.
var fabDescriptions = map[string]string{
	"carte_au_tresor": "Il s'agit des 4 morceaux de carte de la chasse au trésor réunis en un parchemin.",
}

func fabCatOf(it content.Item) *fabCat {
	for i := range fabCats {
		for _, c := range fabCats[i].Categories {
			if c == it.Category {
				return &fabCats[i]
			}
		}
	}
	return nil
}

type fabIngredient struct {
	Name, Image, Tip string
	Need             int
}

type fabRecipe struct {
	Side        string // gauche or droit
	ID          int    // fabricable=
	Name, Image string
	Tip         string
	Stock       int
	Ingredients []fabIngredient
	// Confirm: an ingredient is missing, the retro asks before trying to build the intermediates (confirmation()).
	Confirm bool
}

type fabricationData struct {
	pageBase
	Menu    []invMenuEntry
	Title   string
	Recipes []fabRecipe
}

// tip is the HTML of an affiche() tooltip: the bold name, then the line.
func tip(name, line string) string {
	return "<b>" + html.EscapeString(name) + "</b><br/>" + html.EscapeString(line)
}

func (s *server) fabrication(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := fabricationData{pageBase: s.base(w, r, &st)}
	var cat *fabCat
	for i := range fabCats {
		d.Menu = append(d.Menu, invMenuEntry{ID: fabCats[i].ID, Label: fabCats[i].Label})
		if strconv.Itoa(fabCats[i].ID) == r.URL.Query().Get("id") {
			cat = &fabCats[i]
		}
	}
	if cat != nil { // without a known ?id= the retro shows the menu alone
		d.Title = cat.Title
		for _, rec := range game.Craftable(&st, s.content) {
			it := s.content.Items[rec.Item]
			if fabCatOf(it) != cat {
				continue
			}
			name := strings.ToLower(s.name(rec.Item))
			fr := fabRecipe{ID: rec.RetroID, Name: name, Image: s.image(rec.Item), Stock: st.Inventory[rec.Item],
				Tip: tip(name, fabDescriptions[rec.Item])}
			ids := make([]string, 0, len(rec.Needs))
			for id := range rec.Needs {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			for _, id := range ids {
				in := strings.ToLower(s.name(id))
				have := st.Inventory[id]
				fr.Ingredients = append(fr.Ingredients, fabIngredient{Name: in, Image: s.image(id), Need: rec.Needs[id],
					Tip: tip(in, strconv.Itoa(have)+" en stock")})
				fr.Confirm = fr.Confirm || have < rec.Needs[id]
			}
			d.Recipes = append(d.Recipes, fr)
		}
		sort.Slice(d.Recipes, func(i, j int) bool { return d.Recipes[i].Name < d.Recipes[j].Name })
		for i := range d.Recipes {
			d.Recipes[i].Side = "gauche"
			if i%2 == 1 {
				d.Recipes[i].Side = "droit" // the capture has one recipe; two columns as the inventory pages (guess)
			}
		}
	}
	s.render(w, "fabrication", d)
}

// craftPost is POST /jeu/fabriquer_objet.html (quantite, fabricable): it crafts quantite units of the recipe whose retro id
// is fabricable, building the missing intermediates (game.Craft), and goes back to the section of the product.
func (s *server) craftPost() http.HandlerFunc {
	const page = "/jeu/fabrication.html"
	return s.postHandlerTo(page, func(form url.Values) (mutation, string, string) {
		f, bad := formFields(form, "quantite", "fabricable")
		if bad != "" {
			return nil, bad, page
		}
		id, err := strconv.Atoi(f["fabricable"])
		item := ""
		for _, r := range s.content.Recipes {
			if err == nil && id > 0 && r.RetroID == id {
				item = r.Item
			}
		}
		if item == "" {
			return nil, "Cette fabrication n'existe pas.", page
		}
		back := page
		if c := fabCatOf(s.content.Items[item]); c != nil {
			back += "?id=" + strconv.Itoa(c.ID)
		}
		n, err := strconv.Atoi(f["quantite"])
		if err != nil {
			return nil, "Quantité invalide.", back
		}
		return func(st *game.State) (game.Result, error) {
			return game.Craft(st, s.content, s.cfg, item, n, s.now())
		}, "", back
	})
}
