package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"km650/internal/config"
	"km650/internal/content"
	"km650/internal/store"
	"km650/internal/web"
)

// liveVersion is one complete handler with what it was built from.
type liveVersion struct {
	h            http.Handler
	cfg          config.Config
	c            *content.Content
	at           time.Time
	data, config string // short hashes
}

// liveHandler serves the current version and swaps it atomically on Reload: no request ever sees a half-built
// server. The CSRF key (package global of web) and the sessions (in the database) survive a swap.
type liveHandler struct {
	path string // configuration file
	st   *store.Store
	now  func() time.Time
	opts []web.Option

	cur atomic.Pointer[liveVersion]

	mu       sync.Mutex // one reload at a time; guards the fields below
	prev     *liveVersion
	warnings []string
	lastErr  string
	lastTry  time.Time
}

// newLiveHandler builds the first version from an already loaded configuration and content.
func newLiveHandler(path string, cfg config.Config, c *content.Content, st *store.Store, now func() time.Time, opts ...web.Option) (*liveHandler, error) {
	l := &liveHandler{path: path, st: st, now: now, opts: opts}
	v, err := l.build(cfg, c, fileHash(path))
	if err != nil {
		return nil, err
	}
	l.cur.Store(v)
	return l, nil
}

func (l *liveHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	l.cur.Load().h.ServeHTTP(w, r)
}

// build makes a version and checks it answers /healthz with 200.
func (l *liveHandler) build(cfg config.Config, c *content.Content, cfgHash string) (*liveVersion, error) {
	h := web.New(cfg, c, l.st, l.now, append(append([]web.Option{}, l.opts...), web.WithReloader(l), web.WithWorld(newWorldAdapter(l.st, c, cfg)))...) // the world of this version
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != http.StatusOK {
		return nil, fmt.Errorf("contrôle /healthz du nouveau serveur : statut %d", rec.Code)
	}
	return &liveVersion{h: h, cfg: cfg, c: c, at: l.now(), data: web.ContentHash(c), config: cfgHash}, nil
}

// fileHash is a short hash of a file, "défaut" when it cannot be read (defaults in use).
func fileHash(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return "défaut"
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:12]
}

// keepStatic puts back the keys that are not reloadable and names the ones that changed.
func keepStatic(old config.Config, next *config.Config) []string {
	var changed []string
	for _, k := range []struct {
		name     string
		old, new *string
	}{
		{"listen", &old.Listen, &next.Listen},
		{"db", &old.DB, &next.DB},
		{"assets", &old.Assets, &next.Assets},
		{"admin.login", &old.AdminLogin, &next.AdminLogin},
		{"admin.password", &old.AdminPassword, &next.AdminPassword},
	} {
		if *k.old != *k.new {
			changed = append(changed, k.name)
			*k.new = *k.old
		}
	}
	if old.Ops.Backup != next.Ops.Backup { // read once by backupLoop
		changed = append(changed, "ops.backup")
		next.Ops.Backup = old.Ops.Backup
	}
	return changed
}

// Reload reads the configuration and the content again, validates them against the stored states, builds a new
// handler, checks it and swaps it in. On any error the version in service stays.
func (l *liveHandler) Reload() (err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lastTry = l.now()
	defer func() {
		if err != nil {
			l.lastErr = err.Error()
			log.Printf("reload failed: %v", err)
		} else {
			l.lastErr = ""
		}
	}()
	cur := l.cur.Load()
	cfg, err := config.Load(l.path)
	if err != nil {
		return fmt.Errorf("config : %w", err)
	}
	warnings := keepStatic(cur.cfg, &cfg)
	c, err := content.Load(cfg.Data)
	if err != nil {
		return fmt.Errorf("contenu de %s :\n%w", cfg.Data, err)
	}
	if err := l.st.CheckStates(c, cur.c); err != nil {
		return fmt.Errorf("états des joueurs : %w", err)
	}
	next, err := l.build(cfg, c, fileHash(l.path))
	if err != nil {
		return err
	}
	l.prev = cur
	l.cur.Store(next)
	l.warnings = warnings
	log.Printf("reload ok: data=%s, config=%s", next.data, next.config)
	if len(warnings) > 0 {
		log.Printf("reload: restart needed for %v (old values kept)", warnings)
	}
	return nil
}

// Revert puts the previous version back in service, without reading any file.
func (l *liveHandler) Revert() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.prev == nil {
		return errors.New("aucune version précédente en mémoire")
	}
	cur := l.cur.Load()
	// players may have picked up ids of the current content meanwhile: the previous one must still define them
	if err := l.st.CheckStates(l.prev.c, cur.c); err != nil {
		return fmt.Errorf("retour arrière refusé, états des joueurs : %w", err)
	}
	l.cur.Store(l.prev)
	l.prev = cur
	l.warnings = nil
	log.Printf("reload: reverted to data=%s, config=%s", l.cur.Load().data, l.cur.Load().config)
	return nil
}

// Info describes the version in service.
func (l *liveHandler) Info() web.ReloadInfo {
	l.mu.Lock()
	defer l.mu.Unlock()
	v := l.cur.Load()
	return web.ReloadInfo{Loaded: v.at, Data: v.data, Config: v.config, Warnings: append([]string(nil), l.warnings...),
		CanRevert: l.prev != nil, LastError: l.lastErr, LastAttempt: l.lastTry}
}

// reloadAudited is the SIGHUP path: a reload written to the admin journal as the system (admin 0).
func (l *liveHandler) reloadAudited() {
	err := l.Reload()
	info := l.Info()
	detail := map[string]any{"ok": err == nil, "signal": "SIGHUP", "data": info.Data, "config": info.Config}
	if err != nil {
		detail["erreur"] = err.Error()
	} else if len(info.Warnings) > 0 {
		detail["avertissements"] = info.Warnings
	}
	if aerr := l.st.Audit(0, 0, store.AuditReload, detail); aerr != nil {
		log.Printf("reload: audit: %v", aerr)
	}
}
