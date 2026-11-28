package web

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"time"

	"km650/internal/store"
)

const sessionCookieName = "JSESSIONID"

// csrfKey is regenerated at each start; tokens are only valid for the process lifetime
// (guardPost turns a stale token into a "page expired" redirect).
var csrfKey = randomKey()

type ctxKey int

const sessionKey ctxKey = 0

type session struct {
	uid   int64
	token string
}

func sessionFrom(r *http.Request) (session, bool) {
	s, ok := r.Context().Value(sessionKey).(session)
	return s, ok
}

// currentUser returns the logged-in user id set by requireUser.
func currentUser(r *http.Request) (int64, bool) {
	s, ok := sessionFrom(r)
	return s.uid, ok
}

// csrfToken returns the hidden _csrf value for the request's session ("" without session).
func csrfToken(r *http.Request) string {
	s, ok := sessionFrom(r)
	if !ok {
		return ""
	}
	m := hmac.New(sha256.New, csrfKey)
	m.Write([]byte(s.token))
	return hex.EncodeToString(m.Sum(nil))
}

// checkCSRF validates the _csrf form field; every authenticated POST must call it.
func checkCSRF(r *http.Request) bool {
	want := csrfToken(r)
	if want == "" {
		return false
	}
	return hmac.Equal([]byte(r.PostFormValue("_csrf")), []byte(want))
}

func (s *server) requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookieName)
		if err != nil || c.Value == "" {
			http.Redirect(w, r, "/public/accueil.html", http.StatusFound)
			return
		}
		sess, err := s.st.SessionUser(c.Value)
		if errors.Is(err, store.ErrNoSession) {
			http.Redirect(w, r, "/public/accueil.html", http.StatusFound)
			return
		}
		if err != nil {
			s.serverError(w, err)
			return
		}
		if sess.Extended && sess.Remember {
			http.SetCookie(w, sessionCookieFor(r, c.Value, sess.ExpiresAt))
		}
		noteUID(r, sess.UserID)
		ctx := context.WithValue(r.Context(), sessionKey, session{uid: sess.UserID, token: c.Value})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *server) login(w http.ResponseWriter, r *http.Request) {
	uid, err := s.st.Authenticate(r.PostFormValue("j_username"), r.PostFormValue("j_password"))
	if errors.Is(err, store.ErrBadCredentials) {
		http.Redirect(w, r, "/public/accueil.html?erreur=1", http.StatusFound)
		return
	}
	if err != nil {
		s.serverError(w, err)
		return
	}
	remember := r.PostFormValue("_acegi_security_remember_me") != ""
	token, exp, err := s.st.NewSession(uid, remember)
	if err != nil {
		s.serverError(w, err)
		return
	}
	if !remember {
		exp = time.Time{} // browser-session cookie
	}
	http.SetCookie(w, sessionCookieFor(r, token, exp))
	http.Redirect(w, r, "/jeu/jouer.html", http.StatusFound)
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookieName); err == nil && c.Value != "" {
		if err := s.st.DeleteSession(c.Value); err != nil {
			s.serverError(w, err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: secureRequest(r),
	})
	http.Redirect(w, r, "/public/accueil.html", http.StatusFound)
}

func (s *server) serverError(w http.ResponseWriter, err error) {
	log.Printf("web: %v", err)
	http.Error(w, "Erreur interne du serveur.", http.StatusInternalServerError)
}

// sessionCookieFor builds the session cookie; a zero exp makes it a browser-session cookie.
func sessionCookieFor(r *http.Request, token string, exp time.Time) *http.Cookie {
	return &http.Cookie{
		Name: sessionCookieName, Value: token, Path: "/", Expires: exp,
		HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: secureRequest(r),
	}
}
