package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"km650/internal/game"
)

func TestReferralPageAndRewards(t *testing.T) {
	e := newEnvData(t, "../../assets", "../../data")
	ca, a := e.robinson(t)
	cb, b := e.survivor(t, "Vendredi")
	body := e.get(t, ca, "/jeu/parrainage.html")
	for _, want := range []string{`id="npi-parr"`, `"points":0`, `var P = "Robinson";`, `id="pr-fond"`, `<li><a href="/jeu/parrainage.html">Parrainage</a></li>`} {
		if !strings.Contains(body, want) {
			t.Errorf("parrainage.html lacks %q", want)
		}
	}
	for _, bad := range []string{"Patreon", "Discord", "courriel", "nemopointisland"} {
		if strings.Contains(body, bad) {
			t.Errorf("parrainage.html shows %q", bad)
		}
	}
	for _, f := range []string{"guide", "eclaireur", "esprit", "legende"} {
		if rec := e.do(t, "GET", "/media/7/data/portraits/av-samedi-"+f+".png", nil); rec.Code != http.StatusOK {
			t.Errorf("%s: %d", f, rec.Code)
		}
	}
	if ok, err := e.st.SetReferrer(b, "Robinson"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if ok, _ := e.st.SetReferrer(b, "Robinson"); ok {
		t.Error("a second referrer")
	}
	if ok, _ := e.st.SetReferrer(a, "Robinson"); ok {
		t.Error("its own referrer")
	}
	e.stateOf(t, b, func(s *game.State) { s.Level, s.Presence = 16, &game.Presence{Total: 3} })
	ap := func(uid int64) int {
		st, err := e.st.GetPlayer(uid)
		if err != nil {
			t.Fatal(err)
		}
		return st.AP
	}
	for range 2 {
		body = e.get(t, ca, "/jeu/parrainage.html")
		e.get(t, cb, "/jeu/jouer.html")
	}
	if ap(a) != 100 || ap(b) != 100 {
		t.Errorf("AP %d and %d, want 100 each, once", ap(a), ap(b))
	}
	if !strings.Contains(body, `"pseudo":"Vendredi","etape":2,"niveau":15,"jours":3,"points":2`) || !strings.Contains(body, "100 PA (étape Installé de Vendredi)") {
		t.Error("the filleul or the gain is missing")
	}
	if body := e.get(t, cb, "/jeu/parrainage.html"); !strings.Contains(body, `"parrain":{"pseudo":"Robinson","etape":2`) {
		t.Error("the filleul does not see its parrain")
	}
	if linked, err := e.st.ReferredSince(a, b, e.clock.Add(-game.ReferralNoTrade)); !linked || err != nil {
		t.Error("trades open between them", err)
	}
}

// The link remembers the parrain; the signup still needs a code, and records the referrer.
func TestReferralLink(t *testing.T) {
	e := newEnv(t, "../../assets")
	_, a := e.robinson(t)
	resp := e.do(t, "GET", "/i/Robinson", nil).Result()
	if resp.StatusCode != http.StatusFound || resp.Header.Get("Location") != "/public/inscription.html" || len(resp.Cookies()) != 1 {
		t.Fatalf("link: %d %v", resp.StatusCode, resp.Cookies())
	}
	c := resp.Cookies()[0]
	if body := e.get(t, c, "/public/inscription.html"); !strings.Contains(body, "<b>Robinson</b> vous invite") || !strings.Contains(body, "Code d'invitation") {
		t.Error("the signup page does not name the parrain, or asks for no code")
	}
	if cs := e.do(t, "GET", "/i/%3Cb%3Ex", nil).Result().Cookies(); len(cs) != 0 {
		t.Errorf("cookie for an invalid login: %v", cs)
	}
	code, err := e.st.CreateInvite(a)
	if err != nil {
		t.Fatal(err)
	}
	post := func(code string) *http.Response {
		return e.do(t, "POST", "/public/inscription.html", url.Values{"joueur.login": {"Vendredi"}, "joueur.password": {"secret123"},
			"password2": {"secret123"}, "reglementChk": {"reglement"}, "objet": {"20"}, "invitation": {code}}, c).Result()
	}
	if resp := post("FAUX"); resp.StatusCode == http.StatusFound {
		t.Error("signed up without a code")
	}
	if resp := post(code); resp.StatusCode != http.StatusFound {
		t.Fatalf("signup: %d", resp.StatusCode)
	}
	if list, err := e.st.Referrals(a); err != nil || len(list) != 1 || list[0].Login != "Vendredi" {
		t.Errorf("referrals %+v %v", list, err)
	}
}
