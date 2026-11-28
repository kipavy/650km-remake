# Registre d'exécution du plan 5 (admin, finitions, audit)

Branche `plan5-admin`, partie de `main` à `2ffef43` (plan 3b + socle commun). Go 1.27.4 (`/usr/local/go/bin`).

## Règles du socle appliquées

- Migrations : `internal/store/schema_admin.go`, `store.register("5-NNN-nom", sql)`. `db.go` et `migrate()` ne sont pas modifiés (le plan parlait de `admin_schema.go` et d'une ligne dans `migrate()` : remplacé par la règle du socle).
- Routes : `internal/web/admin_routes.go`, `init()` qui ajoute un groupe à `routeGroups`, motifs exacts, toujours `s.handle`. `routes()` ne reçoit pas de ligne `s.adminRoutes()` : les trois routes `/admin/*` existantes en sont **retirées** (seule modification de `server.go` en Task 1).
- Gabarits : les sous-blocs de l'admin s'appellent `bloc_admin_*.tmpl` (et non `admin_*.tmpl` comme écrit au plan : un `admin_*.tmpl` serait découvert comme une page). Les pages neuves (`admin_joueur`, `admin_journal`) sont des pages qui définissent `content`.

## Tâches

### Task 1 : révocation des invitations et journal d'audit

- Migrations `5-001-invites_note_revoked` (colonnes `note`, `revoked_at` de `invites`) et `5-002-admin_audit` (table + index `target_id`).
- `store.CreateInviteNote(by, note)` (note ≤ 60 caractères, `ErrNoteTooLong`) écrit l'invitation **et** la ligne d'audit `invite.create` dans la même transaction. `store.CreateInvite(by)` est **conservée telle quelle** (sans audit) : elle est appelée par une dizaine de tests et par les plans 3 et 4 ; changer sa signature aurait créé des conflits inutiles. Écart de nom assumé avec le plan (`CreateInvite(by, note)`).
- `store.RevokeInvite(code, by)` : `UPDATE … WHERE used_by IS NULL AND revoked_at IS NULL`, 0 ligne → `ErrInviteInvalid`, audit `invite.revoke` dans la même transaction.
- `Register` : seul changement, `AND revoked_at IS NULL` dans la requête ; le message d'inscription est celui d'un code inconnu (testé : réponses identiques).
- `store.Audit`, `store.ListAudit(target, limit)` dans `internal/store/admin_audit.go` (ajout seul : aucune fonction de mise à jour ou de suppression).

### Task 2 : consultation et correction d'un joueur

- `game.Correction` / `game.Apply` (`internal/game/correct.go`) : travaille sur un clone, refus `ErrRefused` en français, état intact. Une correction sans aucun changement est refusée (« Aucune correction demandée. »), ce qui évite des lignes d'audit vides. La case accepte `B3` ou `B-3`. Mettre un objet à 0 le retire aussi des emplacements d'équipement.
- `store.CorrectPlayer(uid, adminID, motif, c, cfg, now, fn)` est dans `internal/store/admin_correct.go` (et non `admin_audit.go`) ; il prend en plus le contenu et la config, nécessaires à `Repair` et `Advance`. Il reprend la lecture/écriture de `WithPlayer` dans sa propre transaction pour y joindre l'audit : `players.go` n'est pas modifié.
- « `LastUpdate = now` » du plan : `State` n'a pas de champ `LastUpdate` ; le test vérifie `LastHour` (horloge des jauges) et `updated_at`.
- Pages `admin_joueur.tmpl` et `admin_journal.tmpl` (pages) ; le tableau d'audit est le fragment partagé `bloc_admin_audit.tmpl`.
- `adminPoints` écrit `shop.grant` (hors transaction du don : une ligne d'audit ajoutée, comme prévu).

### Task 3 : rechargement à chaud validé, avec retour arrière

- `/healthz` (`internal/web/health.go`) est écrit **dès cette tâche** : le rechargement en a besoin pour sa requête de contrôle. `TestHealthz` est donc livré ici ; la Task 5 ne fait que le compléter.
- `server.go` : un seul champ ajouté à `server` (`adm adminOptions`), qui porte le `Reloader` et, en Task 4, le `World`. Les options `WithReloader`/`WithWorld` sont dans les fichiers `admin_*.go`. Le champ ne s'appelle pas `admin` : la méthode `(*server).admin` existe déjà.
- `store.CheckStates(next, cur)` prend aussi le contenu **en service** : seul un id que le contenu actuel connaît et que le nouveau retire bloque le rechargement. Sans cela, un id déjà orphelin en production (inventaire ancien) bloquerait tout rechargement pour toujours. Les états illisibles sont ignorés. Liste des 10 premiers ids avec le nombre de joueurs.
- `game.ReferencedIDs` (`internal/game/refs.go`) : objets (inventaire, équipement, usure, pièges, bonus), îles (position, départ, campement, pièges), aptitudes, maladie, animaux tués. **À compléter au rebase** pour les champs d'id ajoutés à `State` par les plans 3 et 4.
- Avertissements « redémarrage nécessaire » : `Reload()` réussit, les clés `listen`, `db`, `assets`, `admin.login`, `admin.password` gardent leur ancienne valeur, et `Info().Warnings` les nomme (affichées dans l'admin et journalisées).
- L'erreur complète d'un rechargement refusé est affichée sur la page d'admin (`Info().LastError`) et dans le journal d'audit ; le message flash est tronqué à 300 octets (un cookie ne peut pas porter une longue erreur).
- `ExecReload=/bin/kill -HUP $MAINPID` ajouté à `deploy/650km.service`. SIGHUP → `reloadAudited` (ligne d'audit `reload`, `admin_id = 0`).
- Planificateur du plan 4 : pas encore fusionné, pas de `Reconfigure` à appeler ; noté dans `DEPLOY.md` (Task 8).
- **Réserve** : `TestReloadConcurrentRequests` n'a pas pu tourner avec `-race` (pas de compilateur C sur ce LXC, `-race` exige cgo). Il tourne sans `-race` dans la suite normale.

### Task 4 : commandes du monde vivant (événements, ruines)

- Vérification au début de la tâche : `git log main -- internal/world internal/game` ne montre aucun commit du plan 4. Le plan 4 **n'est pas fusionné** : seuls l'interface `web.World` et le stub `noWorld` sont livrés (`internal/web/world.go`).
- **Reste à faire au merge du plan 4** : écrire `cmd/server/world.go`, adaptateur fin du moteur vers `web.World`, le passer par `web.WithWorld(...)` dans `newLiveHandler(..., opts)` de `cmd/server/main.go`, et ajouter `TestWorldAdapter`. La programmation d'un événement passera par `store.PutWorldOverride` (table `world_overrides`, migration `4a-001-world_overrides`), que le plan 5 **ne crée pas**.
- Le bloc Monde est le fragment `bloc_admin_monde.tmpl` (et non `admin_monde.tmpl`, qui serait une page). Routes : `POST /admin/monde/evenement`, `POST /admin/monde/programmer` (route propre pour « Programmer », le plan ne la nommait pas), `POST /admin/monde/ruines`.
- Audit : une ligne par appel du moteur, réussi ou non (`ok`, `erreur`). Les refus du formulaire (id absent de `Events()`, date passée ou mal formée) et le stub n'appellent pas le moteur et n'écrivent pas d'audit.
- `gofmt` de `cmd/server/reload.go` et `admin_reload_test.go` (oubli de la Task 3) inclus dans ce commit.

### Task 5 : sauvegarde VACUUM INTO, /healthz, journal d'accès

- `store.Backup(dir, now)` : `VACUUM INTO ?` (chemin en **paramètre lié**, jamais interpolé), vers `<dir>/650km-<YYYYMMDD-HHMMSS>.db.tmp` (heure UTC), `fsync`, `PRAGMA integrity_check` sur la copie ouverte en lecture seule, puis `rename` et `fsync` du dossier. La base vive est trouvée par `PRAGMA database_list` (pas de champ ajouté à `Store`, `db.go` intact) ; une destination égale à la base vive ou à ses `-wal`/`-shm` est refusée ; une sauvegarde existante n'est jamais écrasée. Le contrôle d'intégrité se fait **avant** le `rename` (une copie abîmée ne prend jamais le nom final).
- `store.Rotate(dir, keep)` et `store.ListBackups(dir, limit)` : ne voient que `^650km-\d{8}-\d{6}\.db$`, et la rotation saute la base vive.
- Config : `internal/config/ops.go` (`OpsConfig`, `rawOps`, `applyOps`). En plus du champ `Ops rawOps` en dernier dans `rawConfig`, `Config` gagne un champ `Ops` (en dernier), `Default()` une ligne, et `Load` un appel `applyOps` avant le `return`. Bloc `ops:` en fin de `config.example.yaml`. `ops.backup` n'est pas rechargeable à chaud (ajouté aux avertissements « redémarrage nécessaire ») ; `ops.log.access` l'est.
- Journal d'accès (`internal/web/accesslog.go`) : `access: MÉTHODE chemin-échappé statut durée uid=N`. Le chemin est `EscapedPath()` (pas de chaîne de requête, pas de retour à la ligne injectable). Pour connaître l'uid sans relire la session, `requireUser` (`auth.go`) gagne **une ligne** `noteUID(r, sess.UserID)`. `server.go` : `ServeHTTP` appelle `s.serveLogged` (une ligne).
- Admin : « Sauvegarder maintenant » (`POST /admin/sauvegarde`), liste des 10 dernières (nom, taille, date ; le chemin du dossier n'est pas affiché), audit `backup`, aucun téléchargement.
- `cmd/server` : `run(args)` prend désormais ses arguments (un `FlagSet`) pour être testable ; option `-backup` (sauvegarde + rotation puis sortie, sans charger le contenu ni ouvrir de port) ; `backupLoop` dans `cmd/server/backup.go`. Les sauvegardes de la boucle et de `-backup` ne sont pas auditées (seul le bouton l'est) : elles sont journalisées dans journald.
- `TestBackupFlag` (prévu en Task 8) est livré ici, avec l'option.
- `.gitignore` : `backups/`.

### Task 6 : guess par champ et écarts avec les relevés du rétro

- `files()` parcourt par réflexion **les maps et les tranches** de `content.Content` dont les éléments ont un champ `Source` (identifiant : clé de la map, sinon `ID`, `Item`, ou « level N »). Effet visible : la boutique (`Shop`, 15 entrées dont 12 `guess`) entre dans le rapport. `TestFilesCoversAllContentMaps` échoue si un plan ajoute à `Content` une map ou une tranche sans `Source`.
- Clés `guess` de la config : analyse ligne à ligne de `config.example.yaml` ; une clé est estimée si son commentaire **ou celui d'un bloc parent** contient le mot `guess` (ou `guesses`, ce qui inclut les blocs `fishing:` et `shop:` marqués « (guesses) »). Seules les feuilles sont listées (`decay.faim`, `traps.yield_max.collet`…). La valeur effective vient du fichier `-config` s'il fixe la clé, sinon de l'exemple (qui vaut les défauts, `TestLoadExampleIsDefault`) : aucune table écrite à la main. Les lignes manuelles hors config de l'ancien rapport (gain « campement », renommage de la vieille épave, `ceuillir_des_fruits`) disparaissent avec la liste.
- `sources/retro/releves.yaml` : 21 relevés (plages de tôle, tissu, fruits, feuilles, bois ; coûts d'énergie de 8 actions ; déplacement 2 % ; coma 1 h, réveil 50, énergie par palier de 30, thé 50 ; « 1 tissu » / « 5 unités de tissu »). Résultat : 21 ✓, 0 ✗.
- Contrôle `message` : `web.GainText(qty, nom)` (nouveau fichier `internal/web/gain_text.go`) exécute le vrai fragment `bloc_resultat` ; il met le nom en minuscules comme `gain()` d'`ajax.go` (règle dupliquée, signalée en commentaire). `cmd/fidelity` importe donc `internal/web`.
- `game.QuantityRange(cfg, act)` (nouveau fichier `internal/game/ranges.go`) : plage à 0 aptitude, même règle que `gatherQuantity`.
- `-log` : lit les lignes `{action, gain, energy_before, energy_after}` ; l'action est reconnue par id ou par nom. **Réserve** : `deploy/joueur/joueur.mjs` n'écrit pas encore ces champs (il journalise le texte de résultat) ; l'import est prêt, le joueur autonome devra les ajouter (hors périmètre : le plan 5 ne modifie pas `deploy/joueur/`).
- `-strict` : code 1 si un relevé est ✗. `TestFidelityDocUpToDate` compare `docs/fidelity.md` à la sortie sur `data/` et `config.example.yaml`.

### Task 7 : diff de structure des pages et relecture visuelle

- Dépendance : `golang.org/x/net v0.62.0` (version **déjà sélectionnée** dans le graphe par `x/crypto v0.59.0` ; une version plus ancienne aurait rétrogradé `x/crypto`). Seul `cmd/pagediff` l'importe : `go list -deps ./cmd/server` ne montre que les paquets `vendor/golang.org/x/net/...` de la bibliothèque standard.
- Décodage ISO-8859-15 écrit à la main (8 octets diffèrent de Latin-1) : pas de `golang.org/x/text`.
- Exclusions §19 de `pages.yaml` : `li.patreon-badge`, `#npi-patreon-trouve`, `#cadre-droite` (le cadre NPI entier : `#cadre-haut`, `#cadre-contenu`, `#cadre-bas` sont dedans), `#ile-npi`, `#decor-npi`, `#footer` (pied Dekronia) et `#avert-wiki` (avertissement wiki signé Dekronia, §19 « Identité de l'éditeur »).
- **Ajout au plan** : une liste `admis:` d'ids de la capture absents par décision sourcée hors §19, retirés du score et listés en tête du rapport : `mma1` (News, §21.13) et `banniereobj` (bannière SWF absente des assets, §21.14, remplacée par `img#banniereimg`). Sans eux, `jouer` vaut 105/107 et non 1.0.
- Résultat : les 12 pages marquées `seuil: 1.0` (jouer, coma, objectifs, 7 inventaires, aptitudes, fabrication) valent 1.00 ; campement et boutique, informatives, aussi. Les écarts restants sont dans le détail (ids en plus chez nous, comptes d'éléments sans id : mini-carte, `#environnement > object`, `#npi-bq` de la boutique).
- `TestPagediffNoPersonalData` lit le login du compte capturé **dans la capture, au moment du test** (rien n'est écrit dans le dépôt), cherche toute adresse e-mail, et lit `cmd/pagediff/testdata/forbidden.txt` s'il existe (ignoré par git). Il vérifie aussi que `docs/pagediff.md` est à jour.
- Ids de `TestJouerMarkupMatchesCapture` recopiés dans `pagediff_test.go` (le test du paquet `web` n'est pas importable).
- `-seed <db>` (`-state capture|coma|campement`) crée une base neuve avec le joueur de la fixture (`Relecture` / `relecture`), pour une instance locale.
- `scripts/relecture.mjs` : sert les captures par un petit serveur HTTP local (et non en `file://` : les chemins absolus `/media/…` des captures ne se résolvent pas en `file://`), réécrit les URL absolues du rétro vers `assets/` et **bloque toute autre origine**. `node --check` passe.
- **Réserve (Task 7)** : la première relecture `docs/screenshots/relecture-2026-11-28/` **n'a pas été générée** : aucun navigateur sur ce LXC hors du Chromium du joueur autonome (`km650-chromium`), qui porte la session du compte réel et ne doit pas servir à cela. À lancer par le propriétaire selon `docs/relecture-visuelle.md`.

### Task 8 : installation sur le LXC, sauvegarde PBS, guide à jour

- L'instance réelle (CT 109, `192.168.1.165`, `/opt/650km`, utilisateur `km650`, port 8650, unité `650km` installée à la main selon l'ancien `DEPLOY.md`) n'a **pas été touchée** : ni `/opt/650km`, ni systemd. `install.sh` correspond à cette installation (mêmes chemins, même unité, même `-config /opt/650km/config.yaml`).
- `deploy/install.sh` : deux modes, `[user@]hôte` (ssh + `sudo`, sans `sudo` pour `root@`) et `--local` (le CT sert aussi de poste de dev). Les fichiers passent par un dossier de transit (`STAGE_REMOTE`), puis `install.sh --apply <transit>` fait les étapes système. Chemins et commandes paramétrables par l'environnement (`PREFIX`, `SYSTEMD_DIR`, `RUN_USER`, `PORT`, `SYSTEMCTL`, `JOURNALCTL`, `CURL`, `SUDO`, `HEALTH_TIMEOUT`, `SKIP_BUILD`).
- Écarts au plan : le retour arrière remet aussi `data/` (copie `data.prev/` prise avant la mise à jour), pas seulement le binaire ; `data/` est copié avec `--checksum` (un fichier modifié dans la même seconde avec la même taille serait sinon ignoré, vu dans le test). `config.yaml` est créé par lien dur depuis un `.tmp` (jamais d'écrasement, même en cas de course).
- `deploy/install_test.sh` : `bash -n` des scripts ; `--dry-run 192.168.1.165` avec des gardes `ssh`/`rsync`/`systemctl`/`curl`/`useradd` qui font échouer le test si une commande est réellement lancée ; séquence attendue ; aucune ligne qui écrase `config.yaml` ou `650km.db` ; puis trois installations réelles dans `mktemp -d` (faux `systemctl`, `journalctl`, `curl`) : neuve (mot de passe aléatoire affiché, `config.yaml` en 640), mise à jour (garde `config.yaml`, `650km.db`, `-wal`, `backups/`, garde v1 en `.prev`), échec de `/healthz` (retour à v2 et à ses données, journal, code 1). Résultat : `install_test: ok`.
- `deploy/build.sh` : trouve Go dans `.tools/go/bin`, sinon dans le `PATH`, sinon `/usr/local/go/bin` (le CT n'a pas `.tools`).
- Unités : `650km.service` (`ExecReload`, `TimeoutStopSec=20`, `ReadWritePaths=/opt/650km` inchangé), `650km-backup.service` (oneshot, `-backup`, même confinement), `650km-backup.timer` (04:30, `Persistent=true`). `deploy/vzdump-hook.sh` lance `pct exec 109 -- systemctl start 650km-backup.service` (l'unité donne le bon utilisateur et le bon dossier de travail ; un `pct exec` direct du binaire aurait résolu `650km.db` depuis `/`).
- `TestServiceUnitHasReload` dans `cmd/server/deploy_test.go` (vérifie aussi l'unité de sauvegarde et le minuteur) ; `TestBackupFlag` est livré en Task 5.
- Essai du binaire construit (`deploy/build.sh`) dans un dossier temporaire, port 18650 : `/healthz` 200 avec la révision, page d'accueil 200, `SIGHUP` → `reload ok`, sauvegarde au démarrage, `-backup` → un second fichier.
- `README.md` : une ligne dans « Déployer » et `pagediff` ajouté à la ligne `cmd/` du tableau « Organisation ».
- Vérification manuelle sur 192.168.1.165 (Annexe B de `DEPLOY.md`) : **à faire par le propriétaire**.

## Fichiers partagés modifiés hors des fichiers neufs du plan

- `internal/web/server.go` : les 3 routes `/admin/*` retirées de `routes()` (déplacées dans `admin_routes.go`), un champ `adm adminOptions` dans `server`, `ServeHTTP` appelle `s.serveLogged`.
- `internal/web/auth.go` : une ligne `noteUID(r, sess.UserID)` dans `requireUser` (uid du journal d'accès). Non annoncé par le plan.
- `internal/web/admin.go`, `templates/admin.tmpl` : possédés par le plan 5.
- `internal/store/users.go` : `AND revoked_at IS NULL` dans `Register` ; `internal/store/admin.go` : `Note`, `RevokedAt` dans `Invite` et `ListInvites`.
- `internal/config/config.go` (champ `Ops` et une ligne de `Default()`), `internal/config/load.go` (champ `Ops rawOps` et un appel `applyOps`), `config.example.yaml` (bloc `ops:` en fin).
- `cmd/server/main.go` : `run(args)` avec un `FlagSet`, option `-backup`, montage par `newLiveHandler`, `SIGHUP`, `go backupLoop`.
- `cmd/fidelity/main.go` réécrit, `docs/fidelity.md` régénéré.
- `go.mod`/`go.sum` : `golang.org/x/net v0.62.0`.
- `.gitignore` : `backups/`, `cmd/pagediff/testdata/forbidden.txt`.
- `README.md` : deux lignes.
- `deploy/` (hors `deploy/joueur/`, non modifié).

## Réserves

1. ~~Plan 4 non fusionné~~ : réglé après l'intégration de `main` (voir plus bas). Les pages sociales du plan 3 ne sont pas encore dans `cmd/pagediff/pages.yaml`.
2. `-race` impossible sur ce LXC (pas de cgo) : `TestReloadConcurrentRequests` tourne sans le détecteur.
3. Relecture visuelle : script et procédure livrés, première relecture non générée (pas de navigateur utilisable).
4. `-log` de `cmd/fidelity` prêt, mais le joueur autonome n'écrit pas encore `gain`/`energy_before`/`energy_after`.
5. Vérification manuelle du déploiement réel à faire par le propriétaire.

## Retours de revue (commit `fix: retours de revue du plan 5`)

1. `Revert()` vérifie `CheckStates(prev.c, cur.c)` avant l'échange (`TestReloadRevertRefusesOrphanIDs`).
2. `install.sh` sauvegarde la base avec le binaire **en service** (`as_user <bin> -config … -backup`, en `km650` par `runuser`/`sudo -u`) avant tout changement ; un échec arrête tout ; le nom est rappelé en cas d'échec et de retour arrière.
3. Mode ssh : dossier de transit `mktemp -d` sur la cible, supprimé à la fin ; commandes distantes citées par `printf %q`.
4. `.prev` n'est remplacé que si le binaire diffère (`cmp -s`) ; le retour arrière ne remet `.prev` que si le binaire a changé ; `/healthz` est recontrôlé après le retour arrière.
5. Sauvegardes en 0600 (`os.Chmod` avant `rename`), `UMask=0027` dans les deux unités, vérification de `DEPLOY.md` par `install -m 600` dans `backups/`.
6. URI du contrôle d'intégrité construite par `url.URL` (test avec `?` et `#` dans le chemin).
7. Migration `5-003-admin_audit_append_only` : triggers `BEFORE UPDATE`/`BEFORE DELETE` → `RAISE(ABORT, 'append-only')` (`TestAuditAppendOnly`).
8. `game.MaxCorrectQty = 9999`.
9. `store.GrantShopPointsAudited` : don et ligne `shop.grant` dans la même transaction (helper `withPlayerAudited`, partagé avec `CorrectPlayer`) ; le don à tous garde une ligne d'audit globale.
10. `ContentHash` ne garde que le hash courant et le précédent ; `signal.Notify(SIGHUP)` en tête de `run` ; `/healthz` garde la révision.

## Intégration de `main` (0b8f7b8) et monde vivant

- Deux fusions : `28b17e8` (main en `00a06f0` : 3 social, 4a, 4c ; conflits réglés), puis `957c1cb` (main en `0b8f7b8` : 4b, sans conflit).
  - `internal/config/load.go` : les champs du monde (`World`, `Events`, `Haka`, `Ruins`, `Tickets`, `Nowel`, `Ancients`) et `Ops rawOps`, avec `applyWorld` et `applyOps`.
  - `cmd/fidelity/main.go` : version générée depuis les marqueurs `guess` gardée ; `energy.tick` (désormais `retro`) n'est plus attendu par `TestConfigGuessKeysParsed`, et le test vérifie qu'il n'est plus listé.
  - `docs/fidelity.md` et `docs/pagediff.md` régénérés.
  - Collision de nom en test : le `flashText` de `social_helpers_test.go` (plan 3) ; le mien devient `adminFlashText`.
- `cmd/server/world.go` : `worldAdapter` implémente `web.World` sur le moteur de `main`. Les commandes écrivent des overrides (`store.PutWorldOverride`), et `game.WorldAt` les lit par `cfg.World.OverridesAt` (branché sur `store.WorldOverrides`). Un adaptateur par version du handler : `liveHandler.build` passe `web.WithWorld(newWorldAdapter(st, c, cfg))`.
  - Durées choisies pour l'admin (guess) : événement de week-end 72 h (vendredi 12:00 → lundi 12:00), micro-événement `events.micro_max_minutes`, ruines 24 h ; `OpenRuins` refuse si elles sont déjà ouvertes.
  - `Events()` : actif d'après `WorldAt` ; « prochaine date » = le plus proche override programmé par l'admin (le calendrier tiré au hasard n'est pas projeté dans le futur).
  - `TestWorldAdapter` (déclenchement, programmation, ruines, sur `data/`) et `TestLiveHandlerHasWorld`.
- `game.ReferencedIDs` complété : `Ruin` (île et case du plan de ruine), `Quests` (quête et étape courante), `Devotion` et `Offering` (Anciens, ressources demandées), `NowelFrom` (île) ; `PausedUntil` ne porte pas d'id. `TestCheckStatesFullState` vérifie `CheckStates` sur un état complet construit sur `data/`, et que chaque sorte d'id retirée est signalée.
