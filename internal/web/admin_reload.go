package web

import (
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"km650/internal/store"
)

// adminOptions are the hooks the admin receives from cmd/server.
type adminOptions struct {
	reloader Reloader
	world    World // nil: noWorld
}

// ReloadInfo describes the version in service and the last reload attempt.
type ReloadInfo struct {
	Loaded       time.Time // when the version in service was built
	Data, Config string    // short hashes of the content and of the configuration file
	Warnings     []string  // of the last successful reload (keys that need a restart)
	CanRevert    bool      // a previous version is kept
	LastError    string    // full error of the last failed attempt, "" after a success
	LastAttempt  time.Time
}

// Reloader swaps the whole handler for one built from the files read again (cmd/server.liveHandler).
type Reloader interface {
	Reload() error
	Revert() error
	Info() ReloadInfo
}

// WithReloader gives the admin its reload buttons.
func WithReloader(r Reloader) Option {
	return func(s *server) { s.adm.reloader = r }
}

type reloadView struct {
	Loaded, Data, Config, LastAttempt, LastError string
	Warnings                                     []string
	CanRevert                                    bool
}

func (s *server) reloadView() *reloadView {
	if s.adm.reloader == nil {
		return nil
	}
	i := s.adm.reloader.Info()
	v := &reloadView{Loaded: i.Loaded.In(s.cfg.Location).Format(time.DateTime), Data: i.Data, Config: i.Config,
		Warnings: i.Warnings, CanRevert: i.CanRevert, LastError: i.LastError}
	if !i.LastAttempt.IsZero() {
		v.LastAttempt = i.LastAttempt.In(s.cfg.Location).Format(time.DateTime)
	}
	return v
}

// adminReload reloads the data and the configuration (or, with revenir=1, puts the previous version back). Each
// attempt, successful or not, is audited.
func (s *server) adminReload(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, "/admin/") {
		return
	}
	if s.adm.reloader == nil {
		redirectFlash(w, r, "/admin/", flash{Error: true, Messages: []string{"Rechargement à chaud indisponible sur ce serveur."}})
		return
	}
	adminID, _ := currentUser(r)
	revert := r.URL.Query().Get("revenir") == "1" || r.PostFormValue("revenir") == "1"
	var err error
	if revert {
		err = s.adm.reloader.Revert()
	} else {
		err = s.adm.reloader.Reload()
	}
	info := s.adm.reloader.Info()
	detail := map[string]any{"ok": err == nil, "revenir": revert, "data": info.Data, "config": info.Config}
	if err != nil {
		detail["erreur"] = err.Error()
	}
	if len(info.Warnings) > 0 && err == nil && !revert {
		detail["avertissements"] = info.Warnings
	}
	s.audit(adminID, 0, store.AuditReload, detail)
	switch {
	case err != nil && revert:
		redirectFlash(w, r, "/admin/", flash{Error: true, Messages: []string{"Retour arrière impossible : " + err.Error()}})
	case err != nil:
		// the full error is on the admin page (Info().LastError): a cookie could not hold a long one
		redirectFlash(w, r, "/admin/", flash{Error: true, Messages: []string{"Rechargement refusé, l'ancienne version reste en service : " + shorten(err.Error(), 300)}})
	case revert:
		redirectFlash(w, r, "/admin/", flash{Messages: []string{"Version précédente remise en service."}})
	default:
		msgs := []string{"Données et config rechargées (données " + info.Data + ", config " + info.Config + ")."}
		if len(info.Warnings) > 0 {
			msgs = append(msgs, "Redémarrage nécessaire pour : "+strings.Join(info.Warnings, ", ")+" (anciennes valeurs gardées).")
		}
		redirectFlash(w, r, "/admin/", flash{Messages: msgs})
	}
}

// shorten cuts s to about n bytes on a rune boundary.
func shorten(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "…"
}
