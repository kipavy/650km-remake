package web

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"

	"km650/internal/content"
	"km650/internal/game"
	"km650/internal/store"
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
	Error    bool     `json:"e,omitempty"`
	Messages []string `json:"m"`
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
	return &http.Cookie{
		Name: flashCookieName, Value: value, Path: "/jeu/", MaxAge: maxAge,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil,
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

var vitalNames = []struct {
	v    content.Vital
	name string
}{
	{content.Faim, "Faim"}, {content.Soif, "Soif"}, {content.Hygiene, "Hygiène"}, {content.Sante, "Santé"},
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

var levelColors = map[string]string{"vert": "#5c8204", "jaune": "#d9b300", "orange": "#e98a15", "rouge": "#cd4f41"}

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
	Name, Label, Level, Color string
	Value, Width              int
}

func barView(n int) (int, int) {
	n = min(max(n, 0), 100)
	return n, n * barWidth / 100
}

// ---- page data ----

type dirCell struct {
	Center      bool
	Dir, Arrow  string
	Title       string
	Coord, Name string
}

type mapCell struct {
	Color, Title string
	Here, Camp   bool
}

type actionView struct {
	ID, Name, Image string
	Energy          int
}

type foodView struct {
	ID, Name, Image string
	Qty             int
}

type objectiveView struct {
	Text       string
	Have, Need int
	Done       bool
}

type jeuData struct {
	Heure, Mn, Sec int
	CSRF           string
	Flash          *flash

	Island, Coord string
	Terrain       content.Terrain
	InComa        bool
	ComaUntil     string
	Vitals        []vitalView
	Energy        vitalView
	MoveID        string
	Moves         [3][3]dirCell
	Map           [9][9]mapCell
	Actions       []actionView
	Food          []foodView
	Level         int
	Objectives    []objectiveView
}

var dirGrid = [3][3]struct{ dir, arrow string }{
	{{"no", "↖"}, {"n", "↑"}, {"ne", "↗"}},
	{{"o", "←"}, {"", ""}, {"e", "→"}},
	{{"so", "↙"}, {"s", "↓"}, {"se", "↘"}},
}

func (s *server) jeuData(r *http.Request, st *game.State) jeuData {
	now := s.now()
	paris := now.In(s.cfg.Location)
	c := s.content
	d := jeuData{
		Heure: paris.Hour(), Mn: paris.Minute(), Sec: paris.Second(),
		CSRF:   csrfToken(r),
		Island: c.Islands[st.Pos.Island].Name,
		Coord:  content.CellLabel(st.Pos.Row, st.Pos.Col),
		InComa: st.InComa,
		Level:  st.Level,
	}
	if st.InComa {
		d.ComaUntil = st.ComaUntil.In(s.cfg.Location).Format("02/01 à 15h04")
	}
	d.Terrain, _ = game.TerrainAt(c, st.Pos)

	for _, vn := range vitalNames {
		label, level := vitalLevel(vn.v, st.Vitals[vn.v])
		val, w := barView(st.Vitals[vn.v])
		d.Vitals = append(d.Vitals, vitalView{Name: vn.name, Label: label, Level: level, Color: levelColors[level], Value: val, Width: w})
	}
	val, w := barView(st.Vitals[content.Energie])
	d.Energy = vitalView{Name: "Énergie", Value: val, Width: w, Color: "#3a7fc4"}

	for _, a := range game.Available(st, c, now) {
		if a.Kind == "move" {
			d.MoveID = a.ID
			continue
		}
		d.Actions = append(d.Actions, actionView{ID: a.ID, Name: a.Name, Image: a.Image, Energy: a.Energy})
	}

	for i, row := range dirGrid {
		for j, g := range row {
			if g.dir == "" {
				d.Moves[i][j] = dirCell{Center: true, Coord: d.Coord, Name: d.Terrain.Name}
				continue
			}
			title := "Hors de l'île"
			dest := game.Pos{Island: st.Pos.Island, Row: st.Pos.Row + i - 1, Col: st.Pos.Col + j - 1}
			if t, ok := game.TerrainAt(c, dest); ok {
				title = content.CellLabel(dest.Row, dest.Col) + " : " + t.Name
			}
			d.Moves[i][j] = dirCell{Dir: g.dir, Arrow: g.arrow, Title: title}
		}
	}

	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			p := game.Pos{Island: st.Pos.Island, Row: row, Col: col}
			t, _ := game.TerrainAt(c, p)
			d.Map[row][col] = mapCell{
				Color: t.Color, Title: content.CellLabel(row, col) + " : " + t.Name,
				Here: p == st.Pos, Camp: st.Camp != nil && *st.Camp == p,
			}
		}
	}

	for id, q := range st.Inventory {
		if rs, ok := c.Resources[id]; ok && rs.Consumable && q > 0 {
			d.Food = append(d.Food, foodView{ID: id, Name: rs.Name, Image: rs.Image, Qty: q})
		}
	}
	sort.Slice(d.Food, func(i, j int) bool { return d.Food[i].Name < d.Food[j].Name })

	for _, p := range game.Progress(st, c) {
		d.Objectives = append(d.Objectives, objectiveView{
			Text: s.objectiveText(p.Objective), Have: p.Have, Need: max(p.Objective.Count, 1), Done: p.Done,
		})
	}
	return d
}

func (s *server) objectiveText(o content.Objective) string {
	name := o.Target
	if rs, ok := s.content.Resources[o.Target]; ok {
		name = rs.Name
	} else if it, ok := s.content.Items[o.Target]; ok {
		name = it.Name
	}
	switch o.Kind {
	case "own_camp":
		return "Installer son campement"
	case "equipped":
		return "Équiper : " + name
	case "own_resource", "own_item":
		return "Posséder : " + name
	}
	return name
}

// ---- handlers ----

// startPos is the first camp-allowed plage cell of the start island, in reading order (guess).
func startPos(c *content.Content) (game.Pos, error) {
	ids := make([]string, 0, len(c.Islands))
	for id, is := range c.Islands {
		if is.Start {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		for row := 0; row < 9; row++ {
			for col := 0; col < 9; col++ {
				p := game.Pos{Island: id, Row: row, Col: col}
				if t, ok := game.TerrainAt(c, p); ok && t.ID == "plage" && t.CampAllowed {
					return p, nil
				}
			}
		}
	}
	return game.Pos{}, errors.New("no camp-allowed plage cell on a start island")
}

func (s *server) jouer(w http.ResponseWriter, r *http.Request) {
	uid, _ := currentUser(r)
	var st game.State
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Advance(p, s.content, s.cfg, s.now())
		st = *p
		return nil
	})
	if errors.Is(err, store.ErrNoPlayer) {
		s.nouveau(w, r, uid)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	d := s.jeuData(r, &st)
	d.Flash = takeFlash(w, r)
	s.render(w, "jouer", d)
}

func (s *server) nouveau(w http.ResponseWriter, r *http.Request, uid int64) {
	start, err := startPos(s.content)
	if err != nil {
		s.serverError(w, err)
		return
	}
	st := game.NewState(s.content, start, s.now())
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

// parseInput reads action, dir and eat[<id>] from the body; any other field is refused.
func parseInput(form url.Values) (game.Input, string) {
	var in game.Input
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
	}
	return in, ""
}

func (s *server) action(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxActionBody)
	if !checkCSRF(r) {
		http.Error(w, "Requête refusée.", http.StatusForbidden)
		return
	}
	done := func(f flash) {
		setFlash(w, r, f)
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusSeeOther)
	}
	in, bad := parseInput(r.PostForm)
	if bad != "" {
		done(flash{Error: true, Messages: []string{bad}})
		return
	}
	uid, _ := currentUser(r)
	var res game.Result
	err := s.st.WithPlayer(uid, func(st *game.State) error {
		var err error
		res, err = game.Do(st, s.content, s.cfg, s.rng, in, s.now())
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
		if len(res.Messages) == 0 {
			res.Messages = []string{"C'est fait."}
		}
		done(flash{Messages: res.Messages})
	}
}

func refusalText(err error) string {
	return strings.TrimPrefix(err.Error(), fmt.Sprintf("%s: ", game.ErrRefused))
}
