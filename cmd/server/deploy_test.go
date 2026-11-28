package main

import (
	"os"
	"strings"
	"testing"
)

func TestServiceUnitHasReload(t *testing.T) {
	b, err := os.ReadFile("../../deploy/650km.service")
	if err != nil {
		t.Fatal(err)
	}
	unit := string(b)
	for _, want := range []string{"ExecReload=/bin/kill -HUP $MAINPID", "ReadWritePaths=/opt/650km", "TimeoutStopSec=", "WorkingDirectory=/opt/650km"} {
		if !strings.Contains(unit, want) {
			t.Errorf("650km.service lacks %q", want)
		}
	}
	b, err = os.ReadFile("../../deploy/650km-backup.service")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Type=oneshot", "User=km650", "WorkingDirectory=/opt/650km", "-backup", "ReadWritePaths=/opt/650km"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("650km-backup.service lacks %q", want)
		}
	}
	b, err = os.ReadFile("../../deploy/650km-backup.timer")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"OnCalendar=*-*-* 04:30:00", "Persistent=true"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("650km-backup.timer lacks %q", want)
		}
	}
}
