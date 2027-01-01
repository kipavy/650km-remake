# Journal des versions

Chaque section devient la page de sa [release](../../releases) (`.github/workflows/release.yml`). Le détail des sources et des
valeurs estimées est dans [`data/CHANGES.md`](data/CHANGES.md) et [`docs/fidelity.md`](docs/fidelity.md).

## v1.19.2

- **Interface moderne aux mesures du rétro** : largeurs, couleurs, tailles de texte et arrondis relevés sur son interface 2027 ; la feuille de
  style reste la nôtre. Menu du haut repliable, encart des favoris (5 au maximum), étiquettes d'attaque et de défense.
- **Équiper le meilleur** : « Meilleure attaque » et « Meilleure défense » choisissent les pièces dans l'inventaire.

## v1.19.1

- **Interface moderne redessinée** : la première version avait perdu l'allure du jeu. Retour des bambous, de l'horloge, de la mini-carte, des icônes
  et des silhouettes d'équipement ; même disposition que l'interface 2027 du rétro, avec notre propre code et sans ses encarts.
- Fabrication : tri par nom ou par quantité possible, ingrédients en étiquettes. Bibliothèque : un meuble en bois. Repas : boutons − et +.

## v1.19.0

- **Interface moderne, au choix** dans les Options ; celle de 2009 reste par défaut. L'idée vient de la nouvelle interface du rétro officiel, le
  dessin et le code sont propres au remake.
  - Page de jeu en cartes : les huit cases voisines se touchent pour s'y déplacer, jauges, équipement, actions, journal des dernières actions,
    objectifs, « Repas conseillé ». Au clavier : flèches pour bouger, 1 à 9 pour agir.
  - Fabrication : toutes les recettes connues sur une page, recherche par objet ou ingrédient, catégories, favoris, « Fabricable maintenant ».
  - Bibliothèque par séries, livres manquants en pâle ; équipement avec la solidité de chaque pièce.
  - Téléphone : menu déroulant et barre de raccourcis en bas.
- Les autres pages (campement, trocs, messagerie, mini-jeux, ruines…) gardent leur contenu d'origine dans le nouveau cadre.

## v1.18.0

Les nouveautés de jeu du rétro officiel du 31 décembre 2026.

- **La boutique de Haka** : une page pour composer sa commande et tout échanger d'un coup. Les seize articles permanents, leurs prix et les six
  trésors de la semaine sont ceux du rétro. Une pièce rare de chaque par survivant et par semaine, renouvelées le lundi.
- **Le chat entre amis** : bulles, heure, crochet vert à la lecture. La messagerie garde les messages automatiques et les anciens courriers.
- **Les alambics en fer et en cuivre** : chacun a son moût et sa marmite ; l'action « Fabriquer de l'alcool » dit ce qu'elle consomme et ce qui
  manque. La marmite, la plaque et l'alambic en cuivre se fabriquent.
- **Recettes vérifiées** : 43 recettes comparées à la page Fabrication du rétro, huit corrigées (boomerang en os, machette à bois, bêche,
  casserole en tôle, fil de fer, plaque en tôle, fosse à ours, pointe en tôle).

Estimé, faute de relevé : les pièces rares des autres semaines (à 1000 points, comme toutes celles vues), les quantités des recettes en fer et en
cuivre et le nombre de fioles des alambics (1, 2 et 3).

## v1.17.0

- **Le tir aux lapins** est de retour dans les mini-jeux : une partie de 60 secondes par jour, 50 silex, lapins roses, bleus ou au pseudo d'un
  autre survivant, pigeons messagers. Les dix meilleurs de la semaine reçoivent les lots du rétro le lundi.
- **De vrais classements** entre les survivants du serveur : semaine en cours, historique et meilleurs chasseurs de tous les temps. Le trophée
  650km et Halloween ont aussi le leur pendant leur saison, avec un lot de plus pour les trois premiers.

Le jeu d'origine était en Flash et n'a pas été copié : celui-ci est redessiné d'après ses règles. Vitesses, tailles et points des cibles, et lots
des podiums de juillet et d'Halloween, sont estimés. Le serveur rejoue chaque tir pour calculer le score.

## v1.16.0

- **La météo change chaque jour** : beau temps, pluie, sécheresse, mousson, tempête ou tornade, la même sur tout l'archipel. Quand il fait
  mauvais, vous pouvez tomber malade ; un bon campement et un feu allumé protègent. C'est une mécanique de la première version du jeu, absente du
  rétro actuel : `weather.disease_factor: 0` dans `config.yaml` la rend purement décorative.
- **Le défi de PhilouZ** : pendant Halloween, une lettre peut se glisser dans vos citrouilles. Le fantôme de PhilouZ vous attend alors dans une
  grotte. Les appâts attirent eux aussi les fantômes.
- **Ruines** : presque toutes les récompenses et sanctions encore ignorées sont reprises (parchemins du journal de bord, artefacts, vêtements de
  l'élu, paris de la salle des dés, survie avec un seul point de santé, maladie écourtée...).

Estimé, faute de relevé : la fréquence des temps, le risque et la maladie de chacun, la chance de trouver une lettre et le butin du fantôme.

## v1.15.2

- **Plonger admirer les coraux** : l'action de la barrière de corail est de retour, avec une chance d'y trouver un artefact.

## v1.15.1

- **News** : la page reste lisible pendant le coma (elle renvoyait vers la page du coma).

## v1.15.0

- **Les appâts** : treize appâts à fabriquer par lots de trois avec les livres de zoologie, et l'action « Appâter » qui attire à coup sûr un des
  animaux visés, sur les terrains de sa fiche. Les ruines et le Temple des devs en donnent aussi.

Estimé, faute de relevé : l'énergie de l'action et le tirage à parts égales entre les animaux possibles.

## v1.14.0

- **Le trophée 650km**, du 15 au 29 juillet : plan chez Haka, radeau, voiles, moteur et homme sombre. Plus vous naviguez, plus le lot est beau.
- **Mais où est passée Ginette ?** : la quête était impossible à finir (saucisson introuvable, objets donnés au lieu d'être perdus). Elle fonctionne.
- **Ruines** : beaucoup de récompenses et de sanctions du wiki, ignorées jusqu'ici à cause de leur orthographe, sont reprises (cristaux bleus,
  souffre, livres, vêtements de pirate ou de conquistador, ressources perdues, usure ou renfort d'une seule pièce).
- Toutes les pages de quêtes du wiki ont maintenant leur équivalent dans le jeu.

Estimé, faute de relevé : les ingrédients du radeau et du moteur, les distances, les prix et les paliers des lots.

## v1.13.0

- **Le Temple des devs** ouvre sur Namoha (E3) : dégagez la boue, puis explorez 81 cases et 33 salles inédites, tous les jours de la semaine.
- **Méchant loup-garou** : la grande quête du temple, du Survivant à la dent de loup-garou.
- **Points de développement** : à gagner dans le temple et à jeter dans la fontaine des devs.
- **Les chicots à Toutou** : le dentier humide se fabrique.
- **Ruines** : les sanctions qui abîment l'équipement sont maintenant appliquées sur toutes les îles.

Estimé, faute de relevé : la quantité de boue (chacun dégage son entrée), les portes qui changent de destination et le duel final.

## v1.12.0

- **La grande fête d'Halloween !**, du 31 octobre au 14 novembre : chassez les fantômes, ramassez des citrouilles et cumulez les prix.
- **Un chasseur sachant chasser**, du 17 au 30 juin : affrontez PhilouZ aux ruines, sans arme ni chaussures.

Estimé, faute de relevé : les dates, la fréquence des fantômes, la part de chaque citrouille et les prix en boutique.

## v1.11.0

- **La chimère d'os**, du 27 mai au 16 juin : retirez le pavé des ruines, affrontez six bêtes blanches et reconstituez la chimère pour une armure en os.
- **La quête de l'élu légendaire** : dans les ruines d'Inaho, enfilez la tenue de l'élu, prenez l'ocarina et jouez la bonne mélodie.
- **Le trésor de Brigand le bon Jean**, du 14 au 20 mars : un parchemin, un mât à fouiller et une cale pleine de surprises.

Estimé, faute de relevé : la chance de croiser les bêtes, les dates de Brigand, le nombre de fouilles de la cale et la place de la harpe.

## v1.10.0

- **Le mariage d'Hina** : du 17 au 30 septembre, Haka vous confie un sac et vous demande des papillons sauvages. Plus vous en apportez,
  plus il vous récompense, jusqu'à la tenue de l'élu.
- **La cuisine de Haka** : du 14 au 17 mars, un menu avec surprise, un burger, un soda ou des frites contre des boîtes d'asticots.
- **Filet et grand sac à papillons** : en boutique pendant la fête.
- **Week-end criage** : deux fois plus de chances de trouver un survivant de passage.

Estimé, faute de relevé : le retour de la fête chaque année et les prix (toujours fictifs).

## v1.9.0

- **L'homme en noir** : derrière la porte bleue des ruines, il échange enfin vos objets, avec 33 trocs en quatre catégories.
- **Quête des papillons** à Mokona : fabriquez un sac, capturez les papillons, suivez votre instinct et répondez à l'énigme.
- **Gratte-algues** : à fabriquer pour doubler la récolte d'algues gluantes ; la version parfaite est en boutique.
- **Argile et algues gluantes** profitent maintenant de vos aptitudes.

Estimé, faute de relevé : un troc par visite, les chances de chaque lot et le prix (fictif) du gratte-algues parfait.

## v1.8.0

- **L'hirondelle fait le printemps** : la quête du 20 au 31 mars est de retour. Soignez l'hirondelle, bâtissez son nid, et ses
  bénédictions tripleront vos récoltes.
- **Poisson d'avril** : il s'attrape sur les côtes du 1er au 5 avril, au lieu d'être vendu en boutique.
- **Solidité du campement** : Bivouac, Construction, Architecture et Logistique renforcent vos prochaines constructions.
- **Maîtrise de la nature** aide enfin les maîtrises du feu, de la terre et de l'eau.
- **Correction** : le souvenir du printemps triple les récoltes, il ne les quadruple plus.

Estimé, faute de relevé : les matériaux du nid et le dosage de ces aptitudes.

## v1.7.0

- **Neuf événements de plus** : vêtements en tissu à moitié prix, pêche triplée, marée haute, pêche miraculeuse, objets rares à
  trouver sur les sites de crash, points d'aventure sur tous les animaux...
- **Événements complétés** : pêche doublée, pièges dix fois plus généreux, douches à moitié prix, outils trouvables sur le crash.
- **Cadeaux de saison** en boutique, quelques jours par an : cadeau de la Saint Valentin, castor aux longues dents, souvenir du
  printemps et poisson d'avril.

Estimé, faute de relevé : les chances de trouver les objets d'événement, les dates de vente et les prix (toujours fictifs).

## v1.6.0

- **Déménager** : le chariot vide emporte tout votre campement pour l'installer sur une autre case. En boutique, ou chez Haka
  contre 10 000 points d'aventure.
- **Clé magique** : elle ouvre un coffre au trésor sur l'épave pirate ou la vieille épave.
- **Trèfle à quatre feuilles** : 15 % de ressources en moins pour l'objectif en cours.
- **Compteur kilométrique portatif** : trois jours de déplacements à 1 % d'énergie.
- **Cristaux luminescents** : la vraie recette (5 opales, 5 quartz, 5 lapis-lazuli pour 5 cristaux), avec le livre de minéralogie 4 ou
  le cube philosophal.
- **Changement** : la hache de bûcheron et la pioche de mineur s'usent en 10 jours, à partir de leur première utilisation.

Estimé, faute de relevé : le contenu exact des coffres et les prix en boutique (toujours en points fictifs).

## v1.5.0

- **Feu de camp** : avec un protège feu, allumez-le (30 bois) et entretenez-le (10 bois). Une torche donne 5 heures sans bois.
- **Petit dino** : l'œuf géant se réchauffe au coin du feu, change d'aspect et peut rater. Une fois grand, le petit dino chasse
  pour vous chaque jour (20 à 150 viandes)... jusqu'au jour où il s'enfuit.
- **Bassin de pisciculture** : une pêche par jour avec une épuisette, le double avec le bassin à bac.
- **Arbuste à guarana** : il donne enfin ses deux graines par jour.
- La page campement affiche la durée du feu et la résistance aux maladies.

Une partie de « Omelette » déjà commencée continue là où elle en était. Estimé, faute de relevé : la durée du feu, les risques
de rater l'œuf et de voir partir le dino.

## v1.4.0

- **Minerais** : avec une pioche de mineur et les livres de minéralogie, « Chercher des minéraux » donne les minerais de chaque
  terrain. Le sable à vert demande un tamis. Jusqu'ici, ces recherches ne trouvaient jamais rien.
- **Plantes** : « Cueillir des plantes » apparaît avec un livre d'herbologie, et chaque terrain a les siennes.
- **Argile et cristaux luminescents** : « Chercher de l'argile » et « Claquer du talon », comme dans le jeu d'origine.
- **Artefacts** : on en trouve aussi en fouillant une ruine de l'île ou en plongeant dans le lac souterrain.
- **Culture** augmente la récolte du champ.

Estimé, faute de relevé : la condition pour cueillir des plantes, les chances de chaque ressource, le dosage de Culture.

## v1.3.0

- **Artefacts** : 28 artefacts du jeu d'origine sont là, avec leurs effets de l'aide officielle. Appeaux, boussole et crécelle pour la
  chasse, asticots pour la pêche, loupe, savon, longue vue, kit de couture et pierre d'affûtage pour réparer, armoire normande...
- **Trouvailles** : on les trouve en marchant ou avec « Rechercher un objet civilisé », qui ne donnait jamais rien.
- **Retrouvés avec eux** : 11 recettes, 4 échanges de Zack, des cadeaux de Nowel et une centaine de butins des ruines.
- **Aptitudes** : Recherche, Premiers soins, Maîtrise du feu et Logistique ont enfin un effet.

Estimé, faute de relevé : les chances de trouver un artefact, et le dosage de Maîtrise du feu et de Logistique.

## v1.2.0

- **La traque du sanglier furieux** : sa meute (loup, ours, panthère, tigre furieux) se bat bête après bête. Chacune garde ses
  blessures d'un combat à l'autre, et le sanglier ne vient qu'à la fin. Plus de points d'aventure, et le butin de chaque bête.
- **Venin et anti venin** : deux salles des ruines peuvent empoisonner ; quatre remèdes dans les livres d'herbologie.
- **Corrigé** : quinze issues des salles des ruines annonçaient une maladie sans la donner.

Estimé, faute de relevé : les points d'aventure des bêtes furieuses et les recettes des anti venin.

**Mise à jour d'une instance** : dans `config.yaml`, ajouter `venin` à `disease.not_random`.

## v1.1.0

- **Parrainage** : nouvelle page du menu, d'après celle du rétro. Chaque joueur a un lien à envoyer. Son filleul franchit quatre
  étapes (niveau et journées sur la montagne), qui rapportent des récompenses aux deux et des points au parrain : une boîte de thé
  tous les 10 points, quatre titres, deux épées.
- Le lien ne remplace pas le code d'invitation : le serveur reste fermé.
- **Trocs** : on envoie de nouveau 2 propositions par jour au plus, comme sur le rétro ; la limite de 4 vaut pour les trocs conclus.
- Pas de troc entre parrain et filleul pendant 14 jours.
- Non repris du rétro : tout ce qui touche au mécénat en argent réel, la confirmation du courriel, les avatars.

## v1.0.0

Première version stable : le remake fidèle de 650km, avec les mises à jour que le jeu rétro officiel a reçues jusqu'au 30/12/2026.

- **Coma** : au réveil, l'énergie d'avant le coma plus la récupération (30 % au moins), et 20 % pour les autres jauges.
- **Nouvelle journée à 1 h** (heure de Paris) pour la montagne, les tickets, les actions quotidiennes et les trocs.
- **Trocs** : ouverts au niveau 10, trois jours après l'arrivée, 4 par jour.
- **Objectifs** : au-delà du niveau 9, quantités calées sur celles relevées sur le rétro. Le niveau 7 demande 3 amis.
- **Fabrication** : billes de plomb et munitions du pistolet, cristaux luminescents, remèdes anti poison, lance Razorback, outils de
  jardinage avec le manuel de survie 7.
- **Page News** du jeu, et montagne de la fidélité (ajoutée le 13/12).

Estimé, faute de relevé : les recettes des cristaux, des anti poison, des munitions et de la lance Razorback, les quantités des
outils de jardinage, les statistiques de la lance. Non repris : anti venin, meute du sanglier furieux, gains de PA des bêtes
furieuses.

**Mise à jour d'une instance** : dans `config.yaml`, mettre `coma.wake_vitals` à 20 et ajouter `coma.wake_energy: 30`.
