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
	barWidth        = 170 // px, width of bg-barre_etat.gif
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

// vitalNames is in the order of the V2 screenshot (Santé, Faim / Hygiène, Soif), with the wiki icons.
var vitalNames = []struct {
	v          content.Vital
	name, icon string
}{
	{content.Sante, "Santé", "Santé.gif"}, {content.Faim, "Faim", "Faim.gif"},
	{content.Hygiene, "Hygiène", "Hygiène.gif"}, {content.Soif, "Soif", "Soif.gif"},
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

// Bar fills sampled from Screenshot_V2.jpg (orange gauges, energy bar). The screenshot shows no
// green, yellow or red gauge: those three are guesses in the same light palette.
var levelColors = map[string]string{
	"vert":   "#b6e67c", // guess
	"jaune":  "#f6dc6a", // guess
	"orange": "#f8b76a",
	"rouge":  "#f2897a", // guess
}

const energyColor = "#8cec7b"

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

type vitalView struct {
	Name, Label, Level, Color, Icon string
	Value, Width                    int
}

func barView(n int) (int, int) {
	n = min(max(n, 0), 100)
	return n, n * barWidth / 100
}

// ---- page data ----

type moveView struct{ Dir, Title string }

type actionView struct {
	ID, Name, Image string
	Energy          int
	Islands         []islandOption // dolphin destinations
	Items           []islandOption // owned traps the action can place
}

// islandOption is an option of a select (dolphin island, trap item).
type islandOption struct{ ID, Name string }

type foodView struct {
	ID, Name, Image string
	Qty             int
}

type objectiveView struct {
	Text, Name, Image string
	Have, Need        int
	Remaining         int
	Done              bool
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
	ComaUntil       string
	Disease         *diseaseView
	Vitals          []vitalView
	Energy          vitalView
	MoveID          string
	Moves           []moveView
	Attack, Defense int
	Equipment       [4][3]slotView
	Actions         []actionView
	Traps           []string // traps placed on the player's cell
	Food            []foodView
	Level           int
	Objectives      []objectiveView
	Journal         []string // log lines shown once
	Combat          *combatView
}

type combatView struct {
	Name, Image                 string
	Attack, Life                int
	PlayerAttack, PlayerDefense int
	Rounds                      []roundView
	Outcome                     string
	Loot                        []lootView
	AP                          int
}

type roundView struct {
	N, AnimalHit, Damage, PlayerHit int
	Struck                          bool
	Ammo                            string
	Broken                          []string
}

type lootView struct {
	Name string
	Qty  int
}

// combatView names the animal, items and loot of a fight sheet (wording of wiki:Chasse).
func (s *server) combatView(cb *game.Combat) *combatView {
	if cb == nil {
		return nil
	}
	v := &combatView{Name: cb.Animal, Attack: cb.Attack, Life: cb.Life, PlayerAttack: cb.PlayerAttack,
		PlayerDefense: cb.PlayerDefense, Outcome: game.CombatMessage(s.content, cb), AP: cb.AP}
	if a, ok := s.content.Animals[cb.Animal]; ok {
		v.Name, v.Image = a.Name, imgURL(a.Image)
	}
	for i, r := range cb.Rounds {
		rv := roundView{N: i + 1, AnimalHit: r.AnimalHit, Damage: r.Damage, PlayerHit: r.PlayerHit,
			Struck: cb.Outcome != game.OutcomeComa || i < len(cb.Rounds)-1}
		if r.Ammo != "" {
			rv.Ammo = s.name(r.Ammo)
		}
		for _, id := range r.Broken {
			rv.Broken = append(rv.Broken, s.name(id))
		}
		v.Rounds = append(v.Rounds, rv)
	}
	for id, q := range cb.Loot {
		v.Loot = append(v.Loot, lootView{Name: s.name(id), Qty: q})
	}
	sort.Slice(v.Loot, func(i, j int) bool { return v.Loot[i].Name < v.Loot[j].Name })
	return v
}

// moveDirs lists the 8 arrows of the move box (SeDeplacer.jpg) with their row/column deltas.
var moveDirs = []struct {
	dir    string
	dr, dc int
}{
	{"no", -1, -1}, {"n", -1, 0}, {"ne", -1, 1}, {"o", 0, -1}, {"e", 0, 1}, {"so", 1, -1}, {"s", 1, 0}, {"se", 1, 1},
}

// equipmentSlots places the item slots on the 3x4 #equipement grid; the top corners hold
// attack and defense.
var equipmentSlots = [4][3]string{
	{"", "tete", ""},
	{"arme", "corps", "bouclier"},
	{"main_droite", "jambes", "main_gauche"},
	{"outil", "pieds", ""},
}

// slotSilhouettes are the faded outlines the original drew in empty slots (none for tete and outil).
var slotSilhouettes = map[string]string{
	"arme": "Arme_grand.gif", "bouclier": "Bouclier_grand.gif", "corps": "Veste_grand.gif", "jambes": "Pantalon_grand.gif",
	"main_droite": "Maind_grand.gif", "main_gauche": "Maing_grand.gif", "pieds": "Pieds_grand.gif",
}

// campObjectiveImage illustrates the own_camp objective (icon of the action).
const campObjectiveImage = "Installer_son_campement.gif"

func (s *server) jeuData(r *http.Request, st *game.State) jeuData {
	now := s.now()
	c := s.content
	coord := content.CellLabel(st.Pos.Row, st.Pos.Col)
	d := jeuData{
		pageBase:  s.chrome(r),
		Island:    c.Islands[st.Pos.Island].Name,
		Coord:     coord,
		CoordDash: coord[:1] + "-" + coord[1:],
		InComa:    st.InComa,
		Level:     st.Level,
	}
	d.Player = s.playerChrome(st)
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
	if st.InComa {
		d.ComaUntil = st.ComaUntil.In(s.cfg.Location).Format("02/01 à 15h04")
	}
	d.Disease = s.diseaseView(st)
	d.Terrain, _ = game.TerrainAt(c, st.Pos)
	d.TerrainTile = imgURL(d.Terrain.Image)

	for _, vn := range vitalNames {
		label, level := vitalLevel(vn.v, st.Vitals[vn.v])
		val, w := barView(st.Vitals[vn.v])
		d.Vitals = append(d.Vitals, vitalView{Name: vn.name, Label: label, Level: level, Color: levelColors[level], Icon: imgURL(vn.icon), Value: val, Width: w})
	}
	val, w := barView(st.Vitals[content.Energie])
	d.Energy = vitalView{Name: "Énergie", Value: val, Width: w, Color: energyColor}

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
		av := actionView{ID: a.ID, Name: a.Name, Image: imgURL(a.Image), Energy: a.Energy}
		if a.ID == game.ActionDolphin {
			for _, id := range game.DolphinDestinations(st, c, s.cfg) {
				av.Islands = append(av.Islands, islandOption{ID: id, Name: c.Islands[id].Name})
			}
		}
		if a.Kind == "trap_place" {
			for _, id := range game.TrapChoices(st, a) {
				av.Items = append(av.Items, islandOption{ID: id, Name: s.name(id)})
			}
		}
		d.Actions = append(d.Actions, av)
	}

	for _, m := range moveDirs {
		title := "Hors de l'île"
		dest := game.Pos{Island: st.Pos.Island, Row: st.Pos.Row + m.dr, Col: st.Pos.Col + m.dc}
		if t, ok := game.TerrainAt(c, dest); ok {
			title = content.CellLabel(dest.Row, dest.Col) + " : " + t.Name
		}
		d.Moves = append(d.Moves, moveView{Dir: m.dir, Title: title})
	}

	d.Attack, d.Defense = game.Attack(st, c), game.Defense(st, c)
	for i, row := range equipmentSlots {
		for j, slot := range row {
			d.Equipment[i][j] = slotView{Slot: slot, Silhouette: imgURL(slotSilhouettes[slot])}
			if id := st.Equipped[slot]; slot != "" && id != "" {
				d.Equipment[i][j] = s.equippedView(st, slot, id)
			}
		}
	}

	for id, q := range st.Inventory {
		if rs, ok := c.Resources[id]; ok && rs.Consumable && q > 0 {
			d.Food = append(d.Food, foodView{ID: id, Name: rs.Name, Image: imgURL(rs.Image), Qty: q})
		}
	}
	sort.Slice(d.Food, func(i, j int) bool { return d.Food[i].Name < d.Food[j].Name })

	for _, p := range game.Progress(st, c) {
		o := p.Objective
		need := max(o.Count, 1)
		v := objectiveView{
			Text: s.objectiveText(o), Name: s.name(o.Target), Image: s.image(o.Target),
			Have: p.Have, Need: need, Remaining: max(need-p.Have, 0), Done: p.Done,
		}
		switch o.Kind {
		case "own_camp":
			v.Name, v.Image = "Campement", imgURL(campObjectiveImage)
		case "ap":
			v.Name = "Points d'aventure"
		case "vital":
			v.Name, v.Image = vitalName(content.Vital(o.Target))
		}
		d.Objectives = append(d.Objectives, v)
	}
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

func (s *server) action() http.HandlerFunc {
	return s.postHandler("/jeu/jouer.html", func(form url.Values) (mutation, string) {
		in, bad := parseInput(form)
		if bad != "" {
			return nil, bad
		}
		return func(st *game.State) (game.Result, error) {
			return game.Do(st, s.content, s.cfg, s.rng, in, s.now())
		}, ""
	})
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
