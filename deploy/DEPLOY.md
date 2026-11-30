# Déploiement du remake 650km entre amis

> **Depuis le 30/11/2026, l'instance tourne en conteneur Docker sur le LXC docker (CT104, `docker.lan`,
> 192.168.1.149), stack `/opt/stacks/650km`, exposée sur Internet par le `cloudflared` du CT106 (192.168.1.77),
> comme minitroopers : décision du propriétaire, qui remplace l'anti-objectif « jamais exposé ».**
>
> - Image : `bash deploy/docker/build-image.sh` (ici), puis `docker save km650:latest | gzip | ssh root@192.168.1.149 'gunzip | docker load'`
>   et `ssh root@192.168.1.149 'cd /opt/stacks/650km && docker compose up -d'`.
> - Instance : `/opt/stacks/650km/instance/` (`config.yaml` avec `assets: /app/assets`, `data: /app/data`,
>   `secure_cookies: true` ; `650km.db` ; `backups/`), propriété de l'uid 65532 (distroless nonroot).
> - Port `192.168.1.149:28650` ; `650km-fw.service` (copie dans `deploy/docker/`) rejette tout ce qui ne vient pas du CT106.
> - Sauvegarde : le serveur lui-même (`ops.backup`, toutes les 6 h dans `instance/backups/`).
> - L'ancien service systemd du CT109 (ci-dessous) est arrêté et désactivé ; la suite de ce document décrit cet ancien mode.

L'instance tourne dans le conteneur LXC **CT 109** du Proxmox `pve` (192.168.1.75) :

| | |
|---|---|
| Adresse | `192.168.1.165`, port **8650** (`http://192.168.1.165:8650/`) |
| Système | Debian, service systemd `650km` |
| Dossier | `/opt/650km` (utilisateur et groupe `km650`, mode 750) |
| Fichiers de l'instance | `config.yaml` (mot de passe admin), `650km.db` (+ `-wal`, `-shm`), `backups/` |
| Fichiers du déploiement | `650km-linux-amd64` (+ `.prev`), `assets/`, `data/` (+ `data.prev/`) |
| Accès | réseau local ou Tailscale ; **jamais** exposé sur Internet (anti-objectif de la spec §2) |

Rien ici n'est lancé automatiquement : chaque commande est lancée à la main par le propriétaire. Les tests et la CI ne lancent jamais `install.sh`.

## 1. Installer ou mettre à jour : `deploy/install.sh`

Depuis le dépôt, sur le CT lui-même (cas habituel : on développe sur le CT) :

```bash
bash deploy/install.sh --dry-run --local   # affiche les étapes, n'exécute rien
bash deploy/install.sh --local             # sudo demandé pour les étapes système
```

Depuis un autre poste, par ssh (le compte distant a `sudo`, ou utiliser `root@`) :

```bash
bash deploy/install.sh --dry-run killian@192.168.1.165
bash deploy/install.sh killian@192.168.1.165
```

Le script (`set -euo pipefail`, idempotent) :

1. construit le binaire (`deploy/build.sh`, statique, sans CGO, avec la révision git que `/healthz` affiche) ;
2. crée au besoin l'utilisateur `km650` et `/opt/650km/{,backups}` en mode 750 ;
3. **sauvegarde la base avec le binaire en service** (`650km-linux-amd64 -config /opt/650km/config.yaml -backup`, en `km650`), avant tout changement ; si cette sauvegarde échoue, rien n'est modifié ; son nom est rappelé en cas d'échec ;
4. copie `assets/` et `data/` par `rsync --delete`, en excluant `650km.db*`, `config.yaml` et `backups/` ; l'ancien `data/` est gardé dans `data.prev/` ;
5. installe le nouveau binaire en `650km-linux-amd64.new`, garde l'actuel en `650km-linux-amd64.prev` **s'il diffère** (`cmp -s` : une réinstallation à l'identique garde le vrai précédent), puis met le nouveau en place par `mv` ;
6. **ne touche jamais** à un `config.yaml` existant ni à `650km.db` ; si `config.yaml` est absent (installation neuve), il le crée depuis `config.example.yaml` avec un mot de passe admin aléatoire, **affiché une seule fois** ;
7. installe `650km.service`, `650km-backup.service` et `650km-backup.timer`, puis `daemon-reload`, `enable --now 650km 650km-backup.timer` et `restart 650km` ;
8. attend que `curl -fsS localhost:8650/healthz` réponde 200, pendant 15 s au plus. Sinon, il remet `650km-linux-amd64.prev` et `data.prev/`, redémarre le service, **refait le contrôle `/healthz`** et dit s'il répond de nouveau, affiche les 50 dernières lignes de `journalctl -u 650km` et le nom de la sauvegarde prise à l'étape 3, et sort avec le code 1.

Réglages par variables d'environnement (valeurs par défaut = cette instance) : `PREFIX=/opt/650km`, `SYSTEMD_DIR`, `RUN_USER=km650`, `PORT=8650`, `SERVICE=650km`, `HEALTH_TIMEOUT=15`, `SKIP_BUILD=1` (garder `bin/650km-linux-amd64`). En mode ssh, les fichiers transitent par un dossier `mktemp -d` de la cible, supprimé à la fin.

Vérification à blanc, sans rien toucher hors d'un dossier temporaire : `bash deploy/install_test.sh` (syntaxe des scripts, séquence du `--dry-run`, puis trois installations réelles dans `mktemp -d` avec de faux `systemctl`, `journalctl` et `curl` : installation neuve, mise à jour qui garde `config.yaml` et `650km.db`, échec de `/healthz` et retour arrière).

## 2. Premier démarrage

- Installation neuve : se connecter sur `http://192.168.1.165:8650/` avec le login `admin` et le mot de passe affiché par `install.sh`, puis le changer dans `/opt/650km/config.yaml` (`admin.password`) et redémarrer (`systemctl restart 650km` : `admin.*` ne se recharge pas à chaud).
- Instance existante : `config.yaml` est gardé tel quel, avec son mot de passe.
- Créer la première invitation dans `/admin/` (voir §7).

## 3. Mise à jour

- **Code ou données** : relancer `install.sh` (§1). Le retour arrière est automatique si `/healthz` ne répond pas.
- **Données ou config seules**, sans redémarrage :
  - modifier `/opt/650km/data/` ou `/opt/650km/config.yaml`, puis `systemctl reload 650km` **ou** le bouton « Recharger données et config » de `/admin/` ;
  - le rechargement valide tout avant d'échanger : config, contenu (`Validate`), compatibilité avec les états des joueurs (un id retiré du contenu mais encore utilisé est refusé), construction du serveur, contrôle `/healthz`. Au moindre échec, l'ancienne version reste en service et l'erreur complète s'affiche dans l'admin et dans le journal d'audit ;
  - `listen`, `db`, `assets`, `admin.*` et `ops.backup` ne se rechargent pas : l'admin affiche « redémarrage nécessaire pour : … » et garde l'ancienne valeur ;
  - le bouton « Revenir à la version précédente » remet la version d'avant le dernier rechargement, sans relire les fichiers.
- Le calendrier du monde vivant (plan 4) suit la config au prochain **redémarrage** tant que son planificateur n'expose pas de rechargement.

## 4. Sauvegardes

Deux niveaux, tous deux dans le CT, donc embarqués par PBS :

1. **Copies cohérentes de la base** dans `/opt/650km/backups/650km-<AAAAMMJJ-HHMMSS>.db` (heure UTC), par `VACUUM INTO` vers un `.tmp`, contrôle `PRAGMA integrity_check`, puis `rename`. On ne copie jamais `650km.db` à chaud.
   - le serveur en prend une au démarrage si la dernière date de plus de 6 h, puis toutes les 6 h (`ops.backup.every`) ;
   - `650km-backup.timer` en prend une chaque jour à 04:30 (`Persistent=true`), avant le snapshot PBS de la nuit ;
   - bouton « Sauvegarder maintenant » dans `/admin/` (liste des 10 dernières ; aucun téléchargement par le web) ;
   - à la main : `sudo systemctl start 650km-backup.service` ;
   - rotation : les 28 plus récentes sont gardées (`ops.backup.keep`), seuls les fichiers `650km-*.db` du dossier sont supprimés.
2. **Snapshot PBS du CT 109** (job de sauvegarde existant, mode `snapshot`). Grâce au niveau 1, une restauration n'a jamais à faire confiance à une base copiée en plein WAL.
   - Facultatif : `deploy/vzdump-hook.sh` sur `pve` lance `pct exec 109 -- systemctl start 650km-backup.service` à la phase `backup-start` :

     ```bash
     install -m 755 deploy/vzdump-hook.sh /usr/local/bin/vzdump-650km.sh   # sur pve
     echo 'script: /usr/local/bin/vzdump-650km.sh' >> /etc/vzdump.conf
     ```

Vérifier une sauvegarde, **toujours sur une copie**, gardée dans `backups/` (mode 600 : elle contient les empreintes des mots de passe ; jamais dans `/tmp`) :

```bash
cd /opt/650km/backups
sudo install -m 600 -o km650 -g km650 650km-20261128-043000.db verif.db
sudo -u km650 sqlite3 verif.db 'PRAGMA integrity_check'    # doit afficher ok
sudo -u km650 sqlite3 verif.db 'SELECT COUNT(*) FROM users'
sudo rm verif.db
```

Les sauvegardes sont écrites en mode 600, et les deux unités ont `UMask=0027`.

## 5. Restauration

Depuis `backups/` :

```bash
sudo systemctl stop 650km
cd /opt/650km
sudo mv 650km.db 650km.db.avant-restauration        # garder la base actuelle de côté
sudo rm -f 650km.db-wal 650km.db-shm
sudo cp backups/650km-20261128-043000.db 650km.db
sudo chown km650:km650 650km.db && sudo chmod 600 650km.db
sudo systemctl start 650km
curl -fsS localhost:8650/healthz
```

Depuis PBS : restaurer le CT 109 entier (interface de `pve`, Restore), ou seulement un fichier (File Restore du snapshot : prendre `/opt/650km/backups/650km-….db`, puis suivre la procédure ci-dessus). Préférer une copie de `backups/` au `650km.db` du snapshot.

## 6. Surveillance

```bash
curl -fsS localhost:8650/healthz        # {"ok":true,"db":"ok","content":"…","version":"…"} ; 503 si la base ne répond pas
journalctl -u 650km -f                  # une ligne « access: MÉTHODE chemin statut durée uid=N » par requête
systemctl list-timers | grep 650km      # prochaine sauvegarde quotidienne
ls -lt /opt/650km/backups | head
```

`/healthz` ne demande pas de session et ne donne aucune donnée personnelle (ni login, ni nombre de joueurs, ni chemin). Le journal d'accès ne contient ni chaîne de requête, ni corps, ni jeton ; les fichiers statiques n'y apparaissent qu'en erreur.

## 7. Inviter des amis

- `/admin/` → « Créer une invitation », avec une note facultative (« pour Paul ») ; envoyer le code à l'ami, qui s'inscrit sur `http://192.168.1.165:8650/public/inscription.html`.
- Une invitation libre peut être **révoquée** ; une invitation révoquée est refusée comme un code inconnu. Une invitation déjà utilisée ne se révoque pas.
- Toutes les actions de l'admin (invitations, points, corrections de joueur, rechargements, sauvegardes, monde vivant) sont dans `/admin/journal`, en ajout seul.
- Ne jamais publier l'instance : ni redirection de port, ni lien public. Les amis passent par le réseau local ou Tailscale.

## 8. Accès

- Réseau local : `http://192.168.1.165:8650/`.
- À distance : Tailscale (client dans le CT ou subnet router), sans exposer le port.
- Reverse proxy HTTPS (facultatif) : mettre `secure_cookies: true` dans `config.yaml`. Le jeu envoie `X-Frame-Options: SAMEORIGIN` et `Content-Security-Policy: frame-ancestors 'self'` ; le proxy ne doit pas les retirer.

## Annexe A : installation manuelle (méthode d'origine)

C'est la méthode suivie pour la première installation du CT 109 ; `install.sh` fait la même chose. Elle reste utile pour une machine neuve sans le dépôt.

```bash
# poste de dev
bash deploy/build.sh
# dans le CT
apt update && apt install -y curl rsync sqlite3
useradd --system --home-dir /opt/650km --shell /usr/sbin/nologin km650
install -d -o km650 -g km650 -m 750 /opt/650km /opt/650km/backups
# copier bin/650km-linux-amd64, assets/, data/ et config.yaml (depuis config.example.yaml, admin.login et
# admin.password changés) dans /opt/650km, deploy/650km*.service et deploy/650km-backup.timer dans /etc/systemd/system
chown -R km650:km650 /opt/650km
chmod 755 /opt/650km/650km-linux-amd64
chmod 640 /opt/650km/config.yaml
systemctl daemon-reload
systemctl enable --now 650km 650km-backup.timer
```

Création d'un CT neuf sur `pve` : `pct create <CTID> <stockage>:vztmpl/<modèle Debian> --hostname km650 --unprivileged 1 --cores 1 --memory 512 --swap 256 --rootfs <stockage>:4 --net0 name=eth0,bridge=vmbr0,ip=dhcp --onboot 1`. Le jeu n'a besoin que d'un port TCP et d'environ 100 Mo plus la base.

## Annexe B : vérification par le propriétaire après un déploiement

1. `bash deploy/install.sh --local` (ou par ssh) se termine par `ok : {"ok":true,…}`.
2. `curl -fsS localhost:8650/healthz` répond 200.
3. Créer une invitation dans `/admin/`, puis la révoquer.
4. `sudo systemctl reload 650km`, puis vérifier dans `/admin/journal` une ligne `reload` avec `"ok":true`.
5. `systemctl list-timers | grep 650km` montre la prochaine sauvegarde.
6. Restauration à blanc : vérifier la dernière sauvegarde selon §4 (copie `install -m 600` dans `backups/`, `PRAGMA integrity_check`, suppression).
