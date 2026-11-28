package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"km650/internal/config"
	"km650/internal/store"
)

func TestBackupFlag(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	db := filepath.Join(dir, "650km.db")
	backups := filepath.Join(dir, "backups")
	// an address that cannot be bound: -backup must not even try to listen
	body := "listen: \"256.0.0.1:1\"\ndb: \"" + db + "\"\ndata: \"/nonexistent\"\nops:\n  backup:\n    dir: \"" + backups + "\"\n"
	if err := os.WriteFile(cfgPath, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-config", cfgPath, "-backup"}); err != nil {
		t.Fatalf("run -backup: %v", err)
	}
	m, _ := filepath.Glob(filepath.Join(backups, "650km-*.db"))
	if len(m) != 1 {
		t.Fatalf("backups %v", m)
	}
	if err := run([]string{"-config", cfgPath, "-inconnu"}); err == nil {
		t.Error("unknown flag accepted")
	}
}

func TestBackupLoopAtStart(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(filepath.Join(dir, "650km.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	b := config.BackupConfig{Dir: filepath.Join(dir, "backups"), Every: time.Hour, Keep: 5}
	now := time.Now()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { backupLoop(ctx, st, b, func() time.Time { return now }); close(done) }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if m, _ := filepath.Glob(filepath.Join(b.Dir, "650km-*.db")); len(m) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no backup at start-up")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	// a recent backup: none at start-up
	ctx, cancel = context.WithCancel(context.Background())
	later := now.Add(time.Minute)
	done2 := make(chan struct{})
	go func() { backupLoop(ctx, st, b, func() time.Time { return later }); close(done2) }()
	time.Sleep(200 * time.Millisecond)
	cancel()
	<-done2
	if m, _ := filepath.Glob(filepath.Join(b.Dir, "650km-*.db")); len(m) != 1 || !strings.HasSuffix(m[0], ".db") {
		t.Errorf("backups %v", m)
	}
	// disabled
	backupLoop(context.Background(), st, config.BackupConfig{Every: 0}, time.Now)
}
