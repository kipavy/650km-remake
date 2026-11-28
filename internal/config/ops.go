package config

import "time"

// OpsConfig holds the operation settings (plan 5): the periodic backup and the logs.
type OpsConfig struct {
	Backup BackupConfig
	Log    LogConfig
}

// BackupConfig drives the VACUUM INTO backups.
type BackupConfig struct {
	Dir   string        // relative to the working directory
	Every time.Duration // 0 disables the periodic backup
	Keep  int           // newest backups kept by the rotation
}

// LogConfig drives the access log.
type LogConfig struct {
	Access bool // one line per request on stderr (journald)
}

func DefaultOps() OpsConfig {
	return OpsConfig{
		Backup: BackupConfig{Dir: "backups", Every: 6 * time.Hour, Keep: 28},
		Log:    LogConfig{Access: true},
	}
}

type rawOps struct {
	Backup struct {
		Dir   string    `yaml:"dir"`
		Every *duration `yaml:"every"`
		Keep  *int      `yaml:"keep"`
	} `yaml:"backup"`
	Log struct {
		Access *bool `yaml:"access"`
	} `yaml:"log"`
}

// applyOps reads the ops block over the defaults and validates it.
func applyOps(o *OpsConfig, r rawOps, bad func(format string, args ...any)) {
	setStr(&o.Backup.Dir, r.Backup.Dir)
	setDur(&o.Backup.Every, r.Backup.Every)
	set(&o.Backup.Keep, r.Backup.Keep)
	set(&o.Log.Access, r.Log.Access)
	if o.Backup.Every != 0 && o.Backup.Every < time.Minute {
		bad("ops.backup.every: must be 0 (disabled) or >= 1m, got %v", o.Backup.Every)
	}
	if o.Backup.Keep < 1 {
		bad("ops.backup.keep: must be >= 1, got %d", o.Backup.Keep)
	}
}
