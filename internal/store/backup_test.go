package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"km650/internal/game"
)

func TestBackupVacuumInto(t *testing.T) {
	s, _, _, uid, start := correctionFixture(t)
	dir := filepath.Join(t.TempDir(), "backups")
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() { // concurrent writes
		defer wg.Done()
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			s.WithPlayer(uid, func(st *game.State) error { st.Inventory["bois"] = i; return nil })
		}
	}()
	path, err := s.Backup(dir, start)
	close(stop)
	wg.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "650km-20261121-090000.db" {
		t.Errorf("name %s", path)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Error("temporary file left behind")
	}
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var check, login string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&check); err != nil || check != "ok" {
		t.Errorf("integrity %q, %v", check, err)
	}
	if err := db.QueryRow(`SELECT u.login FROM players p JOIN users u ON u.id = p.user_id`).Scan(&login); err != nil || login != "Robinson" {
		t.Errorf("player %q, %v", login, err)
	}
	// a second backup in the same second does not overwrite the first
	if _, err := s.Backup(dir, start); err == nil {
		t.Error("existing backup overwritten")
	}
}

func TestBackupRefusesLiveDB(t *testing.T) {
	dir := t.TempDir()
	live := filepath.Join(dir, "650km-20261121-090000.db") // the live base has the name a backup would take
	s, err := Open(live)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.Backup(dir, time.Date(2026, 11, 21, 9, 0, 0, 0, time.UTC)); err == nil || !strings.Contains(err.Error(), "live") {
		t.Errorf("backup onto the live database: %v", err)
	}
	if err := s.Ping(t.Context()); err != nil {
		t.Errorf("live database damaged: %v", err)
	}
	// rotation never deletes the live database either
	for i := 0; i < 3; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("650km-2027010%d-000000.db", i+1)), []byte("x"), 0o600)
	}
	if err := s.Rotate(dir, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(live); err != nil {
		t.Errorf("live database removed: %v", err)
	}
}

func TestRotateKeepsNewest(t *testing.T) {
	s := openTest(t)
	dir := t.TempDir()
	base := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 30; i++ {
		name := "650km-" + base.Add(time.Duration(i)*6*time.Hour).Format("20060102-150405") + ".db"
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("garder"), 0o600)
	os.WriteFile(filepath.Join(dir, "650km.db"), []byte("pas une sauvegarde"), 0o600)
	if err := s.Rotate(dir, 28); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	var backups []string
	others := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "650km-") {
			backups = append(backups, e.Name())
		} else {
			others++
		}
	}
	sort.Strings(backups)
	if len(backups) != 28 || others != 2 {
		t.Fatalf("%d backups, %d other files", len(backups), others)
	}
	if backups[0] != "650km-"+base.Add(12*time.Hour).Format("20060102-150405")+".db" {
		t.Errorf("oldest kept %s: the two oldest should be gone", backups[0])
	}
	list, err := ListBackups(dir, 10)
	if err != nil || len(list) != 10 || list[0].Name != backups[27] || list[0].Size != 1 {
		t.Errorf("list %+v, %v", list, err)
	}
}
