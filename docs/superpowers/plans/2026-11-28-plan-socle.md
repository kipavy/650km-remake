# Plan socle — points d'accroche communs aux plans 3 social, 4 et 5 : plan d'implémentation

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal :** poser, sur `main` et en une seule tâche, les mécanismes partagés qui permettent d'exécuter **en parallèle** les plans 3 social, 4 monde vivant et 5 admin et audit dans des worktrees séparés, sans conflit sur `server.go`, `public.go`, `pages.go`, `store/db.go` ni `ajax.go`. Ce plan ne change aucun comportement visible.

**Prérequis :** le plan 3b est fusionné.

**Règles pour les plans 3, 4 et 5 :**
- chaque plan déclare ses tables par `store.register("<plan>-<nnn>-<nom>", sql)`, dans un fichier qui lui est propre (`internal/store/schema_<plan>.go`) ;
- il enregistre ses routes par `routeGroups = append(routeGroups, func(s *server){...})`, dans son fichier `internal/web/<plan>_routes.go` ;
- ses gabarits sont trouvés automatiquement : il ne modifie pas `public.go` ;
- un plan qui sert une URL de la page « Bientôt » la remplace sans toucher `bientotPages` ;
- les effets après une action passent par `actionHooks` ;
- plages de `retro_id` devinés réservées : 3 social 1500–1999, sauf 1990–1999 pour les actions intégrées ; 4a 2000–2499 ; 4b 3000–4999 ; 4c 5000–5999 ; 5 aucune ;
- les plages de `retro_id` ne concernent que les **actions** (`data/actions.yaml`, URL `action.html?id=`). Les ids devinés des objets (`utiliser.html`, 3000–3060) et des recettes (`fabricable`, 5000+) sont d'**autres espaces de noms**, sans conflit avec ces plages. `TestDataRetroIDRanges` (`internal/content/content_test.go`, table `retroIDRanges`) échoue si un id deviné d'action sort des plages : base 1000–1038, 3 social 1500–1989, 4a 2000–2499, 4b 3000–4999, 4c 5000–5999 (1990–1999 : actions intégrées). Un plan qui ajoute des actions étend la table seulement si sa plage n'y figure pas déjà ;
- répartition des pages « Bientôt » : `extras.html` (tickets à gratter, stèle) → plan 4c ; `goodies.html` et les fonds d'écran → plan 3 social.

### Task 1 : socle de parallélisation (migrations nommées, groupes de routes, gabarits découverts, hooks d'action)

**Files :** N `internal/store/migrations.go` ; M `internal/store/db.go` (appel de `applyMigrations` à la fin de `migrate`) ; M `internal/web/server.go` (`routeGroups`, `s.handle`) ; M `internal/web/public.go` (`loadTemplates` par glob) ; M `internal/web/pages.go` (boucle « Bientôt » sur les chemins non servis) ; M `internal/web/ajax.go` (`actionHooks`) ; tests `internal/store/migrations_test.go`, `internal/web/socle_test.go`.

Aucune fonctionnalité visible. **Fusionner sur `main` avant de lancer les plans 4 et 5.**

- `type migration struct{ name, sql string }`, `var migrations []migration`, `func register(name, sql string)` (panique sur un nom dupliqué), `applyMigrations(db)` :
  - crée `schema_migrations` ;
  - applique dans l'ordre lexicographique les noms absents, chacune dans une transaction avec son insertion dans `schema_migrations` ;
  - une migration en échec est annulée, et `Open` renvoie l'erreur.
- `routeGroups []func(*server)`. `s.handle(pattern string, h http.Handler)` enregistre dans `mux` et note le chemin dans `s.served`. `routes()` enregistre les routes existantes, puis appelle chaque groupe, puis « Bientôt » pour les `bientotPages` **non servis**.
- `loadTemplates` : glob de `templates/*.tmpl` ; gabarits publics = `publicPages` ; partagés = `layout_*`, `blocs_*`, `bloc_*` et `inventaire_commun` (fragments inclus dans chaque page de jeu).
- `type actionHook func(s *server, r *http.Request, uid int64, st *game.State, res *game.Result) []string` (blocs HTML supplémentaires pour le bloc résultat) ; `var actionHooks = map[string]actionHook{}`. `ajaxAction` appelle `actionHooks[actionID]` après un `Apply` réussi, **hors** du verrou du joueur.

- [ ] Test `TestMigrationsAppliedOnce` : deux `Open` successifs sur le même fichier n'appliquent une migration de test qu'une fois ; `schema_migrations` contient son nom.
- [ ] Test `TestMigrationFailureRollsBack` : une migration au SQL invalide fait échouer `Open`, et aucune table partielle ne reste.
- [ ] Test `TestMigrationOrderByName` : `b-x` enregistrée avant `a-y` est appliquée après.
- [ ] Test `TestOldDatabaseOpens` : une base créée avec le schéma du plan 3b (fixture SQL) s'ouvre, et ses joueurs se chargent.
- [ ] Test `TestRouteGroupServedSkipsBientot` : un groupe de test qui sert `/jeu/amis.html` remplace la page « Bientôt » sans panique de `ServeMux`.
- [ ] Test `TestTemplatesDiscovered` : toutes les pages de `jeuPages` d'avant se chargent toujours, et un gabarit ajouté au dossier est servi sans modifier `public.go`.
- [ ] Test `TestActionHookCalled` : un hook enregistré pour une action reçoit le résultat, et son bloc apparaît dans la réponse `###RAWR###` sans changer le nombre de blocs.
- [ ] Test `TestDataRetroIDRanges` (package `content`) : voir les règles.
- [ ] Commit `refactor: migrations nommées, groupes de routes et hooks d'action pour les plans parallèles`.

