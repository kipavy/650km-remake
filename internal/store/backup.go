package store

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

// backupName matches the files written by Backup; Rotate touches nothing else.
var backupName = regexp.MustCompile(`^650km-\d{8}-\d{6}\.db$`)

// BackupFile is one backup of a directory.
type BackupFile struct {
	Name    string
	Size    int64
	ModTime time.Time
}

// livePath is the absolute, symlink-resolved path of the database file.
func (s *Store) livePath() (string, error) {
	var seq int
	var name, file string
	if err := s.db.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &file); err != nil {
		return "", err
	}
	return canonical(file)
}

// canonical resolves path as far as it exists (the file itself may not).
func canonical(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(abs))
	if err != nil {
		return abs, nil
	}
	if full, err := filepath.EvalSymlinks(filepath.Join(dir, filepath.Base(abs))); err == nil {
		return full, nil
	}
	return filepath.Join(dir, filepath.Base(abs)), nil
}

// Backup writes a consistent copy of the database to dir/650km-<YYYYMMDD-HHMMSS>.db (now in UTC): VACUUM INTO a
// .tmp file, fsync, rename, then PRAGMA integrity_check on the copy opened read-only. It never copies the live file,
// never writes onto it and never overwrites an existing backup.
func (s *Store) Backup(dir string, now time.Time) (string, error) {
	if dir == "" {
		return "", errors.New("store: backup: empty directory")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", err
	}
	name := "650km-" + now.UTC().Format("20060102-150405") + ".db"
	final, err := canonical(filepath.Join(dir, name))
	if err != nil {
		return "", err
	}
	tmp := final + ".tmp"
	live, err := s.livePath()
	if err != nil {
		return "", err
	}
	for _, p := range []string{final, tmp} {
		for _, l := range []string{live, live + "-wal", live + "-shm", live + "-journal"} {
			if p == l {
				return "", fmt.Errorf("store: backup: %s is the live database", p)
			}
		}
	}
	if _, err := os.Stat(final); err == nil {
		return "", fmt.Errorf("store: backup: %s already exists", final)
	}
	os.Remove(tmp) // a leftover of an interrupted backup: VACUUM INTO refuses an existing file
	// the path is a bound parameter, never interpolated into the SQL
	if _, err := s.db.Exec(`VACUUM INTO ?`, tmp); err != nil {
		os.Remove(tmp)
		return "", fmt.Errorf("store: backup: %w", err)
	}
	// the copy holds the password hashes: readable by its owner only, whatever the umask
	if err := os.Chmod(tmp, 0o600); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := syncFile(tmp); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := checkIntegrity(tmp); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, final); err != nil {
		os.Remove(tmp)
		return "", err
	}
	if d, err := os.Open(filepath.Dir(final)); err == nil {
		d.Sync()
		d.Close()
	}
	return final, nil
}

func syncFile(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// checkIntegrity runs PRAGMA integrity_check on a database file opened read-only.
func checkIntegrity(path string) error {
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"} // a path with ? or # stays a path
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	var res string
	if err := db.QueryRow(`PRAGMA integrity_check`).Scan(&res); err != nil {
		return fmt.Errorf("store: backup: integrity check: %w", err)
	}
	if res != "ok" {
		return fmt.Errorf("store: backup: integrity check: %s", res)
	}
	return nil
}

// ListBackups returns the newest backups of dir (at most limit), newest first. A missing directory has none.
func ListBackups(dir string, limit int) ([]BackupFile, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []BackupFile
	for _, e := range entries {
		if e.IsDir() || !backupName.MatchString(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, BackupFile{Name: e.Name(), Size: info.Size(), ModTime: info.ModTime()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name > out[j].Name }) // the name holds the UTC time
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// Rotate keeps the keep newest backups of dir and deletes the older ones; it touches no other file, and never the
// live database. keep < 1 disables it.
func (s *Store) Rotate(dir string, keep int) error {
	if keep < 1 {
		return nil
	}
	all, err := ListBackups(dir, 0)
	if err != nil || len(all) <= keep {
		return err
	}
	live, err := s.livePath()
	if err != nil {
		return err
	}
	var errs []error
	for _, b := range all[keep:] {
		p, err := canonical(filepath.Join(dir, b.Name))
		if err != nil || p == live {
			continue
		}
		if err := os.Remove(p); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
