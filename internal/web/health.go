package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"runtime/debug"
	"sync"
	"time"
	"weak"

	"km650/internal/content"
)

var contentHashes sync.Map // weak.Pointer[content.Content] -> string; weak, so a replaced content can be freed

// ContentHash is a short, stable hash of the loaded content (12 hex digits), computed once per content.
func ContentHash(c *content.Content) string {
	key := weak.Make(c)
	if v, ok := contentHashes.Load(key); ok {
		return v.(string)
	}
	b, err := json.Marshal(c) // map keys are sorted: stable
	if err != nil {
		return "inconnu"
	}
	sum := sha256.Sum256(b)
	h := hex.EncodeToString(sum[:])[:12]
	contentHashes.Store(key, h)
	return h
}

// Version is the VCS revision the binary was built from (12 digits, "+modif" when the tree was dirty), or "dev".
func Version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	rev, dirty := "", false
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return "dev"
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if dirty {
		rev += "+modif"
	}
	return rev
}

type healthBody struct {
	OK      bool   `json:"ok"`
	DB      string `json:"db"`
	Content string `json:"content"`
	Version string `json:"version"`
}

// healthz answers without a session and discloses nothing personal: 200 when SELECT 1 works, else 503.
func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	b := healthBody{OK: true, DB: "ok", Content: ContentHash(s.content), Version: Version()}
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Type", "application/json")
	if err := s.st.Ping(ctx); err != nil {
		log.Printf("healthz: database: %v", err)
		b.OK, b.DB = false, "erreur"
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(b)
}
