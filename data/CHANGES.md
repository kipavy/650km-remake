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
  (lieu sans doute ajouté après la carte). Depuis la version 1.13, le temple l'emporte : la grille
  a alors 18 marais, comme Namoha.wiki.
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
  « Actions de terrain retirées ») :
  cueillette de plantes, recherche de minéraux, plongées, torches, ruines, survivants,
  et les icônes de la Crique sauvage.
- `banner` est le nom du fichier du wiki (espaces remplacés par `_`, comme dans
  `sources/wiki/images.json`). Toutes les images (`image`, `banner`) suivent cette forme.
- `image` est l'icône du terrain dessinée par `Modèle:Ficheterrain` (`[[Fichier:{{{nom}}}.png]]`) ;
  seul l'Arbre creux a un fichier archivé d'une autre casse (`Arbre_Creux.png`).

## Actions

- Coûts en énergie (Actions.wiki, Campement.wiki) : 5 par action, 2 pour se déplacer,
  0 pour installer son campement, faire la sieste et les trois actions du campement
  (boire de l'eau, prendre une douche, récolter son champ : « bonus qui ne vous demanderont
  pas d'énergie », forum:46409).
- `Se laver`, `Se baigner en eau vive`, `Boire de l'eau d'un cactus` : le wiki ne donne pas
  le gain ; 5 à 20 (`source: guess`).
- Boissons de terrain différenciées (`source: guess`, recherche « Écarts ») : eau salée 2 à 8
  (l'eau de mer est moins efficace, forum:46409), eau fraîche 5 à 15, eau de source 10 à 30
  (« désaltère beaucoup plus que partout ailleurs », forum:10888).
- Risque de maladie (`disease`, probabilité de base, `source: guess`, recherche §4) : 0,05 pour
  les actions notées « Risque de maladie » par Actions.wiki (se laver, se baigner en eau vive,
  boire de l'eau fraîche / de source) et pour `recolter_des_champignons` (Maladies.wiki en fait
  une des principales causes, Actions.wiki ne le note pas). `boire_de_l_eau_salee` reste à 0
  malgré la note du wiki : le Grimoire n'en parle pas et la recherche (§4) recommande 0.
- `Prendre une douche` et `Boire de l'eau` : +5 % à +35 %, campement uniquement (wiki). Le wiki
  accepte 7 douches ou 7 récupérateurs différents ; seul le premier (`douche`,
  `recuperateur_d_eau`) est gardé dans `requires` ; les autres sont reconnus par leur
  `grants` (voir « Objets et recettes »).
- `Prendre une douche`, `Boire de l'eau` et `Récolter son champ` : `once_per_day: true`
  (forum:41602, une fois par date de Paris) ; douche et eau du campement :
  `gain_per_level: 5`. Le jeu donne un gain fixe de 5 × niveau de l'équipement possédé
  (Équipement du campement.wiki : douche +5 %, douche fermée +10 %, … douche en brique +35 %) ;
  `min`/`max` (5 à 35) ne servent plus qu'à décrire la plage.
- `Récolter son champ` : la quantité normale est multipliée par le niveau du jardin
  (jardin ×1, jardin botanique « +100 % de Fruits » ×2, potager « +200 % » ×3, wiki).
- `Récolter son champ` : quantité « Change » notée `normal`, `camp_only` déduit du jardin
  requis, `requires: jardin` (jardin botanique et potager acceptés aussi sur le wiki) —
  `source: guess`.
- `Ramasser des galets` : quantité « Petite » notée `small` (`source: wiki`).
- `Couper du bois/des feuilles` et `Excaver des pierres/silex` (quantité haute) : le jeu
  multiplie le tirage par 1 + 0,0667 × Bûcheronnage ou Excavation (config, `guess`).
- `Chasser` et `Chasser un animal marin` (Chasse.wiki, icônes de Terrains.wiki) : `kind: hunt`
  et `hunt_marine`, 5 d'énergie comme toute action (Actions.wiki). Actions.wiki n'a pas de
  tableau pour elles : l'extracteur les ajoute. L'arme d'hast ou de jet exigée pour la chasse
  marine (Chasse.wiki, forum:46409) est vérifiée par le jeu (`weapon_type` hast ou distance),
  pas par `requires`.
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
  ~~l'action `camp_install` en donne un à l'installation du campement~~ : **changé (plan 3b, tâche 5)** : comme le rétro
  (`crawl-jeu_campement.html`, id 405), il se construit gratuitement depuis `campement.html` (`game.Build`,
  `build_id` des éléments, table `campBuildIDs` de l'extracteur : 73, 75 et 405 `retro`, les autres `guess` à partir de 6000 ; une construction s'affiche si le livre est possédé et qu'aucun élément équivalent de niveau égal ou supérieur n'est possédé, `guess`) ; ni l'installation ni `Repair` ne le donnent plus, un joueur qui l'a déjà le garde.
  Les éléments de catégorie `camp` ne sont plus fabricables par `fabrication.html` (le rétro n'a pas cette catégorie).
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
- Recettes ignorées faute d'ingrédient modélisé (artefacts : fil et aiguille, loupe, fusée de
  détresse, boîte d'asticots, boîte à pharmacie) : voir `extract-log.md`. Depuis que les
  artefacts utilisables sont des objets, les recettes qui demandent un poste à soudure (abris,
  murs, parapets, barrières et douche en tôle renforcée/blindée, alambics, chaîne), un scalpel
  (outils de poterie en os) ou une lingette parfumée (insectes gluants) sont extraites.
- Statistiques (Armes, Boucliers, Vêtements, `source: wiki`) : `attack`, `defense`, `hunt` lus
  dans « Attaque : +7 / Défense : -2 / Chasse : +1 ». `two_handed` pour les sections « Armes à
  deux mains » et « Armes à munition » (le wiki : arme et munitions occupent arme + bouclier).
  `ammo` = liste des munitions de la colonne « Munitions », dans l'ordre du wiki (ordre de
  préférence) : la fronde et la fronde de chasse utilisent le **silex** d'après Armes.wiki (le
  forum:10888 dit « pierres » pour la fronde) ; les arcs, flèches, flèches doum-doum et flèches
  des anciens. `weapon_type` d'après « Type : arme … » : `hast`, `distance` (« arme à
  distance » et « arme de jet », boomerangs) ou `corps_a_corps` ; vide pour les gants armés et
  les pièces de costume (pas de type sur le wiki).
- Outils de pêche (Bidouilles de pêche) : `fish` lu dans « +5 Pêche », et « Durée : 15 Actions
  Pêche » devient la solidité (`durability`).
- Objets utilisables (`use`) :
  - nouvelle catégorie `artefact` ; pages Artefacts de caractéristiques, de santé et de
    ressource. Seuls les artefacts dont l'effet est modélisé sont gardés (jauges, maladies,
    sortie du coma, bonus de ramassage temporaire) ; les autres (dons immédiats de ressources,
    bonus par action, boîtes, loupe, castor…) sont listés dans `extract-log.md` ;
  - jauges « Énergie : +30% » (sachet de thé, graines de guarana +50, barre de céréales Faim
    +30 — valeur du wiki, pas un guess —, café chaud +100 sur santé, faim, soif, hygiène…) ;
  - maladies : « Soigne la [[Maladies#…]] » donne `cures` sans `reduce_disease_hours`
    (guérison complète : tube d'aspirine = fièvre + infection, vaccin, sirop, sachet de riz) ;
    « moins 10 heures de Fièvre » (Bidouilles de santé) et « Poison léger : -2 heures » donnent
    `cures` + `reduce_disease_hours` ;
  - « Pour sortir du coma » : `leave_coma` (pet de lapin) ;
  - bonus de ramassage « +10% Ramassage : Bois », « Ramassage Feuille : +30% » ou « x2
    Ramassage : … » (+100 %) avec « Durée : 5 jours » → `gather` + `duration_hours` (machette
    à bois +10 % de bois pendant 120 h). Les bidouilles d'outillage qui ont cet effet
    (machettes, marteau, masse, râteau, détecteurs…) l'ont aussi.
  - Les équipements du campement (douche, récupérateur) ne sont pas « utilisables » : leur
    « Hygiène : +5% » est le gain de l'action du campement.
- Équipement du campement : `level` et `grants`.
  - `level` (1 à 7) vient de la section « ===Niveau N=== » pour l'équipement de base, et de la
    ligne « ''Niveau N'' » de la description pour les installations (jardin 1, jardin
    botanique 2, potager 3, bassins, protège-feu…). Chaque niveau est un objet distinct sur le
    wiki (douche, douche fermée, douche en pierre…), d'où ce champ plutôt qu'un suffixe d'id.
  - `grants` est l'action de la colonne « Nouvelle Action » (icône ou nom en italique,
    rapproché des actions extraites : « Boir de l'eau.gif » → `boire_de_l_eau`). Les 7 douches
    donnent `prendre_une_douche`, les 7 récupérateurs `boire_de_l_eau`, jardin / jardin
    botanique / potager `recolter_son_champ`, le hamac `faire_une_sieste`. Les actions non
    extraites (poissons d'élevage, prière, petit dino, guarana) sont retirées et journalisées.
  - Le jeu accepte n'importe quel objet possédé qui `grants` l'action à la place de `requires`,
    et prend le plus haut `level` possédé (un objet sans niveau compte pour 1).
- Conditions non modélisées (aptitude requise, équipement requis, niveaux d'équipement du
  campement à enchaîner) : listées dans `extract-log.md`.
- `glaive_de_legionaire` (Armes, faute de frappe du wiki) et `glaive_de_legionnaire`
  (costume de Vêtements) sont deux objets ; à fusionner si une capture du jeu le confirme.

## Niveaux

`Niveaux.wiki` ne donne que les niveaux 1 à 8 (le plan en attendait 10). « Posséder 3 amis »
(niveau 8) est ignoré. « Livret du pêcheur 1 » (niveau 7) est le Livre de pêche 1.
« N unités de ficelle / d'hameçon » visent des objets : objectifs `own_item` avec quantité.

## Aptitudes

Maximum 30 (« Une aptitude s'améliore jusqu'à 30 fois »). `requires` liste **tous** les
prérequis de « Se débloque avec » (14 aptitudes ; ils concordent avec forum:42408) : il faut
les remplir tous. Les aptitudes des Anciens (niveau 100 + Journal des Anciens) sont ignorées.

## Animaux

`animals.yaml` : les 47 fiches d'Animaux.wiki (`Modèle:Ficheanimal`, 36 terrestres, et
`Ficheanimal marin`, 11 marins → `marine: true`), `source: wiki`. `level` = « niveau » de la
fiche (le texte de la page dit qu'un Grizzly n'apparaît pas avant le niveau 30, sa fiche dit 50 :
la fiche est gardée). Attaque et vie min/max, butin fixe (`loot`, ressources ou objets) ; les
« Point d'aventure » du butin vont dans `ap` (0 si la fiche n'en donne pas, comme l'Araignée
Matoutou d'après Points d'aventure.wiki). L'image est `<Nom>.gif` (Modèle:Ficheanimal).
Le Moustique tigre n'a aucun butin. Les bonus d'évènement des notes (« +1 Graisse animale
durant des évènements ») ne sont pas modélisés, ni les lieux de chasse
de chaque fiche (`chasselieu*`, `appat`, `appatlieu*`) : ils sont recopiés dans
`extract-log.md` (« Animaux : lieux de chasse non modélisés ») ; les appâts sont repris depuis la version 1.15. Les `animals` des terrains renvoient à ces ids
(validé) ; aucun animal de terrain n'est sans fiche.

## Maladies

`diseases.yaml` : les 12 lignes du tableau de Maladies.wiki (effet par heure, durée, remèdes =
objets dont l'icône est dans la colonne Remède). Gravité (`severity`, 1 à 4) : seules la
diarrhée (1) et la tuberculose (4) sont sourcées (forum:46409, `source: wiki`) ; les autres
suivent la recommandation de la recherche §4 et sont `source: guess` : rhume et abcès 1 ;
fièvre, angine, infection 2 ; bronchite, asthme 3 ; grippe 4 ; poison léger 1 et poison
virulent 3 (non classés par la recherche). L'effet du poison léger (« ??? » sur le wiki) est
deviné à −2 % de santé par heure. Les liens de remède du rhume pointent vers les ancres
« Anti fièvre » (copier-coller du wiki) : le nom du fichier (`Anti rhume …`) fait foi.

## Pièges et pêche

- Actions de pose et de relève (`trap_place`, `trap_collect`) lues dans la section « Pièges »
  d'Actions.wiki : la ressource de chaque table (viande, poisson, coquillage) devient `yields`,
  les icônes de la ligne « Nécessite » deviennent `items` (tous les pièges acceptés, pas seulement
  le premier). Les ids suivent Terrains.wiki (`poser_un_piege` = « Poser un piège.gif » pour les
  collets) ; noms et icônes suivent Actions.wiki et les images archivées (table `trapFamilies`
  de `internal/extract/traps.go`). Pose et relève : `energy: 0` (Actions.wiki) ; le Grimoire
  (forum:41550) dit 5 % pour la pose : réglable par `traps.place_energy` (défaut 0).
- Fosse à ours : ni icône ni table propre ; actions `creuser_votre_fosse_a_ours` /
  `verifier_le_contenu_de_votre_fosse_a_ours` (nom de Comment aider le wiki : « Vérifier le
  contenu de votre fosse à ours »), sans image.
- Terrains : les lignes « Autre(s) : » de Terrains.wiki ajoutent la fosse (9 terrains, dont la
  Ruine « Creuser / Vérifier le contenu de votre fosse »), le panier (Rocher pourpre) et le piège
  à loup (Cimetière).
- `trap_uses` (objets de Pièges.wiki) = « Relevabe N fois » : collet 10, collet tranchant 15,
  piège à loup 30, acéré 50, fosse 50, petit filet 30, grand filet 50, panier de crabes 25,
  panier à huîtres 50.
- `pecher` : `kind: fish`, `items` = canne à pêche, lancé de pêche, harpon, lance de pêche étrange
  (colonne « Nécessite ») ; réussite et quantité tirées par le jeu (`fishing` dans la config,
  `source: guess`).

## Non modélisé (plan 2 et suivants)

Maladies en jeu et objets utilisables (données prêtes, logique
dans les tâches suivantes du plan 2), pêche en bassin, artefacts sans effet modélisé,
artefacts de chasse, quêtes et objets de quête, ruines, amis, météo, l'île de Nowel.

## Images d'objets

- Beaucoup d'objets du wiki pointent vers un fichier numéroté (`93666884.gif` pour l'Arc de
  chasse) qui n'a pas été archivé, alors que l'icône nommée d'après l'objet l'est
  (`Arc_de_chasse.gif`). L'extracteur garde l'image si elle est archivée, sinon prend
  `<Nom>.gif|.png|.jpg` (nom exact, espaces en `_`), sinon une table de noms proches
  (`itemImageFix` de `internal/extract/images.go` : livres d'arme, gant gauche en maille,
  livre de poterie). 88 objets corrigés ; restent sans image `fouet_en_ivoire` et
  `petit_moulin_a_eau_rudimentaire` (section « Images manquantes » de `extract-log.md`).

## Boutique (`shop.yaml`, écrit à la main)

Ce fichier n'est pas généré par l'extracteur. Prix en points fictifs ; les prix `source: forum`
sont attestés (recherche `docs/research/2026-11-27-boutique.md` §1), les `source: guess` sont
déduits du barème 1 graine de guarana = 40 points avec un palier par niveau d'équipement :
survivant 1000, os 1500, conquistador, légionnaire, ivoire, pirate 2000, Rackham et élu 3000.
Les lots d'équipement sont vendus comme l'ensemble de leurs pièces (les objets-lots n'existent
pas dans `items.yaml`).

- **Journal des Anciens** : non vendu ici (offert à tous).
- **Arbuste à guarana** : retiré du jeu en 02/2013 ; gardé en vente (`retired: false`), noté.
- **Écartés faute d'objet dans `items.yaml`** : souvenir du printemps (300), cadeau de la
  Saint-Valentin (150), trèfle à quatre feuilles, gratte-algues parfait, pioche des cristaux
  verts, épée et armures collectors 2013, compteur kilométrique portatif, cube philosophal,
  clé magique, chariot vide.
- **Malle de rosiesite** : le pantalon en peau d'ours blanc manquait car l'en-tête de colonne
  du tableau de `Vêtements.wiki` dit « Veste en cuir » (image `Pantalonours.gif`) ; l'extracteur
  le renomme désormais (voir `extract-log.md`), la malle est en vente (2000 points, `guess`).
- **Objets d'événements, non vendus** (contenu d'événement, plan 4) : crabes aux pinces d'or,
  bouquets de roses, salades, filet et grand sac à papillons, outils très boooh, cageot de
  citrouilles, boules de neige, bidons d'essence, moufles de luxe.

## Add-on offert (plan 3a)

Chaque joueur reçoit un `journal_des_anciens` (Réveil des Anciens) à la création de son état, et à
la réparation de son état s'il n'en possède aucun. Ses effets relèvent du plan 4.

Posséder le journal suffit déjà à débloquer ses 4 recettes de monuments (`monument_d_inaho`,
`monument_de_melanah`, `monument_de_mokona`, `monument_de_shaolan`) dans la fabrication : ces monuments
restent inertes (aucun effet) jusqu'au plan 4.

## Valeurs observées en jeu (plan 3b, tâche 4)

Relevés en jeu du 28/11/2026 (`docs/research/2026-11-28-capture-ecarts.md`, « Relevés en jeu » et §20).
Codés dans l'extracteur (`internal/extract/retro.go`, `items.go`) puis régénérés ; le détail est dans `extract-log.md`.
Les valeurs de config (coma, énergie) sont dans `config.example.yaml` et `internal/config`.

- **`actions.yaml`**
  - `ramasser_des_toles` devient `rechercher_de_la_tole` (« Rechercher de la tôle », id rétro 26, 2 à 10, `retro`).
  - `ramasser_du_tissu` devient `rechercher_du_tissu` (« Rechercher du tissu », id rétro 27, 1 à 6, `retro`).
  Les terrains qui les listaient (site de crash, vieille épave) sont mis à jour. Aucun état stocké n'y fait référence (inventaire et
  journal ne gardent que les ressources).
  - Nouveau : `chercher_des_survivants` (id 19, « Vous n'avez trouvé aucun survivant ») et `rechercher_un_objet_civilise`
  (id 28, « Vous n'avez rien trouvé »), kind `search`, 5 %, site de crash uniquement. Ids et messages `retro`, gains `guess`
  (aucun pour l'instant). Le wiki liste « Chercher des survivants » sur la ruine et la statue de l'Ancien : non repris, non observé.
  - `ceuillir_des_fruits` : nom « Cueillir des fruits » (l'id garde la faute du wiki), 1 à 10 (`retro`).
  `ramasser_des_feuilles` 1 à 10 et `ramasser_du_bois` 1 à 10 (`retro`). Pour les fruits, le maximum 10 est observé mais le minimum 1 est un `guess` (minimum observé : 4). `min`/`max` d'une action `gather` bornent désormais le tirage.
  - `installer_son_campement` : 5 % d'énergie (le wiki disait 0), `retro`. Le message est « Vous récupérez 1 campement ».
  - `se_deplacer` : 2 %, `retro` (observé en jungle ; les autres terrains restent à 2 %, `guess`).
  - Le renommage sur la vieille épave (`rechercher_du_tissu`) est un `guess` : observé sur le site de crash seulement.
  - Le gain « campement » de l'installation n'a pas d'image (`guess`).
- **`items.yaml`** : `graines_de_guarana` n'agit que si l'énergie est de 50 % ou moins (`use.max_energy: 50`, `retro`, boutique.html:300).
- **Config** : `coma.duration` 1 h (V2 : 4 h) ; énergie par palier (`energy.mode: hourly`, +30 % à chaque palier, V2 : continu 15 %/h) ;
  la durée du palier (`energy.tick`, 1 h, `retro` : paliers vus à 14:00, 15:00 et 16:00) et son alignement (heures pleines) ;
  exception inexpliquée : pas de palier à 13:00, 53 min après un réveil de coma.
  L'alignement « depuis le réveil » n'est pas implémenté ; ramassage 5 %, déplacement 2 %.
- **Vérifié, inchangé** : fruits et légumes `spoil_per_day: 5` (déjà conforme au rétro) ; sieste du hamac : une fois par jour, +100 %
  d'énergie et +20 % de santé (déjà conforme). Le hamac se construit gratuitement depuis `campement.html` (comme le rétro), il n'est plus donné à l'installation.

## Monde vivant (plan 4)

### Socle

- **Objets de quête** (`items.yaml`, catégorie `quete`, `source: wiki`) : tous les objets de `Objets de quête.wiki` sont extraits une
  fois pour toutes (lignes des tableaux à `<h3>` et sections qui sont un objet, comme « Gant vert »), sans `retro_id` ni recette. La
  carte au trésor et ses morceaux gardent les ids de la capture (280-284). Un objet déjà connu ailleurs garde sa fiche (`algues_gluantes`
  est une ressource). Rien ne les donne avant les sous-plans 4a, 4b et 4c. Le plan prévoyait la catégorie `quest` : le remake a déjà
  `quete` (page `objets_quete.html`), gardée.
- **Idoles des Anciens** (`Artefacts spéciaux.wiki`, catégorie `artefact`, sous-menu `speciaux`) : effet « +1 » à l'aptitude de
  l'Ancien (`use.aptitude`, `wiki`), refusé au maximum de l'aptitude ; `retro_id` d'objet 3061 à 3065 (`guess`).
- **Aptitudes des Anciens** (`aptitudes.yaml`, `ancient: true`) : Colonisation, Génie logistique, Instinct prédateur, Main
  guérisseuse, Symbiose ; nom et sens `wiki`, maximum 30 comme les autres (`guess`). Aucun point d'aptitude ne s'y dépense ; elles
  n'apparaissent dans `aptitudes.html` qu'une fois acquises. Leurs bonus chiffrés sont ceux du plan 4c (`guess`).

### Événements et Pirogue de Haka (plan 4a)

- **Catalogue des événements** (`events.yaml`, `source: wiki`) : 15 mini-événements du week-end et 18 micro-événements de
  `Mini-évènements.wiki`. Les effets sont transcrits à la main depuis le texte du wiki (`internal/extract/events.go`) ; l'extracteur
  vérifie que chaque titre figure sur la page et en reprend la description. Types d'effet : `gather_mult` (action ou ressource),
  `energy_mult`, `aptitude_mult` (Scout ×5), `extra_loot`, `gather_replace` (pierres des fondations → houx), `camp_mult` (×10).
- **Effets non modélisés**, listés dans `extract-log.md` (rubrique « Événements ») et ignorés : coûts de fabrication réduits, objets
  trouvables par la fouille, appel à l'aide, bains, pièges et filets (ils ne passent pas par le ramassage), « Pêcher » (pêche à la
  canne, hors ramassage). Les événements sans aucun effet modélisable ne sont pas au catalogue (Week-end de folie, Week-end criage,
  La pêche miraculeuse…), ni ceux d'autres sous-plans (ouverture de Nowel, des ruines). « Tous à la plage » s'applique partout, pas
  seulement sur les plages. Le micro-événement du castor (« bouteille d'alcool ») n'est pas repris.
- **Objets donnés par un événement** absents des autres fichiers (kit de couture, pierre d'affûtage, fil et aiguille, boîte de
  pansements, squelette d'animal) : définis dans `events.yaml` (`items`, nom et icône `wiki`), sans usage modélisé. Correspondances
  `guess` : « panthère » → panthère noire, « lapin sauvage » → lapin, « tricorne/veste/pantalon/bottes pirate » → objets « de pirate ».
- **Calendrier** (`guess`, `config.yaml` `events:`) : un week-end sur deux en moyenne (`weekend_chance: 0.5`) a un mini-événement,
  du vendredi 12:00 au lundi 12:00 (`wiki`, heure de Paris) ; 0 à 2 micro-événements par jour (`micro_per_day`), qui commencent
  entre 8 h et 23 h et durent 15 à 120 min (`wiki`). Les tirages viennent de `world.seed` et de la date : tous les joueurs voient les
  mêmes événements. Une dérogation `event` (plan 5, `game.EventByID`) force un événement du catalogue sur sa fenêtre, ou l'annule.
- **Effets cumulés** : les multiplicateurs de plusieurs événements se multiplient ; le coût d'énergie est arrondi au supérieur
  (2 % × 0,5 = 1 %, 5 % × 0,5 = 3 %), jamais négatif.
- **Bandeau** (`bloc_monde_bandeau`, `guess` : aucune capture n'en montre) : `div#evenement` au-dessus de l'environnement, aux couleurs
  de `#message-information`, sur toutes les pages de jeu. Il donne la phrase de l'événement ; la description du wiki n'est ajoutée
  que pour un mini-événement dont tous les effets sont modélisés (un micro-événement reste une devinette).
- **Pirogue de Haka** (`haka.yaml`, `source: wiki`) : les **24** offres du tableau « Objets communs » de `Pirogue de Haka.wiki`
  (le plan en comptait 23), quantité et prix en points d'aventure ; l'ancien prix noté par le wiki est gardé en `note`. Chaque offre
  est une action de la case `pirogue_de_haka`, `retro_id` 2000 à 2023 (`guess`), avec l'icône d'action du wiki ; les 7 offres sans
  icône d'action prennent celle de l'objet (`guess`). Libellé « Troquer N x Objet contre P points d'aventure » (`guess`).
- **Offres de quête** (`retro_id` 2024 à 2026, `guess`) : avis de recherche à 10 points par niveau affiché (« Au voleur ! »), et
  **au moins 10 points** (`guess` : au « Niveau 0 » le calcul du wiki donnerait un avis gratuit), gant vert et parchemin tacheté de rouge à 100 points (« La chasse aux animaux
  dangereux »). Elles ne sont proposées qu'à l'étape de leur quête qui demande l'objet (voir « Intégration »).
  Non repris : offres en boîtes d'asticots (Haka menu, Haka burger, soda, frites) et cageot de citrouilles (« N'est plus disponible »).
- **Objets troqués** absents des autres fichiers (sac de plantes, savon de Marseille, loupe, boîte de thé) : définis dans `haka.yaml`
  (`items`, nom et icône `wiki`), sans usage modélisé (les effets de ces artefacts ne sont pas encore repris).
- **Rotation** (`guess`, `config.yaml` `haka:`) : 12 offres communes distinctes (`offers_per_week`) tirées chaque lundi à 4:00
  (Paris) par `game.WorldAt`, les mêmes sur toutes les îles et pour tous les joueurs ; une dérogation `haka_reroll` force un nouveau
  tirage. Le wiki dit seulement « en constante rotation ».
- **Troc** : 0 % d'énergie (`haka.energy`, `guess`) ; refusé si les points manquent (état inchangé) ou si l'offre n'est pas proposée
  cette semaine sur cette case (id forgé). Réponse AJAX `###RAWR###` de 3b : « Vous récupérez N <objet>. », puis les points pris.

### Ruines et quêtes (plan 4b)

#### Plans et salles des ruines (Task 4)

- **Plans** (`wiki`) : les 5 plans (`internal/extract/ruins/<île>.txt`) sont relevés dans le dessin vectoriel des PDF du wiki (`Plan_des_ruines_*.pdf`, même dessin que les PNG, « coordonnées exactes du flux XML ») : cases, catégories, salles invariables et sorties G/C/D (position de la flèche sur le bord haut de la case). Contrôle croisé : tous les chemins des pages `Ruines de <Île>.wiki` mènent à la salle annoncée (`TestRuinPathsMatchWiki`), sauf ceux qu'Inaho marque « n'est plus valable ».
- **Raccourcis** : les cases grises (Shaolan F1, F7, G6, G9, H5…) se traversent sans compter de déplacement : les chemins du wiki ne les comptent pas.
- **Karaho F3** (salle des dés) : seule case sans étiquette, déduite comme la seule coordonnée absente des 81 (`wiki`, déduction). **Inaho** : un raccourci sans coordonnée (« ?? ») est noté comme une sortie directe.
- **Salles** (`wiki`) : extraites de `Salles des ruines.wiki` (actions, icônes, coûts, issues). Les issues qui nomment un objet absent de notre contenu (pierre d'affûtage, bouteille d'alcool, livres de l'armoire…), la destruction d'une arme ou les objets « quelconques » ne sont pas modélisés : ils sont ignorés et listés dans `extract-log.md`. Une action dont aucune issue n'est lisible n'est pas reprise.
- **Probabilités des issues** (`guess`) : uniformes ; le champ `weight` d'une issue permet de les régler. Le nom d'action « Explorer la salle » (`guess`) est donné aux salles dont le wiki ne nomme pas l'action.
- **Salles invariables sans action** : aucune depuis la version 1.9 (l'homme en noir et les papillons). La porte bleue (`wiki`) demande les deux rubis et ouvre alors les sorties de sa case ; sans eux, la case est un cul-de-sac.
- **Temple des devs** (Namoha) : repris dans la version 1.13.
- `retro_id` des actions de salle : `guess`, de 3000 à 3999, dans l'ordre de la page du wiki.

#### Moteur des ruines (Task 5)

- **Ouverture** : chaque dimanche (`retro`, `ruins.weekday`), de 00:00 à 24:00 (`guess`), toutes les îles ensemble (`forum:67062`) ; les dérogations de l'admin ajoutent ou retirent des fenêtres.
- **Entrée** : 60 % d'énergie (`ruins.entry_energy`, `guess` entre les sources : `forum:7114` et `forum:559` disent 60 %, le wiki 90 %, une FAQ 40 %) ; **à relever sur le rétro un dimanche** (le joueur autonome peut le faire). Action « Entrer dans les ruines » (`retro_id` 3998, `guess`) sur le terrain `ruine`.
- **À l'intérieur** : déplacements et actions gratuits (`wiki`), sauf l'armoire aux lions (`ruins.lions_energy` = 15, `wiki`). Les flèches NO/N/NE (ids 36 à 38) valent gauche/centre/droite (`guess`). « Sortir des ruines » (`retro_id` 3999, `guess`) à tout moment.
- **Tirage des salles** (`guess`) : pour chaque case de catégorie, une salle de la catégorie (et de l'île) tirée avec la graine `(île, session, case)` : le même tirage pour tous les joueurs pendant la session.
- **Une action de salle par case et par partie** (`guess`, anti-farm : les actions sont gratuites). Les issues sont tirées au hasard, uniformément (`guess`).
- **Interface** (Task 6) : en ruine, `jouer.html` remplace `#deplacement-fleche` par `#deplacement-fleche-ruine` (CSS et sprite gris du rétro, capturés) avec les seules flèches des sorties ouvertes sur a#d36/d37/d38 (`guess`), et masque la mini-carte (« pas de cartes », `wiki`). `ajax.js` (gardé à l'octet près) ne lie que `#deplacement-fleche a` : en ruine, la page charge `javascript/ruines.js`, petit script du remake (`guess`) qui lie `#deplacement-fleche-ruine a` après lui. `#deplacement-case` reste sous les flèches et `#manger` reste en place, avec `#manger-ruine` (`nourrir.css`) à l'intérieur : chaque id que remplit `ajax.js` existe dans les deux modes. La bannière est `BG_Ruine.jpg` (terrain `ruine`, `wiki`). Entrer, sortir et **se déplacer** rechargent la page (réponse AJAX `1`/`true`, flèches de la nouvelle case), le message passe par le flash (`guess`).
- **Sortie forcée** : fermeture des ruines, nouvelle session ou coma → le joueur est remis sur la case `ruine` de son île (sa position n'en a jamais bougé), une seule fois, avec une ligne au journal ; le réveil du coma suit la règle habituelle. Une action envoyée pour une partie que la fermeture vient de clore (dimanche 23:50 → lundi 00:05) n'est pas jouée dehors : l'état avancé est enregistré et la page se recharge avec la raison. Une étape de quête en ruine qui mène au coma fait aussi sortir des ruines.
- **Énergie** : l'entrée, les actions de salle et les étapes de quête en ruine passent par les multiplicateurs d'événements du plan 4a (`actionEnergy`).
- **Pause et troc** : refusés pendant une partie en ruine (plan 3 social).
- **Morceaux de la carte au trésor** : un déplacement en ruine est un déplacement, on peut aussi les y trouver (`guess`).

#### Quêtes (Task 7)

- **Modèle** : une quête est une suite d'étapes en données (`data/quests/<id>.yaml`), relues à la main dans la page du wiki de chaque quête (`internal/extract/quests/*.yaml`) ; l'extracteur vérifie la page, les objets, et donne les `retro_id` (`guess`, 4000 à 4999). L'action de l'étape courante apparaît sur sa case (ou son terrain, le campement, la case du trésor), comme dans l'original. Une étape ne se saute pas ; tout est vérifié avant d'être débité.
- **Quêtes reprises** (`wiki`) : Mon rêve était trop beau (ouvre Namoha au dauphin ; `travel.namoha_open` reste une dérogation), Omelette, Préparer un café chaud, La carte au trésor, La chasse aux animaux dangereux, Juan Sebastian devient fou !, Au voleur !, Le chemin du pirate (chapitre 1), Le tombeau perdu (étapes condensées, 1 220 PA). Les quêtes temporaires sont hors périmètre.
- **Écarts** (`guess`, détaillés en tête de chaque fichier source) : les ressources sans action de ramassage (pierre ponce, sève de cactus, algues gluantes…) sont récoltées par une étape à la case du wiki ; les objets sans recette (radeau creux, lanterne éternelle) sont assemblés par une étape ; les animaux absents du bestiaire (sanglier furieux, crocodile cornu, molosse) sont remplacés par une étape qui donne la récompense ; les coûts en énergie des actions de quête sont devinés ; les récompenses « au hasard dans une catégorie » ne sont pas données.
- **Parchemin ensanglanté** : ramassé sur le terrain `ruine`, « et non à l'intérieur » (`wiki`).
- **Carte au trésor** : le vieux parchemin pirate et les 4 morceaux (objets 280 à 283) se trouvent au hasard en se déplaçant (`wiki`), avec la chance `ruins.treasure_find_chance` (0,5 %, `guess`) ; la carte se fabrique (plan 3b) ; le coffre s'ouvre sur une case de l'île de départ tirée par joueur (`guess`).
- **Juan Sebastian** : le miroir réfléchissant coûte 500 PA chez Haka (`wiki`), la perte est plafonnée au solde (`guess`) ; la lanterne éternelle ouvre la salle du dinosaure des ruines d'Inaho (`wiki`).
- **Au voleur !** : l'avis de recherche est consommé par l'étape « traces » (`guess` : sinon un seul avis servirait à toutes les reprises de la quête) ; il faut le racheter chez Haka.
- **Une quête s'ouvre** dès que le niveau et les quêtes préalables le permettent (`guess`) : elle est alors « en cours » à sa première étape (`QuestAt`, utilisé par les offres de quête de Haka, plan 4a). Une quête non unique recommence une fois finie.

### Tickets, Nowel et Réveil des Anciens (plan 4c)

#### Tickets à gratter (`tickets.yaml`, écrit à la main)

- **Page `extras.html`** (« Mini-jeux ») : les trois tickets du rétro (`[J]extras.html:269-332`, ids, classes et textes `retro`),
  gratuits, un par jeu et par jour, remis à zéro à minuit (heure de Paris, `forum:37205`). Le tir aux lapins, son tableau et le
  classement des joueurs ne sont pas repris (SWF non capturé, noms de vrais joueurs). La page reste ouverte pendant le coma, comme
  dans la capture du rétro ; on peut y gratter. Pendant la pause, la page affiche la pause et le grattage est refusé, comme les actions.
- **Lots** : thé 0, 1, 2 ou 3 sachets et stèle 0, 10, 50 ou 100 PA (`wiki`) ; coffre d'abondance : une ressource de base tirée au
  hasard, 10 à 50 unités (`guess`). **Probabilités `guess`** (réglables dans `tickets.yaml`) : stèle 50/35/12/3 %, thé 40/40/15/5 %,
  coffre gagnant 40 %.
- **`gratter_ticket.html?minijeu=`** : même protection que les GET d'action (`Sec-Fetch-Site`, `Referer`), un `minijeu` inconnu est
  refusé. La page de résultat d'origine n'est pas capturée : le message s'affiche en tête de `extras.html` (`guess`), et un ticket
  déjà gratté n'est plus un lien, avec « Parties Restantes » en rouge (`.caution`, règle de `style.css`).

#### Nowel (`islands/nowel.yaml`, `nowel.yaml`, générés)

- **Île** : grille transcrite de `Carte_nowel.jpg` (`internal/extract/grids/nowel.txt`) aux comptes du wiki (42 banquises, 20 plaines,
  14 collines, 3 montagnes enneigées, Arbre de Nowel E5, crique sauvage I9). La carte n'a pas de légende : les cases de bord
  (C3, F2, G2, H4, H7 en banquise, G8 en plaine) sont tranchées pour tenir les comptes (`guess`).
- **Terrains enneigés** (`terrains.yaml`, ajoutés par l'étape Nowel de l'extracteur) : nom et icône `wiki` ; couleur, actions
  (chasser, manger de la neige, faire des boules de neige) et répartition des animaux `guess` (montagne : aigle, ours, panthère ;
  colline : python, d'après `Animaux évènement.wiki`). Banquise praticable à pied, campement interdit (`guess`).
- **Animaux de Nowel** (`animals.yaml`) : les 9 fiches de `Animaux évènement.wiki` (`wiki`), niveau 0. Le Grinch n'est pas un animal
  de rencontre : c'est la chasse de `nowel.yaml`.
- **Actions** : « Manger de la neige » (Soif, `Actions.wiki` sans quantité : 5 à 20 %, 5 % d'énergie, `guess`) ; « Faire des boules de
  neige » (1 à 3 boules, 2 %, `guess` : aucune source ne dit comment on les obtenait, les moufles étant hors d'atteinte). `retro_id`
  5001-5044 (`guess`, plage 4c).
- **Saison** : du 15/12 au 05/01 (`nowel.season`, `guess`), plus les dérogations de l'admin. « S'envoler pour l'île de Nowel » (0 %,
  `wiki`) sur la crique sauvage de chaque île ; arrivée sur la crique I9 (`guess`) ; retour par « Rentrer de l'île de Nowel » sur I9
  (nom `guess`) ou automatiquement à la fin de la saison, vers la case de départ. Le dauphin n'est pas proposé sur la crique de Nowel.
- **Arbre de Nowel** : cadeaux bleu 20, jaune 80, rouge 150 sucres d'orge, vert 1 tête de Grinch (`wiki`) ; le lot est tiré au hasard
  dans la liste du wiki (uniforme, `guess`). Les lots qui ne sont pas des objets extraits sont retirés (liste dans `extract-log.md`) :
  le cadeau vert ne donne donc que 150 sucres d'orge (paquetage du légionnaire et malle de rosiesite non modélisés).
- **Grinch** : case selon l'heure (`wiki`) ; il faut une fronde à neige et 5 boules de neige (`wiki`), la chasse les dépense et coûte
  5 % (`guess`), sans combat (75 000 points de vie) ; elle donne une tête de Grinch. **Une chasse par jour** (`DailyDone["grinch"]`,
  minuit à Paris, `guess` : sans limite, la tête de Grinch se farmerait). Une fronde qui s'équipe (objet à emplacement) doit être
  équipée ; la fronde à neige des données est un objet de quête sans emplacement : la posséder suffit. La fronde à neige est donnée à l'arrivée si le
  joueur n'en a pas (`guess`, aucune source).
- **Modérateurs** (B2, B7, E5, F8, G5, pseudos de l'équipe de 2008, `wiki`) : une boule de neige par modérateur (`guess`), le bonnet
  de Nowel après les cinq, une seule fois. L'avancement est rangé dans `State.Quests["nowel_moderateurs"]` (code Go, pas une quête
  en données : voir « Intégration »).

#### Réveil des Anciens (`ancients.yaml`, généré)

- **Journal des Anciens** : à partir du niveau 11, les objectifs de ressources, de PA et de chasse sont divisés par 2, arrondis au
  supérieur (`wiki`), pour un joueur qui possède le Journal. La réduction est appliquée à la lecture, jamais stockée : une seule fois.
- **Statues** : « Proposer son aide » sur la statue de chaque île (Journal requis, `wiki`) tire une offrande ; une seule en cours
  (`wiki`), un autre Ancien refuse tant qu'elle n'est pas faite. **Contenu de l'offrande `guess`** : les ressources du monument de
  l'Ancien (coquillages pour Karaho, sans recette de monument), chacune à `ancients.offering_share` (0,5) de l'objectif de cette
  ressource au niveau courant, ou 20 par niveau si le niveau n'en demande pas.
- **Points** : +2 à l'Ancien (+5 avec son monument), +1 à ses alliés, −2 à ses ennemis, jamais négatifs (`wiki`). Alliés et ennemis
  lus sur `Cercle_des_Devotions.gif` (image du jeu, `retro`) : les voisins sur l'anneau sont alliés, les pointes de l'étoile ennemies
  (Shaolan : Mokona, Karaho ; Mokona : Shaolan, Melanah ; Inaho : Karaho, Melanah ; Karaho : Inaho, Shaolan ; Melanah : Mokona,
  Inaho). L'image dit Mokona « médecin » et Karaho « chasseur », le wiki l'inverse : le wiki (aptitudes, idoles) est gardé.
- **Monuments** : leur construction exige 40 points chez l'Ancien (`forum:46409`). Ils ne sont plus tirés comme objectifs de niveau
  générés (`guess`, pour ne pas bloquer un niveau sur des offrandes). « Faire une prière » au campement avec le monument : −25 points,
  une idole (`wiki`), qui donne +1 à l'aptitude de l'Ancien.
- **Aptitudes des Anciens** (`guess` pour les chiffres) : +0,02 par point sur le ramassage des ressources nommées par le wiki
  (Symbiose : bois, feuille, pierre ; Colonisation : silex, pierre, fruits et légumes, os ; Main guérisseuse : coquillages ; Instinct
  prédateur : poisson) ; Instinct prédateur : +1 d'attaque et +1 de chasse par point. **Non modélisés** : Génie logistique
  (solidité, conservation), et pour Main guérisseuse les maladies, la sieste et les survivants ; Symbiose : feu et maîtrises.
- **Page `devotions.html`** et lien « Dévotions » dans `#main-menu-div` : balisage `guess` d'après les règles « DEVOTION » de
  `style.css` (`#imageAncien`, `#cadre<Ancien>`, `#dev<Ancien>`, `#detailBas`), aucune capture de la page.
- `retro_id` des actions des Anciens : 5100-5124 (`guess`, plage 4c).

### Intégration (plan 4, Task 11)

- **Offres de quête de Haka** : proposées seulement quand l'étape en cours de la quête demande l'objet et que le joueur ne l'a
  pas (`questWants`) : l'avis de recherche à l'étape « traces » d'« Au voleur ! », le gant vert et le parchemin tacheté de rouge à
  l'étape « amanites » de « La chasse aux animaux dangereux ».
- **Objets du plan 4a rebranchés**, sans redéfinition (`events.yaml`, `haka.yaml`) : les lots de l'Arbre de Nowel (savon de
  Marseille, boîte de pansements, fil et aiguille, kit de couture, pierre d'affûtage, squelette d'animal) ; la loupe, perdue à
  l'étape « Chercher un lieu caché dans le bateau » du « Tombeau perdu » (`wiki`) ; la boîte de thé du coffre de « La carte au
  trésor » (`wiki`). Restent ignorés les lots qui ne sont des objets nulle part (bidon d'essence, hache, statue grecque…).
- **Grinch et modérateurs** : gardés en Go (`nowel.go`), pas en quêtes de données. Le Grinch change de case selon l'heure et se
  chasse une fois par jour ; les cinq modérateurs se touchent dans n'importe quel ordre. Les étapes des quêtes du plan 4b sont
  une suite ordonnée à une case fixe : les y plier demanderait un modèle à part, pour deux actions.
- **Butin d'événement sur les animaux de Nowel** : les animaux de Nowel sont des animaux du bestiaire, rencontrés sur les
  terrains enneigés ; le butin d'un événement (`extra_loot`) s'y applique comme ailleurs. Aucun événement du catalogue ne les
  vise.
- **Points d'accroche vides du socle retirés** : routes de 4a et 4b, vue de 4c, actions `event_` et `ticket_` (aucune action de
  case), section `tickets:` de la configuration (les lots sont dans `tickets.yaml`).
- **Ids de construction du campement relevés sur le rétro** (`campement.html` du compte du propriétaire, niveau 1, 2026-11-28) :
  74 douche, 76 barrière en bois, 77 toit de feuilles, 211 digue de retenue, 218 muret de pierre, 224 protège feu passent de
  `guess` à `retro` (`internal/extract/camp_ids.go`). Les coûts de ces sept constructions et de l'abri en bois (100 feuille,
  100 pierre, 100 bois) correspondent aux recettes. La liste « Constructions disponibles » suit l'ordre alphabétique des
  noms, et non l'ordre des ids : `game.Buildable` trie désormais par nom.
- **Gravités des maladies sourcées** par l'aide officielle « Les Maladies » (Le Vieux Sage, 03/09/2008, `forum:42189.1`) : abcès 2,
  angine 2, asthme 3, bronchite 3, diarrhée 1, fièvre 1, grippe 4, infection 2, poison léger 2, poison virulent 4, rhume 1,
  tuberculose 4 (quatre changent : abcès 1→2, fièvre 2→1, poison léger 1→2, poison virulent 3→4). Le poison léger prend la ligne
  de l'aide (−2 % Santé par heure, 48 h), le wiki n'ayant qu'un effet « ??? » et la durée de la ligne suivante. Écarts gardés
  côté wiki, plus récent : angine (wiki 25 h et −1 % Faim, aide 24 h), asthme (wiki −3 % Santé en plus), fièvre (wiki −5 %
  Hygiène, aide −1 %), rhume (wiki −1 % Santé et −1 % Faim, aide −2 % Santé). Le « Venin » de l'aide (niveau 3, 10 h, −5 % Santé,
  −10 % Soif, −20 % Hygiène, sans soin) n'est pas ajouté : aucune source ne dit ce qui le donne.
- **Recettes de couture 1 relevées sur le rétro** (`fabrication.html?id=15`, 2026-11-29) : `fabricable` 262 calot, 251 chaussettes,
  260 gant droit, 261 gant gauche, 80 pantalon, 81 veste en tissu passent de `guess` à `retro` (`recipeRetroCaptured` dans
  `internal/extract/recipe_ids.go` ; les anciens ids devinés restent gelés). Les quantités de tissu correspondaient. Message de
  fabrication repris du rétro : « Vous avez fabriqué N unité(s) de <objet> ».
- **Niveau 3 : être équipé** du pantalon et de la veste en tissu (rétro `objectifs.html`), et non les posséder comme le dit le
  wiki (`retroObjectiveKind` dans `internal/extract/levels.go`).
- **Combat relevé sur le rétro** (`combat.html`, 2026-11-29, 8 chasses) : le joueur frappe en premier, de 0 (coup raté) à son
  attaque, et l'animal meurt dès que le total atteint sa vie, sans riposter ce round-là (`game.fight`). La feuille passe sur
  une page à part, `GET /jeu/combat.html` (réponse 11 d'`action.html`, comme `ajax.js` le prévoyait), avec les textes et les
  images du rétro. L'araignée matoutou donne 2 points d'aventure (`animalRetroAP`).
- **Rencontre à la chasse** : 14 « Chasser » sur 14 rencontrent un animal à Chasse 0 sur le rétro (2026-11-29) ;
  `hunt.encounter_base` et `hunt.encounter_max` passent à 1 (le forum de 2008 disait « 9 fois sur 10 je ne trouve rien »).
  Un coma pendant un combat s'affiche aussi sur `combat.html` (« Votre adversaire a été trop puissant cette fois… »).
- **Chaînes d'évolution du campement** (`campement.html`, 2026-11-28/29 ; `Équipement du campement.wiki`) : chaque élément
  de campement porte `evolves_to` / `evolves_from` / `evolves_source` (`internal/extract/camp_chains.go`). Équipement de base :
  sept chaînes (abri, barrière, muret, digue, douche, récupérateur d'eau, toit) lues niveau par niveau sur le wiki, familles
  déduites des noms et descriptions (« contre la faune » muret → mur de tôle, « encaisser les inondations » digue → parapet) ;
  abri de fortune → abri en bois, douche → douche fermée et récupérateur d'eau → récupérateur d'eau propre sont `retro`
  (image de l'élément suivant à côté de « Evoluer »). Hors équipement de base, la ligne suivante d'un même tableau au niveau
  suivant (bassin de pisciculture → à bac, jardin → jardin botanique → potager, protège feu → renforcé, garde-manger →
  hermétique, alambic en tôle → en fer). Le coût d'une évolution est la recette de l'élément suivant (identique sur la capture).
- **Conditions du campement modélisées** : `requires_base_level` et `requires_aptitudes` lus sur le wiki (niveaux 3–4 : autres
  équipements de base au niveau 2 et 1 point de Construction ; niveau 5 : niveau 4 et 1 point d'Architecture ; 6 : 15 points ;
  7 : 20 points ; garde-manger : équipements au niveau 2 ; garde-manger hermétique : Construction 15 ; jardin, jardin
  botanique, potager : Maîtrise de la Terre/de l'Eau, Culture ; bassins : Pêche 10/20). `camp_base` marque l'équipement de base,
  `security` reprend « Sécurité : +N ». Ces conditions disparaissent de la section « Non modélisé » d'`extract-log.md`.
- **Ids de construction relevés** : 78 abri en bois, 195 douche fermée, 196 récupérateur d'eau propre passent de `guess`
  (6000, 6025, 6056) à `retro` : chemin `media/7/data/objets/<id>/` de leur image sur la capture, égal à l'id de construction
  pour tous les éléments vus avec les deux.
- **Recettes d'Armes et de Bidouilles relevées sur le rétro** (`fabrication.html?id=11` et `?id=12`, 2026-12-01) : `fabricable`
  24 fronde, 28 sagaie, 25 ficelle, 30 hameçon passent de `guess` à `retro` (`recipeRetroCaptured`). La **ficelle coûte
  10 feuilles** sur le rétro, et non 5 comme le dit le wiki (`recipeRetroNeeds` dans `internal/extract/recipe_ids.go`, recette
  en source `retro` ; confirmé par les 5 hameçons fabriqués avec leurs ficelles : 95 → 45 feuilles). Fronde (5 feuilles,
  5 pierres, 10 bois), sagaie (10 ficelles, 10 silex, 10 bois) et hameçon (1 ficelle, 5 os) correspondaient. La page
  fabrication se découpe en sections comme le rétro : « Fabriquer des armes à distance » puis « … d'hast », « Fabriquer des
  bidouilles de fixation » puis « … de pêche » (les autres titres et leur ordre sont `guess`). Refus repris du rétro :
  « Erreur : Vous ne possédez pas les ressources requises. » (au lieu de « Il vous manque des ingrédients. ») ; un seul message
  après une fabrication, « Vous avez fabriqué **N unité(s) de …** », sans les intermédiaires. La confirmation JS
  (« Cette construction nécessite des objets intermédiaires… ») était déjà là, sur les mêmes boutons. Restent des écarts :
  l'ordre des ingrédients (ni alphabétique ni par id d'objet sur le rétro, non reproduit), et la brique et la lance
  empoisonnée, listées sans livre par le remake (déblocage non modélisé) et absentes des captures.
- **Objectifs des niveaux 4 à 10 relevés sur le rétro** (`objectifs.html`, joueur autonome, 2026-12-01, « Vous êtes au
  niveau 3 » à « 9 ») : les niveaux 4 à 8 du wiki se confirment et passent en source `retro`, sauf le **collet tranchant du
  niveau 6, à posséder** (« Posséder 1 collet tranchant ») et non à équiper (`retroObjectiveKind`) ; il perd l'emplacement
  « outil » qu'on lui avait deviné pour cet objectif. Le niveau 8 demande aussi « Posséder 3 ami(s) », comme le wiki : toujours
  non modélisé. Deux niveaux absents du wiki sont ajoutés (`retroExtraLevels` dans `internal/extract/levels.go`) : **niveau 9**,
  100 silex, 100 os, 100 tissus ; **niveau 10**, 1 lingette parfumée. Les objectifs restent générés à partir du niveau 11.
- **Livres hors objectif à leur niveau** : au niveau 9 du rétro, le joueur a ramassé les livres de métallurgie 1, de zoologie 1,
  d'outillage 1, de poterie (« livre de poterie 1 ») et de cuisine 1 au premier passage sur leur case, cases qu'il avait
  traversées aux niveaux 4 à 6 sans rien trouver. Leur niveau d'apparition passe à 9 (`retroBookLevel` dans
  `internal/extract/extract.go`, `guess` borné par le relevé : entre 7 et 9 ; le wiki disait 11 ou 15, et la poterie
  seulement par la quête du pirate). `books.other_chance` passe de 0,25 à 1 (config, relevé `livres_hors_objectif`).
- **Attraper des poissons** (a#75, sans outil, source F-7) : 40 essais sur le rétro, 27 prises de 1 à 3 poissons (11 × 1, 9 × 2,
  7 × 3) et 13 échecs. Quantité 1 à 3 (`retroRanges`) et nouveaux champs d'action `fail: 0.325`, `fail_message` et
  `fail_health: 1` : « Les poissons vous ont esquivé et vous vous plantez la main sur un oursin. Vous perdez 1% de santé. »
- **Pêcher** : id rétro 7 (`action.html?id=7`, au lieu de 1013 deviné). 1 prise (6 poissons) sur 30 avec la canne équipée à
  Pêche 0 : `fishing.base` passe de 0,2 à 0 (canne 5 %), `fishing.quantity` de [1, 5] à [1, 10] (guess). Échec « Vous ne
  trouvez pas de poisson cette fois-ci », prise affichée comme le rétro (« Vous récupérez 6 unités de poisson »).

## La montagne de la fidélité (`presence.yaml`, écrit à la main)

- **Page `presence.html`** (lien « Montagne » du menu, bandeau « Ta case du jour t’attend sur la montagne » de `jouer.html`) : ajoutée
  au rétro fin novembre 2026, capturée le 13/12/2026 avant et après la première case (`joueur/raw/presence-2026-12-13.html`). Style,
  balisage, script et textes copiés tels quels ; le parcours (30 cases, quantités, étapes) et la position des cases sur la carte
  sont `retro`. Images de la montagne (`fond_decembre.jpg`, `pion.png`, `flamme.png`, `mi_parcours.png`, `trophee.png`,
  `menu_montagne.png`) reprises du rétro dans `assets/media/7/data/presence/` ; icônes des objets : celles du remake (wiki).
- **Règles `retro`** (aide de la page et script) : une case par jour de présence, nouvelle journée à 6 h (heure de Paris), un jour
  manqué ne fait jamais reculer, 7 jours d'affilée allument la flamme (ressources doublées, dès le 7e jour), un jour manqué l'éteint,
  rachat de la série à 300 PA par jour manqué jusqu'à 3 jours ou « Grimper sans sauver ».
- **Retirés** : les jokers des Mécènes et Fondateurs (mécénat en argent réel), le choix et la statistique qui vont avec ; l'avatar du
  joueur sur le pion (le remake n'a pas d'avatars : pion.png, comme un joueur du rétro sans avatar).
- **`guess`** : la réponse du serveur après la montée (seul le toast « Case 1 / +50 × coquillage » est vu), les textes d'erreur, le
  sauvetage proposé dès une série d'un jour, la série rachetée qui reprend où elle était, le passage immédiat à la montagne suivante
  au sommet, la 2e montagne et les suivantes qui reprennent le même parcours, la page ouverte pendant le coma (montée refusée en pause).
- **Boussole électronique** (case 7) : absente des données, ajoutée dans `presence.yaml` d'après `Artefacts de chasse.wiki` (`wiki`,
  « +30 Chasse pendant 3 jours », effet non modélisé comme les autres artefacts de chasse).

## Mises à jour de décembre 2026 du rétro (`maj.yaml`, écrit à la main)

Le rétro tient ses « News du jeu » sur `/jeu/accueil.html`, relevées le 30/12/2026. Repris ici, avec la mention `guess` pour tout ce
que les news ne chiffrent pas :

- **Coma** (19/12) : au réveil, l'énergie d'avant le coma plus la récupération, 30 % au moins ; 20 % pour les autres jauges ; la
  maladie reste (`coma.wake_vitals`, `coma.wake_energy`). Textes de `coma.html` relevés le 30/12.
- **Nouvelle journée à 1 h** (heure de Paris) pour la montagne, les tickets à gratter, les actions quotidiennes et les trocs.
- **Trocs** : niveau 10, trois jours après l'arrivée, 4 trocs conclus par jour, pour les deux survivants ; la page
  affiche toujours 2 propositions par jour (relevé du 30/12, niveau 12). `guess` : les messages de refus.
- **Objectifs au-delà du niveau 9** : quantités calées sur les niveaux 10 à 12 du joueur autonome (environ 10 unités et 3 PA par
  niveau affiché, les quatre jauges ensemble entre 83 et 98 %). Les objectifs tirés avec les anciennes quantités, et pas encore
  remplis, sont tirés de nouveau une fois. **Niveau 7 : « Posséder 3 ami(s) »**, qui n'était pas modélisé. Choix du remake : sur un
  serveur de moins de quatre survivants, être l'ami de tous les autres suffit.
- **Billes de plomb** (livre d'armes 6 : 50 plombs et 10 charbons de bois donnent 50 billes, `retro`) et munitions du pistolet à silex
  (billes et poudre noire ; quantités `guess`). **Cristaux luminescents** : fabricables, recette `guess`.
- **Outils de jardinage** : manuel de survie 7, moins de matériaux (quantités `guess`) ; les possesseurs du manuel 6 reçoivent le 7.
- **Lance empoisonnée** : une seule à la fois, plus fabricable une fois le sanglier furieux battu. **Lance Razorback** pour les
  vainqueurs (statistiques et recette `guess`).
- **Anti poison** léger, moyen, fort, parfait (livres d'herbologie 1 à 4) contre les deux poisons ; recettes et heures `guess`.
- **Page News** du remake (`news.yaml`, nos textes) et pastille « Nouveau » du menu.

Pas encore repris : nouvelle image de la plaque en tôle, icône de « Ramasser ce qui traîne ».

### Parrainage (`parrainage.html`, version 1.1)

Page relevée le 30/12/2026 : style, balisage, script et textes du rétro. `retro` : les quatre étapes, leurs récompenses et leurs
points, les titres à 5, 20, 50 et 100 points, la boîte de thé tous les 10 points, 5 nouveaux filleuls par mois, pas de troc entre
parrain et filleul pendant 14 jours. `guess` : une étape demande les précédentes ; l'« artefact rare » est la boussole électronique,
que la montagne nomme ainsi ; un filleul au-delà des 5 du mois ne rapporte rien, même plus tard. Écarts voulus : le lien ne remplace
pas le code d'invitation, pas de confirmation du courriel, pas d'avatars à choisir, pas d'« objet exclusif » au titre d'Esprit (non
dévoilé), pas de vérification de la machine, et rien du tableau lié au mécénat en argent réel.

### Bêtes furieuses et venin (version 1.2)

- **Meute du sanglier furieux** (22/12) : « Chasser des animaux puissants » livre un combat contre une bête de la meute (loup, ours,
  panthère, tigre furieux), qui garde ses blessures d'un combat à l'autre ; le sanglier vient quand elle est tombée. Attaque, vie et
  butin : `wiki` (Animaux évènement.wiki). `guess` : la bête est tirée au sort parmi celles debout, les PA (90 par bête et 600 pour le
  sanglier, le triple du wiki, « bien plus de points qu'avant »), et les amanites qui se ramassent de nouveau pour refaire une lance.
- **Venin** : niveau 3, 10 h, -5 % de santé, -10 % de soif et -20 % d'hygiène par heure (`forum`, 42189.1). Donné par deux salles des
  ruines (`wiki`). **Anti venin** léger, moyen, fort, parfait (livres d'herbologie 1 à 4) ; recettes et heures `guess`.
- **Corrigé** : l'extracteur lisait « une infection » comme « e infection » et perdait la maladie. 15 issues des ruines retrouvent la
  leur (infection, fièvre, bronchite, diarrhée).
- Déjà conformes : sans lance empoisonnée, la chasse ne coûte pas d'énergie ; le bébé dino ne fait pas perdre la journée ; la fouille
  du marais réussit à chaque fois.

### Artefacts (version 1.3)

- **28 artefacts** de l'aide officielle (`forum`, 45440) étaient absents ou sans effet : amélioration (kit de couture, fil et aiguille,
  pierre d'affûtage), chasse (appeau, croquettes, boussole, crécelle), recherche (loupe), caractéristiques (asticots, longue vue, fusée,
  bidon d'essence, allumettes, savon, bâton de sourcier, boîtes), ressources (armoire, ramette, statue...). Table dans
  `internal/extract/artefacts.go`. Là où le wiki et l'aide divergent : appeau 2 jours et savon 3 jours (aide), couverture 200 (wiki).
- **Retrouvés avec eux** : 11 recettes, 4 échanges de Zack, des lots de Nowel et des dizaines de butins et de coûts des ruines, que
  l'extracteur ignorait faute d'objet.
- **Relevé du 30/12** (`retro`) : 15 identifiants d'artefacts, le lien « équiper » des artefacts à durée, la section « Artefacts de
  ressources » qui contient marteau, machettes, haches, scies et râteau.
- **Trouvailles** : les artefacts « Trouvable [commun … précieux] » se trouvent en marchant et par « Rechercher un objet civilisé ».
  `guess` : chance de la recherche (2 %, le rétro a donné 0 sur 25), +1 % par point de Recherche, poids des raretés.
- **Aptitudes sans effet jusque-là** : Recherche, Premiers soins (+1 de santé par point à la sieste, `wiki`), Maîtrise du feu
  (résistance aux maladies, dosage `guess`), Logistique (2 % de pertes en moins par point, `guess`).
- « Ramasser ce qui traîne » et « Plaque en tôle » portent le nom du rétro ; la plaque a son image.
- **Toujours absents** : cadeau de la Saint Valentin, castor, souvenir du printemps, poisson d'avril, Haka menu, trèfle à quatre
  feuilles, clé magique, compteur kilométrique, cube philosophal, chariot vide ; durée de 10 jours de la hache et de la pioche ;
  aptitudes de construction (Bivouac, Construction, Architecture).

### Interface moderne (version 1.19)

- Écart voulu, au choix du joueur (`user_options.modern`, 0 par défaut) : `moderne.tmpl`, `m_*.tmpl`, `moderne.css`, `moderne.js`. Les règles
  du jeu, les routes et les numéros d'action sont les mêmes ; rien n'est repris du code ni des textes de l'interface 2027 du rétro.
- Une case jamais visitée reste « Inexploré », comme sur la carte. Les favoris de fabrication sont gardés dans le navigateur.

### Haka, chat, alambics, recettes (version 1.18)

- **Haka** (`retro` `haka.jsp?a=etal`, 01/01/2027) : 16 articles permanents et 6 rares, numéros, prix à l'unité, un seul exemplaire de chaque
  pièce rare par semaine, changement le lundi à 0 h UTC (« reste » en secondes). `guess` : les autres offres communes du wiki rejoignent les
  rares à 1000 PA. Les offres de quête et de saison restent celles du wiki et du forum.
- **Chat** (`retro` news du 31/12/2026) : notre page et notre table `chat_lines`, hors de la limite de la boîte ; `guess` : 500 caractères
  par message, 300 messages gardés par conversation.
- **Alambics** (`retro` même news, sans chiffres) : `guess` : quantités, livres, 1, 2 et 3 fioles. La recette de l'alcool demande l'alambic en
  tôle, comme sur le wiki.
- **Recettes** (`retro` `fabrication.html`, niveau 14) : 33 numéros, 7 listes d'ingrédients, 1 lot, titres et ordre des rubriques.

### Tir aux lapins et classements (version 1.17)

- **Tir aux lapins** (`retro` `extras.html`, `classement_semaine_lapin.html`, `historique_lapin.html` ; `wiki` `Tir au lapin.wiki` et son écran titre) :
  une partie par jour, 60 s, 50 silex, bonus et malus de la V2, lots de la semaine. `guess` : taille, vitesse, fréquence et points des cibles,
  multiplicateur (+10 % par coup d'affilée, jusqu'à x2), partie remise à zéro à l'heure des tickets.
- Le SWF n'est pas repris. Le serveur tire les cibles et rejoue les tirs ; une partie envoyée plus vite que l'horloge ne compte pas.
- **Classements** (table `contest_scores`) : lapins, trophée 650km, Halloween. `guess` : leur affichage dans les mini-jeux et les lots du podium des
  deux concours annuels (d'après `forum` 30237 et 58674), en plus des paliers par distance ou par points ; il faut avoir atteint le
  premier palier pour y avoir droit.
- Les joueurs des captures du rétro ne sont pas repris : seuls les comptes du serveur sont classés.

### Météo, PhilouZ, ruines (version 1.16)

- **Météo** (`wiki` `Météo.wiki`, `forum` 18034 et 46409) : un temps par jour de jeu, le même pour tous ; mécanique de la V1, retirée de la V2 et du
  rétro, qui montre toujours la même image. `guess` : les fréquences, les risques (8 à 20 % hors du campement, 40 % de ce risque au campement
  moins la « résistance aux maladies », moins la médecine et les maîtrises du feu et de l'eau), la maladie de chaque temps (bronchite pour la
  tornade : `forum` 11077), l'épargne des deux premiers niveaux, l'image de la tempête (celle de la pluie).
- **Défi de PhilouZ** (`wiki`, `forum` 42243 et 58674) : lettre trouvée en ramassant des citrouilles, un combat par lettre, dans une grotte, fantôme de
  300 points de vie. `guess` : 10 % de chance par récolte, attaque 80 à 300, 5 % d'énergie, dix citrouilles parfaites.
- **Issues des ruines** (`wiki`) : voir `extract-log.md` pour les dernières non reprises. `guess` : « arme des anciens » = arc des anciens, épée ou hache
  de cérémonie ; « parchemin » sans précision = une page du journal de bord ; « cristal de la tenue de l'élu » = une pièce de la tenue ; flèches de
  Cupidon, seulement nommées par les pages, attaque 14 ; livre de chimie du gros livre violet.
- Non repris : le trou dans le plafond (événement de mars 2010, sans effet connu), les salles absentes des plans.

### Les appâts (version 1.15)

- **Plonger admirer les coraux** (`wiki`, 1.15.2) : recherche d'artefact sur la barrière de corail ; énergie, message et chance, ceux du lac souterrain : `guess`.
- **News** (1.15.1) : la page reste ouverte pendant le coma (`guess`, non relevé sur le rétro).
- **Treize appâts** (`wiki`, `Appâts.wiki`) : recettes par lots de trois, débloquées par les livres de zoologie 1 à 7 ; ils s'emploient par « Appâter » sur
  les terrains de la fiche de chaque animal (`bait`, `bait_places` dans `animals.yaml`), et l'animal vient à coup sûr (`forum` 33427), quelle que
  soit l'arme (`forum` 32213). Quand l'appât et la fiche d'un animal se contredisent (varan venimeux), la fiche de l'animal l'emporte.
- `guess` : une action par appât possédé, énergie de la chasse, animal tiré à parts égales, appât perdu même si l'animal s'échappe.
- Les appâts gagnés dans les ruines et au Temple des devs, ignorés jusqu'ici, sont repris. L'ours blanc n'a pas d'appât (`wiki`).

### Le trophée 650km (version 1.14)

- **Course de radeaux** (`wiki`, `forum` 30237) : plan chez Haka (énergie à 100 %), radeau, voiles fleur (5 % d'énergie) et pirate (15 %), moteur la
  deuxième semaine, un bidon pour 10 courses, homme sombre le 28 juillet (100 points contre 300 km). Du 15 au 29 juillet.
- `guess` : ingrédients, distances par course, prix des voiles, de l'engrenage et des bidons. Les lots allaient aux 2 000 premiers du
  classement ; ici ils vont à la distance (3 000, 10 000, 30 000 et 100 000 km). Les lots réels ne sont pas repris.
- **Ginette et Roger** (`wiki`) : les défis de Melanah ne sont proposés qu'à qui possède les objets (`offered`), et « vous perdez… » les retire.
- **Issues des ruines** : autres noms et fautes des pages (`ruinAliases`), « 1 vêtement de pirate », « 50 ressources minérales » tirés au hasard dans leur
  famille (`any`), « -20 tissus » retiré de l'inventaire, usure d'une seule pièce, solidité rendue. Une perte donnée en fourchette
  prend son milieu : `guess`. Ce qui reste illisible est dans `extract-log.md`.
- Avec cette version, toutes les pages de quêtes du wiki ont leur équivalent dans le jeu.

### Le Temple des devs (version 1.13)

- **Plan** (`wiki`) : relevé sur `Plan_du_temple_des_dévotions_complet.jpg` (`internal/extract/ruins/namoha.txt`). Les flèches colorées qui se
  partagent mènent à l'une ou l'autre case, au hasard à chaque passage ; F4, absente du dessin, est au centre de E7 : `guess`.
- **Salles** (`wiki`, `Salle du Temple des devs.wiki`) : 33 salles, leurs coûts, récompenses et sanctions, l'énigme dont la réponse est dans le
  code source de la page, la fontaine et ses niveaux.
- **Entrée** (`wiki`) : 30 % d'énergie, tous les jours, 20 % rendus à la pancarte. La boue était retirée par tous les joueurs ensemble ;
  ici chacun dégage son entrée, 200 kilos, 10 % d'énergie pour 10 à 30 kilos : `guess`.
- **Méchant loup-garou** (`wiki`) : la quête entière. Une chance sur deux au dernier combat et quête faite une seule fois : `guess`. Le wiki annonce
  185 points de développement, ses étapes en donnent 156 : ce sont les étapes qui comptent.
- **Les chicots à Toutou** (`wiki`) : le dentier humide se fabrique ; son effet n'est écrit nulle part.
- **Usure de l'équipement** : les sanctions « -N points de solidité à tout l'équipement » des ruines des cinq autres îles sont maintenant
  appliquées, ainsi que quelques noms d'objets mal lus (bouteille d'alcool, marteaux, peaux argentées).

### Halloween et le chasseur (version 1.12)

- **La grande fête d'Halloween !** (`wiki`) : fantômes à la place de l'ours brun, du loup et de l'aigle, outils à citrouilles (solidité
  5, 10, 15), lots, points et prix cumulables du `wiki`. `guess` : du 31 octobre au 14 novembre (le concours a eu lieu le 14 novembre
  2008, en 14 heures), un fantôme sur deux rencontres, 5 % d'énergie, parts de 75, 20 et 5 %, prix en boutique. Les prix tombent à la
  fin, puis les citrouilles disparaissent. Le costume du premier au classement n'est pas repris.
- **Un chasseur sachant chasser** (`wiki`) : PhilouZ, sans arme ni chaussures, récompense selon l'heure. Ordre des heures, énergie et
  dates (17 au 30 juin, d'après `forum` 31016) : `guess`.

### Trois quêtes du wiki (version 1.11)

- **Dates** : la chimère et le trésor de Brigand étaient temporaires (la case ruine relevée sur le rétro ne montre pas leurs actions). Chimère : du 27 mai
  au 16 juin, à finir après si elle est commencée (`forum` 30237). Brigand : du 14 au 20 mars (`guess`, `forum` 29833).
- **La chimère d'os** (`wiki`) : pavé et corne aux ruines, six bêtes blanches (fiches du `wiki`), chimère au campement, armure en os.
  Une chasse sur quatre rencontre la bête, et ses blessures restent d'un combat à l'autre : `guess`. Le python, sur les sources où
  l'on ne chasse pas, attaque à l'arrivée.
- **La quête de l'élu légendaire** (`wiki`) : un vêtement de l'élu ou l'ocarina (tenue entière portée), puis les 30 notes de la harpe.
  Le plan d'Inaho n'a pas de salle de l'ocarina : la harpe est dans la salle de l'élu (`guess`).
- **Le trésor de Brigand le bon Jean** (`wiki`) : parchemin, mât, cale. Cinq fouilles de la cale et chances égales : `guess`.

### Le mariage d'Hina (version 1.10)

- **Le mariage d'Hina** (`wiki` ; `forum` 42905) : du 17 au 30 septembre, le sac chez Haka, 80 à 120 papillons par capture, à Melanah
  jusqu'à midi puis à Mokona, et les récompenses cumulées. Retour chaque année : `guess`. Énergie : 5 % (`forum`).
- **Filet et grand sac à papillons** : en boutique pendant ces dates, prix `guess`. Le filet va jusqu'à 500 (`wiki`) ; le `forum` dit 50.
- Non repris : le concours entre joueurs.
- **La cuisine de Haka** (`forum` 29833, prix aussi au `wiki`) : menu, burger, soda et frites contre des boîtes d'asticots, du 14 au 17 mars
  (dates chaque année et 100 points d'aventure de la surprise : `guess`).
- **Week-end criage** (`wiki`) : la chance de trouver un survivant de passage est doublée.

### L'homme en noir et les papillons (version 1.9)

- **L'homme en noir** (`wiki`, Salles des ruines ; textes `forum` 45978) : derrière la porte bleue, ses 33 trocs en quatre catégories.
  Un troc par visite, et des lots à chances égales : `guess`.
- **Quête des papillons** (`wiki`) à Mokona : le sac (10 ficelles, 200 tissus), la capture, le lâcher, les lettres et l'énigme. Un deuxième
  sac fait parler l'homme en noir (`forum`). La salle du lâcher de papillons s'ouvre enfin.
- **Gratte-algues** (`wiki`, `forum` 22701 et 45440) : à fabriquer, algues doublées pendant 3 jours. Le parfait : ×5 pendant 30 jours (le
  `wiki` dit aussi « +500 % »), en boutique ; prix `guess`.
- **Argile et algues** profitent de Maîtrise de la terre, Maîtrise de la nature et Symbiose (`forum` 22701).

### Le printemps et la solidité du camp (version 1.8)

- **L'hirondelle fait le printemps** (`forum` 30237) : du 20 au 31 mars, l'hirondelle des grottes, son nid au campement, et une
  offrande de plantes qui triple les récoltes pendant 2 heures, autant de fois qu'on veut. Matériaux du nid : `guess`.
- **Poisson d'avril** (`forum` 30237, 45440, 51037) : à attraper sur les côtes du 1er au 5 avril. Il n'est plus vendu en boutique. Une
  prise par jour : `guess`.
- **Souvenir du printemps** : récoltes triplées pendant 2 heures (`forum` 47981), et non quadruplées.
- **Bivouac, Construction, Architecture, Logistique** (`forum` 42408) : solidité en plus pour les constructions à venir, +1 % par point
  (`guess`). Aucune source ne montre d'usure du campement dans la V2.
- **Maîtrise de la nature** aide enfin les trois autres maîtrises (`retro`) ; dosage `guess`.

### Événements complétés et cadeaux de saison (version 1.7)

- Neuf événements du `wiki` manquaient : week-end de folie, petits niveaux (vêtements en tissu à moitié prix ; frondes, sagaies et
  collets à une unité), fruit autorisé, « L'aventure… », criage, pêche ×3, marée haute, pêche miraculeuse, bains ×3 et ×6.
- Effets ajoutés aux événements déjà là : pêche ×2, viande ×10 aux pièges, douches à moitié prix, outils trouvables sur le crash.
- `guess` : 10 % de chances en plus de trouver un objet d'événement ; 2 points d'aventure pour les animaux qui n'en donnent pas.
- **Cadeaux de saison** (`wiki`) : Saint Valentin, castor aux longues dents, souvenir du printemps, poisson d'avril. En vente quelques
  jours par an ; dates et prix `guess`. Durée du souvenir du printemps : 2 heures, `guess`.
- Toujours absents : l'armure avalée par un animal marin, les baisses définitives de coûts de 2008.

### Objets rares et usure des outils (version 1.6)

- **Chariot vide** (`forum` 45440, 45560) : charge tout le campement (60 énergie) et le réinstalle ailleurs (60 énergie). Haka le
  troque contre 10 000 points d'aventure.
- **Clé magique** (`forum` 47769) : ouvre un coffre sur l'épave pirate ou la vieille épave. Trésors cités par l'annonce, chances `guess`.
- **Trèfle à quatre feuilles** (`forum` 45440) : -15 % de ressources pour l'objectif en cours, une fois par niveau (`guess`).
- **Compteur kilométrique portatif** (`forum` 45440) : déplacements à 1 % d'énergie pendant 3 jours.
- **Cristaux luminescents** (`wiki`, `forum` 46899) : 5 opales, 5 quartz et 5 lapis-lazuli en donnent 5, avec le livre de minéralogie 4 ou
  le **cube philosophal**. Remplace notre recette devinée.
- **Hache de bûcheron et pioche de mineur** (`wiki`) : 10 jours, comptés à partir de la première utilisation (`guess`).
- Prix en boutique (points fictifs) : `guess`.

### Feu de camp et élevages (version 1.5)

- **Feu de camp** (`wiki`, `forum` 41550) : 30 bois pour l'allumer, 10 pour l'entretenir, protège feu obligatoire. Une torche
  donne 5 heures sans bois. Durée `guess`, calée sur des relevés de joueurs (`forum`, 32533) : 10 h par niveau du protège feu,
  plus 1 h par point de Maîtrise du feu et de Symbiose.
- La page campement affiche la durée du feu et la **résistance aux maladies** (`wiki`), sans effet en jeu, comme dans la V2.
- **Bassin de pisciculture** (`forum` 41550) : une pêche par jour, avec une épuisette ; le double avec le bassin à bac. Le bonus du
  Secret du pêcheur est dosé en `guess`.
- **Arbuste à guarana** (`wiki`) : deux graines par jour et par arbuste.
- **Omelette** (`wiki`, `forum` 41324) : l'œuf demande un feu allumé, change d'aspect à chaque étape et peut rater (10 %, `guess`). Le
  **petit dino** rapporte 20 à 150 viandes par jour et peut s'enfuir (5 % par chasse, `guess`).

### Plantes et minerais (version 1.4)

- **Chercher des minéraux** et **Ramasser du sable à vert** trouvent enfin quelque chose (`wiki`, Ressources minérales) : il faut la
  pioche de mineur ou le tamis, et le livre de minéralogie de chaque minerai, sur ses terrains. Sans eux, le message du rétro.
- Nouvelles actions du `wiki` : **Cueillir des plantes** (les plantes de chaque terrain), **Chercher de l'argile** (marais, tamis),
  **Claquer du talon** (bottes à talons creux). Quantité « normale » ; tirage à parts égales entre les ressources possibles : `guess`.
- `guess` : « Cueillir des plantes » n'apparaît qu'avec un livre d'herbologie. Le rétro ne l'a jamais montrée au joueur de niveau 12.
- **Fouiller les lieux** et **Plonger dans le lac souterrain** cherchent des artefacts (`forum`, 42408), chance `guess`.
- **Culture** augmente la récolte du champ ; dosage `guess`, comme les autres maîtrises.
