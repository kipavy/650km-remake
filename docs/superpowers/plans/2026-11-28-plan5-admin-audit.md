# Plan 5 — Admin, finitions et audit de fidélité : plan d'implémentation

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal :** terminer la phase 5 de la spec (§5.4, §5.5, §5.7). Cela couvre :
- une page d'admin complète :
  - créer et révoquer des invitations ;
  - consulter et corriger l'état d'un joueur, avec un journal d'audit ;
  - recharger les données et la config à chaud, avec validation et retour à l'ancienne version en cas d'erreur ;
  - déclencher ou programmer un événement, ouvrir les ruines ;
- une exploitation sûre : sauvegarde SQLite à chaud, `/healthz`, logs utiles ;
- un audit de fidélité outillé :
  - un rapport des `guess` restants et des écarts avec les relevés du rétro ;
  - un diff de structure des pages rendues par rapport aux captures ;
  - une procédure de relecture visuelle ;
- un déploiement reproductible entre amis sur le LXC `192.168.1.165` (Debian, systemd, port 8650), sauvegardé par PBS.

**Architecture :** le moteur, les gabarits de jeu et les règles ne changent pas. Le plan ajoute des fichiers neufs plutôt que de modifier des fichiers partagés :
- le code d'admin va dans `internal/web/admin_*.go` et le stockage dans `internal/store/admin_*.go` ;
- le rechargement reconstruit tout le handler (`web.New`) et l'échange de façon atomique dans `cmd/server`. Aucun handler de jeu n'est donc modifié (voir « Limiter les conflits ») ;
- les commandes du monde vivant passent par une interface `web.World`, qu'implémente le moteur du plan 4, ou un stub tant qu'il n'est pas fusionné ;
- les outils d'audit sont des commandes séparées (`cmd/fidelity`, `cmd/pagediff`) qui ne sont pas embarquées dans le serveur.

**Tech Stack :** Go 1.27 (`km650`), `net/http`, `html/template`, SQLite `modernc` (`VACUUM INTO`), `yaml.v3` strict. `golang.org/x/net/html` (Go pur) est ajouté pour `cmd/pagediff` seulement. La relecture visuelle utilise `playwright-core` (déjà dans `deploy/joueur`). Tests : `GO=.tools/go/bin/go ; $GO test ./...`.

**Spec :** `docs/superpowers/specs/2026-11-21-650km-remake-design.md` (§5.4, §5.5, §5.7). **Écarts sourcés :** `docs/research/2026-11-28-capture-ecarts.md` (§19 exclusions, §20 valeurs, §21 liste de recalage, « Relevés en jeu »).

**Prérequis :** le plan 3b (recalage) est fusionné dans `main`. Les plans 3 (social) et 4 (monde vivant) tournent **en parallèle**, dans leurs propres worktrees. Le plan 5 part de `main` après le 3b.

## Socle commun (décision du contrôleur, 2026-11-28)

Ce plan s'appuie sur le plan `2026-11-28-plan-socle.md`, fusionné sur `main` avant lui : migrations nommées (`store.register`), groupes de routes (`routeGroups`), gabarits découverts par glob, « Bientôt » remplacé automatiquement, `actionHooks`. **Il ne crée pas de registre de migrations ni de mécanisme d'enregistrement de routes à lui.** Il ne modifie pas non plus `routes()`, `public.go` ou `migrate()` : ses tables sont dans `internal/store/schema_<plan>.go` et ses routes dans `internal/web/<plan>_routes.go`. Toute mention contraire plus bas est remplacée par cette règle. `extras.html` (tickets, stèle) → plan 4c ; `goodies.html` → plan 3 social.

## Global Constraints

- Toutes les contraintes des plans 1, 2, 3a et 3b restent valables :
  - dépôt privé, pas de CGO, textes en français, commentaires minimaux en anglais ;
  - horloge et RNG injectés ;
  - CSRF sur tout POST, et `guardPost` + `requireUser` + `requireAdmin` sur toute route `/admin/` ;
  - en cas de refus (clone, `Advance`, commit), l'état reste inchangé.
- **L'admin ne contourne jamais le moteur.** Une correction d'état passe par `store.WithPlayer`, puis par `game.Repair` et `game.Advance` jusqu'à `now` **avant** d'appliquer la correction. Elle est bornée (jauges entre 0 et 100, quantités ≥ 0, ids connus du contenu) et se fait dans une seule transaction avec la ligne d'audit.
- **Le journal d'audit est en ajout seul.** Aucune route ne modifie ou ne supprime une ligne d'audit.
- **Rechargement :** on ne remplace jamais la version en service avant d'avoir validé la nouvelle :
  - `config.Load` ;
  - `content.Load` + `Validate` ;
  - compatibilité avec les états stockés ;
  - `web.New` ;
  - requête de contrôle sur `/healthz`.
  
  Au moindre échec, l'ancienne version reste en service et l'erreur s'affiche en entier dans l'admin et dans le journal. Les clés `listen`, `db`, `assets` et `admin.*` ne se rechargent pas à chaud. Si elles changent, on affiche « redémarrage nécessaire » et on garde l'ancienne valeur.
- **`/healthz` ne divulgue rien :** pas de login, pas de compte de joueurs, pas de chemin disque. On renvoie seulement `ok` et l'état de la base, du contenu et de la version.
- **Sauvegarde :** uniquement par `VACUUM INTO`, vers un fichier temporaire puis un `rename`. On ne copie jamais `650km.db` à chaud. Les sauvegardes restent hors du dépôt (`.gitignore`).
- **Ce qu'il ne faut jamais copier (capture-ecarts §19) :** l'outil de diff de pages ignore les sous-arbres exclus (Patreon, NPI, Stripe, pied Dekronia, Discord). Il ne doit jamais signaler leur absence comme un écart. Aucun rapport ne recopie les données personnelles des captures (login, e-mail, noms d'autres joueurs).
- **Déploiement :** `deploy/install.sh` ne s'exécute pas automatiquement depuis les tests ou la CI. Il est lancé à la main par le propriétaire. Il est idempotent et n'écrase jamais `config.yaml` ni `650km.db`.

## Limiter les conflits avec les plans 3 et 4

Fichiers partagés où les plans 3, 4 et 5 risquent de se marcher dessus, avec la règle pour chacun :

| Point chaud | Risque | Règle du plan 5 |
|---|---|---|
| `internal/web/server.go` `routes()` | les trois plans ajoutent des routes | une seule ligne `s.adminRoutes()` ajoutée en fin de `routes()`. Les routes `/admin/*` existantes sont déplacées dans `admin_routes.go`. Le plan 5 n'ajoute aucune autre route dans `server.go`, sauf `GET /healthz`, enregistrée dans `adminRoutes`. |
| `internal/web/admin.go`, `templates/admin.tmpl` | le plan 3a y a mis les points ; le plan 4 pourrait y ajouter ses commandes | le plan 5 **possède** l'admin. Les plans 3 et 4 n'y touchent pas : ils exposent des points d'entrée, et le plan 5 les branche. Au besoin, `admin.tmpl` est découpé en sous-gabarits `admin_*.tmpl`, un par bloc. |
| `internal/store/db.go` (`schema`, `migrate()`) | les plans 3 et 4 ajoutent des tables (amis, messages, trocs, événements, ruines) | les tables du plan 5 vont dans `internal/store/admin_schema.go` (`const adminSchema`, `func migrateAdmin(db)`). Dans `migrate()`, une seule ligne `return migrateAdmin(db)`, placée **en dernier**. En cas de conflit, on garde les deux appels à la suite. |
| `internal/config/load.go`, `config.go`, `config.example.yaml` | chaque plan ajoute des clés | les nouvelles clés vont dans un seul bloc `ops:` (`ops.backup.*`, `ops.log.*`). Le type est dans `internal/config/ops.go`, et `rawConfig` ne gagne qu'un champ `Ops rawOps`, placé en dernier. Dans `config.example.yaml`, le bloc va en fin de fichier, après `secure_cookies`. |
| `cmd/server/main.go` | le plan 4 y démarre le planificateur | le plan 5 sort le montage du handler dans `cmd/server/reload.go`. Dans `run()`, il remplace seulement la ligne `Handler: web.New(...)` par `Handler: h` et ajoute `go backupLoop(...)`. Le plan 4 garde son démarrage du planificateur à la place qu'il a choisie. |
| `game.State` | les plans 3 et 4 y ajoutent des champs | le plan 5 **n'ajoute aucun champ** à `State`. La vue d'état est un JSON indenté de l'état complet, qui montre donc les champs futurs sans code supplémentaire. Le formulaire de correction travaille sur une liste blanche de champs existants. |
| `cmd/fidelity/main.go` `files()` | le plan 4 ajoute du contenu (quêtes, ruines, événements) | `files()` est réécrit pour parcourir le contenu par réflexion (tout champ `Source` d'une map de `content.Content`). Les nouveaux types du plan 4 y apparaissent alors sans modification. |
| `go.mod` / `go.sum` | ajout de `golang.org/x/net` | conflit mécanique seulement. On le résout par `go mod tidy` après le merge. |
| `deploy/DEPLOY.md` | aucun autre plan n'y touche | le plan 5 possède `deploy/`, sauf `deploy/joueur/`, qu'il ne modifie pas. |

**Ordre de fusion conseillé :** 3 → 4 → 5, ou 5 en dernier dans tous les cas. Avant chaque tâche, `git fetch && git rebase origin/main`. En fin de plan, on relance les tests sur `main` + 3 + 4. La Task 4 (monde vivant) se fait en dernier parmi les tâches d'admin, pour profiter d'un plan 4 peut-être déjà fusionné.

## Review Focus

1. **Correction d'état** : elle est atomique (état + audit dans la même transaction, testé en Task 2). Elle se fait après `Advance`, sinon le temps écoulé serait perdu ou compté deux fois. Les bornes et les ids inconnus donnent un refus, avec un état inchangé et aucune ligne d'audit.
2. **Rechargement** : il n'y a aucune fenêtre où une requête voit un serveur à moitié construit (`atomic.Pointer`). Le jeton CSRF (`csrfKey`, global du paquet) et les sessions (en base) survivent à l'échange. Un contenu qui retire un id encore référencé par un état stocké est refusé (testé en Task 3).
3. **Révocation d'invitation** : on ne peut pas révoquer une invitation déjà utilisée. Une invitation révoquée ne permet pas l'inscription, et le traitement est le même que pour un code inconnu (pas d'oracle).
4. **Sauvegarde** : `VACUUM INTO` vers un `.tmp`, puis `rename`. La rotation ne supprime que les fichiers `650km-*.db` du dossier de sauvegarde, jamais la base vive. La destination ne peut pas être la base elle-même.
5. **`/healthz`** : il répond sans session et sans données personnelles, en 200 ou 503. Il ne fait qu'une requête `SELECT 1`, sans écriture.
6. **`install.sh`** : `set -euo pipefail`, idempotent, avec un retour automatique au binaire précédent si `/healthz` ne répond pas 200 dans les 15 s.

---

### Task 1 : socle d'admin et invitations (création, révocation)

**Files :** `internal/web/admin_routes.go` (nouveau) ; `internal/web/admin.go` (routes retirées) ; `internal/web/server.go` (une ligne) ; `internal/web/templates/admin.tmpl` (découpé en `admin_invitations.tmpl`, `admin_points.tmpl`, `admin_joueurs.tmpl`) ; `internal/store/admin_schema.go` (nouveau) ; `internal/store/db.go` (une ligne dans `migrate`) ; `internal/store/users.go` (`Register` refuse les codes révoqués) ; `internal/store/admin.go` ; tests.

- `adminRoutes()` regroupe `GET /admin/{$}`, `POST /admin/invitation`, `POST /admin/points` et les routes des tâches suivantes, toutes derrière `requireUser(requireAdmin(...))`.
- Schéma `adminSchema` :
  - `invites` gagne `revoked_at INTEGER NULL`, ajoutée par `ALTER` si absente, sur le modèle de `sessions.ttl` ;
  - nouvelle table `admin_audit (id INTEGER PRIMARY KEY, at INTEGER NOT NULL, admin_id INTEGER NOT NULL, target_id INTEGER NULL, kind TEXT NOT NULL, detail_json TEXT NOT NULL)`, utilisée dès cette tâche.
- `store.CreateInvite(by, note)` : note facultative de 60 caractères au plus (« pour Paul »), stockée en colonne `note TEXT NULL`.
- `store.RevokeInvite(code, by)` : `UPDATE … WHERE code = ? AND used_by IS NULL AND revoked_at IS NULL`. Si 0 ligne n'est modifiée, l'appel renvoie `ErrInviteInvalid`.
- `Register` traite une invitation révoquée comme `ErrInviteInvalid` (même message à l'inscription).
- Admin, bloc Invitations : un tableau avec code, note, date, état (« libre », « utilisée par X », « révoquée le … ») et un bouton « Révoquer » sur les invitations libres (POST `/admin/invitation/revoquer`, champ `code`).
- Chaque création et chaque révocation écrit une ligne `admin_audit` (`kind` = `invite.create` ou `invite.revoke`).

- [ ] Test `TestRevokeInvite` : une invitation libre est révoquée ; l'inscription avec ce code échoue avec `ErrInviteInvalid` ; un deuxième appel donne `ErrInviteInvalid`.
- [ ] Test `TestRevokeUsedInviteRefused` : une invitation utilisée ne peut pas être révoquée, et `used_by` ne change pas.
- [ ] Test `TestAdminRevokeRoute` : POST sans CSRF → refus ; POST par un non-admin → 403 ; POST valide → message flash et état « révoquée » sur `/admin/`.
- [ ] Test `TestAdminSchemaMigratesOldDB` : une base créée avec l'ancien schéma (sans `revoked_at`, `note`, `admin_audit`) s'ouvre, et ses invitations existantes restent valides.
- [ ] Test `TestInviteAudited` : une création et une révocation produisent deux lignes d'audit, avec le bon `admin_id`.
- [ ] `$GO test ./...` vert. Commit `feat(admin): révocation des invitations et journal d'audit`.

**Conflits :**
- `server.go` : une seule ligne.
- `db.go` : une seule ligne.
- `users.go` (`Register`) : le plan 3 social pourrait y toucher (profil). On garde un changement minimal, limité au filtre `AND revoked_at IS NULL` de la requête.

### Task 2 : consulter et corriger l'état d'un joueur, avec un journal d'audit

**Files :** `internal/web/admin_joueur.go` (nouveau) ; `internal/web/templates/admin_joueur.tmpl` (nouveau) ; `internal/store/admin_audit.go` (nouveau : `CorrectPlayer`, `ListAudit`) ; `internal/game/correct.go` (nouveau : `Correction` et `Apply`, logique pure) ; tests.

- `GET /admin/joueur?id=<uid>` affiche :
  - le résumé : login, niveau affiché (`Level-1`), île, case, jauges, énergie, coma, maladies, points boutique ;
  - l'inventaire (id, nom, quantité) ;
  - un `<details>` avec le JSON indenté de l'état complet après `Repair` et `Advance` (lecture seule, aucune écriture) ;
  - les 50 dernières lignes d'audit de ce joueur.
- `POST /admin/joueur` (`id`, `motif` obligatoire de 3 à 200 caractères, puis les champs de la liste blanche). Seuls les champs non vides sont appliqués :
  - `sante`, `faim`, `soif`, `hygiene`, `energie` (de 0 à 100) ;
  - `ile` + `case` (`B-3`, case existante de l'île) ; le déplacement n'enlève pas le campement ;
  - `objet` + `quantite` (id connu de `content`, quantité ≥ 0 ; 0 retire l'objet) ;
  - `sortir_coma` (case à cocher : coma levé au réveil normal, avec `ComaWakeVitals`) ;
  - `guerir` (id de maladie à retirer).
  
  Le niveau et les aptitudes ne sont pas modifiables : passer un niveau suit les objectifs, et le corriger casserait les objectifs générés.
- `game.Correction` est une structure de pointeurs, `nil` signifiant « pas de changement ». `Apply(st, c, cfg, corr) (diff map[string][2]any, err error)` borne les valeurs, refuse avec `ErrRefused` et un message en français, et ne modifie rien en cas de refus.
- `store.CorrectPlayer(uid, adminID, motif, now, fn)` exécute, dans le `WithPlayer` du joueur : `Repair` → `Advance(now)` → `fn` → écriture de l'état → `INSERT admin_audit (kind = 'player.correct', detail_json = {motif, diff})`, le tout dans la même transaction `immediate`.
- La liste des joueurs (`admin_joueurs.tmpl`) gagne un lien « voir » vers `/admin/joueur?id=`. Un état illisible (`Corrupt`) affiche le JSON brut, sans formulaire.
- Journal global : `GET /admin/journal` affiche les 200 dernières lignes, tous types confondus (invitations, points, corrections, rechargements, événements). `adminPoints` (plan 3a) écrit aussi une ligne `shop.grant`.

- [ ] Test `TestCorrectionApplyBounds` : `sante = 150` est refusé et l'état ne change pas ; `energie = 0` est accepté ; un objet inconnu est refusé ; `quantite = -1` est refusé.
- [ ] Test `TestCorrectionAfterAdvance` : un joueur absent depuis 3 h, corrigé avec `faim = 80`, a `faim = 80` (la baisse des 3 h est appliquée avant la correction, pas après), et `LastUpdate = now`.
- [ ] Test `TestCorrectPlayerAtomic` : si l'insertion d'audit échoue (table renommée dans le test), l'état stocké ne change pas.
- [ ] Test `TestCorrectionMoveRequiresCell` : une case hors de l'île, ou une île inconnue, est refusée.
- [ ] Test `TestAdminJoueurPage` : la page montre le JSON et le formulaire ; un non-admin reçoit 403 ; la page ne modifie pas l'état stocké (`updated_at` inchangé).
- [ ] Test `TestAdminJoueurPostAudited` : un POST valide crée une ligne d'audit avec `motif` et le diff `{"faim": [12, 80]}` ; un `motif` vide est refusé.
- [ ] Commit `feat(admin): consultation et correction d'un joueur, journal d'audit`.

**Conflits :**
- `game.State` : aucun nouveau champ. Si les plans 3 ou 4 renomment un champ de la liste blanche (`Vitals`, `Inventory`, `Diseases`, `Coma*`), `correct.go` casse **à la compilation**, ce qui est voulu et se corrige en rebase.
- `internal/game/correct.go` est un nouveau fichier : pas de conflit textuel.
- `admin.go` (`adminPoints`) : une seule ligne d'audit ajoutée.

### Task 3 : recharger données et config sans redémarrage

**Files :** `cmd/server/reload.go` (nouveau : `type liveHandler`, `func (l *liveHandler) Reload() error`) ; `cmd/server/main.go` (montage, `SIGHUP`) ; `internal/web/server.go` (option `WithReloader`, une ligne dans `New`) ; `internal/web/admin_reload.go` (nouveau) ; `internal/store/admin.go` (`CheckStates`) ; `deploy/650km.service` (`ExecReload`) ; tests.

- `liveHandler` contient `atomic.Pointer[http.Handler]`, plus la config, le contenu et l'horodatage de la version en service. Son `ServeHTTP` délègue au handler courant.
- `Reload()`, protégé par un mutex pour qu'un seul rechargement tourne à la fois :
  1. `config.Load(path)` ;
  2. `content.Load(cfg.Data)` + `Validate()` ;
  3. `st.CheckStates(c)` : pour chaque état stocké, on lit le JSON et on vérifie que tous les ids (objets, ressources, île, maladies, aptitudes, et ceux des plans 3 et 4 via `game.ReferencedIDs`) existent. La première dizaine d'ids orphelins est listée. Les états illisibles ne bloquent pas le rechargement : ils le sont déjà ;
  4. `web.New(newCfg, c, st, now, opts...)` ;
  5. une requête de contrôle `GET /healthz` via `httptest.NewRecorder` sur le **nouveau** handler, qui doit répondre 200 ;
  6. l'échange atomique, avec le log `reload ok: data=<hash court>, config=<hash court>`.
  
  En cas d'erreur à une étape, on n'échange pas, on journalise et on renvoie l'erreur. L'ancienne version reste servie.
- Pour les clés non rechargeables (`listen`, `db`, `assets`, `admin.*`), on compare l'ancienne et la nouvelle valeur. Si elles diffèrent, on garde l'ancienne et on renvoie un avertissement « redémarrage nécessaire pour : listen, db ».
- La version précédente est gardée en mémoire. `POST /admin/recharger?revenir=1` la remet en service, avec un échange atomique et sans relire les fichiers. C'est le retour arrière manuel si un rechargement valide se révèle mauvais à l'usage.
- Déclencheurs :
  - le bouton « Recharger données et config » de l'admin (POST `/admin/recharger`) ;
  - `SIGHUP`, avec `ExecReload=/bin/kill -HUP $MAINPID` dans l'unité, soit `systemctl reload 650km`.
  
  Chaque déclenchement, réussi ou non, écrit une ligne `admin_audit` (`kind = 'reload'`, `admin_id = 0` pour `SIGHUP`).
- `web.WithReloader(r Reloader)`, avec `type Reloader interface { Reload() error; Revert() error; Info() ReloadInfo }`, donne à l'admin l'accès au `liveHandler`. Les tests passent un faux `Reloader`.
- Planificateur du plan 4 : s'il expose `Reconfigure(cfg, c)`, `Reload` l'appelle après l'échange. Sinon, on note « le calendrier du monde suit la config au prochain redémarrage » dans `DEPLOY.md`.

- [ ] Test `TestReloadSwapsOnSuccess` : on modifie `data/` (un nom d'objet) dans un dossier temporaire, puis `Reload()` ; une requête suivante voit le nouveau nom.
- [ ] Test `TestReloadKeepsOldOnInvalidContent` : un YAML invalide ou un `Validate` en échec renvoie une erreur, et l'ancien nom reste servi.
- [ ] Test `TestReloadRefusesOrphanIDs` : un objet présent dans un inventaire stocké est retiré de `data/`, et l'erreur cite l'id et le nombre de joueurs concernés.
- [ ] Test `TestReloadKeepsSessionsAndCSRF` : un formulaire obtenu avant le rechargement est accepté après, et la session reste valide.
- [ ] Test `TestReloadNonReloadableKeys` : un `listen` modifié est ignoré, avec l'avertissement.
- [ ] Test `TestReloadRevert` : après un rechargement réussi, `Revert()` remet l'ancien contenu.
- [ ] Test `TestReloadConcurrentRequests` (`-race`) : 200 requêtes parallèles pendant 20 rechargements, sans erreur ni réponse 500.
- [ ] Test `TestAdminReloadRoute` : CSRF, 403 pour un non-admin, message flash d'erreur complet en cas d'échec.
- [ ] Commit `feat(server): rechargement à chaud validé, avec retour arrière`.

**Conflits :**
- `cmd/server/main.go` : le plan 4 y ajoute le démarrage du planificateur. Le plan 5 ne remplace que la ligne `Handler:` et ajoute la gestion de `SIGHUP` dans un bloc séparé.
- `server.go` : une seule ligne pour l'option.
- `game.ReferencedIDs` (nouveau fichier `internal/game/refs.go`) doit couvrir les champs ajoutés par les plans 3 et 4. On ajoute au rebase une case de test par nouveau champ de `State` qui contient un id.

### Task 4 : événements et ruines depuis l'admin (interface vers le plan 4)

**Files :** `internal/web/world.go` (nouveau : interface `World` et stub `noWorld`) ; `internal/web/admin_monde.go` (nouveau) ; `internal/web/templates/admin_monde.tmpl` (nouveau) ; `internal/web/server.go` (option `WithWorld`, une ligne) ; `cmd/server/world.go` (adaptateur vers le moteur du plan 4, ajouté seulement si le plan 4 est fusionné) ; tests.

- L'interface est minimale, car c'est elle que le plan 4 implémente ou adapte :
  ```go
  type World interface {
      Events() []WorldEvent                        // id, name, next scheduled time, active
      TriggerEvent(id string, now time.Time) error // starts it now
      ScheduleEvent(id string, at time.Time) error // one-off override of the calendar
      OpenRuins(now time.Time) error
      Status(now time.Time) WorldStatus            // ruins open until, current event
  }
  ```
- Sans `WithWorld`, le stub `noWorld` est utilisé. `Events()` renvoie une liste vide et les commandes renvoient `ErrWorldUnavailable`. L'admin affiche alors « Monde vivant non disponible (plan 4 non fusionné) », avec les boutons désactivés.
- **Au début de la tâche :** vérifier `git log origin/main --oneline -- internal/world internal/game` pour voir si le plan 4 est fusionné, et lire ses points d'entrée réels. S'il l'est, écrire `cmd/server/world.go`, un adaptateur fin qui convertit ses types en `web.WorldEvent`. Sinon, ne livrer que l'interface et le stub, et noter l'adaptateur comme reste à faire dans le registre du plan.
- Le bloc Monde de l'admin contient :
  - la liste des événements avec leur prochaine date (Europe/Paris) ;
  - « Déclencher maintenant » (POST `/admin/monde/evenement`, `id`) ;
  - « Programmer » (`id` et `quand`, au format `2026-12-01T18:00` en Europe/Paris ; une date passée est refusée) ;
  - « Ouvrir les ruines » (POST `/admin/monde/ruines`).
  
  Chaque commande écrit une ligne d'audit (`world.trigger`, `world.schedule`, `world.ruins`).
- L'admin ne contient aucune règle du monde : il valide le formulaire (id présent dans `Events()`, date valide) et appelle l'interface. Le reste est l'affaire du moteur.

- [ ] Test `TestAdminMondeStub` : sans `WithWorld`, la page s'affiche avec le message « non disponible », et les POST renvoient le message d'erreur sans erreur 500.
- [ ] Test `TestAdminMondeTrigger` : avec un faux `World`, « Déclencher » appelle `TriggerEvent("…", now)` une fois et écrit une ligne d'audit.
- [ ] Test `TestAdminMondeSchedulePast` : une date passée ou mal formée est refusée, sans appel au monde.
- [ ] Test `TestAdminMondeUnknownEvent` : un id absent de `Events()` est refusé.
- [ ] Test `TestAdminMondeRuins` : `OpenRuins` est appelé, et une erreur du moteur s'affiche telle quelle dans le message flash.
- [ ] Si le plan 4 est fusionné : test `TestWorldAdapter` dans `cmd/server`, qui déclenche un événement réel du contenu et vérifie `Status()`.
- [ ] Commit `feat(admin): commandes du monde vivant (événements, ruines)`.

**Conflits :**
- Le plan 4 ne doit pas toucher `internal/web/world.go`. Si le plan 4 a déjà créé une interface du même nom dans `internal/web`, on renomme celle du plan 5 en `AdminWorld`.
- `server.go` : une seule ligne.
- Le seul couplage est l'adaptateur `cmd/server/world.go`, qu'on écrit après coup.

### Task 5 : sauvegarde à chaud, `/healthz`, logs

**Files :** `internal/store/backup.go` (nouveau : `Backup`, `Rotate`) ; `internal/config/ops.go` (nouveau) ; `internal/config/load.go` (champ `Ops`) ; `config.example.yaml` (bloc `ops:` en fin de fichier) ; `internal/web/health.go` (nouveau) ; `internal/web/accesslog.go` (nouveau, middleware) ; `internal/web/server.go` (`ServeHTTP` appelle le middleware : une ligne) ; `internal/web/admin_backup.go` (nouveau) ; `cmd/server/main.go` (`backupLoop`, option `-backup`) ; `.gitignore` (`backups/`) ; tests.

- `store.Backup(dir string, now time.Time) (path string, err error)` :
  - exécute `VACUUM INTO '<dir>/650km-<YYYYMMDD-HHMMSS>.db.tmp'` (chemin échappé, sans jamais l'interpoler sans le valider), puis `fsync` et `rename` en `.db` ;
  - refuse une destination qui correspond à la base vive ;
  - est suivi d'un contrôle `PRAGMA integrity_check` sur la copie, ouverte en lecture seule.
- `store.Rotate(dir, keep int)` ne garde que les `keep` fichiers `650km-*.db` les plus récents, sans toucher aux autres fichiers.
- Configuration :
  ```yaml
  ops:
    backup:
      dir: "backups"     # relative to WorkingDirectory
      every: "6h"        # 0 disables the periodic backup
      keep: 28           # 7 days at 6 h
    log:
      access: true       # one line per request on stderr (journald)
  ```
- `backupLoop` (goroutine de `cmd/server`) prend une sauvegarde au démarrage si la dernière date de plus de `every`, puis toutes les `every`. Une erreur est journalisée et le serveur continue. `650km-linux-amd64 -config … -backup` fait une sauvegarde puis quitte : la commande sert au crochet PBS de la Task 8.
- Admin : bouton « Sauvegarder maintenant » (POST `/admin/sauvegarde`), avec la liste des 10 dernières sauvegardes (nom et taille), une ligne d'audit `backup` et aucun téléchargement par le web.
- `GET /healthz` (sans session) :
  - 200 avec `{"ok":true,"db":"ok","content":"<hash court>","version":"<vcs.revision>"}` ;
  - 503 si `SELECT 1` échoue ;
  - en-têtes `Cache-Control: no-store`.
  
  `version` vient de `debug.ReadBuildInfo()`.
- Logs (`log` standard, vers stderr, donc journald) :
  - accès : `méthode chemin-sans-requête statut durée uid`, sans jeton, sans corps et sans paramètres de requête ;
  - les erreurs 500 journalisent déjà `serverError`. Le middleware ajoute la durée et le statut ;
  - `/media/`, `/ruffle/` et les autres statiques ne sont journalisés qu'en statut ≥ 400, pour éviter le bruit.

- [ ] Test `TestBackupVacuumInto` : pendant des écritures concurrentes (`WithPlayer` en boucle), `Backup` produit un fichier qui s'ouvre, passe `integrity_check` et contient le joueur.
- [ ] Test `TestBackupRefusesLiveDB` : une destination égale à la base vive est refusée.
- [ ] Test `TestRotateKeepsNewest` : sur 30 fichiers `650km-*.db` et 1 fichier `notes.txt`, la rotation laisse 28 sauvegardes et `notes.txt`.
- [ ] Test `TestHealthz` : 200 et JSON sans login ; 503 quand la base est fermée ; aucune session requise.
- [ ] Test `TestAccessLogNoSecrets` : la ligne de log d'un `POST /j_security_check` ne contient ni `j_password`, ni le jeton de session, ni la chaîne de requête.
- [ ] Test `TestOpsConfigDefaults` : sans bloc `ops`, on obtient `every = 6h` et `keep = 28` ; `every: 0` désactive la boucle.
- [ ] Commit `feat(ops): sauvegarde VACUUM INTO, /healthz, journal d'accès`.

**Conflits :**
- `load.go` et `config.example.yaml` : un bloc en fin de fichier.
- `server.go` `ServeHTTP` : une seule ligne. Le plan 3b y a déjà touché pour la sécurité AJAX, il faut donc rebaser après lui.
- `.gitignore` : une seule ligne.

### Task 6 : rapport de fidélité (guess restants et écarts avec les relevés du rétro)

**Files :** `cmd/fidelity/main.go`, `cmd/fidelity/releves.go` (nouveau) ; `cmd/fidelity/main_test.go` ; `sources/retro/releves.yaml` (nouveau : relevés en jeu, versionnés) ; `docs/fidelity.md` (régénéré) ; tests.

- `files()` parcourt par réflexion toutes les maps de `*content.Content` dont les valeurs ont un champ `Source string`, et y ajoute les tranches (`Recipes`, `Levels`). Le plan 4 (quêtes, ruines, événements) est ainsi couvert sans modification. Un test vérifie que chaque map de `Content` apparaît.
- Champs `guess` : en plus du `Source` par entrée, la liste des **champs** marqués comme estimés (`# guess` dans `config.example.yaml`, analysé ligne à ligne). Toute clé de config marquée `# guess` est listée avec sa valeur effective. La liste écrite à la main dans `Report` disparaît.
- `sources/retro/releves.yaml` encode le tableau « Relevés en jeu » et §20 de la recherche, avec un objet par observation :
  ```yaml
  - id: tole_range           # stable
    ref: "capture-ecarts.md, Relevés en jeu, 12:20-12:23"
    kind: action_quantity    # action_quantity | action_energy | move_energy | config | message
    action: rechercher_de_la_tole
    observed: [10, 4, 2, 9]
  - id: coma_duration
    ref: "[C]coma.html:272"
    kind: config
    key: coma.duration
    expected: "1h"
  ```
- Contrôles :
  - `action_quantity` : chaque valeur observée tombe dans la plage possible de l'action, calculée à 0 aptitude ;
  - `action_energy` et `move_energy` : le coût est égal ;
  - `config` : la valeur effective est égale à celle attendue ;
  - `message` : le gabarit de message produit la forme observée (singulier « 1 tissu »).
  
  On peut aussi importer `-log /srv/650km/joueur/log.jsonl` : chaque ligne `{action, gain, energy_before, energy_after}` du joueur autonome devient une observation, et le rapport compte les observations hors plage.
- Nouvelles sections de `docs/fidelity.md` :
  - « Écarts avec le rétro » (tableau `id | attendu | remake | statut`, statut ✗ en premier) ;
  - « Part des estimations » (pourcentage de `guess` par fichier et au total, objectif de la spec §5.7).
  
  Code de sortie 1 si un écart ✗ existe et que `-strict` est passé : c'est utilisable comme test.
- `docs/fidelity.md` est régénéré dans cette tâche (`$GO run ./cmd/fidelity -config config.example.yaml > docs/fidelity.md`). Un test vérifie que le fichier commité est à jour (`TestFidelityDocUpToDate`).

- [ ] Test `TestFilesCoversAllContentMaps` : chaque map de `content.Content` qui a un `Source` figure dans le rapport (par réflexion, ce qui échoue si un plan ajoute une map sans `Source`).
- [ ] Test `TestConfigGuessKeysParsed` : `gather.small`, `traps.yield_max.collet` et `hunt.encounter_base` sont listés ; `coma.duration` (rétro) ne l'est pas.
- [ ] Test `TestRelevesActionQuantity` : la tôle observée `[10, 4, 2, 9]` passe avec la plage 2–10, et une plage 1–5 la met en ✗.
- [ ] Test `TestRelevesConfig` : `coma.duration` attendu à `1h` passe avec la config du plan 3b.
- [ ] Test `TestRelevesFromJoueurLog` : un `log.jsonl` d'exemple (`cmd/fidelity/testdata/`) donne le bon nombre d'observations et d'observations hors plage.
- [ ] Test `TestFidelityDocUpToDate` : la sortie de `Report` sur `data/` et `config.example.yaml` est égale à `docs/fidelity.md`.
- [ ] Commit `feat(fidelity): guess par champ et écarts avec les relevés du rétro`.

**Conflits :**
- `docs/fidelity.md` est régénéré par chaque plan qui change `data/`. On le résout en **régénérant** après le merge, jamais à la main. `TestFidelityDocUpToDate` signale l'oubli.
- `config.example.yaml` est lu, pas modifié.
- `sources/retro/releves.yaml` est un nouveau fichier.

### Task 7 : diff de structure des pages et procédure de relecture visuelle

**Files :** `cmd/pagediff/main.go`, `cmd/pagediff/structure.go`, `cmd/pagediff/fixture.go` (nouveaux) ; `cmd/pagediff/pages.yaml` (nouveau : correspondance page → capture → état fixture) ; `cmd/pagediff/*_test.go` ; `go.mod`, `go.sum` (`golang.org/x/net/html`) ; `scripts/relecture.mjs` (nouveau, `playwright-core`) ; `docs/relecture-visuelle.md` (nouveau, la procédure) ; `docs/pagediff.md` (rapport généré).

- **`cmd/pagediff` :**
  - construit un serveur `web.New` en mémoire (`httptest`), sur une base temporaire et les vraies `data/`, avec une horloge fixe et un RNG fixe ;
  - crée un joueur dans l'**état de la capture** (niveau 0, Shaolan B-3 site de crash, sans campement, sorti du coma : énergie 100 et autres jauges à 50, 50 sachets de thé et 3 tubes d'aspirine). D'autres états sont déclarés dans `pages.yaml` (coma, campement installé) ;
  - demande chaque page de `pages.yaml` et la compare à sa capture (`sources/retro/2026-11-28-*/pages/jeu/*.html`, décodée depuis ISO-8859-15).
- **Normalisation :**
  - on parse les deux pages avec `x/net/html` ;
  - on ne garde que les éléments (tag, `id`, `class` triées) ;
  - on supprime les sous-arbres exclus par §19 : sélecteurs `li.patreon-badge`, `#npi-patreon-trouve`, `#ile-npi`, `#decor-npi`, et le pied légal Dekronia. La liste vit dans `pages.yaml` sous `exclude:` et cite chaque ligne de §19 ;
  - on retire `script` et `style` inline, ainsi que les attributs variables (`href` de requête, `t=`, `style` de largeur des barres) ;
  - on masque les ids variables : `a#\d+` devient `a#<action>`, sauf `d36` à `d43`.
- **Diff :**
  - les ids présents d'un seul côté ;
  - les différences de classes sur les ids communs ;
  - l'ordre des ids communs (plus longue sous-suite commune) ;
  - les chemins de tags sans id sous chaque id (comptes par `tag.class`).
  
  Le rapport Markdown `docs/pagediff.md` contient une ligne de score par page (ids communs / ids de la capture), puis le détail. Le texte des pages n'est jamais recopié : pas de données personnelles (§19).
- `-strict` donne le code 1 si une page de `pages.yaml` marquée `seuil: 1.0` n'a pas tous ses ids. Les pages recalées par le plan 3b (jouer, coma, objectifs, inventaires, aptitudes, fabrication) sont marquées 1.0, les autres sont informatives.
- **Relecture visuelle :** `scripts/relecture.mjs`, lancé avec le `node` de `deploy/joueur`, ouvre chaque page de `pages.yaml` sur l'instance locale et sur la capture servie en `file://` (les assets relatifs passent par `assets/`). Il fait deux captures d'écran en 1280×1024, puis produit `docs/screenshots/relecture-<date>/index.html` avec les paires côte à côte et un calque de différence (composition `difference` en CSS). Aucune comparaison de pixels automatique : c'est une aide à la relecture humaine.
- **`docs/relecture-visuelle.md`** contient la procédure :
  - prérequis : instance locale, `config.example.yaml`, fixture `pagediff -seed` ;
  - commande ;
  - grille de relecture par page : menus, bannière, jauges, mini-carte, polices, sprites, textes, infobulles, comportement AJAX ;
  - comment noter un écart : une ligne dans `docs/research/2026-11-28-capture-ecarts.md` §21 avec la page et la ligne de la capture ;
  - cadence : une relecture complète avant chaque fusion de plan qui touche `templates/`, et une capture d'écran jointe au commit, comme dans le plan 3b.

- [ ] Test `TestStructureExcludesNPI` : une page de capture réduite qui contient `li.patreon-badge` et `#ile-npi` ne produit aucun écart sur ces éléments.
- [ ] Test `TestStructureDiffIDs` : deux fragments qui diffèrent d'un id, d'une classe et d'un ordre donnent exactement ces trois écarts.
- [ ] Test `TestDecodeISO885915` : `é`, `€` et `œ` d'une capture sont décodés correctement, sans « Ã© ».
- [ ] Test `TestPagediffJouerMatches` : sur la vraie capture `[J]jouer.html` et notre rendu fixture, tous les ids de `TestJouerMarkupMatchesCapture` (plan 3b) sont communs, et le score de `jouer` vaut 1.0.
- [ ] Test `TestPagediffNoPersonalData` : `docs/pagediff.md` ne contient aucun login ni e-mail de la capture (liste dans `testdata/forbidden.txt`, hors dépôt si nécessaire).
- [ ] Générer `docs/pagediff.md` et une première relecture `docs/screenshots/relecture-2026-11-28/`. Commit `feat(fidelity): diff de structure des pages et relecture visuelle`.

**Conflits :**
- `go.mod` / `go.sum` : conflit mécanique, résolu par `go mod tidy`.
- Les pages sociales du plan 3 entrent dans `pages.yaml` quand le plan 3 est fusionné, en ajoutant une ligne par page.
- Ce sont des nouveaux fichiers : aucun conflit sur le code serveur.

### Task 8 : déploiement entre amis sur le LXC 192.168.1.165

**Files :** `deploy/install.sh` (nouveau) ; `deploy/650km.service` (`ExecReload`, `TimeoutStopSec`) ; `deploy/650km-backup.service`, `deploy/650km-backup.timer` (nouveaux) ; `deploy/vzdump-hook.sh` (nouveau, facultatif) ; `deploy/DEPLOY.md` (réécrit) ; `deploy/install_test.sh` (nouveau, vérification à blanc) ; `README.md` (une ligne).

- **`deploy/install.sh [user@]192.168.1.165`**, lancé depuis le poste de dev, en `set -euo pipefail` :
  1. `bash deploy/build.sh`, puis `ssh` vers la cible ;
  2. création idempotente de l'utilisateur `km650` et de `/opt/650km/{,backups}`, en mode 750 ;
  3. `rsync --delete` de `assets/` et `data/`, en excluant `650km.db*`, `config.yaml` et `backups/` ;
  4. copie du binaire en `650km-linux-amd64.new`. Le binaire en place est gardé sous `650km-linux-amd64.prev`, et le nouveau est mis en place par `mv` ;
  5. si `config.yaml` est absent, copie de `config.example.yaml` avec un mot de passe admin aléatoire, affiché **une fois**. Un `config.yaml` existant n'est jamais écrasé ;
  6. installation des unités, `daemon-reload`, `enable --now 650km 650km-backup.timer`, puis `systemctl restart 650km` ;
  7. attente de `curl -fsS localhost:8650/healthz` pendant 15 s au plus. En cas d'échec, `650km-linux-amd64.prev` est remis en place, le service est redémarré, les 50 dernières lignes de `journalctl` s'affichent, et le script sort avec le code 1.
  
  `--dry-run` affiche les commandes sans les exécuter.
- **Sauvegarde PBS en deux niveaux :**
  - le CT est dans le job PBS existant (mode `snapshot`) ;
  - `650km-backup.timer` (quotidien à 04:30, `Persistent=true`) lance `650km-linux-amd64 -backup`. Le dossier `/opt/650km/backups/` contient donc toujours des copies cohérentes, que le snapshot PBS embarque. Une restauration n'a jamais à faire confiance à une base copiée en plein WAL.
  - `vzdump-hook.sh` (facultatif, à déclarer dans `/etc/vzdump.conf` sur pve) lance `pct exec <CTID> -- /opt/650km/650km-linux-amd64 -backup` à la phase `backup-start`.
- **`DEPLOY.md` réécrit pour cette instance :**
  - CT existant `192.168.1.165`, port 8650, accès en LAN ou par Tailscale ;
  - installation par `install.sh` ; la méthode manuelle actuelle est gardée en annexe ;
  - premier démarrage : mot de passe affiché, première invitation ;
  - mise à jour : relancer `install.sh` ; recharger les données seules avec `systemctl reload 650km` ou le bouton d'admin ;
  - sauvegardes : où elles sont, rétention, vérification avec `sqlite3 … 'PRAGMA integrity_check'` depuis une copie ;
  - **restauration** : depuis `backups/` (arrêt, copie vers `650km.db`, suppression de `-wal`/`-shm`, démarrage) ou depuis PBS (restauration du CT ou d'un fichier) ;
  - surveillance : `/healthz`, `journalctl -u 650km`, `systemctl list-timers` ;
  - inviter des amis : création d'invitation, révocation, sans publier l'instance (anti-objectif de la spec §2).
- Unité : `ExecReload=/bin/kill -HUP $MAINPID`, `ReadWritePaths=/opt/650km` (inchangé : les sauvegardes y sont), `TimeoutStopSec=20`.

- [ ] Test `deploy/install_test.sh` (lancé à la main ou par `bash -n` en CI) : `bash -n` sur chaque script ; `install.sh --dry-run 192.168.1.165` affiche la séquence attendue, sans `ssh` réel, et ne mentionne jamais un écrasement de `config.yaml` ou de `650km.db`.
- [ ] Test Go `TestBackupFlag` (`cmd/server`) : `-backup` sur une base temporaire crée un fichier `650km-*.db` et sort avec le code 0, sans ouvrir de port.
- [ ] Test Go `TestServiceUnitHasReload` : `deploy/650km.service` contient `ExecReload` et `ReadWritePaths=/opt/650km`.
- [ ] Vérification manuelle par le propriétaire (non automatisée) sur 192.168.1.165 :
  - `install.sh` ;
  - `/healthz` répond 200 ;
  - création d'une invitation ;
  - `systemctl reload 650km` ;
  - `systemctl list-timers | grep 650km` ;
  - restauration à blanc d'une sauvegarde dans `/tmp`.
- [ ] Commit `feat(deploy): installation sur le LXC, sauvegarde PBS, guide à jour`.

**Conflits :** aucun avec les plans 3 et 4, qui ne touchent pas `deploy/`. Pour `README.md`, on ajoute une ligne dans « Déployer ». Si le plan 4 ajoute une goroutine de planificateur, `TimeoutStopSec` doit couvrir son arrêt : à vérifier au rebase.

---

Hors plan :
- l'export des données d'un joueur et la suppression de compte (pas demandés par la spec) ;
- l'exposition HTTPS publique (anti-objectif) ;
- les captures complémentaires du rétro (§21 point 28), qui alimenteront `releves.yaml` et `pages.yaml` au fil de l'eau ;
- l'interface d'admin pour les quêtes, au-delà du déclenchement d'événements et de l'ouverture des ruines.
