package config

import (
	"strings"
	"testing"
	"time"
)

func TestOpsConfigDefaults(t *testing.T) {
	c, err := Load(writeCfg(t, "listen: \":8650\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Ops.Backup.Every != 6*time.Hour || c.Ops.Backup.Keep != 28 || c.Ops.Backup.Dir != "backups" || !c.Ops.Log.Access {
		t.Errorf("ops defaults %+v", c.Ops)
	}
	if c.Ops != Default().Ops {
		t.Errorf("Default().Ops %+v", Default().Ops)
	}
	c, err = Load(writeCfg(t, "ops:\n  backup:\n    every: \"0\"\n    dir: \"/srv/sauvegardes\"\n    keep: 3\n  log:\n    access: false\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Ops.Backup.Every != 0 || c.Ops.Backup.Keep != 3 || c.Ops.Backup.Dir != "/srv/sauvegardes" || c.Ops.Log.Access {
		t.Errorf("ops %+v", c.Ops)
	}
	_, err = Load(writeCfg(t, "ops:\n  backup:\n    every: \"30s\"\n    keep: 0\n"))
	if err == nil || !strings.Contains(err.Error(), "ops.backup.every") || !strings.Contains(err.Error(), "ops.backup.keep") {
		t.Errorf("err %v", err)
	}
	if _, err := Load(writeCfg(t, "ops:\n  sauvegarde: {}\n")); err == nil {
		t.Error("unknown ops key accepted")
	}
}

func TestOpsExampleIsDefault(t *testing.T) {
	c, err := Load("../../config.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if c.Ops != Default().Ops {
		t.Errorf("example ops %+v", c.Ops)
	}
}
