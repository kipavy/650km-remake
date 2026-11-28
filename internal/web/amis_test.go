package web

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"km650/internal/game"
)

func TestAmisMarkupMatchesCapture(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	e.setState(t, func(s *game.State) { s.Pos = game.Pos{Island: "test", Row: 1, Col: 2} })
	menu := []string{"/jeu/amis.html?nb=5", "/jeu/amis.html?nb=4", "/jeu/amis.html?nb=3", "/jeu/amis.html?nb=2",
		"/jeu/amis.html?nb=1", "/jeu/amis.html?nb=0", "/jeu/liste_noire.html"}
	hrefRe := regexp.MustCompile(`href="([^"]+)"`)
	for _, page := range []string{"/jeu/amis.html", "/jeu/liste_noire.html", "/jeu/trouver_ami.html"} {
		body := e.get(t, c, page)
		if !strings.Contains(textOf(body), "Vous avez 0/3 amis et vous vous trouvez en B-3 sur Île de test . ( Vous voulez chercher un ami? )") {
			t.Errorf("%s: #message-information: %s", page, textOf(section(t, body, `id="message-information"`, `id="menu-fabrication"`)))
		}
		if !strings.Contains(body, `<span id="rechercheAmi"><a href="/jeu/trouver_ami.html">`) {
			t.Errorf("%s: no #rechercheAmi", page)
		}
		var links []string
		for _, m := range hrefRe.FindAllStringSubmatch(section(t, body, `id="menu-fabrication"`, "</div>"), -1) {
			links = append(links, m[1])
		}
		if strings.Join(links, " ") != strings.Join(menu, " ") {
			t.Errorf("%s: #menu-fabrication %v", page, links)
		}
	}
	body := e.get(t, c, "/jeu/trouver_ami.html")
	form := section(t, body, `<form id="form-recherche-ami" method="post">`, "</form>")
	for _, want := range []string{`name="login"`, `name="submit" value="Rechercher"`, `name="_csrf"`} {
		if !strings.Contains(form, want) {
			t.Errorf("form#form-recherche-ami: no %s", want)
		}
	}
}

func TestSupprimerAmiCrossSiteRefused(t *testing.T) {
	e := newEnv(t, "../../assets")
	ca, a := e.robinson(t)
	_, b := e.survivor(t, "Vendredi")
	e.friends(t, a, b)
	target := "/jeu/supprimer_ami.html?ami=" + strconv.FormatInt(b, 10) + "&nb=0"
	if rec := e.ajaxGet(t, ca, target, map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site: status %d", rec.Code)
	}
	if ok, _ := e.st.AreFriends(a, b); !ok {
		t.Fatal("a cross-site request removed the friend")
	}
	resp := e.sameSite(t, ca, target)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/jeu/amis.html?nb=0" {
		t.Fatalf("same-origin: status %d, Location %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if ok, _ := e.st.AreFriends(b, a); ok {
		t.Fatal("friend not removed")
	}
	// the blacklist link too
	if err := e.st.AddBlacklist(a, b, e.clock); err != nil {
		t.Fatal(err)
	}
	target = "/jeu/supprimer_liste_noire.html?ami=" + strconv.FormatInt(b, 10)
	if rec := e.ajaxGet(t, ca, target, map[string]string{"Sec-Fetch-Site": "cross-site"}); rec.Code != http.StatusForbidden {
		t.Fatalf("liste noire cross-site: status %d", rec.Code)
	}
	if bl, _ := e.st.Blacklist(a); len(bl) != 1 {
		t.Fatal("a cross-site request emptied the blacklist")
	}
	e.sameSite(t, ca, target)
	if bl, _ := e.st.Blacklist(a); len(bl) != 0 {
		t.Fatal("not removed from the blacklist")
	}
}

// TestFriendsFlow: search, invitation, acceptance from the message, list of the rank, stars, escaping.
func TestFriendsFlow(t *testing.T) {
	e := newEnv(t, "../../assets")
	ca, _ := e.robinson(t)
	cb, b := e.survivor(t, "Vendredi")
	body := textOf(e.do(t, "POST", "/jeu/trouver_ami.html", url.Values{"login": {"vendredi"}, "submit": {"Rechercher"}, "_csrf": {e.csrf(t, ca)}}, ca).Body.String())
	if !strings.Contains(body, "Vendredi") {
		t.Fatalf("search: %s", body)
	}
	body = textOf(e.do(t, "POST", "/jeu/trouver_ami.html", url.Values{"login": {"Personne"}, "submit": {"Rechercher"}, "_csrf": {e.csrf(t, ca)}}, ca).Body.String())
	if !strings.Contains(body, "Ce survivant n'existe pas.") {
		t.Fatalf("unknown: %s", body)
	}
	resp := e.form(t, ca, "/jeu/inviter_ami.html", url.Values{"ami": {strconv.FormatInt(b, 10)}})
	if resp.Header.Get("Location") != "/jeu/trouver_ami.html" || flashText(resp) != "Votre demande d'amitié a été envoyée." {
		t.Fatalf("invite: %q %q", resp.Header.Get("Location"), flashText(resp))
	}
	in, _ := e.st.Inbox(b)
	if len(in) != 1 {
		t.Fatalf("no invitation message: %+v", in)
	}
	msg := e.ajaxGet(t, cb, "/jeu/lire_message.html?id="+strconv.FormatInt(in[0].ID, 10), sameOrigin).Body.String()
	if !strings.Contains(msg, `action="/jeu/invitation.html"`) || !strings.Contains(msg, `value="accepter"`) {
		t.Fatal("invitation message without its buttons")
	}
	if body := e.get(t, cb, "/jeu/amis.html"); !strings.Contains(body, "Robinson") || !strings.Contains(body, `value="accepter"`) {
		t.Error("pending invitation not on amis.html")
	}
	// C cannot answer it
	cc, _ := e.survivor(t, "Crusoe")
	resp = e.form(t, cc, "/jeu/invitation.html", url.Values{"id": {strconv.FormatInt(in[0].RefID, 10)}, "choix": {"accepter"}})
	if flashText(resp) != msgInviteGone {
		t.Errorf("C accepts: %q", flashText(resp))
	}
	resp = e.form(t, cb, "/jeu/invitation.html", url.Values{"id": {strconv.FormatInt(in[0].RefID, 10)}, "choix": {"accepter"}})
	if resp.Header.Get("Location") != "/jeu/amis.html?nb=0" {
		t.Fatalf("accept: %q %q", resp.Header.Get("Location"), flashText(resp))
	}
	body = e.get(t, ca, "/jeu/amis.html?nb=0")
	if !strings.Contains(body, "Vendredi") || !strings.Contains(textOf(body), "Vous avez 1/3 amis") {
		t.Fatalf("Nouveau of A: %s", textOf(body))
	}
	if !strings.Contains(body, `SupprimerAmi( `+strconv.FormatInt(b, 10)+` , &#34;Vendredi&#34;,  0 )`) {
		i := strings.LastIndex(body, "SupprimerAmi(")
		t.Errorf("SupprimerAmi link: %s", body[i:i+80])
	}
	resp = e.form(t, ca, "/jeu/amis.html", url.Values{"ami": {strconv.FormatInt(b, 10)}, "etoiles": {"4"}})
	if resp.Header.Get("Location") != "/jeu/amis.html?nb=4" {
		t.Fatalf("stars: %q %q", resp.Header.Get("Location"), flashText(resp))
	}
	if body := e.get(t, ca, "/jeu/amis.html?nb=4"); !strings.Contains(body, "Vendredi") {
		t.Error("friend not in 4 étoiles")
	}
	if body := e.get(t, ca, "/jeu/amis.html?nb=0"); strings.Contains(body, "Vendredi") {
		t.Error("friend still in Nouveau")
	}
	// a message can now be written from the friend list
	if body := e.get(t, ca, "/jeu/ecrire_message.html"); !strings.Contains(body, `<option value="`+strconv.FormatInt(b, 10)+`">Vendredi</option>`) {
		t.Error("friend not among the recipients")
	}
}

func TestBlacklistNeutralMessage(t *testing.T) {
	e := newEnv(t, "../../assets")
	_, a := e.robinson(t)
	cc, c := e.survivor(t, "Crusoe")
	if err := e.st.AddBlacklist(a, c, e.clock); err != nil {
		t.Fatal(err)
	}
	resp := e.form(t, cc, "/jeu/inviter_ami.html", url.Values{"ami": {strconv.FormatInt(a, 10)}})
	if flashText(resp) != "Impossible d'inviter ce survivant." {
		t.Errorf("invite: %q", flashText(resp))
	}
	body := textOf(e.do(t, "POST", "/jeu/ecrire_message.html", url.Values{"destinataire": {strconv.FormatInt(a, 10)}, "sujet": {"x"}, "corps": {"x"}, "_csrf": {e.csrf(t, cc)}}, cc).Body.String())
	if !strings.Contains(body, msgNoWrite) {
		t.Error("message: no neutral refusal")
	}
	if in, _ := e.st.Inbox(a); len(in) != 0 {
		t.Errorf("A received %d messages", len(in))
	}
}
