package web

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestMessagerieMarkupMatchesCapture(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	body := e.get(t, c, "/jeu/messagerie.html")
	at := 0
	for _, want := range []string{`id="menu-fabrication"`, `href="/jeu/messagerie.html?id=0">Reçus`, `href="/jeu/messagerie.html?id=1">Envoyés`,
		`id="etat-boite"`, `id="liste-messages"`, `class="menu-messages"`, `class="courrier-table"`, `class="courrier-sujet">Sujet`,
		`class="courrier-expediteur">De`, `class="courrier-date">Reçu le`, `class="courrier-action">Actions`, `class="viewport"`} {
		i := strings.Index(body[at:], want)
		if i < 0 {
			t.Fatalf("%q missing or out of order", want)
		}
		at += i
	}
	if !strings.Contains(textOf(body), "Messages stockés : 0/50") {
		t.Error("no « Messages stockés : 0/50 »")
	}
}

func TestMessageEscaped(t *testing.T) {
	e := newEnv(t, "../../assets")
	ca, a := e.robinson(t)
	cb, b := e.survivor(t, "Vendredi")
	e.friends(t, a, b)
	id, err := e.st.SendMessage(a, b, "<script>alert(1)</script>", "<b>gras</b>", e.clock)
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"/jeu/messagerie.html"} {
		body := e.get(t, cb, page)
		if strings.Contains(body, "<script>alert") || !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt;") {
			t.Errorf("%s: subject not escaped", page)
		}
	}
	rec := e.ajaxGet(t, cb, "/jeu/lire_message.html?id="+strconv.FormatInt(id, 10), sameOrigin)
	body := rec.Body.String()
	if rec.Code != 200 || strings.Contains(body, "<script>alert") || strings.Contains(body, "<b>gras</b>") || !strings.Contains(body, "&lt;b&gt;gras&lt;/b&gt;") {
		t.Errorf("lire_message: status %d, not escaped", rec.Code)
	}
	if body := e.get(t, ca, "/jeu/messagerie.html?id=1"); !strings.Contains(body, "&lt;script&gt;") || !strings.Contains(body, "Vendredi") {
		t.Error("sent box: no escaped subject or recipient")
	}
}

func TestLireMessageCrossSiteRefused(t *testing.T) {
	e := newEnv(t, "../../assets")
	_, a := e.robinson(t)
	cb, b := e.survivor(t, "Vendredi")
	e.friends(t, a, b)
	id, _ := e.st.SendMessage(a, b, "Bonjour", "x", e.clock)
	target := "/jeu/lire_message.html?id=" + strconv.FormatInt(id, 10)
	for _, site := range []string{"cross-site", "same-site", "none"} {
		if rec := e.ajaxGet(t, cb, target, map[string]string{"Sec-Fetch-Site": site}); rec.Code != http.StatusForbidden {
			t.Errorf("%s: status %d", site, rec.Code)
		}
	}
	if m, _ := e.st.Message(b, id); m.Read {
		t.Fatal("a refused request marked the message read")
	}
	if rec := e.ajaxGet(t, cb, target, sameOrigin); rec.Code != 200 {
		t.Fatalf("same-origin: status %d", rec.Code)
	}
	if m, _ := e.st.Message(b, id); !m.Read {
		t.Fatal("reading did not mark the message read")
	}
}

func TestLireMessageOwnership(t *testing.T) {
	e := newEnv(t, "../../assets")
	_, a := e.robinson(t)
	_, b := e.survivor(t, "Vendredi")
	cc, _ := e.survivor(t, "Crusoe")
	e.friends(t, a, b)
	id, _ := e.st.SendMessage(a, b, "Secret", "x", e.clock)
	var got []string
	for _, target := range []string{strconv.FormatInt(id, 10), strconv.FormatInt(id+1000, 10)} {
		resp := e.sameSite(t, cc, "/jeu/lire_message.html?id="+target)
		if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/jeu/messagerie.html" {
			t.Fatalf("C reads %s: status %d", target, resp.StatusCode)
		}
		got = append(got, flashText(resp))
	}
	if got[0] != got[1] || got[0] == "" {
		t.Errorf("answers differ: %q", got)
	}
	resp := e.form(t, cc, "/jeu/supprimer_message.html", url.Values{"id": {strconv.FormatInt(id, 10)}})
	if flashText(resp) != got[0] {
		t.Errorf("C deletes: %q", flashText(resp))
	}
	if _, err := e.st.Message(b, id); err != nil {
		t.Error("C deleted B's message")
	}
}

func TestEcrireMessageForm(t *testing.T) {
	e := newEnv(t, "../../assets")
	ca, a := e.robinson(t)
	_, b := e.survivor(t, "Vendredi")
	e.friends(t, a, b)
	if body := e.get(t, ca, "/jeu/ecrire_message.html?a="+strconv.FormatInt(b, 10)); !strings.Contains(body, "Vendredi") || !strings.Contains(body, `name="corps"`) {
		t.Fatal("form without recipient or body field")
	}
	form := url.Values{"destinataire": {strconv.FormatInt(b, 10)}, "sujet": {"Salut"}, "corps": {"Ligne 1\r\nLigne 2"}}
	resp := e.form(t, ca, "/jeu/ecrire_message.html", form)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/jeu/messagerie.html?id=1" {
		t.Fatalf("send: status %d", resp.StatusCode)
	}
	in, _ := e.st.Inbox(b)
	if len(in) != 1 || in[0].Subject != "Salut" || in[0].Body != "Ligne 1\nLigne 2" {
		t.Fatalf("inbox: %+v", in)
	}
	// strict fields, length limit
	for _, bad := range []url.Values{
		{"destinataire": {strconv.FormatInt(b, 10)}, "sujet": {"x"}, "corps": {"x"}, "extra": {"1"}},
		{"destinataire": {strconv.FormatInt(b, 10)}, "sujet": {strings.Repeat("x", 61)}, "corps": {"x"}},
		{"destinataire": {strconv.FormatInt(b, 10)}, "sujet": {"x"}, "corps": {strings.Repeat("x", 2001)}},
	} {
		e.form(t, ca, "/jeu/ecrire_message.html", bad)
	}
	if in, _ := e.st.Inbox(b); len(in) != 1 {
		t.Errorf("a bad form was sent: %d messages", len(in))
	}
	// without CSRF
	form.Del("_csrf")
	if rec := e.do(t, "POST", "/jeu/ecrire_message.html", form, ca); rec.Code != http.StatusSeeOther || flashText(rec.Result()) == "" {
		t.Errorf("no CSRF: status %d", rec.Code)
	}
	if in, _ := e.st.Inbox(b); len(in) != 1 {
		t.Error("sent without CSRF")
	}
}
