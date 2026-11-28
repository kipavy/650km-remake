package web

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/game"
)

// shopEnv is the mini data set with a small shop: one line on sale, one retired.
func shopEnv(t *testing.T) *testEnv {
	t.Helper()
	return newEnvWith(t, "../../assets", "../content/testdata/mini", nil, func(c *content.Content) {
		c.Shop = []content.ShopEntry{
			{ID: "lot_de_remedes", Name: "Lot de 2 remèdes", Section: "Graines de guarana", Price: 100, Items: map[string]int{"remede": 2}, Source: "guess"},
			{ID: "ancien_lot", Name: "Lot disparu", Section: "Artefacts", Price: 10, Items: map[string]int{"remede": 1}, Retired: true, Source: "guess"},
		}
	})
}

func TestBoutiquePage(t *testing.T) {
	e := shopEnv(t)
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.ShopPoints = 250 })
	body := e.get(t, c, "/jeu/boutique.html")
	for _, want := range []string{
		`id="npi-bq"`, "<h2>Boutique</h2>", "Vous avez 250 points boutique", "Graines de guarana",
		"/media/7/data/boutique/guarana.jpg", "Lot de 2 remèdes", "100 points", `name="entree" value="lot_de_remedes"`,
		`name="n"`, "Acheter", `action="/jeu/boutique.html"`, "Prochaine allocation", "22/11/2026 à 00:00",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("boutique lacks %q", want)
		}
	}
	for _, bad := range []string{"Lot disparu", "€", "Stripe", "Patreon", "paiement", "Soutenir"} {
		if strings.Contains(body, bad) {
			t.Errorf("boutique shows %q", bad)
		}
	}
	if !strings.Contains(e.get(t, c, "/jeu/jouer.html"), `href="/jeu/boutique.html"`) {
		t.Error("menu lacks the Boutique link")
	}
}

func TestBoutiqueAllowanceAtCap(t *testing.T) {
	e := shopEnv(t)
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.ShopPoints = 900 })
	body := e.get(t, c, "/jeu/boutique.html")
	if strings.Contains(body, "Prochaine allocation") || !strings.Contains(body, "plafond") {
		t.Error("allowance shown above the cap")
	}
}

func TestBoutiqueBuy(t *testing.T) {
	e := shopEnv(t)
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.ShopPoints = 250 })
	f := e.postTo(t, c, "/jeu/boutique.html", "/jeu/boutique.html", url.Values{"entree": {"lot_de_remedes"}, "n": {"2"}})
	if fl, ok := decodeFlash(f.Value); !ok || fl.Error {
		t.Fatalf("flash %+v", fl)
	}
	s := e.state(t)
	if s.ShopPoints != 50 || s.Inventory["remede"] != 4 {
		t.Fatalf("points %d, inventory %v", s.ShopPoints, s.Inventory)
	}
	body := e.get(t, c, "/jeu/boutique.html", f)
	if !strings.Contains(body, "Vous achetez 2 x Lot de 2 remèdes pour 200 points.") || !strings.Contains(body, "Vous avez 50 points boutique") {
		t.Error("purchase message or new balance not shown")
	}
	if !strings.Contains(e.get(t, c, "/jeu/artefacts.html?id=1"), "4 en stock") {
		t.Error("inventory not updated")
	}
}

func TestBoutiqueForgedRefused(t *testing.T) {
	e := shopEnv(t)
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.ShopPoints = 250 })
	for _, form := range []url.Values{
		{"entree": {"lot_de_remedes"}, "n": {"1"}, "prix": {"0"}},
		{"entree": {"lot_de_remedes"}, "n": {"-1"}},
		{"entree": {"lot_de_remedes"}, "n": {"0"}},
		{"entree": {"lot_de_remedes"}, "n": {"abc"}},
		{"entree": {"lot_de_remedes"}, "n": {"99999999999999999999"}},
		{"entree": {"lot_de_remedes"}, "n": {"3"}},
		{"entree": {"lot_de_remedes"}},
		{"entree": {"ancien_lot"}, "n": {"1"}},
		{"entree": {"inconnu"}, "n": {"1"}},
	} {
		f := e.postTo(t, c, "/jeu/boutique.html", "/jeu/boutique.html", form)
		if fl, ok := decodeFlash(f.Value); !ok || !fl.Error {
			t.Errorf("%v: not refused: %+v", form, fl)
		}
	}
	if s := e.state(t); s.ShopPoints != 250 || s.Inventory["remede"] != 0 {
		t.Errorf("state changed: points %d, inventory %v", s.ShopPoints, s.Inventory)
	}
	expectExpired(t, e.do(t, "POST", "/jeu/boutique.html", url.Values{"entree": {"lot_de_remedes"}, "n": {"1"}}, c), "/jeu/boutique.html")
	expectExpired(t, e.do(t, "POST", "/jeu/boutique.html", url.Values{"_csrf": {"stale"}, "entree": {"lot_de_remedes"}, "n": {"1"}}, c), "/jeu/boutique.html")
	if rec := e.do(t, "POST", "/jeu/boutique.html", url.Values{"entree": {"lot_de_remedes"}, "n": {"1"}}); rec.Code != http.StatusFound {
		t.Errorf("anonymous POST: status %d", rec.Code)
	}
	if s := e.state(t); s.ShopPoints != 250 {
		t.Errorf("points %d after a POST without CSRF", s.ShopPoints)
	}
}

var adminCSRF = regexp.MustCompile(`name="_csrf" value="([^"]+)"`)

func TestAdminGrantsShopPoints(t *testing.T) {
	e := shopEnv(t)
	e.player(t)
	e.setState(t, func(s *game.State) { s.ShopPoints = 10 })
	a := e.admin(t)
	e.get(t, a, "/jeu/jouer.html") // the admin gets a state too
	uid, _ := e.st.Authenticate("Robinson", "vendredi")
	body := e.get(t, a, "/admin/")
	for _, want := range []string{"Donner des points boutique", `action="/admin/points"`, `<option value="tous">Tous les joueurs</option>`,
		`>Robinson</option>`, `name="points"`, "Points boutique"} {
		if !strings.Contains(body, want) {
			t.Errorf("admin page lacks %q", want)
		}
	}
	csrf := adminCSRF.FindStringSubmatch(body)[1]
	post := func(who, points string) string {
		t.Helper()
		rec := e.do(t, "POST", "/admin/points", url.Values{"_csrf": {csrf}, "joueur": {who}, "points": {points}}, a)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/" {
			t.Fatalf("POST: status %d, Location %q", rec.Code, rec.Header().Get("Location"))
		}
		fl, ok := decodeFlash(flashCookie(rec).Value)
		if !ok {
			t.Fatal("no flash")
		}
		if fl.Error {
			return "!" + fl.Messages[0]
		}
		return fl.Messages[0]
	}
	if got := post(strconv.FormatInt(uid, 10), "500"); got != "500 points donnés à Robinson." {
		t.Errorf("flash %q", got)
	}
	if s := e.state(t); s.ShopPoints != 510 {
		t.Fatalf("points %d", s.ShopPoints)
	}
	if got := post("tous", "40"); got != "40 points donnés à 2 joueurs." {
		t.Errorf("flash %q", got)
	}
	if s := e.state(t); s.ShopPoints != 550 {
		t.Fatalf("points %d", s.ShopPoints)
	}
	if !strings.Contains(e.get(t, a, "/admin/"), "<td>550</td>") {
		t.Error("balance not listed")
	}
	for _, bad := range [][2]string{{"tous", "0"}, {"tous", "-5"}, {"tous", "10001"}, {"tous", "abc"}, {"999", "10"}, {"x", "10"}} {
		if got := post(bad[0], bad[1]); !strings.HasPrefix(got, "!") {
			t.Errorf("%v accepted: %q", bad, got)
		}
	}
	rec := e.do(t, "POST", "/admin/points", url.Values{"_csrf": {csrf}, "joueur": {"tous"}, "points": {"5"}, "extra": {"1"}}, a)
	if fl, _ := decodeFlash(flashCookie(rec).Value); !fl.Error {
		t.Error("extra field accepted")
	}
	expectExpired(t, e.do(t, "POST", "/admin/points", url.Values{"_csrf": {"stale"}, "joueur": {"tous"}, "points": {"5"}}, a), "/admin/")
	if s := e.state(t); s.ShopPoints != 550 {
		t.Errorf("points %d after refused gifts", s.ShopPoints)
	}
}

func TestAdminGrantForbiddenForPlayers(t *testing.T) {
	e := shopEnv(t)
	c := e.player(t)
	if rec := e.do(t, "GET", "/admin/", nil, c); rec.Code != http.StatusForbidden {
		t.Errorf("GET: status %d", rec.Code)
	}
	form := url.Values{"_csrf": {e.csrf(t, c)}, "joueur": {"tous"}, "points": {"100"}}
	if rec := e.do(t, "POST", "/admin/points", form, c); rec.Code != http.StatusForbidden {
		t.Errorf("POST: status %d", rec.Code)
	}
	if s := e.state(t); s.ShopPoints != 0 {
		t.Errorf("player granted himself %d points", s.ShopPoints)
	}
}

func TestAdminBalancesAsOfNow(t *testing.T) {
	e := shopEnv(t)
	e.player(t)
	e.setState(t, func(s *game.State) { s.ShopPoints, s.ShopDay = 100, "2026-11-19" })
	a := e.admin(t)
	if !strings.Contains(e.get(t, a, "/admin/"), "<td>200</td>") {
		t.Error("admin list does not include the allowance due")
	}
	if s := e.state(t); s.ShopPoints != 100 {
		t.Errorf("listing changed the stored balance: %d", s.ShopPoints)
	}
	uid, _ := e.st.Authenticate("Robinson", "vendredi")
	csrf := adminCSRF.FindStringSubmatch(e.get(t, a, "/admin/"))[1]
	e.do(t, "POST", "/admin/points", url.Values{"_csrf": {csrf}, "joueur": {strconv.FormatInt(uid, 10)}, "points": {"10"}}, a)
	if s := e.state(t); s.ShopPoints != 210 {
		t.Errorf("grant did not apply the allowance first: %d", s.ShopPoints)
	}
}

func TestAllowanceTextZoneAndNoCap(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip(err)
	}
	s := &server{cfg: config.Default(), now: func() time.Time { return fixedNow }}
	if got := s.allowanceText(0); !strings.Contains(got, "heure de Paris") {
		t.Errorf("paris: %q", got)
	}
	s.cfg.Location = berlin
	if got := s.allowanceText(0); strings.Contains(got, "Paris") || !strings.Contains(got, "Europe/Berlin") {
		t.Errorf("berlin: %q", got)
	}
	s.cfg.Shop.Cap = 0
	if got := s.allowanceText(0); got != "" {
		t.Errorf("cap 0: %q", got)
	}
}
