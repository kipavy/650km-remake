package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
)

// Audit kinds written by the admin.
const (
	AuditInviteCreate = "invite.create"
	AuditInviteRevoke = "invite.revoke"
	AuditShopGrant    = "shop.grant"
	AuditPlayerFix    = "player.correct"
	AuditReload       = "reload"
	AuditBackup       = "backup"
	AuditWorldTrigger = "world.trigger"
	AuditWorldPlan    = "world.schedule"
	AuditWorldRuins   = "world.ruins"
)

// AuditEntry is one line of the append-only admin journal.
type AuditEntry struct {
	ID          int64
	At          time.Time
	AdminID     int64 // 0 = system (SIGHUP, timer)
	AdminLogin  string
	TargetID    int64 // 0 = none
	TargetLogin string
	Kind        string
	Detail      string // JSON
}

// execer is satisfied by *sql.DB and *sql.Conn.
type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// insertAudit appends one line; detail is encoded as JSON. It never stores a secret: callers pass only what the
// journal shows.
func insertAudit(ctx context.Context, x execer, at time.Time, adminID, targetID int64, kind string, detail any) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = x.ExecContext(ctx, `INSERT INTO admin_audit (at, admin_id, target_id, kind, detail_json) VALUES (?, ?, ?, ?, ?)`,
		at.Unix(), adminID, sql.NullInt64{Int64: targetID, Valid: targetID != 0}, kind, string(raw))
	return err
}

// Audit appends one line to the admin journal (targetID 0 = no player).
func (s *Store) Audit(adminID, targetID int64, kind string, detail any) error {
	return insertAudit(context.Background(), s.db, s.now(), adminID, targetID, kind, detail)
}

// ListAudit returns the newest lines of the journal, newest first; targetID 0 lists every line.
func (s *Store) ListAudit(targetID int64, limit int) ([]AuditEntry, error) {
	q := `SELECT a.id, a.at, a.admin_id, COALESCE(ua.login, ''), COALESCE(a.target_id, 0), COALESCE(ut.login, ''), a.kind, a.detail_json
		FROM admin_audit a LEFT JOIN users ua ON ua.id = a.admin_id LEFT JOIN users ut ON ut.id = a.target_id`
	args := []any{}
	if targetID != 0 {
		q += ` WHERE a.target_id = ?`
		args = append(args, targetID)
	}
	q += ` ORDER BY a.id DESC LIMIT ?`
	args = append(args, limit)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEntry
	for rows.Next() {
		var e AuditEntry
		var at int64
		if err := rows.Scan(&e.ID, &at, &e.AdminID, &e.AdminLogin, &e.TargetID, &e.TargetLogin, &e.Kind, &e.Detail); err != nil {
			return nil, err
		}
		e.At = time.Unix(at, 0)
		out = append(out, e)
	}
	return out, rows.Err()
}
