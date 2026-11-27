# Plan 2 — Mécaniques sourcées, chasse et combat, maladies, objets, îles : plan d'implémentation

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal :** remplacer les estimations du plan 1 par les règles sourcées de la recherche, et ajouter le cœur du jeu solo qui manque :
- objets utilisables (artefacts de caractéristiques) et choix de l'objet de départ ;
- chasse et combat en 5 rounds avec usure, munitions, butin et points d'aventure ;
- maladies et remèdes ;
- livres à cases fixes ;
- voyage entre îles par le dauphin ;
- objectifs générés au-delà du niveau 8.

**Architecture :** même architecture que le plan 1.
- Le contenu nouveau (animaux, maladies, stats des objets, artefacts, prérequis multiples) est extrait du wiki par `internal/extract` vers `data/`, avec la provenance de chaque valeur.
- Les règles vivent dans `internal/game`, testées avec un RNG et une horloge injectés.
- Le web n'ajoute que des pages et des formulaires sur les pipelines existants (`loadState`, `postHandler`, `guardPost`).

**Tech Stack :** inchangée : Go 1.27 portable `.tools/go`, SQLite `modernc`, `yaml.v3` strict, `html/template`.

**Spec :** `docs/superpowers/specs/2026-11-21-650km-remake-design.md`.
**Recherche (source des valeurs) :** `docs/research/2026-11-27-mecaniques.md`. Chaque valeur citée ci-dessous renvoie à une de ses sections (§n). Les valeurs marquées `guess` dans la recherche restent réglables (config ou `data/`) et portent `source: guess`.

## Global Constraints

- Toutes les contraintes globales du plan 1 restent valables : dépôt privé, tout versionné, pas de CGO, provenance obligatoire, URL d'origine, Europe/Paris, horloge injectée, textes en français, commentaires minimaux en anglais.
- **Pas de météo.** Pas d'avantages Patreon.
- **Valeurs V2 en conflit avec le rétro.** On garde la valeur actuelle de la config, et la recherche documente l'alternative. Cela concerne la récupération d'énergie (30 %/30 min contre 15 %/h) et la baisse des jauges (2/1/1). Ces valeurs seront tranchées par la capture du 2026-11-28 : ne pas les changer dans ce plan.
- **Rétrocompatibilité des états** : tout nouveau champ de `game.State` doit avoir une valeur zéro sûre (JSON `omitempty`). Les états existants se chargent sans migration. La réparation au chargement (`Repair`) complète ce qui manque.
- **Tests sur les vraies données** : `internal/extract` `TestDataLoads` et `internal/web` `TestRealDataLevel1` doivent rester verts. Chaque nouvelle extraction ajoute un test sur des valeurs réelles du wiki.
- **Messages de refus** : `ErrRefused` + message en français, et état inchangé sur refus (clone, `Advance`, puis commit).
- Go : `GO=.tools/go/bin/go`.

## Review Focus

1. **Combat** : il se termine toujours (au plus 5 rounds). La santé ne descend jamais sous 0. Le coma est déclenché une seule fois. L'usure ne rend jamais une solidité négative, et l'objet cassé disparaît de l'équipement et de l'inventaire. Testé en Task 6.
2. **Maladies** : la fraction −0,5 %/h s'accumule correctement sur de longues absences. Le cumul suit la règle de gravité et de demi-durée. Une maladie expirée disparaît. Testé en Task 5.
3. **Objets utilisés** : la quantité utilisée est bornée par le stock, et un objet non utilisable est refusé. L'effet est appliqué une fois et borné entre 0 et 100. Testé en Task 3.
4. **Formulaire d'inscription forgé** : un objet de départ inconnu est refusé, et rien n'est créé. Testé en Task 4.
5. **Voyage** : un dauphin sans 150 poissons, ou vers une île non découverte ou verrouillée, est refusé avec un état inchangé. Testé en Task 7.

---

### Task 1 : modèle de contenu étendu et extraction (animaux, maladies, stats d'objets, artefacts, prérequis multiples)

**Files :** `internal/content/types.go`, `validate.go`, `load.go` ; `internal/extract/animals.go`, `diseases.go`, `items.go` (stats), `aptitudes.go` ; tests ; `data/animals.yaml`, `data/diseases.yaml` (nouveaux), `data/items.yaml`, `data/aptitudes.yaml` (régénérés).

**Interfaces (produites) :**
- `type Animal struct { ID, Name, Image string; Level int; AttackMin, AttackMax, LifeMin, LifeMax int; Loot map[string]int; AP int; Marine bool; Source string }`, dans `Content.Animals map[string]Animal`. Le champ `Terrain.Animals` existant référence désormais ces ids, et `Validate` les vérifie.
- `type Disease struct { ID, Name string; Severity int; PerHour map[Vital]float64; DurationHours int; Remedies []string; Source string }`, dans `Content.Diseases`. `Severity` vaut 1 à 4 : diarrhée 1 et tuberculose 4 sont sourcées, les autres sont `guess` selon §4.
- `Item` gagne :
  - `Attack, Defense, Hunt, Fish int` ;
  - `TwoHanded bool` ;
  - `Ammo string` (id de la ressource ou de l'objet consommé par round) ;
  - `Use *ItemUse`, avec `type ItemUse struct { Vital map[Vital]int; Cures []string; ReduceDiseaseHours int; LeaveComa bool; Gather map[string]float64; DurationHours int }`.
- `Aptitude` : `RequiresAptitude`/`RequiresPoints` sont remplacés par `Requires map[string]int`. Il faut une migration de `data/aptitudes.yaml` et adapter `game.Allocate`, qui doit exiger tous les prérequis. Prérequis de §6 : Secret du chasseur, Secret du pêcheur, Bûcheronnage, Excavation, Culture, Logistique, Médecine.
- `Action.Quantity` accepte aussi `small` (`ramasser_des_galets`, `source: wiki`). L'action gagne `Disease float64` (probabilité de base, §4), `OncePerDay bool` et `GainPerLevel int` (actions du campement).
- Pages du wiki :
  - `Animaux.wiki`, avec un modèle par animal : niveau, attaque min/max, vie min/max, butin, PA ;
  - `Maladies.wiki`, avec le tableau de §4 ;
  - `Armes.wiki`, `Vêtements.wiki`, `Boucliers.wiki`, pour les effets « Attaque : +7 / Chasse : +1 / Solidité : 15 / Défense », « deux mains » et les munitions ;
  - `Artefacts de caractéristiques.wiki` et `Artefacts de ressource.wiki`, pour le sachet de thé (+30 énergie), la graine de guarana (+50), la barre de céréales (Faim +30, `guess` d'après §12), le tube d'aspirine (soigne fièvre et infection), le pet de lapin (sortie de coma), le café chaud (+100 sur les 4 jauges) et la machette à bois (+10 % de bois pendant 5 jours).

- [ ] Tests d'extraction sur les vraies pages :
  - l'ours blanc donne viande 30, graisse animale 5, os 25, PA 40, fourrure 4 (§2) ;
  - le coutelas en os a Attaque 7, Chasse 1, Solidité 15 ;
  - la fièvre fait Hygiène −5 et Santé −1 par heure, dure 15 h et se soigne avec l'anti fièvre léger ;
  - le sachet de thé donne Énergie +30 ;
  - Secret du chasseur exige Chasse 20, Bivouac 20, Scout 10 et Maîtrise de la terre 10.
- [ ] Tests de `Validate` : animal inconnu dans un terrain ; maladie inconnue dans un remède ; prérequis vers une aptitude inconnue.
- [ ] Implémenter, régénérer `data/`, et noter dans `data/CHANGES.md` et `extract-log.md` tout ce qui n'est pas extrait.
- [ ] `$GO test ./...` vert. Commit `feat(content): animaux, maladies, stats d'objets, artefacts, prérequis multiples`.

### Task 2 : ramassage, coma, campement et fabrication selon les sources (§1, §5, Écarts)

**Files :** `internal/game/actions.go`, `craft.go`, `advance.go` ; `internal/config` ; `config.example.yaml` ; `data/actions.yaml` (régénéré via l'extracteur) ; tests.

**Règles :**
- Quantité normale = `round(randint(1,10) × (1 + Σbonus))`, avec Σbonus = 0,02 × Scout pour bois, feuille et pierre, plus le bonus des artefacts actifs (Task 3), plafonné à +1,40. Maîtrise de la terre (fruits, os) et Maîtrise de l'eau (coquillages) : 0,02 par point, `guess`. Config : `gather.base: [1,10]` (wiki), `gather.scout_per_point: 0.02`.
- Quantité haute = `randint(1,20) × (1 + 0,0667 × points)`, avec Bûcheronnage pour couper et Excavation pour excaver, sans bonus d'artefact (`guess`).
- Quantité petite = `randint(1,5) × (1 + Σbonus)` (`guess`).
- Coma : au réveil, Santé, Faim, Soif et Hygiène à 50 et Énergie à 100. Le lieu est le campement, sinon le site de crash de l'île (case de type `site_de_crash`), sinon le départ. La config `coma.wake_vitals: 50` remplace `wake_health`. Garder la clé `wake_health` lisible pour compatibilité, puis la retirer de l'exemple.
- Actions du campement (`boire_de_l_eau`, `prendre_une_douche`, `recolter_son_champ`) : 0 énergie, une fois par date de Paris chacune (`State.DailyDone map[string]string`, id → date). Gain = `GainPerLevel` × niveau de l'équipement possédé : 5 × niveau (wiki, §Écarts). Le niveau vient du suffixe de l'objet ou d'un champ `level`, à décider à l'extraction et à documenter.
- Fabrication : `craft_energy` passe à 0 par défaut (`guess`, aucune source n'indique de coût).
- Boissons de terrain (`guess` §Écarts) : eau salée 2 à 8, fraîche 5 à 15, source 10 à 30. Risque de maladie selon la Task 5.

- [ ] Tests :
  - 1 000 tirages de quantité normale à Scout 0 restent dans [1,10] ;
  - à Scout 30, le maximum observé est ≤ 16 ;
  - réveil du coma : 4 jauges à 50, Énergie à 100, au site de crash quand il n'y a pas de campement ;
  - douche : refusée une deuxième fois le même jour, accordée après minuit à Paris, gain de 5 × niveau ;
  - fabrication sans coût d'énergie.
- [ ] Implémenter, régénérer `data/` (galets en `small`, coûts du campement), adapter les tests existants et `TestRealDataLevel1`.
- [ ] Commit `feat(game): ramassage, coma et campement selon les sources`.

### Task 3 : objets utilisables (artefacts de caractéristiques et de ressource)

**Files :** `internal/game/use.go` (nouveau), `state.go` ; `internal/web/pages.go` et le gabarit inventaire ; tests.

**Interfaces :**
- `func Use(s *State, c *content.Content, cfg config.Config, item string, n int, now time.Time) (Result, error)`, selon le schéma `commit` (clone, `Advance`, refus en coma sauf pour un objet `LeaveComa`).
  - Effets : jauges `+Vital × n`, bornées à 100 ; `Cures` retire la maladie si elle est dans la liste (Task 5) ; `ReduceDiseaseHours` ; `LeaveComa` (pet de lapin : sortie immédiate, comme `sortir_du_coma`).
  - `Gather` et `DurationHours` ajoutent un bonus actif : `State.Buffs []Buff{Item string; Gather map[string]float64; Until time.Time}`. Deux exemplaires du même objet ne se cumulent pas : on prolonge (`guess`) ou on refuse (« déjà actif »). Choisir le refus et le documenter.
  - Les objets sans `Use` sont refusés (« Cet objet ne s'utilise pas »). `n` est compris entre 1 et le stock, et `n ≤ MaxCraft`.
- Web : formulaire « Utiliser » dans l'inventaire (POST `/jeu/inventaire.html` avec `use`, `n`), sur `postHandler`.

- [ ] Tests : sachet de thé ×2 à énergie 50 donne 100 (borné) ; pet de lapin en coma donne une sortie avec les 4 jauges à 50 ; aspirine sans maladie est utilisée sans effet sur les maladies (`guess` : on autorise et le message le dit) ; objet inconnu ou non utilisable refusé ; machette active puis bonus de bois appliqué pendant 5 jours puis expiré ; formulaire forgé refusé.
- [ ] Commit `feat(game): objets utilisables et bonus temporaires`.

### Task 4 : inscription avec objet de départ et cadeaux (§12)

**Files :** `internal/web/public.go`, `templates/inscription.tmpl` ; `internal/store` (si besoin de passer le choix) ; création de l'état au premier accès.

**Règles :**
- Le formulaire reprend les trois choix du HTML d'origine (`sources/site/public/inscription.html`, `name`/`value` d'origine 18, 19 et 20) : 3 tubes d'aspirine, une machette à bois, 3 barres de céréales. S'y ajoute pour tous le texte « 50 sachets de thé offerts » (rétro).
- Le choix est stocké avec le compte (`users.start_item`, migration idempotente). Il est appliqué dans `NewState` (ou au premier accès) avec `config.start.tea` (50, rétro, documenté : V2 = 20).
- Choix absent ou inconnu : réaffichage avec « Choisissez un objet de départ. », et aucun compte n'est créé.

- [ ] Tests : inscription avec la valeur 19 puis premier accès : inventaire avec 1 machette à bois et 50 sachets de thé ; valeur forgée 99 refusée sans compte créé ; les comptes existants sans choix ne reçoivent rien de plus (pas de rétroactivité).
- [ ] Commit `feat(web): objet de départ et sachets de thé à l'inscription`.

### Task 5 : maladies (§4)

**Files :** `internal/game/disease.go` (nouveau), `advance.go`, `actions.go`, `use.go` ; config `disease.*` ; tests.

**Règles :**
- `State.Disease *ActiveDisease{ID string; Until time.Time; Frac map[Vital]float64}`.
- À chaque tick horaire, appliquer `PerHour`. Les fractions s'accumulent dans `Frac` : la partie entière est appliquée, le reste est gardé. À l'expiration (`Until ≤ tick`), la maladie disparaît.
- Risque par action à risque : `p = base × hygieneMult × (1 − Médecine/60)`.
  - `base` vient de `Action.Disease`.
  - Pour l'eau fraîche ou de source : 0,05 si Santé < 100, sinon 0,01.
  - `hygieneMult` vaut 1 si Hygiène ≥ 50, 1,5 entre 25 et 49, 2 en dessous de 25.
  - Valeurs `guess`, réglables en config.
- Tirage de la maladie par gravité : 60 / 25 / 12 / 3 %, `guess`, en config.
- Durée × (1 − 0,01 × Maîtrise de l'eau).
- Cumul : on garde la maladie de plus haute gravité, avec une durée égale au reste plus la moitié de la durée normale de la nouvelle (sûr). À gravité égale, on garde la maladie en cours, rallongée de la même façon.
- Le coma ne guérit pas.
- Remède (Task 3) : `Cures` contenant la maladie : retrait ; `ReduceDiseaseHours` : `Until −= h`.
- Affichage sur `jouer.html` : maladie en cours, effet et heure de fin, dans la zone `#maladie`.

- [ ] Tests :
  - fièvre sur 15 h : Hygiène −75, Santé −15, puis disparition ;
  - diarrhée −0,5 Santé/h sur 4 h : −2 exactement ;
  - cumul rhume (20 h, reste 12) puis tuberculose : tuberculose 48 + 6 = 54 h ;
  - cumul à gravité égale ;
  - risque : avec un RNG forcé, la maladie est attrapée sur « ramasser des champignons » ;
  - 30 jours d'absence : pas de dérive, et la maladie expire au bon tick.
- [ ] Commit `feat(game): maladies, risques, cumul et remèdes`.

### Task 6 : chasse et combat (§2)

**Files :** `internal/game/combat.go` (nouveau), `actions.go`, `levels.go` (compteur de tués) ; `internal/web` : résultat de combat sur `jouer.html` dans `#resultat`, avec les ids d'origine `#combat-*` de style.css si possible ; tests.

**Règles :**
- Attaque = floor(Santé/10) + Secret du chasseur + Attaque de l'arme (et des munitions) + vêtements et bouclier.
- Défense = floor(Santé/10) + Défense des vêtements et du bouclier − malus d'une arme à deux mains.
- Chasse = aptitudes Chasse et Secret du chasseur + Chasse de l'arme + bonus actifs.
- Action « Chasser » (5 %) : rencontre avec p = min(0,9 ; 0,05 + Chasse/250) (`guess`, config).
  - Animal : tirage parmi ceux du terrain avec `Level ≤ niveau du joueur`, poids 1/max(1, Level) (`guess`).
  - Les animaux marins ne sont accessibles que par « Chasser un animal marin », qui demande une arme d'hast ou de jet (champ à extraire, ou liste d'ids en config si l'extraction ne le donne pas).
- Déplacement à partir du niveau 11 : rencontre avec p = 0,02 + Chasse/1000 (`guess`), parmi n'importe quel animal du terrain.
- Combat :
  - stats de l'animal tirées uniformément dans [min, max] ;
  - au plus 5 rounds ;
  - dans chaque round, l'animal frappe d'abord avec `randint(0, att)` (0 possible, §2) : dégâts = max(0, coup − Défense) sur la Santé, puis le joueur frappe avec `randint(1, Att)` ;
  - victoire dès que les dégâts cumulés dépassent la vie de l'animal ;
  - Santé à 0 : coma (même règle que l'`Advance`) ;
  - après 5 rounds sans issue : « L'animal s'enfuit », sans butin.
- Usure :
  - l'arme perd 1 par round où le joueur frappe ;
  - chaque vêtement porté perd `randint(0,3)` quand l'animal touche (coup > 0) ;
  - à 0, l'objet est détruit : retiré de l'équipement et de l'inventaire, mais ses bonus restent acquis jusqu'à la fin du combat ;
  - la solidité restante est suivie dans `State.Wear map[string]int` (id → solidité restante de l'exemplaire équipé ; initialisée à `Item.Durability` à l'équipement).
- Munitions : 1 par round où le joueur frappe avec une arme qui en demande. Sans munition, l'arme n'apporte pas son attaque (`guess`).
- Victoire : butin et PA ajoutés (`State.AP`), et `State.Kills[animal]++` (sert aux objectifs).
- Résultat : la feuille de combat round par round va dans `Result.Combat` et s'affiche dans `#resultat`.

- [ ] Tests (RNG forcé) :
  - lapin battu en 2 rounds : butin et PA ajoutés, arme −2 ;
  - animal plus fort : coma déclenché une seule fois, santé ≥ 0 ;
  - fuite après 5 rounds ;
  - arme à solidité 1 : cassée au round 1, bonus gardé jusqu'à la fin du combat ;
  - munitions consommées ;
  - chasse refusée sans énergie ;
  - déplacement au niveau 1 jamais attaqué ;
  - déplacement au niveau 11 avec RNG forcé : attaqué.
- [ ] Commit `feat(game): chasse et combat en 5 rounds`.

### Task 7 : livres à cases fixes et voyage entre îles (§1, §8)

**Files :** `internal/game/books.go` (remplace la trouvaille aléatoire de livres de `craft.go`), `travel.go` ; `state.go` ; web (action dauphin sur la crique) ; config ; tests.

**Règles :**
- Livres :
  - à la création de l'état (ou par `Repair` pour les états existants), tirer pour chaque livre de `BookLevel ≥ 1` une case terrestre fixe de l'île de départ, propre au joueur : `State.BookCells map[string]string` (id → libellé de case) ;
  - en entrant sur la case, le livre est trouvé à coup sûr s'il est demandé par un objectif du niveau courant (niveau ≤ 10) ;
  - sinon, il est trouvé avec la probabilité `books.other_chance` (0,25, `guess`) si `Level ≥ BookLevel` ;
  - `books.find_chance` est supprimé.
- Voyage : action intégrée `partir_en_dauphin`, sur une case `crique_sauvage`, avec un champ `ile`.
  - Conditions : l'île est découverte (`State.Islands` : l'île de départ, plus chaque île visitée) ou fait partie des îles « connues » (`travel.known_islands` en config, par défaut les 5 îles principales) ; l'île n'est pas verrouillée (Namoha est verrouillée tant que la quête n'est pas faite, avec `travel.namoha_open: false` en config ; Nowel n'est jamais accessible par le dauphin).
  - Coût : 150 poissons (sûr) et 5 % d'énergie (`guess`).
  - Arrivée : la case `crique_sauvage` de l'île cible.
  - Le coma sur une autre île ramène à la crique d'arrivée (adapter `leaveComa`).

- [ ] Tests :
  - livre trouvé à coup sûr en entrant sur sa case quand il est demandé par un objectif ;
  - les cases sont stables et propres à chaque joueur (deux graines différentes donnent des cases différentes) ;
  - dauphin : pas assez de poissons, île inconnue ou Namoha verrouillée, chaque fois refusé sans changement d'état ;
  - voyage réussi : 150 poissons retirés et arrivée sur la crique de l'île cible.
- [ ] Commit `feat(game): livres à cases fixes et dauphin entre les îles`.

### Task 8 : objectifs au-delà du niveau 8 (§6)

**Files :** `internal/game/levels.go`, `objectives.go` (nouveau) ; `content` (si besoin d'une liste d'objectifs générée et stockée) ; tests.

**Règles :**
- Tant que `data/levels.yaml` n'a pas le niveau N, le générateur produit les objectifs du niveau N à l'entrée dans ce niveau, et ils sont stockés dans `State.Objectives` pour rester stables. Les niveaux 9 et 10 sont générés en attendant la capture, avec un marquage `guess` dans la page Aptitudes (petit « * » + note).
- Générateur (`guess` §6, RNG injecté) : 2 à 6 objectifs.
  - Ressources (70 %) : 1 à 4 ressources parmi les ressources de base. Quantité = round(k × N × U(0,8 ; 1,2)), avec k = 40 pour la plupart et 120 pour coquillages et tissu. Cible = stock courant + quantité.
  - Animaux (20 %) : cible = tués + randint(1, 1 + N/10), pour un animal de niveau ≤ N présent sur l'île.
  - Fabrication (30 %) : 1 à 3 objets dont le livre est possédé.
  - Jauges ≥ X % (10 %).
  - PA : round(15 × N × U(0,8 ; 1,2)) (20 %).
- `Objective` gagne les sortes `kill` (cible animal, compte = `Kills`), `ap` et `vital`.
- Les ressources ne sont pas retirées au passage de niveau, à vérifier demain.

- [ ] Tests : déterminisme à graine fixe ; stabilité (recharger l'état ne change pas les objectifs) ; une cible de ressource tient compte du stock au moment de la génération ; `LevelUp` du niveau 8 vers 9 fonctionne sur les vraies données.
- [ ] Commit `feat(game): objectifs générés au-delà du niveau 8`.

### Task 9 : pièges et pêche (§3)

**Files :** `internal/game/traps.go` (nouveau) ; extraction des actions de pose et de relève depuis `Pièges.wiki` / `Actions.wiki` (données) ; web : pièges posés visibles sur la grande carte (case marquée) ; tests.

**Règles :**
- Pose : `poser_un_piege` avec un objet piège possédé (collet, collet tranchant, piège à loup, piège à loup acéré, fosse à ours, filets, paniers), sur une case permise (non marine pour un collet, plage/lagon/source/corail/îlot pour un filet).
  - Coût 0 par défaut (`traps.place_energy: 0`, `guess`, contradiction 5 % notée).
  - Le piège entre dans `State.Traps []Trap{Item, Island, Cell, Uses, NextAt}`, avec les usages de §3 (collet 10…).
- Relève : sur la case du piège, une fois par heure (`NextAt` = heure pleine suivante, `guess` à confirmer), coût 0 mais 10 % d'énergie requis.
  - Rendement `randint(1,k) × (1 + bonus)`, avec les k de §3 (`guess`).
  - Le piège est retiré à 0 usage.
- Pêche à la canne : réussite min(0,9 ; 0,2 + (Pêche + bonus de l'outil)/100), quantité randint(1,5) × (1 + 0,02 × Secret du pêcheur) (`guess`). La canne ne s'use que sur une réussite.

- [ ] Tests : pose puis relève refusée avant l'heure, permise après, rendement dans les bornes, usages décrémentés puis piège retiré ; pose sur une case interdite refusée ; canne usée seulement sur réussite.
- [ ] Commit `feat(game): pièges, filets et pêche`.

### Task 10 : intégration web et rapport de fidélité

**Files :** gabarits (`jouer.tmpl` : maladie, résultat de combat, actions Chasser et dauphin, pièges ; inventaire : Utiliser, solidité restante ; aptitudes : prérequis multiples) ; `cmd/fidelity` (inclure animaux et maladies) ; `docs/fidelity.md` ; `TestRealDataLevel1` étendu (maladie forcée, combat forcé, voyage).

- [ ] Test HTTP de bout en bout sur les vraies données (RNG injecté) :
  - utiliser un sachet de thé ;
  - chasser un lapin en combat forcé : la feuille de combat s'affiche ;
  - attraper une maladie forcée : elle s'affiche puis expire ;
  - partir en dauphin vers une île connue.
- [ ] Régénérer `docs/fidelity.md`. Commit `feat(web): chasse, maladies, objets et voyage dans l'interface`.
