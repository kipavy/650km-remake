package web

import (
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// adminCSRF reads the CSRF token of the admin page.
func (e *testEnv) adminCSRF(t *testing.T, c *http.Cookie) string {
	t.Helper()
	m := csrfRe.FindStringSubmatch(e.get(t, c, "/admin/"))
	if m == nil {
		t.Fatal("no _csrf field on /admin/")
	}
	return m[1]
}

// adminPost posts form to path with the admin CSRF token and returns the flash cookie; the redirect must go to want.
func (e *testEnv) adminPost(t *testing.T, c *http.Cookie, path, want string, form url.Values) *http.Cookie {
	t.Helper()
	form.Set("_csrf", e.adminCSRF(t, c))
	rec := e.do(t, "POST", path, form, c)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != want {
		t.Fatalf("POST %s: status %d, Location %q, body %q", path, rec.Code, rec.Header().Get("Location"), rec.Body.String())
	}
	f := flashCookie(rec)
	if f == nil {
		t.Fatalf("POST %s: no flash", path)
	}
	return f
}

func adminFlashText(t *testing.T, f *http.Cookie) string {
	t.Helper()
	fl, ok := decodeFlash(f.Value)
	if !ok {
		t.Fatal("undecodable flash")
	}
	return strings.Join(fl.Messages, "\n")
}

func TestAdminRevokeRoute(t *testing.T) {
	e := newEnv(t, "../../assets")
	pc := e.player(t)
	c := e.admin(t)
	adminUID, _ := e.st.Authenticate("Chef", "motdepasse")
	code, err := e.st.CreateInviteNote(adminUID, "pour Paul")
	if err != nil {
		t.Fatal(err)
	}
	// no CSRF: refused, nothing revoked
	expectExpired(t, e.do(t, "POST", "/admin/invitation/revoquer", url.Values{"code": {code}, "_csrf": {"bad"}}, c), "/admin/")
	// a player: 403
	if rec := e.do(t, "POST", "/admin/invitation/revoquer", url.Values{"code": {code}, "_csrf": {e.csrf(t, pc)}}, pc); rec.Code != http.StatusForbidden {
		t.Errorf("player POST: status %d", rec.Code)
	}
	if invs, _ := e.st.ListInvites(); !invs[0].RevokedAt.IsZero() {
		t.Fatal("revoked without a valid admin request")
	}
	body := e.get(t, c, "/admin/")
	for _, want := range []string{"pour Paul", `action="/admin/invitation/revoquer"`, "Révoquer"} {
		if !strings.Contains(body, want) {
			t.Errorf("admin page lacks %q", want)
		}
	}
	f := e.adminPost(t, c, "/admin/invitation/revoquer", "/admin/", url.Values{"code": {code}})
	if msg := adminFlashText(t, f); !strings.Contains(msg, code) || !strings.Contains(msg, "révoquée") {
		t.Errorf("flash %q", msg)
	}
	body = html.UnescapeString(e.get(t, c, "/admin/", f))
	if !strings.Contains(body, "révoquée le") {
		t.Error("revoked state not shown")
	}
	// a second revocation is refused with an error flash
	f = e.adminPost(t, c, "/admin/invitation/revoquer", "/admin/", url.Values{"code": {code}})
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Errorf("second revoke flash %+v", fl)
	}
	// the used invitation of Robinson has no revoke button: one form only (the one revoked is gone too)
	body = e.get(t, c, "/admin/")
	if n := strings.Count(body, `action="/admin/invitation/revoquer"`); n != 0 {
		t.Errorf("%d revoke forms, want 0", n)
	}
}

func TestAdminCreateInviteNote(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.admin(t)
	f := e.adminPost(t, c, "/admin/invitation", "/admin/", url.Values{"note": {"pour Paul"}})
	if msg := adminFlashText(t, f); !strings.Contains(msg, "Invitation créée") {
		t.Errorf("flash %q", msg)
	}
	invs, _ := e.st.ListInvites()
	if len(invs) != 1 || invs[0].Note != "pour Paul" {
		t.Fatalf("invites %+v", invs)
	}
	f = e.adminPost(t, c, "/admin/invitation", "/admin/", url.Values{"note": {strings.Repeat("x", 61)}})
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Errorf("long note accepted: %+v", fl)
	}
	lines, _ := e.st.ListAudit(0, 10)
	if len(lines) != 1 || lines[0].Kind != "invite.create" || lines[0].AdminLogin != "Chef" {
		t.Errorf("audit %+v", lines)
	}
}

func TestRegisterRevokedInviteSameMessage(t *testing.T) {
	e := newEnv(t, "../../assets")
	code, _ := e.st.CreateInviteNote(1, "")
	if err := e.st.RevokeInvite(code, 1); err != nil {
		t.Fatal(err)
	}
	form := func(code string) url.Values {
		return url.Values{"joueur.login": {"Paul"}, "joueur.password": {"secret1"}, "password2": {"secret1"},
			"invitation": {code}, "reglementChk": {"reglement"}, "objet": {"19"}}
	}
	revoked := e.do(t, "POST", "/public/inscription.html", form(code)).Body.String()
	unknown := e.do(t, "POST", "/public/inscription.html", form("ZZZZZZZZZZZZ")).Body.String()
	if !strings.Contains(revoked, "invalide ou déjà utilisé") || strings.ReplaceAll(revoked, code, "") != strings.ReplaceAll(unknown, "ZZZZZZZZZZZZ", "") {
		t.Error("a revoked code is answered differently from an unknown one")
	}
}

func TestAdminMultiUseInvite(t *testing.T) {
	e := newEnv(t, "../../assets")
	c := e.admin(t)
	f := e.adminPost(t, c, "/admin/invitation", "/admin/", url.Values{"note": {"les amis"}, "utilisations": {"0"}})
	if msg := adminFlashText(t, f); !strings.Contains(msg, "Invitation créée") {
		t.Fatalf("flash %q", msg)
	}
	invs, _ := e.st.ListInvites()
	if len(invs) != 1 || invs[0].MaxUses != 0 {
		t.Fatalf("invites %+v", invs)
	}
	if _, err := e.st.Register("Paul", "secret1", invs[0].Code, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.st.Register("Marie", "secret1", invs[0].Code, ""); err != nil {
		t.Fatal(err)
	}
	body := html.UnescapeString(e.get(t, c, "/admin/"))
	if !strings.Contains(body, "2 utilisation(s) (illimitée) : Paul, Marie") {
		t.Errorf("unlimited state not shown")
	}
	f = e.adminPost(t, c, "/admin/invitation", "/admin/", url.Values{"utilisations": {"abc"}})
	if fl, _ := decodeFlash(f.Value); !fl.Error {
		t.Errorf("bad uses accepted: %+v", fl)
	}
	// a revoked code goes under « Invitations terminées »
	e.adminPost(t, c, "/admin/invitation/revoquer", "/admin/", url.Values{"code": {invs[0].Code}})
	body = html.UnescapeString(e.get(t, c, "/admin/"))
	if !strings.Contains(body, "Invitations terminées (1)") || !strings.Contains(body, "Aucune invitation utilisable.") {
		t.Errorf("revoked invite not folded")
	}
}
