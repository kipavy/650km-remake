package web

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"

	"km650/internal/content"
	"km650/internal/game"
)

const (
	flashCookieName = "flash"
	maxActionBody   = 64 << 10
)

// lockedRNG shares one generator between concurrent requests of different players.
type lockedRNG struct {
	mu sync.Mutex
	r  game.RNG
}

func newLockedRNG() *lockedRNG {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return &lockedRNG{r: game.NewRNG(int64(binary.LittleEndian.Uint64(b[:])))}
}

func (l *lockedRNG) Intn(n int) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.r.Intn(n)
}

func (l *lockedRNG) Float64() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.r.Float64()
}

// ---- flash messages ----

type flash struct {
	Error    bool         `json:"e,omitempty"`
	Messages []string     `json:"m"`
	Combat   *game.Combat `json:"c,omitempty"` // fight sheet of the action, shown in #resultat
}

func encodeFlash(f flash) string {
	b, _ := json.Marshal(f)
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeFlash(s string) (flash, bool) {
	var f flash
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || json.Unmarshal(b, &f) != nil || len(f.Messages) == 0 {
		return flash{}, false
	}
	return f, true
}

func newFlashCookie(r *http.Request, value string, maxAge int) *http.Cookie {
	path := "/jeu/"
	if strings.HasPrefix(r.URL.Path, "/admin/") {
		path = "/admin/"
	}
	return &http.Cookie{
		Name: flashCookieName, Value: value, Path: path, MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: secureRequest(r),
	}
}

func setFlash(w http.ResponseWriter, r *http.Request, f flash) {
	http.SetCookie(w, newFlashCookie(r, encodeFlash(f), 60))
}

// takeFlash returns the pending flash, if any, and clears it.
func takeFlash(w http.ResponseWriter, r *http.Request) *flash {
	c, err := r.Cookie(flashCookieName)
	if err != nil || c.Value == "" {
		return nil
	}
	http.SetCookie(w, newFlashCookie(r, "", -1))
	f, ok := decodeFlash(c.Value)
	if !ok {
		return nil
	}
	return &f
}

// ---- vitals ----

// vitalNames is in the order of the capture ([J]jouer.html:665-750: Santé, Faim, Hygiène, Soif). key builds the ids
// survivant-<key> and icone-<key>; icon is the wiki icon used by the objectives.
var vitalNames = []struct {
	v               content.Vital
	key, name, icon string
}{
	{content.Sante, "sante", "Santé", "Santé.gif"}, {content.Faim, "faim", "Faim", "Faim.gif"},
	{content.Hygiene, "hygiene", "Hygiène", "Hygiène.gif"}, {content.Soif, "soif", "Soif", "Soif.gif"},
}

// vitalAlerts are the texts of the « ? » buttons ([J]jouer.html:671, 696, 721, 746), with the gauge value.
var vitalAlerts = map[content.Vital]string{
	content.Sante:   "Vous avez %d%% de santé. Pour vous soigner manger de la viande, utilisez des artefacts ou passez la nuit dans votre campement.",
	content.Faim:    "Votre niveau de faim est de %d%%. Il faut manger pour augmenter ce pourcentage. A 0%% vous perdez 1 point de santé par heure.",
	content.Hygiene: "Votre hygiène est de %d%%. Lavez-vous pour être proche de 100%%. A 0%% vous perdez 1%% de santé toutes les 2 heures.",
	content.Soif:    "Votre niveau de soif est de %d%%. Augmentez votre niveau en buvant dans une source ou utilisez des artefacts. A 0%%, vous perdez 2 points de santé par heure.",
}

// Labels from the wiki, from the best level (vert) to the worst (rouge); "Affamé", "Légère soif"
// and "Mal en point" are guesses.
var vitalLabels = map[content.Vital][4]string{
	content.Faim:    {"Ventre plein", "Petit creux", "Fringale", "Affamé"},
	content.Soif:    {"Bien hydraté", "Légère soif", "Gorge sèche", "Mort de soif"},
	content.Hygiene: {"Sent la rose", "Pue un peu", "Attire les mouches", "Nauséabond"},
	content.Sante:   {"En pleine forme", "Légèrement blessé", "Amoché", "Mal en point"},
}

var levelNames = [4]string{"vert", "jaune", "orange", "rouge"}

// barColours maps a level to the name of its barre_etat_<couleur>_0[1-3].gif (the four colours are captured).
var barColours = map[string]string{"vert": "verte", "jaune": "jaune", "orange": "orange", "rouge": "rouge"}

// vitalLevel maps a gauge value to its label and level: 76-100, 51-75, 26-50, 0-25.
func vitalLevel(v content.Vital, n int) (label, level string) {
	i := 3
	switch {
	case n > 75:
		i = 0
	case n > 50:
		i = 1
	case n > 25:
		i = 2
	}
	return vitalLabels[v][i], levelNames[i]
}

// vitalView is a gauge of #stats-joueur: the middle GIF of the bar is Width px wide.
type vitalView struct {
	Key, Name, Label, Level, Colour, Alert string
	Value                                  int
	Width                                  string
}

// barWidth is the width of the middle GIF in tenths of a pixel per percent: 24 for the energy bar (240 px at 100 %),
// 16 for the small ones (80 px at 50 %), printed like the capture ("240.0", "80.0").
func barWidth(n, tenths int) string {
	n = min(max(n, 0), 100)
	return fmt.Sprintf("%.1f", float64(n*tenths)/10)
}

// ---- page data ----

// moveView is one move arrow: Dir is the Input direction, Name the label of the link.
type moveView struct{ Dir, Name string }

type actionView struct {
	ID, Name, Image string
	RetroID         int // a#<RetroID>, action.html?id=<RetroID>
	Energy          int
	Islands         []islandOption // dolphin destinations
	Items           []islandOption // owned traps the action can place
	Choice          bool           // needs a choice (island, trap): listed in #actions-choix, not as an a#id
}

// islandOption is an option of a select (dolphin island, trap item).
type islandOption struct{ ID, Name string }

// foodField is one of the 4 fields of form#seNourrir, with the stock above it.
type foodField struct {
	Field string
	Stock int
}

type objectiveView struct {
	Text, Name, Image string
	Tip               string // infobulle and alt: the name, plus "have / need" for the kinds the retro does not have
	Have, Need        int
	Remaining         int
	Done              bool
	Possession        bool // image 60x60 without number (possession and equipment); else image 45x45 and the remainder
	Detail            bool // the tooltip adds "have / need" (guess: kinds the retro does not have)
}

type jeuData struct {
	pageBase

	Login           string
	Island, Coord   string
	CoordDash       string // "G-6", as under the move arrows
	Days            int
	HasDays         bool
	Terrain         content.Terrain
	TerrainTile     string
	AtCamp          bool
	InComa          bool
	Disease         *diseaseView
	Vitals          []vitalView
	Energy          vitalView
	MoveID          string
	Moves           []moveView
	Attack, Defense int
	Slots           map[string]*slotView // by retro name: tete, arme, torse, bouclier, main-droite, jambes, main-gauche, bottes
	Actions         []actionView
	CampActions     []actionView // the camp actions, listed on campement.html
	Choices         []actionView // actions with a choice, posted to /jeu/action_choix.html (guess)
	Gain            *gainView    // the single resource of a gathering, shown like the retro ("Vous récupérez N unités de X")
	Traps           []string     // traps placed on the player's cell
	Food            [4]foodField
	Level           int
	LevelShown      int // the first level is « Niveau 0 »
	Objectives      []objectiveView
	CanLevelUp      bool
	Journal         []string // log lines shown once
	Combat          *combatView
}

type gainView struct {
	Image, Name string
	Qty         int
}

type combatView struct {
	Name, Lower, Image          string // Lower: combat.html writes « Vous combattez un(e) araignée matoutou »
	Attack, Life                int
	PlayerAttack, PlayerDefense int
	Rounds                      []roundView
	Outcome                     string // the outcome line (game.CombatMessage)
	Win, Flee, Coma             bool
	Left                        int // life the animal flees with
	Loot                        []lootView
	AP                          int
	APImage                     string
}

type roundView struct {
	N, AnimalHit, Damage, PlayerHit int
	AnimalStruck                    bool
	Ammo                            string
	Broken                          []string
}

type lootView struct {
	Name, Lower, Image string // Lower: the retro writes the names in lower case
	Qty                int
}

// combatView names the animal, items and loot of a fight sheet (wording of wiki:Chasse).
func (s *server) combatView(cb *game.Combat) *combatView {
	if cb == nil {
		return nil
	}
	v := &combatView{Name: cb.Animal, Attack: cb.Attack, Life: cb.Life, PlayerAttack: cb.PlayerAttack,
		PlayerDefense: cb.PlayerDefense, Outcome: game.CombatMessage(s.content, cb), AP: cb.AP, APImage: imgURL(apRetroImage),
		Win: cb.Outcome == game.OutcomeWin, Flee: cb.Outcome == game.OutcomeFlee, Coma: cb.Outcome == game.OutcomeComa, Left: cb.Left}
	if a, ok := s.content.Animals[cb.Animal]; ok {
		v.Name, v.Image = a.Name, imgURL(a.Image)
	}
	v.Lower = strings.ToLower(v.Name)
	for i, r := range cb.Rounds {
		rv := roundView{N: i + 1, AnimalHit: r.AnimalHit, Damage: r.Damage, PlayerHit: r.PlayerHit, AnimalStruck: r.AnimalStruck}
		if r.Ammo != "" {
			rv.Ammo = s.name(r.Ammo)
		}
		for _, id := range r.Broken {
			rv.Broken = append(rv.Broken, strings.ToLower(s.name(id))) // « pantalon en tissu a été détruit(e). »
		}
		v.Rounds = append(v.Rounds, rv)
	}
	for id, q := range cb.Loot {
		v.Loot = append(v.Loot, lootView{Name: s.name(id), Lower: strings.ToLower(s.name(id)), Image: imgURL(s.content.Items[id].Image), Qty: q})
	}
	sort.Slice(v.Loot, func(i, j int) bool { return v.Loot[i].Name < v.Loot[j].Name })
	return v
}

// moveDirs lists the 8 arrows with their row/column deltas and the label of the link ([J]jouer.html:603-613).
var moveDirs = []struct {
	dir, name string
	dr, dc    int
}{
	{"no", "Nord-Ouest", -1, -1}, {"n", "Nord", -1, 0}, {"ne", "Nord-Est", -1, 1}, {"o", "Ouest", 0, -1},
	{"e", "Est", 0, 1}, {"so", "Sud-Ouest", 1, -1}, {"s", "Sud", 1, 0}, {"se", "Sud-Est", 1, 1},
}

// retroSlots maps our equipment slots to the boxes of #inventaire-joueur. The retro has no « outil » box: the
// tool stays equipped (inventory page) but is not drawn here.
var retroSlots = map[string]string{
	"tete": "tete", "arme": "arme", "corps": "torse", "bouclier": "bouclier", "main_droite": "main-droite",
	"jambes": "jambes", "main_gauche": "main-gauche", "pieds": "bottes",
}

// eatFields maps the fields of form#seNourrir to the consumable resources, in the order of the capture.
var eatFields = [4]struct{ field, resource string }{
	{"coquillages", "coquillage"}, {"fruits", "fruits_et_legumes"}, {"poissons", "poisson"}, {"viandes", "viande"},
}

// campObjectiveImage illustrates the own_camp objective: the image of the object 14 « campement » of the retro
// (details/objectifs.html:283, copied from sources/).
const campObjectiveImage = "/media/7/data/objets/14/65745265.gif"

func (s *server) jeuData(r *http.Request, st *game.State) jeuData {
	now := s.now()
	c := s.content
	coord := content.CellLabel(st.Pos.Row, st.Pos.Col)
	d := jeuData{
		pageBase:   s.chrome(r),
		Island:     c.Islands[st.Pos.Island].Name,
		Coord:      coord,
		CoordDash:  coord[:1] + "-" + coord[1:],
		InComa:     st.InComa,
		Level:      st.Level,
		LevelShown: max(st.Level-1, 0),
	}
	d.Player = s.playerChrome(st)
	d.Monde = s.monde(r, st) // plan 4: jouer.html is built here, not by s.base
	d.AtCamp = st.Camp != nil && *st.Camp == st.Pos
	if uid, ok := currentUser(r); ok {
		var err error
		if d.Login, err = s.st.Login(uid); err != nil {
			log.Printf("login of user %d: %v", uid, err)
		}
	}
	if !st.Created.IsZero() {
		d.HasDays = true
		d.Days = max(int(now.Sub(st.Created).Hours()/24), 0)
	}
	d.Disease = s.diseaseView(st)
	d.Terrain, _ = game.TerrainAt(c, st.Pos)
	d.TerrainTile = imgURL(d.Terrain.Image)

	for _, vn := range vitalNames {
		n := min(max(st.Vitals[vn.v], 0), 100)
		label, level := vitalLevel(vn.v, n)
		d.Vitals = append(d.Vitals, vitalView{Key: vn.key, Name: vn.name, Label: label, Level: level, Colour: barColours[level],
			Alert: fmt.Sprintf(vitalAlerts[vn.v], n), Value: n, Width: barWidth(n, 16)})
	}
	en := min(max(st.Vitals[content.Energie], 0), 100)
	_, enLevel := vitalLevel(content.Energie, en) // same thresholds as the small bars
	d.Energy = vitalView{Key: "energie", Name: "Energie", Value: en, Colour: barColours[enLevel], Width: barWidth(en, 24)}

	for _, tr := range game.TrapsAt(st, st.Pos) {
		next := "prêt à relever"
		if now.Before(tr.NextAt) {
			next = "prochaine relève à " + tr.NextAt.In(s.cfg.Location).Format("15h04")
		}
		d.Traps = append(d.Traps, fmt.Sprintf("Piège posé ici : %s (%d relève(s), %s)", s.name(tr.Item), tr.Uses, next))
	}
	for _, a := range game.Available(st, c, s.cfg, now) {
		if a.Kind == "move" {
			d.MoveID = a.ID
			continue
		}
		// guess : the retro lists camp objects (hammock...) apart, in #actions-objet
		av := actionView{ID: a.ID, Name: a.Name, Image: imgURL(a.Image), Energy: a.Energy, RetroID: a.RetroID}
		if a.ID == game.ActionDolphin {
			for _, id := range game.DolphinDestinations(st, c, s.cfg) {
				av.Islands = append(av.Islands, islandOption{ID: id, Name: c.Islands[id].Name})
			}
			if len(av.Islands) == 0 {
				continue // no known island to go to: not shown
			}
		}
		if a.Kind == "trap_place" {
			for _, id := range game.TrapChoices(st, a) {
				av.Items = append(av.Items, islandOption{ID: id, Name: s.name(id)})
			}
			if len(av.Items) == 0 {
				continue // no trap owned: not shown
			}
		}
		if a.CampOnly || a.Kind == "nap" {
			d.CampActions = append(d.CampActions, av) // listed on campement.html (actionner.html), not on jouer.html
			continue
		}
		av.Choice = len(av.Islands) > 0 || len(av.Items) > 0
		if av.Choice {
			d.Choices = append(d.Choices, av)
		}
		d.Actions = append(d.Actions, av)
	}

	for _, m := range moveDirs {
		d.Moves = append(d.Moves, moveView{Dir: m.dir, Name: m.name})
	}

	d.Attack, d.Defense = game.Attack(st, c), game.Defense(st, c)
	d.Slots = map[string]*slotView{}
	for slot, id := range st.Equipped {
		if name, ok := retroSlots[slot]; ok && id != "" {
			v := s.equippedView(st, slot, id)
			d.Slots[name] = &v
		}
	}

	for i, f := range eatFields {
		d.Food[i] = foodField{Field: f.field, Stock: max(st.Inventory[f.resource], 0)}
	}

	progress := game.Progress(st, c)
	allDone := len(progress) > 0
	for _, p := range progress {
		o := p.Objective
		need := max(o.Count, 1)
		v := objectiveView{
			Text: s.objectiveText(o), Name: s.name(o.Target), Image: s.image(o.Target),
			Have: p.Have, Need: need, Remaining: max(need-p.Have, 0), Done: p.Done,
			Possession: o.Kind == "own_camp" || o.Kind == "own_item" || o.Kind == "equipped",
			Detail:     o.Kind == "kill" || o.Kind == "ap" || o.Kind == "vital",
		}
		allDone = allDone && p.Done
		switch o.Kind {
		case "own_camp":
			v.Name, v.Image = "Campement", campObjectiveImage
		case "ap":
			v.Name = "Points d'aventure"
		case "vital":
			v.Name, v.Image = vitalName(content.Vital(o.Target))
		}
		v.Tip = strings.ToLower(v.Name) // the capture names objectives in lower case ("fruits et légumes")
		if v.Detail {
			v.Tip = fmt.Sprintf("%s : %d / %d", v.Tip, v.Have, v.Need)
		}
		d.Objectives = append(d.Objectives, v)
	}
	d.CanLevelUp = allDone && game.HasLevel(c, st.Level+1)
	return d
}

func (s *server) objectiveText(o content.Objective) string {
	name := s.name(o.Target)
	switch o.Kind {
	case "own_camp":
		return "Installer son campement"
	case "equipped":
		return "Équiper : " + name
	case "own_resource", "own_item":
		return "Posséder : " + name
	case "kill":
		return "Tuer : " + name
	case "ap":
		return "Points d'aventure"
	case "vital":
		n, _ := vitalName(content.Vital(o.Target))
		return n + " (%)"
	}
	return name
}

// ---- handlers ----

func (s *server) jouer(w http.ResponseWriter, r *http.Request) {
	st, lines, ok := s.load(w, r, func(uid int64) { s.nouveau(w, r, uid) }, true)
	if !ok {
		return
	}
	d := s.jeuData(r, &st)
	d.Journal = lines
	d.Flash = takeFlash(w, r)
	if d.Flash != nil {
		d.Combat = s.combatView(d.Flash.Combat)
	}
	s.render(w, "jouer", d)
}

func (s *server) nouveau(w http.ResponseWriter, r *http.Request, uid int64) {
	island, row, col, err := s.content.StartPos()
	if err != nil {
		s.serverError(w, err)
		return
	}
	start := game.Pos{Island: island, Row: row, Col: col}
	st := game.NewState(s.content, s.cfg, start, s.now())
	if err := s.grantStartGifts(uid, &st); err != nil {
		s.serverError(w, err)
		return
	}
	if err := s.st.CreatePlayer(uid, st); err != nil {
		// A concurrent first visit may have created it already.
		if _, gerr := s.st.GetPlayer(uid); gerr != nil {
			s.serverError(w, err)
			return
		}
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusSeeOther)
		return
	}
	s.render(w, "nouveau", s.jeuData(r, &st))
}

const badRequest = "Requête invalide."

// parseInput reads action, dir, ile (dolphin only), objet (trap to place) and eat[<id>] from the body; any other field is refused.
func parseInput(form url.Values) (game.Input, string) {
	var in game.Input
	hasIsland := false
	hasItem := false
	for k, vs := range form {
		if len(vs) != 1 {
			return in, badRequest
		}
		v := strings.TrimSpace(vs[0])
		switch {
		case k == "_csrf":
		case k == "action":
			in.Action = v
		case k == "dir":
			in.Dir = v
		case k == "ile":
			in.Island, hasIsland = v, true
		case k == "objet":
			in.Item, hasItem = v, true
		case strings.HasPrefix(k, "eat[") && strings.HasSuffix(k, "]") && len(k) > 5:
			if v == "" {
				continue
			}
			q, err := strconv.Atoi(v)
			if err != nil {
				return in, "Quantité invalide."
			}
			if q == 0 {
				continue
			}
			if in.Eat == nil {
				in.Eat = map[string]int{}
			}
			in.Eat[k[4:len(k)-1]] = q
		default:
			return in, badRequest
		}
	}
	switch {
	case in.Action == "":
		return in, "Aucune action choisie."
	case len(in.Eat) > 0 && in.Action != game.ActionEat:
		return in, badRequest
	case hasIsland && in.Action != game.ActionDolphin:
		return in, badRequest
	case hasItem && (in.Action == game.ActionEat || in.Action == game.ActionDolphin || in.Action == game.ActionComaExit):
		return in, badRequest
	}
	return in, ""
}

// choixPost is the small POST form of the actions that need a choice (island of the dolphin, trap to place), which
// ajax.js cannot send (it only knows the id). guess: the retro captures show no such choice.
func (s *server) choixPost() http.HandlerFunc {
	return s.postHandler("/jeu/jouer.html", func(form url.Values) (mutation, string) {
		in, bad := parseInput(form)
		if bad != "" {
			return nil, bad
		}
		if a, ok := s.content.Actions[in.Action]; in.Action != game.ActionDolphin && (!ok || a.Kind != "trap_place") {
			return nil, badRequest
		}
		return func(st *game.State) (game.Result, error) {
			return game.Do(st, s.content, s.cfg, s.rng, in, s.now())
		}, ""
	})
}

// seNourrirPost is form#seNourrir of jouer.html ([J]jouer.html:914-969): the 4 fields coquillages, fruits, poissons
// and viandes are always sent, empty for 0. The result reads like the retro one (joueur/log.jsonl: « Vos
// caractéristiques ont été modifiées : Faim : 20 Soif : 20 »).
func (s *server) seNourrirPost() http.HandlerFunc {
	return s.postHandler("/jeu/jouer.html", func(form url.Values) (mutation, string) {
		f, bad := formFields(form, eatFields[0].field, eatFields[1].field, eatFields[2].field, eatFields[3].field)
		if bad != "" {
			return nil, bad
		}
		eat := map[string]int{}
		for _, ef := range eatFields {
			if f[ef.field] == "" {
				continue
			}
			q, err := strconv.Atoi(f[ef.field])
			if err != nil || q < 0 {
				return nil, "Quantité invalide."
			}
			if q > 0 {
				eat[ef.resource] = q
			}
		}
		return func(st *game.State) (game.Result, error) {
			res, err := game.Do(st, s.content, s.cfg, s.rng, game.Input{Action: game.ActionEat, Eat: eat}, s.now())
			if err != nil {
				return game.Result{}, err
			}
			res.Messages = []string{s.eatMessage(eat)}
			return res, nil
		}, ""
	})
}

// eatMessage lists the change of each gauge (the sum of the effects of what is eaten, in the order of the gauges;
// the order, the sign of a loss and the gauges left out when unchanged are guesses: the capture only has gains).
func (s *server) eatMessage(eat map[string]int) string {
	msg := "Vos caractéristiques ont été modifiées :"
	for _, vn := range vitalNames {
		d := 0
		for id, q := range eat {
			d += s.content.Resources[id].Eat[vn.v] * q
		}
		if d != 0 {
			msg += fmt.Sprintf(" %s : %d", vn.name, d)
		}
	}
	return msg
}

func refusalText(err error) string {
	return strings.TrimPrefix(err.Error(), fmt.Sprintf("%s: ", game.ErrRefused))
}

// grantStartGifts adds the tea gift and the item chosen at registration; accounts without a choice get nothing.
func (s *server) grantStartGifts(uid int64, st *game.State) error {
	item, err := s.st.StartItem(uid)
	if err != nil {
		return err
	}
	if item == "" {
		return nil
	}
	if st.Inventory == nil {
		st.Inventory = map[string]int{}
	}
	if s.cfg.StartTea > 0 {
		st.Inventory["sachet_de_the"] += s.cfg.StartTea
	}
	for _, c := range startChoices {
		if c.item == item {
			st.Inventory[item] += c.qty
		}
	}
	return nil
}

type diseaseView struct {
	Name, Effect, Until string
}

// diseaseVitals orders the effects like the gauges, then énergie.
var diseaseVitals = []struct {
	v    content.Vital
	name string
}{{content.Sante, "Santé"}, {content.Faim, "Faim"}, {content.Hygiene, "Hygiène"}, {content.Soif, "Soif"}, {content.Energie, "Énergie"}}

// diseaseView describes the active disease: name, hourly effect and end time in cfg.Location.
func (s *server) diseaseView(st *game.State) *diseaseView {
	if st.Disease == nil {
		return nil
	}
	d, ok := s.content.Diseases[st.Disease.ID]
	if !ok {
		return nil
	}
	var parts []string
	for _, vn := range diseaseVitals {
		if x, ok := d.PerHour[vn.v]; ok && x != 0 {
			sign := "+"
			if x < 0 {
				sign = "−"
			}
			n := strings.Replace(strconv.FormatFloat(math.Abs(x), 'f', -1, 64), ".", ",", 1)
			parts = append(parts, sign+n+" % "+vn.name)
		}
	}
	v := &diseaseView{Name: d.Name, Until: st.Disease.Until.In(s.cfg.Location).Format("02/01 à 15h04")}
	if len(parts) > 0 {
		v.Effect = strings.Join(parts, ", ") + " par heure"
	}
	return v
}

// vitalName returns the display name and icon URL of a vital.
func vitalName(v content.Vital) (string, string) {
	for _, vn := range vitalNames {
		if vn.v == v {
			return vn.name, imgURL(vn.icon)
		}
	}
	return string(v), ""
}
