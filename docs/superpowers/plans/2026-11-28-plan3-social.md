# Plan 3 social — Amis, appel à l'aide, troc, messagerie, profil et options : plan d'implémentation

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal :** ajouter la phase 3 de la spec (§5.6 : « Social : amis, appel à l'aide, troc, messages ») et les pages de compte du menu du haut. Cela couvre :
- les amis : invitation par pseudo (`trouver_ami.html`), classement en étoiles, liste noire, limite d'amis selon Appel à l'aide ;
- l'appel à l'aide sur la case : l'action « Chercher des survivants » liste les joueurs trouvés et permet de les inviter ;
- le troc entre amis sur la même case, **atomique entre deux états de joueur** ;
- la messagerie (reçus, envoyés, messages automatiques, boîte de 50) ;
- le profil (mot de passe, correcteur de compte) et les options (en-têtes flash, infobulles, demandes d'amitié, pause, désinscription) ;
- la page des fonds d'écran (`goodies.html`).

**Architecture :**
- Les **relations entre joueurs** (amis, invitations, liste noire, messages, trocs, options de compte) vivent dans des **tables SQLite** et non dans `game.State`. L'état d'un joueur reste un document JSON par joueur. Seule la pause ajoute un champ à `State` (`PausedUntil`).
- Les **règles** (limite d'amis, validation et application d'un troc, probabilité de trouver un survivant, pause) sont des fonctions pures de `internal/game` (`social.go`, `trade.go`, `pause.go`), testées avec horloge et RNG injectés. Elles suivent le motif existant : `clone`, `Advance`, contrôle, puis écriture seulement si tout passe.
- Le **store** gagne :
  - un registre de migrations nommées (`schema_migrations`) ;
  - `WithPlayers`, qui verrouille deux joueurs dans l'ordre des `uid` et lit, modifie et écrit les deux états et les lignes sociales dans **une seule** transaction `BEGIN IMMEDIATE`.
- Le **web** ajoute un fichier par page sociale, enregistré par un groupe de routes (`socialRoutes`). Les gabarits partent des captures `sources/retro/2026-11-28-*/pages/jeu/*.html` (ISO-8859-15, à convertir) et s'insèrent dans `layout_jeu.tmpl` du plan 3b.

**Tech Stack :** inchangée : Go 1.27 portable `.tools/go` (`km650`), SQLite `modernc` (WAL, `foreign_keys(ON)`), `html/template`, `bcrypt`. Tests via `.tools/go/bin/go test -race ./...`.

**Spec :** `docs/superpowers/specs/2026-11-21-650km-remake-design.md` §5.4 (social) et §5.6 (phase 3).
**Sources des valeurs :**
- `docs/research/2026-11-27-mecaniques.md` §10 (Appel à l'aide) et §11 (social, `forum:46409`, refonte des amis du 01/10/2008) ;
- `docs/research/2026-11-28-capture-ecarts.md` §10, 12, 13, 14, 15, 17 et 19 ;
- le wiki : `sources/wiki/pages/Main/650km.wiki:57-59` (appel à l'aide qui liste les joueurs de la case, invitation par pseudo, troc sur la même case, messages entre amis), `Aptitudes.wiki:27-30` (Appel à l'aide et « Chercher des survivants », formule du nombre d'amis), `Mini-évènements.wiki:84` (« Week-end criage », pour le plan 4).

**Prérequis :** le plan 3b (`docs/superpowers/plans/2026-11-28-plan3b-recalage.md`) est fusionné. Ce plan s'appuie sur :
- `layout_jeu.tmpl`, ses menus (`#menu-extras` pointe déjà vers Amis, Messagerie, Trocs, Fond d'écran) et `#main-menu-div` (Options, Profil) ;
- la route AJAX `GET /jeu/action.html` au format `###RAWR###` (`internal/web/ajax.go`) ;
- la garde `crossSite(r)` (`Sec-Fetch-Site`) des `GET` qui modifient l'état, et le cookie de session `SameSite=Strict` ;
- l'action « Chercher des survivants » (`retro_id: 19`, `[J]jouer.html:841`) créée par la tâche 4 du plan 3b avec le message « Vous n'avez trouvé aucun survivant » ;
- les pages coma (redirection de toute page `/jeu/` pendant le coma).

## Global Constraints

- **Source de vérité visuelle :** les pages capturées. Chaque gabarit cite en commentaire sa page et ses lignes (`[J]amis.html:269-306`…). Tout ce qui n'est pas dans une capture (liste d'amis remplie, fiche d'ami, écriture et lecture d'un message, création et détail d'un troc, résultat de « Chercher des survivants », options une fois désactivées) est marqué `guess` dans le gabarit et listé dans `docs/fidelity.md` après fusion.
- **Données personnelles (§19) : jamais.** Aucun login, identifiant numérique, e-mail ou nom de joueur réel des captures ne doit apparaître dans les gabarits, les tests, les fixtures, `data/` ni les messages de commit. Les fixtures utilisent des pseudos inventés (`Robinson`, `Vendredi`, `Crusoe`). Le profil affiche le login et l'id **du joueur connecté du remake**. Le test `TestNoCapturedIdentity` (tâche 8) relit ces valeurs dans la capture au moment du test, pour ne jamais les écrire dans le dépôt.
- **Ne jamais copier :** le bloc « Soutien Patreon » du profil (`[C]profil.html:328-334`), le paragraphe Patreon de la désinscription (`[J]options.html:384`), Discord, Dekronia. `TestNoForbiddenRetroContent` (plan 3b) couvre les nouvelles pages.
- **Contraintes des plans 1, 2, 3a et 3b inchangées :**
  - clone, `Advance`, commit, avec un état inchangé en cas de refus ;
  - horloge et RNG injectés ;
  - CSRF sur tout `POST` ; `crossSite` sur tout `GET` qui modifie quelque chose (`supprimer_ami.html`, `supprimer_liste_noire.html`, `options.html?action=…`, `lire_message.html`) ;
  - textes en français ; commentaires de code minimaux en anglais.
- **Transactions à deux joueurs :**
  - Toute opération qui touche deux états (troc accepté) passe par `Store.WithPlayers`, **jamais** par deux `WithPlayer` successifs, ni par un `WithPlayer` imbriqué dans un autre (les verrous `userLock` ne sont pas réentrants : interblocage).
  - `WithPlayers` prend les verrous en mémoire **dans l'ordre croissant des uid**, puis ouvre une seule transaction `BEGIN IMMEDIATE`. Elle lit les deux `state_json`, appelle la fonction et écrit les deux états avec les lignes sociales. Si la fonction échoue, rien n'est écrit : ni l'un ni l'autre état, ni la ligne de troc.
  - Un changement d'état d'une ligne sociale se fait par `UPDATE … WHERE id = ? AND state = 'en_attente'` et vérifie `RowsAffected() == 1`. Deux acceptations concurrentes n'appliquent le troc qu'une fois.
  - Les opérations qui ne touchent aucun état (message, invitation, liste noire, étoiles) utilisent `Store.immediate` sans verrou de joueur.
- **Rétrocompatibilité :** les tables sociales sont créées par migration nommée, et une base du plan 3b s'ouvre sans perte. Le seul nouveau champ de `State` (`PausedUntil`, `json:",omitzero"`) a une valeur zéro sûre.
- **Suppression d'un compte :** toutes les tables sociales référencent `users(id)`, avec `ON DELETE CASCADE`, sauf l'expéditeur d'un message (`ON DELETE SET NULL`, affiché « Survivant disparu », `guess`).
- **Pas de config nouvelle :** les valeurs sourcées (3 à 300 amis, 50 messages, 2 trocs par jour, 200/100 unités, 5 jours, pause de 3 jours) sont des constantes de `internal/game/social.go`, chacune commentée avec sa source. La seule estimation (probabilité de trouver un survivant) est aussi une constante `guess`. Ainsi `internal/config` reste intact (voir « Parallélisme »).
- **Pas d'e-mail :** le remake n'envoie pas d'e-mail et n'en collecte pas (inscription sur invitation, §5.4). La section « Informations personnelles » du profil est omise. La désinscription se confirme par le mot de passe et non par un lien envoyé par e-mail (`guess`, écart documenté).
- Go : `GO=.tools/go/bin/go`.

## Review Focus

1. **Atomicité du troc** : après une acceptation, la somme de chaque ressource sur les deux joueurs est inchangée. Un refus (stock insuffisant, cases différentes, troc expiré, plus amis, coma, pause) ne modifie ni l'un ni l'autre état ni la ligne de troc. Deux acceptations simultanées du même troc n'en appliquent qu'une. Un troc A→B accepté pendant que A ramasse ne perd aucune unité. Testé en tâche 5 sous `-race`.
2. **Interblocage** : `WithPlayers(a, b)` et `WithPlayers(b, a)` lancés en même temps terminent tous les deux. `WithPlayers(a, a)` est refusé. Aucun chemin n'appelle `WithPlayer` dans `WithPlayers`. Testé en tâche 5.
3. **Autorisations** : un joueur ne lit, ne supprime et n'accepte que ses propres messages, invitations et trocs. Un id d'un autre joueur renvoie le même message qu'un id inconnu, sans fuite d'existence. Les `GET` qui modifient refusent `Sec-Fetch-Site: cross-site`. Testé dans chaque tâche.
4. **Liste noire et blocage** : un joueur en liste noire, ou qui a bloqué les demandes d'amitié, ne reçoit ni invitation ni message de l'autre. L'envoyeur reçoit le message neutre « Impossible d'inviter ce survivant. » (`guess`) et non la raison. Testé en tâches 2 et 3.
5. **Échappement** : sujets, corps de message et pseudos passent par `html/template`, y compris dans le bloc AJAX de « Chercher des survivants ». Aucun `template.HTML` construit à partir d'une saisie. Testé en tâches 2 et 4.
6. **Pause** : pendant la pause, aucune jauge ne baisse, rien ne se périme et aucune maladie n'apparaît. Les actions, trocs et déplacements sont refusés. À la sortie, les horloges repartent de l'instant de sortie, sans rattrapage rétroactif. Testé en tâche 7.

## Parallélisme avec les plans 4 (monde vivant) et 5 (admin et audit)

Ce plan peut tourner **en parallèle** des plans 4 et 5 dans des worktrees séparés, **à condition que la tâche 1 (socle) soit fusionnée sur `main` avant** de créer les trois branches. La tâche 1 est petite et sans fonctionnalité : elle remplace les listes centrales où chaque plan aurait ajouté une ligne au même endroit par des points d'extension par fichier.

**Fichiers touchés par tâche** (N = nouveau, M = modifié) :

| Tâche | Fichiers | Partagés avec 4 / 5 ? |
|---|---|---|
| 1 Socle | M `internal/store/db.go` ; N `internal/store/migrations.go` ; M `internal/web/server.go` ; M `internal/web/public.go` ; M `internal/web/pages.go` (`bientotPages`) ; M `internal/web/ajax.go` (hook) ; N tests | **Oui** : fusionner d'abord sur `main` |
| 2 Messagerie | N `internal/store/migrate_social.go`, `internal/store/messages.go` ; N `internal/web/social.go`, `messagerie.go` ; N `templates/messagerie.tmpl`, `message.tmpl`, `ecrire_message.tmpl` | Non |
| 3 Amis | M `internal/store/migrate_social.go` ; N `internal/store/friends.go` ; N `internal/game/social.go` ; N `internal/web/amis.go` ; N `templates/amis.tmpl`, `liste_noire.tmpl`, `trouver_ami.tmpl`, `bloc_social_amis.tmpl` | Non |
| 4 Appel à l'aide | N `internal/store/presence.go` ; N `internal/web/survivants.go` ; N `templates/bloc_social_survivants.tmpl` | Non (hook de la tâche 1) |
| 5 Trocs | M `internal/store/migrate_social.go`, `internal/store/players.go` (`WithPlayers`) ; N `internal/store/trades.go` ; N `internal/game/trade.go` ; N `internal/web/trocs.go` ; N `templates/trocs.tmpl`, `troc.tmpl`, `proposer_troc.tmpl` | `players.go` : **faible** (ajout en fin de fichier) |
| 6 Profil et options | M `internal/store/users.go` (`ChangePassword`, `DeleteUser`) ; M `internal/store/migrate_social.go` (`user_options`) ; N `internal/store/options.go` ; N `internal/web/compte.go` ; N `templates/profil.tmpl`, `reparer_compte.tmpl`, `options.tmpl` ; M `internal/web/pages.go` (`pageBase.Options`, `chrome`) ; M `templates/layout_jeu.tmpl` (2 `{{if}}`) | **Oui** : `users.go` (plan 5), `pages.go` et `layout_jeu.tmpl` (4 et 5) |
| 7 Pause | M `internal/game/state.go` (1 champ) ; M `internal/game/advance.go` (1 ligne d'appel) ; N `internal/game/pause.go` ; M `internal/web/compte.go` ; M `internal/web/pages.go` (garde pause à côté de la garde coma) | **Oui** : `state.go`, `advance.go` (plan 4) |
| 8 Goodies et audit | N `internal/web/goodies.go`, `templates/goodies.tmpl` ; N `assets/media/7/images/wallpapers/**` ; N `internal/web/social_privacy_test.go` | Non |

**Points de conflit probables et parades :**

1. **`internal/web/server.go` (`routes()`)** : chaque plan y ajoutait ses routes. Parade (tâche 1) : `routes()` appelle une liste de groupes `routeGroups []func(*server)`. Chaque plan ajoute son groupe depuis **son propre fichier** (`func init() { routeGroups = append(routeGroups, (*server).socialRoutes) }`) et ne touche plus `server.go`.
2. **`internal/web/public.go` (`jeuPages`)** : liste des gabarits. Parade (tâche 1) : les gabarits de jeu sont découverts par `fs.Glob(templateFS, "templates/*.tmpl")`, moins les gabarits publics, les gabarits partagés (`layout_*`, `blocs_*`, `bloc_*`) et `inventaire_commun`. Convention : un fragment partagé de ce plan s'appelle `bloc_social_*.tmpl` et ses `define` portent le même préfixe (`bloc_social_*`) ; un nom défini par deux fichiers fait paniquer le chargement.
3. **`internal/web/pages.go` (`bientotPages`)** : le plan 3 retire amis, messagerie, trocs, options, profil et goodies, et le plan 4 retire extras. Toutes ces lignes sont adjacentes. Parade (tâche 1) : `s.handle(pattern, h)` note chaque chemin servi, et la boucle « Bientôt » saute les chemins déjà servis. Aucun plan n'édite plus la liste.
4. **Schéma du store (`db.go`, `migrate`)** : parade (tâche 1) :
   - table `schema_migrations(name TEXT PRIMARY KEY, applied_at INTEGER)` ;
   - migrations **nommées** et non numérotées, appliquées une fois dans l'ordre des noms, chacune dans sa transaction ;
   - chaque plan les déclare dans **son propre fichier** (`migrate_social.go` : `3-001-messages`, `3-002-amis`… ; le plan 4 : `4a-001-…`, `4b-…`, `4c-…` ; le plan 5 : `5-001-…`) ; format imposé `^(3|4a|4b|4c|5)-\d{3}-[a-z0-9_]+$`, sans `BEGIN`/`COMMIT` ni `PRAGMA foreign_keys` dans le SQL.
   
   Les tables des trois plans sont disjointes. Le schéma de base et les `ALTER` historiques restent dans `migrate()` sans changement.
5. **Hook d'action AJAX (`ajax.go`)** : l'appel à l'aide doit enrichir le résultat d'une action, comme le feront les ruines et les événements du plan 4. Parade (tâche 1) : `registerActionHook(id, h)` (table `actionHooks map[string][]actionHook`), appelée par `init()` dans le fichier de chaque plan ; `"*"` vaut pour toutes les actions. `ajaxAction` appelle les hooks juste après le `WithPlayer` d'un `Apply` réussi, avant la construction de la réponse ; ils renvoient des `[]template.HTML` produits par `ExecuteTemplate`.
6. **`game.State` et `clone()`** : ce plan n'ajoute que `PausedUntil` (une valeur, sans changement dans `clone`). Le conflit avec le plan 4 reste trivial : une ligne ajoutée en fin de struct de chaque côté. Recommandation au plan 4 : regrouper ses champs dans un sous-struct (`World *WorldState`) pour n'ajouter qu'une ligne.
7. **`game/advance.go`** : la pause ajoute **une** ligne au début d'`Advance` (`if advancePaused(s, cfg, now) { return }`) ; la logique est dans `pause.go`. Le plan 4 ajoutera ses événements plus bas. La tâche 7 est la dernière, pour fusionner après le plan 4 si besoin. Elle peut aussi être reportée sans bloquer le reste.
8. **`layout_jeu.tmpl` et `pageBase`** : la tâche 6 ajoute `Options` à `pageBase` et deux `{{if}}` (bannière flash et infobulles). Le plan 5 touchera peut-être `#menu-extras` (Admin) et le plan 4 la bannière d'événement. Parade : les deux `{{if}}` entourent des lignes existantes sans les déplacer, et `Options` est ajouté sur sa propre ligne en fin de struct.
9. **`internal/store/users.go`** : la tâche 6 ajoute `ChangePassword` et `DeleteUser`, en fin de fichier. Le plan 5 (administration des comptes) doit **réutiliser** `DeleteUser`, qui nettoie les tables sociales par cascade, et ne pas écrire sa propre suppression.
10. **`docs/fidelity.md`** : il est généré. Ne pas le régénérer dans la branche ; le régénérer sur `main` après chaque fusion.

**Ordre de fusion conseillé :** 3b → tâche 1 de ce plan (seule, sur `main`) → branches 3-social, 4 et 5 en parallèle → fusion de 3-social (sans la tâche 7 si le plan 4 n'est pas prêt) → plan 4 → tâche 7 → plan 5 (l'audit de fidélité passe en dernier).

---

### Task 1 : (déplacée)

Le socle de parallélisation fait l'objet du plan `2026-11-28-plan-socle.md`, fusionné sur `main` avant ce plan. Ce plan utilise ses règles : migrations nommées `3-…`, `social_routes.go`, gabarits découverts, `registerActionHook`, fragments `bloc_social_*`. `extras.html` revient au plan 4c, `goodies.html` reste ici.

### Task 2 : messagerie (reçus, envoyés, messages automatiques, boîte de 50)

**Files :** N `internal/store/migrate_social.go` (`3-001-messages`) ; N `internal/store/messages.go` ; N `internal/web/social.go` (`socialRoutes`, enregistré par `init()`) ; N `internal/web/messagerie.go` ; N `templates/messagerie.tmpl`, `message.tmpl`, `ecrire_message.tmpl` ; tests `internal/store/messages_test.go`, `internal/web/messagerie_test.go`.

**Schéma :** `messages(id INTEGER PK, to_uid INTEGER NOT NULL REFERENCES users ON DELETE CASCADE, from_uid INTEGER NULL REFERENCES users ON DELETE SET NULL, kind TEXT NOT NULL /* joueur|systeme|invitation|troc */, ref_id INTEGER NULL, subject TEXT NOT NULL, body TEXT NOT NULL, sent_at INTEGER NOT NULL, read_at INTEGER NULL, gone_to INTEGER NOT NULL DEFAULT 0, gone_from INTEGER NOT NULL DEFAULT 0)`, avec un index `(to_uid, gone_to, sent_at)` et un index `(from_uid, gone_from, sent_at)`.

**Store :**
- `SendMessage(from, to, subject, body, now)` :
  - refuse `ErrBoxFull` si le destinataire garde 50 messages reçus ou plus ;
  - refuse `ErrNotAllowed` si les règles de la tâche 3 l'interdisent ; en tâche 2, la règle se limite à l'existence du destinataire et à `from != to`.
- `Notify(to, kind, refID, subject, body, now)` : message automatique (expéditeur NULL). **Rien n'est envoyé** si la boîte dépasse 50 (source : mécaniques §11, `forum:46409`), sans erreur.
- `Inbox(uid)`, `Outbox(uid)`, `Message(uid, id)` (seulement si `uid` est destinataire ou expéditeur), `MarkRead`, `DeleteMessage(uid, id)` (met `gone_to` ou `gone_from` ; la ligne est supprimée quand les deux sont à 1, ou quand `from_uid` est NULL et `gone_to = 1`), `BoxCount(uid)`.

**Pages :**
- `GET /jeu/messagerie.html[?id=0|1]` : balisage de `[J]messagerie.html:269-309` :
  - `#menu-fabrication` Reçus | Envoyés ;
  - `#etat-boite` « Messages stockés : N/50 » ;
  - `#liste-messages > .menu-messages > .message-non-lu > .courrier-table`, avec les en-têtes Sujet, De, Reçu le, Actions (Envoyés : « À », `guess`) ;
  - les lignes dans `.viewport` reprennent les classes `.courrier-*` ; `message-lu` ou `message-non-lu` sur chaque ligne (`guess`).
- `GET /jeu/lire_message.html?id=` (`guess`) : affiche le message et le marque lu, avec garde `crossSite`. Les messages d'invitation et de troc portent leurs boutons (tâches 3 et 5).
- `GET /jeu/ecrire_message.html?a=<uid>[&re=<id>]` et `POST` (`destinataire`, `sujet` ≤ 60 caractères, `corps` ≤ 2000, `guess`) : `formFields` strict, CSRF.
- `POST /jeu/supprimer_message.html` (`id`).

- [ ] Test `TestSendAndReadMessage` : A écrit à B ; B le voit non lu dans Reçus, A le voit dans Envoyés ; la lecture le marque lu.
- [ ] Test `TestInboxCap50` : au 51e message d'un joueur, refus « La boîte de ce survivant est pleine. » (`guess`) ; un `Notify` vers une boîte pleine n'ajoute rien et ne renvoie pas d'erreur.
- [ ] Test `TestMessageOwnership` : C ne peut ni lire ni supprimer un message entre A et B, avec la même réponse que pour un id inconnu.
- [ ] Test `TestDeleteBothSides` : supprimé par A puis par B, la ligne disparaît ; supprimé par B seul, A le voit encore dans Envoyés.
- [ ] Test `TestMessageEscaped` : un sujet `<script>` est rendu échappé.
- [ ] Test `TestMessagerieMarkupMatchesCapture` : présence et ordre de `menu-fabrication`, `etat-boite`, `liste-messages`, `viewport`, et le texte « Messages stockés : 0/50 » pour une boîte vide.
- [ ] Test `TestLireMessageCrossSiteRefused` : `Sec-Fetch-Site: cross-site` → 403, `read_at` inchangé.
- [ ] Commit `feat(social): messagerie`.

### Task 3 : amis, invitations, liste noire, trouver un ami

**Files :** M `internal/store/migrate_social.go` (`3-002-amis`) ; N `internal/store/friends.go` ; N `internal/game/social.go` ; N `internal/web/amis.go` ; N `templates/amis.tmpl`, `liste_noire.tmpl`, `trouver_ami.tmpl`, `bloc_social_amis.tmpl` (`#message-information` et `#menu-fabrication` communs aux trois pages) ; tests `internal/store/friends_test.go`, `internal/game/social_test.go`, `internal/web/amis_test.go`.

**Règles (`game/social.go`) :**
- `MaxFriends(s *State) int` = `clamp(niveau affiché × Appel à l'aide / 10, 3, 300)`. Le niveau affiché est `Level-1` (plan 3b). Sources : `Aptitudes.wiki:30`, mécaniques §10 (`forum:46409`) ; « 1/3 amis » au niveau 0 dans `[J]amis.html:286`.
- Constantes avec leur source : `MinFriends = 3`, `MaxFriendsCap = 300`, `MaxStars = 5`.

**Schéma :**
- `friends(owner INTEGER REFERENCES users ON DELETE CASCADE, friend INTEGER REFERENCES users ON DELETE CASCADE, stars INTEGER NOT NULL DEFAULT 0 CHECK (stars BETWEEN 0 AND 5), since INTEGER NOT NULL, PRIMARY KEY(owner, friend))` : deux lignes par amitié, pour que chacun classe l'autre ; 0 étoile = « Nouveau ».
- `friend_invites(id INTEGER PK, from_uid …, to_uid …, created_at, UNIQUE(from_uid, to_uid))`.
- `blacklist(owner …, blocked …, since, PRIMARY KEY(owner, blocked))`.

**Store :**
- `Invite(from, to, now)` :
  - refuse si `from == to`, s'ils sont déjà amis, si `from` est dans la liste noire de `to`, si `to` bloque les demandes d'amitié (option de la tâche 6 : la colonne est lue si la table existe, sinon on considère « non bloqué »), ou si `from` a atteint sa limite ;
  - le message de refus est neutre (Review Focus 4) ;
  - envoie un `Notify(kind=invitation, ref=id)` au destinataire.
- `AcceptInvite(uid, inviteID, maxOwn, maxOther)` : vérifie les **deux** limites et crée les deux lignes `friends` dans une transaction ; l'invitation est supprimée. Les maxima sont calculés par l'appelant à partir des deux états (lus sans verrou : la limite est souple, `guess`).
- `RefuseInvite`, `BlacklistFromInvite` (refuse et ajoute en liste noire).
- `RemoveFriend(uid, friend)` retire les deux lignes.
- `SetStars`, `Friends(uid, stars)`, `Blacklist(uid)`, `Unblacklist`, `FindByLogin(login)` (insensible à la casse, comme `users.login`).
- Mettre en liste noire un ami retire aussi l'amitié (`guess`).

**Pages** (balisage de `[J]amis.html:269-306`, `liste_noire.html`, `trouver_ami.html:293-299`) :
- `#message-information` « Vous avez **N/M amis** et vous vous trouvez en **B-3** sur **Shaolan**. (`span#rechercheAmi` « Vous voulez chercher un ami? ») », avec la case et l'île du joueur connecté ;
- `#menu-fabrication` : 5 étoiles … 1 étoile, Nouveau (`?nb=5…0`), Liste noire.
- `GET /jeu/amis.html?nb=` : liste des amis de ce rang (`guess` : la capture n'en montre aucun). Fiche d'ami : pseudo, case, île, dernière connexion (`players.updated_at`) (mécaniques §11), et les liens Écrire, Proposer un troc, Supprimer.
- `SupprimerAmi(id, nom, courante)` du rétro → `GET /jeu/supprimer_ami.html?ami=&nb=` (garde `crossSite`).
- Changement d'étoiles : `POST /jeu/amis.html` (`ami`, `etoiles`, `guess`).
- `GET /jeu/liste_noire.html` avec `SupprimerListeNoire(id, nom)` → `GET /jeu/supprimer_liste_noire.html?ami=` (`crossSite`).
- `GET|POST /jeu/trouver_ami.html` : `form#form-recherche-ami` (`login`, `submit` « Rechercher »). Résultat dans le second `#message` : « Ce survivant n'existe pas. » ou pseudo + bouton « Lui proposer d'être votre ami » → `POST /jeu/inviter_ami.html` (`guess`).
- Message d'invitation dans la messagerie : boutons Accepter, Refuser, Liste noire → `POST /jeu/invitation.html` (`id`, `choix`).
- Règle de messagerie ajoutée à `SendMessage` : seulement entre amis (`650km.wiki:59`), et jamais vers quelqu'un qui vous a mis en liste noire.

- [ ] Test `TestMaxFriends` : niveau affiché 0 → 3 ; niveau 20 et Appel 30 → 60 ; niveau 100 et Appel 30 → 300.
- [ ] Test `TestInviteAcceptCreatesBothSides` : après acceptation, A et B se voient en « Nouveau » ; l'invitation et son message d'invitation disparaissent.
- [ ] Test `TestInviteRefusedWhenFull` : B à 3/3 ne peut pas accepter ; A à 3/3 ne peut pas inviter ; aucune ligne `friends` créée.
- [ ] Test `TestBlacklistBlocksInviteAndMessage` : C en liste noire de A ne peut ni l'inviter ni lui écrire, avec le message neutre.
- [ ] Test `TestRemoveFriendBothSides`, `TestSetStarsBounds` (6 étoiles refusé).
- [ ] Test `TestFindFriendCaseInsensitive` : « robinson » trouve `Robinson`.
- [ ] Test `TestAmisMarkupMatchesCapture` : texte « Vous avez 0/3 amis et vous vous trouvez en … », liens du `#menu-fabrication` dans l'ordre de la capture, `form#form-recherche-ami` avec `login` et `submit`.
- [ ] Test `TestSupprimerAmiCrossSiteRefused`.
- [ ] Commit `feat(social): amis, invitations et liste noire`.

### Task 4 : appel à l'aide sur la case (« Chercher des survivants »)

**Files :** N `internal/store/presence.go` ; N `internal/game/social.go` (fonction `SurvivorChance`, ajoutée au fichier de la tâche 3) ; N `internal/web/survivants.go` (hook `registerActionHook("chercher_des_survivants", …)`) ; N `templates/bloc_social_survivants.tmpl` ; tests `internal/store/presence_test.go`, `internal/web/survivants_test.go`.

L'action existe depuis le plan 3b (`retro_id: 19`, son coût en énergie et le message « Vous n'avez trouvé aucun survivant »). Ce plan lui donne son effet, sans toucher `data/actions.yaml` ni `ajax.go`.

- **Joueurs sur la case** (sûr : `650km.wiki:57`, « listera les joueurs présents sur la case ») : les joueurs dont `Pos` est égal à celle du chercheur, en excluant le chercheur lui-même, les joueurs en pause et les relations en liste noire dans un sens comme dans l'autre.
- **Survivant de passage** (`guess`, mécaniques §11) : avec la probabilité `SurvivorChance(appel) = 0,05 + 0,01 × Appel à l'aide`, un joueur tiré au hasard parmi ceux de la même île qui se trouvent sur une case de site de crash ou de ruines et dont `players.updated_at` date de moins de 24 h. C'est une approximation de « présent dans les dernières 24 h », documentée dans le gabarit. Le plan 4 pourra doubler cette chance pendant le « Week-end criage » (`Mini-évènements.wiki:84`) en lisant un multiplicateur, **pas dans ce plan**.
- **Requête** : `presence.go` lit `json_extract(state_json, '$.Pos.Island')`, `'$.Pos.Row'`, `'$.Pos.Col'`, `'$.PausedUntil'` et `updated_at`. Il n'y a ni nouvelle table ni modification de `WithPlayer`. La requête est faite en lecture **hors** du verrou du joueur. Le tirage utilise le RNG injecté (`s.rng`).
- **Rendu** : remplace le message « aucun survivant » quand quelqu'un est trouvé. Chaque joueur est affiché avec son pseudo, la mention « déjà votre ami » ou un formulaire `POST /jeu/inviter_ami.html` avec `_csrf` (`guess`, résultat non capturé). Ce rendu va dans le bloc résultat de la réponse `###RAWR###`.

- [ ] Test `TestSurvivorsOnSameCell` : A et B sur Shaolan B-3, C sur B-4 ; A cherche → B listé, C absent, A absent.
- [ ] Test `TestSurvivorsExcludeBlacklistAndPause` : B dans la liste noire de A et D en pause ne sont pas listés.
- [ ] Test `TestSurvivorChanceDraw` : avec un RNG forcé sous `0,05 + 0,01 × 10`, un joueur de passage sur un site de crash de l'île est trouvé ; au-dessus, il ne l'est pas ; un joueur vu il y a 25 h ne l'est jamais.
- [ ] Test `TestSurvivorsAjaxBlockCount` : la réponse a le même nombre de blocs `###RAWR###` que la fixture du plan 3b, et le pseudo est échappé.
- [ ] Test `TestSurvivorsNoneMessage` : seul sur l'île → « Vous n'avez trouvé aucun survivant ».
- [ ] Commit `feat(social): chercher des survivants liste les joueurs de la case`.

### Task 5 : trocs entre amis sur la même case (atomiques)

**Files :** M `internal/store/migrate_social.go` (`3-003-trocs`) ; M `internal/store/players.go` (`WithPlayers`, ajout en fin de fichier) ; N `internal/store/trades.go` ; N `internal/game/trade.go` ; N `internal/web/trocs.go` ; N `templates/trocs.tmpl`, `troc.tmpl`, `proposer_troc.tmpl` ; tests `internal/store/trades_test.go`, `internal/game/trade_test.go`, `internal/web/trocs_test.go`.

**Règles (`game/trade.go`) :**
- Constantes sourcées (mécaniques §11, `forum:46409`) :
  - `TradesPerDay = 2` (« Vous pouvez encore effectuer **2** proposition(s) », `[J]trocs.html:278`) ;
  - `TradeMaxTotal = 200` et `TradeMaxPerResource = 100` (par côté) ;
  - `TradeExpiry = 5 × 24 h` ;
  - `TradeResetHour = 4` (tâches quotidiennes de 4 h 00, `forum:33087`, Europe/Paris).
- Seules les **ressources** sont échangeables (`c.Resources` : base, chimiques, minérales, végétales). Livres, artefacts, bidouilles, objets de quête et équipement (`c.Items`) sont refusés.
- `ValidateOffer(c, give, want map[string]int) error` : ids connus, quantités de 1 à 100, totaux ≤ 200 par côté, au moins une unité donnée (`guess`).
- `ApplyTrade(from, to *State, c, cfg, give, want, now) (Result, Result, error)` :
  - travaille sur `clone(*from)` et `clone(*to)` et applique `Advance` aux deux ;
  - refuse si l'un est en coma ou en pause, si `from.Pos != to.Pos`, ou si les stocks ne suffisent pas **après** péremption ;
  - ne recopie les deux clones dans `*from` et `*to` qu'après le succès de toutes les vérifications.

**Store :**
- `WithPlayers(a, b int64, fn func(ctx context.Context, c *sql.Conn, sa, sb *game.State) error) error` :
  - refuse `a == b` ;
  - verrouille `userLock(min)` puis `userLock(max)` ;
  - lit les deux états dans une transaction `immediate`, appelle `fn`, puis écrit les deux états avec `updated_at`.
- Schéma : `trades(id INTEGER PK, from_uid …, to_uid …, give_json TEXT, want_json TEXT, island TEXT, cell TEXT /* case du proposant à la création, colonne « Position » */, created_at, expires_at, state TEXT CHECK (state IN ('en_attente','acceptee','refusee','annulee','expiree')), decided_at NULL)`, avec un index `(to_uid, state)` et un index `(from_uid, created_at)`.
- `ProposeTrade(from, to, give, want, pos, now)` :
  - exige l'amitié ;
  - compte les propositions de `from` créées depuis le dernier 4 h 00 de Paris, annulées comprises (`guess`), et refuse au-delà de 2 ;
  - envoie un `Notify(kind=troc)`.
- `AcceptTrade(uid, id, now, apply)` dans `WithPlayers(from, to)` : `UPDATE trades SET state='acceptee' … WHERE id=? AND to_uid=? AND state='en_attente' AND expires_at > ?`. Si `RowsAffected` ≠ 1, c'est un refus. Sinon, `apply` est appelé puis le message au proposant est envoyé, **dans la même transaction**.
- `RefuseTrade`, `CancelTrade` (par le proposant), `ExpireTrades(now)` : expiration paresseuse, appelée en tête de `trocs.html` et de `messagerie.html`, avec un `Notify` de refus au proposant (« Votre proposition de troc a expiré », `guess` ; rien si la boîte est pleine, sourcé).

**Pages :**
- `GET /jeu/trocs.html` : balisage de `[J]trocs.html:269-303`. `#message-information` « Vous êtes en **B-3** sur **Shaolan**. Vous pouvez encore effectuer **N** proposition(s) de troc. » ; `#liste-messages` avec les en-têtes De, Position, Reçu le, Etat de la proposition ; les lignes dans `.viewport` (`guess`). Les propositions reçues et envoyées sont affichées ensemble, le sens étant indiqué par la colonne De (`guess`).
- `GET /jeu/troc.html?id=` (`guess`) : détail, avec Accepter et Refuser (destinataire) ou Annuler (proposant) → `POST /jeu/troc.html` (`id`, `choix`). Sur une autre case : message « Vous devez être sur la même case que ce survivant pour accepter. » (`guess`).
- `GET|POST /jeu/proposer_troc.html?ami=` (`guess`) : une ligne par ressource possédée (donner) et une ligne par ressource connue (demander), avec les champs `donne_<id>` et `demande_<id>`. Le parsing est strict : tout champ inconnu, répété ou non entier est refusé.

- [ ] Test `TestTradeConservesResources` : après acceptation, la somme de chaque ressource sur A et B est inchangée, et chaque côté a bien reçu ce qui était prévu.
- [ ] Test `TestTradeRefusedLeavesBothUntouched` : stock insuffisant chez B → `state_json` de A et de B identiques octet pour octet, troc toujours `en_attente`.
- [ ] Test `TestTradeNeedsSameCell` : A en B-3 et B en B-4 → refus ; B revient en B-3 → acceptation.
- [ ] Test `TestTradeResourcesOnly` : un livre ou un artefact dans l'offre est refusé ; 101 unités d'une ressource ou 201 au total sont refusées.
- [ ] Test `TestTradesPerDayResetAt4` : 3e proposition à 3 h 59 refusée, acceptée à 4 h 00 (Paris, horloge injectée, passage à l'heure d'hiver compris).
- [ ] Test `TestTradeExpiresAfter5Days` : à J+5, la proposition passe `expiree`, le proposant reçoit le message, l'acceptation est refusée.
- [ ] Test `TestAcceptTradeConcurrent` (`-race`) : 20 goroutines acceptent le même troc → une seule application, les stocks finaux sont ceux d'un seul échange.
- [ ] Test `TestWithPlayersNoDeadlock` (`-race`, délai max 5 s) : `WithPlayers(a,b)` et `WithPlayers(b,a)` en boucle concurrente ; et en même temps `WithPlayer(a)` (action de ramassage) sans perte de mise à jour.
- [ ] Test `TestTradeSpoilageBeforeCheck` : une ressource périssable qui tombe à 0 au passage de minuit rend le troc impossible, et le refus est propre.
- [ ] Test `TestTrocsMarkupMatchesCapture` : texte « Vous pouvez encore effectuer 2 proposition(s) de troc. » et en-têtes De, Position, Reçu le, Etat de la proposition.
- [ ] Commit `feat(social): trocs atomiques entre amis sur la même case`.

### Task 6 : profil, correcteur de compte, options (sans la pause)

**Files :** M `internal/store/users.go` (`ChangePassword`, `DeleteUser`, en fin de fichier) ; M `internal/store/migrate_social.go` (`3-004-options`) ; N `internal/store/options.go` ; N `internal/web/compte.go` ; N `templates/profil.tmpl`, `reparer_compte.tmpl`, `options.tmpl` ; M `internal/web/pages.go` (`pageBase.Options`, lu dans `chrome`) ; M `templates/layout_jeu.tmpl` (deux `{{if}}`) ; copie octet pour octet de `profil_vertical.jpg`, `desactiver-header_flash.jpg`, `desactiver-infos-bulles.jpg`, `bloquer_demande_amities.jpg`, `se-mettre-en-pause.jpg`, `se-desinscrire.jpg` depuis `sources/retro/…/assets/media/7/images/` ; tests `internal/store/options_test.go`, `internal/web/compte_test.go`.

**Profil** (`[C]profil.html:268-345`, sans Patreon) :
- `#fond-inscription > img profil_vertical.jpg`, `.inscription` et le `<style>` correctif de la capture ;
- « Informations de connexion » : Login + « (ID: n) » **du joueur connecté**, `ancienPassword`, `password`, `password2`, bouton « Valider » ; formulaire POST vers la même URL avec CSRF ;
- « Informations personnelles » (e-mail) **omise** (Global Constraints) ;
- « Outil - Correcteur de compte » : liens `/jeu/reparer_compte.html` et `/jeu/vider_cache.html`.
- `ChangePassword(uid, old, new)` : bcrypt ; les règles de longueur sont celles de `Register` ; il supprime les **autres** sessions du joueur et garde la session courante (`guess`). Messages : « Mot de passe actuel incorrect. », « Les deux mots de passe ne correspondent pas. », « Votre profil a été mis à jour. » (`guess`).
- `GET /jeu/reparer_compte.html` (garde `crossSite`) : applique `game.Repair` dans `WithPlayer` et affiche le texte de `[C]reparer_compte.html:266-277` (« Votre compte ne comportait pas d'erreur »… ou « Votre compte a été réparé », `guess`, si `Repair` a modifié quelque chose). Le lien « Retour au jeu » mène à `/jeu/jouer.html`. La mention du forum est remplacée par « l'administrateur » (`guess`).
- `/jeu/vider_cache.html` : même page que `reparer_compte` (`guess`).

**Options** (`[J]options.html:266-395`) :
- schéma : `user_options(user_id PK REFERENCES users ON DELETE CASCADE, no_flash INTEGER DEFAULT 0, no_bulles INTEGER DEFAULT 0, block_invites INTEGER DEFAULT 0)` ;
- `?action=flash|bulles|amitie` inverse l'option (garde `crossSite`) et redirige vers `options.html` avec un flash.
- Images : la capture ne montre que l'état « désactiver ». L'état inverse réutilise la même image avec un texte « (désactivé) » (`guess`) tant qu'aucune capture ne le montre.
- **En-têtes flash désactivés** : `layout_jeu.tmpl` n'émet pas `object#banniereobj` (`{{if not .Options.NoFlash}}`).
- **Infobulles désactivées** : après `divers.js`, le gabarit ajoute `<script>function affiche(){return false;}</script>` (`guess` : neutralise toutes les infobulles sans toucher aux gabarits qui appellent `affiche()`).
- **Bloquer les demandes d'amitié** : lu par `Invite` (tâche 3). On peut toujours envoyer des invitations (texte de la capture).
- **Désinscription** :
  - section reprise sans le paragraphe Patreon ;
  - le `confirm()` d'origine mène à un formulaire `POST /jeu/options.html` (`action=desinscription`, `password`, CSRF) au lieu du lien par e-mail (`guess`) ;
  - `DeleteUser(uid)` dans une transaction : `users` → cascade sur `players`, `sessions`, `friends`, `friend_invites`, `blacklist`, `trades`, `user_options` et les messages reçus ; les messages envoyés gardent `from_uid` NULL ;
  - un compte admin ne peut pas se désinscrire (`guess`, évite de perdre l'accès admin).
- Mode pause : section affichée, mais l'action n'est branchée qu'en tâche 7. D'ici là, elle répond « Bientôt disponible » (`guess`).

- [ ] Test `TestProfilShowsOwnLoginOnly` : la page contient le login et l'id du joueur connecté, et aucun champ `joueur.email`.
- [ ] Test `TestChangePassword` : ancien mot de passe faux → refus, hash inchangé ; confirmation différente → refus ; succès → nouvelle connexion possible, autres sessions supprimées, session courante gardée.
- [ ] Test `TestReparerCompte` : un état avec un inventaire négatif est réparé, et le message correspond au cas ; garde `crossSite`.
- [ ] Test `TestOptionsToggle` : `?action=bulles` deux fois revient à l'état initial ; `cross-site` → 403 sans changement.
- [ ] Test `TestNoFlashHidesBanner`, `TestNoBullesNeutralisesAffiche`.
- [ ] Test `TestBlockInvitesOption` : B bloque les demandes ; A ne peut pas l'inviter (message neutre) ; B peut toujours inviter A.
- [ ] Test `TestDeleteUserCascades` : après désinscription de B, aucune ligne sociale ne référence B ; les messages que B a envoyés à A restent, avec « Survivant disparu » ; le troc en attente entre A et B a disparu ; B ne peut plus se connecter.
- [ ] Test `TestOptionsMarkupMatchesCapture` : titres « Options graphiques », « Option de jeu », « Mode pause », « Désinscription » dans l'ordre, et aucune occurrence de « Patreon ».
- [ ] Commit `feat(social): profil, correcteur de compte et options`.

### Task 7 : mode pause (3 jours minimum)

**Files :** M `internal/game/state.go` (champ `PausedUntil time.Time \`json:",omitzero"\``, sur sa propre ligne en fin de struct) ; M `internal/game/advance.go` (une ligne en tête d'`Advance`) ; N `internal/game/pause.go` ; M `internal/web/compte.go` (`?action=pause`, sortie de pause) ; M `internal/web/pages.go` (garde pause à côté de la garde coma de 3b) ; tests `internal/game/pause_test.go`, `internal/web/pause_test.go`.

Source : `[J]options.html:277, 362-363`. On ne peut pas reprendre avant 3 jours complets. Pendant la pause, le joueur retourne à son campement, ne perd plus de ressources, ne tombe pas malade et ne peut pas être attaqué.

- `game.Pause(s, c, cfg, now)` : applique `Advance` jusqu'à `now`, puis place le joueur à son campement, ou sur sa case de départ s'il n'en a pas (`guess`). Il pose `PausedUntil = now + 72 h` et un marqueur « en pause ». Refusé pendant le coma (`guess`).
- `advancePaused(s, cfg, now) bool` : tant que la pause est active, les horloges (`LastHour`, `LastEnergy`, `LastDay`) suivent `now` sans aucun effet : pas de décroissance, de péremption, de maladie ni de régénération (`guess` pour la régénération). Les points boutique continuent d'être versés (`guess` : la boutique est hors jeu, plan 3a).
- `game.Unpause(s, now)` : refusé avant `PausedUntil` (« Vous pourrez reprendre le jeu le … »). Ensuite, la pause cesse et les horloges repartent de `now`. La sortie est **manuelle** (`guess` : « vous ne pourrez plus en sortir avant 3 jours »).
- Web : la confirmation `Pause()` de la capture mène à `?action=pause` (garde `crossSite`). Pendant la pause, toute page `/jeu/` sauf `options.html`, `profil.html`, `messagerie.html`, `boutique.html` et `goodies.html` affiche le message de pause et le bouton « Reprendre le jeu » (`guess`). Les actions AJAX répondent par le message de pause. Les trocs et la recherche de survivants excluent les joueurs en pause (tâches 4 et 5).

- [ ] Test `TestPauseFreezesVitals` : pause, puis 3 jours plus tard → jauges, stocks périssables et maladie identiques.
- [ ] Test `TestPauseReturnsToCamp` : avec campement → `Pos == Camp` ; sans campement → case de départ.
- [ ] Test `TestUnpauseTooEarly` : à `PausedUntil - 1 s` → refus, état inchangé ; à `PausedUntil` → sortie, et la première heure suivante applique la décroissance normale, sans rattrapage des 3 jours.
- [ ] Test `TestPausedActionsRefused` : action AJAX, troc et déplacement refusés ; boutique accessible.
- [ ] Test `TestOldStateNoPause` : un état JSON sans `PausedUntil` se charge et n'est pas en pause.
- [ ] Commit `feat(social): mode pause de trois jours`.

### Task 8 : fonds d'écran (goodies) et audit vie privée des pages sociales

**Files :** N `internal/web/goodies.go`, `templates/goodies.tmpl` ; N `assets/media/7/images/wallpapers/**` (copie octet pour octet depuis `sources/retro/2026-11-28-jeu/assets/media/7/images/wallpapers/`) ; N `internal/web/social_privacy_test.go` ; tests.

- `GET /jeu/goodies.html` : `[J]goodies.html:287-339` repris tel quel, avec « Fonds d'écran » et `#wallpapers > .wallpaper` × 4. Les URL `https://650km.nemopointisland.com/media/7/…` deviennent `/media/7/…`. Le script `changeWallpaper` est conservé.
  - Seule la couleur blanche du fond n° 2 est capturée. Les liens des autres couleurs (`bleu`, `jaune`, `noir`, `rose`, `vert`) ne sont affichés que si leurs fichiers existent dans `assets/` ; le test le vérifie. Une capture complémentaire est à demander.
- `extras.html` (tickets à gratter, tir aux lapins), `classement_semaine_lapin.html` et `historique_lapin.html` restent « Bientôt » : ils relèvent du plan 4 (stèle et tickets, §5.6 phase 4), et leur contenu n'est pas capturé.
- **Audit vie privée** : `TestNoCapturedIdentity` extrait au moment du test, par expression régulière, le login et l'« (ID: n) » de `sources/retro/2026-11-28-coma/pages/jeu/profil.html`, ainsi que l'`id=` de `Desinscrire()` dans `options.html`. Il vérifie qu'aucune de ces valeurs n'apparaît dans `internal/web/templates/`, `internal/**/testdata/`, `data/` et les réponses des pages sociales rendues pour un joueur de test. Il est sauté si la capture est absente. Les valeurs ne sont jamais écrites dans le dépôt.
- `TestNoForbiddenRetroContent` (plan 3b) est étendu aux nouvelles pages : amis, liste_noire, trouver_ami, messagerie, trocs, profil, options, reparer_compte, goodies.

- [ ] Test `TestGoodiesWallpapers` : 4 `.wallpaper` ; chaque `href` et chaque `src` répond 200 ; aucun lien vers une couleur non capturée.
- [ ] Test `TestNoCapturedIdentity`.
- [ ] Test `TestSocialPagesNoForbiddenContent`.
- [ ] Test `TestSocialPagesUTF8` : aucune séquence « Ã© » ni « Ã¨ » dans les pages rendues.
- [ ] Parcours manuel à deux comptes (deux navigateurs) : invitation → acceptation → message → les deux sur la même case → troc accepté → stocks vérifiés. Captures d'écran côte à côte avec `[J]amis.html`, `[J]messagerie.html` et `[J]trocs.html`.
- [ ] Commit `feat(social): fonds d'écran et audit des données personnelles`.

---

**Captures complémentaires à demander au joueur autonome** (pour réduire les `guess`) : une liste d'amis non vide et une fiche d'ami ; un message reçu, sa lecture et le formulaire d'écriture ; une invitation reçue ; le formulaire de proposition de troc et le détail d'un troc ; la réponse brute `###RAWR###` de « Chercher des survivants » (id 19) ; les images « activer » des options ; les couleurs du fond d'écran n° 2. Les données personnelles des autres joueurs visibles dans ces captures restent hors du dépôt (§19).

Hors plan : les tickets à gratter, le tir aux lapins et le « Week-end criage » (plan 4) ; la modération des messages et la gestion des comptes par l'admin (plan 5, qui réutilise `DeleteUser`) ; les e-mails.
