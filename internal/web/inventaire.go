package web

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"

	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
)

// ---- pages d'inventaire ----
//
// Sources : les captures sources/retro/2026-11-28-details/pages/jeu/{inventaire,artefacts,bidouilles,livres,outils,
// objets_quete}.html (+ les variantes ?id=) et 2026-11-28-jeu/pages/jeu/equipement.html ; joueur/pages crawl-jeu_inventaire.html
// (ressources de base, avec le texte des lignes). Chaque page a son gabarit ; les lignes d'objet partagent « inv_bloc »
// (inventaire_commun.tmpl).

// invSub is one entry of #menu-fabrication: the ?id= of the capture, the content subcategory it shows, its label and
// the <h2> of its section.
type invSub struct {
	ID                 int
	Slug, Label, Title string
}

// invPageDef describes one inventory page.
type invPageDef struct {
	Path, Tmpl string
	// Title is the <h2> of the pages without sub-menu (guess: the captures of those pages are empty).
	Title string
	Subs  []invSub
	// Default is the index in Subs shown without ?id= (artefacts.html shows the characteristic artefacts, [D]artefacts.html).
	Default int
	// Resources: the page lists the resources (by category) rather than items.
	Resources bool
	// Categories of the items it lists.
	Categories []string
}

// The ids and labels are the captures'; the sections not captured with content have a guessed <h2>.
var invPages = []*invPageDef{
	{Path: "/jeu/inventaire.html", Tmpl: "inventaire", Resources: true, Subs: []invSub{
		{2, "base", "De base", "Ressources de base"}, // crawl-jeu_inventaire.html
		{74, "chimique", "Chimiques", "Ressources chimiques"}, {58, "minerale", "Minérales", "Ressources minérales"},
		{30, "vegetale", "Végétales", "Ressources végétales"}, // guess : h2 des trois dernières
	}},
	{Path: "/jeu/artefacts.html", Tmpl: "artefacts", Categories: []string{"artefact"}, Default: 1, Subs: []invSub{
		{35, "amelioration", "Amélioration", "Artefacts d'amélioration"}, {8, "caracteristique", "Caractéristique", "Artefacts de caractéristiques"},
		{37, "chasse", "Chasse", "Artefacts de chasse"}, {6, "ressource", "Ressource", "Artefacts de ressources"},
		{36, "recherche", "Recherche", "Artefacts de recherche"}, {1, "sante", "Santé", "Artefacts de santé"},
		{5, "speciaux", "Spéciaux", "Artefacts spéciaux"},
	}},
	{Path: "/jeu/livres.html", Tmpl: "livres", Title: "Livres", Categories: []string{"book"}},
	{Path: "/jeu/equipement.html", Tmpl: "equipement", Categories: []string{"weapon", "shield", "clothing"}, Subs: []invSub{
		{11, "armes", "Armes", "Armes"}, {15, "vetements", "Vêtements", "Vêtements"}, // [J]equipement.html
	}},
	{Path: "/jeu/bidouilles.html", Tmpl: "bidouilles", Categories: []string{"bidouille"}, Subs: []invSub{
		{47, "outillage", "Outillage", "Bidouilles d'outillage"}, {56, "chasse", "Chasse", "Bidouilles de chasse"},
		{48, "cuisine", "Cuisine", "Bidouilles de cuisine"}, {45, "fixation", "Fixation", "Bidouilles de fixation"},
		{68, "fonderie", "Fonderie", "Bidouilles de fonderie"}, {49, "matiere_premiere", "Matière première", "Matières premières"},
		{72, "mecanique", "Mécanique", "Bidouilles mécaniques"}, {23, "peche", "Pêche", "Bidouilles de pêche"},
		{71, "poterie", "Poterie", "Bidouilles de poterie"}, {32, "sante", "Santé", "Bidouilles de santé"},
	}},
	{Path: "/jeu/outils.html", Tmpl: "outils", Title: "Chasse et pêche", Categories: []string{"tool", "camp"}},
	{Path: "/jeu/objets_quete.html", Tmpl: "objets_quete", Title: "Objets de quête", Categories: []string{"quete"}},
}

// invPageOf is the page and sub-menu entry that show the item or resource id; sub is nil for the pages without sub-menu.
func (s *server) invPageOf(id string) (def *invPageDef, sub *invSub) {
	slug, resource := "", false
	if rs, ok := s.content.Resources[id]; ok {
		slug, resource = rs.Category, true
	} else if it, ok := s.content.Items[id]; ok {
		slug = it.Subcategory
		for _, d := range invPages {
			for _, c := range d.Categories {
				if c == it.Category {
					def = d
				}
			}
		}
	}
	for _, d := range invPages {
		if resource && d.Resources {
			def = d
		}
	}
	if def == nil {
		return nil, nil
	}
	for i := range def.Subs {
		if def.Subs[i].Slug == slug {
			return def, &def.Subs[i]
		}
	}
	return def, nil
}

// pick is the sub-menu entry of the request: ?id= of the capture, the default one when absent or unknown.
func (d *invPageDef) pick(raw string) *invSub {
	if len(d.Subs) == 0 {
		return nil
	}
	if id, err := strconv.Atoi(raw); err == nil {
		for i := range d.Subs {
			if d.Subs[i].ID == id {
				return &d.Subs[i]
			}
		}
	}
	return &d.Subs[d.Default]
}

// invElement is one .inventaire-element-gauche/droit block: icon, « N en stock » line with its links, description lines.
type invElement struct {
	ID, Name, Image string
	Side            string // gauche or droit
	Stock           string
	Desc            []string
	UseID           int    // utiliser.html?id=, 0 when the item is not usable
	Timed           bool   // the link reads « équiper » (equiper.html?id=): an artefact whose effect lasts
	Equippable      bool   // and not equipped
	EquipAction     string // form action of « équiper » (equipement.html?id=…), with the CSRF token
	CSRF            string
}

type invMenuEntry struct {
	ID    int
	Label string
}

type invData struct {
	pageBase
	Path     string
	SubID    int // ?id= of the section shown, 0 without sub-menu
	Menu     []invMenuEntry
	Title    string
	Elements []invElement
	Effects  []invElement // artefacts.html: the active effects (guess)
	// equipement.html
	Attack, Defense int
	Slots           map[string]*slotView // by retro slot name (retroEquipSlots)
}

// eqCell is one box of #equipement-perso: the retro slot name and the item worn there, nil when empty.
type eqCell struct {
	Name string
	View *slotView
}

// Slot is the box of the retro slot name (equipement.tmpl).
func (d invData) Slot(name string) eqCell { return eqCell{Name: name, View: d.Slots[name]} }

// retroEquipSlots maps our equipment slots to the images equipement/<name>_grand.gif of equipement.html. The retro has no
// « outil » box: the tool stays equipped but is not drawn.
var retroEquipSlots = map[string]string{
	"tete": "tete", "arme": "arme", "corps": "veste", "bouclier": "bouclier", "main_droite": "maind",
	"jambes": "pantalon", "main_gauche": "maing", "pieds": "pieds",
}

// retroDescriptions are the descriptions read on the captures (crawl-jeu_inventaire.html, artefacts.html, artefacts.html?id=1);
// the wiki texts are not extracted, so the other objects have none (guess).
var retroDescriptions = map[string]string{
	"tissu":             "Du tissu de différentes natures et qualités, il reste tout de même assez fin et fragile.",
	"tole":              "Récupérée sur toute partie métallique qu'un survivant peut trouver, un avion par exemple.",
	"fruits_et_legumes": "Des tubercules, des baies, des fruits.",
	"sachet_de_the":     "Un sachet contenant du très bon thé.",
	"tube_d_aspirine":   "Un tube de petits comprimés de paracétamol.",
}

// retroEffects are the effect lines of the captures that the data would word differently.
var retroEffects = map[string]string{"tube_d_aspirine": "Soigne la fièvre et les infections."}

// invVitals names the vitals as the captures do (« Soif : +1% | Faim : +1% », « Energie : +30% », without accent);
// the order of the vitals other than Soif and Faim is a guess.
var invVitals = []struct {
	v    content.Vital
	name string
}{{content.Soif, "Soif"}, {content.Faim, "Faim"}, {content.Sante, "Santé"}, {content.Hygiene, "Hygiène"}, {content.Energie, "Energie"}}

// vitalEffects formats vital changes as in the original descriptions: « Soif : +1% | Faim : +1% ».
func vitalEffects[N int | float64](m map[content.Vital]N) string {
	var parts []string
	for _, vn := range invVitals {
		if x, ok := m[vn.v]; ok && x != 0 {
			sign := "+"
			if x < 0 {
				sign = "-"
			}
			parts = append(parts, vn.name+" : "+sign+strings.Replace(strconv.FormatFloat(math.Abs(float64(x)), 'f', -1, 64), ".", ",", 1)+"%")
		}
	}
	return strings.Join(parts, " | ")
}

// itemDesc describes an item: the description of the capture when there is one, « A usage unique. » for the usable items,
// then stats, solidity, slot and use effects (guess for what no capture shows).
// artefactEffects words the lasting effects, the contents and the repairs as the retro and the official help do (« Chasse :
// +30 points pendant 3 jours. », « ( ajoute 5 pansements dans l'inventaire ) »).
func (s *server) artefactEffects(u *content.ItemUse) []string {
	var out []string
	during := " pendant " + hoursText(u.DurationHours) + "."
	for _, id := range sortedIDs(u.Boost) {
		out = append(out, fmt.Sprintf("%s : +%d points%s", s.content.Aptitudes[id].Name, u.Boost[id], during))
	}
	if v := vitalEffects(u.VitalAction); v != "" {
		out = append(out, v+" sur chaque action"+during)
	}
	if v := vitalEffects(u.Night); v != "" {
		out = append(out, v+" chaque nuit"+during)
	}
	if len(u.Give) > 0 {
		var parts []string
		for _, id := range sortedIDs(u.Give) {
			parts = append(parts, strconv.Itoa(u.Give[id])+" "+s.name(id))
		}
		out = append(out, "( ajoute "+strings.Join(parts, ", ")+" dans l'inventaire )")
	}
	if u.RepairClothes > 0 {
		out = append(out, fmt.Sprintf("Solidité des vêtements portés : +%d (ne peut pas dépasser la solidité de base)", u.RepairClothes))
	}
	if v := vitalEffects(u.Hourly); v != "" {
		out = append(out, v+" chaque heure"+during)
	}
	if u.GatherAll > 0 {
		out = append(out, fmt.Sprintf("Ramassage de toutes les ressources : +%.0f%%", 100*u.GatherAll)+during)
	}
	if u.Action != "" {
		out = append(out, "Nouvelle action : « "+s.content.Actions[u.Action].Name+" »"+during)
	}
	if len(u.GiveOne) > 0 {
		var parts []string
		for _, id := range sortedIDs(u.GiveOne) {
			parts = append(parts, strconv.Itoa(u.GiveOne[id])+" "+s.name(id))
		}
		out = append(out, "( contient une de ces ressources : "+strings.Join(parts, ", ")+" )")
	}
	if u.MoveEnergy > 0 {
		out = append(out, fmt.Sprintf("Déplacements : %d%% d'énergie", u.MoveEnergy)+during)
	}
	if u.Clover {
		out = append(out, "Ressources de votre objectif en cours : -15%")
	}
	if u.FireHours > 0 {
		out = append(out, fmt.Sprintf("Feu de camp : +%d heures, sans bois", u.FireHours))
	}
	if u.RepairWeapon > 0 {
		out = append(out, fmt.Sprintf("Solidité de l'arme équipée : +%d (peut dépasser la solidité de base)", u.RepairWeapon))
	}
	return out
}

// buffEffects words an active effect.
func (s *server) buffEffects(b game.Buff) []string {
	var out []string
	if len(b.Gather) > 0 {
		out = append(out, "Récolte : "+s.gatherEffects(b.Gather))
	}
	for _, id := range sortedIDs(b.Boost) {
		out = append(out, fmt.Sprintf("%s : +%d points", s.content.Aptitudes[id].Name, b.Boost[id]))
	}
	if v := vitalEffects(b.Hourly); v != "" {
		out = append(out, v+" chaque heure")
	}
	if b.GatherAll > 0 {
		out = append(out, fmt.Sprintf("Ramassage de toutes les ressources : +%.0f%%", 100*b.GatherAll))
	}
	if b.MoveEnergy > 0 {
		out = append(out, fmt.Sprintf("Déplacements : %d%% d'énergie", b.MoveEnergy))
	}
	if v := vitalEffects(b.VitalAction); v != "" {
		out = append(out, v+" sur chaque action")
	}
	if v := vitalEffects(b.Night); v != "" {
		out = append(out, v+" chaque nuit")
	}
	return out
}

func hoursText(h int) string {
	switch {
	case h == 24:
		return "1 jour"
	case h%24 == 0:
		return strconv.Itoa(h/24) + " jours"
	}
	return strconv.Itoa(h) + " heures"
}

func sortedIDs(m map[string]int) []string { return slices.Sorted(maps.Keys(m)) }

func (s *server) itemDesc(st *game.State, it content.Item, slot string) []string {
	var out []string
	if d := retroDescriptions[it.ID]; d != "" {
		out = append(out, d)
	} else if it.Description != "" {
		out = append(out, it.Description)
	}
	if u := it.Use; u != nil && !u.Timed() && len(u.Give) == 0 && u.RepairClothes+u.RepairWeapon == 0 {
		out = append(out, "A usage unique.") // artefacts.html (tea, aspirin); guess for the others
	}
	var stats []string
	for _, p := range []struct {
		name string
		v    int
	}{{"Attaque", it.Attack}, {"Défense", it.Defense}, {"Chasse", it.Hunt}, {"Pêche", it.Fish}} {
		if p.v != 0 {
			stats = append(stats, fmt.Sprintf("%s : %+d", p.name, p.v))
		}
	}
	if len(stats) > 0 {
		out = append(out, strings.Join(stats, " | "))
	}
	if left, total, ok := s.solidity(st, it.ID); ok {
		out = append(out, fmt.Sprintf("Solidité : %d / %d", left, total))
	}
	if it.ToolDays > 0 {
		if left := game.ToolDaysLeft(st, it.ID, s.now()); left > 0 {
			out = append(out, fmt.Sprintf("Encore %d jour(s) d'usage", left))
		} else {
			out = append(out, fmt.Sprintf("Durée : %d jours à partir de la première utilisation", it.ToolDays))
		}
	}
	if slot != "" {
		out = append(out, "Équipé : "+slotLabel(slot))
	}
	if it.TrapUses > 0 {
		out = append(out, fmt.Sprintf("Relevable %d fois", it.TrapUses))
	}
	if u := it.Use; u != nil {
		out = append(out, s.artefactEffects(u)...)
		if v := vitalEffects(u.Vital); v != "" {
			if u.MaxEnergy > 0 {
				// boutique.html:300 : « (quand son énergie est à 50 % ou moins) »
				v += fmt.Sprintf(" (quand son énergie est à %d %% ou moins)", u.MaxEnergy)
			}
			out = append(out, v)
		}
		if len(u.Cures) > 0 {
			names := make([]string, len(u.Cures))
			for i, id := range u.Cures {
				names[i] = s.content.Diseases[id].Name
			}
			switch {
			case retroEffects[it.ID] != "":
				out = append(out, retroEffects[it.ID])
			case u.ReduceDiseaseHours > 0:
				out = append(out, fmt.Sprintf("Raccourcit de %d h : %s", u.ReduceDiseaseHours, strings.Join(names, ", ")))
			default:
				out = append(out, "Soigne : "+strings.Join(names, ", "))
			}
		}
		if u.LeaveComa {
			out = append(out, "Fait sortir du coma")
		}
		if g := s.gatherEffects(u.Gather); g != "" {
			out = append(out, fmt.Sprintf("Récolte : %s pendant %d h", g, u.DurationHours))
		}
	}
	return out
}

// invRow builds the block of an item or resource held in qty exemplars.
func (s *server) invRow(st *game.State, id string, qty int, slotOf map[string]string) invElement {
	e := invElement{ID: id, Name: s.name(id), Image: s.image(id), Stock: fmt.Sprintf("%d en stock", qty)}
	if rs, ok := s.content.Resources[id]; ok {
		if d := retroDescriptions[id]; d != "" {
			e.Desc = append(e.Desc, d)
		}
		if rs.Consumable && rs.SpoilPerDay > 0 {
			e.Desc = append(e.Desc, fmt.Sprintf("Périssables : %d unités perdues chaque jour.", rs.SpoilPerDay))
		}
		if v := vitalEffects(rs.Eat); v != "" {
			e.Desc = append(e.Desc, v)
		}
		return e
	}
	it := s.content.Items[id]
	e.Equippable = it.Slot != "" && slotOf[id] == ""
	if it.Use != nil {
		e.UseID, e.Timed = it.RetroID, it.Use.Timed()
	}
	e.Desc = s.itemDesc(st, it, slotOf[id])
	return e
}

func sideBySide(els []invElement) {
	sort.SliceStable(els, func(i, j int) bool { return els[i].Name < els[j].Name })
	for i := range els {
		els[i].Side = "gauche"
		if i%2 == 1 {
			els[i].Side = "droit"
		}
	}
}

// inventairePage serves one inventory page: the owned items or resources of the section asked by ?id=.
func (s *server) inventairePage(def *invPageDef) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		st, ok := s.loadState(w, r, nil)
		if !ok {
			return
		}
		d := invData{pageBase: s.base(w, r, &st), Path: def.Path, Title: def.Title}
		if def.Tmpl == "livres" && d.Options.Modern {
			s.render(w, "livres", s.modernBooks(d.pageBase, &st))
			return
		}
		if def.Tmpl == "equipement" && d.Options.Modern {
			s.render(w, "equipement", s.modernEquip(d, def, &st))
			return
		}
		sub := def.pick(r.URL.Query().Get("id"))
		for _, m := range def.Subs {
			d.Menu = append(d.Menu, invMenuEntry{ID: m.ID, Label: m.Label})
		}
		if sub != nil {
			d.SubID, d.Title = sub.ID, sub.Title
		}
		slotOf := map[string]string{}
		for slot, id := range st.Equipped {
			slotOf[id] = slot
		}
		for id, q := range st.Inventory {
			if q <= 0 {
				continue
			}
			if p, sb := s.invPageOf(id); p != def || sb != sub {
				continue
			}
			d.Elements = append(d.Elements, s.invRow(&st, id, q, slotOf))
		}
		if def.Tmpl == "artefacts" {
			for _, b := range st.Buffs {
				if s.now().Before(b.Until) {
					d.Effects = append(d.Effects, invElement{ID: b.Item, Name: s.name(b.Item), Image: s.image(b.Item),
						Stock: "Actif jusqu'au " + b.Until.In(s.cfg.Location).Format("02/01 à 15h04"),
						Desc:  s.buffEffects(b)})
				}
			}
			sideBySide(d.Effects)
		}
		if def.Tmpl == "objets_quete" && st.AP > 0 {
			d.Elements = append(d.Elements, invElement{ID: "points_d_aventure", Name: "Points d'aventure", Image: imgURL(apImage),
				Stock: fmt.Sprintf("%d en stock", st.AP), Desc: []string{"Points d'aventure gagnés à la chasse."}})
		}
		sideBySide(d.Elements)
		for i := range d.Elements {
			d.Elements[i].EquipAction, d.Elements[i].CSRF = equipTarget(def, d.SubID), d.CSRF
		}
		if def.Tmpl == "equipement" {
			d.Attack, d.Defense = game.Attack(&st, s.content), game.Defense(&st, s.content)
			d.Slots = map[string]*slotView{}
			for slot, id := range st.Equipped {
				if name, ok := retroEquipSlots[slot]; ok && id != "" {
					v := s.equippedView(&st, slot, id)
					d.Slots[name] = &v
				}
			}
		}
		s.render(w, def.Tmpl, d)
	}
}

// utiliser is GET /jeu/utiliser.html?id=<n>, the « utiliser » link of the inventory pages (as the retro): one unit of the
// item whose retro id is n. A GET that changes the state: refused cross-site like action.html, run in one transaction
// (WithPlayer) with the clocks advanced; an unknown or non-numeric id, or a refusal, leaves the state unchanged and is
// reported on the page. It goes back to the section of the item, which shows the result (a redirect keeps a reload from
// replaying the link). Not behind comaGuard: the pet de lapin leaves the coma, game.Use refuses the other items there.
func (s *server) utiliser(w http.ResponseWriter, r *http.Request) {
	if crossSite(r) {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
		return
	}
	item, id := "", 0
	if n, err := strconv.Atoi(r.URL.Query().Get("id")); err == nil {
		id = n
	}
	for _, it := range s.content.Items {
		if it.Use != nil && it.RetroID == id && id > 0 {
			item = it.ID
		}
	}
	back := "/jeu/artefacts.html"
	if item != "" {
		if def, sub := s.invPageOf(item); def != nil {
			back = def.Path
			if sub != nil {
				back += "?id=" + strconv.Itoa(sub.ID)
			}
		}
	}
	done := func(f flash) { redirectFlash(w, r, back, f) }
	if item == "" {
		done(flash{Error: true, Messages: []string{"Objet inconnu."}})
		return
	}
	uid, _ := currentUser(r)
	var res game.Result
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Repair(p, s.content)
		var err error
		res, err = game.Use(p, s.content, s.cfg, item, 1, s.now())
		return err
	})
	switch {
	case errors.Is(err, game.ErrRefused):
		done(flash{Error: true, Messages: []string{refusalText(err)}})
	case errors.Is(err, store.ErrNoPlayer):
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusSeeOther)
	case err != nil:
		s.serverError(w, err)
	default:
		done(flash{Messages: res.Messages})
	}
}

// equipTarget is the action of an « équiper » form shown on page def, section sub: the POST handler is always
// equipement.html, p names the page to go back to (equipPost only accepts the pages and sections of invPages).
func equipTarget(def *invPageDef, sub int) string {
	if sub == 0 {
		return "/jeu/equipement.html?p=" + def.Tmpl
	}
	return "/jeu/equipement.html?p=" + def.Tmpl + "&id=" + strconv.Itoa(sub)
}

// equipBack is the fixed page to go back to after equipping from page p, section id.
func equipBack(def *invPageDef, id string) string {
	for _, sub := range def.Subs {
		if strconv.Itoa(sub.ID) == id {
			return def.Path + "?id=" + id
		}
	}
	return def.Path
}

// equipPost is POST /jeu/equipement.html[?id=]: it equips the item, replacing the one worn in its slot, and goes back to
// the section it came from (only the ids of invPages, each a fixed redirect target).
func (s *server) equipPost() http.HandlerFunc {
	parse := func(form url.Values) (mutation, string) {
		f, bad := formFields(form, "equip")
		if bad != "" {
			return nil, bad
		}
		if best, ok := strings.CutPrefix(f["equip"], "meilleur:"); ok {
			return s.equipBest(best)
		}
		return func(st *game.State) (game.Result, error) {
			if err := game.Equip(st, s.content, s.cfg, f["equip"], s.now()); err != nil {
				return game.Result{}, err
			}
			return game.Result{Messages: []string{"Vous équipez : " + s.name(f["equip"]) + "."}}, nil
		}, ""
	}
	handlers := map[string]http.HandlerFunc{}
	for _, def := range invPages {
		ids := []string{""}
		for _, sub := range def.Subs {
			ids = append(ids, strconv.Itoa(sub.ID))
		}
		for _, id := range ids {
			handlers[def.Tmpl+":"+id] = s.postHandler(equipBack(def, id), parse)
		}
	}
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		p := q.Get("p")
		if p == "" {
			p = "equipement"
		}
		h, ok := handlers[p+":"+q.Get("id")]
		if !ok {
			h = handlers["equipement:"]
		}
		h(w, r)
	}
}

func invPageByPath(path string) *invPageDef {
	for _, d := range invPages {
		if d.Path == path {
			return d
		}
	}
	panic("no inventory page " + path)
}
