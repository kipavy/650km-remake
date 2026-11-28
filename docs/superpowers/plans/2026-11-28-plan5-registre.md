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
