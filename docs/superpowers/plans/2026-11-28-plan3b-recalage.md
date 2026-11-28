# Plan 3b — Recalage sur les captures du rétro : plan d'implémentation

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal :** rendre les pages `/jeu/` du remake identiques à celles du vrai jeu (rétro capturé le 2026-11-28). Cela couvre :
- le balisage, les CSS et JS d'origine, les menus ;
- les actions en AJAX ;
- les valeurs observées en jeu.

**Architecture :** gabarits `html/template` réécrits à partir des pages capturées (`sources/retro/2026-11-28-*/pages/jeu/*.html`, ISO-8859-15). Les CSS, JS et sprites d'origine sont copiés tels quels dans `assets/media/7/`. Les actions passent par une route GET AJAX compatible avec l'`ajax.js` d'origine. La logique de jeu (`internal/game`) ne change que pour les valeurs observées.

**Tech Stack :** Go 1.27 (`km650`), `html/template`, SQLite, Ruffle. Tests via `go test ./...`.

**Spec :** `docs/superpowers/specs/2026-11-21-650km-remake-design.md`. **Écarts sourcés :** `docs/research/2026-11-28-capture-ecarts.md` (§0–§21 pour la page et la ligne de chaque point ; « Relevés en jeu » pour les valeurs).

## Global Constraints

- **Source de vérité visuelle :** les pages capturées. Chaque gabarit cite en commentaire sa page source. Ce qui n'est pas dans une capture est marqué `guess`.
- **Ne jamais copier :**
  - Patreon, les promos Nemo Point Island, Stripe, les prix en euros, le pied de page légal Dekronia, Discord ;
  - les données personnelles du compte ou d'autres joueurs (§19).
  
  Remplacer par rien ou par l'équivalent du remake.
- Les assets d'origine sont copiés **octet pour octet** depuis `sources/retro/…/assets/` vers `assets/` (même chemin `media/7/...`). `style.css` est déjà identique.
- Contraintes des plans 1, 2 et 3a inchangées :
  - clone, `Advance`, commit, avec un état inchangé en cas de refus ;
  - horloge et RNG injectés ;
  - CSRF ;
  - provenance des données ;
  - textes en français.
- **Valeurs par défaut = rétro observé**. Les valeurs V2 de 2009 restent en commentaire dans `config.example.yaml` :
  - `coma.duration: 1h` (V2 : 4h) ;
  - régénération d'énergie `+30 %/h` (V2 : 15 %/h). Le relevé est en cours par le joueur autonome ; ajuster si `/srv/650km/joueur/log.jsonl` le contredit ;
  - coût d'une action de ramassage 5 % ;
  - `Installer son campement` 5 % ;
  - déplacement 2 % (jungle ; les autres terrains sont `guess` à 2 %).
- **Premier niveau affiché « Niveau 0 »** : interne `Level` inchangé, affichage `Level-1`. Aucune migration.

## Review Focus

1. **Route GET d'action qui modifie l'état** : refuser toute requête cross-site. Les conditions :
   - `Sec-Fetch-Site` absent ou ≠ `same-origin` → 403 ;
   - cookie de session `SameSite=Strict` ;
   - un `GET` sans `id` numérique connu → message d'erreur dans le bloc résultat, état inchangé.
2. **Format `###RAWR###`** : le nombre et l'ordre des blocs doivent correspondre exactement à ce que lit `ajax.js`. Un bloc manquant casse la page silencieusement.
3. **Encodage** : les pages d'origine sont en ISO-8859-15, les nôtres en UTF-8. Les gabarits doivent être convertis, sans « Ã© » dans le rendu.
4. **Coma pendant une action AJAX** : si l'action fait tomber en coma, la réponse doit rediriger vers `coma.html`, comme le rétro.
5. **Joueur sans JS** : l'ancienne route POST `/jeu/action.html` reste fonctionnelle (repli) jusqu'à la fin du plan, puis elle est retirée dans la tâche 3.

---

### Task 1 : gabarit commun (head, menus, bannière, assets d'origine)

**Files :** `internal/web/templates/layout_jeu.tmpl` ; `assets/media/7/css/{carac,carte,deplacement,equipement,nourrir}/*.css` ; `assets/media/7/javascript/{mootools,ajax,divers}.js` ; les sprites de `sources/retro/2026-11-28-sprites/assets/media/7/images/**` ; `internal/web/static_test.go`.

- `<head>` comme dans `[J]jouer.html:1-60` : les 5 CSS de bloc et les 3 JS, et le style inline du `#menu-jeu` sans `adevotion`.
- `#menu-extras` : Jouer, Amis, Messagerie, Trocs, Boutique, Mini-jeux, Fond d'écran, plus Admin pour les admins. Les pages absentes renvoient vers une page « Bientôt » (`guess`).
- `#main-menu-div` avec Options et Profil.
- `ul#menu-jeu` avec les 7 liens séparés et `class="active"` sur la page courante (§0.5).
- Suppression du CSS fait main de `layout_jeu.tmpl:14-64` devenu inutile.

- [ ] Test `TestLayoutLoadsOriginalAssets` : `jouer.html` référence les 5 CSS et les 3 JS, et chaque URL référencée répond 200.
- [ ] Test `TestMenusMatchCapture` : liste et ordre des liens de `#menu-extras` et `#menu-jeu` égaux à ceux de la capture (Admin en plus).
- [ ] Test `TestNoForbiddenRetroContent` : aucune page `/jeu/` ne contient `patreon|stripe|€|nemopointisland|discord` (insensible à la casse).
- [ ] Capture d'écran de `jouer.html` côte à côte avec `[J]jouer.html.live.html`. Commit `feat(web): gabarit et assets d'origine du rétro`.

### Task 2 : page jouer (balisage)

**Files :** `internal/web/templates/jouer.tmpl` ; `internal/web/game.go` (données de vue) ; tests.

Remplacer les blocs par ceux de la capture (§1.1, §21 points 3–7 et 9) :
- `#deplacement` (`a#d36…d43`, `#deplacement-case`, `#deplacement-texte` « Terrain\n(B-2) », `#meteo`) ;
- `#stats-joueur` (barres `barre_etat_*` : 240 px pour l'énergie et 160 px pour les petites barres, proportionnelles) ;
- `#inventaire-joueur` (10 cases) ;
- `#actions-environnement` / `#actions-objet` (`a#<id>` + img 60×60 + `affiche()`) ;
- `#resultat > fieldset > #loading + #bloc-resultat-message` ;
- objectifs sans « Actualiser » ;
- `#manger` + `form#seNourrir` POST `/jeu/se_nourrir.html` (`coquillages`, `fruits`, `poissons`, `viandes`, toujours les 4) ;
- mini-carte de 81 `div.element` avec les classes `<Île>-<Case>`, `ici.gif`, `#image-campement`.

**Ids d'action :** chaque action de `data/actions.yaml` reçoit `retro_id` (entier) quand il est connu par la capture, par exemple Chasser = 18. Sinon, un id stable ≥ 1000 (`guess`). Les déplacements gardent 36–43 (d36 NO, d37 N, d38 NE, d40 O, d39 E, d41 SO, d42 S, d43 SE).

- [ ] Test `TestJouerMarkupMatchesCapture` : présence et ordre des ids `deplacement`, `stats-joueur`, `energie-barre`, `inventaire-joueur`, `actions-disponibles`, `resultat`, `seNourrir`.
- [ ] Test `TestEnergyBarWidths` : énergie 50 % → largeur centrale 120 ; santé 50 % → 80.
- [ ] Test `TestSeNourrirPost` : POST `/jeu/se_nourrir.html` `fruits=2` (les autres à 0) consomme 2 fruits ; un champ inconnu est refusé.
- [ ] Commit `feat(web): page jouer au balisage d'origine`.

### Task 3 : actions AJAX compatibles avec `ajax.js`

**Files :** `internal/web/ajax.go` (nouveau) ; `internal/web/server.go` ; tests.

- `GET /jeu/action.html?id=<n>&t=<ms>` : exécute l'action ou le déplacement d'id `n` et renvoie les blocs séparés par `###RAWR###`, dans l'ordre et le nombre lus par `ajax.js` (§1.6 : 17 blocs ; premier bloc `1` = OK, `11` = redirection vers `combat.html`).
  - Le format exact des blocs est dans les réponses brutes du joueur autonome : `/srv/650km/joueur/raw/*.jsonl`. Il faut s'en servir comme fixtures de test, copiées dans `internal/web/testdata/rawr/`.
- `GET /jeu/refresh_objectif.html` : renvoie le fragment du bloc objectifs.
- Sécurité : voir Review Focus 1. Le cookie de session passe à `SameSite=Strict`.
- Retirer la route POST `/jeu/action.html` et ses formulaires une fois les tests verts.

- [ ] Test `TestAjaxActionBlocks` : pour 3 fixtures capturées (ramassage, déplacement, rien trouvé), notre réponse a le même nombre de blocs et le même premier bloc. Le texte du résultat a la même forme (« Vous récupérez N unités de … », « Vous récupérez 1 tissu », « Vous n'avez rien trouvé »).
- [ ] Test `TestAjaxCrossSiteRefused` : `Sec-Fetch-Site: cross-site` → 403, état inchangé.
- [ ] Test `TestAjaxComaRedirect` : une action qui met l'énergie à 0 renvoie la redirection vers `coma.html`.
- [ ] Commit `feat(web): actions AJAX au format d'origine`.

### Task 4 : valeurs observées en jeu

**Files :** `config.example.yaml` ; `internal/config` ; `data/actions.yaml` ; `data/levels.yaml` (affichage) ; `internal/game` ; tests.

- Coma 1 h ; énergie +30 %/h (voir Global Constraints) ; coûts 5 / 5 / 2.
- Actions du site de crash, avec `source: retro` :
  - « Rechercher de la tôle » : 2–10 ;
  - « Rechercher du tissu » : 1–6 ;
  - « Chercher des survivants » : rien pour l'instant, message « Vous n'avez trouvé aucun survivant », `guess` pour les gains ;
  - « Rechercher un objet civilisé » : « Vous n'avez rien trouvé » ou un objet `guess`.
- « Cueillir des fruits » 1–10 (`retro`). Message au singulier pour 1 (« Vous récupérez 1 tissu »).
- Graine de guarana : effet seulement si énergie ≤ 50 %, sinon refus en français.
- `Installer son campement` donne l'objet « campement » (le message « Vous récupérez 1 campement » fait foi).

- [ ] Tests `TestComaLastsOneHour`, `TestEnergyRegen30PerHour`, `TestCrashSiteActions` (noms et plages), `TestGuaranaOnlyAtOrBelow50`, `TestMoveCosts2`.
- [ ] Commit `feat(game): valeurs observées sur le rétro`.

### Task 5 : pages coma, objectifs, campement vide

**Files :** gabarits `coma.tmpl`, `objectifs.tmpl` ; `campement.tmpl` ; routes `GET /jeu/coma.html`, `GET /jeu/sortir_coma.html`, `GET /jeu/objectifs.html` ; tests.

- Pendant le coma, toute page `/jeu/` sauf la boutique redirige vers `coma.html`. Textes de `[C]coma.html:268-309`.
- `sortir_coma.html` réveille si le délai est écoulé, sinon il affiche le temps restant.
- `objectifs.html` reprend `[D]objectifs.html:268-372`, avec le passage de niveau.
- Campement absent : uniquement `pasdecampement.jpg`.

- [ ] Tests `TestComaRedirectsEverywhere`, `TestSortirComaTooEarly`, `TestObjectifsPage`, `TestCampementEmpty`.
- [ ] Commit `feat(web): coma, objectifs, campement vide`.

### Task 6 : pages d'inventaire séparées

**Files :** gabarits `inventaire.tmpl` (ressources, 4 catégories), `artefacts.tmpl`, `bidouilles.tmpl`, `livres.tmpl`, `outils.tmpl`, `objets_quete.tmpl`, `equipement.tmpl` ; `data/items.yaml` (champ `subcategory`, extracteur) ; tests.

- Structure : `#menu-fabrication` + `?id=` par sous-catégorie, avec les ids de la capture (§3, §8).
- Chaque ligne : « N en stock », lien « utiliser » (`/jeu/utiliser.html?id=`, même protection que la tâche 3), description.
- Équiper remplace directement l'objet porté.

- [ ] Tests `TestInventoryCategoryPages` (chaque `?id=` de la capture répond 200 avec la bonne sous-catégorie), `TestUtiliserLink`, `TestEquipReplaces`.
- [ ] Commit `feat(web): pages d'inventaire du rétro`.

### Task 7 : aptitudes et fabrication

**Files :** `aptitudes.tmpl`, `fabrication.tmpl` ; `internal/game/craft.go` ; `data/recipes.yaml` (carte au trésor et 4 morceaux) ; tests.

- **Aptitudes :** seulement celles qui sont débloquées, avec description, « Niveau N », et le nom « Bivouaque » (§6).
- **Fabrication :** sous-menu par catégorie, balisage `.fabrication-element-gauche` etc., POST `/jeu/fabriquer_objet.html` (`quantite`, `fabricable`), avec confirmation et fabrication automatique des intermédiaires manquants (§4).

- [ ] Tests `TestAptitudesOnlyUnlocked`, `TestCraftBuildsIntermediates` (intermédiaires débités une seule fois, refus atomique s'il manque une ressource de base), `TestTreasureMapRecipe`.
- [ ] Commit `feat(web): aptitudes et fabrication du rétro`.

Hors plan : les pages sociales (amis, messagerie, trocs), profil, options, goodies et extras relèvent du plan 3 social, et les captures complémentaires du joueur autonome (§21 point 28).
