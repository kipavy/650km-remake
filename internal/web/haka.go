package web

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"km650/internal/game"
	"km650/internal/store"
)

// The shop of Haka's pirogue, GET and POST /jeu/haka.html: « Compose ta commande et échange le tout en une fois » (news of
// the retro of 2026-12-31; its articles and prices are those of haka.jsp). Our page: an order form, whose script only adds
// up the total.

const hakaPage = "/jeu/haka.html"

func init() {
	routeGroups = append(routeGroups, func(s *server) {
		s.handle("GET /jeu/haka.html", s.jeuPage(http.HandlerFunc(s.haka)))
		s.handle("POST /jeu/haka.html", s.requireUser(http.HandlerFunc(s.hakaPost)))
	})
}

type hakaArticle struct {
	ID, Name, Image, Desc string
	Qty, Price, Max       int
	Bait                  bool
}

type hakaShelf struct {
	Title, Hint, Note string
	Rare              bool
	Articles          []hakaArticle
}

type hakaData struct {
	pageBase
	Here    bool
	Points  int
	Shelves []hakaShelf
}

func (s *server) haka(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	shop := game.HakaShop(&st, s.content, s.cfg, s.now())
	d := hakaData{pageBase: s.base(w, r, &st), Here: shop.Here && st.Ruin == nil, Points: st.AP}
	days := int(math.Ceil(shop.Left.Hours() / 24))
	left := fmt.Sprintf("encore %d jours", days)
	if days <= 1 {
		left = "dernier jour"
	}
	for _, sh := range []struct {
		hakaShelf
		list []game.HakaArticle
	}{
		{hakaShelf{Title: "Pour vos quêtes et la saison", Hint: "ce que Haka garde de côté pour vous"}, shop.Quest},
		{hakaShelf{Title: "Trésors de la semaine", Hint: "une pièce de chaque par survivant", Note: left, Rare: true}, shop.Rare},
		{hakaShelf{Title: "Toujours à bord", Hint: "le fonds de cale de Haka"}, shop.Permanent},
	} {
		for _, a := range sh.list {
			v := hakaArticle{ID: a.Offer.ID, Name: s.name(a.Offer.Item), Image: s.image(a.Offer.Item), Qty: a.Offer.Qty, Price: a.Price, Max: a.Max, Bait: a.Offer.Bait > 0}
			if it, ok := s.content.Items[a.Offer.Item]; ok {
				v.Desc = strings.Join(s.itemDesc(&st, it, ""), " ")
			}
			sh.Articles = append(sh.Articles, v)
		}
		if len(sh.Articles) > 0 {
			d.Shelves = append(d.Shelves, sh.hakaShelf)
		}
	}
	s.render(w, "haka", d)
}

// hakaPost trades the order: one field per article (its offer id), empty or 0 for none.
func (s *server) hakaPost(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, hakaPage) {
		return
	}
	basket := map[string]int{}
	for k, vs := range r.PostForm {
		if k == "_csrf" {
			continue
		}
		v := strings.TrimSpace(vs[0])
		if v == "" || v == "0" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > game.HakaMaxPerLine || len(vs) != 1 || !strings.HasPrefix(k, "haka_") {
			back(w, r, hakaPage, true, "Quantité invalide.")
			return
		}
		basket[k] = n
	}
	uid, _ := currentUser(r)
	var res game.Result
	err := s.st.WithPlayer(uid, func(p *game.State) error {
		game.Repair(p, s.content)
		var err error
		res, err = game.HakaOrder(p, s.content, s.cfg, basket, s.now())
		return err
	})
	switch {
	case errors.Is(err, game.ErrRefused):
		back(w, r, hakaPage, true, refusalText(err))
	case errors.Is(err, store.ErrNoPlayer):
		http.Redirect(w, r, "/jeu/jouer.html", http.StatusSeeOther)
	case err != nil:
		s.serverError(w, err)
	default:
		var got []string
		for id, n := range res.Found {
			got = append(got, fmt.Sprintf("%d x %s", n, strings.ToLower(s.name(id))))
		}
		sort.Strings(got)
		back(w, r, hakaPage, false, "Haka est content ! Vous recevez : "+strings.Join(got, ", ")+".")
	}
}
