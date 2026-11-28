package web

import (
	"html"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"km650/internal/game"
)

// survivor registers and logs in another player (Vendredi, Crusoe…) and opens jouer.html once (creates the state).
func (e *testEnv) survivor(t *testing.T, login string) (*http.Cookie, int64) {
	t.Helper()
	e.register(t, login, "motdepasse")
	c := sessionCookie(e.login(t, login, "motdepasse", false))
	if c == nil {
		t.Fatal("no session cookie")
	}
	if rec := e.do(t, "GET", "/jeu/jouer.html", nil, c); rec.Code != http.StatusOK {
		t.Fatalf("first visit of %s: status %d", login, rec.Code)
	}
	uid, err := e.st.Authenticate(login, "motdepasse")
	if err != nil {
		t.Fatal(err)
	}
	return c, uid
}

// robinson is e.player and its uid.
func (e *testEnv) robinson(t *testing.T) (*http.Cookie, int64) {
	t.Helper()
	c := e.player(t)
	uid, err := e.st.Authenticate("Robinson", "vendredi")
	if err != nil {
		t.Fatal(err)
	}
	return c, uid
}

// stateOf edits the state of uid.
func (e *testEnv) stateOf(t *testing.T, uid int64, fn func(s *game.State)) {
	t.Helper()
	if err := e.st.WithPlayer(uid, func(s *game.State) error { fn(s); return nil }); err != nil {
		t.Fatal(err)
	}
}

// friends makes a and b friends.
func (e *testEnv) friends(t *testing.T, a, b int64) {
	t.Helper()
	id, err := e.st.Invite(a, b, 300, e.clock)
	if err != nil {
		t.Fatalf("Invite: %v", err)
	}
	if err := e.st.AcceptInvite(b, id, 300, 300, e.clock); err != nil {
		t.Fatalf("AcceptInvite: %v", err)
	}
}

// sameSite sends a GET like a link of the game (Sec-Fetch-Site: same-origin).
func (e *testEnv) sameSite(t *testing.T, c *http.Cookie, target string) *http.Response {
	t.Helper()
	return e.ajaxGet(t, c, target, sameOrigin).Result()
}

// form posts a form with the CSRF token of c and returns the answer.
func (e *testEnv) form(t *testing.T, c *http.Cookie, path string, form url.Values) *http.Response {
	t.Helper()
	form.Set("_csrf", e.csrf(t, c))
	return e.do(t, "POST", path, form, c).Result()
}

// flashText decodes the flash cookie of an answer ("" without one).
func flashText(resp *http.Response) string {
	for _, k := range resp.Cookies() {
		if k.Name == flashCookieName && k.Value != "" {
			if f, ok := decodeFlash(k.Value); ok {
				return strings.Join(f.Messages, " ")
			}
		}
	}
	return ""
}

// textOf is the text of a page without its tags, spaces folded.
func textOf(body string) string { return html.UnescapeString(plain(body)) }
