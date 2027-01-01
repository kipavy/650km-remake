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
// crawl-jeu_fabrication.html (+ __id=11, __id=12, …_id_15, *-craft-*). Le sous-menu est par catégorie d'objet ; sections
// vues avec du contenu : Objets (16), Armes (11), Bidouilles (12), Vêtements (15). Le formulaire est POST /jeu/fabriquer_objet.html (quantite, fabricable).

// fabCat is one entry of #menu-fabrication: the ?id= of the capture, its label, the <h2> of its section (guess except
// for Objets, [D]fabrication.html?id=16, and Vêtements, joueur/pages …goto-jeu_fabrication.html_id_15; Armes and Bidouilles
// have several sections, fabSectionOf) and the item categories it lists. The retro has no camp category.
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

// fabDescriptions are the descriptions (HTML) the captures show in the tooltip of the product: Objets (?id=16), Armes and
// Bidouilles (joueur/pages crawl-jeu_fabrication.html__id=11 and __id=12).
var fabDescriptions = map[string]string{
	"carte_au_tresor": "Il s'agit des 4 morceaux de carte de la chasse au trésor réunis en un parchemin.",
	"fronde":          "Une simple fronde en bois. <br> Dégâts : 5 | Solidité : 20 | Chasse : +1",
	"sagaie":          "Une arme d'hast en bois et rudimentaire mais efficace. <br> Dégâts : 7 | Défense : 6 | Solidité : 20 | Chasse : +1",
	"ficelle":         "Peut être fabriquée à partir de feuilles tressées.",
	"hamecon":         "Nécessaire à la fabrication de certains matériels de pêche.",
}

// fabWeaponSections are the div.fabrication of Armes, in page order, by weapon type (crawl-jeu_fabrication.html__id=11,
// 2027-01-01); the shields and their place are a guess. jet (thrown) and munitions are told by fabSectionOf.
var fabWeaponSections = []struct{ Type, Title string }{
	{"distance", "Fabriquer des armes à distance"},
	{"corps_a_corps", "Fabriquer des armes au corps à corps"},
	{"hast", "Fabriquer des armes d'hast"},
	{"jet", "Fabriquer des armes de jet"},
	{"munitions", "Fabriquer des armes munitions"},
	{"shield", "Fabriquer des boucliers"}, // guess
}

// fabSectionOf is the place and the <h2> of the div.fabrication that lists the item on the page of cat. The retro splits a
// page in sections: Armes by weapon type (fabWeaponSections), Bidouilles by the sub-menu of bidouilles.html (« bidouilles
// de fixation » then « bidouilles de pêche », crawl-jeu_fabrication.html__id=12; the other titles and the order, that of
// the sub-menu, are a guess). The other pages have one section, cat.Title.
func fabSectionOf(cat *fabCat, it content.Item) (int, string) {
	switch cat.ID {
	case 11:
		typ := it.WeaponType
		switch {
		case it.Category == "shield":
			typ = "shield"
		case strings.HasPrefix(it.ID, "boomerang_"):
			typ = "jet"
		case it.Slot == "":
			typ = "munitions"
		}
		for i, sec := range fabWeaponSections {
			if sec.Type == typ {
				return i, sec.Title
			}
		}
		return len(fabWeaponSections), cat.Title
	case 12:
		for _, d := range invPages {
			if d.Path != "/jeu/bidouilles.html" {
				continue
			}
			for i, sub := range d.Subs {
				if sub.Slug == it.Subcategory {
					if sub.Slug == "matiere_premiere" {
						return i, "Fabriquer des bidouilles de matière première" // the same capture
					}
					r := []rune(sub.Title)
					return i, "Fabriquer des " + strings.ToLower(string(r[:1])) + string(r[1:])
				}
			}
			return len(d.Subs), cat.Title
		}
	}
	return 0, cat.Title
}

// fabItem is the product of a recipe as the page files it: the lead balls are quest objects made under « bidouilles
// d'outillage » (retro, news of 2026-12-23), a resource (cristaux luminescents) goes with the raw materials (guess).
func (s *server) fabItem(id string) content.Item {
	it := s.content.Items[id]
	if _, ok := s.content.Resources[id]; ok {
		it.Category, it.Subcategory = "bidouille", "matiere_premiere"
	} else if id == "billes_de_plomb" {
		it.Category, it.Subcategory = "bidouille", "outillage"
	}
	return it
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

// fabSection is one div.fabrication: its <h2> and its recipes.
type fabSection struct {
	order   int
	Title   string
	Recipes []fabRecipe
}

// fabMessage is one line of #message-information: the retro puts the quantity and the object in bold, after « Vous avez
// fabriqué » (joueur/pages 2026-12-01T17-32-07-190Z-craft-30).
type fabMessage struct{ Plain, Bold string }

type fabricationData struct {
	pageBase
	Menu     []invMenuEntry
	Sections []fabSection
	Info     []fabMessage
}

// tip is the HTML of an affiche() tooltip: the bold name, then the line.
func tip(name, line string) string {
	return tipHTML(name, html.EscapeString(line))
}

// tipHTML is tip with a line that is already HTML (the descriptions of the captures carry a <br>).
func tipHTML(name, line string) string {
	return "<b>" + html.EscapeString(name) + "</b><br/>" + line
}

func (s *server) fabrication(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := fabricationData{pageBase: s.base(w, r, &st)}
	if d.Options.Modern {
		s.render(w, "fabrication", s.modernFab(r, d.pageBase, &st))
		return
	}
	var cat *fabCat
	for i := range fabCats {
		d.Menu = append(d.Menu, invMenuEntry{ID: fabCats[i].ID, Label: fabCats[i].Label})
		if strconv.Itoa(fabCats[i].ID) == r.URL.Query().Get("id") {
			cat = &fabCats[i]
		}
	}
	if f := d.Flash; f != nil && !f.Error {
		for _, m := range f.Messages {
			if rest, ok := strings.CutPrefix(m, "Vous avez fabriqué "); ok {
				d.Info = append(d.Info, fabMessage{"Vous avez fabriqué ", rest})
			} else {
				d.Info = append(d.Info, fabMessage{Bold: m})
			}
		}
	}
	if cat != nil { // without a known ?id= the retro shows the menu alone
		for _, rec := range game.Craftable(&st, game.EventContent(s.content, s.cfg, s.now())) {
			it := s.fabItem(rec.Item)
			if fabCatOf(it) != cat {
				continue
			}
			name := strings.ToLower(s.name(rec.Item))
			fr := fabRecipe{ID: rec.RetroID, Name: name, Image: s.image(rec.Item), Stock: st.Inventory[rec.Item],
				Tip: tipHTML(name, fabDescriptions[rec.Item])}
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
			order, title := fabSectionOf(cat, it)
			i := 0
			for i < len(d.Sections) && d.Sections[i].Title != title {
				i++
			}
			if i == len(d.Sections) {
				d.Sections = append(d.Sections, fabSection{order: order, Title: title})
			}
			d.Sections[i].Recipes = append(d.Sections[i].Recipes, fr)
		}
		sort.SliceStable(d.Sections, func(i, j int) bool { return d.Sections[i].order < d.Sections[j].order })
		for _, sec := range d.Sections {
			sort.Slice(sec.Recipes, func(i, j int) bool { return sec.Recipes[i].Name < sec.Recipes[j].Name })
			for i := range sec.Recipes {
				sec.Recipes[i].Side = "gauche"
				if i%2 == 1 {
					sec.Recipes[i].Side = "droit" // the captures have one recipe per section; two columns as the inventory pages (guess)
				}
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
		if c := fabCatOf(s.fabItem(item)); c != nil {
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
