#!/usr/bin/env bash
# Optional vzdump hook for pve (192.168.1.75): before the backup of the 650km CT, take a consistent SQLite copy
# inside it, so the snapshot always holds a fresh /opt/650km/backups/650km-*.db.
#
# Install on pve:  install -m 755 deploy/vzdump-hook.sh /usr/local/bin/vzdump-650km.sh
#                  echo 'script: /usr/local/bin/vzdump-650km.sh' >> /etc/vzdump.conf
# A failure only logs: it never stops the backup of the CT.
set -euo pipefail

CTID="${KM650_CTID:-109}"
phase="${1:-}"
mode="${2:-}"
vmid="${3:-}"

if [ "$phase" = "backup-start" ] && [ "$vmid" = "$CTID" ]; then
	# the oneshot unit runs the backup as km650, in /opt/650km, and waits for it
	if ! pct exec "$CTID" -- systemctl start 650km-backup.service; then
		echo "vzdump-650km: backup in CT $CTID failed (mode $mode); the snapshot goes on" >&2
	fi
fi
exit 0
