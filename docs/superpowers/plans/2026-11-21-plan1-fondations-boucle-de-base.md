# Plan 1 — Fondations et boucle de base : plan d'implémentation

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal :** obtenir un 650km jouable de bout en bout sur les 5 îles. Un joueur invité s'inscrit, installe son campement, se déplace, ramasse, gère ses jauges, son énergie et le coma, subit la péremption, fabrique avec des livres, et passe les niveaux 1 à 10 en répartissant ses aptitudes. Toutes les données viennent du wiki.

**Architecture :**
- Un binaire Go unique (`cmd/server`) : `net/http` + `html/template` + SQLite en Go pur.
- Les règles du jeu sont dans `internal/game`, un paquet pur sans HTTP ni base. Son temps est évalué à la demande par `Advance(state, now)`.
- Le contenu est décrit dans des YAML sous `data/`, générés depuis le wiki par `cmd/extract-wiki` puis relus à la main.
- Les assets d'origine sont servis depuis `assets/` aux mêmes URL que l'original.

**Tech Stack :**
- Go (dernière version stable, ≥ 1.24), en toolchain portable dans `.tools/go`, ignoré par git ;
- `modernc.org/sqlite` ;
- `gopkg.in/yaml.v3` ;
- `golang.org/x/crypto/bcrypt` ;
- stdlib pour le reste.

**Spec :** `docs/superpowers/specs/2026-11-21-650km-remake-design.md`. Les plans suivants couvrent les autres phases : 0 capture du rétro (à partir du 2026-11-28), 2 chasse/combat/maladies, 3 social, 4 monde vivant, 5 admin et audit.

## Global Constraints

- **Dépôt privé pour toujours.** Tout y est versionné : code, `data/`, `assets/`, `sources/`, textes du jeu. Seuls `.tools/` et les bases SQLite d'exécution (`*.db`, `*.db-wal`, `*.db-shm`) sont exclus.
- **Pas de CGO.** `CGO_ENABLED=0` doit compiler pour `linux/amd64`, `windows/arm64` et `windows/amd64`.
- **Valeurs de la V2.** Pas d'avantage Patreon, pas de boutique, pas de paiement, pas de météo.
- **Provenance obligatoire.** Toute valeur de contenu ou de règle porte une provenance : `retro`, `wiki`, `forum` ou `guess`. Toute valeur `guess` est réglable dans `config.yaml`, ou dans `data/` pour les valeurs de contenu.
- **URL d'origine.** Assets sous `/media/7/...`, `/ruffle/...`, `/javascript/...`, `/favicon.ico`. Pages publiques sous `/public/*.html`. Pages de jeu sous `/jeu/*.html`. Connexion en POST sur `/j_security_check` (`j_username`, `j_password`, `_acegi_security_remember_me`). Déconnexion sur `/j_acegi_logout`.
- **Fuseau Europe/Paris** pour tout ce qui est quotidien (péremption, sieste).
- **Multiplicateur de temps** (`time.multiplier`, 1 par défaut). Il n'accélère que les vitesses (baisse des jauges, régénération d'énergie, durée du coma). Le calendrier reste réel.
- **Textes en français**, encodage UTF-8 en sortie, l'original étant en ISO-8859-15.
- **Code :** commentaires minimaux, en anglais. Identifiants Go en anglais. IDs de contenu en `snake_case` ASCII dérivés du nom français (`fruits_et_legumes`).
- **Bash Windows (Git Bash).** Toutes les commandes `go` passent par `.tools/go/bin/go`, abrégé `$GO` ci-dessous (`GO=.tools/go/bin/go`).

## Review Focus

1. **Double clic / deux onglets.** Deux POST d'action simultanés pour le même joueur ne doivent jamais dépenser l'énergie deux fois ni dupliquer des ressources. Les actions sont sérialisées par joueur (verrou + transaction). Test dans la Task 12.
2. **Retour après des semaines d'absence.** `Advance` sur 30 jours doit rester rapide et borner les jauges entre 0 et 100. Le coma doit se déclencher une seule fois, au bon moment. La péremption ne doit jamais rendre un stock négatif. Test dans la Task 5.
3. **Changement d'heure (DST) à Paris.** Il ne doit y avoir ni tick horaire en double ou manquant, ni péremption en double la nuit du changement. Test dans la Task 5.
4. **Données YAML corrigées à la main avec une faute** (id de ressource inexistant dans une recette). Le démarrage doit échouer avec un message qui nomme le fichier et l'id, sans panic à l'exécution. Test dans la Task 3.
5. **Formulaires forgés** : action indisponible sur la case, quantité négative à manger, déplacement hors carte ou en mer sans barque, fabrication sans livre. Le serveur doit refuser avec un message, et l'état ne doit pas changer. Tests dans les Tasks 6, 7 et 13.

---

## Structure des fichiers

```
.gitignore  README.md  go.mod  config.example.yaml
cmd/server/main.go            point d'entrée : config, contenu, base, HTTP
cmd/extract-wiki/main.go      wiki → data/*.yaml
cmd/fidelity/main.go          rapport des valeurs guess
internal/config/config.go     chargement config.yaml (valeurs guess réglables)
internal/content/             types de contenu, chargement + validation YAML
  types.go  load.go  validate.go  testdata/mini/*.yaml
internal/wikitext/            parsing wikitext (modèles, tableaux, liens fichier)
  template.go  table.go
internal/extract/             extracteurs par domaine (terrains, îles, ressources, actions, recettes, niveaux, aptitudes)
internal/game/                moteur de règles pur
  state.go  clock.go  advance.go  actions.go  craft.go  levels.go  rng.go
internal/store/               SQLite : schéma, utilisateurs, invitations, sessions, états joueurs
  db.go  users.go  players.go
internal/web/                 HTTP : routes, sessions, gabarits
  server.go  auth.go  public.go  game.go  admin.go  templates/*.tmpl
data/                         contenu YAML (généré puis relu)
assets/                       assets servis (media/7, ruffle, javascript, favicon, wiki-img)
sources/                      archive brute (wiki, site, decompiled, wayback, raw, forum, scrapers)
deploy/                       650km.service, build.sh, DEPLOY.md
```

---

### Task 1 : dépôt, toolchain portable et import de l'archive

**Files :**
- Create : `.gitignore`, `README.md`, `go.mod`, `scripts/setup-go.sh`, `scripts/import-archive.sh`
- Create (copies) : `assets/**`, `sources/**`

**Interfaces :**
- Produces :
  - module Go `km650` ;
  - `assets/` racine des fichiers servis, avec `assets/media/7/...` tel que l'URL ;
  - `sources/wiki/pages/Main/*.wiki` ;
  - `sources/wiki/images/*` ;
  - `assets/wiki-img/` (copie de `sources/wiki/images`, servie sous `/wiki-img/`).

- [ ] **Step 1 : écrire `scripts/setup-go.sh`.**
  - Il télécharge l'archive zip officielle de la dernière version stable de Go pour `windows-arm64`, depuis `https://go.dev/dl/?mode=json`. Il l'extrait dans `.tools/go`, sans installation système.
  - Il est idempotent : si `.tools/go/bin/go.exe` existe, il ne fait rien.
- [ ] **Step 2 : lancer `bash scripts/setup-go.sh && .tools/go/bin/go version`.** Résultat attendu : `go version go1.xx windows/arm64`.
- [ ] **Step 3 : écrire `.gitignore`** (`.tools/`, `*.db`, `*.db-wal`, `*.db-shm`, `config.yaml`, `/bin/`).
- [ ] **Step 4 : écrire `scripts/import-archive.sh <archiveDir>`.** Il copie `C:\Users\kikik\650km-archive` ainsi :

  | Source dans l'archive | Destination dans le dépôt |
  |---|---|
  | `site/media`, `site/ruffle`, `site/javascript`, `site/favicon.ico` | `assets/` (en renommant `ruffle__v_3.js`, ou le nom produit par le crawler, en `ruffle.js`) |
  | `site`, `wiki`, `decompiled`, `wayback`, `raw` | `sources/` |
  | `scripts/*.mjs` | `sources/scrapers/` |
  | `README.md` | `sources/ARCHIVE.md` |
  | `wiki/images` | `assets/wiki-img/` |
  | `forum` (si présent et terminé) | `sources/forum/` |

  Il ne copie jamais `tools/`.
- [ ] **Step 5 : lancer le script et `$GO mod init km650`.** Vérifier que `ls assets/media/7/css/style.css sources/wiki/pages/Main/Terrains.wiki` répond sans erreur.
- [ ] **Step 6 : écrire le `README.md`** : but du projet, rappel que le dépôt est privé (autorisation du créateur limitée à l'archivage), arborescence, commandes.
- [ ] **Step 7 : commit** (`chore: dépôt, toolchain portable, import de l'archive`).

---

### Task 2 : parseur wikitext

**Files :**
- Create : `internal/wikitext/template.go`, `internal/wikitext/table.go`
- Test : `internal/wikitext/wikitext_test.go`

**Interfaces :**
- Produces :
  - `type Template struct { Name string; Params map[string]string }`
  - `func Templates(src, name string) []Template` : tous les `{{name|...}}`, avec les modèles imbriqués pris en compte et les paramètres nommés nettoyés (espaces de début et de fin supprimés).
  - `func Table(src string) [][]string` et `func Tables(src string) [][][]string` : tableaux `{| ... |}`, cellules par ligne. `||` est géré, ainsi que les attributs `style=...|valeur`, `colspan` et `rowspan` (cellule répétée).
  - `func FileLinks(s string) []string` : noms de fichiers des `[[Fichier:X]]`, `[[File:X]]` et `[[Image:X|...]]`.
  - `func Inner(s string, tmpl string) []string` : 1er paramètre de chaque `{{tmpl|X}}` (par exemple `animal`, `végétal`, `action`, `terrain`).
  - `func PlainText(s string) string` : liens et balises retirés.

- [ ] **Step 1 : écrire les tests** avec des extraits réels :
  - `TestTemplatesFicheterrain` : le bloc `Clairière` de `Terrains.wiki` donne `Params["nom"]=="Clairière"` et `Params["cnMokona"]=="D5, D6, D7, E4, E5, E6, E7, F6"`.
  - `TestTableColspanRowspan` : le tableau « Ramassage » de la feuille dans `Actions.wiki` donne une ligne avec `Normale` et `Haute`.
  - `TestFileLinks` : `"[[Fichier:Chasser.gif]] [[Image:Bois.gif|30px|link=X]]"` donne `["Chasser.gif","Bois.gif"]`.
  - `TestInner` : `"{{animal|Aigle}} {{animal|Cerf}}"` avec `animal` donne `["Aigle","Cerf"]`.
- [ ] **Step 2 : `$GO test ./internal/wikitext/`** doit échouer (fonctions non définies).
- [ ] **Step 3 : implémenter.** Utiliser un scanner à profondeur d'accolades et de crochets, pas d'expressions régulières pour l'imbrication.
- [ ] **Step 4 : `$GO test ./internal/wikitext/`** doit passer.
- [ ] **Step 5 : commit** (`feat(wikitext): parseur de modèles, tableaux et liens`).

---

### Task 3 : types de contenu, chargement et validation

**Files :**
- Create : `internal/content/types.go`, `load.go`, `validate.go`, `testdata/mini/*.yaml`
- Test : `internal/content/content_test.go`

**Interfaces :**
- Produces (champs YAML en `snake_case`, chaque type a `Source string yaml:"source"`, qui vaut `retro`, `wiki`, `forum` ou `guess`) :
  - `type Vital string` (`faim`, `soif`, `hygiene`, `sante`, `energie`)
  - `type Resource struct { ID, Name, Image string; Consumable bool; SpoilPerDay int; Eat map[Vital]int; Source string }`
  - `type Terrain struct { ID, Name, Color, Banner string; Marine, CampAllowed bool; Actions, Animals []string; Source string }`
  - `type Island struct { ID, Name string; Start bool; Grid [9][9]string /* terrain id, row A..I = index 0..8, col 1..9 */; Special map[string]string /* "D4" -> terrain id rare */; Source string }`
  - `type Action struct { ID, Name, Image string; Kind string /* move|gather|drink|wash|nap|camp_install */; Energy int; Yields string; Quantity string /* normal|high */; Requires string; CampOnly bool; Vital Vital; Min, Max int; Source string }`
  - `type Item struct { ID, Name, Image, Category string /* book|camp|bidouille|clothing|weapon|shield|tool */; Slot string; Durability int; BookLevel int; Source string }`
  - `type Recipe struct { Item, Book string; Needs map[string]int /* resource or item id */; Count int; Source string }`
  - `type Objective struct { Kind string /* own_camp|own_item|own_resource|equipped */; Target string; Count int }`
  - `type Level struct { N int; Objectives []Objective; Source string }`
  - `type Aptitude struct { ID, Name string; Max int; RequiresAptitude string; RequiresPoints int; Source string }`
  - `type Content struct { Resources map[string]Resource; Terrains map[string]Terrain; Islands map[string]Island; Actions map[string]Action; Items map[string]Item; Recipes []Recipe; Levels []Level; Aptitudes map[string]Aptitude }`
  - `func Load(dir string) (*Content, error)` : lit `resources.yaml`, `terrains.yaml`, `islands/*.yaml`, `actions.yaml`, `items.yaml`, `recipes.yaml`, `levels.yaml` et `aptitudes.yaml`, puis appelle `Validate`.
  - `func (c *Content) Validate() error` : renvoie toutes les erreurs jointes avec `errors.Join`, chacune au format `fichier: id: problème`.

- [ ] **Step 1 : écrire `testdata/mini/`.** Une île 9×9 de 2 terrains (`plage` marine=false, `lagon` marine=true). Ressources `bois`, `feuille` et `fruits_et_legumes` (consommable, SpoilPerDay 5, Eat faim+1 soif+1). Actions `ramasser_des_feuilles` (gather, Energy 5, Yields feuille, normal) et `se_deplacer` (move, Energy 2). Un livre `manuel_de_survie_1` (BookLevel 1). Une recette `ficelle` (Book manuel_de_survie_1, Needs feuille 5). Niveaux 1-2. Aptitude `construction` Max 30 et `architecture` RequiresAptitude construction, RequiresPoints 15.
- [ ] **Step 2 : écrire les tests :**
  - `TestLoadMini` : chargement sans erreur, `len(c.Islands["test"].Grid)==9`.
  - `TestValidateUnknownRef` : une recette `Needs{"inexistant":1}` donne une erreur qui contient `recipes.yaml` et `inexistant`.
  - `TestValidateSourceRequired` : une ressource sans `source` donne une erreur.
  - `TestValidateGridTerrain` : une case d'île avec un terrain inconnu donne une erreur qui contient l'id de l'île et la coordonnée (`B7`).
- [ ] **Step 3 : `$GO test ./internal/content/`** doit échouer.
- [ ] **Step 4 : implémenter `Load` et `Validate`.** Valider :
  - toutes les références croisées ;
  - `source` ∈ {retro, wiki, forum, guess} ;
  - l'énergie entre 0 et 100 ;
  - `Min ≤ Max` ;
  - au moins une île `Start`.
- [ ] **Step 5 : `$GO test ./internal/content/`** doit passer.
- [ ] **Step 6 : commit** (`feat(content): types, chargement et validation du contenu`).

---

### Task 4 : extraction du wiki vers `data/`

**Files :**
- Create : `internal/extract/terrains.go`, `islands.go`, `resources.go`, `actions.go`, `recipes.go`, `levels.go`, `aptitudes.go`, `ids.go`, `cmd/extract-wiki/main.go`
- Test : `internal/extract/extract_test.go`
- Create (générés puis relus) : `data/*.yaml`, `data/islands/*.yaml`

**Interfaces :**
- Consumes : `wikitext.*`, `content.*`
- Produces :
  - `func ID(name string) string` : minuscules, accents retirés, non-alphanumériques remplacés par `_`, `_` multiples fusionnés. `"Fruits et légumes"` donne `fruits_et_legumes`.
  - Une fonction par domaine, `func Terrains(wikiDir string) ([]content.Terrain, error)` et ainsi de suite ; `cmd/extract-wiki -wiki sources/wiki/pages/Main -out data`.
  - Les fichiers générés portent `source: wiki`. Les champs que le wiki ne donne pas sont remplis avec la valeur de repli indiquée ci-dessous et `source: guess`.

Sources et règles d'extraction :

| Domaine | Page wiki | Règle |
|---|---|---|
| Terrains | `Terrains.wiki`, modèles `Ficheterrain` | `nom`, `couleur`, `banniere` (fichier), actions = `FileLinks(action)` sans `.gif` + `Inner(action,"action")`, animaux = `Inner(bestiaire,"animal")`, `CampAllowed` = présence de « Installer son campement ». `Marine` = section « Terrains marins ». |
| Îles | `Terrains.wiki`, champs `cn<Île>` | Pour chaque terrain et chaque île (Shaolan, Mokona, Inaho, Karaho, Melanah, Namoha, Nowel), placer l'id du terrain aux coordonnées listées (lettre = ligne A..I, chiffre = colonne 1..9). Les terrains rares vont aussi dans `Special`. Une case qu'aucune fiche ne couvre devient `ocean` (terrain marin, `source: guess`). Shaolan `Start: true`. Toute case revendiquée par deux terrains est signalée dans le log et l'id de la fiche « rare » l'emporte. |
| Ressources | `Ressources de base.wiki` | Sections Permanents et Consommables. « N unités perdues par jour » donne `SpoilPerDay`. Les lignes « Faim : +1% » donnent `Eat`. |
| Actions | `Actions.wiki` | Tableaux « Ramassage » : la ressource vient de la 1re cellule (`FileLinks`), l'action de l'en-tête, `Quantity` de la ligne Quantité (`Normale` donne normal, `Haute` donne high), `Requires` de la ligne Nécessite. Énergie : 5, sauf déplacement 2 et pièges 0 (wiki). Se laver / Prendre une douche / Boire de l'eau : `Vital`, `Min`/`Max` 5/35 si la page le donne, `CampOnly` d'après les notes. Autres actions de boisson ou de lavage hors campement : 5/20 `guess`. |
| Objets et recettes | `Coût de fabrication.wiki` (+ `Équipement du campement.wiki`, `Vêtements.wiki`, `Armes.wiki`, `Boucliers.wiki`, `Bidouilles *.wiki`, `Livres.wiki`) | Le livre vient des titres de section (« Livres d'armes » + « Livre 1 », qui donnent `livre_d_armes_1`). Les ingrédients viennent de la 2e colonne (quantité suivie de `[[Image:X]]`). `Image` = 1er `FileLinks` de la 1re colonne. `Durability` = « Solidité » si présente, sinon 0. |
| Niveaux 1-10 | `Niveaux.wiki` | Puces « Posséder N unités de X » (own_resource), « Posséder 1 X » (own_item, ou own_camp pour campement), « Etre équipé d'un(e) X » (equipped). |
| Aptitudes | `Aptitudes.wiki` | Nom, maximum, prérequis « se débloque après N points en X ». |

- [ ] **Step 1 : écrire les tests** sur les vraies pages de `sources/wiki/pages/Main` :
  - `TestID` : `ID("Fruits et légumes")=="fruits_et_legumes"`, `ID("Livre d'armes 1")=="livre_d_armes_1"`.
  - `TestTerrainsClairiere` : le terrain `clairiere` a `Color=="#c9fd63"` et contient `installer_son_campement` dans `Actions` et `aigle` dans `Animals`.
  - `TestIslandShaolan` : `Grid[3][3]=="pirogue_de_haka"` (D4), `Grid[8][8]=="crique_sauvage"` (I9), et les comptes par terrain égalent le tableau de `Shaolan.wiki` (plage 18, jungle 13, lisière 11, lagon 10…) ± les cases rares.
  - `TestResources` : `fruits_et_legumes` donne SpoilPerDay 5, Eat{faim:1,soif:1} ; `viande` donne SpoilPerDay 2, Eat{faim:5,sante:2,hygiene:-2}.
  - `TestRecipesFronde` : la recette de `fronde` a Book `livre_d_armes_1`, Needs{bois:10,feuille:5,pierre:5}.
  - `TestLevel1` : niveau 1 = [own_camp 1, own_resource fruits_et_legumes 50].
- [ ] **Step 2 : `$GO test ./internal/extract/`** doit échouer.
- [ ] **Step 3 : implémenter les extracteurs et `cmd/extract-wiki`.** La commande écrit les YAML triés par id pour des diffs stables.
- [ ] **Step 4 : `$GO test ./internal/extract/`** doit passer.
- [ ] **Step 5 : générer** avec `$GO run ./cmd/extract-wiki -wiki sources/wiki/pages/Main -out data`. Ajouter le test `TestDataLoads`, qui charge `../../data` avec `content.Load`.
- [ ] **Step 6 : relecture manuelle.**
  - Comparer chaque grille d'île avec l'image `sources/wiki/images/Carte_<île>.jpg` (lire l'image) et corriger les cases `ocean` douteuses à la main, avec `source: wiki`.
  - Corriger les objets ou recettes mal parsés.
  - Noter chaque correction dans `data/CHANGES.md`.
- [ ] **Step 7 : `$GO test ./...`** doit passer, `TestDataLoads` compris.
- [ ] **Step 8 : commit** (`feat(extract): extraction du wiki vers data/ + relecture`).

---

### Task 5 : état du joueur, horloge et `Advance`

**Files :**
- Create : `internal/game/state.go`, `clock.go`, `advance.go`, `rng.go`, `internal/config/config.go`
- Test : `internal/game/advance_test.go`, `internal/config/config_test.go`

**Interfaces :**
- Produces :
  - `type Config struct { TimeMultiplier float64; EnergyRegen int /*30*/; EnergyRegenEvery time.Duration /*30m*/; Decay map[content.Vital]int /*faim 2, soif 1, hygiene 1*/; ComaDuration time.Duration /*4h*/; GatherNormal, GatherHigh [2]int; BookFindChance float64; CraftEnergy int /*5*/; ComaWakeHealth int /*20*/; Location *time.Location; Listen, DB, Assets, Data, AdminLogin, AdminPassword string }` dans `internal/config`, avec `func Default() Config`. `Load` vient en Task 10.
  - `type Pos struct { Island string; Row, Col int }`
  - `type State struct { Vitals map[content.Vital]int; Pos Pos; Camp *Pos; Inventory map[string]int; Equipped map[string]string; Level int; AptitudePoints int; Aptitudes map[string]int; ComaUntil time.Time; InComa bool; NapDay string /*YYYY-MM-DD Paris*/; LastHour time.Time; LastEnergy time.Time; LastDay string; Log []string }`
  - `func NewState(c *content.Content, start Pos, now time.Time) State` : toutes les jauges à 100, Level 1, inventaire vide.
  - `func Advance(s *State, c *content.Content, cfg config.Config, now time.Time)`
  - `type RNG interface { Intn(n int) int; Float64() float64 }` ; `func NewRNG(seed int64) RNG`.

Règles appliquées par `Advance` :

| Règle | Valeur | Provenance |
|---|---|---|
| Baisse horaire, comptée en franchissements d'heure pleine UTC entre `LastHour` et `now` | Faim −2, Soif −1, Hygiène −1, multipliées par `TimeMultiplier` puis arrondies | wiki (alignement sur l'heure pleine : guess) |
| Santé à chaque tick horaire | Soif=0 : −2 ; Faim=0 : −1 ; Hygiène=0 : −1 toutes les 2 heures (ticks pairs) | wiki |
| Énergie | +30 à chaque franchissement de demi-heure pleine (`:00` et `:30`), plafond 100 | wiki (alignement : guess) |
| Coma | La première fois que Santé atteint 0 au tick t : `InComa=true`, `ComaUntil=t+ComaDuration/TimeMultiplier`. Pendant le coma, la santé ne baisse plus (guess). | wiki / guess |
| Péremption | Pour chaque date Europe/Paris franchie entre `LastDay` et la date de `now`, chaque consommable perd `SpoilPerDay` unités, avec un plancher à 0 | wiki |
| Bornes | Toutes les jauges restent entre 0 et 100 | — |

- [ ] **Step 1 : écrire les tests** (contenu `testdata/mini`, horloge fixe) :
  - `TestAdvanceHourlyDecay` : de 10:10 à 13:05 (3 franchissements) donne faim 94, soif 97, hygiene 97.
  - `TestAdvanceEnergyHalfHours` : énergie 10, de 10:10 à 11:40 (10:30, 11:00, 11:30) donne 100 (plafond) ; énergie 10, de 10:10 à 10:35 donne 40.
  - `TestAdvanceHealthLossAtZero` : soif 0, faim 0, hygiène 0, santé 50, de 10:10 à 14:05 (ticks 11, 12, 13, 14 ; les heures paires 12 et 14 comptent pour l'hygiène) donnent santé 50 − 4×2 − 4×1 − 2 = 36.
  - `TestAdvanceComaOnce` : santé 3, soif 0, 5 ticks donnent `InComa`, avec `ComaUntil` = heure du 2e tick + 4 h et santé 0 (pas négative).
  - `TestAdvanceSpoilageDaily` : fruits 12, de 23:00 J à 01:00 J+2 Paris donne 2 ; fruits 3 sur 1 jour donne 0.
  - `TestAdvanceLongAbsence` : 30 jours d'absence s'exécutent en moins de 50 ms, avec toutes les jauges entre 0 et 100 et un seul coma (Review Focus 2).
  - `TestAdvanceDST` : du 2026-10-24 22:00 au 2026-10-26 02:00 Paris (passage à l'heure d'hiver), il y a exactement 29 ticks horaires (`now-last` en heures pleines UTC) et 2 péremptions ; du 2026-03-28 22:00 au 2026-03-30 02:00 Paris (passage à l'heure d'été), il y a exactement 27 ticks et 2 péremptions (Review Focus 3).
  - `TestAdvanceMultiplier` : `TimeMultiplier` 2, 1 tick donne faim −4.
  - `TestAdvanceIdempotent` : `Advance(now)` appelé deux fois ne change rien la deuxième fois.
  - `TestConfigDefaults` (dans `internal/config`) : `Default()` a EnergyRegen 30, ComaDuration 4h et Location `Europe/Paris`.
- [ ] **Step 2 : `$GO test ./internal/game/ ./internal/config/`** doit échouer.
- [ ] **Step 3 : implémenter.**
  - Les ticks horaires sont calculés avec `now.Truncate(time.Hour)`, en UTC.
  - Les jours avec `now.In(loc).Format("2006-01-02")`, en itérant date par date.
  - On boucle tick par tick, mais on sort tôt dès que toutes les jauges concernées sont à 0 et que le coma est actif. Sinon, la boucle est bornée par le nombre d'heures (720 pour 30 jours), ce qui reste rapide.
  - Il faut embarquer `time/tzdata` (`import _ "time/tzdata"`) pour que `Europe/Paris` existe dans le LXC et sous Windows.
- [ ] **Step 4 : `$GO test ./internal/game/ ./internal/config/`** doit passer.
- [ ] **Step 5 : commit** (`feat(game): état du joueur, horloge et Advance`).

---

### Task 6 : actions de base

**Files :**
- Create : `internal/game/actions.go`
- Test : `internal/game/actions_test.go`

**Interfaces :**
- Consumes : `State`, `Advance`, `RNG`, `content.*`, `config.Config`
- Produces :
  - `type Input struct { Action string; Dir string /* n,ne,e,se,s,so,o,no */; Eat map[string]int }`
  - `type Result struct { Messages []string; Found map[string]int }`
  - `var ErrRefused = errors.New("refused")`. Les refus renvoient `fmt.Errorf("%w: <message joueur en français>", ErrRefused)` et ne modifient jamais `State`.
  - `func Available(s *State, c *content.Content) []content.Action` : actions de la case courante (actions du terrain, plus celles du campement si on est sur sa case, plus « Se déplacer »).
  - `func Do(s *State, c *content.Content, cfg config.Config, r RNG, in Input, now time.Time) (Result, error)` : appelle `Advance` d'abord.

Règles :

| Action | Règle | Provenance |
|---|---|---|
| Coma | `InComa` refuse tout, sauf « Sortir du coma » si `now ≥ ComaUntil`. Sortie : position = campement (ou case de départ sans campement), santé `ComaWakeHealth` (20, guess). | wiki / guess |
| Énergie | Refus si `Energie < Action.Energy` (« Vous n'avez pas assez d'énergie »). | — |
| Déplacement | 8 directions, 2 % d'énergie. Refus hors grille et vers un terrain `Marine` sans l'objet `barque` dans l'inventaire. | wiki |
| Ramassage | Quantité uniforme dans `GatherNormal` [2,6] ou `GatherHigh` [5,12] (guess). Refus si `Requires` n'est pas possédé. | quantités : guess |
| Boire / se laver | `Vital` + uniforme[Min,Max], plafond 100. Les actions `CampOnly` sont refusées hors de la case du campement. | wiki |
| Installer son campement | 0 d'énergie. Refus si le terrain n'a pas `CampAllowed` ou si un campement existe déjà. Donne l'objectif `own_camp`. | wiki |
| Faire la sieste | Seulement si l'objet `hamac` est possédé et que l'on est au campement, une fois par date Paris (`NapDay`) : énergie 100, santé +20. | wiki |
| Manger | 0 d'énergie. Pour chaque ressource consommable, quantité q ≥ 1 et ≤ stock. Chaque unité applique `Eat`, avec des jauges bornées entre 0 et 100. Refus si une quantité est négative, nulle, supérieure au stock ou non consommable. | wiki |

- [ ] **Step 1 : écrire les tests** (contenu mini, `NewRNG(1)`) :
  - `TestMoveCostsTwo` : énergie 100 donne 98, `Pos` décalée.
  - `TestMoveOffGridRefused` : en A1 vers `no` donne `ErrRefused`, avec un état identique (comparer `reflect.DeepEqual` avant et après).
  - `TestMoveIntoSeaRefusedWithoutBoat`.
  - `TestGatherYieldsInRange` : sur 100 seeds, une quantité de feuille entre 2 et 6 et l'énergie −5.
  - `TestNotEnoughEnergy` : énergie 4 et ramassage donnent `ErrRefused`.
  - `TestActionNotOnCellRefused` : une action d'un autre terrain donne `ErrRefused` (Review Focus 5).
  - `TestEatEffectsAndBounds` : 3 viandes avec faim 95, santé 50 et hygiène 50 donnent faim 100, santé +6, hygiène −6, inventaire −3.
  - `TestEatNegativeRefused`, `TestEatMoreThanStockRefused`.
  - `TestComaBlocksActions`, `TestLeaveComaAfterDuration`.
  - `TestInstallCampOnce`, `TestNapOncePerParisDay`.
- [ ] **Step 2 : `$GO test ./internal/game/`** doit échouer.
- [ ] **Step 3 : implémenter `Available` et `Do`.** Travailler sur une copie profonde de l'état et ne la recopier qu'en cas de succès : c'est ce qui garantit qu'un refus ne change rien.
- [ ] **Step 4 : `$GO test ./internal/game/`** doit passer.
- [ ] **Step 5 : commit** (`feat(game): déplacement, ramassage, soins, campement, sieste, repas`).

---

### Task 7 : livres et fabrication

**Files :**
- Create : `internal/game/craft.go`
- Test : `internal/game/craft_test.go`

**Interfaces :**
- Produces :
  - `func Craftable(s *State, c *content.Content) []content.Recipe` : recettes dont le livre est possédé, ou sans livre.
  - `func Craft(s *State, c *content.Content, cfg config.Config, item string, n int, now time.Time) (Result, error)` : refus si n < 1, livre absent ou ingrédients insuffisants. Sinon, débite les ingrédients et crédite n × `Recipe.Count` (1 par défaut). L'énergie coûte `CraftEnergy` par fabrication (5, guess). Les refus suivent la règle de `ErrRefused`.
  - `func Equip(s *State, c *content.Content, item string) error` : met l'objet dans son `Slot` ; refus s'il n'est pas possédé.
  - Livres trouvés : dans `Do` (Task 6), après un ramassage réussi, avec une probabilité `BookFindChance` (0.03, guess), le joueur reçoit le premier livre non possédé de `BookLevel` ≤ `Level` (ordre : `BookLevel`, puis id). Message : « Vous avez trouvé : <nom> ».

- [ ] **Step 1 : écrire les tests :**
  - `TestCraftConsumesAndProduces` : feuille 12, fabriquer 2 ficelles donne feuille 2 et ficelle 2.
  - `TestCraftWithoutBookRefused`, `TestCraftNotEnoughRefused`, `TestCraftZeroRefused` (états inchangés).
  - `TestEquipRequiresOwnership`.
  - `TestBookFoundOnGather` : un RNG forcé (Float64 renvoie 0) fait trouver `manuel_de_survie_1` au niveau 1.
- [ ] **Step 2 : `$GO test ./internal/game/`** doit échouer.
- [ ] **Step 3 : implémenter.**
- [ ] **Step 4 : `$GO test ./internal/game/`** doit passer.
- [ ] **Step 5 : commit** (`feat(game): livres, fabrication, équipement`).

---

### Task 8 : niveaux 1 à 10 et aptitudes

**Files :**
- Create : `internal/game/levels.go`
- Test : `internal/game/levels_test.go`

**Interfaces :**
- Produces :
  - `type ObjectiveProgress struct { Objective content.Objective; Have int; Done bool }`
  - `func Progress(s *State, c *content.Content) []ObjectiveProgress` : objectifs du niveau `Level`. `own_resource` et `own_item` comptent l'inventaire, `own_camp` vaut `Camp != nil`, `equipped` regarde `Equipped`.
  - `func LevelUp(s *State, c *content.Content) error` : refus si un objectif n'est pas atteint ou si le niveau suivant n'existe pas dans les données. Sinon `Level++` et `AptitudePoints += 6`. Le passage se fait par un bouton explicite (guess, à confirmer par les captures).
  - `func Allocate(s *State, c *content.Content, apt string, pts int) error` : refus si pts < 1, si pts > `AptitudePoints`, si cela dépasse `Max`, ou si le prérequis (`RequiresAptitude` ≥ `RequiresPoints`) n'est pas rempli.

- [ ] **Step 1 : écrire les tests :**
  - `TestProgressLevel1` : camp + 50 fruits donne tous les objectifs `Done`.
  - `TestLevelUpGrantsSix`.
  - `TestLevelUpRefusedIncomplete`.
  - `TestAllocatePrereq` : architecture avec construction 14 donne `ErrRefused`, avec 15 l'allocation passe.
  - `TestAllocateOverMaxRefused`.
- [ ] **Step 2 : `$GO test ./internal/game/`** doit échouer.
- [ ] **Step 3 : implémenter.**
- [ ] **Step 4 : `$GO test ./internal/game/`** doit passer.
- [ ] **Step 5 : commit** (`feat(game): objectifs de niveaux 1-10 et aptitudes`).

---

### Task 9 : stockage SQLite

**Files :**
- Create : `internal/store/db.go`, `users.go`, `players.go`
- Test : `internal/store/store_test.go`

**Interfaces :**
- Produces :
  - `func Open(path string) (*Store, error)` : WAL, `busy_timeout=5000`, migrations idempotentes.
  - Tables :
    - `users(id INTEGER PK, login TEXT UNIQUE COLLATE NOCASE, pass_hash TEXT, is_admin INT, created_at)`
    - `invites(code TEXT PK, created_by INT, used_by INT NULL, created_at)`
    - `sessions(token TEXT PK, user_id INT, expires_at)`
    - `players(user_id INT PK, state_json TEXT, updated_at)`
  - Méthodes :
    - `CreateInvite(by int64) (string, error)` : code aléatoire de 12 caractères.
    - `Register(login, pass, invite string) (int64, error)` : bcrypt, invitation consommée dans la même transaction. Refus si l'invitation est utilisée ou inconnue, si le login est déjà pris, si le login ne fait pas 3 à 20 caractères `[A-Za-z0-9_-]`, ou si le mot de passe fait moins de 6 caractères.
    - `Authenticate(login, pass string) (int64, error)`
    - `NewSession(uid int64, remember bool) (token string, exp time.Time, err error)` : 24 h, ou 30 jours avec « Retenir ».
    - `SessionUser(token string) (int64, error)`
    - `DeleteSession(token string) error`
    - `WithPlayer(uid int64, fn func(*game.State) error) error` : verrou par utilisateur (map de `sync.Mutex`) + transaction `BEGIN IMMEDIATE`. Charge l'état JSON, appelle `fn` et n'enregistre que si `fn` renvoie nil.
    - `GetPlayer(uid int64) (*game.State, error)`
    - `CreatePlayer(uid int64, s game.State) error`
    - `EnsureAdmin(login, pass string) error` : crée ou met à jour le compte admin défini dans la config.

- [ ] **Step 1 : écrire les tests** (base dans `t.TempDir()`) :
  - `TestRegisterConsumesInvite` : la deuxième inscription avec le même code échoue.
  - `TestAuthenticate` : bon mot de passe accepté, mauvais refusé ; le login n'est pas sensible à la casse.
  - `TestSessionExpiry`.
  - `TestWithPlayerSerializes` : 50 goroutines qui font chacune `Energie -= 1` sur un état à 100 donnent exactement 50 (Review Focus 1).
  - `TestWithPlayerRollbackOnError` : un `fn` qui modifie puis renvoie une erreur laisse l'état inchangé en base.
- [ ] **Step 2 : `$GO test ./internal/store/`** doit échouer.
- [ ] **Step 3 : implémenter.**
- [ ] **Step 4 : `$GO test ./internal/store/`** doit passer.
- [ ] **Step 5 : commit** (`feat(store): SQLite, comptes, invitations, sessions, états joueurs`).

---

### Task 10 : configuration et rapport de fidélité

**Files :**
- Create : `config.example.yaml`, `cmd/fidelity/main.go`
- Modify : `internal/config/config.go`
- Test : `internal/config/config_test.go`, `cmd/fidelity/main_test.go`

**Interfaces :**
- Produces :
  - `func Load(path string) (Config, error)` : part de `Default()`, applique le YAML, puis valide les valeurs (multiplicateur > 0, intervalles `[min,max]` cohérents, probabilités entre 0 et 1).
  - Le fichier `config.yaml` a les clés `listen` (`:8650`), `db` (`650km.db`), `assets` (`assets`), `data` (`data`), `admin.login`, `admin.password`, `time.multiplier`, `energy.regen`, `energy.every`, `decay.*`, `coma.duration`, `gather.normal`, `gather.high`, `books.find_chance` et `craft_energy`.
  - Chaque clé `guess` porte un commentaire `# guess` dans `config.example.yaml`.
  - `cmd/fidelity -data data` affiche, pour chaque fichier, le nombre de valeurs par provenance, puis la liste des ids `guess`, et ajoute les valeurs `guess` de la config. La sortie est en Markdown, réutilisable dans `docs/fidelity.md`.

- [ ] **Step 1 : écrire les tests :**
  - `TestLoadOverridesDefaults` : `gather.normal: [1,3]` est lu.
  - `TestLoadRejectsNegative` : un multiplicateur ≤ 0 donne une erreur.
  - `TestFidelityCounts` : sur `internal/content/testdata/mini`, le rapport contient `guess` et le bon total.
- [ ] **Step 2 : `$GO test ./internal/config/ ./cmd/fidelity/`** doit échouer.
- [ ] **Step 3 : implémenter.**
- [ ] **Step 4 : les tests passent.** Lancer `$GO run ./cmd/fidelity -data data > docs/fidelity.md`.
- [ ] **Step 5 : commit** (`feat: config.yaml et rapport de fidélité`).

---

### Task 11 : serveur, assets, pages publiques et authentification

**Files :**
- Create : `internal/web/server.go`, `auth.go`, `public.go`, `templates/layout_public.tmpl`, `templates/accueil.tmpl`, `templates/inscription.tmpl`, `templates/reglement.tmpl`, `cmd/server/main.go`
- Test : `internal/web/public_test.go`

**Interfaces :**
- Consumes : `store.*`, `content.Load`, `config.Load`
- Produces :
  - `func New(cfg config.Config, c *content.Content, st *store.Store, now func() time.Time) http.Handler` : `now` est injecté pour que les tests fixent l'horloge (`time.Now` en production).
  - `func currentUser(r *http.Request) (int64, bool)`
  - Middleware `requireUser` qui redirige vers `/public/accueil.html`.
  - Cookie de session `JSESSIONID`, `HttpOnly`, `SameSite=Lax`.
  - Jeton CSRF par session, dans un champ caché `_csrf` de chaque formulaire POST, sauf `/j_security_check`, protégé par SameSite.

Gabarits publics :
- Ils sont calqués sur `sources/site/public/accueil.html`, `inscription.html` et `reglement.html` : même structure, même `id`/`class`, même CSS `/media/7/css/style.css`, mêmes `<object>` SWF et même config Ruffle.
- Retirer l'overlay Patreon, les encarts Nemo Point Island et les liens externes commerciaux (non-objectifs).
- Horloge `heure.swf` : `flashvars` `heure`, `mn` et `sec` sont l'heure courante à Paris.
- Compteurs : `#enligne` = nombre de sessions actives, `#nbinscrits` = nombre de comptes.
- Inscription : formulaire d'origine, plus un champ « Code d'invitation ». Le formulaire du rétro est à recaler en phase 0.

- [ ] **Step 1 : écrire les tests** (`httptest`, base temporaire, contenu mini) :
  - `TestStaticAssets` : `GET /media/7/css/style.css` répond 200 en `text/css` ; `GET /ruffle/ruffle.js` répond 200.
  - `TestAccueilRenders` : 200, contient `id="menu-connexion"`, `heure.swf` et `name="j_username"`, ne contient pas `patreon`.
  - `TestRegisterWithInvite` : POST inscription avec une invitation valide, puis POST `/j_security_check`, donne 302 vers `/jeu/jouer.html` et le cookie `JSESSIONID`.
  - `TestLoginWrongPassword` : 302 vers `/public/accueil.html?erreur=1`, sans cookie de session.
  - `TestJeuRequiresLogin` : `GET /jeu/jouer.html` sans session donne 302 vers l'accueil.
  - `TestLogout` : `/j_acegi_logout` supprime la session.
  - `TestPathTraversal` : `GET /media/../config.yaml` ne sert pas le fichier.
- [ ] **Step 2 : `$GO test ./internal/web/`** doit échouer.
- [ ] **Step 3 : implémenter.**
  - Les assets sont servis par `http.FileServer(http.Dir(cfg.Assets))`, limité aux préfixes `/media/`, `/ruffle/`, `/javascript/`, `/wiki-img/` et `/favicon.ico`.
  - Les gabarits sont embarqués avec `embed`.
  - `cmd/server` charge la config, le contenu (et sort avec un message clair si `Validate` échoue), ouvre la base, applique `EnsureAdmin` puis écoute.
- [ ] **Step 4 : `$GO test ./internal/web/`** doit passer, puis tester à la main : `$GO run ./cmd/server -config config.yaml`, ouvrir `http://localhost:8650/public/accueil.html` et vérifier que l'horloge et la bannière SWF s'animent via Ruffle.
- [ ] **Step 5 : commit** (`feat(web): serveur, assets d'origine, accueil, inscription, connexion`).

---

### Task 12 : page de jeu principale et actions

**Files :**
- Create : `internal/web/game.go`, `templates/layout_jeu.tmpl`, `templates/jouer.tmpl`, `templates/nouveau.tmpl`
- Test : `internal/web/game_test.go`

**Interfaces :**
- Consumes : `game.Available`, `game.Do`, `game.Progress`, `store.WithPlayer`, `store.GetPlayer`, `store.CreatePlayer`
- Produces :
  - `GET /jeu/jouer.html`. Sans état joueur : page `nouveau.tmpl`, qui crée l'état sur l'île `Start` à une case de départ (la première case `CampAllowed` de type `plage`, en ordre de lecture ; guess).
  - Avec un état : `Advance`, puis rendu de :
    - les jauges (Faim, Soif, Hygiène, Santé, Énergie), avec les libellés de niveau vert/jaune/orange/rouge du wiki (« Ventre plein », « Petit creux », « Fringale »…) ;
    - la case de déplacement à 8 flèches, avec coordonnées et terrain ;
    - la bannière du terrain ;
    - la mini-carte 9×9 colorée par `Terrain.Color` ;
    - la liste des actions disponibles ;
    - le formulaire « Se nourrir » en bas de page ;
    - les objectifs du niveau en cours ;
    - les messages flash.
  - `POST /jeu/action.html` : `action`, `dir`, `eat[<id>]`, `_csrf`. Appelle `WithPlayer` → `game.Do`, met le résultat ou le refus en message flash (cookie), puis 303 vers `/jeu/jouer.html`. Le nom de cette URL est à recaler sur le rétro en phase 0.
  - Les gabarits `layout_jeu` utilisent les classes et images d'interface présentes dans `style.css` (`Menu_Haut_Connecte.png`, `menujeu.png`, `bg-barre_etat.gif`, `carte_vierge.jpg`…). La structure exacte sera recalée en phase 0.

- [ ] **Step 1 : écrire les tests** (horloge fixe via `now`) :
  - `TestFirstVisitCreatesPlayer`.
  - `TestJouerShowsVitalsAndActions` : contient « Énergie », `ramasser_des_feuilles` et 8 liens ou boutons de direction.
  - `TestActionMoveRedirects` : 303, puis le rendu suivant montre la nouvelle coordonnée.
  - `TestActionRefusedFlash` : une action hors case donne un 303 et le message de refus affiché une seule fois.
  - `TestActionCSRF` : un POST sans `_csrf` donne 403.
  - `TestConcurrentActions` : 20 POST de ramassage parallèles, avec l'énergie à 100, donnent exactement 20 actions acceptées et l'énergie à 0 (Review Focus 1).
- [ ] **Step 2 : `$GO test ./internal/web/`** doit échouer.
- [ ] **Step 3 : implémenter.**
- [ ] **Step 4 : `$GO test ./internal/web/`** doit passer. Jouer 5 minutes à la main : s'inscrire, installer le campement, ramasser, manger, se déplacer.
- [ ] **Step 5 : commit** (`feat(web): page de jeu, actions, mini-carte, repas`).

---

### Task 13 : inventaire, fabrication, campement, niveaux et aptitudes

**Files :**
- Create : `internal/web/pages.go`, `templates/inventaire.tmpl`, `templates/fabrication.tmpl`, `templates/campement.tmpl`, `templates/aptitudes.tmpl`
- Test : `internal/web/pages_test.go`

**Interfaces :**
- Consumes : `game.Craftable`, `game.Craft`, `game.Equip`, `game.Progress`, `game.LevelUp`, `game.Allocate`

Pages (chemins provisoires, à recaler en phase 0) :

| Page | Contenu |
|---|---|
| `GET /jeu/inventaire.html` | Ressources et objets avec images `/wiki-img/<Image>`, quantités, péremption par jour, objets équipés. POST `equip`. |
| `GET /jeu/fabrication.html` | Recettes `Craftable` groupées par livre, ingrédients avec possédé/requis. POST `item`, `n`. |
| `GET /jeu/campement.html` | Équipements de campement possédés ; actions de campement (douche, eau, sieste) quand on est sur la case. |
| `GET /jeu/aptitudes.html` | Niveau, objectifs, bouton « Passer au niveau suivant », points disponibles. POST `apt`, `pts`. |

Tous les POST suivent le schéma PRG + flash + CSRF de la Task 12.

- [ ] **Step 1 : écrire les tests :**
  - `TestCraftPage` : la recette `ficelle` est visible avec le livre et cachée sans lui.
  - `TestCraftPostForgedItemRefused` : un item sans recette donne le flash de refus avec un état inchangé (Review Focus 5).
  - `TestCraftPostNegativeRefused`.
  - `TestLevelUpButton`.
  - `TestAllocateForm`.
  - `TestInventoryShowsSpoilage`.
- [ ] **Step 2 : `$GO test ./internal/web/`** doit échouer.
- [ ] **Step 3 : implémenter.**
- [ ] **Step 4 : `$GO test ./...`** doit passer. Partie manuelle : atteindre le niveau 2 avec le multiplicateur à 1 et `gather.normal` relevé dans la config locale.
- [ ] **Step 5 : commit** (`feat(web): inventaire, fabrication, campement, niveaux, aptitudes`).

---

### Task 14 : administration minimale (invitations)

**Files :**
- Create : `internal/web/admin.go`, `templates/admin.tmpl`
- Test : `internal/web/admin_test.go`

**Interfaces :**
- `GET /admin/` est réservé aux comptes `is_admin` (403 pour les autres). La page liste les invitations (code, utilisé par), propose un bouton « Créer une invitation » (POST, CSRF) et liste les joueurs (login, niveau, île, case).
- Le reste de l'admin (événements, ruines, correction d'état, rechargement à chaud) relève du plan 5.

- [ ] **Step 1 : écrire les tests :** `TestAdminForbiddenForPlayers`, `TestAdminCreatesInvite`.
- [ ] **Step 2 : `$GO test ./internal/web/`** doit échouer.
- [ ] **Step 3 : implémenter.**
- [ ] **Step 4 : les tests passent.**
- [ ] **Step 5 : commit** (`feat(web): admin des invitations`).

---

### Task 15 : déploiement LXC et import du forum

**Files :**
- Create : `deploy/build.sh`, `deploy/650km.service`, `deploy/DEPLOY.md`
- Modify : `sources/forum/**` (import), `README.md`

**Interfaces :**
- `deploy/build.sh` exécute `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $GO build -trimpath -ldflags "-s -w" -o bin/650km-linux-amd64 ./cmd/server`.
- `650km.service` : utilisateur `km650`, `WorkingDirectory=/opt/650km`, `ExecStart=/opt/650km/650km-linux-amd64 -config /opt/650km/config.yaml`, `Restart=on-failure`.
- `DEPLOY.md` :
  - créer un LXC Debian non privilégié sur pve (192.168.1.75) ;
  - copier `bin/`, `assets/`, `data/` et `config.yaml` dans `/opt/650km` ;
  - activer le service ;
  - inclure le LXC dans les sauvegardes PBS ;
  - pour l'accès : réseau local ou Tailscale. Laisser le reverse proxy en option.

- [ ] **Step 1 : lancer `bash deploy/build.sh && file bin/650km-linux-amd64`.** Résultat attendu : `ELF 64-bit LSB executable, x86-64, statically linked`.
- [ ] **Step 2 : test de fumée local.** `$GO build -o bin/650km.exe ./cmd/server && ./bin/650km.exe -config config.example.yaml` démarre, puis `curl -s localhost:8650/public/accueil.html | grep -c j_username` affiche `1`.
- [ ] **Step 3 : écrire `DEPLOY.md`.** Le déploiement réel sur pve est laissé au propriétaire, ou fait ensemble sur demande : il touche à son infrastructure.
- [ ] **Step 4 : importer le forum.** Quand `C:\Users\kikik\650km-archive\forum.log` se termine par `done`, relancer `scripts/import-archive.sh` pour copier `forum/`.
  - Si `git count-objects -vH` dépasse environ 1 Go après ajout, remplacer `sources/forum/` par `sources/forum.tar.zst`, conformément à la spec.
- [ ] **Step 5 : `$GO test ./...` et `$GO vet ./...`** doivent passer.
- [ ] **Step 6 : commit** (`chore: build Linux, service systemd, guide de déploiement, forum archivé`).
