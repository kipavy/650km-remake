package web

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"time"

	"km650/internal/store"
)

type backupView struct {
	Name, Size, When string
}

// backupList is the newest backups of the configured directory, for the admin page (no download from the web).
func (s *server) backupList() []backupView {
	list, err := store.ListBackups(s.cfg.Ops.Backup.Dir, 10)
	if err != nil {
		log.Printf("admin: list backups: %v", err)
		return nil
	}
	out := make([]backupView, 0, len(list))
	for _, b := range list {
		out = append(out, backupView{Name: b.Name, Size: humanSize(b.Size), When: b.ModTime.In(s.cfg.Location).Format(time.DateTime)})
	}
	return out
}

func humanSize(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f Mo", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f ko", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d o", n)
}

// adminBackup takes a backup now, rotates the directory and audits it.
func (s *server) adminBackup(w http.ResponseWriter, r *http.Request) {
	if !guardPost(w, r, "/admin/") {
		return
	}
	adminID, _ := currentUser(r)
	path, err := s.st.Backup(s.cfg.Ops.Backup.Dir, s.now())
	if err == nil {
		if rerr := s.st.Rotate(s.cfg.Ops.Backup.Dir, s.cfg.Ops.Backup.Keep); rerr != nil {
			log.Printf("admin: backup rotation: %v", rerr)
		}
	}
	detail := map[string]any{"ok": err == nil}
	if err != nil {
		log.Printf("admin: backup: %v", err)
		detail["erreur"] = err.Error()
	} else {
		detail["fichier"] = filepath.Base(path)
	}
	s.audit(adminID, 0, store.AuditBackup, detail)
	if err != nil {
		redirectFlash(w, r, "/admin/", flash{Error: true, Messages: []string{"Sauvegarde impossible : " + shorten(err.Error(), 300)}})
		return
	}
	redirectFlash(w, r, "/admin/", flash{Messages: []string{"Sauvegarde écrite : " + filepath.Base(path) + "."}})
}
