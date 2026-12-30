package web

import (
	"net/http"
	"strconv"

	"km650/internal/content"
	"km650/internal/game"
)

// GET /jeu/accueil.html, the news of the game, and GET /jeu/news-lue.jsp?id= (« J'ai lu, retour au jeu »), after the retro
// capture of 2026-12-30 (joueur/raw/maj-2026-12-30-_jeu_accueil_html.html). The news are those of the remake
// (data/news.yaml); the Discord buttons are left out.

func init() { routeGroups = append(routeGroups, routesNews) }

func routesNews(s *server) {
	// Open during a coma too: reading is no game action (guess: unseen on the retro).
	s.handle("GET /jeu/accueil.html", s.requireUser(http.HandlerFunc(s.news)))
	s.handle("GET /jeu/news-lue.jsp", s.requireUser(sameOriginOnly(http.HandlerFunc(s.newsRead))))
}

type newsData struct {
	pageBase
	Last *content.News
	Old  []content.News
}

// lastNews is the id of the latest news, 0 without any.
func (s *server) lastNews() int {
	if len(s.content.News) == 0 {
		return 0
	}
	return s.content.News[0].ID
}

func (s *server) news(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := newsData{pageBase: s.base(w, r, &st)}
	if n := s.content.News; len(n) > 0 {
		d.Last, d.Old = &n[0], n[1:]
	}
	s.render(w, "accueil_jeu", d)
}

func (s *server) newsRead(w http.ResponseWriter, r *http.Request) {
	uid, _ := currentUser(r)
	if id, err := strconv.Atoi(r.URL.Query().Get("id")); err == nil && id > 0 && id <= s.lastNews() {
		if err := s.st.WithPlayer(uid, func(st *game.State) error { st.NewsSeen = max(st.NewsSeen, id); return nil }); err != nil {
			s.serverError(w, err)
			return
		}
	}
	http.Redirect(w, r, "/jeu/jouer.html", http.StatusFound)
}
