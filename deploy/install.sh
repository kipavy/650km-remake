#!/usr/bin/env bash
# Installs or updates the 650km remake on its LXC (plan 5, Task 8). Run by the owner, by hand; never by the tests or
# a CI. Idempotent. It never overwrites config.yaml nor 650km.db (nor their -wal/-shm, nor backups/).
#
#   bash deploy/install.sh [--dry-run] [user@]192.168.1.165   # from the dev machine, over ssh (sudo on the target)
#   bash deploy/install.sh [--dry-run] --local                # on the LXC itself (sudo)
#
# Steps on the target: user km650 and $PREFIX/{,backups} (750), a backup of the base by the binary in service,
# rsync --delete of assets/ and data/ (data/ kept as data.prev), new binary as 650km-linux-amd64.new (the running one
# kept as .prev when they differ), config.yaml from the example with a random admin password only when it is
# missing, systemd units, restart, then /healthz for up to 15 s: on failure, the previous binary and data are put
# back, the service restarted and checked again, the last 50 journal lines and the backup name shown, and exit 1.
#
# Settings (environment; the defaults are the instance of DEPLOY.md):
#   PREFIX=/opt/650km  SYSTEMD_DIR=/etc/systemd/system  RUN_USER=km650  PORT=8650  SERVICE=650km
#   HEALTH_TIMEOUT=15  SKIP_BUILD=1 (use bin/650km-linux-amd64 as is)  SUDO=sudo (empty: run as the current user)
#   SYSTEMCTL=systemctl  JOURNALCTL=journalctl  CURL=curl
set -euo pipefail

PREFIX="${PREFIX:-/opt/650km}"
SYSTEMD_DIR="${SYSTEMD_DIR:-/etc/systemd/system}"
RUN_USER="${RUN_USER:-km650}"
PORT="${PORT:-8650}"
SERVICE="${SERVICE:-650km}"
HEALTH_TIMEOUT="${HEALTH_TIMEOUT:-15}"
SYSTEMCTL="${SYSTEMCTL:-systemctl}"
JOURNALCTL="${JOURNALCTL:-journalctl}"
CURL="${CURL:-curl}"
SUDO="${SUDO-sudo}"
BIN_NAME=650km-linux-amd64
DRY=0

say() { printf '==> %s\n' "$*" >&2; }

# run prints the command in dry-run mode, else runs it.
run() {
	if [ "$DRY" = 1 ]; then
		printf '+'
		printf ' %q' "$@"
		printf '\n'
	else
		"$@"
	fi
}

# env_args forwards the settings to the target.
env_args() {
	printf '%s\n' "PREFIX=$PREFIX" "SYSTEMD_DIR=$SYSTEMD_DIR" "RUN_USER=$RUN_USER" "PORT=$PORT" "SERVICE=$SERVICE" \
		"HEALTH_TIMEOUT=$HEALTH_TIMEOUT" "SYSTEMCTL=$SYSTEMCTL" "JOURNALCTL=$JOURNALCTL" "CURL=$CURL"
}

# apply installs from a staging directory laid out like the repository (bin/, assets/, data/, deploy/,
# config.example.yaml). It runs on the target, as root (or as the current user in the tests).
apply() {
	local stage="$1"
	local bin="$PREFIX/$BIN_NAME"
	for f in "bin/$BIN_NAME" assets data config.example.yaml deploy/650km.service deploy/650km-backup.service deploy/650km-backup.timer; do
		if [ ! -e "$stage/$f" ] && [ "$DRY" = 0 ]; then
			echo "install: $stage/$f missing" >&2
			exit 1
		fi
	done

	say "utilisateur $RUN_USER et $PREFIX"
	if [ "$DRY" = 1 ] || ! id -u "$RUN_USER" >/dev/null 2>&1; then # dry run: shown; done only when missing
		run useradd --system --home-dir "$PREFIX" --shell /usr/sbin/nologin "$RUN_USER"
	fi
	run install -d -o "$RUN_USER" -g "$RUN_USER" -m 750 "$PREFIX" "$PREFIX/backups"

	# a consistent copy of the base by the binary in service, before anything changes; its name is given on failure
	local backup="aucune (installation neuve)"
	if [ "$DRY" = 1 ]; then
		say "sauvegarde de la base par le binaire actuel, avant tout changement (s'il existe)"
		run as_user "$bin" -config "$PREFIX/config.yaml" -backup
	elif [ -x "$bin" ] && [ -e "$PREFIX/config.yaml" ] && [ -e "$PREFIX/650km.db" ]; then
		say "sauvegarde de la base par le binaire actuel"
		if ! backup="$(as_user "$bin" -config "$PREFIX/config.yaml" -backup)"; then
			# a binary older than plan 5 has no -backup: fall back on sqlite3's online backup when it is installed
			backup="$PREFIX/backups/650km-$(date +%Y%m%d-%H%M%S)-sqlite3.db"
			if ! command -v sqlite3 >/dev/null || ! as_user sqlite3 "$PREFIX/650km.db" ".backup '$backup'" ||
				! as_user chmod 600 "$backup"; then
				say "ÉCHEC de la sauvegarde préalable : rien n'a été changé"
				exit 1
			fi
		fi
		say "sauvegarde avant mise à jour : $backup"
	fi

	say "données et assets (config.yaml, 650km.db* et backups/ exclus)"
	if [ -d "$PREFIX/data" ] || [ "$DRY" = 1 ]; then
		run rsync -a --checksum --delete "$PREFIX/data/" "$PREFIX/data.prev/"
	fi
	# data/ is small: compared by checksum, a file edited within the same second is not missed
	run rsync -a --delete --exclude '650km.db*' --exclude 'config.yaml' --exclude 'backups/' \
		--chown "$RUN_USER:$RUN_USER" "$stage/assets/" "$PREFIX/assets/"
	run rsync -a --checksum --delete --exclude '650km.db*' --exclude 'config.yaml' --exclude 'backups/' \
		--chown "$RUN_USER:$RUN_USER" "$stage/data/" "$PREFIX/data/"

	# the running binary becomes .prev only when the new one differs: an identical reinstall keeps the true previous one
	local changed=1
	if [ "$DRY" = 0 ] && [ -e "$bin" ] && cmp -s "$stage/bin/$BIN_NAME" "$bin"; then
		changed=0
		say "binaire inchangé : $BIN_NAME.prev gardé"
	else
		say "binaire : nouveau en $BIN_NAME.new, l'actuel gardé en $BIN_NAME.prev (s'il diffère)"
		run install -m 755 -o "$RUN_USER" -g "$RUN_USER" "$stage/bin/$BIN_NAME" "$bin.new"
		if [ -e "$bin" ] || [ "$DRY" = 1 ]; then
			run cp -p "$bin" "$bin.prev"
		fi
		run mv -f "$bin.new" "$bin"
	fi

	if [ "$DRY" = 1 ]; then
		say "config.yaml jamais écrasé : gardé s'il est présent, sinon (absent) créé depuis config.example.yaml avec un mot de passe admin aléatoire"
	elif [ -e "$PREFIX/config.yaml" ]; then
		say "config.yaml présent : gardé tel quel"
	else
		say "config.yaml absent : création depuis config.example.yaml"
		local pass
		pass="$(head -c 24 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 20)"
		local tmp="$PREFIX/config.yaml.tmp"
		sed "s|^  password: \"change-me\"|  password: \"$pass\"|" "$stage/config.example.yaml" >"$tmp"
		chmod 640 "$tmp"
		chown "$RUN_USER:$RUN_USER" "$tmp"
		# no clobber: a config.yaml created meanwhile wins
		if ln "$tmp" "$PREFIX/config.yaml" 2>/dev/null; then
			echo "Mot de passe admin (login « admin », affiché une seule fois) : $pass" >&2
		fi
		rm -f "$tmp"
	fi

	say "unités systemd"
	for u in 650km.service 650km-backup.service 650km-backup.timer; do
		run install -m 644 "$stage/deploy/$u" "$SYSTEMD_DIR/$u"
	done
	run "$SYSTEMCTL" daemon-reload
	run "$SYSTEMCTL" enable --now "$SERVICE" "$SERVICE-backup.timer"
	run "$SYSTEMCTL" restart "$SERVICE"

	say "contrôle de http://127.0.0.1:$PORT/healthz pendant $HEALTH_TIMEOUT s"
	if [ "$DRY" = 1 ]; then
		run "$CURL" -fsS "http://127.0.0.1:$PORT/healthz"
		say "en cas d'échec : retour à $BIN_NAME.prev et data.prev, redémarrage, nouveau contrôle /healthz, 50 lignes du journal, nom de la sauvegarde préalable, sortie 1"
		return 0
	fi
	if healthy; then
		say "ok : $("$CURL" -fsS --max-time 2 "http://127.0.0.1:$PORT/healthz")"
		return 0
	fi
	say "ÉCHEC : /healthz ne répond pas 200 ; retour à la version précédente (sauvegarde préalable : $backup)"
	if [ "$changed" = 1 ] && [ -e "$bin.prev" ]; then
		cp -p "$bin.prev" "$bin.new" && mv -f "$bin.new" "$bin"
	fi
	if [ -d "$PREFIX/data.prev" ]; then
		rsync -a --checksum --delete "$PREFIX/data.prev/" "$PREFIX/data/"
	fi
	"$SYSTEMCTL" restart "$SERVICE" || true
	if healthy; then
		say "retour arrière : /healthz répond de nouveau"
	else
		say "retour arrière : /healthz ne répond TOUJOURS PAS ; restaurer la base depuis $backup (DEPLOY.md §5)"
	fi
	"$JOURNALCTL" -u "$SERVICE" -n 50 --no-pager || true
	say "sauvegarde prise avant la mise à jour : $backup"
	exit 1
}

# healthy waits up to HEALTH_TIMEOUT seconds for /healthz to answer 200.
healthy() {
	local deadline=$((SECONDS + HEALTH_TIMEOUT))
	until "$CURL" -fsS --max-time 2 "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1; do
		[ "$SECONDS" -ge "$deadline" ] && return 1
		sleep 1
	done
}

# as_user runs a command as RUN_USER, from PREFIX (the relative paths of config.yaml resolve there).
as_user() {
	if [ "$(id -un)" = "$RUN_USER" ]; then
		(cd "$PREFIX" && "$@")
	elif [ "$(id -u)" = 0 ] && command -v runuser >/dev/null 2>&1; then
		(cd "$PREFIX" && runuser -u "$RUN_USER" -- "$@")
	else
		(cd "$PREFIX" && sudo -u "$RUN_USER" -- "$@")
	fi
}

main() {
	local target="" local_mode=0 stage_arg=""
	while [ $# -gt 0 ]; do
		case "$1" in
		--dry-run) DRY=1 ;;
		--local) local_mode=1 ;;
		--apply) stage_arg="$2"; shift ;;
		-h | --help) sed -n '2,20p' "$0"; exit 0 ;;
		-*) echo "install: unknown option $1" >&2; exit 2 ;;
		*) target="$1" ;;
		esac
		shift
	done
	if [ -n "$stage_arg" ]; then
		apply "$stage_arg"
		return
	fi
	if [ "$local_mode" = 0 ] && [ -z "$target" ]; then
		echo "usage: install.sh [--dry-run] [user@]host | --local" >&2
		exit 2
	fi
	local repo
	repo="$(cd "$(dirname "$0")/.." && pwd)"
	if [ "${SKIP_BUILD:-0}" != 1 ]; then
		say "construction du binaire"
		run bash "$repo/deploy/build.sh"
	fi
	local envs
	mapfile -t envs < <(env_args)
	if [ "$local_mode" = 1 ]; then
		if [ "$DRY" = 1 ]; then
			apply "$repo"
		else
			$SUDO env "${envs[@]}" bash "$repo/deploy/install.sh" --apply "$repo"
		fi
		return
	fi
	# root@host needs no sudo (a minimal Debian CT may not have it)
	local rsudo=(sudo)
	case "$target" in root@*) rsudo=() ;; esac
	# a private staging directory on the target (mktemp -d), never a fixed /tmp path
	local stage="/tmp/tmp.XXXXXXXXXX" # dry run: what mktemp -d would give
	if [ "$DRY" = 1 ]; then
		run ssh "$target" mktemp -d
	else
		stage="$(ssh "$target" mktemp -d)"
		[ -n "$stage" ] || { echo "install: mktemp -d failed on $target" >&2; exit 1; }
	fi
	say "copie vers $target:$stage"
	run ssh "$target" "$(quote mkdir -p -- "$stage/bin" "$stage/deploy")"
	run rsync -a --delete "$repo/assets/" "$target:$stage/assets/"
	run rsync -a --checksum --delete "$repo/data/" "$target:$stage/data/"
	run rsync -a "$repo/bin/$BIN_NAME" "$target:$stage/bin/"
	run rsync -a "$repo/config.example.yaml" "$target:$stage/"
	run rsync -a "$repo/deploy/install.sh" "$repo/deploy/650km.service" "$repo/deploy/650km-backup.service" \
		"$repo/deploy/650km-backup.timer" "$target:$stage/deploy/"
	say "installation sur $target"
	# ssh joins its arguments into one shell command: every argument is quoted with printf %q
	local rc=0
	run ssh -t "$target" "$(quote "${rsudo[@]}" env "${envs[@]}" bash "$stage/deploy/install.sh" --apply "$stage")" || rc=$?
	run ssh "$target" "$(quote rm -rf -- "$stage")" || true
	if [ "$DRY" = 1 ]; then
		say "étapes sur la cible :"
		apply "$stage"
	fi
	return "$rc"
}

# quote prints its arguments as one shell command line, each quoted with printf %q.
quote() {
	local out=() a
	for a in "$@"; do out+=("$(printf '%q' "$a")"); done
	printf '%s' "${out[*]}"
}

main "$@"
