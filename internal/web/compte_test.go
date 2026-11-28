package web

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"km650/internal/content"
	"km650/internal/game"
)

func TestProfilShowsOwnLoginOnly(t *testing.T) {
	e := newEnv(t, "../../assets")
	c, uid := e.robinson(t)
	e.survivor(t, "Vendredi")
	body := e.get(t, c, "/jeu/profil.html")
	if !strings.Contains(body, "<b>Robinson</b> (ID: "+strconv.FormatInt(uid, 10)+")") {
		t.Error("no login and id of the player")
	}
	for _, bad := range []string{"Vendredi", "joueur.email", "Patreon", "E-mail"} {
		if strings.Contains(body, bad) {
			t.Errorf("profil.html contains %q", bad)
		}
	}
	for _, want := range []string{`name="ancienPassword"`, `name="password"`, `name="password2"`, `value="Valider"`, `name="_csrf"`,
		`href="/jeu/reparer_compte.html"`, `href="/jeu/vider_cache.html"`, `src="/media/7/images/profil_vertical.jpg"`} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s", want)
		}
	}
	if rec := e.do(t, "GET", "/media/7/images/profil_vertical.jpg", nil); rec.Code != 200 {
		t.Errorf("profil_vertical.jpg: %d", rec.Code)
	}
}

func TestChangePasswordWeb(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	other := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	post := func(old, p1, p2 string) string {
		return flashText(e.form(t, c, "/jeu/profil.html", url.Values{"ancienPassword": {old}, "password": {p1}, "password2": {p2}}))
	}
	if got := post("faux", "nouveau-mdp", "nouveau-mdp"); got != msgBadOld {
		t.Errorf("bad old: %q", got)
	}
	if got := post("vendredi", "nouveau-mdp", "autre-mdp"); got != msgMismatch {
		t.Errorf("mismatch: %q", got)
	}
	if _, err := e.st.Authenticate("Robinson", "vendredi"); err != nil {
		t.Fatal("password changed by a refusal")
	}
	if got := post("vendredi", "nouveau-mdp", "nouveau-mdp"); got != msgProfileOK {
		t.Fatalf("change: %q", got)
	}
	if _, err := e.st.Authenticate("Robinson", "nouveau-mdp"); err != nil {
		t.Error("new password refused")
	}
	if rec := e.do(t, "GET", "/jeu/profil.html", nil, c); rec.Code != 200 {
		t.Errorf("current session: %d", rec.Code)
	}
	if rec := e.do(t, "GET", "/jeu/profil.html", nil, other); rec.Code != http.StatusFound {
		t.Errorf("other session: %d", rec.Code)
	}
}

func TestReparerCompte(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Inventory["bois"] = -4 })
	if rec := e.ajaxGet(t, c, "/jeu/reparer_compte.html", map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site: %d", rec.Code)
	}
	if e.state(t).Inventory["bois"] != -4 {
		t.Fatal("repaired by a cross-site request")
	}
	body := textOf(e.ajaxGet(t, c, "/jeu/reparer_compte.html", sameOrigin).Body.String())
	if !strings.Contains(body, "Votre compte a été réparé") {
		t.Errorf("repaired: %s", body)
	}
	if _, ok := e.state(t).Inventory["bois"]; ok {
		t.Error("negative stock kept")
	}
	for _, p := range []string{"/jeu/reparer_compte.html", "/jeu/vider_cache.html"} {
		body := e.ajaxGet(t, c, p, sameOrigin).Body.String()
		if !strings.Contains(textOf(body), "Votre compte ne comportait pas d'erreur") || !strings.Contains(body, `href="/jeu/jouer.html">Retour au jeu`) {
			t.Errorf("%s: %s", p, textOf(body))
		}
	}
}

func TestOptionsToggle(t *testing.T) {
	e := newEnv(t, "../../assets")
	c, uid := e.robinson(t)
	if rec := e.ajaxGet(t, c, "/jeu/options.html?action=bulles", map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site: %d", rec.Code)
	}
	if o, _ := e.st.Options(uid); o.NoBulles {
		t.Fatal("changed by a cross-site request")
	}
	resp := e.sameSite(t, c, "/jeu/options.html?action=bulles")
	if resp.Header.Get("Location") != "/jeu/options.html" || flashText(resp) != "Les infobulles sont désactivées." {
		t.Fatalf("toggle: %q %q", resp.Header.Get("Location"), flashText(resp))
	}
	if body := e.get(t, c, "/jeu/options.html"); !strings.Contains(body, "(désactivé)") {
		t.Error("no state shown")
	}
	e.sameSite(t, c, "/jeu/options.html?action=bulles")
	if o, _ := e.st.Options(uid); o.NoBulles {
		t.Fatal("two toggles do not go back")
	}
	if got := flashText(e.sameSite(t, c, "/jeu/options.html?action=is_admin")); got != "Action inconnue." {
		t.Errorf("unknown action: %q", got)
	}
}

func noBanner(c *content.Content) {
	pl := c.Terrains["plage"]
	pl.Banner = ""
	c.Terrains["plage"] = pl
}

func TestNoFlashHidesBanner(t *testing.T) {
	e := newEnvWith(t, "../../assets", "../content/testdata/mini", nil, noBanner, WithRNG(minRNG{}))
	c, uid := e.robinson(t)
	if !strings.Contains(e.get(t, c, "/jeu/jouer.html"), `id="banniereobj"`) {
		t.Fatal("no flash header by default")
	}
	e.st.ToggleOption(uid, "flash")
	if strings.Contains(e.get(t, c, "/jeu/jouer.html"), `id="banniereobj"`) {
		t.Error("flash header shown")
	}
	if r := e.act(t, c, "ramasser_des_feuilles"); strings.Contains(r.Raw, `id="banniereobj"`) {
		t.Error("flash header in the AJAX answer")
	}
}

func TestNoBullesNeutralisesAffiche(t *testing.T) {
	e := newEnv(t, "../../assets")
	c, uid := e.robinson(t)
	const neutral = `function affiche(){return false;}`
	if strings.Contains(e.get(t, c, "/jeu/jouer.html"), neutral) {
		t.Fatal("tooltips off by default")
	}
	e.st.ToggleOption(uid, "bulles")
	body := e.get(t, c, "/jeu/jouer.html")
	i, j := strings.Index(body, "divers.js"), strings.Index(body, neutral)
	if j < 0 || j < i {
		t.Error("affiche() not neutralised after divers.js")
	}
}

func TestBlockInvitesOptionWeb(t *testing.T) {
	e := newEnv(t, "../../assets")
	ca, a := e.robinson(t)
	cb, b := e.survivor(t, "Vendredi")
	e.sameSite(t, cb, "/jeu/options.html?action=amitie")
	if got := flashText(e.form(t, ca, "/jeu/inviter_ami.html", url.Values{"ami": {strconv.FormatInt(b, 10)}})); got != msgNoInvite {
		t.Errorf("A invites B: %q", got)
	}
	if got := flashText(e.form(t, cb, "/jeu/inviter_ami.html", url.Values{"ami": {strconv.FormatInt(a, 10)}})); got != msgInviteSent {
		t.Errorf("B invites A: %q", got)
	}
}

func TestUnsubscribe(t *testing.T) {
	e := newEnv(t, "../../assets")
	_, a := e.robinson(t)
	cb, b := e.survivor(t, "Vendredi")
	e.friends(t, a, b)
	e.st.SendMessage(b, a, "Adieu", "x", e.clock)
	if got := flashText(e.form(t, cb, "/jeu/options.html", url.Values{"action": {"desinscription"}, "password": {"faux"}})); got != msgBadOld {
		t.Fatalf("bad password: %q", got)
	}
	resp := e.form(t, cb, "/jeu/options.html", url.Values{"action": {"desinscription"}, "password": {"motdepasse"}})
	if resp.Header.Get("Location") != "/public/accueil.html" {
		t.Fatalf("unsubscribe: %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if _, err := e.st.Authenticate("Vendredi", "motdepasse"); err == nil {
		t.Fatal("B still logs in")
	}
	in, _ := e.st.Inbox(a)
	if len(in) != 1 {
		t.Fatalf("A's inbox: %+v", in)
	}
	ca := sessionCookie(e.login(t, "Robinson", "vendredi", false))
	if body := e.get(t, ca, "/jeu/messagerie.html"); !strings.Contains(body, "Survivant disparu") {
		t.Error("no « Survivant disparu »")
	}
	// an admin cannot
	adm := e.admin(t)
	m := csrfRe.FindStringSubmatch(e.get(t, adm, "/admin/"))
	if m == nil {
		t.Fatal("no token on /admin/")
	}
	form := url.Values{"action": {"desinscription"}, "password": {"x"}, "_csrf": {m[1]}}
	if got := flashText(e.do(t, "POST", "/jeu/options.html", form, adm).Result()); !strings.Contains(got, "administrateur") {
		t.Errorf("admin: %q", got)
	}
}

func TestOptionsMarkupMatchesCapture(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/options.html")
	at := 0
	for _, want := range []string{"Options graphiques", "Option de jeu", "Mode pause", "Désinscription"} {
		i := strings.Index(body[at:], want)
		if i < 0 {
			t.Fatalf("%q missing or out of order", want)
		}
		at += i
	}
	if strings.Contains(strings.ToLower(body), "patreon") {
		t.Error("Patreon")
	}
	for _, img := range []string{"desactiver-header_flash.jpg", "desactiver-infos-bulles.jpg", "bloquer_demande_amities.jpg", "se-mettre-en-pause.jpg", "se-desinscrire.jpg"} {
		if !strings.Contains(body, `src="/media/7/images/`+img+`"`) {
			t.Errorf("no %s", img)
		}
		if rec := e.do(t, "GET", "/media/7/images/"+img, nil); rec.Code != 200 {
			t.Errorf("%s: %d", img, rec.Code)
		}
	}
}
