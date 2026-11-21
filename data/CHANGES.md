# Données extraites du wiki : relecture et corrections

Les fichiers `*.yaml` de ce dossier sont générés par
`go run ./cmd/extract-wiki -wiki sources/wiki/pages/Main -out data`.
Le journal détaillé de chaque extraction (données ignorées, conflits, valeurs devinées)
est régénéré dans `extract-log.md`. Les corrections sont codées dans l'extracteur
(`internal/extract`) pour que la régénération les reproduise ; rien n'est retouché à la main
dans les YAML.

Les images du wiki n'ont pas été archivées (`sources/wiki/images` est vide, le CDN Fandom
répond 403). La comparaison des grilles avec `Carte_<île>.jpg` prévue au plan est donc
impossible ; les grilles sont contrôlées contre le tableau « Terrains » (nombre de cases)
et le tableau « Terrains rares » (coordonnées) de chaque page d'île.

## Îles

Source : champs `cn<Île>` des fiches de `Terrains.wiki`.

**Le wiki ne donne aucune coordonnée pour la Plage et la Plaine, ni pour la Lisière de
Karaho et de Melanah.** Ce sont pourtant les terrains les plus fréquents. Les tableaux de
chaque page d'île totalisent 81 cases sans case « mer » à part lagon et barrière : les cases
sans coordonnées sont donc des terres. Elles sont remplies avec les terrains dont le
compte de la page d'île dépasse les coordonnées trouvées (règle H du contrôleur) :

- si un seul terrain manque, et exactement autant que de cases vides, le remplissage est
  certain (`source: wiki`) ;
- sinon, heuristique, et l'île passe en `source: guess` :
  1. les cases vides sont classées « côtières » (bord de la grille, ou voisine — 8 directions —
     d'un terrain marin) ou « intérieures », chacune dans l'ordre de lecture (A1, A2… I9) ;
  2. la plage prend d'abord les cases côtières, puis les terrains marins manquants les
     côtières restantes, puis les autres terrains (plus gros manque d'abord) les intérieures
     en premier ;
  3. un manque qui dépasse les cases vides est tronqué ; des cases vides en trop deviennent plage.

Le terrain `ocean` n'existe plus.

| Île | cases vides | manques (page d'île − coordonnées) | résultat | source |
|---|---|---|---|---|
| Shaolan | 23 | plage 18, plaine 4, jungle 1, lagon 1 | plage 18, lagon 1, plaine 4, jungle 0/1 | guess |
| Mokona | 30 | plage 29, montagne 2 | plage 29, montagne 1/2 | guess |
| Inaho | 22 | plage 22 | plage 22 | wiki |
| Karaho | 41 | plage 25, lisière 9, plaine 5 | plage 25 + 2 en trop, lisière 9, plaine 5 | guess |
| Melanah | 28 | plage 16, lisière 9, plaine 3 | plage 16, lisière 9, plaine 3 | guess |
| Namoha | 13 | plage 11, plaine 2 | plage 11, plaine 2 | guess |

Après remplissage, seuls restent en écart avec les pages d'île : Shaolan jungle 12/13 et
montagne 5/4 (voir plus bas), Mokona montagne 3/4, Karaho plage 27/25. Shaolan C1, que
Shaolan.wiki dit terrestre, est une plage. Les cartes (images) ou une capture du jeu
permettraient de remplacer les placements devinés.

Corrections et incohérences relevées :

- **Karaho, Ruine** : `Terrains.wiki` la place en G4, où elle écrase une Colline ;
  `Karaho.wiki` la place en C4. Avec C4, les 3 collines (G4, G5, H4) correspondent au tableau
  de Karaho.wiki : la page d'île est retenue (règle générale : quand le tableau « Terrains
  rares » d'une page d'île contredit `Terrains.wiki`, la page d'île l'emporte).
- **Shaolan** : `Terrains.wiki` liste 5 montagnes (A7, A8, A9, B8, B9) alors que la fiche
  et `Shaolan.wiki` en annoncent 4 ; 12 jungles et 9 lagons au lieu de 13 et 10. Le tableau
  de Shaolan.wiki totalise exactement 81 cases avec les terrains rares, donc une des 5
  montagnes est fausse et il manque une jungle et un lagon. Sans la carte, impossible de
  savoir lesquels : les 5 montagnes sont gardées ; le lagon manquant est placé par l'heuristique,
  la jungle manquante ne trouve plus de case vide (23 cases pour 24 manques).
- **Mokona H7** : revendiquée par la Montagne et la Statue de l'ancien (les deux pages
  d'île et de terrains placent la statue en H7) ; la statue l'emporte (règle « rare »).
  Mokona.wiki annonce 4 montagnes, `Terrains.wiki` n'en liste que 3 (2 après la statue).
- **Lieux posés sur un terrain** : la Capitale et Les six frères « ne remplacent pas le
  terrain d'origine » (Terrains.wiki). Ils vont seulement dans `special`, la grille garde le
  terrain dessous. À Namoha, Vince est sur la Source (E6) : `special` garde `les_six_freres`,
  la grille garde `source`. À Melanah, Mike (G7) est posé sur une case remplie par l'heuristique.
- Terrains rares de `Terrains.wiki` absents du tableau de la page d'île, gardés : Grotte
  (Karaho I7, Melanah H3), Îlot (Melanah H5, Shaolan E2 — Shaolan.wiki le compte dans les
  terrains classiques), Source (Namoha E6).
- **Nowel** n'est pas générée : ses terrains enneigés (banquise, plaine/colline/montagne
  enneigées) n'ont pas de fiche dans `Terrains.wiki`, donc aucune coordonnée.
- `special` contient tous les terrains des sections « Terrains rares » et « Terrains
  spéciaux ».

## Terrains

- `marine: true` seulement pour la section « Terrains marins » (Barrière de corail, Lagon).
  Le wiki précise qu'aucun terrain rare n'est marin.
- Les actions d'un terrain sont limitées aux actions extraites (voir `extract-log.md`,
  « Actions de terrain retirées ») : chasse, appâts, pièges, filets, panier de crabes, pêche,
  cueillette de plantes, recherche de minéraux, plongées, torches, ruines, survivants,
  et les icônes de la Crique sauvage.
- `banner` est le nom du fichier du wiki (espaces remplacés par `_`, comme dans
  `sources/wiki/images.json`). Toutes les images (`image`, `banner`) suivent cette forme.

## Actions

- Coûts en énergie (Actions.wiki, Campement.wiki) : 5 par action, 2 pour se déplacer,
  0 pour installer son campement et faire la sieste.
- `Se laver`, `Se baigner en eau vive`, `Boire de l'eau salée/fraîche/de source/d'un cactus` :
  le wiki ne donne pas le gain ; 5 à 20 (`source: guess`). Le « Risque de maladie » est ignoré
  (maladies au plan 2).
- `Prendre une douche` et `Boire de l'eau` : +5 % à +35 %, campement uniquement (wiki). Le wiki
  accepte 7 douches ou 7 récupérateurs différents ; seul le premier (`douche`,
  `recuperateur_d_eau`) est gardé dans `requires`.
- `Récolter son champ` : quantité « Change » notée `normal`, `camp_only` déduit du jardin
  requis, `requires: jardin` (jardin botanique et potager acceptés aussi sur le wiki) —
  `source: guess`.
- `Ramasser des galets` : quantité « Petite », notée `normal` (`source: guess`) ; le modèle ne
  connaît que `normal` et `high`.
- `Couper du bois/des feuilles` et `Excaver des pierres/silex` demandent aussi une aptitude
  (Bûcheronnage, Excavation) : non modélisé.
- Ignorées : pièges, pêche (Pêcher, poissons d'élevage), artefacts, plantes et minéraux
  (le modèle n'a qu'une ressource par action), ramassage avec castor, Manger de la neige.

## Ressources

`Ressources de base` (11) plus `Ressources minérales`, `végétales` et `chimiques`
(44, non consommables) : les recettes en ont besoin. Aucune action ne les produit encore.

## Objets et recettes

- Pages lues : Livres, Équipement du campement, Armes, Boucliers, Vêtements, Bidouilles *,
  Matières premières, Pièges, plus Coût de fabrication.
- Catégories : la liste de `content` est fixe, donc
  - Matières premières → `bidouille` ;
  - Pièges → `tool` ;
  - `tool` aussi pour la barque et les objets requis par une action (hache de bûcheron,
    pioche de mineur, douche, récupérateur d'eau, jardin restent `camp`) ;
  - les pièces de costume de Vêtements dont l'emplacement est « Arme » ou « Bouclier »
    deviennent `weapon` / `shield`.
- Emplacements : `arme` (armes, sauf munitions), `bouclier`, et pour les vêtements
  l'emplacement du wiki (`tete`, `corps`, `jambes`, `main_droite`, `main_gauche`, `pieds` ;
  « Pied » normalisé en `pieds`). `canne_a_peche` et `collet_tranchant` reçoivent l'emplacement
  `outil` (`source: guess`) parce que les niveaux 6 et 7 demandent de s'en équiper.
- `hamac` : catégorie `camp`, sans recette (« Vient avec le Campement une fois construit »).
- `barque` : catégorie `tool`, Livre de pêche 4, 350 bois, 200 tissu, 5 toiles imperméables.
- Livres : nom = section au singulier + numéro (« Livres d'armes », ligne 1 → `livre_d_armes_1`).
  `book_level` = « Au niveau N ». Les livres de quête, des ruines ou tombés d'un monstre
  (`livre_d_armes_5`, `livre_de_poterie`, `livre_des_anciens`, `journal_des_anciens`,
  `manuel_de_survie_5`) ont `book_level: 0` : la recherche aléatoire de livres (Task 7) doit
  les exclure.
- Correction : Livres.wiki numérote « 1 » le deuxième Livre du forgeron (image
  `Livre_forgeron_2.gif`) ; renuméroté 2.
- Recettes : ingrédients et lot de `Coût de fabrication` quand il les donne, sinon la fiche
  objet. Le livre est voté entre Coût de fabrication, la fiche objet et Livres.wiki
  (« Permet de fabriquer ») ; en cas d'égalité, cet ordre de priorité.
  - Coût de fabrication est mis en minorité pour `piece_de_cuir` (Manuel de survie 3, pas 2)
    et `tube_en_acier` (Livre de métallurgie 2, pas 4).
  - Ses lignes « Moule en sable à vert pour petit / gros fer de masse » sont inversées (liens
    croisés, et ses propres totaux le contredisent) : ignorées, la fiche objet est gardée.
  - Divergences gardées telles quelles (Coût de fabrication l'emporte) : `masse` 55 bois
    (fiche : 5), `amidon` lot de 2 (fiche : lot de 5).
  - `fer_de_hache` : fiche Livre de métallurgie 4, Livres.wiki 5 ; la fiche est gardée.
- Recettes ignorées faute d'ingrédient modélisé (artefacts : poste à soudure, fil et aiguille,
  loupe, scalpel, fusée de détresse, boîte d'asticots, lingette parfumée, boîte à pharmacie) :
  voir `extract-log.md`.
- Conditions non modélisées (aptitude requise, équipement requis, niveaux d'équipement du
  campement à enchaîner) : listées dans `extract-log.md`.
- `glaive_de_legionaire` (Armes, faute de frappe du wiki) et `glaive_de_legionnaire`
  (costume de Vêtements) sont deux objets ; à fusionner si une capture du jeu le confirme.

## Niveaux

`Niveaux.wiki` ne donne que les niveaux 1 à 8 (le plan en attendait 10). « Posséder 3 amis »
(niveau 8) est ignoré. « Livret du pêcheur 1 » (niveau 7) est le Livre de pêche 1.
« N unités de ficelle / d'hameçon » visent des objets : objectifs `own_item` avec quantité.

## Aptitudes

Maximum 30 (« Une aptitude s'améliore jusqu'à 30 fois »). Le modèle n'accepte qu'un prérequis :
le premier listé est gardé, les autres sont dans `extract-log.md`. Les aptitudes des Anciens
(niveau 100 + Journal des Anciens) sont ignorées.

## Non modélisé (plan 2 et suivants)

Animaux et chasse, appâts, pièges, pêche, maladies, artefacts, quêtes et objets de quête,
ruines, amis, météo, l'île de Nowel.
