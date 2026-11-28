# Plan 4 — Monde vivant : plan d'implémentation

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal :** ajouter le « monde vivant » de la phase 4 de la spec (§5.6). Cela couvre :
- les événements quotidiens (mini-événements du week-end et micro-événements des devs) ;
- les ruines et leurs labyrinthes ;
- les quêtes ;
- les points d'aventure et la Pirogue de Haka ;
- les tickets à gratter, dont la stèle des aventuriers ;
- Nowel ;
- le Réveil des Anciens et les effets du Journal des Anciens.

**Architecture :** le monde n'a **pas d'état propre**. Tout se calcule à la demande avec `game.WorldAt(c, cfg, now)` :
- les événements actifs ;
- les ruines ouvertes et le tirage des salles de la session ;
- le stock de Haka de la semaine ;
- la saison de Nowel.

Le calcul part de la date (Europe/Paris), d'une graine fixe et des **dérogations** posées par l'admin. Le plan 5 écrira ces dérogations ; elles sont lues dans le store à chaque requête et passées dans `cfg.World`. C'est l'équivalent rattrapable du « planificateur » de la spec (§5.2) : un redémarrage ne fait rien manquer et aucune goroutine n'est nécessaire.

Ce qui est propre à chaque joueur est rangé dans `game.State` :
- la partie en cours dans une ruine ;
- l'avancement des quêtes ;
- les points de dévotion ;
- les tickets du jour, dans `DailyDone`.

Le contenu est en YAML, avec un fichier par mécanique et la provenance de chaque valeur. Les quêtes et les salles de ruine sont des machines à étapes décrites en données. Un crochet Go n'est permis que lorsque les données ne suffisent pas (§5.3).

**Tech Stack :** Go 1.27 (`km650`), `html/template`, SQLite `modernc`, `yaml.v3` strict, Ruffle. Tests : `.tools/go/bin/go test ./...`.

**Spec :** `docs/superpowers/specs/2026-11-21-650km-remake-design.md` (§5.2, §5.3, §5.6 phase 4).

**Recherche :**
- `docs/research/2026-11-27-mecaniques.md` §9 (économie), §10 (événements et ruines) ;
- `docs/research/2026-11-28-capture-ecarts.md` §1.7 (route `gratter_ticket.html`), §16 (news rétro), §17 (extras), §18 (CSS `-ruine`), §19.

**Sources primaires :**
- wiki `sources/wiki/pages/Main/` :
  - `Ruines.wiki`, `Salles des ruines.wiki`, `Ruines de <Île>.wiki` ;
  - `Mini-évènements.wiki`, `Animaux évènement.wiki` ;
  - `Pirogue de Haka.wiki`, `Points d'aventure.wiki`, `Tickets à gratter.wiki` ;
  - `Nowel.wiki`, `Réveil des Anciens.wiki`, `Objets de quête.wiki` ;
  - une page par quête ;
- plans des ruines `sources/wiki/images/Plan_des_ruines_*.png` (« coordonnées exactes, retournées par le flux XML de 650km.com ») ;
- forum `/srv/650km/archive/forum/` : 7114, 559, 67062, 22700 (ruines) ; 46409.msg593086 (Anciens) ; 37205 (tickets) ; 43668, 64765 (Haka) ; 19402, 28794 (événements) ;
- rétro `sources/retro/2026-11-28-*/pages/jeu/{accueil,extras}.html`.

**Prérequis :** le plan 3b est fusionné sur `main`. Le plan s'appuie sur :
- le gabarit d'origine ;
- les actions AJAX `GET /jeu/action.html?id=` au format `###RAWR###` ;
- la protection `Sec-Fetch-Site` et le cookie `SameSite=Strict` ;
- les `retro_id` des actions ;
- la page `objets_quete.html` ;
- « Niveau 0 » à l'affichage.

## Socle commun (décision du contrôleur, 2026-11-28)

Ce plan s'appuie sur le plan `2026-11-28-plan-socle.md`, fusionné sur `main` avant lui : migrations nommées (`store.register`), groupes de routes (`routeGroups`), gabarits découverts par glob, « Bientôt » remplacé automatiquement, `actionHooks`. **Il ne crée pas de registre de migrations ni de mécanisme d'enregistrement de routes à lui.** Il ne modifie pas non plus `routes()`, `public.go` ou `migrate()` : ses tables sont dans `internal/store/schema_<plan>.go` et ses routes dans `internal/web/<plan>_routes.go`. Toute mention contraire plus bas est remplacée par cette règle. `extras.html` (tickets, stèle) → plan 4c ; `goodies.html` → plan 3 social.

## Global Constraints

- Les contraintes des plans 1, 2, 3a et 3b restent valables :
  - clone, `Advance`, commit, avec un état inchangé en cas de refus (`ErrRefused` et message en français) ;
  - horloge et RNG injectés ;
  - CSRF, et `Sec-Fetch-Site` sur tout GET qui modifie l'état ;
  - provenance obligatoire ;
  - URL d'origine ;
  - textes en français, commentaires minimaux en anglais ;
  - pas de CGO ;
  - Patreon et contenu Nemo Point Island jamais copiés : les ruines du mercredi sont **[NPI]** et ne sont pas reprises.
- **Provenance :** chaque valeur porte `source: retro|wiki|forum|guess`. Le tableau « Sources des valeurs » plus bas fait foi. Toute valeur `guess` est réglable dans `config.yaml` ou dans `data/`.
- **Rétrocompatibilité des états :** chaque nouveau champ de `State` a une valeur zéro sûre (`omitempty`). Un état du plan 3b se charge sans migration.
- **Le monde est une fonction pure** de `(content, cfg, now)` : même entrée, même sortie, que ce soit avant ou après un redémarrage. Les tirages du monde utilisent un RNG dérivé de la date et de `cfg.World.Seed`, jamais le RNG de la requête. Ainsi, tous les joueurs voient le même stock de Haka et le même tirage de salles.
- **Admin hors plan :** le plan 5 fournit les écrans. Ce plan ne fournit que les **points d'entrée moteur et store**, testés sans interface :
  - `store.PutWorldOverride` et `store.WorldOverrides` ;
  - les types `config.WorldOverrides` ;
  - `game.WorldAt`.
- **Ids d'action rétro réservés par sous-plan**, pour éviter les collisions de `retro_id` (`guess`) :
  - 4a de 2000 à 2499 ;
  - 4b de 3000 à 4999 ;
  - 4c de 5000 à 5999.

  Les ids 1990 à 1999 restent aux actions intégrées.
- **Régénération déterministe de `data/` :** un sous-plan ne commite que les fichiers de `data/` qu'il possède (voir la répartition). Les autres fichiers régénérés doivent ressortir identiques, sinon c'est un bug de l'extracteur.
- Go : `GO=.tools/go/bin/go`.

## Sources des valeurs

| Mécanique | Valeur | Source |
|---|---|---|
| Mini-événements du week-end | du vendredi midi au lundi midi | `wiki` (dates de `Mini-évènements.wiki`), `forum:19402` |
| Mini-événements, catalogue | effets de 2007 à 2010 : ressource ×2, ×3, ×5, ×10, énergie ×0,5, Scout ×5, butins spéciaux, remplacement de ressource | `wiki` |
| Micro-événements | phrase dans le bandeau, durée de 15 min à 2 h, butins et multiplicateurs | `wiki`, `forum:28794` |
| Calendrier quotidien | fréquence : 0 à 2 micro-événements par jour, un week-end sur deux ; balisage du bandeau | `guess` (aucune source V2 ; le rétro du 28/11 ne montre aucun bandeau) |
| Ouverture des ruines | chaque dimanche | `retro` (`[J]accueil.html:299`) |
| Ouverture des ruines | toutes les îles ensemble | `forum:67062` |
| Ouverture des ruines | horaires de 00:00 à 24:00 | `guess` |
| Entrée dans les ruines | 60 % d'énergie | `forum:7114`, `forum:559` (le wiki dit 90 %, une FAQ dit 40 %) ; **à relever sur le rétro le dimanche 29/11** |
| Dans les ruines | déplacements et actions gratuits, sauf l'armoire aux lions (−15 %) | `wiki`, `forum` |
| Dans les ruines | sortie à tout moment, sortie forcée en cul-de-sac | `wiki` |
| Dans les ruines | coma → retour à l'entrée | `forum` |
| Plans des ruines | 81 cases, sorties G/C/D, catégorie de chaque case, salles invariables, 5 îles | `wiki` (PNG, coordonnées du flux XML) |
| Salles | 7 catégories, contenu et récompenses possibles | `wiki` (`Salles des ruines.wiki`) |
| Salles | probabilités des récompenses ; tirage de la salle par session | `guess` |
| Ruines, rendu | flèches grises `#deplacement-fleche-ruine`, `#manger-ruine` | `retro` (CSS) |
| Ruines, rendu | sprite et correspondance G/C/D → NO/N/NE | `guess` |
| Quêtes | étapes, cases, coûts, dialogues | `wiki` (une page par quête) |
| Quêtes | lance empoisonnée et lanterne éternelle présentes en 2026 | `retro` (`[J]accueil.html:327`) |
| Points d'aventure | sources : animaux (déjà en place), quêtes, stèle | `wiki` |
| Pirogue de Haka | catalogue et prix, une case par île | `wiki` |
| Pirogue de Haka | offres de quête (avis de recherche à niveau × 10 PA, gant vert 100, parchemin taché de rouge 100) | `wiki` |
| Pirogue de Haka | rotation : 12 offres tirées chaque lundi à 4 h | `guess` (« en constante rotation » selon le `wiki`, « change pas souvent » selon `forum:43668.950`) |
| Pirogue de Haka | coût d'énergie du troc : 0 | `guess` |
| Tickets à gratter | 3 jeux, un ticket par jeu et par jour, remise à zéro à minuit | `retro` (`[J]extras.html`), `forum:46409`, `forum:37205` |
| Tickets à gratter | lots possibles : thé 0/1/2/3, stèle 0/10/50/100 PA | `wiki` |
| Tickets à gratter | probabilités : stèle 50/35/12/3 %, thé 40/40/15/5 %, coffre randint(10,50) d'une ressource de base avec 40 % de chances | `guess` (recherche §9) |
| Nowel | grille, terrains, Arbre de Nowel en E5, crique I9 | `wiki` (carte `Carte_nowel.jpg`) |
| Nowel | quêtes des modérateurs et du Grinch (positions par heure) | `wiki` |
| Nowel | cadeaux bleu 20, jaune 80, rouge 150, vert = 1 tête de Grinch | `wiki` |
| Nowel | animaux et sucres d'orge | `wiki` (`Animaux évènement.wiki`) |
| Nowel | ouverture annuelle, vol à 0 % d'énergie | `wiki` |
| Nowel | saison du 15/12 au 05/01 | `guess` (première ouverture le 17/12/2008 pour « une quinzaine » selon le `wiki`) |
| Anciens | offrande : +2 (+5 avec le monument), +1 aux alliés, −2 aux ennemis, jamais négatif, une offrande à la fois | `wiki`, `forum:46409` |
| Anciens | monument à 40 points, prière à 25 points → idole → +1 à l'aptitude | `forum:46409`, `wiki` |
| Anciens | contenu des offrandes ; matrice des alliés et des ennemis ; bonus chiffrés des 5 aptitudes | `guess` (le `wiki` ne donne que le sens des bonus) |
| Journal des Anciens | −50 % sur les objectifs de ressources, de PA et de chasse à partir du niveau 11 | `wiki`, `forum:46409` |

## Exécution parallèle

Le plan est découpé en un **socle séquentiel** (Task 1), puis **trois sous-plans indépendants**, puis une **tâche d'intégration** (Task 11).

| Sous-plan | Branche / worktree | Tâches | Possède (seul à modifier) |
|---|---|---|---|
| Socle | `plan4-socle` | 1 | tout ce qui est partagé (voir Task 1) |
| **4a** Événements et Haka | `plan4a-evenements-haka` | 2, 3 | `internal/game/{events,haka}.go`, `internal/content/{events,haka}.go`, `internal/extract/{events,haka}.go`, `internal/store/world_events.go`, `internal/web/{monde_4a,haka}.go`, `templates/{bloc_monde_bandeau,haka}.tmpl`, `data/{events,haka}.yaml` |
| **4b** Ruines et quêtes | `plan4b-ruines-quetes` | 4, 5, 6, 7 | `internal/game/{ruins,quests}.go`, `internal/content/{ruins,quests}.go`, `internal/extract/{ruins,quests}.go`, `internal/extract/ruins/*.txt`, `internal/web/{monde_4b,ruines}.go`, `templates/{ruine,quete}*.tmpl`, `data/ruins/*.yaml`, `data/quests/*.yaml` |
| **4c** Tickets, Nowel, Anciens | `plan4c-tickets-nowel-anciens` | 8, 9, 10 | `internal/game/{tickets,nowel,ancients}.go`, `internal/content/{tickets,nowel,ancients}.go`, `internal/extract/{nowel,ancients}.go`, `internal/extract/grids/nowel.txt`, `internal/web/{monde_4c,extras,devotions}.go`, `templates/{extras,devotions}.tmpl`, `data/{tickets,nowel,ancients}.yaml`, `data/islands/nowel.yaml` |
| Intégration | `plan4-integration` | 11 | `cmd/fidelity`, `docs/fidelity.md`, `README.md`, tests de bout en bout |

**Points de conflit et parade.** Le socle **pré-câble** chaque point partagé avec une fonction vide qui se trouve dans le fichier du sous-plan propriétaire. Un sous-plan ne fait donc que remplir ses propres fichiers.

| Point partagé | Conflit si rien n'est fait | Parade (posée par la Task 1) |
|---|---|---|
| `game.State` + `clone()` (`state.go`, `actions.go`) | 3 sous-plans ajoutent des champs côte à côte | Tous les champs du plan 4 sont ajoutés **d'un coup** par le socle, avec leurs types dans les fichiers des sous-plans (`RuinRun` dans `ruins.go`, etc.), et la copie profonde déjà écrite. |
| `doCellAction` / `Available` (`actions.go`) | 3 sous-plans ajoutent des `case` | Répartition par préfixe de `Kind` (`event_`, `haka_`, `ruin_`, `quest_`, `ticket_`, `nowel_`, `ancien_`) vers `doHaka`, `doRuin`… Les actions dynamiques passent par des fournisseurs (`hakaActions`, `ruinActions`, `questActions`, `nowelActions`, `ancientActions`), tous déjà appelés par `Available` et vides. |
| `Advance` (`advance.go`) | effets du monde ajoutés au même endroit | Un appel unique `advanceWorld(s, c, cfg, now)` (`world.go`, socle) appelle les fonctions vides `advanceRuin` (4b) et `advanceNowel` (4c). |
| Ramassage, coût d'énergie, butin, bonus d'aptitude (`gather.go`, `actions.go`, `combat.go`) | 4a (événements) et 4c (aptitudes des Anciens) touchent les mêmes lignes | Les crochets `eventGatherMult`, `eventEnergyMult`, `eventLoot` (4a) et `ancientGatherBonus`, `ancientCombatBonus` (4c) sont appelés par le socle et renvoient le neutre. |
| `content.Content` + `load.go` | 3 sous-plans ajoutent des champs et des `add(...)` | Les champs `Events`, `Haka`, `Ruins`, `Quests`, `Tickets`, `Nowel`, `Ancients` sont ajoutés d'un coup, avec des fichiers optionnels (`fs.ErrNotExist` toléré) et des types vides dans les fichiers des sous-plans. |
| Extracteur (`internal/extract/extract.go`, `cmd/extract-wiki`) | 3 sous-plans ajoutent des étapes | Les étapes `extractEvents`, `extractHaka`, `extractRuins`, `extractQuests`, `extractNowel`, `extractAncients` sont appelées par le socle et vides. La grille de Nowel est lue **si** `grids/nowel.txt` existe. |
| `items.yaml` / `aptitudes.yaml` (générés) | chaque sous-plan ajoute des objets | Le socle extrait **une fois pour toutes** les objets de quête (`Objets de quête.wiki`, nouvelle catégorie `quest`), les idoles (`Artefacts spéciaux`) et les 5 aptitudes des Anciens. Après le socle, aucun sous-plan ne modifie `items.go` ni `aptitudes.go` de l'extracteur. |
| Store (`db.go`, `migrate`) | 3 migrations dans la même fonction | Le registre `store.register` est fourni par le plan socle ; la Task 1 y ajoute la table `world_overrides` (`4a-001-world_overrides`). Format imposé `^(3|4a|4b|4c|5)-\d{3}-[a-z0-9_]+$`. Un sous-plan enregistre ses migrations dans son propre fichier, par `init()`, avec son préfixe (`4a-…`, `4b-…`, `4c-…`), sans `BEGIN`/`COMMIT` ni `PRAGMA foreign_keys`. |
| Routes (`server.go`) | 3 sous-plans ajoutent des `Handle` | `server.go` appelle `s.routes4a()`, `s.routes4b()` et `s.routes4c()`, définies (vides) dans `monde_4a.go`, `monde_4b.go` et `monde_4c.go`. |
| Gabarit `layout_jeu.tmpl`, `blocs_jeu.tmpl`, `jouer.tmpl` | bandeau (4a), mode ruine (4b), onglet Dévotions (4c) | Le socle ajoute les emplacements `{{template "bloc_monde_bandeau" .}}`, `{{template "bloc_monde_ruine_deplacement" .}}` et le lien Dévotions dans `#main-menu-div`. Ils sont définis vides dans des fichiers `.tmpl` séparés. |
| `data/CHANGES.md` | ajouts en fin de fichier | Le socle crée trois sections « Plan 4a / 4b / 4c », séparées par au moins 3 lignes fixes. Chaque sous-plan n'écrit que dans la sienne. `docs/fidelity.md` n'est régénéré qu'en Task 11. |
| `retro_id` | collisions d'id `guess` | Plages réservées (voir Global Constraints). Le plan socle fournit `TestDataRetroIDRanges` (plages) et `TestDataRetroIDs` existe déjà pour l'unicité : ce plan ne les réécrit pas. Les plages ne valent que pour les actions, pas pour les ids d'objets ni de recettes. |

**Ordre de fusion :** socle → (4a, 4b, 4c dans n'importe quel ordre, chacun rebasé sur `main`) → Task 11.

**Conflits avec les autres plans :**
- **Plan 3 social**, s'il tourne en parallèle :
  - il touche `State`, `server.go`, `db.go` et les menus `#menu-extras` / `#main-menu-div` (Amis, Messagerie, Trocs, Options, Profil) ;
  - la page `extras.html` (« Mini-jeux ») lui est attribuée par le plan 3b (« goodies et extras ») ;
  - parade : 4c **possède** `extras.html` (tickets) et le plan 3 social garde `goodies.html`. Le tir aux lapins est hors des deux plans, car son SWF n'est pas capturé ;
  - l'aptitude Main guérisseuse (« chances de trouver des amis survivants ») dépend de « Chercher des survivants » et de l'appel à l'aide du plan 3. Ici, seul le crochet est posé, sans effet ;
  - si le plan 3 social fusionne en premier, la Task 1 se rebase dessus. Sinon, le plan 3 social utilise le même registre de migrations et le même pré-câblage des routes.
- **Plan 5 admin** : il consomme `store.PutWorldOverride` et les types `config.WorldOverrides`, sans les redéfinir. Il possède `internal/web/admin.go` ; ce plan n'y touche pas. Le plan 5 régénère aussi `docs/fidelity.md` pour l'audit, à faire **après** la Task 11.

## Review Focus

1. **Monde déterministe** (Task 1) : `WorldAt` donne le même résultat pour la même date, avant et après un redémarrage, et pour deux joueurs différents. Une dérogation de l'admin l'emporte sur le calendrier, uniquement dans sa fenêtre. Les dérogations sont lues dans le store et **jamais écrites** dans `config.yaml`.
2. **Ruines** (Tasks 5 et 6) :
   - l'entrée est refusée sous 60 % d'énergie ou si les ruines sont fermées, avec un état inchangé ;
   - aucune énergie n'est dépensée à l'intérieur, sauf l'armoire aux lions ;
   - **une action de salle ne rapporte qu'une fois par partie** (`guess`, anti-farm : les actions sont gratuites) ;
   - à la fermeture, ou en cas de coma, le joueur sort à la case d'entrée au prochain `Advance`, une seule fois ;
   - un `id` d'action qui n'existe pas dans la salle courante est refusé.
3. **Quêtes** (Task 7) : une étape ne peut pas être sautée. Les objets consommés sont débités de façon atomique. Une quête unique ne se refait pas, et une perte de PA (Juan Sebastian) ne rend jamais le solde négatif.
4. **Haka et tickets** (Tasks 3 et 8) :
   - un troc d'une offre absente du stock de la semaine (id forgé) est refusé ;
   - les PA sont débités une fois ;
   - on peut gratter un ticket par jeu et par jour (minuit, Europe/Paris), et un `minijeu` inconnu est refusé ;
   - `GET /jeu/gratter_ticket.html` en `cross-site` → 403.
5. **Nowel et Anciens** (Tasks 9 et 10) :
   - fin de saison avec un joueur sur Nowel → rapatriement à la crique de son île d'origine ;
   - les points de dévotion ne deviennent jamais négatifs ;
   - une seule offrande en cours ;
   - la réduction de 50 % du Journal ne s'applique qu'à partir du niveau 11, et une seule fois.

---

### Task 1 : socle du monde (séquentiel, avant le découpage)

**Files :**
- `internal/game/world.go` (nouveau : `World`, `WorldAt`, `advanceWorld`, répartition par préfixe de `Kind`, fournisseurs d'actions) ;
- fichiers vides `internal/game/{events,haka,ruins,quests,tickets,nowel,ancients}.go` ;
- `state.go`, `actions.go` (`clone`, répartition), `advance.go`, `gather.go`, `combat.go` (appels des crochets) ;
- `internal/config` (`WorldConfig`, `WorldOverrides`) ;
- `internal/content/types.go`, `load.go` + fichiers de types vides ;
- `internal/extract/extract.go`, `items.go`, `aptitudes.go` + fichiers d'étapes vides ;
- `internal/store/world.go` (nouveau, avec la migration `4a-001-world_overrides` ; le registre vient du plan socle) ;
- `internal/web/server.go`, `monde_4{a,b,c}.go` ;
- `templates/{layout_jeu,blocs_jeu}.tmpl` + `templates/bloc_monde_*.tmpl` vides ;
- `data/items.yaml`, `data/aptitudes.yaml` (régénérés) ;
- `data/CHANGES.md` ;
- tests.

**Interfaces (produites) :**
- `type World struct { Events []ActiveEvent; RuinsOpen bool; RuinSession string; HakaWeek string; NowelOpen bool }`.
- `func WorldAt(c *content.Content, cfg config.Config, now time.Time) World` : pur et déterministe, avec un RNG `NewRNG(hash(cfg.World.Seed, clé de période))`.
- `config.WorldOverrides { Events []EventWindow; Ruins []Window; Nowel []Window; HakaReroll int }` : une `Window` contient `From`, `Until` et `Open bool`. Le serveur web remplit `cfg.World.Overrides` depuis le store à chaque requête.
- Store : table `world_overrides(id INTEGER PRIMARY KEY, kind TEXT, payload_json TEXT, from_at INTEGER, until_at INTEGER, created_at INTEGER)`, avec `PutWorldOverride`, `DeleteWorldOverride` et `WorldOverrides(now)`. C'est le point d'entrée du plan 5 ; aucun écran n'est prévu ici.
- Champs de `State` ajoutés d'un coup :
  - `Ruin *RuinRun` ;
  - `Quests map[string]QuestProgress` ;
  - `Devotion map[string]int` ;
  - `Offering *Offering` ;
  - `NowelFrom *Pos`.

  Les tickets réutilisent `DailyDone`, avec les clés `ticket:<minijeu>`.
- Contenu extrait **une fois** :
  - la catégorie d'objet `quest` (`Objets de quête.wiki` : parchemins, sucre d'orge, tête de Grinch, boules de neige, etc.) ;
  - les idoles des Anciens ;
  - les 5 aptitudes des Anciens (Génie logistique, Main guérisseuse, Colonisation, Instinct prédateur, Symbiose), avec `source: wiki` pour le nom et le sens, et `guess` pour les chiffres ;
  - les points d'aventure apparaissent comme une ligne de `objets_quete.html` (`wiki` : « rangés dans les objets de quête »).

- [ ] Test `TestWorldAtDeterministic` : deux appels, et deux `cfg` avec la même graine → `World` égaux. Une graine différente → stock de Haka différent.
- [ ] Test `TestWorldOverrideWins` : une dérogation « ruines ouvertes » un mardi ouvre les ruines dans sa fenêtre seulement.
- [ ] Test `TestOldStateLoadsWithWorldFields` : un état JSON du plan 3b se charge, et `clone` copie en profondeur les nouveaux champs (modifier le clone ne touche pas l'original).
- [ ] Test `TestWorldOverridesMigration` : la migration `4a-001-world_overrides` s'applique sur une base du plan 3b, une seule fois (le registre et son test sont dans le plan socle).
- [ ] Test d'extraction `TestQuestItemsExtracted` : sucre d'orge, tête de Grinch et morceau de parchemin existent avec `category: quest`. Les 5 aptitudes des Anciens existent.
- [ ] `$GO test ./...` vert : aucun comportement de jeu ne change. Commit `feat(world): socle du monde vivant et points d'accroche du plan 4`.

---

## Sous-plan 4a — Événements et Pirogue de Haka

### Task 2 : événements quotidiens (mini-événements et micro-événements)

**Files :** `internal/content/events.go`, `internal/extract/events.go`, `data/events.yaml` ; `internal/game/events.go` ; `internal/web/monde_4a.go`, `templates/bloc_monde_bandeau.tmpl` ; `config.example.yaml` (`events.*`) ; tests.

- **Catalogue :** extrait de `Mini-évènements.wiki`, avec `source: wiki` pour chaque effet. Types d'effet :
  - `gather_mult` (action ou ressource) ;
  - `energy_mult` (action ou toutes) ;
  - `aptitude_mult` (Scout ×5) ;
  - `extra_loot` (animal → objets) ;
  - `gather_replace` (pierres des fondations → houx) ;
  - `camp_mult` (récoltes du campement ×10).

  Les effets non modélisables (coût de fabrication réduit, objet trouvable par « Chercher des objets civilisés ») sont listés dans `CHANGES.md` et ignorés.
- **Calendrier** (`guess`, réglable) :
  - un mini-événement du week-end, du vendredi 12:00 au lundi 12:00 (`wiki`), avec la probabilité `events.weekend_chance: 0.5` ;
  - de 0 à `events.micro_per_day: 2` micro-événements par jour, qui commencent entre 8 h et 23 h et durent de 15 à 120 min (`wiki`) ;
  - les tirages dépendent de la date ; les dérogations de l'admin s'ajoutent.
- **Effets :** `eventGatherMult`, `eventEnergyMult`, `eventLoot` et `eventAptitudeMult` remplissent les crochets du socle. Les multiplicateurs se cumulent par produit, et le coût d'énergie arrondi reste ≥ 0.
- **Bandeau :** la phrase de chaque événement actif s'affiche dans `bloc_monde_bandeau`, au-dessus de la bannière. Le balisage est `guess`, car aucune capture ne le montre : `div#evenement` sur le modèle des styles `style.css` existants.
- Point d'entrée pour le plan 5 : `game.EventByID`. Une dérogation `kind=event` avec un `id` du catalogue force l'événement.

- [ ] Test `TestWeekendWindow` : un événement tiré pour le week-end est actif le vendredi à 12:00 et le dimanche à 23:00, inactif le vendredi à 11:59 et le lundi à 12:00 (Europe/Paris, y compris au passage à l'heure d'hiver).
- [ ] Test `TestTempeteDeFeuilles` : sous « Opération tempête de feuilles », le ramassage de feuilles est doublé (RNG fixé), et le bois ne l'est pas.
- [ ] Test `TestEnergyHalf` : sous « De l'huile de coude… », se déplacer coûte 1 % au lieu de 2 % (arrondi supérieur documenté).
- [ ] Test `TestMicroEventLoot` : un loup vaincu pendant la fenêtre donne la pierre d'affûtage en plus du butin ; une minute après la fin, plus rien.
- [ ] Test `TestEventBanner` : `jouer.html` affiche la phrase de l'événement actif, et rien sans événement.
- [ ] Commit `feat(world): mini-événements et micro-événements`.

### Task 3 : points d'aventure et Pirogue de Haka

**Files :** `internal/content/haka.go`, `internal/extract/haka.go`, `data/haka.yaml` ; `internal/game/haka.go` ; `internal/web/haka.go`, `templates/haka.tmpl` (si le résultat ne tient pas dans `#resultat`) ; tests.

- **Catalogue :** les 23 offres communes de `Pirogue de Haka.wiki`, prix en PA (`wiki`). Chaque offre est une **action** de la case `pirogue_de_haka`, avec l'icône d'action du wiki (`83968792.gif`…) et un `retro_id` entre 2000 et 2099.
- **Offres de quête** (avis de recherche à niveau × 10 PA, gant vert, parchemin taché de rouge) : déclarées ici avec `quest: <id>`. Elles ne sont proposées que si la quête est à la bonne étape ; c'est 4b qui fournit `QuestAt`. Tant que 4b n'est pas fusionné, `QuestAt` renvoie faux et ces offres sont masquées.
- **Rotation** (`guess`) : `haka.offers_per_week: 12`, tirées chaque lundi à 4:00 (Europe/Paris) par `WorldAt`. Le même stock vaut sur toutes les îles. `HakaReroll` (dérogation) force un nouveau tirage.
- **Troc :** `Kind: haka_trade`, à 0 % d'énergie (`guess`). Refus si les PA manquent ou si l'offre n'est pas dans le stock. Résultat « Vous récupérez N <objet> » au format AJAX de 3b.
- **PA :** solde affiché dans `objets_quete.html` (socle). Le gain par animal existe déjà (plan 2).

- [ ] Test `TestHakaCatalogExtracted` : 2 ficelles à 20 PA ; 4 boîtes de thé à 1500 PA ; 23 offres communes.
- [ ] Test `TestHakaWeeklyStock` : même stock du lundi 4:00 au lundi suivant 3:59, nouveau stock ensuite, 12 offres distinctes.
- [ ] Test `TestHakaTradeAtomic` : 100 PA et une offre à 100 → objet reçu, solde 0. 99 PA → refus, état inchangé. Un id hors stock → refus.
- [ ] Test `TestHakaAjax` : `GET /jeu/action.html?id=<offre>` renvoie les blocs `###RAWR###` attendus, et `cross-site` → 403.
- [ ] Commit `feat(world): pirogue de Haka et troc contre des points d'aventure`.

---

## Sous-plan 4b — Ruines et quêtes

### Task 4 : données des ruines (plans, salles, catégories)

**Files :** `internal/extract/ruins.go`, `internal/extract/ruins/{shaolan,inaho,mokona,karaho,melanah}.txt` (transcriptions) ; `internal/content/ruins.go` ; `data/ruins/<île>.yaml`, `data/ruins/salles.yaml` ; tests.

- **Plans :** chaque PNG `Plan_des_ruines_<île>.png` (version `_v2` pour Inaho et Karaho) est transcrit à la main en un fichier texte. Une ligne par case : `A1 bisounours G=- C=A2 D=-`, avec la catégorie, les sorties gauche/centre/droite et les salles invariables (`porte_bleue`, `clef_cruciforme`, `roger_et_ginette`, `homme_en_noir`, `armoire_aux_lions`) ; `source: wiki`. On procède comme pour les grilles d'îles (règle H2 : le plan fait foi), et chaque chemin des pages `Ruines de <Île>.wiki` sert de contrôle croisé. Exemple : armoire aux lions de Shaolan = `CDGDCCDC`.
- **Salles :** les 7 catégories et leurs salles sont extraites de `Salles des ruines.wiki` :
  - action ;
  - icône ;
  - liste de récompenses et de sanctions : objet, ressource avec plage, jauge ±, maladie, combat contre un animal, sortie forcée, « rien ».

  Les probabilités sont `guess` (uniformes, réglables par salle). Les salles invariables avec un comportement à embranchement (porte bleue : présence de l'équipement) déclarent leur condition en données.
- **Temple des devs** (Namoha) : inclus si `Plan_du_temple_des_dévotions_complet.jpg` est transcriptible, sinon reporté et noté dans `CHANGES.md`.

- [ ] Test `TestRuinPlansValid` : 81 cases par plan ; Shaolan compte 76 salles et 5 raccourcis (`wiki`) ; toute sortie pointe vers une case existante ; A1 est l'entrée.
- [ ] Test `TestRuinPathsMatchWiki` : chaque chemin cité dans `Ruines de <Île>.wiki` mène, sur notre plan, à la salle annoncée.
- [ ] Test `TestRoomsExtracted` : la salle du tas de pierres donne 20, 50 ou 100 pierres, une pierre d'affûtage ou rien ; la salle de la stalactite donne Hygiène +50, Santé +20 ou une diarrhée.
- [ ] Commit `feat(content): plans et salles des ruines`.

### Task 5 : moteur des ruines

**Files :** `internal/game/ruins.go` ; `config.example.yaml` (`ruins.entry_energy: 60`, `ruins.lions_energy: 15`, `ruins.weekday: sunday`) ; tests.

- **Ouverture :** `WorldAt` ouvre les ruines chaque dimanche de 00:00 à 24:00 (`retro`, horaires `guess`). Les dérogations de l'admin ajoutent ou retirent des fenêtres (sessions V2 de 10 à 15 jours, `forum:67062`). `RuinSession` = date du début de la fenêtre.
- **Tirage des salles :** pour chaque case de catégorie, une salle est tirée dans la catégorie, avec une graine `(île, RuinSession)` : le même tirage pour tous les joueurs pendant la session (`guess`).
- **Entrer** (`ruin_enter`, sur le terrain `ruine` existant, action `entrer_dans_les_ruines`) : coûte `entry_energy`, crée `State.Ruin{Island, Cell: "A1", Session, Done: {}}`.
- **Se déplacer** (`ruin_move` G/C/D) : gratuit ; sortie absente → refus. Une case sans sortie (cul-de-sac) ne propose que « Sortir des ruines ».
- **Action de salle** (`ruin_room`) : gratuite, sauf l'armoire aux lions (−15 %). Elle tire une issue ; une seule fois par case et par partie (Review Focus 2). Une issue « combat » réutilise `combat.go` du plan 2, et une issue « maladie » réutilise `disease.go`.
- **Sortir :** retour à la case `ruine` de l'île.
- `advanceRuin` : ruines fermées, session changée ou coma → `Ruin = nil`. Le joueur est sur la case `ruine` et un message est ajouté au journal.
- Pendant une partie, `Available` ne renvoie que les actions de la salle, les directions, « Sortir » et « Manger » (`#manger-ruine`). Les actions de l'île sont masquées.

- [ ] Test `TestRuinEntryCost` : à 59 % → refus ; à 60 % → entrée et énergie 0 ; un mardi sans dérogation → refus « Les ruines sont fermées ».
- [ ] Test `TestRuinFreeMoves` : 10 déplacements → énergie inchangée ; armoire aux lions → −15.
- [ ] Test `TestRuinRoomOnce` : la deuxième action dans la même salle est refusée.
- [ ] Test `TestRuinClosedExpels` : dans la ruine le dimanche à 23:59, `Advance` le lundi à 00:01 → hors de la ruine, sur la case `ruine`.
- [ ] Test `TestRuinComaReturnsToEntrance` : une sanction qui fait tomber la santé à 0 → coma, `Ruin = nil`, et réveil selon la règle du coma.
- [ ] Commit `feat(game): ruines, labyrinthe et salles`.

### Task 6 : ruines dans l'interface

**Files :** `internal/web/ruines.go`, `monde_4b.go` ; `templates/bloc_monde_ruine_deplacement.tmpl` ; `assets/media/7/images/fleches_deplacement_grises.gif` (`guess` : sprite reconstruit, puisqu'il n'est pas capturé) ; tests.

- `jouer.html` en mode ruine :
  - bloc `#deplacement-fleche-ruine` (CSS d'origine `deplacement.css`) avec 3 flèches G/C/D, posées sur `a#d36` (NO), `a#d37` (N) et `a#d38` (NE) (`guess`) ;
  - bannière `BG_Ruine.jpg` (`wiki`) ;
  - `#manger-ruine` (`nourrir.css`) ;
  - actions de la salle avec leur icône (`wiki`) ;
  - mini-carte masquée (« les joueurs n'ont pas de cartes », `wiki`).
- Les ids d'action G/C/D réutilisent 36 à 38, et les actions de salle prennent leur `retro_id` dans la plage 3000-3999.
- Les réponses AJAX suivent le même format `###RAWR###`. Une sortie (forcée ou non) renvoie le bloc de redirection vers `jouer.html`.

- [ ] Test `TestJouerRuinMode` : en ruine, `#deplacement-fleche-ruine` est présent, seules les flèches des sorties existantes sont actives et `#manger-ruine` est présent ; la mini-carte est absente.
- [ ] Test `TestRuinAjaxMove` : `GET /jeu/action.html?id=37` déplace au centre ; un id de sortie absente → message d'erreur, état inchangé.
- [ ] Capture d'écran d'une partie complète (entrée, 3 salles, sortie). Commit `feat(web): ruines dans la page jouer`.

### Task 7 : moteur de quêtes et quêtes permanentes

**Files :** `internal/content/quests.go`, `internal/extract/quests.go` (squelette seulement, les étapes sont relues à la main), `data/quests/<id>.yaml` ; `internal/game/quests.go` ; `internal/web/monde_4b.go` (aucune nouvelle page : les actions apparaissent sur les cases, comme dans l'original) ; `internal/game/travel.go` (Namoha) ; tests.

- **Modèle :**
  - `Quest { ID, Name, Once bool, Requires []string, Steps []Step, Source }` ;
  - `Step { Where (île + case | terrain | salle de ruine), Action (nom, icône, retro_id), Needs map[string]int, Consumes map[string]int, Energy int, Gives map[string]int, AP int, Text string, Next string | Branches }`.

  `QuestAt(s, id) (step string, ok bool)` est exporté pour 4a (offres de Haka).
- **Actions :** `questActions` fournit l'action de l'étape courante sur la bonne case. `doQuest` vérifie, débite et donne de façon atomique, puis avance l'étape. Le texte vient de la page du wiki (dialogue).
- **Quêtes de ce plan** (étapes `wiki`, existence en 2026 `retro` quand c'est indiqué) :
  - **Mon rêve était trop beau** : remplace `travel.namoha_open` (le drapeau reste comme dérogation de l'admin) ;
  - **Omelette** et **Préparer un café chaud** ;
  - **La carte au trésor**, à la suite de la recette du plan 3b (`retro`) ;
  - **La chasse aux animaux dangereux** : lance empoisonnée, parchemin ensanglanté dans les ruines, sanglier furieux (`retro`) ;
  - **Juan Sebastian** : lanterne éternelle, dinosaure dans les ruines d'Inaho (`retro`), perte possible de 500 PA (`wiki`) ;
  - **Au voleur !** ;
  - **Le chemin du pirate** → **Le tombeau perdu** (1 220 PA, `wiki`).
- **Quêtes temporaires** (Halloween, printemps, papillons, mariage d'Hina…) : hors périmètre. Le modèle accepte `Window` pour les brancher plus tard avec une dérogation.

- [ ] Test `TestQuestStepOrder` : l'action de l'étape 2 est absente tant que l'étape 1 n'est pas faite ; un id forgé est refusé.
- [ ] Test `TestQuestAtomicConsume` : « Ouvrir le panneau secret » sans marteau-pointe → refus, et rien n'est débité (ni énergie ni objet).
- [ ] Test `TestMonReveUnlocksNamoha` : la quête finie → le dauphin propose Namoha, avec `namoha_open: false`.
- [ ] Test `TestTombeauPerduReward` : la dernière étape donne 1 220 PA, une seule fois.
- [ ] Test `TestJuanSebastianLoss` : une perte de 500 PA avec un solde de 300 → solde 0.
- [ ] Test `TestQuestInRuin` : le parchemin ensanglanté ne s'obtient qu'en ruine, à la salle prévue.
- [ ] Commit `feat(game): quêtes en données et quêtes permanentes`.

---

## Sous-plan 4c — Tickets, Nowel, Réveil des Anciens

### Task 8 : tickets à gratter et stèle des aventuriers

**Files :** `internal/content/tickets.go`, `data/tickets.yaml` (écrit à la main, comme `shop.yaml`) ; `internal/game/tickets.go` ; `internal/web/extras.go`, `monde_4c.go`, `templates/extras.tmpl` ; tests.

- **Page `extras.html`** au balisage de `[J]extras.html:269-393` :
  - trois tickets, image `extra_grattertticket.jpg` (capturée) ;
  - « Parties Restantes: N » ;
  - **sans** le tir aux lapins ni le classement des joueurs (hors périmètre, §19) ;
  - le lien « Mini-jeux » de `#menu-extras` cesse de pointer vers « Bientôt ».
- `GET /jeu/gratter_ticket.html?minijeu=grattageRessource|grattageSachet|grattageAventure` : même protection que les GET d'action du plan 3b. Un ticket par jeu et par jour (`DailyDone["ticket:<minijeu>"]`, remise à zéro à minuit, Europe/Paris).
- **Lots** (`guess` pour les probabilités, `wiki` pour les valeurs) :
  - stèle : 0, 10, 50 ou 100 PA ;
  - thé : 0, 1, 2 ou 3 sachets ;
  - coffre : une ressource de base, randint(10,50), avec 40 % de chances.
- **Page de résultat :** `guess` (non capturée). Elle reprend le gabarit `extras` avec un message dans `#resultat`.

- [ ] Test `TestTicketOncePerDay` : deuxième grattage du même jeu le même jour → refus ; le lendemain à 00:00 → permis ; les trois jeux sont indépendants.
- [ ] Test `TestSteleDistribution` : sur 10 000 tirages avec un RNG fixé, la répartition est conforme à la config, à ±2 %.
- [ ] Test `TestTicketUnknownGame` : `minijeu=autre` → refus. `cross-site` → 403.
- [ ] Test `TestExtrasMarkup` : ids et classes de la capture, sans `lapin`, sans noms de joueurs.
- [ ] Commit `feat(world): tickets à gratter et stèle des aventuriers`.

### Task 9 : Nowel

**Files :** `internal/extract/grids/nowel.txt` (transcription de `Carte_nowel.jpg`), `internal/extract/nowel.go`, `data/islands/nowel.yaml`, `data/nowel.yaml` ; `internal/game/nowel.go`, `travel.go` (l'appel de `islandLocked` passe par `WorldAt`) ; tests.

- **Île :** grille 9×9 avec banquise 42, plaine enneigée 20, colline enneigée 14, montagne enneigée 3, Arbre de Nowel en E5 et crique sauvage en I9 (`wiki`). Les terrains enneigés manquants sont ajoutés par l'extracteur de 4c (`nowel.go`), pas par `terrains.go`.
- **Saison** (`guess`) : du 15/12 au 05/01, `nowel.season`, plus les dérogations. Pendant la saison, l'action « S'envoler pour l'île de Nowel » à 0 % d'énergie (`wiki`) est proposée sur la crique sauvage de chaque île, et `NowelFrom` mémorise la case de départ. Le retour se fait par la crique I9 ou automatiquement à la fin de la saison (`advanceNowel`).
- **Animaux de Nowel** : données de `Animaux évènement.wiki`, butin en sucres d'orge.
- **Arbre de Nowel** : cadeaux bleu (20), jaune (80) et rouge (150) tirés dans les listes du wiki ; cadeau vert = 1 tête de Grinch → 150 sucres d'orge, un paquetage du légionnaire ou une malle de rosiesite.
- **Grinch** : la case dépend de l'heure (Europe/Paris) : I5 de 0 h à 8 h, F3 de 8 h à 12 h, B5 de 12 h à 16 h, absent de 16 h à 18 h, A9 de 18 h à 24 h. Il faut une fronde à neige équipée et au moins 5 boules de neige (`wiki`). C'est une quête en données, avec le moteur de 4b si celui-ci est fusionné. Sinon, la Task 9 code l'action en Go dans `nowel.go`, puis la Task 11 la convertit.
- **Modérateurs** (B2, B7, E5, F8, G5 → bonnet de Nowel) : idem. Les pseudos du wiki sont ceux de l'équipe de 2008, pas de joueurs : on les garde.

- [ ] Test `TestNowelGrid` : nombre de cases par terrain égal à celui du wiki ; E5 = `arbre_de_nowel`.
- [ ] Test `TestNowelSeason` : le vol est proposé le 20/12 et absent le 10/01 ; un joueur sur Nowel le 06/01 → rapatrié à `NowelFrom`.
- [ ] Test `TestGrinchByHour` : en I5 à 07:59, absent à 16:30, en A9 à 18:00.
- [ ] Test `TestCadeauVert` : il consomme 1 tête de Grinch ; refus sans tête.
- [ ] Commit `feat(world): île de Nowel, Grinch et Arbre de Nowel`.

### Task 10 : Réveil des Anciens et Journal des Anciens

**Files :** `internal/content/ancients.go`, `internal/extract/ancients.go`, `data/ancients.yaml` ; `internal/game/ancients.go`, `objectives.go` (réduction du Journal) ; `internal/web/devotions.go`, `templates/devotions.tmpl` ; tests.

- **Journal des Anciens** (offert depuis le plan 3a) : à partir du niveau 11, les objectifs de ressources, de PA et de chasse sont divisés par 2, arrondis au supérieur (`wiki`, `forum:46409`).
- **Statues** (terrain `statue_de_l_ancien`, une par île parmi les 5) : action « Proposer son aide » → une offrande est tirée (liste de ressources, `guess` : barème des objectifs du niveau courant × 0,5). Une seule offrande en cours à la fois. « Faire une offrande » consomme les ressources et donne +2 points (+5 avec le monument), +1 aux alliés et −2 aux ennemis, avec un plancher à 0.
- **Alliés et ennemis** (`guess`, réglable dans `data/ancients.yaml`) : une matrice 5×5 symétrique, avec 2 alliés et 2 ennemis par Ancien (`wiki`). À vérifier sur `Cercle_des_Devotions.gif`.
- **Monuments** (recettes déjà présentes) : leur construction exige 40 points chez l'Ancien (`forum:46409`). Ils activent « Faire une prière » au campement (−25 points → une idole). Utiliser une idole donne +1 à l'aptitude de l'Ancien.
- **Aptitudes des Anciens** : elles remplissent les crochets `ancientGatherBonus` et `ancientCombatBonus`. Les bonus chiffrés sont `guess` (0,02 par point, comme Scout). La durée de conservation et la solidité du campement (Génie logistique) passent par la péremption existante.
- **Page `/jeu/devotions.html`** : onglet « Dévotions » de `#main-menu-div` ; image `Cercle_des_Devotions.gif` (archivée dans `sources/site/media/7/images/addon1/`) et points par Ancien. Le balisage est `guess`, faute de capture.

- [ ] Test `TestJournalHalvesObjectives` : niveau 11, objectif de 300 bois → 150 ; niveau 10 → inchangé.
- [ ] Test `TestOfferingPoints` : une offrande à Mokona → Mokona +2, alliés +1, ennemis −2 avec un plancher à 0 ; avec le monument de Mokona → +5.
- [ ] Test `TestOneOfferingAtATime` : « Proposer son aide » à un second Ancien est refusé pendant une offrande en cours.
- [ ] Test `TestPrayerIdol` : 25 points → une idole et −25 ; à 24 points → refus ; utiliser l'idole → +1 en Symbiose.
- [ ] Test `TestMonumentNeeds40` : refus à 39 points.
- [ ] Commit `feat(world): réveil des Anciens, dévotions et effets du journal`.

---

### Task 11 : intégration et registre de fidélité (après la fusion de 4a, 4b et 4c)

**Files :** `internal/web/plan4_integration_test.go` ; `cmd/fidelity` (prise en compte de `events`, `haka`, `ruins/*`, `quests/*`, `tickets`, `nowel`, `ancients`) ; `docs/fidelity.md` ; `data/CHANGES.md` (fusion des trois sections) ; `README.md` (état) ; `internal/game/nowel.go` (Grinch converti en quête, si nécessaire).

- Brancher les dépendances croisées laissées en attente :
  - offres de quête de Haka ↔ `QuestAt` ;
  - Grinch et modérateurs en quêtes de données ;
  - butin d'événement sur les animaux de Nowel.
- Supprimer les fonctions vides du socle qui sont restées sans usage.

- [ ] Test `TestRealDataWorld` sur les vraies données, un dimanche de décembre :
  - entrer dans les ruines de Shaolan ;
  - une salle ;
  - sortir ;
  - gratter la stèle ;
  - troquer chez Haka ;
  - s'envoler pour Nowel.

  Tout passe par HTTP (AJAX `###RAWR###`).
- [ ] Test `TestWorldNoForbiddenContent` : aucune page du plan 4 ne contient `patreon|mercredi|mécène|fondateur|lapin` (classement) ni de noms de joueurs du rétro.
- [ ] Régénérer `docs/fidelity.md` et vérifier que chaque `guess` de ce plan figure dans le tableau « Sources des valeurs ».
- [ ] Commit `feat(world): intégration du monde vivant et registre de fidélité`.

**Hors plan :**
- l'interface de l'admin (déclencher un événement, ouvrir ou fermer les ruines, relancer Haka, ouvrir Nowel) : plan 5, sur les points d'entrée de la Task 1 ;
- le tir aux lapins et les trophées du lundi (SWF et règles non capturés) ;
- les quêtes temporaires des événements datés ;
- la météo.
