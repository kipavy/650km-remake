package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"km650/internal/config"
	"km650/internal/store"
)

// backupOnce is the -backup mode (systemd timer, PBS hook): one backup, the rotation, then exit. It opens no port.
func backupOnce(cfg config.Config, now time.Time) error {
	st, err := store.Open(cfg.DB)
	if err != nil {
		return err
	}
	defer st.Close()
	path, err := st.Backup(cfg.Ops.Backup.Dir, now)
	if err != nil {
		return err
	}
	if err := st.Rotate(cfg.Ops.Backup.Dir, cfg.Ops.Backup.Keep); err != nil {
		log.Printf("backup: rotation: %v", err)
	}
	fmt.Println(path)
	return nil
}

// backupLoop takes a backup at start-up when the newest one is older than every (or missing), then every every.
// Errors are logged; the server goes on. every = 0 disables it.
func backupLoop(ctx context.Context, st *store.Store, b config.BackupConfig, now func() time.Time) {
	if b.Every <= 0 {
		return
	}
	take := func() {
		path, err := st.Backup(b.Dir, now())
		if err != nil {
			log.Printf("backup: %v", err)
			return
		}
		log.Printf("backup: %s", path)
		if err := st.Rotate(b.Dir, b.Keep); err != nil {
			log.Printf("backup: rotation: %v", err)
		}
	}
	wait := b.Every
	if list, err := store.ListBackups(b.Dir, 1); err != nil {
		log.Printf("backup: %v", err)
	} else if len(list) == 0 || now().Sub(list[0].ModTime) >= b.Every {
		take()
	} else {
		wait = b.Every - now().Sub(list[0].ModTime)
	}
	t := time.NewTimer(wait)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			take()
			t.Reset(b.Every)
		}
	}
}
