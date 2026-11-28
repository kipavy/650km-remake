package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"km650/internal/game"
)

func TestAuditAppendOnly(t *testing.T) {
	s := openTest(t)
	if err := s.Audit(1, 0, AuditBackup, map[string]bool{"ok": true}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`UPDATE admin_audit SET kind = 'x'`, `DELETE FROM admin_audit`} {
		if _, err := s.db.Exec(q); err == nil || !strings.Contains(err.Error(), "append-only") {
			t.Errorf("%s: %v", q, err)
		}
	}
	if lines, _ := s.ListAudit(0, 10); len(lines) != 1 || lines[0].Kind != AuditBackup {
		t.Errorf("journal changed: %+v", lines)
	}
}

func TestGrantShopPointsAuditedAtomic(t *testing.T) {
	s, c, cfg, uid, start := correctionFixture(t)
	if err := s.GrantShopPointsAudited(uid, 1, c, cfg, 100, start); err != nil {
		t.Fatal(err)
	}
	st, _ := s.GetPlayer(uid)
	lines, _ := s.ListAudit(uid, 10)
	if st.ShopPoints != 100 || len(lines) != 1 || lines[0].Kind != AuditShopGrant || !strings.Contains(lines[0].Detail, `"points":100`) {
		t.Fatalf("points %d, audit %+v", st.ShopPoints, lines)
	}
	if _, err := s.db.Exec(`ALTER TABLE admin_audit RENAME TO admin_audit_off`); err != nil {
		t.Fatal(err)
	}
	if err := s.GrantShopPointsAudited(uid, 1, c, cfg, 100, start); err == nil {
		t.Fatal("gift committed without its audit line")
	}
	if st, _ := s.GetPlayer(uid); st.ShopPoints != 100 {
		t.Errorf("points %d after a failed audit, want 100", st.ShopPoints)
	}
}

func TestBackupFileMode(t *testing.T) {
	s, _, _, uid, start := correctionFixture(t)
	_ = s.WithPlayer(uid, func(*game.State) error { return nil })
	dir := filepath.Join(t.TempDir(), "b?x#y") // characters that a raw file: URI would misread
	path, err := s.Backup(dir, start)
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, want 0600", fi.Mode().Perm())
	}
}
