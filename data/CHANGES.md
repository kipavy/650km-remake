# Données extraites du wiki : relecture et corrections

Les fichiers `*.yaml` de ce dossier sont générés par
`go run ./cmd/extract-wiki -wiki sources/wiki/pages/Main -out data`.
Le journal détaillé de chaque extraction (données ignorées, conflits, valeurs devinées)
est régénéré dans `extract-log.md`. Les corrections sont codées dans l'extracteur
(`internal/extract`) pour que la régénération les reproduise ; rien n'est retouché à la main
dans les YAML.

Les grilles des îles viennent des cartes du wiki (`sources/wiki/images/<Île>_environnement.jpg`,
une icône de terrain par case), retranscrites case par case dans
`internal/extract/grids/<île>.txt` (règle H2 du contrôleur : la carte fait foi).

## Îles

Source de la grille : la transcription de la carte (`internal/extract/grids/<île>.txt`,
9 lignes de 9 ids, `source: wiki`). Chaque icône a été comparée aux icônes de terrain de
`sources/wiki/images` (Plage, Jungle — plusieurs palmiers —, Lisière — un palmier et un
buisson —, Plaine — une touffe —, Clairière — touffes et buisson —, Colline, Montagne, Grotte —
montagne percée —, etc.) en agrandissant les cartes. Les cercles bleus unis sont des Lagons :
c'est l'icône du Lagon, et chacun correspond exactement à une coordonnée Lagon de
`Terrains.wiki` ; le terrain `mer` n'a donc pas été nécessaire. Les coordonnées de
`Terrains.wiki` ne servent plus qu'aux lieux posés sur un terrain (Capitale, Les six frères)
et au contrôle croisé.

Terres / mers comptées sur la grille contre la légende de chaque carte (mers = terrains
`marine`) :

| Île | grille | légende | |
|---|---|---|---|
| Shaolan | 68 / 13 | 67 / 14 | écart ; Shaolan.wiki note que A2 et C1 « paraissent maritimes mais sont terrestres » |
| Mokona | 71 / 10 | 71 / 10 | = |
| Inaho | 64 / 17 | 64 / 17 | = |
| Karaho | 75 / 6 | 75 / 6 | = |
| Melanah | 73 / 8 | 73 / 8 | = (l'îlot compte comme mer) |
| Namoha | 62 / 19 | 62 / 19 | = (le rocher pourpre compte comme mer) |

Désaccords carte / wiki (la carte l'emporte) :

- **Shaolan** : la carte compte plage 19, jungle 12, lagon 9, montagne 5 ; Shaolan.wiki dit
  18, 13, 10, 4 (même total). Toutes les coordonnées de `Terrains.wiki` sont confirmées par
  la carte.
- **Mokona** : Volcan en B6 et B8 sur la carte, B6 et B9 dans `Terrains.wiki` (B9 est une
  plage). 3 montagnes (G6, G7, H6) contre 4 sur Mokona.wiki ; H7 est la Statue de l'ancien
  (les deux sources wiki la mettent aussi en H7).
- **Inaho** : Pirogue de Haka en A3 sur la carte, A4 dans `Terrains.wiki` et Inaho.wiki
  (A4 est une plage). Le reste correspond exactement au tableau d'Inaho.wiki.
- **Karaho** : Ruine en C4 (comme Karaho.wiki ; `Terrains.wiki` dit G4, qui est une colline).
  Lisière 10 et plaine 6 contre 9 et 5 sur Karaho.wiki. La Grotte (I7) et le Désert aride
  (C8) sont bien sur la carte.
- **Melanah** : la carte correspond exactement au tableau de Melanah.wiki.
- **Namoha** : la carte montre un Marais en E3, où `Terrains.wiki` place le Temple des devs
  (lieu sans doute ajouté après la carte) ; marais 19 contre 18 sur Namoha.wiki. Le temple
  est gardé dans `special` (E3) au-dessus du marais.
- **Lieux posés sur un terrain** : la Capitale et Les six frères « ne remplacent pas le
  terrain d'origine » (Terrains.wiki) ; ils ne sont pas dessinés sur les cartes et vont
  seulement dans `special`, aux coordonnées de `Terrains.wiki`. À Namoha, Vince est sur la
  Source (E6) : `special` garde `les_six_freres`.
- `special` contient aussi chaque case de la grille occupée par un terrain des sections
  « Terrains rares » et « Terrains spéciaux ».
- `map_image` / `map_grid` : la carte affichée en mini-carte. Shaolan a une illustration
  (`Carte_shaolan.jpg`) ; les autres îles utilisent `<Île>_environnement.jpg`
  (`Carte_nahoma.jpg` est une tuile 70x70, pas une carte). Les deux formats font 500x525 avec
  la même grille 9x9 : lignes mesurées à x, y = 20 + 53,33·k.
- **Nowel** n'est pas générée : `Carte_nowel.jpg` est un dessin (un sapin enneigé sur un
  quadrillage), pas une icône par case ; les limites banquise / plaine / colline / montagne
  enneigées ne se lisent pas case par case, et ces terrains n'ont pas de fiche dans
  `Terrains.wiki`.

## Terrains

- `marine: true` pour la section « Terrains marins » (Barrière de corail, Lagon), et aussi
  pour l'**Îlot** et le **Rocher pourpre** bien que `Terrains.wiki` dise qu'aucun terrain rare
  n'est marin : les légendes des cartes les comptent parmi les cases maritimes (Melanah :
  7 lagons + l'îlot = 8 ; Namoha : 18 lagons + le rocher = 19), et le Rocher pourpre est le
  « jumeau » du Lagon. Il faut donc une barque pour y aller.
- Les actions d'un terrain sont limitées aux actions extraites (voir `extract-log.md`,
  « Actions de terrain retirées ») : chasse, appâts, pièges, filets, panier de crabes, pêche,
  cueillette de plantes, recherche de minéraux, plongées, torches, ruines, survivants,
  et les icônes de la Crique sauvage.
- `banner` est le nom du fichier du wiki (espaces remplacés par `_`, comme dans
  `sources/wiki/images.json`). Toutes les images (`image`, `banner`) suivent cette forme.
- `image` est l'icône du terrain dessinée par `Modèle:Ficheterrain` (`[[Fichier:{{{nom}}}.png]]`) ;
  seul l'Arbre creux a un fichier archivé d'une autre casse (`Arbre_Creux.png`).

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

Icônes non archivées (fichiers numérotés du wiki, ex. `71125274.gif`) remplacées dans l'extracteur
(`resourceImageFix`) par l'icône archivée au nom de la ressource : Bois, Fruits et légumes,
Scabieuse succise, Silex, Tissu. 78 icônes d'objets restent non archivées (journal du test
`TestResourceImagesExist`).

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
- `hamac` : catégorie `camp`, sans recette (« Vient avec le Campement une fois construit ») :
  l'action `camp_install` en donne un à l'installation du campement (source wiki, `game.NapItem`).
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
