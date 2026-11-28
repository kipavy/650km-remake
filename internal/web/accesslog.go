package web

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"
)

// accessLogger is where the access lines go (tests replace it).
var accessLogger = log.Default()

type logUIDKey struct{}

// logUID is filled by requireUser so the access line can name the user without a second session lookup.
type logUID struct{ uid int64 }

// noteUID records the user of the request for the access log.
func noteUID(r *http.Request, uid int64) {
	if h, ok := r.Context().Value(logUIDKey{}).(*logUID); ok {
		h.uid = uid
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the connection (longWriteDeadline).
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// staticPrefixes are logged only on errors, to keep the journal readable.
var staticPrefixes = []string{"/media/", "/ruffle/", "/javascript/", "/wiki-img/", "/favicon.ico"}

// serveLogged serves r through the mux and writes one access line: method, path without query, status, duration,
// user id. No token, body, form or query string is ever logged.
func (s *server) serveLogged(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.Ops.Log.Access {
		s.mux.ServeHTTP(w, r)
		return
	}
	start := time.Now()
	holder := &logUID{}
	sw := &statusWriter{ResponseWriter: w}
	s.mux.ServeHTTP(sw, r.WithContext(context.WithValue(r.Context(), logUIDKey{}, holder)))
	status := sw.status
	if status == 0 {
		status = http.StatusOK
	}
	if status < 400 {
		for _, p := range staticPrefixes {
			if strings.HasPrefix(r.URL.Path, p) {
				return
			}
		}
	}
	// EscapedPath: no control character can forge a line
	accessLogger.Printf("access: %s %s %d %s uid=%d", r.Method, r.URL.EscapedPath(), status, time.Since(start).Round(time.Millisecond), holder.uid)
}
