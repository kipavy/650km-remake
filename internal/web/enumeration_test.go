package web

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
)

// TestNoLoginEnumeration: a player cannot read the login of an account that is not his friend through ?a= of
// ecrire_message.html or the flash of the blacklist form.
func TestNoLoginEnumeration(t *testing.T) {
	e := newEnv(t, "../../assets")
	ca, a := e.robinson(t)
	_, b := e.survivor(t, "Vendredi")
	_, c := e.survivor(t, "Crusoe")
	e.friends(t, a, b)
	if body := e.get(t, ca, "/jeu/ecrire_message.html?a="+strconv.FormatInt(c, 10)); strings.Contains(body, "Crusoe") {
		t.Error("ecrire_message.html?a= shows the login of a stranger")
	}
	if body := e.get(t, ca, "/jeu/ecrire_message.html?a="+strconv.FormatInt(b, 10)); !strings.Contains(body, "<b>Vendredi</b>") {
		t.Error("ecrire_message.html?a= of a friend")
	}
	got := flashText(e.form(t, ca, "/jeu/liste_noire.html", url.Values{"ami": {strconv.FormatInt(c, 10)}}))
	if strings.Contains(got, "Crusoe") || got != "Ce survivant a été ajouté à votre liste noire." {
		t.Errorf("blacklist of a stranger: %q", got)
	}
	if got := flashText(e.form(t, ca, "/jeu/liste_noire.html", url.Values{"ami": {strconv.FormatInt(b, 10)}})); got != "Vendredi a été ajouté à votre liste noire." {
		t.Errorf("blacklist of a friend: %q", got)
	}
}
