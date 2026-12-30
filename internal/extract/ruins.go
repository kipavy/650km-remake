package extract

// Plan 4b owns this file.

import (
	"bufio"
	"embed"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"km650/internal/content"
)

//go:embed ruins/*.txt
var ruinFiles embed.FS

// RuinIslands are the islands whose ruins have a plan: the five islands of the game (the Wednesday ruins of the
// partner island are out of scope).
var RuinIslands = []string{"shaolan", "inaho", "mokona", "karaho", "melanah"}

// ruinCategories are the 7 room categories of Ruines.wiki, in difficulty order.
var ruinCategories = []content.RuinCategory{
	{ID: "bisounours", Name: "Bisounours", Source: "wiki"},
	{ID: "candy", Name: "Candy", Source: "wiki"},
	{ID: "esteban", Name: "Esteban", Source: "wiki"},
	{ID: "inspecteur_gadget", Name: "Inspecteur Gadget", Source: "wiki"},
	{ID: "ulysse_31", Name: "Ulysse 31", Source: "wiki"},
	{ID: "son_goku", Name: "Son Gokû", Source: "wiki"},
	{ID: "ken_le_survivant", Name: "Ken le survivant", Source: "wiki"},
}

// ruinFixedRooms maps the invariable cells of the plans (legend of the PNG) to the room headings of Salles des
// ruines.wiki, by island ("" any island). The Roger et Ginette and clef cruciforme rooms differ per island (wiki).
var ruinFixedRooms = map[string]map[string]string{
	"armoire_aux_lions": {"": "Salle de l'armoire aux lions"},
	"porte_bleue":       {"": "Salle de la porte Bleue"},
	"homme_en_noir":     {"": "Salle derrière la porte bleue : l'homme en noir"},
	"clef_cruciforme":   {"shaolan": "Salle de la sphère enchaînée", "karaho": "Salle de la boule suspendue"},
	"roger_et_ginette":  {"karaho": "Salle de l'alcôve", "shaolan": "Salle aux bougies lilas", "melanah": "Salle de Roger et Ginette"},
	"dino_sauvage":      {"": "Salle du dinosaure"},
	"derriere_le_dino":  {"": "Salle derrière la porte cachée, après le dino sauvage"},
	"elu":               {"": "Salle de l'élu"},
	"ressources":        {"": "Salle des ressources"},
	"des":               {"": "Salle des dés"},
	"graines":           {"": "Salle des graines"},
	"papillons_1":       {"": "Salle des papillons (1)"},
	"papillons_2":       {"": "Salle des papillons (2)"},
}

// ruinBareRooms are invariable rooms whose actions are not read in the page: those of the man in black are in
// homme_en_noir.go, those of the butterfly rooms are the steps of the Quête des papillons.
var ruinBareRooms = map[string]bool{
	"Salle derrière la porte bleue : l'homme en noir": true,
	"Salle des papillons (1)":                         true,
	"Salle des papillons (2)":                         true,
}

// ruinGateRooms open the exits of their cell only once an action succeeded (Ruines de <Île>.wiki: the paths end
// there, « x- », until the door opens).
var ruinGateRooms = map[string]bool{"Salle de la porte Bleue": true, "Salle des papillons (2)": true}

// ruinLionsEnergy is the energy of the lions' cupboard (Ruines.wiki: -15 %); the engine reads ruins.lions_energy.
const ruinLionsEnergy = 15

// ruinRetroIDMin is the first guessed retro id of a room action (plan 4b: 3000-3999).
const ruinRetroIDMin = 3000

// extractRuins extracts the ruin plans (ruins/*.txt) and rooms -> ruins/*.yaml.
func extractRuins(dir string, b *Bundle, log *Log) error {
	if b.Files == nil {
		b.Files = map[string]any{}
	}
	for _, is := range append(slices.Clone(RuinIslands), templeIsland) {
		p, err := ruinPlan(is)
		if err != nil {
			return err
		}
		b.Files["ruins/"+is+".yaml"] = p
	}
	src, err := readPage(dir, "Salles des ruines")
	if err != nil {
		return err
	}
	res := newRuinResolver(b)
	rooms := parseRuinRooms(src, res, log)
	temple, err := extractTemple(dir, res, log)
	if err != nil {
		return err
	}
	rooms = append(rooms, temple...)
	out, err := ruinCatalogue(rooms, log)
	if err != nil {
		return err
	}
	if have := archivedImages(dir); have != nil {
		for _, room := range out["rooms"].([]content.RuinRoom) {
			for i, a := range room.Actions {
				if a.Image == "" {
					continue
				}
				img, ok := resolveImage(have, stripFormat(strings.ReplaceAll(a.Image, `\'`, "'")), a.Name)
				if !ok {
					log.Add("Ruines : icônes absentes", "%s / %s : %s", room.Name, a.Name, a.Image)
					img = ""
				}
				room.Actions[i].Image = img
			}
		}
	}
	b.Files["ruins/salles.yaml"] = out
	return nil
}

var ruinLineRe = regexp.MustCompile(`^([A-I][1-9]) ([a-z0-9_]+) G=([A-I][1-9](?:/[A-I][1-9])?|-) C=([A-I][1-9](?:/[A-I][1-9])?|-) D=([A-I][1-9](?:/[A-I][1-9])?|-)$`)

// ruinPlan reads ruins/<island>.txt: 81 lines "A1 bisounours G=- C=A2 D=-", '#' starts a comment.
func ruinPlan(island string) (content.RuinPlan, error) {
	raw, err := ruinFiles.ReadFile("ruins/" + island + ".txt")
	if err != nil {
		return content.RuinPlan{}, err
	}
	p := content.RuinPlan{Island: island, Source: "wiki"}
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(string(raw)))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		m := ruinLineRe.FindStringSubmatch(line)
		if m == nil {
			return p, fmt.Errorf("ruins/%s.txt:%d: bad line %q", island, n, line)
		}
		if seen[m[1]] {
			return p, fmt.Errorf("ruins/%s.txt:%d: cell %s twice", island, n, m[1])
		}
		seen[m[1]] = true
		dash := func(s string) string {
			if s == "-" {
				return ""
			}
			return s
		}
		var or map[string]string
		for i, d := range content.RuinExits {
			if a, b, two := strings.Cut(m[3+i], "/"); two { // « D1/B7 »
				if or == nil {
					or = map[string]string{}
				}
				m[3+i], or[d] = a, b
			}
		}
		p.Cells = append(p.Cells, content.RuinCell{Cell: m[1], Kind: m[2], G: dash(m[3]), C: dash(m[4]), D: dash(m[5]), Or: or})
	}
	if len(p.Cells) != 81 {
		return p, fmt.Errorf("ruins/%s.txt: %d cells, want 81", island, len(p.Cells))
	}
	return p, nil
}

// ruinRoom is a room as read in the wiki page, before the catalogue is built.
type ruinRoom struct {
	content.RuinRoom
	heading string
}

// ruinCatalogue builds ruins/salles.yaml: categories, fixed rooms, rooms with their actions and retro ids.
func ruinCatalogue(rooms []ruinRoom, log *Log) (map[string]any, error) {
	byHeading := map[string]int{}
	for i, r := range rooms {
		byHeading[r.heading] = i
	}
	fixed := map[string]map[string]string{}
	fixedRoom := map[int]bool{}
	for _, kind := range sortedKeys(ruinFixedRooms) {
		fixed[kind] = map[string]string{}
		for _, is := range sortedKeys(ruinFixedRooms[kind]) {
			heading := ruinFixedRooms[kind][is]
			i, ok := byHeading[heading]
			if !ok {
				if !ruinBareRooms[heading] {
					return nil, fmt.Errorf("ruins: fixed room %q not found in Salles des ruines.wiki", heading)
				}
				rooms = append(rooms, ruinRoom{RuinRoom: content.RuinRoom{ID: ID(heading), Name: heading, Source: "wiki"}, heading: heading})
				i = len(rooms) - 1
				byHeading[heading] = i
			}
			if ruinBareRooms[heading] && len(rooms[i].Actions) > 0 {
				log.Add("Ruines", "%s : salle sans action modélisée (%d action(s) du wiki ignorées)", heading, len(rooms[i].Actions))
				rooms[i].Actions = nil
			}
			if heading == chosenRoom && len(rooms[i].Actions) > 0 {
				rooms[i].Actions = chosenRoomActions(rooms[i].Actions)
			}
			if heading == manInBlackRoom {
				rooms[i].Actions = manInBlackActions()
			}
			rooms[i].Category = ""
			rooms[i].Gate = ruinGateRooms[heading]
			fixedRoom[i] = true
			fixed[kind][is] = rooms[i].ID
		}
	}
	for i := range rooms { // the fixed rooms of the temple: their id is the kind of their cell
		if strings.HasPrefix(rooms[i].heading, "temple:") && (rooms[i].Category == "" || rooms[i].ID == "temple_tomates") {
			fixed[rooms[i].ID] = map[string]string{"": rooms[i].ID}
			fixedRoom[i] = true
		}
	}
	var out []content.RuinRoom
	seen := map[string]bool{}
	next := ruinRetroIDMin
	for i, r := range rooms {
		if r.Category == "" && !fixedRoom[i] {
			log.Add("Ruines", "%s : salle fixe absente des plans, non reprise", r.heading)
			continue
		}
		if seen[r.ID] {
			log.Add("Ruines", "%s : deuxième salle du même nom, non reprise", r.heading)
			continue
		}
		seen[r.ID] = true
		var acts []content.RuinAction
		for _, a := range r.Actions {
			if r.Gate && len(a.Requires) == 0 {
				// Salle de la porte Bleue: « La porte s'ouvre si vous avez les deux rubis » (its bullets are the quest).
				a.Requires = map[string]int{"rubis": 2}
				a.Outcomes = []content.RuinOutcome{{Text: "La porte s'ouvre.", Source: "wiki"}}
			}
			if len(a.Outcomes) == 0 && strings.Contains(a.Name, "gros livre violet") { // guess: like the other books of the cupboard
				a.Outcomes = []content.RuinOutcome{{Give: map[string]int{"livre_de_chimie": 1}, Text: "Le livre de chimie", Source: "guess"}}
			}
			if len(a.Outcomes) == 0 {
				log.Add("Ruines", "%s / %s : aucune issue lisible, action non reprise", r.Name, a.Name)
				continue
			}
			a.ID = r.ID + "__" + ID(a.Name)
			a.RetroID, a.RetroIDSource = next, "guess"
			next++
			if r.heading == "Salle de l'armoire aux lions" {
				a.Energy = ruinLionsEnergy
			}
			if r.heading == "Salle du dinosaure" { // « (Inaho) (requiert la lanterne) »: Juan Sebastian devient fou !
				a.Requires = map[string]int{"lanterne_eternelle": 1}
			}
			acts = append(acts, a)
		}
		r.Actions = acts
		out = append(out, r.RuinRoom)
	}
	if next > 4000 {
		return nil, fmt.Errorf("ruins: %d room actions overflow the 3000-3999 retro ids", next-ruinRetroIDMin)
	}
	return map[string]any{"categories": append(slices.Clone(ruinCategories), templeCategories...), "fixed": fixed, "rooms": out}, nil
}

var (
	ruinCatRe     = regexp.MustCompile(`^==\s*Salles\s+"([^"]+)"\s*==\s*$`)
	ruinFixedRe   = regexp.MustCompile(`^==\s*Salles fixes\s*==\s*$`)
	ruinH3Re      = regexp.MustCompile(`<h3>(.*?)</h3>`)
	ruinHeadRe    = regexp.MustCompile(`^(={3,5})\s*(.*?)\s*={3,5}\s*$`)
	ruinIslandsRe = regexp.MustCompile(`^'''\(([A-Za-zé, ]+)\)'''`)
	ruinOnlyRe    = regexp.MustCompile(`Seulement dans les ruines d[e']\s*\[\[([^\]|]+)`)
	ruinImageRe   = regexp.MustCompile(`\[\[(?:Image|Fichier|File):([^\]|]+?)\s*(?:\|[^\]]*)?\]\]`)
	ruinOfferRe   = regexp.MustCompile(`^''\(Action proposée si on possède (?:à la fois )?(.*)\)''`)
	ruinActRe     = regexp.MustCompile(`^''([^'].*?)''\s*(\(.*\))?\s*$`)
	ruinCostRe    = regexp.MustCompile(`^''\((-.*)\)''$`)
	ruinTableAct  = regexp.MustCompile(`''([^<]+?)''(?:<br|\s*$)`)
	ruinCoutRe    = regexp.MustCompile(`Coût\s*:\s*(.*)$`)
)

// parseRuinRooms reads Salles des ruines.wiki: the Bisounours table, then one ===heading=== per room with its
// ”action” lines (or ====”action”==== sub-headings) and bullet lists of possible issues.
func parseRuinRooms(src string, res *ruinResolver, log *Log) []ruinRoom {
	var (
		rooms    []ruinRoom
		category string
		room     *ruinRoom
		act      *content.RuinAction
		image    string
		inTable  bool
		cell     int // table cell index in the current row
	)
	flushRoom := func() {
		if room != nil {
			rooms = append(rooms, *room)
		}
		room, act = nil, nil
	}
	newRoom := func(name string) {
		flushRoom()
		name = strings.TrimSpace(stripWiki(name))
		room = &ruinRoom{RuinRoom: content.RuinRoom{ID: ID(name), Name: name, Category: category, Source: "wiki"}, heading: name}
		image = ""
	}
	newAction := func(name string) {
		if room == nil {
			return
		}
		name = strings.TrimSpace(stripWiki(name))
		room.Actions = append(room.Actions, content.RuinAction{Name: name, Image: image, Source: "wiki"})
		act = &room.Actions[len(room.Actions)-1]
		image = ""
	}
	ensureAction := func() {
		if act == nil && room != nil {
			newAction("Explorer la salle") // guess: the wiki gives the issues but no action name
			act.Source = "guess"
		}
	}
	addIssue := func(text string) {
		if room == nil || strings.TrimSpace(text) == "" {
			return
		}
		ensureAction()
		for _, o := range res.outcomes(text, room.Name, log) {
			act.Outcomes = append(act.Outcomes, o)
		}
	}
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimRight(line, " \t\r")
		switch {
		case ruinCatRe.MatchString(line):
			flushRoom()
			name := ruinCatRe.FindStringSubmatch(line)[1]
			category = ""
			for _, k := range ruinCategories {
				if k.Name == name || ID(k.Name) == ID(name) {
					category = k.ID
				}
			}
			continue
		case ruinFixedRe.MatchString(line):
			flushRoom()
			category = ""
			continue
		case strings.HasPrefix(line, "{|"):
			inTable = true
			continue
		case strings.HasPrefix(line, "|}"):
			inTable = false
			flushRoom()
			continue
		}
		if inTable {
			switch {
			case strings.HasPrefix(line, "|-"):
				cell = 0
				continue
			case strings.HasPrefix(line, "!"):
				continue
			case strings.HasPrefix(line, "|"):
				cell++
				body := strings.TrimSpace(strings.TrimPrefix(line, "|"))
				switch cell {
				case 1:
					if m := ruinH3Re.FindStringSubmatch(body); m != nil {
						newRoom(m[1])
					} else {
						flushRoom()
					}
				case 2:
					if m := ruinImageRe.FindStringSubmatch(body); m != nil {
						image = fileName(m[1])
					}
					if m := ruinTableAct.FindStringSubmatch(body); m != nil {
						newAction(m[1])
					}
					if m := ruinCoutRe.FindStringSubmatch(body); m != nil && act != nil {
						res.cost(act, m[1], room.Name, log)
					}
				case 3:
					for _, part := range strings.Split(body, " / ") {
						addIssue(part)
					}
				}
				continue
			}
			if room != nil && cell == 1 {
				if m := ruinOnlyRe.FindStringSubmatch(line); m != nil {
					room.Islands = append(room.Islands, ID(m[1]))
				}
			}
			if room != nil && cell >= 3 && strings.HasPrefix(line, "*") {
				addIssue(strings.TrimPrefix(line, "*"))
			}
			continue
		}
		if m := ruinHeadRe.FindStringSubmatch(line); m != nil {
			title := strings.TrimSpace(m[2])
			plain := strings.TrimSpace(strings.Trim(title, "'"))
			switch {
			case strings.HasPrefix(title, "''") && !strings.HasPrefix(title, "'''"):
				// ====''Action''==== (possibly with a cost after it)
				am := regexp.MustCompile(`^''(.*?)''\s*(\((.*)\))?$`).FindStringSubmatch(title)
				if am != nil {
					newAction(am[1])
					if am[3] != "" {
						res.cost(act, am[3], room.Name, log)
					}
				}
			case strings.HasPrefix(plain, "Salle") && !strings.HasPrefix(plain, "Salles"):
				newRoom(plain)
			default:
				// a group heading (Salles de Roger et Ginette) or a sub-part of a room (Il échange, Catégorie AIR)
				if strings.HasPrefix(plain, "Salles") {
					flushRoom()
				}
			}
			continue
		}
		if room == nil {
			continue
		}
		if m := ruinIslandsRe.FindStringSubmatch(line); m != nil && len(room.Actions) == 0 {
			for _, is := range strings.Split(m[1], ",") {
				if id := ID(is); contains(RuinIslands, id) {
					room.Islands = append(room.Islands, id)
				}
			}
			continue
		}
		if m := ruinOfferRe.FindStringSubmatch(line); m != nil && act != nil {
			act.Offered, act.Requires = true, map[string]int{}
			for _, part := range splitParts(m[1]) {
				if id, ok := res.thing(issueArticle.ReplaceAllString(part, "")); ok {
					act.Requires[id] = 1
				} else {
					log.Add("Ruines : coûts non modélisés", "%s / %s : possède %q", room.Name, act.Name, part)
				}
			}
			continue
		}
		if m := ruinCostRe.FindStringSubmatch(line); m != nil && act != nil {
			res.cost(act, m[1], room.Name, log)
			continue
		}
		if m := ruinActRe.FindStringSubmatch(line); m != nil && !strings.HasPrefix(line, "'''") {
			newAction(m[1])
			continue
		}
		if m := ruinImageRe.FindAllStringSubmatch(line, -1); m != nil && !strings.HasPrefix(line, "*") {
			image = fileName(m[0][1])
			continue
		}
		if strings.HasPrefix(line, "*") {
			addIssue(strings.TrimLeft(line, "* "))
		}
	}
	flushRoom()
	return rooms
}

// ruinResolver turns the French names of the wiki into content ids.
type ruinResolver struct {
	things   map[string]string // name key -> item or resource id
	diseases map[string]string
	animals  map[string]string
	etNames  []string            // lower-case names containing « et »
	sets     map[string][]string // « vêtement de pirate », « ressources minérales » -> the ids to draw from
}

// worldFileItems finds the []content.Item of a world file: a struct field named Items or a map key "items".
func worldFileItems(v any) []content.Item {
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	var f reflect.Value
	switch rv.Kind() {
	case reflect.Struct:
		f = rv.FieldByName("Items")
	case reflect.Map:
		if rv.Type().Key().Kind() == reflect.String {
			f = rv.MapIndex(reflect.ValueOf("items"))
		}
	}
	if !f.IsValid() {
		return nil
	}
	items, _ := f.Interface().([]content.Item)
	return items
}

func namesOf[T content.Item | content.Resource](list []T) []string {
	var out []string
	for _, x := range list {
		switch v := any(x).(type) {
		case content.Item:
			out = append(out, v.Name)
		case content.Resource:
			out = append(out, v.Name)
		}
	}
	return out
}

// ruinAliases are the other names of the pages, misspellings included.
var ruinAliases = map[string]string{
	"parchemin daté du 11-09": "anno_1486_le_11_septembre", "parchemin daté du 2 avril (objet de quête)": "anno_1501_le_2_avril", "parchemin daté du 2 avril": "anno_1501_le_2_avril",
	"épée des anciens": "epee_de_ceremonie", "fruit": "fruits_et_legumes", "bidouille": "alcool",
	"soufre": "souffre", "cynorhodon": "cynorrhodon", "muguet": "muget", "sonchus oleraceaus": "laiteron", "veste": "veste_en_cuir", "moût": "mout_dans_une_marmite_en_tole",
	"casserole": "casserole_en_tole", "machette": "machette_a_bois", "charbon": "charbon_de_bois", "armure conquistador": "armure_de_conquistador",
	"livre d'armes 4": "livre_d_armes_4", "livre de métallurgie 4": "livre_de_metallurgie_4", "livre de survie 5": "manuel_de_survie_5",
	"livre de survie 6": "manuel_de_survie_6", "manuel de couture 5": "manuel_de_couture_5", "livre de couture": "manuel_de_couture_1", "livre des anciens 1": "livre_des_anciens",
	"cristaux bleus luminescents": "cristaux_luminescents", "lierre": "lierre_terrestre", "rasoir jetable kic": "rasoir_jetable", "panneton en bronze": "panneton",
	"fiole d'anti poison léger": "fiole_d_anti_poison_leger", "kit de couture complet": "kit_de_couture", "plaque en fer": "plaque_de_fer",
	"boîte de croquettes pour chien": "croquettes_pour_chien", "aspirine": "tube_d_aspirine", "morceaux de sucre": "sucre", "zonc": "zinc", "silexs": "silex",
	"paire de chaussettes en cuir": "chaussettes_en_cuir", "engrenage": "engrenage_simple", "pioche": "pioche_de_mineur", "bisou de YaPaDeSouci": "bisou_de_yapadesouci",
	"fil": "fil_et_aiguille",
}

func newRuinResolver(b *Bundle) *ruinResolver {
	r := &ruinResolver{things: map[string]string{}, diseases: map[string]string{}, animals: map[string]string{}}
	for _, it := range b.Items {
		r.things[nameKey(it.Name)] = it.ID
		r.things[nameKey(it.ID)] = it.ID
	}
	for _, rs := range b.Resources {
		r.things[nameKey(rs.Name)] = rs.ID
		r.things[nameKey(rs.ID)] = rs.ID
	}
	// The items declared by the world files of the other sub-plans (4a: pierre d'affûtage, kit de couture... under
	// an "items" key), which run before this step: referenced, never redefined.
	for _, name := range sortedKeys(b.Files) {
		for _, it := range worldFileItems(b.Files[name]) {
			if _, dup := r.things[nameKey(it.Name)]; !dup {
				r.things[nameKey(it.Name)] = it.ID
				r.things[nameKey(it.ID)] = it.ID
			}
		}
	}
	for _, n := range append(namesOf(b.Items), namesOf(b.Resources)...) {
		if n = strings.ToLower(n); strings.Contains(n, " et ") {
			r.etNames = append(r.etNames, n)
		}
	}
	r.etNames = append(r.etNames, "épée feu et or") // « Epée » in the list of items
	for name, id := range map[string]string{"bouteille d'alcool": "alcool", "armure du légionnaire": "plastron_de_legionnaire", "bouteille de terre cuite": "bouteille_en_terre_cuite", "plaque en cuivre": "plaque_de_cuivre", "huile de soins fort": "huile_de_soins_forte",
		"sabre de pirate": "sabre_pirate", "houillse": "houille",
		"miche de pain": "miche_de_pain_dans_son_torchon", "saucisson": "saucisson_justin_boudou", "saucisson Justin Boudou": "saucisson_justin_boudou",
		"saucisson sec Justin Boudou": "saucisson_justin_boudou", "opinel": "opinel_de_roger"} { // other names of the pages
		r.things[nameKey(name)] = id
	}
	for name, id := range ruinAliases {
		r.things[nameKey(name)] = id
	}
	r.sets = map[string][]string{}
	for name, suffix := range map[string]string{"vêtement de conquistador": "_de_conquistador", "vêtement de pirate": "_de_pirate", "vêtement de Rackham": "_de_rackham",
		"vêtement de l'élu": "_de_l_elu", "vêtement en os": "_en_os", "vêtement en ivoire": "_en_ivoire", "vêtement en toile": "_en_toile", "vêtement en cuir": "_en_cuir",
		"vêtement en cuir tanné": "_en_cuir_tanne", "vêtement en peau d'ours blanc": "_en_peau_d_ours_blanc", "vêtement de légionnaire": "_de_legionnaire"} {
		for _, it := range b.Items {
			if strings.HasSuffix(it.ID, suffix) && it.Slot != "" && it.Slot != "arme" && it.Category != "shield" {
				r.sets[nameKey(name)] = append(r.sets[nameKey(name)], it.ID)
			}
		}
	}
	add := func(name, id string) { r.sets[nameKey(name)] = append(r.sets[nameKey(name)], id) }
	for _, id := range []string{"arc_des_anciens", "epee_de_ceremonie", "hache_de_ceremonie"} { // guess: the weapons the pages call « des anciens »
		add("arme des anciens", id)
	}
	for _, it := range b.Items {
		if it.Category == "bidouille" && it.Subcategory == "sante" {
			add("bidouilles Santé", it.ID)
		}
		if it.Category == artefact && it.Subcategory == "ressource" && it.Rarity != "" {
			add("artefact de ressources", it.ID)
		}
		if it.Category == artefact && it.Rarity != "" {
			add("artefact", it.ID)
		}
		if strings.HasPrefix(it.ID, "anno_") { // guess: the pages of the log book, one of them for any scroll
			for _, n := range []string{"parchemin", "morceau de parchemin", "parchemin historique"} {
				add(n, it.ID)
			}
		}
	}
	r.sets[nameKey("cristal de la tenue de l'élu")] = slices.Clone(chosenClothes) // guess: the crystal turns into a piece of the outfit
	for _, it := range b.Items {
		if strings.HasPrefix(it.ID, "appat_") {
			r.sets[nameKey("appâts")] = append(r.sets[nameKey("appâts")], it.ID)
		}
	}
	for _, rs := range b.Resources {
		switch rs.Category {
		case "minerale":
			r.sets[nameKey("ressources minérales")] = append(r.sets[nameKey("ressources minérales")], rs.ID)
		case "vegetale":
			r.sets[nameKey("ressources végétales")] = append(r.sets[nameKey("ressources végétales")], rs.ID)
			r.sets[nameKey("plantes")] = append(r.sets[nameKey("plantes")], rs.ID)
		}
	}
	sort.Strings(r.etNames)
	for _, d := range b.Diseases {
		r.diseases[nameKey(d.Name)] = d.ID
	}
	for _, a := range b.Animals {
		r.animals[nameKey(a.Name)] = a.ID
	}
	return r
}

// nameKey normalises a French name: ids without accents, plural marks and articles.
func nameKey(name string) string {
	words := strings.Split(ID(name), "_")
	var out []string
	for _, w := range words {
		switch {
		case w == "" || w == "l" || w == "d":
			continue
		case strings.HasSuffix(w, "eaux"): // marteaux, peaux, sureaux
			w = strings.TrimSuffix(w, "x")
		case strings.HasSuffix(w, "aux") && len(w) > 4:
			w = strings.TrimSuffix(w, "aux") + "al"
		case len(w) > 2 && (strings.HasSuffix(w, "s") || strings.HasSuffix(w, "x")) && !strings.HasSuffix(w, "ss"):
			w = w[:len(w)-1]
		}
		out = append(out, w)
	}
	return strings.Join(out, " ")
}

func (r *ruinResolver) thing(name string) (string, bool) {
	name = strings.TrimSpace(name)
	if low := strings.ToLower(name); strings.HasPrefix(low, "le ") || strings.HasPrefix(low, "un ") || strings.HasPrefix(low, "une ") || strings.HasPrefix(low, "l'") {
		name = low
	}
	name = regexp.MustCompile(`^(?:unité\(s\) de |un |une |le |la |les |l'|des )`).ReplaceAllString(name, "")
	name = regexp.MustCompile(`\s*\(.*\)\s*$`).ReplaceAllString(name, "")
	name = strings.TrimRight(name, " .!")
	if id, ok := r.things[nameKey(name)]; ok {
		return id, true
	}
	return "", false
}

var (
	wikiStrikeRe = regexp.MustCompile(`<(s|strike)>.*?</(s|strike)>`)
	wikiFileRe   = regexp.MustCompile(`\[\[(?:Image|Fichier|File):([^\]|]+?)(?:\.\w+)?\s*(?:\|[^\]]*)?\]\]`)
	wikiObjetRe  = regexp.MustCompile(`\{\{[Oo]bjet\|([^|}]+)[^}]*\}\}`)
	wikiLinkRe   = regexp.MustCompile(`\[\[(?:[^\]|]*\|)?([^\]]*)\]\]`)
	wikiExtRe    = regexp.MustCompile(`\[https?://\S+\s+([^\]]*)\]`)
	wikiTagRe    = regexp.MustCompile(`<[^>]*>`)
)

// stripWiki turns a wiki line into plain text: struck values dropped, file links replaced by their names.
func stripWiki(s string) string {
	s = wikiStrikeRe.ReplaceAllString(s, "")
	s = wikiFileRe.ReplaceAllStringFunc(s, func(m string) string {
		f := wikiFileRe.FindStringSubmatch(m)[1]
		f = strings.NewReplacer("%27", "'", "_", " ").Replace(f)
		return " " + f
	})
	s = wikiObjetRe.ReplaceAllString(s, "$1")
	s = wikiLinkRe.ReplaceAllString(s, "$1")
	s = wikiExtRe.ReplaceAllString(s, "$1")
	s = wikiTagRe.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, "'''", "")
	s = strings.ReplaceAll(s, "''", "")
	s = strings.ReplaceAll(s, " ", " ")
	return strings.Join(strings.Fields(s), " ")
}

var (
	vitalWords = map[string]content.Vital{"sante": content.Sante, "hygiene": content.Hygiene, "faim": content.Faim,
		"soif": content.Soif, "energie": content.Energie}
	issueVitalRe    = regexp.MustCompile(`^([+-])\s*(\d+)\s*(?:%\s+points?|%|points?)(?:\s+à\s+[+-]?\d+\s*%)?\s+(?:de |d')?(\S+)`)
	issueAltVital   = regexp.MustCompile(`^([+-]\d+)%\s+ou\s+([+-]\d+)%\s+(.+)$`)
	issueQtyRe      = regexp.MustCompile(`^(\d+)(?:\s*(à|ou)\s*(\d+))?\s+(.+)$`)
	issueListRe     = regexp.MustCompile(`^(\d+(?:\s*,\s*\d+)+)\s+ou\s+(\d+)\s+(.+)$`)
	issueUnsignedRe = regexp.MustCompile(`^\d+% `)
	issueWearOnRe   = regexp.MustCompile(`^-\s*(\d+)(?:\s*(?:à|ou)\s*-?(\d+))?\s+points?\s+de\s+solidité\s+(?:à|au|aux|sur) *(?:la |le |les |l'|votre )?(pantalon|veste|arme|protection de tête|calot|gants|équipement)`)
	issueTakeRe     = regexp.MustCompile(`^-\s*(\d+)(?:\s+à\s+-?(\d+))?\s+([^\d%].*)$`)
	issueGluedRe    = regexp.MustCompile(`(^|\s)(\d)([a-zé]{3})`) // « 1fiole »
	issueEitherAPRe = regexp.MustCompile(`^(\d+) ou (\d+) points d'aventure$`)
	issueEitherRe   = regexp.MustCompile(`^1 (.+) ou (?:1 )?(.+)$`)
	issueLoseRe     = regexp.MustCompile(`^[Vv]ous perdez (.+)$`)
	issueAPRe       = regexp.MustCompile(`^\+?(\d+)(?:\s*à\s*(\d+))?\s+points? d'aventure`)
	issueFightRe    = regexp.MustCompile(`(?i)^combat(?:tre)?\s+(?:contre\s+)?(?:un |une |le |la )?(.+)$`)
	issueDiceRe     = regexp.MustCompile(`^Si vous faites \d+\s*:\s*`)
	issueArticle    = regexp.MustCompile(`^(?:(?:une|un|le|la)\s+|l')`)
	issueRepairRe   = regexp.MustCompile(`^\+\s*(\d+)(?:\s*à\s*\+?(\d+))?\s+points?\s+de\s+solidité\s+(?:(?:à|sur)\s+tou|au (pantalon))`)
	issueRangeRe    = regexp.MustCompile(`^-(\d+) à -(\d+)%\s+(\S+)$`)
	issueAllRe      = regexp.MustCompile(`^\+(\d+)% à toutes les caractéristiques`)
	issueWearRe     = regexp.MustCompile(`^(?:mais )?-\s*(\d+)(?:\s*(?:à|ou)\s*-?(\d+))?\s+points?\s+de\s+solidité\s+(?:à|sur)\s+tou`)
	issueDuration   = regexp.MustCompile(`\s+pendant\s+\d+\s*heures?.*$`) // « Venin pendant 10 heures (31/03/17) »
)

// issueRewrites spells out the shortened lines of the page.
var issueRewrites = [][2]string{
	{"1 pantalon et 1 veste en cuir", "1 pantalon en cuir et 1 veste en cuir"},
	{"1 pantalon et 1 veste en tissu", "1 pantalon en tissu et 1 veste en tissu"},
	{"1 infection ? ( à confirmé ) (infection de 30h le 12/03/2015)", "1 infection"},
	{"1 pantalon 1 veste en toile", "1 pantalon en toile et 1 veste en toile"},
	{"1 vêtement de Rackham ou de pirate", "1 vêtement de Rackham ou 1 vêtement de pirate"},
	{"3 anti-rhume léger ou fort", "3 anti-rhume léger ou 3 anti-rhume fort"},
	{"5 appâts de poissons ou viandes puantes", "5 appâts de poissons ou 5 appâts de viandes puantes"},
	{"30% de soif et 30%", "+30% de soif et +30%"},
	{"1 épée de l'élue 3 appâts pour carnassiers", "1 épée de l'élu et 3 appâts pour carnassiers"},
	{"1 fil et une aiguille", "1 fil et aiguille"},
	{"2 fils et aiguilles", "2 fil et aiguille"},
}

// outcomes parses one issue line of the wiki: alternatives (« 20, 50 ou 100 pierres », « 1 casserole ou 1 tamis »),
// each a combination of effects joined by « et », « mais », « , » or « + ».
func (r *ruinResolver) outcomes(raw, room string, log *Log) []content.RuinOutcome {
	text := strings.ReplaceAll(issueDiceRe.ReplaceAllString(stripWiki(raw), ""), "’", "'")
	text = strings.TrimSpace(strings.TrimRight(text, " .!"))
	if text == "" {
		return nil
	}
	text = issueGluedRe.ReplaceAllString(strings.ReplaceAll(text, "\u00a0", " "), "$1$2 $3")
	for _, w := range issueRewrites {
		text = strings.Replace(text, w[0], w[1], 1)
	}
	if text == "Santé, soif et faim remis au maximum" {
		return []content.RuinOutcome{{Vitals: map[content.Vital]int{content.Sante: 100, content.Soif: 100, content.Faim: 100}, Text: text, Source: "wiki"}}
	}
	if m := issueEitherAPRe.FindStringSubmatch(text); m != nil {
		return []content.RuinOutcome{{AP: atoi(m[1]), Text: text, Source: "wiki"}, {AP: atoi(m[2]), Text: text, Source: "wiki"}}
	}
	var alts []string
	if m := issueListRe.FindStringSubmatch(text); m != nil {
		for _, n := range regexp.MustCompile(`\d+`).FindAllString(m[1], -1) {
			alts = append(alts, n+" "+m[3])
		}
		alts = append(alts, m[2]+" "+m[3])
	} else if m := issueAltVital.FindStringSubmatch(text); m != nil {
		alts = []string{m[1] + "% " + m[3], m[2] + "% " + m[3]}
	} else {
		alts = splitAlternatives(text)
	}
	var out []content.RuinOutcome
	for _, alt := range alts {
		o := content.RuinOutcome{Text: text, Source: "wiki"}
		parsed, losing, sign := 0, false, ""
		var skipped []string
		for _, part := range r.splitParts(alt) {
			// « vous perdez le saucisson, la miche de pain, l'opinel et -10% de soif »
			if m := issueLoseRe.FindStringSubmatch(part); m != nil {
				losing, part = true, m[1]
			}
			if id, ok := r.thing(issueArticle.ReplaceAllString(part, "")); losing && ok {
				if o.Lose == nil {
					o.Lose = map[string]int{}
				}
				o.Lose[id]++
				parsed++
				continue
			}
			if m := issueUnsignedRe.FindStringSubmatch(part); m != nil && o.Vitals != nil && !strings.HasPrefix(part, "+") {
				part = sign + part // « -30% de faim, 30% de soif »
			}
			if part[0] == '-' || part[0] == '+' {
				sign = part[:1]
			}
			if r.effect(&o, part) {
				parsed++
			} else {
				skipped = append(skipped, part)
			}
		}
		if len(skipped) > 0 {
			log.Add("Ruines : issues non modélisées", "%s : %q", room, strings.Join(skipped, " / "))
		}
		if parsed > 0 {
			out = append(out, o)
		}
	}
	return out
}

// splitAlternatives splits « A, B ou C » into alternatives when the « ou » is between two quantities of things
// (not « 1 ou 2 appâts »).
func splitAlternatives(text string) []string {
	parts := strings.Split(text, " ou ")
	if len(parts) == 1 {
		return parts
	}
	for _, p := range parts[:len(parts)-1] {
		if regexp.MustCompile(`^\d+$`).MatchString(strings.TrimSpace(p)) || regexp.MustCompile(`(?:^|\s|-)\d+$`).MatchString(p) {
			return []string{text} // « 1 ou 2 appâts », « 17 ou 18 cristaux »
		}
	}
	var out []string
	for i, p := range parts {
		if i < len(parts)-1 {
			out = append(out, strings.Split(p, ", ")...)
		} else {
			out = append(out, p)
		}
	}
	return out
}

var issueSplitRe = regexp.MustCompile(`\s*(?:,\s+|\s+et\s+|\s+mais\s+|\s*\+\s+)`)

// splitParts splits on the separators, keeping the names that contain « et » (fruits et légumes, épée feu et or).
func (r *ruinResolver) splitParts(s string) []string {
	const keep = "§"
	low := strings.ToLower(s)
	for _, name := range r.etNames {
		for i := strings.Index(low, name); i >= 0; i = strings.Index(low, name) {
			s = s[:i] + strings.ReplaceAll(s[i:i+len(name)], " et ", keep) + s[i+len(name):]
			low = strings.ToLower(s)
		}
	}
	out := splitParts(s)
	for i := range out {
		out[i] = strings.ReplaceAll(out[i], keep, " et ")
	}
	return out
}

func splitParts(s string) []string {
	var out []string
	for _, p := range issueSplitRe.Split(s, -1) {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// effect parses one effect into o; false when the effect is not modelled (equipment wear, quest access...).
func (r *ruinResolver) effect(o *content.RuinOutcome, part string) bool {
	low := strings.ToLower(part)
	switch {
	case issueWearRe.MatchString(low): // « -2 à -5 points de solidité à tout l'équipement »: the middle
		m := issueWearRe.FindStringSubmatch(low)
		lo := atoi(m[1])
		o.WearAll = (lo + max(lo, atoi(m[2]))) / 2
		return true
	case issueRepairRe.MatchString(low):
		m := issueRepairRe.FindStringSubmatch(low)
		lo := atoi(m[1])
		n := (lo + max(lo, atoi(m[2]))) / 2
		if m[3] != "" {
			o.WearSlots = map[string]int{"jambes": -n}
		} else {
			o.WearAll = -n
		}
		return true
	case issueRangeRe.MatchString(part): // « -19 à -65% Santé »: the middle
		m := issueRangeRe.FindStringSubmatch(part)
		v, ok := vitalWords[ID(m[3])]
		if ok {
			if o.Vitals == nil {
				o.Vitals = map[content.Vital]int{}
			}
			o.Vitals[v] -= (atoi(m[1]) + atoi(m[2])) / 2
		}
		return ok
	case issueAllRe.MatchString(low):
		o.Vitals = map[content.Vital]int{}
		for _, v := range vitalWords {
			o.Vitals[v] = atoi(issueAllRe.FindStringSubmatch(low)[1])
		}
		return true
	case issueWearOnRe.MatchString(low):
		m := issueWearOnRe.FindStringSubmatch(low)
		lo := atoi(m[1])
		n := (lo + max(lo, atoi(m[2]))) / 2
		if m[3] == "équipement" {
			o.WearAll = n
			return true
		}
		o.WearSlots = map[string]int{}
		for _, slot := range map[string][]string{"pantalon": {"jambes"}, "veste": {"corps"}, "arme": {"arme"}, "protection de tête": {"tete"}, "calot": {"tete"}, "gants": {"main_droite", "main_gauche"}}[m[3]] {
			o.WearSlots[slot] = n
		}
		return true
	case strings.Contains(low, "point de vie restant"):
		o.LastBreath = true
		return true
	case strings.Contains(low, "maladie divisée par 2"):
		o.HalfDisease = true
		return true
	case strings.Contains(low, "destruction de l'arme"):
		o.LoseSlot = "arme"
		return true
	case strings.HasSuffix(low, "ocarina détruit"):
		o.Lose = map[string]int{content.Ocarina: 1}
		return true
	case strings.HasPrefix(low, "rien"):
		return true
	case strings.Contains(low, "sortie") && strings.Contains(low, "ruine"):
		o.Exit = true
		return true
	}
	if m := issueAPRe.FindStringSubmatch(part); m != nil {
		o.AP += atoi(m[1])
		if hi := atoi(m[2]); hi > atoi(m[1]) {
			o.APMax = hi
		}
		return true
	}
	if m := issueVitalRe.FindStringSubmatch(part); m != nil {
		if v, ok := vitalWords[ID(m[3])]; ok {
			n, _ := strconv.Atoi(m[2])
			if m[1] == "-" {
				n = -n
			}
			if o.Vitals == nil {
				o.Vitals = map[content.Vital]int{}
			}
			o.Vitals[v] += n
			return true
		}
		return false
	}

	if m := issueFightRe.FindStringSubmatch(part); m != nil {
		name := strings.TrimSpace(m[1])
		if id, ok := r.animals[nameKey(name)]; ok {
			o.Fight = id
		} else {
			o.Fight = "*"
		}
		return true
	}
	if id, ok := r.diseases[nameKey(issueDuration.ReplaceAllString(issueArticle.ReplaceAllString(strings.TrimPrefix(low, "1 "), ""), ""))]; ok {
		o.Disease = id
		return true
	}
	part = strings.TrimSpace(strings.TrimPrefix(part, "+"))
	qty, hi, name := 1, 0, part
	if m := issueQtyRe.FindStringSubmatch(part); m != nil {
		qty, name = atoi(m[1]), m[4]
		if m[3] != "" {
			hi = atoi(m[3])
		}
	} else {
		name = issueArticle.ReplaceAllString(part, "")
	}
	if m := issueTakeRe.FindStringSubmatch(part); m != nil {
		id, ok := r.thing(m[3])
		if ok {
			if o.Lose == nil {
				o.Lose = map[string]int{}
			}
			lo := atoi(m[1])
			o.Lose[id] += (lo + max(lo, atoi(m[2]))) / 2 // the middle, as for the wear
		}
		return ok
	}
	setName := issueArticle.ReplaceAllString(strings.ToLower(regexp.MustCompile(`\s*\(.*\)$`).ReplaceAllString(name, "")), "")
	if set := r.sets[nameKey(strings.TrimSuffix(strings.TrimSuffix(setName, " quelconques"), " quelconque"))]; len(set) > 0 {
		if setName == "vêtement de pirate" && strings.Contains(low, "sabre compris") {
			set = append(slices.Clone(set), "sabre_pirate")
		}
		if len(o.Any) > 0 { // « 20 ressources minérales et 1 artefact »
			o.Also, o.AlsoQty = set, qty
			return true
		}
		o.Any, o.AnyQty, o.AnyMax = set, qty, hi
		return true
	}
	if set := r.sets[nameKey("vêtement en ivoire")]; setName == "armure complète en ivoire" && len(set) > 0 {
		o.Give = map[string]int{}
		for _, id := range set {
			o.Give[id] = 1
		}
		return true
	}
	if m := issueEitherRe.FindStringSubmatch(part); m != nil { // « 1 moût dans une marmite en tôle ou 1 sucre » among other things
		a, okA := r.thing(m[1])
		b, okB := r.thing(m[2])
		if okA && okB {
			o.Any, o.AnyQty = []string{a, b}, 1
			return true
		}
	}
	id, ok := r.thing(name)
	if !ok || qty <= 0 {
		return false
	}
	if o.Give == nil {
		o.Give = map[string]int{}
	}
	o.Give[id] += qty
	if hi > qty {
		if o.GiveMax == nil {
			o.GiveMax = map[string]int{}
		}
		o.GiveMax[id] = o.Give[id] - qty + hi
	}
	return true
}

// cost parses the price of an action: « -100 bois », « -1 veste et -1 pantalon en cuir », « -15% d'énergie »,
// « -25% Santé », « 1 engrenage, 5 cordelettes ».
func (r *ruinResolver) cost(a *content.RuinAction, raw, room string, log *Log) {
	text := stripWiki(raw)
	for _, part := range splitParts(text) {
		part = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(part), "-"))
		if m := regexp.MustCompile(`^(\d+)\s*%\s*(?:de |d')?(\S+)`).FindStringSubmatch(part); m != nil {
			if v, ok := vitalWords[ID(m[2])]; ok {
				if v == content.Energie {
					a.Energy = atoi(m[1])
				} else {
					if a.CostVitals == nil {
						a.CostVitals = map[content.Vital]int{}
					}
					a.CostVitals[v] -= atoi(m[1])
				}
				continue
			}
		}
		if m := issueQtyRe.FindStringSubmatch(part); m != nil {
			if id, ok := r.thing(m[4]); ok {
				if a.Consumes == nil {
					a.Consumes = map[string]int{}
				}
				a.Consumes[id] += atoi(m[1])
				continue
			}
		}
		log.Add("Ruines : coûts non modélisés", "%s / %s : %q", room, a.Name, part)
	}
}
