package web

import (
	"errors"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"html/template"

	"km650/internal/content"
	"km650/internal/game"
)

// ---- interface moderne ----
//
// A second look for the game pages, chosen in options.html (UserOptions.Modern); the 2009 one stays the default. The idea
// comes from the 2027 interface of the retro, the design and the code are ours. moderne.tmpl is the layout; a page with a
// template m_<page>.tmpl has its own modern version, any other shows its original content in the modern layout.

const modernLayout = "moderne.tmpl"

// modernFile reports whether a template file belongs to the modern interface only.
func modernFile(base string) bool { return base == modernLayout || strings.HasPrefix(base, "m_") }

// modernFallback is the "page" of a page without m_ template.
const modernFallback = `{{define "page"}}<div class="m-vieux">{{template "content" .}}</div>{{end}}`

// addModern adds to pages the modern version of every game page: "moderne/<page>", and "moderne/<page>/origine" (its
// original content) for a page that also has a m_ template.
func addModern(fsys fs.FS, pages map[string]*pageTemplate, shared, found []string, check func(page string, fs ...string)) {
	layout := "templates/" + modernLayout
	if _, err := fs.Stat(fsys, layout); err != nil {
		return // the file systems of the tests may have no modern interface
	}
	base := []string{layout}
	for _, f := range shared {
		if path.Base(f) != "layout_jeu.tmpl" {
			base = append(base, f)
		}
	}
	for _, p := range found {
		if slices.Contains(publicPages, p) {
			continue
		}
		files := append(slices.Clone(base), "templates/"+p+".tmpl")
		check("moderne/"+p, files...)
		old := template.Must(template.Must(template.ParseFS(fsys, files...)).New("repli").Parse(modernFallback))
		own := "templates/m_" + p + ".tmpl"
		if _, err := fs.Stat(fsys, own); err != nil {
			pages["moderne/"+p] = old
			continue
		}
		files = append(slices.Clone(base), own)
		check("moderne/"+p, files...)
		pages["moderne/"+p] = template.Must(template.ParseFS(fsys, files...))
		pages["moderne/"+p+"/origine"] = old
	}
}

// modernPage is the key of the modern version of page name for the data of a page, "" for the original interface.
func (b pageBase) modernPage(name string) string {
	switch {
	case !b.Options.Modern:
		return ""
	case b.Original:
		return "moderne/" + name + "/origine"
	}
	return "moderne/" + name
}

// gaugeView is a gauge of the top bar.
type gaugeView struct {
	Name, Icon, Level string
	Value             int
}

var gaugeIcons = map[content.Vital]string{content.Energie: "⚡", content.Sante: "♥", content.Faim: "🍖", content.Soif: "💧", content.Hygiene: "🧼"}

func gaugesOf(st *game.State) []gaugeView {
	view := func(v content.Vital, name string) gaugeView {
		n := min(max(st.Vitals[v], 0), 100)
		_, level := vitalLevel(v, n)
		return gaugeView{Name: name, Icon: gaugeIcons[v], Level: level, Value: n}
	}
	out := []gaugeView{view(content.Energie, "Énergie")}
	for _, vn := range vitalNames {
		out = append(out, view(vn.v, vn.name))
	}
	return out
}

// ---- jouer ----

// aroundCell is one of the 9 cells of « Ma case ».
type aroundCell struct {
	Here              bool
	MoveID            int // action.html?id= of the arrow, 0 off the map
	Dir, DirName      string
	Arrow, Name, Tile string
}

type wornView struct {
	Slot, Label string
	Shape       string // silhouette of an empty box, images/equipement/<shape>_grand.gif
	View        *slotView
}

type teaView struct {
	ID, Qty int
	Image   string
}

// modernJeu is the part of jeuData that only m_jouer.tmpl reads.
type modernJeu struct {
	Around []aroundCell
	Worn   []wornView
	Tea    *teaView
}

const teaItem = "sachet_de_the"

var moveArrows = map[string]string{"no": "↖", "n": "↑", "ne": "↗", "o": "←", "e": "→", "so": "↙", "s": "↓", "se": "↘"}

// wornOrder is the order of the equipment boxes, the tool included (the original page does not draw it).
var wornOrder = []string{"tete", "arme", "corps", "bouclier", "main_droite", "jambes", "main_gauche", "pieds", "outil"}

func (s *server) modernJeu(st *game.State) modernJeu {
	var m modernJeu
	for i, mv := range moveDirs {
		if i == 4 {
			t, _ := game.PlayerTerrainAt(st, s.content, st.Pos)
			m.Around = append(m.Around, aroundCell{Here: true, Name: t.Name, Tile: imgURL(t.Image)})
		}
		p := game.Pos{Island: st.Pos.Island, Row: st.Pos.Row + mv.dr, Col: st.Pos.Col + mv.dc}
		if p.Row < 0 || p.Row > 8 || p.Col < 0 || p.Col > 8 {
			m.Around = append(m.Around, aroundCell{})
			continue
		}
		c := aroundCell{MoveID: content.MoveRetroIDs[mv.dir], Dir: strings.ToUpper(mv.dir), DirName: mv.name, Arrow: moveArrows[mv.dir], Name: "Inexploré"}
		if game.IsVisited(st, p) { // as the map: a cell not seen yet stays unknown
			t, _ := game.PlayerTerrainAt(st, s.content, p)
			c.Name, c.Tile = t.Name, imgURL(t.Image)
		}
		m.Around = append(m.Around, c)
	}
	for _, slot := range wornOrder {
		w := wornView{Slot: slot, Label: slotLabels[slot], Shape: retroEquipSlots[slot]}
		if id := st.Equipped[slot]; id != "" {
			v := s.equippedView(st, slot, id)
			w.View = &v
		}
		m.Worn = append(m.Worn, w)
	}
	if n, id := st.Inventory[teaItem], s.content.Items[teaItem].RetroID; n > 0 && id > 0 {
		m.Tea = &teaView{ID: id, Qty: n, Image: s.image(teaItem)}
	}
	return m
}

// ---- équipement ----

type modernEquipData struct {
	invData
	Worn []wornView
}

// modernEquip fills d with the worn equipment and every other object of the sections of equipement.html.
func (s *server) modernEquip(d invData, def *invPageDef, st *game.State) modernEquipData {
	slotOf := map[string]string{}
	for slot, id := range st.Equipped {
		slotOf[id] = slot
	}
	for id, q := range st.Inventory {
		if p, _ := s.invPageOf(id); q <= 0 || p != def {
			continue
		}
		if e := s.invRow(st, id, q, slotOf); e.Equippable {
			e.EquipAction, e.CSRF = equipTarget(def, 0), d.CSRF
			d.Elements = append(d.Elements, e)
		}
	}
	sideBySide(d.Elements)
	d.Attack, d.Defense = game.Attack(st, s.content), game.Defense(st, s.content)
	return modernEquipData{d, s.modernJeu(st).Worn}
}

// equipBest is « Équiper le meilleur » of the modern page: the owned pieces that raise the attack or the defence. Each is
// worn by game.Equip, as with its own button; one that is refused or lowers the total is left alone.
func (s *server) equipBest(goal string) (mutation, string) {
	total := map[string]func(*game.State, *content.Content) int{"attaque": game.Attack, "defense": game.Defense}[goal]
	if total == nil {
		return nil, badRequest
	}
	return func(st *game.State) (game.Result, error) {
		var own []string
		for id, q := range st.Inventory {
			if it := s.content.Items[id]; q > 0 && it.Slot != "" && it.Slot != "outil" {
				own = append(own, id)
			}
		}
		sort.Strings(own)
		var worn []string
		for _, id := range own {
			before := *st // game.Equip replaces the state, it does not change the maps of the old one
			if err := game.Equip(st, s.content, s.cfg, id, s.now()); errors.Is(err, game.ErrRefused) {
				if st.InComa || game.Paused(st) {
					return game.Result{}, err
				}
				continue
			} else if err != nil {
				return game.Result{}, err
			}
			if total(st, s.content) <= total(&before, s.content) {
				*st = before
			} else {
				worn = append(worn, id)
			}
		}
		var names []string
		for _, id := range worn {
			if st.Equipped[s.content.Items[id].Slot] == id {
				names = append(names, strings.ToLower(s.name(id)))
			}
		}
		if len(names) == 0 {
			return game.Result{Messages: []string{"Vous portez déjà ce que vous avez de mieux."}}, nil
		}
		return game.Result{Messages: []string{"Vous équipez : " + strings.Join(names, ", ") + "."}}, nil
	}, ""
}

// ---- fabrication ----

type modernIngredient struct {
	Name, Image string
	Need, Have  int
}

type modernRecipe struct {
	ID, Cat, Lot, Max, Stock int // Max: batches the stock allows, without building intermediates
	Name, Image              string
	Ingredients              []modernIngredient
}

type modernSection struct {
	Short   string
	Recipes []modernRecipe
}

type modernFabData struct {
	pageBase
	Menu         []invMenuEntry
	Cat          string // category asked by ?id=
	Known, Ready int
	Sections     []modernSection
}

// modernFab lists every known recipe, by category then section, as the pages of the original interface together.
func (s *server) modernFab(r *http.Request, b pageBase, st *game.State) modernFabData {
	d := modernFabData{pageBase: b}
	type key struct{ cat, order int }
	type group struct {
		key
		modernSection
	}
	var groups []*group
	byTitle := map[string]*group{}
	rank := map[*fabCat]int{}
	for i := range fabCats {
		rank[&fabCats[i]] = i
		d.Menu = append(d.Menu, invMenuEntry{ID: fabCats[i].ID, Label: fabCats[i].Label})
		if id := strconv.Itoa(fabCats[i].ID); id == r.URL.Query().Get("id") {
			d.Cat = id
		}
	}
	for _, rec := range game.Craftable(st, game.EventContent(s.content, s.cfg, s.now())) {
		it := s.fabItem(rec.Item)
		cat := fabCatOf(it)
		if cat == nil {
			continue
		}
		m := modernRecipe{ID: rec.RetroID, Cat: cat.ID, Lot: max(rec.Count, 1), Max: game.MaxCraft, Stock: st.Inventory[rec.Item],
			Name: s.name(rec.Item), Image: s.image(rec.Item)}
		for id, need := range rec.Needs {
			have := st.Inventory[id]
			m.Ingredients = append(m.Ingredients, modernIngredient{Name: s.name(id), Image: s.image(id), Need: need, Have: have})
			m.Max = min(m.Max, have/max(need, 1))
		}
		if rec.MaxOwned > 0 {
			m.Max = min(m.Max, max(rec.MaxOwned-m.Stock, 0)/m.Lot)
		}
		sort.Slice(m.Ingredients, func(i, j int) bool { return m.Ingredients[i].Name < m.Ingredients[j].Name })
		d.Known++
		if m.Max > 0 {
			d.Ready++
		}
		order, title := fabSectionOf(cat, it)
		g := byTitle[title]
		if g == nil {
			g = &group{key: key{rank[cat], order}}
			short := []rune(strings.TrimPrefix(strings.TrimPrefix(title, "Fabriquer des "), "armes munitions"))
			if len(short) == 0 {
				short = []rune("munitions")
			}
			g.Short = strings.ToUpper(string(short[:1])) + string(short[1:])
			byTitle[title] = g
			groups = append(groups, g)
		}
		g.Recipes = append(g.Recipes, m)
	}
	sort.SliceStable(groups, func(i, j int) bool {
		a, b := groups[i].key, groups[j].key
		return a.cat < b.cat || (a.cat == b.cat && a.order < b.order)
	})
	for _, g := range groups {
		sort.Slice(g.Recipes, func(i, j int) bool { return g.Recipes[i].Name < g.Recipes[j].Name })
		d.Sections = append(d.Sections, g.modernSection)
	}
	return d
}

// ---- livres ----

type bookView struct {
	Name, Num, Image string
	Owned            bool
	num              int
}

type shelfView struct {
	Name  string
	Owned int
	Books []bookView
}

type modernBooksData struct {
	pageBase
	BooksOwned, BooksAll int
	Shelves              []shelfView
}

var bookNumber = regexp.MustCompile(`^(.*\S)\s+(\d+)$`)

var bookSeries = regexp.MustCompile(`^(?:Livre|Manuel) (?:de |du |d')`)

// shelfName is « Chasse » for « Livre de chasse ».
func shelfName(series string) string {
	r := []rune(bookSeries.ReplaceAllString(series, ""))
	return strings.ToUpper(string(r[:1])) + string(r[1:])
}

// modernBooks is the library: one shelf per series of books, the books alone together on the last one.
func (s *server) modernBooks(b pageBase, st *game.State) modernBooksData {
	const alone = "Autres"
	d := modernBooksData{pageBase: b}
	shelves := map[string]*shelfView{}
	for id, it := range s.content.Items {
		if it.Category != "book" {
			continue
		}
		bk := bookView{Name: it.Name, Image: s.image(id), Owned: st.Inventory[id] > 0}
		series := alone
		if m := bookNumber.FindStringSubmatch(it.Name); m != nil {
			series, bk.Num = m[1], m[2]
			bk.num, _ = strconv.Atoi(m[2])
		}
		sh := shelves[series]
		if sh == nil {
			sh = &shelfView{Name: shelfName(series)}
			shelves[series] = sh
		}
		sh.Books = append(sh.Books, bk)
		d.BooksAll++
		if bk.Owned {
			sh.Owned++
			d.BooksOwned++
		}
	}
	for _, sh := range shelves {
		sort.Slice(sh.Books, func(i, j int) bool {
			a, b := sh.Books[i], sh.Books[j]
			return a.num < b.num || (a.num == b.num && a.Name < b.Name)
		})
		d.Shelves = append(d.Shelves, *sh)
	}
	sort.Slice(d.Shelves, func(i, j int) bool {
		a, b := d.Shelves[i], d.Shelves[j]
		if (a.Name == alone) != (b.Name == alone) {
			return b.Name == alone
		}
		return a.Name < b.Name
	})
	return d
}
