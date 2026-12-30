# Journal des versions

Chaque section devient la page de sa [release](../../releases) (`.github/workflows/release.yml`). Le détail des sources et des
valeurs estimées est dans [`data/CHANGES.md`](data/CHANGES.md) et [`docs/fidelity.md`](docs/fidelity.md).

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
