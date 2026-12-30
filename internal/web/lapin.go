package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"km650/internal/game"
	"km650/internal/store"
)

// Le tir aux lapins and the rankings of the contests: extras.html, classement_semaine_lapin.html and historique_lapin.html follow the retro
// captures of 2026-11-28; jouer_tir_lapin.html was not captured (a Flash game): ours is drawn by /javascript/lapins.js.

func init() { routeGroups = append(routeGroups, routesLapin) }

func routesLapin(s *server) {
	page := func(h http.HandlerFunc) http.Handler { return s.requireUser(s.pauseGuard(h)) } // like extras.html, open in a coma
	s.handle("GET /jeu/jouer_tir_lapin.html", page(s.lapinGame))
	s.handle("POST /jeu/tir_lapin_debut.html", s.requireUser(sameOriginOnly(http.HandlerFunc(s.lapinStart))))
	s.handle("POST /jeu/tir_lapin_fin.html", s.requireUser(sameOriginOnly(http.HandlerFunc(s.lapinFinish))))
	s.handle("GET /jeu/classement_semaine_lapin.html", page(s.lapinWeek))
	s.handle("GET /jeu/historique_lapin.html", page(s.lapinHistory))
}

// lapinLots are the texts of the lots, as in the retro page.
var lapinLots = []string{
	"200 points d'aventure + 20 sachets de thé + 1 kit de couture (+30) + 1 baril de vin + 3 pierres d'affûtage",
	"150 pts d'aventure + 15 sachets de thé + 1 kit de couture (+30) + 2 pierres d'affûtage",
	"100 pts d'aventure + 10 sachets de thé + 1 kit de couture (+30) + 2 pierres d'affûtage",
	"50 pts d'aventure + 5 sachets de thé + 1 kit de couture (+30) + 2 pierres d'affûtage",
	"25 pts d'aventure + 5 sachets de thé + 1 kit de couture (+30) + 1 pierre d'affûtage",
	"20 pts d'aventure + 3 sachets de thé + 1 kit de couture (+30)",
	"20 pts d'aventure + 3 sachets de thé + 1 pierre d'affûtage",
	"15 pts d'aventure + 2 sachets de thé + 100 flèches doum-doum",
	"15 pts d'aventure + 2 sachets de thé + 100 flèches",
	"10 pts d'aventure + 1 sachet de thé",
}

// lapinRow is a line of the tables; Class is that of the retro for the first three.
type lapinRow struct {
	Rank       int
	Name, Lot  string
	Score      int
	Class, Ord string
}

type lapinView struct {
	Left, Best, Rank int
	Top              []store.Ranked
}

type lapinData struct {
	pageBase
	Lapin        lapinView
	Heroes       []store.Ranked
	Left, Right  []lapinRow // two columns of ten
	Lots         []lapinRow
	End          string // Sunday
	From, To     string // week shown by the history
	Prev, Next   string // ?date=
	History      bool
	Width, Heigh int
}

const retroDay = "02-01-2006"

func lapinRows(ranked []store.Ranked) []lapinRow {
	out := make([]lapinRow, 0, len(ranked))
	for _, r := range ranked {
		out = append(out, lapinRow{Rank: r.Rank, Name: r.Login, Score: r.Score})
	}
	for i := range out {
		lapinDress(&out[i])
	}
	return out
}

func lapinDress(r *lapinRow) {
	r.Ord = "e"
	switch r.Rank {
	case 1:
		r.Class, r.Ord = "premier", "er"
	case 2, 3:
		r.Class = "strong"
	}
	if r.Rank <= len(lapinLots) {
		r.Lot = lapinLots[r.Rank-1]
	}
}

func (s *server) lapinView(uid int64, st *game.State) (lapinView, error) {
	now := s.now()
	v := lapinView{Left: game.RabbitLeft(st, s.cfg, now)}
	week := game.RabbitWeek(s.cfg, now)
	if st.Rabbit != nil && st.Rabbit.Week == week {
		v.Best = st.Rabbit.Best
	}
	var err error
	if v.Best > 0 {
		if v.Rank, err = s.st.Rank(uid, game.ContestRabbit, week); err != nil {
			return v, err
		}
	}
	v.Top, err = s.st.Ranking(game.ContestRabbit, week, 3)
	return v, err
}

// lapinPage loads what the three pages share.
func (s *server) lapinPage(w http.ResponseWriter, r *http.Request) (lapinData, bool) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return lapinData{}, false
	}
	uid, _ := currentUser(r)
	d := lapinData{pageBase: s.base(w, r, &st), Width: game.RabbitWidth, Heigh: game.RabbitHeight}
	var err error
	if d.Lapin, err = s.lapinView(uid, &st); err == nil {
		d.Heroes, err = s.st.BestEver(game.ContestRabbit, 3)
	}
	if err != nil {
		s.serverError(w, err)
		return d, false
	}
	return d, true
}

func (s *server) lapinGame(w http.ResponseWriter, r *http.Request) {
	d, ok := s.lapinPage(w, r)
	if !ok {
		return
	}
	if d.Lapin.Left == 0 {
		redirectFlash(w, r, "/jeu/extras.html", flash{Error: true, Messages: []string{"Vous avez déjà joué aujourd'hui. Revenez demain !"}})
		return
	}
	s.render(w, "jouer_tir_lapin", d)
}

func (s *server) lapinWeek(w http.ResponseWriter, r *http.Request) {
	d, ok := s.lapinPage(w, r)
	if !ok {
		return
	}
	week := game.RabbitWeek(s.cfg, s.now())
	ranked, err := s.st.Ranking(game.ContestRabbit, week, 20)
	if err != nil {
		s.serverError(w, err)
		return
	}
	rows := lapinRows(ranked)
	d.Left = rows[:min(10, len(rows))]
	d.Right = rows[len(d.Left):]
	for i := range lapinLots {
		row := lapinRow{Rank: i + 1}
		lapinDress(&row)
		d.Lots = append(d.Lots, row)
	}
	monday, _ := time.Parse(time.DateOnly, week)
	d.End = monday.AddDate(0, 0, 6).Format(retroDay)
	s.render(w, "classement_lapin", d)
}

// lapinHistory shows a finished week, the last one without ?date= (a Monday, DD-MM-YYYY).
func (s *server) lapinHistory(w http.ResponseWriter, r *http.Request) {
	d, ok := s.lapinPage(w, r)
	if !ok {
		return
	}
	current, _ := time.Parse(time.DateOnly, game.RabbitWeek(s.cfg, s.now()))
	monday := current.AddDate(0, 0, -7)
	if at, err := time.Parse(retroDay, r.URL.Query().Get("date")); err == nil && at.Weekday() == time.Monday && at.Before(current) && at.Year() >= 2020 {
		monday = at
	}
	ranked, err := s.st.Ranking(game.ContestRabbit, monday.Format(time.DateOnly), len(lapinLots))
	if err != nil {
		s.serverError(w, err)
		return
	}
	d.History, d.Left = true, lapinRows(ranked)
	d.From, d.To = monday.Format("02-01"), monday.AddDate(0, 0, 6).Format(retroDay)
	d.Prev = monday.AddDate(0, 0, -7).Format(retroDay)
	if next := monday.AddDate(0, 0, 7); next.Before(current) {
		d.Next = next.Format(retroDay)
	}
	s.render(w, "classement_lapin", d)
}

func (s *server) lapinJSON(w http.ResponseWriter, err error, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	switch {
	case errors.Is(err, game.ErrRefused):
		w.WriteHeader(http.StatusConflict)
		v = map[string]string{"erreur": refusalText(err)}
	case errors.Is(err, store.ErrNoPlayer):
		w.WriteHeader(http.StatusConflict)
		v = map[string]string{"erreur": "Entrez d'abord dans le jeu."}
	case err != nil:
		s.serverError(w, err)
		return
	}
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) lapinStart(w http.ResponseWriter, r *http.Request) {
	uid, _ := currentUser(r)
	var targets []game.RabbitTarget
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Advance(p, s.content, s.cfg, s.now())
		var err error
		targets, err = game.StartRabbit(p, s.cfg, s.rng, s.now())
		return err
	})
	name := ""
	if err == nil {
		name, err = s.st.SomeLogin(uid)
	}
	if name == "" {
		name = "Robinson" // alone on the server
	}
	s.lapinJSON(w, err, map[string]any{"cibles": targets, "rangs": game.RabbitLanes, "nom": name, "silex": game.RabbitAmmo, "temps": game.RabbitTime})
}

func (s *server) lapinFinish(w http.ResponseWriter, r *http.Request) {
	uid, _ := currentUser(r)
	var shots []game.RabbitShot
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&shots); err != nil {
		http.Error(w, "Requête refusée.", http.StatusBadRequest)
		return
	}
	score := 0
	var st game.State
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Advance(p, s.content, s.cfg, s.now())
		var err error
		score, err = game.FinishRabbit(p, s.cfg, shots, s.now())
		st = *p
		return err
	})
	var v lapinView
	if err == nil {
		if err = s.recordScores(uid, &st); err == nil {
			v, err = s.lapinView(uid, &st)
		}
	}
	s.lapinJSON(w, err, map[string]int{"score": score, "meilleur": v.Best, "place": v.Rank})
}

// scoreCache holds the last scores written, so that a page does not write the same one again.
type scoreCache struct {
	mu   sync.Mutex
	seen map[string]int
}

// recordScores copies the scores of the contests under way into the rankings.
func (s *server) recordScores(uid int64, st *game.State) error {
	for _, d := range game.ContestScores(st, s.cfg, s.now()) {
		key := fmt.Sprintf("%d/%s/%s", uid, d.Contest, d.Period)
		s.scores.mu.Lock()
		last, seen := s.scores.seen[key]
		s.scores.mu.Unlock()
		if seen && last == d.Score {
			continue
		}
		if err := s.st.RecordScore(uid, d, s.now()); err != nil {
			return err
		}
		s.scores.mu.Lock()
		if s.scores.seen == nil {
			s.scores.seen = map[string]int{}
		}
		s.scores.seen[key] = d.Score
		s.scores.mu.Unlock()
	}
	return nil
}

// contests records the scores of the player and pays the finished contests; st is the state after that.
func (s *server) contests(uid int64, st *game.State) error {
	if err := s.recordScores(uid, st); err != nil || len(st.Due) == 0 {
		return err
	}
	ranks := map[game.ContestScore]int{}
	for _, d := range st.Due {
		if err := s.st.RecordScore(uid, d, s.now()); err != nil {
			return err
		}
		n, err := s.st.Rank(uid, d.Contest, d.Period)
		if err != nil {
			return err
		}
		ranks[d] = n
	}
	return s.st.WithPlayer(uid, func(p *game.State) error {
		for d, n := range ranks {
			game.PayContest(p, s.content, d, n)
		}
		*st = *p
		return nil
	})
}

// contestBoard is the ranking of a yearly contest under way, on extras.html (guess: the retro page is not known).
type contestBoard struct {
	Name string
	Top  []store.Ranked
}

func (s *server) contestBoards() ([]contestBoard, error) {
	var out []contestBoard
	for _, d := range game.OpenContests(s.cfg, s.now()) {
		top, err := s.st.Ranking(d.Contest, d.Period, 10)
		if err != nil {
			return nil, err
		}
		out = append(out, contestBoard{game.ContestName(d.Contest), top})
	}
	return out, nil
}
