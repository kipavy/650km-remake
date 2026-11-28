# Relecture visuelle des pages

Deux outils complémentaires comparent le remake aux captures du rétro (`sources/retro/2026-11-28-*`) :

- **`cmd/pagediff`** compare la **structure** (balises, `id`, classes) et produit `docs/pagediff.md`. Il est automatique et tourne dans les tests (`TestPagediffJouerMatches`, `TestPagediffNoPersonalData`).
- **`scripts/relecture.mjs`** prend des **captures d'écran** du remake et du rétro, côte à côte, avec un calque de différence. C'est une aide à la relecture humaine : aucune comparaison de pixels n'est automatisée.

Les pages comparées, leur capture et l'état de joueur nécessaire sont dans `cmd/pagediff/pages.yaml`. Les sous-arbres que le remake ne copie jamais (§19 de `docs/research/2026-11-28-capture-ecarts.md` : Patreon, Nemo Point Island, pied Dekronia, avertissement wiki) sont exclus, et leur absence n'est jamais un écart.

## Prérequis

- Une instance locale, lancée avec `config.example.yaml` copié en `config.yaml` (port 8650), sur une base **neuve** qui contient le joueur de la fixture :

  ```bash
  go run ./cmd/pagediff -seed /tmp/relecture.db                 # joueur Relecture / relecture, état « capture »
  go run ./cmd/pagediff -seed /tmp/relecture-coma.db -state coma  # pour la page coma
  # config.yaml : db: "/tmp/relecture.db"
  go run ./cmd/server -config config.yaml
  ```

  L'état « capture » est celui du compte au moment des captures : niveau 0, Shaolan B-3 (site de crash), sans campement, sorti du coma (énergie 100, autres jauges 50), 50 sachets de thé et 3 tubes d'aspirine.
- `playwright-core` installé dans `deploy/joueur` (`npm ci` dans ce dossier) et **un navigateur à soi** : `--executable /usr/bin/chromium`, ou `--cdp` vers un Chromium lancé pour l'occasion. **Ne jamais** utiliser le Chromium du joueur autonome (`km650-chromium`) : il porte la session du compte réel.

## Commande

```bash
go run ./cmd/pagediff > docs/pagediff.md      # structure, à régénérer après tout changement de templates/
node scripts/relecture.mjs --base http://127.0.0.1:8650 --executable /usr/bin/chromium
# -> docs/screenshots/relecture-<date>/index.html
```

Le script sert les captures par un petit serveur local (les chemins `/media/…` et les URL absolues du rétro sont servis depuis `assets/`) et **bloque toute autre origine** : la relecture ne contacte jamais le vrai jeu.

## Grille de relecture, par page

Pour chaque paire de `index.html`, vérifier dans l'ordre :

1. **Menus** : `#menu-extras` (liens, ordre), `#main-menu-div` (zones de l'image), `ul#menu-jeu` (icônes, page active).
2. **Bannière** : image d'environnement du terrain, position et taille (700 × 140).
3. **Jauges** : icônes, barres (couleur, longueur), libellés (« Amoché », « Fringale »…), bouton « ? ».
4. **Mini-carte** : 81 cases, case courante (`ici.gif`), campement, cases non découvertes.
5. **Polices** : familles, tailles, gras et italiques des légendes et des textes.
6. **Sprites** : flèches de déplacement, icônes d'actions (60 × 60), objets d'inventaire.
7. **Textes** : libellés, accents, singulier et pluriel (« 1 tissu », « 5 unités de tissu »).
8. **Infobulles** : survol des actions et des objets (`affiche()`), contenu et position.
9. **Comportement AJAX** : un clic d'action met à jour `#resultat`, les jauges et les objectifs sans recharger la page.

## Noter un écart

Chaque écart vu devient **une ligne** de la liste de recalage, `docs/research/2026-11-28-capture-ecarts.md` §21, avec :

- la page (`jouer`, `coma`…) ;
- la ligne de la capture (`[J]jouer.html:626`) ;
- ce qui diffère, en une phrase.

Un écart volontaire (décision sourcée, hors §19) s'ajoute à `admis:` dans `cmd/pagediff/pages.yaml`, avec sa référence.

## Cadence

- Une relecture complète **avant chaque fusion d'un plan qui touche `internal/web/templates/`**.
- `docs/pagediff.md` est régénéré dans le même commit (le test `TestPagediffNoPersonalData` signale un rapport périmé).
- Une capture d'écran de la page principale touchée est jointe au commit, comme dans le plan 3b (`docs/screenshots/`).
- Les captures d'écran ne doivent montrer que le joueur de la fixture : jamais le compte réel ni d'autres joueurs.
