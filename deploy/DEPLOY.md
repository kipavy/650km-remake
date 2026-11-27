# Déploiement du remake 650km sur Proxmox (LXC Debian)

Ce guide décrit un déploiement dans un conteneur LXC non privilégié sur `pve` (192.168.1.75).
Rien ici n'est exécuté automatiquement : chaque commande est à lancer par le propriétaire.
Les valeurs entre chevrons (`<CTID>`, `<STORAGE>`, `<TEMPLATE>`) sont à adapter.

## 1. Construire le binaire (poste de dev)

```bash
bash deploy/build.sh        # produit bin/650km-linux-amd64 (statique, sans CGO)
```

## 2. Créer le LXC sur pve

Depuis un shell sur pve (ou l'interface web) :

```bash
pveam update && pveam available --section system | grep debian
pveam download <TEMPLATE_STORAGE> <TEMPLATE>      # ex. debian-12-standard_..._amd64.tar.zst

pct create <CTID> <TEMPLATE_STORAGE>:vztmpl/<TEMPLATE> \
  --hostname km650 \
  --unprivileged 1 \
  --cores 1 --memory 512 --swap 256 \
  --rootfs <STORAGE>:4 \
  --net0 name=eth0,bridge=vmbr0,ip=dhcp \
  --features nesting=0 \
  --onboot 1
pct start <CTID>
pct enter <CTID>
```

Le jeu n'a besoin que d'un seul port TCP (8650 par défaut) et d'environ 100 Mo de disque pour les fichiers (binaire ~15 Mo, `assets/` ~55 Mo, `data/` < 1 Mo), plus la base SQLite.

## 3. Préparer l'utilisateur et le répertoire (dans le LXC)

```bash
apt update && apt install -y curl rsync
useradd --system --home-dir /opt/650km --shell /usr/sbin/nologin km650
install -d -o km650 -g km650 -m 750 /opt/650km
```

## 4. Copier les fichiers (depuis le poste de dev)

Partir de `config.example.yaml`, copié en `config.yaml` puis édité : changer **impérativement** `admin.login` et `admin.password`. Le serveur refuse de démarrer si `admin.login` est déjà le nom d'un compte joueur, et signale au démarrage un mot de passe resté à `change-me`.

```bash
cp config.example.yaml config.yaml    # éditer admin.login / admin.password

scp bin/650km-linux-amd64 config.yaml root@<IP_LXC>:/opt/650km/
rsync -av assets/ root@<IP_LXC>:/opt/650km/assets/
rsync -av data/   root@<IP_LXC>:/opt/650km/data/
scp deploy/650km.service root@<IP_LXC>:/etc/systemd/system/650km.service
```

(Sans accès SSH root dans le LXC : `pct push <CTID> <fichier> <chemin>` depuis pve, ou copier vers un utilisateur puis déplacer.)

Dans le LXC, régler les permissions :

```bash
chown -R km650:km650 /opt/650km
chmod 755 /opt/650km/650km-linux-amd64
chmod 640 /opt/650km/config.yaml     # contient le mot de passe admin
```

Le répertoire `/opt/650km` doit être inscriptible par `km650` : c'est là que SQLite crée `650km.db` (plus ses fichiers `-wal` / `-shm`). L'unité systemd autorise l'écriture uniquement dans `/opt/650km` (`ProtectSystem=strict`, `ReadWritePaths=/opt/650km`).

## 5. Installer et activer le service

```bash
systemctl daemon-reload
systemctl enable --now 650km
systemctl status 650km
journalctl -u 650km -e
curl -s localhost:8650/public/accueil.html | head
```

La page d'accueil doit contenir le formulaire de connexion (`j_username`).

## 6. Premier démarrage

1. Ouvrir `http://<IP_LXC>:8650/` et se connecter avec le login/mot de passe admin du `config.yaml`.
2. Aller sur `/admin/` pour créer des invitations ; les envoyer aux joueurs.

## 7. Sauvegardes (PBS)

Ajouter le CT au job de sauvegarde Proxmox Backup Server : Datacenter > Backup > job existant > cocher le CT `<CTID>`, ou :

```bash
vzdump <CTID> --storage <PBS_STORAGE> --mode snapshot
```

La base SQLite (`/opt/650km/650km.db`) est dans le rootfs du CT, donc couverte par la sauvegarde. Un snapshot à chaud est cohérent grâce au mode WAL ; en cas de doute, prendre la sauvegarde pendant une période creuse.

## 8. Accès

- Réseau local : `http://<IP_LXC>:8650/`.
- À distance : Tailscale (installer le client dans le LXC ou utiliser le subnet router déjà en place), sans exposer le port sur Internet.
- Reverse proxy (optionnel) : par exemple Caddy ou nginx devant `localhost:8650` pour du HTTPS ; à ne faire que si le jeu doit être public.
  - Derrière un proxy HTTPS, mettre `secure_cookies: true` dans `config.yaml` : les cookies de session (`JSESSIONID`) et de message (`flash`) portent alors l'attribut `Secure`, même si le jeu reçoit du HTTP en clair du proxy. Laisser `false` (défaut) en HTTP direct, sinon le navigateur ne renvoie pas les cookies.
  - Le jeu envoie `X-Frame-Options: SAMEORIGIN` et `Content-Security-Policy: frame-ancestors 'self'` sur ses pages ; le proxy ne doit pas les retirer.

## 9. Mise à jour

```bash
# poste de dev
git pull && bash deploy/build.sh
scp bin/650km-linux-amd64 root@<IP_LXC>:/opt/650km/650km-linux-amd64.new
rsync -av assets/ root@<IP_LXC>:/opt/650km/assets/   # seulement si assets/ a changé
rsync -av data/   root@<IP_LXC>:/opt/650km/data/     # seulement si data/ a changé

# dans le LXC
mv /opt/650km/650km-linux-amd64.new /opt/650km/650km-linux-amd64
chown km650:km650 /opt/650km/650km-linux-amd64 && chmod 755 /opt/650km/650km-linux-amd64
systemctl restart 650km
```

Ne jamais écraser `config.yaml` ni `650km.db` lors d'une mise à jour.

## 10. Où sont les données

- La base SQLite est `/opt/650km/650km.db` (clé `db` du `config.yaml`, relative au `WorkingDirectory`).
- Elle contient les comptes et les parties des joueurs : elle ne doit **jamais** être commitée dans git (ni le `config.yaml` réel).
- Pour une copie manuelle : `systemctl stop 650km`, copier `650km.db*`, `systemctl start 650km`.
