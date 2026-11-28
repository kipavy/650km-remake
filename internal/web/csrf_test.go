package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

const expiredMsg = "La page avait expiré, réessayez."

// expectExpired checks a stale-token POST from a logged-in player: 303 back to page with an error flash.
func expectExpired(t *testing.T, rec *httptest.ResponseRecorder, page string) {
	t.Helper()
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != page {
		t.Fatalf("status %d, Location %q; want 303 to %s", rec.Code, rec.Header().Get("Location"), page)
	}
	fc := flashCookie(rec)
	if fc == nil {
		t.Fatal("no flash cookie")
	}
	f, ok := decodeFlash(fc.Value)
	if !ok || !f.Error || len(f.Messages) != 1 || f.Messages[0] != expiredMsg {
		t.Errorf("flash %+v", f)
	}
}

func TestCSRFFailureWithSessionRedirects(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.player(t)
	for path, page := range map[string]string{
		"/jeu/action_choix.html":    "/jeu/jouer.html",
		"/jeu/fabriquer_objet.html": "/jeu/fabrication.html",
		"/jeu/equipement.html":      "/jeu/equipement.html",
		"/jeu/aptitudes.html":       "/jeu/aptitudes.html",
		"/jeu/niveau.html":          "/jeu/aptitudes.html",
		"/jeu/niveau_suivant.html":  "/jeu/objectifs.html",
		"/jeu/se_nourrir.html":      "/jeu/jouer.html",
	} {
		expectExpired(t, e.do(t, "POST", path, url.Values{"_csrf": {"stale"}, "action": {"ramasser_des_feuilles"}}, c), page)
	}
	a := e.admin(t)
	expectExpired(t, e.do(t, "POST", "/admin/invitation", url.Values{"_csrf": {"stale"}}, a), "/admin/")
}

func TestGuardPostNoSessionForbidden(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/jeu/action_choix.html", nil)
	if guardPost(rec, req, "/jeu/jouer.html") || rec.Code != http.StatusForbidden {
		t.Errorf("status %d", rec.Code)
	}
}
