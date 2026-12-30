# 650km — remake de préservation

Remake fidèle de **650km : perdu dans l'océan** (Omegames, 2006-2019), jeu de survie multijoueur par navigateur, pour l'héberger soi-même entre amis et le préserver durablement.

## Principe

- **Fidèle à la V2** : mêmes écrans, mêmes URL (`/public/…`, `/jeu/…`, `/media/7/…`), images et SWF d'origine joués par [Ruffle](https://ruffle.rs).
- **Serveur léger** : un binaire Go sans dépendances + un fichier SQLite. Le temps de jeu est calculé à la demande (jauges, énergie, coma, péremption), en temps réel comme l'original.
- **Contenu en données** : îles, terrains, objets, recettes, niveaux… dans `data/*.yaml`, extraits du wiki. Chaque valeur indique sa source (`retro`, `wiki`, `forum` ou `guess`) ; les estimations sont listées dans `docs/fidelity.md`.

**État** : version 1.11 (la 1.0 est le remake fidèle), avec les mises à jour du rétro officiel jusqu'au 30/12/2026 (montagne de la fidélité, coma, trocs, billes de plomb…). Le journal est dans [`CHANGELOG.md`](CHANGELOG.md) et sur la page News du jeu ; les écarts connus, dans [`data/CHANGES.md`](data/CHANGES.md).

- **Jouable** : inscription sur invitation, îles de la V2, ramassage, survie, campement, fabrication, niveaux, aptitudes ; chasse, pièges, pêche et maladies ; boutique à monnaie fictive ; social (messagerie, amis, survivants, trocs, profil, options, pause) ; pages recalées sur la capture du rétro de novembre 2026.
- **Monde vivant** (plan 4), sans état propre (calculé à la demande depuis la date, une graine fixe et les dérogations de l'admin) : mini-événements et micro-événements, Pirogue de Haka et points d'aventure, ruines du dimanche et leurs labyrinthes, quêtes permanentes, tickets à gratter et stèle des aventuriers, île de Nowel (Grinch, Arbre de Nowel), Réveil des Anciens et Journal des Anciens.
- **À venir** : écrans d'admin du monde (plan 5 : événements, ruines, Haka, Nowel), quêtes temporaires des événements datés, temple des devs de Namoha.
- **Hors périmètre** : tir aux lapins et son classement, ruines du mercredi de l'île partenaire, météo.

## Démarrer

Sous Windows (Git Bash), rien n'est installé sur le système :

```sh
bash scripts/setup-go.sh               # Go portable dans .tools/go
cp config.example.yaml config.yaml     # puis définir admin.login / admin.password
.tools/go/bin/go run ./cmd/server -config config.yaml
```

Ouvrir <http://localhost:8650>, se connecter avec le compte admin, puis créer des invitations sur `/admin/`.

Tests : `.tools/go/bin/go test ./...`

## Déployer

`bash deploy/build.sh` produit le binaire Linux statique ; le guide pour un conteneur LXC Proxmox est dans [`deploy/DEPLOY.md`](deploy/DEPLOY.md).

`bash deploy/install.sh --local` (ou `[user@]192.168.1.165`) installe ou met à jour l'instance du CT 109 sans toucher `config.yaml` ni `650km.db`, avec retour arrière si `/healthz` ne répond pas ; sauvegardes et restauration dans [`deploy/DEPLOY.md`](deploy/DEPLOY.md).

## Organisation

| Dossier | Contenu |
|---|---|
| `cmd/` | `server`, `extract-wiki` (wiki → `data/`), `fidelity` (rapport des estimations et écarts avec le rétro), `pagediff` (structure des pages contre les captures) |
| `internal/` | `game` (règles), `content` (modèle + validation), `store` (SQLite), `web` (HTTP), `extract`, `wikitext`, `config` |
| `data/` | contenu du jeu en YAML (+ `CHANGES.md`, `extract-log.md`) |
| `assets/` | fichiers servis tels quels (media, Ruffle, images du wiki) |
| `sources/` | archive brute : site, wiki, SWF décompilés, Wayback, scripts de récupération |
| `docs/` | conception, plans, rapport de fidélité |
