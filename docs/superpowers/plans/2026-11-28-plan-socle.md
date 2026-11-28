# Plan socle — points d'accroche communs aux plans 3 social, 4 et 5 : plan d'implémentation

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal :** poser, sur `main` et en une seule tâche, les mécanismes partagés qui permettent d'exécuter **en parallèle** les plans 3 social, 4 monde vivant et 5 admin et audit dans des worktrees séparés, sans conflit sur `server.go`, `public.go`, `pages.go`, `store/db.go` ni `ajax.go`. Ce plan ne change aucun comportement visible.

**Prérequis :** le plan 3b est fusionné.

**Règles pour les plans 3, 4 et 5 :**
- chaque plan déclare ses tables par `store.register("<plan>-<nnn>-<nom>", sql)` (`register` panique si le nom ne respecte pas `^(3|4a|4b|4c|5)-\d{3}-[a-z0-9_]+$` ; le SQL d'une migration ne contient ni `BEGIN`/`COMMIT` (elle tourne déjà en transaction) ni `PRAGMA foreign_keys` (sans effet en transaction)), dans un fichier qui lui est propre (`internal/store/schema_<plan>.go`) ;
- il enregistre ses routes par `routeGroups = append(routeGroups, func(s *server){...})` depuis un `init()` de son fichier `internal/web/<plan>_routes.go`, avec des **motifs exacts** (`"GET /jeu/amis.html"`) et **toujours par `s.handle`** (ou `s.handleFunc`), jamais par `s.mux.Handle` : seul `s.handle` note le chemin servi, et sans lui la page « Bientôt » se superpose et fait paniquer le `ServeMux` ;
- ses gabarits sont trouvés automatiquement : il ne modifie pas `public.go`. Un fragment partagé s'appelle `bloc_<plan>_*.tmpl` (`bloc_social_*`, `bloc_monde_*`, `bloc_admin_*`) et ses `define` portent le même préfixe. `loadTemplatesFS` relève les noms définis par chaque fichier et **panique** si un nom apparaît dans deux fichiers d'une même page (seul `content` se répète, une fois par page) ;
- un plan qui sert une URL de la page « Bientôt » la remplace sans toucher `bientotPages` ;
- les effets après une action passent par `registerActionHook(id, h)` (voir la Task 1 pour les règles : `[]template.HTML` produits par `ExecuteTemplate`, jamais par concaténation) ;
- plages de `retro_id` devinés réservées : 3 social 1500–1999, sauf 1990–1999 pour les actions intégrées ; 4a 2000–2499 ; 4b 3000–4999 ; 4c 5000–5999 ; 5 aucune ;
- les plages de `retro_id` ne concernent que les **actions** (`data/actions.yaml`, URL `action.html?id=`). Les ids devinés des objets (`utiliser.html`, 3000–3060) et des recettes (`fabricable`, 5000+) sont d'**autres espaces de noms**, sans conflit avec ces plages. `TestDataRetroIDRanges` (`internal/content/content_test.go`, table `retroIDRanges`) échoue si un id deviné d'action sort des plages : base 1000–1038, 3 social 1500–1989, 4a 2000–2499, 4b 3000–4999, 4c 5000–5999 (1990–1999 : actions intégrées). Un plan qui ajoute des actions étend la table seulement si sa plage n'y figure pas déjà ;
- répartition des pages « Bientôt » : `extras.html` (tickets à gratter, stèle) → plan 4c ; `goodies.html` et les fonds d'écran → plan 3 social.

### Task 1 : socle de parallélisation (migrations nommées, groupes de routes, gabarits découverts, hooks d'action)

**Files :** N `internal/store/migrations.go` ; M `internal/store/db.go` (`migrate` : schéma de base en transaction `BEGIN IMMEDIATE`, puis `applyMigrations` ; nouvel essai de `Open` sur `SQLITE_BUSY`, `busy_timeout` avant le passage en WAL) ; M `internal/web/server.go` (`routeGroups`, `s.handle`, `servedGET`, boucle « Bientôt » sur les chemins non servis) ; M `internal/web/public.go` (`loadTemplatesFS` par glob, détection des `define` en double) ; M `internal/web/ajax.go` (`registerActionHook`) ; M `internal/content/content_test.go` (`TestDataRetroIDRanges`) ; M `internal/web/layout_test.go`, `coma_test.go` (les pages servies par un plan sont exclues des tests « Bientôt ») ; tests `internal/store/migrations_test.go`, `internal/web/socle_test.go`. `pages.go` n'est pas modifié.

Aucune fonctionnalité visible. **Fusionner sur `main` avant de lancer les plans 4 et 5.**

- `type migration struct{ name, sql string }`, `var migrations []migration`, `func register(name, sql string)` (panique sur un nom dupliqué), `applyMigrations(db)` :
  - crée `schema_migrations` ;
  - applique dans l'ordre lexicographique les noms absents ; chacune sur une seule connexion en `BEGIN IMMEDIATE`, avec une revérification « déjà appliquée » dans la transaction (des `Open` simultanés ne l'appliquent qu'une fois) et son insertion dans `schema_migrations` ;
  - une migration en échec est annulée, et `Open` renvoie l'erreur.
- `routeGroups []func(*server)`. `s.handle(pattern string, h http.Handler)` enregistre dans `mux` et note le chemin dans `s.served`. `routes()` enregistre les routes existantes, puis appelle chaque groupe, puis « Bientôt » pour les `bientotPages` **non servis**.
- `loadTemplates` : glob de `templates/*.tmpl` ; gabarits publics = `publicPages` ; partagés = `layout_*`, `blocs_*`, `bloc_*` et `inventaire_commun` (fragments inclus dans chaque page de jeu).
- `type actionHook func(s *server, r *http.Request, uid int64, st *game.State, res *game.Result) []template.HTML` ; `var actionHooks = map[string][]actionHook{}` ; `func registerActionHook(id string, h actionHook)`. Les hooks `"*"` (toutes les actions) passent d'abord, puis ceux de l'action, chacun dans l'ordre d'enregistrement. `ajaxAction` les appelle **juste après** le `WithPlayer` d'un `Apply` réussi, avant `jeuData`, `gain` et le retour anticipé du coma : un hook peut donc modifier `res.Messages`. Leurs blocs s'insèrent après `bloc_resultat`, dans le même bloc de la réponse (le nombre de blocs ne change pas). Règles : la clé des flèches est `se_deplacer` ; le hook tourne hors du verrou du joueur, sur une copie de l'état : il peut appeler `WithPlayer` sur un **autre** joueur, mais ne peut pas modifier atomiquement le joueur qui agit ; les blocs HTML sont produits par `ExecuteTemplate`, jamais par concaténation ; un hook qui panique est rattrapé et journalisé, la réponse continue sans son bloc (pas de 500).

- [ ] Test `TestMigrationsAppliedOnce` : deux `Open` successifs sur le même fichier n'appliquent une migration de test qu'une fois ; `schema_migrations` contient son nom.
- [ ] Test `TestMigrationFailureRollsBack` : une migration au SQL invalide fait échouer `Open`, et aucune table partielle ne reste.
- [ ] Test `TestMigrationOrderByName` : `b-x` enregistrée avant `a-y` est appliquée après.
- [ ] Test `TestOldDatabaseOpens` : une base créée avec le schéma du plan 3b (fixture SQL) s'ouvre, et ses joueurs se chargent.
- [ ] Test `TestMigrationNameFormat` et `TestConcurrentOpenAppliesOnce` (N `Open` simultanés, une migration en attente, appliquée une fois) ; `TestConcurrentOpenNewDatabase`.
- [ ] Test `TestRouteGroupServedSkipsBientot` : un groupe de test, qui remplace `routeGroups` (sauvegarde puis restauration) et une page « Bientôt » fictive ajoutée à `bientotPages` le temps du test, remplace la page sans panique de `ServeMux`. Les tests ne dépendent ainsi d'aucune page réelle ; `TestBientotPages` et la boucle de `coma_test.go` ne portent que sur les pages non servies.
- [ ] Test `TestTemplatesDiscovered` : toutes les pages de `jeuPages` d'avant se chargent toujours, et un gabarit ajouté au dossier (qui définit `content`) est rendu par `s.render` avec le layout (`id="bloc-carte"`) et peut appeler un `bloc_*`. `TestTemplateDefineCollisionPanics` : un nom défini par deux fichiers fait paniquer.
- [ ] Test `TestActionHookCalled` : un hook enregistré reçoit le résultat, et son bloc apparaît dans la réponse `###RAWR###` sans changer le nombre de blocs ; ordre `*` puis id ; `TestActionHookReplacesMessage` (le hook remplace `res.Messages`) ; `TestActionHookPanicIsContained`.
- [ ] Test `TestDataRetroIDRanges` (package `content`) : voir les règles.
- [ ] Commit `refactor: migrations nommées, groupes de routes et hooks d'action pour les plans parallèles`.

