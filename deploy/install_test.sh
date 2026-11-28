#!/usr/bin/env bash
# Dry check of deploy/install.sh (plan 5, Task 8). It never touches /opt/650km, systemd or the network: the dry run
# only prints, and the real runs go to a temporary directory with fake systemctl, journalctl and curl.
#   bash deploy/install_test.sh
set -euo pipefail
cd "$(dirname "$0")/.."

fail() { echo "FAIL: $*" >&2; exit 1; }

for s in deploy/install.sh deploy/build.sh deploy/vzdump-hook.sh deploy/install_test.sh; do
	bash -n "$s" || fail "bash -n $s"
done

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# 1. dry run towards the LXC: the expected sequence, never an overwrite of config.yaml or 650km.db. ssh, rsync,
# systemctl and curl are replaced by guards that fail the test if the dry run ever calls them.
mkdir -p "$tmp/guard"
for c in ssh rsync systemctl curl useradd; do
	printf '#!/bin/sh\necho "guard: %s called" >&2\nexit 99\n' "$c" >"$tmp/guard/$c"
	chmod +x "$tmp/guard/$c"
done
out="$(PATH="$tmp/guard:$PATH" bash deploy/install.sh --dry-run 192.168.1.165 2>&1)" || fail "dry run exited non-zero"
case "$out" in *"guard:"*) fail "dry run executed a command: $out" ;; esac
expect_in_order() {
	local rest="$out" p
	for p in "$@"; do
		case "$rest" in
		*"$p"*) rest="${rest#*"$p"}" ;;
		*) echo "$out" >&2; fail "dry run: \"$p\" missing or out of order" ;;
		esac
	done
}
expect_in_order "deploy/build.sh" "+ ssh 192.168.1.165 mktemp -d" "+ rsync -a --delete" "+ ssh -t 192.168.1.165 sudo\\ env" "rm\\ -rf\\ --" \
	"+ useradd --system" "+ install -d -o km650 -g km650 -m 750 /opt/650km /opt/650km/backups" \
	"-config /opt/650km/config.yaml -backup" "data.prev" "--exclude 650km.db\\*" "650km-linux-amd64.new" "+ cp -p /opt/650km/650km-linux-amd64 /opt/650km/650km-linux-amd64.prev" \
	"+ mv -f /opt/650km/650km-linux-amd64.new /opt/650km/650km-linux-amd64" "config.yaml jamais écrasé" \
	"+ systemctl daemon-reload" "+ systemctl enable --now 650km 650km-backup.timer" "+ systemctl restart 650km" \
	"/healthz" "retour à 650km-linux-amd64.prev"
while IFS= read -r line; do
	case "$line" in
	*config.yaml*) case "$line" in *absent* | *présent* | *exclu* | *--exclude* | *"-config /opt/650km/config.yaml -backup"*) ;; *) fail "dry run mentions config.yaml: $line" ;; esac ;;
	esac
	case "$line" in
	*650km.db*) case "$line" in *--exclude* | *exclu*) ;; *) fail "dry run mentions 650km.db: $line" ;; esac ;;
	esac
done <<<"$out"
[ "$(PATH="$tmp/guard:$PATH" bash deploy/install.sh --dry-run --local 2>&1 | grep -c '^+ ssh\|guard:' || true)" = 0 ] || fail "--local uses ssh"

# 2. real runs in a temporary directory
stage="$tmp/stage"
mkdir -p "$stage/bin" "$stage/assets/media" "$stage/data" "$stage/deploy" "$tmp/fake" "$tmp/systemd"
cp config.example.yaml "$stage/"
cp deploy/650km.service deploy/650km-backup.service deploy/650km-backup.timer "$stage/deploy/"
echo "css" >"$stage/assets/media/style.css"
echo "v1" >"$stage/data/items.yaml"
# a fake server binary: prints its version; with -backup, writes backups/650km-avant-<version>.db from its working
# directory (like the real one, relative to it) and prints the path
mkbin() {
	cat >"$stage/bin/650km-linux-amd64" <<EOF
#!/bin/sh
case "\$*" in
*-backup*) [ -e config.yaml ] || exit 3; echo "copie" >"backups/650km-avant-$1.db"; echo "\$(pwd)/backups/650km-avant-$1.db" ;;
*) echo $1 ;;
esac
EOF
	chmod +x "$stage/bin/650km-linux-amd64"
}
mkbin v1
cat >"$tmp/fake/systemctl" <<EOF
#!/bin/sh
echo "systemctl \$*" >>"$tmp/calls"
EOF
cat >"$tmp/fake/journalctl" <<EOF
#!/bin/sh
echo "journalctl \$*" >>"$tmp/calls"
EOF
# /healthz answers unless the binary in place is the broken v3
cat >"$tmp/fake/curl" <<EOF
#!/bin/sh
[ "\$("$tmp/opt/650km-linux-amd64")" != v3 ] && echo '{"ok":true}' && exit 0
exit 22
EOF
chmod +x "$tmp/fake/"*
export PREFIX="$tmp/opt" SYSTEMD_DIR="$tmp/systemd" RUN_USER="$(id -un)" SYSTEMCTL="$tmp/fake/systemctl" \
	JOURNALCTL="$tmp/fake/journalctl" CURL="$tmp/fake/curl" HEALTH_TIMEOUT=2 SUDO=""

# first install
bash deploy/install.sh --apply "$stage" 2>"$tmp/log1" || { cat "$tmp/log1" >&2; fail "first install"; }
[ "$("$PREFIX/650km-linux-amd64")" = v1 ] || fail "binary v1 not installed"
[ ! -e "$PREFIX/650km-linux-amd64.prev" ] || fail ".prev on a first install"
[ -d "$PREFIX/backups" ] || fail "backups/ missing"
[ -z "$(ls "$PREFIX/backups")" ] || fail "backup taken on a first install"
[ "$(stat -c %a "$PREFIX")" = 750 ] || fail "$PREFIX not 750"
grep -q '^  password: "change-me"' "$PREFIX/config.yaml" && fail "config.yaml kept the example password"
grep -q "Mot de passe admin" "$tmp/log1" || fail "admin password not shown"
[ "$(stat -c %a "$PREFIX/config.yaml")" = 640 ] || fail "config.yaml not 640"
for u in 650km.service 650km-backup.service 650km-backup.timer; do [ -e "$SYSTEMD_DIR/$u" ] || fail "$u not installed"; done
grep -q "systemctl enable --now 650km 650km-backup.timer" "$tmp/calls" || fail "units not enabled"

# the live files of the instance
echo "MA CONFIG" >"$PREFIX/config.yaml"
echo "BASE VIVE" >"$PREFIX/650km.db"
echo "WAL" >"$PREFIX/650km.db-wal"
echo "sauvegarde" >"$PREFIX/backups/650km-20261128-043000.db"
echo "ancien" >"$PREFIX/data/retire.yaml"

# update: v2, idempotent, nothing of the instance overwritten, a backup by v1 first
mkbin v2
echo "v2" >"$stage/data/items.yaml"
bash deploy/install.sh --apply "$stage" 2>"$tmp/log2" || { cat "$tmp/log2" >&2; fail "update"; }
[ "$("$PREFIX/650km-linux-amd64")" = v2 ] || fail "binary v2 not installed"
[ "$("$PREFIX/650km-linux-amd64.prev")" = v1 ] || fail "v1 not kept as .prev"
[ -e "$PREFIX/backups/650km-avant-v1.db" ] || fail "no backup by the binary in service (v1)"
grep -q "sauvegarde avant mise à jour : $PREFIX/backups/650km-avant-v1.db" "$tmp/log2" || fail "backup name not shown"
[ "$(cat "$PREFIX/config.yaml")" = "MA CONFIG" ] || fail "config.yaml overwritten"
[ "$(cat "$PREFIX/650km.db")" = "BASE VIVE" ] || fail "650km.db overwritten"
[ "$(cat "$PREFIX/650km.db-wal")" = "WAL" ] || fail "650km.db-wal overwritten"
[ -e "$PREFIX/backups/650km-20261128-043000.db" ] || fail "backups/ touched"
[ ! -e "$PREFIX/data/retire.yaml" ] || fail "rsync --delete did not clean data/"
[ "$(cat "$PREFIX/data/items.yaml")" = v2 ] || fail "data/ not updated"
grep -q "Mot de passe admin" "$tmp/log2" && fail "password shown again"

# identical reinstall: .prev stays v1
bash deploy/install.sh --apply "$stage" 2>"$tmp/log2b" || { cat "$tmp/log2b" >&2; fail "reinstall"; }
[ "$("$PREFIX/650km-linux-amd64.prev")" = v1 ] || fail "identical reinstall replaced .prev"
grep -q "binaire inchangé" "$tmp/log2b" || fail "unchanged binary not reported"

# failed update: /healthz does not answer with v3; v2 and its data come back, /healthz is checked again, and the
# name of the backup taken by v2 is given
: >"$tmp/calls"
mkbin v3
echo "v3" >"$stage/data/items.yaml"
if bash deploy/install.sh --apply "$stage" 2>"$tmp/log3"; then fail "failed health check exited 0"; fi
[ "$("$PREFIX/650km-linux-amd64")" = v2 ] || fail "rollback: binary is not v2"
[ "$(cat "$PREFIX/data/items.yaml")" = v2 ] || fail "rollback: data not restored"
grep -q "journalctl -u 650km -n 50" "$tmp/calls" || fail "rollback: journal not shown"
[ "$(grep -c 'systemctl restart 650km' "$tmp/calls")" = 2 ] || fail "rollback: service not restarted"
grep -q "/healthz répond de nouveau" "$tmp/log3" || { cat "$tmp/log3" >&2; fail "rollback: health not checked again"; }
grep -q "sauvegarde prise avant la mise à jour : $PREFIX/backups/650km-avant-v2.db" "$tmp/log3" || fail "rollback: backup name not shown"
[ "$(cat "$PREFIX/config.yaml")" = "MA CONFIG" ] && [ "$(cat "$PREFIX/650km.db")" = "BASE VIVE" ] || fail "rollback touched the instance"

# a failing preliminary backup stops everything before any change
printf '#!/bin/sh\nexit 3\n' >"$PREFIX/650km-linux-amd64" # a binary in service whose -backup fails
if bash deploy/install.sh --apply "$stage" 2>"$tmp/log4"; then fail "install went on after a failed backup"; fi
grep -q "rien n'a été changé" "$tmp/log4" || fail "failed backup not reported"
[ "$(cat "$PREFIX/data/items.yaml")" = v2 ] || fail "data changed after a failed backup"

echo "install_test: ok"
