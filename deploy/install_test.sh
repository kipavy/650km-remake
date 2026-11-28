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
expect_in_order "deploy/build.sh" "+ ssh 192.168.1.165 mkdir" "+ rsync -a --delete" "+ ssh -t 192.168.1.165 sudo env" \
	"+ useradd --system" "+ install -d -o km650 -g km650 -m 750 /opt/650km /opt/650km/backups" \
	"data.prev" "--exclude 650km.db\\*" "650km-linux-amd64.new" "+ cp -p /opt/650km/650km-linux-amd64 /opt/650km/650km-linux-amd64.prev" \
	"+ mv -f /opt/650km/650km-linux-amd64.new /opt/650km/650km-linux-amd64" "config.yaml jamais écrasé" \
	"+ systemctl daemon-reload" "+ systemctl enable --now 650km 650km-backup.timer" "+ systemctl restart 650km" \
	"/healthz" "retour à 650km-linux-amd64.prev"
while IFS= read -r line; do
	case "$line" in
	*config.yaml*) case "$line" in *absent* | *présent* | *exclu* | *--exclude*) ;; *) fail "dry run mentions config.yaml: $line" ;; esac ;;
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
printf '#!/bin/sh\necho v1\n' >"$stage/bin/650km-linux-amd64"
cat >"$tmp/fake/systemctl" <<EOF
#!/bin/sh
echo "systemctl \$*" >>"$tmp/calls"
EOF
cat >"$tmp/fake/journalctl" <<EOF
#!/bin/sh
echo "journalctl \$*" >>"$tmp/calls"
EOF
cat >"$tmp/fake/curl" <<EOF
#!/bin/sh
[ -e "$tmp/healthy" ] && echo '{"ok":true}' && exit 0
exit 22
EOF
chmod +x "$tmp/fake/"*
export PREFIX="$tmp/opt" SYSTEMD_DIR="$tmp/systemd" RUN_USER="$(id -un)" SYSTEMCTL="$tmp/fake/systemctl" \
	JOURNALCTL="$tmp/fake/journalctl" CURL="$tmp/fake/curl" HEALTH_TIMEOUT=2 SUDO=""
touch "$tmp/healthy"

# first install
bash deploy/install.sh --apply "$stage" 2>"$tmp/log1" || { cat "$tmp/log1" >&2; fail "first install"; }
[ "$("$PREFIX/650km-linux-amd64")" = v1 ] || fail "binary v1 not installed"
[ ! -e "$PREFIX/650km-linux-amd64.prev" ] || fail ".prev on a first install"
[ -d "$PREFIX/backups" ] || fail "backups/ missing"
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

# update: v2, idempotent, nothing of the instance overwritten
printf '#!/bin/sh\necho v2\n' >"$stage/bin/650km-linux-amd64"
echo "v2" >"$stage/data/items.yaml"
bash deploy/install.sh --apply "$stage" 2>"$tmp/log2" || { cat "$tmp/log2" >&2; fail "update"; }
[ "$("$PREFIX/650km-linux-amd64")" = v2 ] || fail "binary v2 not installed"
[ "$("$PREFIX/650km-linux-amd64.prev")" = v1 ] || fail "v1 not kept as .prev"
[ "$(cat "$PREFIX/config.yaml")" = "MA CONFIG" ] || fail "config.yaml overwritten"
[ "$(cat "$PREFIX/650km.db")" = "BASE VIVE" ] || fail "650km.db overwritten"
[ "$(cat "$PREFIX/650km.db-wal")" = "WAL" ] || fail "650km.db-wal overwritten"
[ -e "$PREFIX/backups/650km-20261128-043000.db" ] || fail "backups/ touched"
[ ! -e "$PREFIX/data/retire.yaml" ] || fail "rsync --delete did not clean data/"
[ "$(cat "$PREFIX/data/items.yaml")" = v2 ] || fail "data/ not updated"
grep -q "Mot de passe admin" "$tmp/log2" && fail "password shown again"

# failed update: /healthz never answers, v2 and its data come back
rm -f "$tmp/healthy"
: >"$tmp/calls"
printf '#!/bin/sh\necho v3\n' >"$stage/bin/650km-linux-amd64"
echo "v3" >"$stage/data/items.yaml"
if bash deploy/install.sh --apply "$stage" 2>"$tmp/log3"; then fail "failed health check exited 0"; fi
[ "$("$PREFIX/650km-linux-amd64")" = v2 ] || fail "rollback: binary is not v2"
[ "$(cat "$PREFIX/data/items.yaml")" = v2 ] || fail "rollback: data not restored"
grep -q "journalctl -u 650km -n 50" "$tmp/calls" || fail "rollback: journal not shown"
[ "$(grep -c 'systemctl restart 650km' "$tmp/calls")" = 2 ] || fail "rollback: service not restarted"
[ "$(cat "$PREFIX/config.yaml")" = "MA CONFIG" ] && [ "$(cat "$PREFIX/650km.db")" = "BASE VIVE" ] || fail "rollback touched the instance"

echo "install_test: ok"
