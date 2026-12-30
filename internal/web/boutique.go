package web

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"km650/internal/game"
)

// Layout of the 2026 rétro shop (capture pages/jeu/boutique.html, #npi-bq): a header, then one card per
// product group with the group image, its title, its effect and one button per product. Real-money texts
// (Stripe, consent box, euro prices, sale terms) are dropped; prices are in fictitious points.

// shopSection holds what the capture gives for a section; other sections have neither image nor text.
var shopSection = map[string]struct{ Image, Effect string }{
	"Graines de guarana": {"guarana.jpg", "Chaque graine redonne 50 % d'énergie à ton survivant (quand son énergie est à 50 % ou moins), chaque sachet de thé 30 %."},
	"Pets de lapin":      {"lapin.jpg", "Le pet de lapin sort ton survivant du coma immédiatement."},
}

type shopContent struct {
	Name, Image string
	Qty         int
}

type shopLine struct {
	ID, Name string
	Price    int
	Contents []shopContent
	Max      int // affordable quantity
}

type shopCard struct {
	Title, Image, Effect string
	Wide                 bool // guess: sections with many lines span the two columns
	Lines                []shopLine
}

type boutiqueData struct {
	pageBase
	Points    int
	Cards     []shopCard
	Allowance string
}

func (s *server) boutique(w http.ResponseWriter, r *http.Request) {
	st, ok := s.loadState(w, r, nil)
	if !ok {
		return
	}
	d := boutiqueData{pageBase: s.base(w, r, &st), Points: st.ShopPoints, Allowance: s.allowanceText(st.ShopPoints)}
	index := map[string]int{}
	for _, e := range s.content.Shop {
		if e.Retired || e.Price < 1 || !game.InSeason(e, s.cfg, s.now()) {
			continue
		}
		i, seen := index[e.Section]
		if !seen {
			i = len(d.Cards)
			index[e.Section] = i
			sec := shopSection[e.Section]
			card := shopCard{Title: e.Section, Effect: sec.Effect}
			if sec.Image != "" {
				card.Image = "/media/7/data/boutique/" + sec.Image
			}
			d.Cards = append(d.Cards, card)
		}
		line := shopLine{ID: e.ID, Name: e.Name, Price: e.Price, Max: min(st.ShopPoints/e.Price, game.MaxCraft)}
		ids := make([]string, 0, len(e.Items))
		for id := range e.Items {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			line.Contents = append(line.Contents, shopContent{Name: s.name(id), Image: s.image(id), Qty: e.Items[id]})
		}
		d.Cards[i].Lines = append(d.Cards[i].Lines, line)
	}
	for i := range d.Cards {
		d.Cards[i].Wide = len(d.Cards[i].Lines) > 3
	}
	s.render(w, "boutique", d)
}

// allowanceText describes the next daily allowance, paid at the next midnight in Paris.
func (s *server) allowanceText(points int) string {
	daily, limit := s.cfg.Shop.Daily, s.cfg.Shop.Cap
	if daily <= 0 || limit <= 0 {
		return ""
	}
	if points >= limit {
		return fmt.Sprintf("L'allocation quotidienne (%d points) s'arrête au plafond de %d points : dépensez-en pour la retrouver.", daily, limit)
	}
	now := s.now().In(s.cfg.Location)
	next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, s.cfg.Location)
	return fmt.Sprintf("Prochaine allocation : %d points le %s (%s), dans la limite de %d points.",
		min(daily, limit-points), strings.Replace(next.Format("02/01/2006 15:04"), " ", " à ", 1), zoneLabel(s.cfg.Location), limit)
}

func (s *server) buyPost() http.HandlerFunc {
	return s.postHandler("/jeu/boutique.html", func(form url.Values) (mutation, string) {
		f, bad := formFields(form, "entree", "n")
		if bad != "" {
			return nil, bad
		}
		n, err := strconv.Atoi(f["n"])
		if err != nil {
			return nil, "Quantité invalide."
		}
		return func(st *game.State) (game.Result, error) {
			return game.Buy(st, s.content, s.cfg, f["entree"], n, s.now())
		}, ""
	})
}

// zoneLabel names the configured time zone for players.
func zoneLabel(loc *time.Location) string {
	if loc.String() == "Europe/Paris" {
		return "heure de Paris"
	}
	return "fuseau " + loc.String()
}
