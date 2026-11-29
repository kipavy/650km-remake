# Valeurs `guess` confrontées au forum complet

Date : 2026-11-29. Cible : V2 (08/2007 → 2019). Corpus : `sources/forum/` en entier (2 607 sujets, 133 797 messages), après la recherche partielle du 27/11 (`docs/research/2026-11-27-mecaniques.md`, appelée « recherche §n » ci-dessous).

## Méthode et conventions

- Conventions de la recherche du 27/11 :
  - `forum:<topic>.<N>` = message `--- #N` de `sources/forum/<topic>.txt` ; la date est celle du message.
  - Confiance : **sûr** (dev/admin ou aide officielle, sans contradiction), **probable** (aide communautaire ou plusieurs joueurs concordants, ou un relevé chiffré précis), **hypothèse** (indice isolé ou déduit).
- Méthode :
  - Messages découpés en JSON, puis grep par mot-clé, d'abord sur les auteurs officiels (Angelstar, PhilouZ, Marsue, Mohicane, Krisx, El Pompistador, Le Vieux Sage…), puis sur tout le forum. Les messages retenus ont été lus en entier.
  - Rien n'est déduit sans source. Une valeur seulement compatible avec une source reste `guess` et figure dans « Indices non tranchants ».
- Rappel de chronologie utile (nouveau) : jusqu'à début 2008, une action V2 coûtait **10 %** et un déplacement **5 %**. Angelstar, `forum:21077.0` (19/12/2007) : « Chaque déplacement vous fatigue de 2% au lieu de 5% habituellement, Chaque action vous fatigue de 5% au lieu de 10% habituellement ». La baisse est devenue définitive ensuite (« avant que les coûts d'énergie soient divisés par 2 », `forum:43668.68`, 02/10/2008). Tout relevé de coût antérieur à 2008 est donc à diviser par 2.

## Résumé

| Clé | Remake | Trouvé | Confiance |
|---|---|---|---|
| `ruins.entry_energy` | 60 | **60** (et ≥ 60 % requis) | sûr |
| `decay.faim` / `soif` / `hygiene` | 2 / 1 / 1 | **1 / 1 / 2** | sûr (aide officielle 2007 et 2008) |
| `traps.place_energy` | 0 | **5** | probable |
| `craft_energy` | 0 | **0** | probable |
| `travel.energy` | 5 | **5** | probable |
| `gather.high` / `high_per_point` | randint(1,20) × 3 à 30 pts (3–60) | **15 à 60** à 30 pts (moyenne ≈ 36) | probable (formule : hypothèse) |
| `disease.health_sensitive_actions` | eau fraîche, eau de source | **+ se baigner en eau vive, récolter des champignons** | probable |
| `disease.full_health_factor` | 0,2 | **0** (aucun risque en pleine santé) | probable |
| `data/diseases.yaml` `severity` (12 maladies) | 4 erreurs | voir §6 | sûr (Vieux Sage) |
| `data/diseases.yaml` `duration_hours` angine, poison léger | 25, 8 | **24, 48** | probable |
| `data/actions.yaml` `se_baigner_en_eau_vive` (source) | 5–20 | **≈ 10–40** | probable |
| `traps.yield_max.petit_filet_de_peche` | 10 | **≈ 10** (relevés 3–13) | probable |
| `traps.yield_max.grand_filet_de_peche` | 30 | **≈ 30** (relevés 11–30) | probable |
| `traps.yield_max.fosse_a_ours` | 30 | moyenne > 12/relève, compatible | probable (faible) |
| `nowel.season.until` | 01-05 | **01-05** (2008-2009) / 01-04 (2009-2010) | sûr |
| `nowel.season.from` | 12-15 | 17/12 (2008), 23/12 (2009), 04/12 (2010) : pas de date fixe | sûr (dates) |
| `events.micro_min_minutes` / `micro_max_minutes` | 15 / 120 | **5 min** à « plusieurs heures voire jours » | sûr |
| `events.weekend_chance` | 0,5 | ≈ 0,5 en 2009 ; ≈ 0,35 sur 2007-2010 | probable |
| `haka.offers_per_week` | 12 offres tirées chaque lundi | **pas de rotation hebdomadaire** : stock changé à la main, à intervalles irréguliers | probable |
| `ancients.offering_share` | 0,5 | **1** (l'offrande consomme tout l'objectif de l'Ancien) | probable |
| `data/tickets.yaml` `grattageRessource` | 11 ressources, 10–50, 60 % perdant | **5 ressources** (poisson, viande, bois, tissu, tôle), lots 10/50/100/200 | probable |
| `quests/mon_reve…` `algues_gluantes` | Karaho B7, 15 par action jusqu'à 150 | **Shaolan B7** (grotte), 150 au total | sûr |
| `quests/mon_reve…` `radeau_creux` | algues, pierre ponce, sève | **+ 1 Énorme fémur creux** (Inaho I9) | sûr |
| `quests/juan_sebastian…` `animal_bizarre` | donne l'anneau seul | crocodile cornu : butin complet, autres animaux possibles | sûr |
| `quests/juan_sebastian…` `lanterne` | assemblage au camp | assemblage dans Fabrication > Objets | sûr |
| `nowel` `faire_des_boules_de_neige` | 1–3 | **0–2** avec moufles normales | sûr |
| `nowel` `rentrer_de_l_ile_de_nowel` | gratuit | 2008 : gratuit au sapin ; 2009 : 150 poissons et 10 % | probable |

**Total : 40 valeurs tranchées (sûr ou probable).** Pour le décompte, les 12 gravités, les 2 durées et les 3 vitaux comptent chacun pour une valeur. `nowel.season.from` n'est pas compté : il n'y a pas de date fixe.

---

## 1. Énergie, ruines, coûts

### `ruins.entry_energy` = 60 (sûr, confirmé)

- La même phrase figure dans toutes les annonces officielles d'ouverture de 2007 à 2010 : « Pour y accéder, il est nécessaire d'avoir au minimum 60% d'énergie restante. L'entrée dans les ruines vous prendra en effet 60% de votre énergie, mais une fois à l'intérieur vous n'en perdez plus. »
  - Grimoire `forum:18034.20` (10/11/2007) et `forum:46409.20` (09/11/2008).
  - Lline (modo) `forum:42135.0` (02/09/2008).
  - YaPaDeSouci (staff) `forum:47725.0` (08/12/2008).
  - PhilouZ `forum:49803.0` (22/01/2009).
  - Marsue `forum:59828.0` (30/11/2009) et `forum:67062.0` (16/07/2010).
- Marsue (Admin), `forum:22701.275` (08/02/2013) : « Entrer dans les ruines dépensera 60% de votre énergie ».
- FAQ `forum:654.57` (23/04/2007) : « uniquement les 60% pour y entrer ».
- Les 40 % d'une FAQ de janvier 2008 étaient une coquille, corrigée en un jour : « Ca a changé, maintenant c'est marqué 60 % » (`forum:22700.26`, 04/01/2008).
- Aucune source forum ne donne 90 % (valeur du wiki).
- À ajouter : il faut **avoir** au moins 60 %, pas seulement les dépenser.

### `decay` : faim 1, soif 1, hygiène 2 par heure (sûr)

- Grimoire, Soliante (modo) `forum:18034.5` (10/11/2007), repris tel quel par Le Vieux Sage `forum:46409.5` (09/11/2008), page encore en ligne en 2017 : « De façon normale, votre naufragé perd 2 points d'hygiène, 1 point de soif et 1 point de faim par heure. »
- FAQ 2007 `forum:8686.26` (30/04/2007) : « Vous perdez automatiquement 2% d'hygiène par heure. »
- Le remake inverse faim et hygiène (faim 2, hygiène 1, d'après le wiki) : voir les contradictions.

### `traps.place_energy` = 5 (probable)

- Grimoire 2007 `forum:18034.7` (10/11/2007) et 2008 `forum:46409.7` (09/11/2008) : « La pose vous coûtera 5% d'énergie mais le relever ne vous coûtera rien. »
- Un joueur, pendant l'événement où les actions coûtaient 5 %, `forum:21077.66` (19/12/2007) : « Je viens d'en poser 1 sur chaque île et je n'ai utilisé que 5%. »
- Un autre joueur dit 10 % au même moment (`forum:21077.59`). Les deux sont compatibles avec un coût égal à celui d'une action, qui fait 5 % depuis 2008 et sur le rétro.
- Le « 0 » du wiki n'est confirmé par aucun message.

### `craft_energy` = 0 (probable, confirmé)

- Mac Gyver 9, `forum:43668.929` (02/03/2009) : « on a aussi des objectifs fabrication mais ils sont fait en 5 minutes sans dépenser d'énergie ».
- Aucun message ne cite de coût de fabrication.

### `travel.energy` = 5 (probable, confirmé)

- micfred, `forum:30237.703` (22/03/2008, trois jours après l'ouverture des dauphins) : « la case dauphin nous coute 5% d'energie ».

---

## 2. Ramassage

### `gather.high` et `gather.high_per_point` (probable pour la plage, hypothèse pour la formule)

- **Relevé principal** : Culass, `forum:17824.103` (09/11/2007), « avec 10 graines de guarana, 30 en bucheronnage et une hache ». Le week-end doublait « Couper du bois » (Angelstar, `forum:17824.0`), et toutes les valeurs relevées sont paires.
  - Les 50 valeurs vont de 30 à 120 (« 112 + 86 + 56 + 120 + 44 + 38 + 90 + 94 + 50 + 118 = 808 », etc.).
  - Divisées par 2 : **15 à 60, moyenne 36,3**.
  - Même sujet : « 78-82-94-92-120 avec 30 en bucheronnage et une hache » (`forum:17824.100`).
- Hors événement, à 30 points :
  - « je récolte 60 feuilles en un coup au maximum (et je descends jamais en dessous de 12) » (WarriorM, `forum:54118.6`, 21/05/2009 ; Scout et Bûcheronnage à 30).
  - « Bucheronnage MAX => 60 » (`forum:26475.117`, 08/02/2008).
  - « Je monte pas a plus de 60 avec le bucheronnage » (`forum:57250.14`, 23/04/2010).
- Excavation (indice) : « silex … avec une pioche de mineur => 34 par action » (`forum:24904.0`, 21/01/2008).
- Conclusion :
  - Le maximum de 60 à 30 points est confirmé.
  - Le minimum observé à 30 points est d'environ **12 à 15**. La formule actuelle, randint(1,20) × 3, donnerait souvent 3 à 12, ce que les 55 relevés ne montrent jamais.
  - Hypothèse compatible avec tous les relevés : `randint(points/2, 2 × points)`, soit 15 à 60 à 30 points, moyenne 37,5.
  - Les artefacts de ramassage ne s'appliquent pas (déjà sourcé : `forum:32859.1`, `forum:62616`).

### `gather.small` = [1, 5] (hypothèse, compatible)

- « normalement, avec des galets on ne ramasse pas plus de 5 pierres à la fois (ou quelque chose comme ça) » (titSarthoise, `forum:31016.470`, 03/06/2008).
- Un seul joueur, qui reste prudent : la valeur reste `guess`.

---

## 3. Maladies (config)

### `disease.health_sensitive_actions` : ajouter `se_baigner_en_eau_vive` et `recolter_des_champignons` (probable)

- Grimoire, `forum:46409.6` (09/11/2008) :
  - « l'eau de source peut-être parfois très fraiche et si vous n'êtes pas en pleine santé, vous risquez de tomber malade ! » ;
  - pour la baignade : « Attention à ne pas tomber malade, l'eau peut être parfois très fraîche ! ».
- Conseils du chapitre Maladies, `forum:46409.17` (09/11/2008) : « Eviter aussi de boire de l'eau trop fraiche, de vous baigner dans l'eau trop froide ou de ramasser des champignons sans être en pleine forme. »
- La condition « pas en pleine forme » vaut donc pour les quatre actions.

### `disease.full_health_factor` = 0 (probable)

- Le Grimoire formule le risque comme conditionnel : « si vous n'êtes pas en pleine santé, vous risquez » (`forum:46409.6`).
- Les maladies attrapées « à 100 % » en juin 2007 (`forum:7501`) étaient un bug de la bêta, clos par un admin (Mohicane, `forum:7501.9`, 07/06/2007).
- Le `0,2` actuel n'a pas de source.

### Non tranchés

- `hygiene_mid`, `hygiene_low`, `medicine_divisor`, `water_mastery_per_point` : aucun chiffre.
- `severity_weights` : les niveaux sont maintenant connus (§6), mais pas les poids du tirage.

---

## 4. Pièges et pêche

### Filets : `petit_filet_de_peche` ≈ 10, `grand_filet_de_peche` ≈ 30 (probable, confirmés)

- Relevés **sans** effet d'événement : l'événement ×3 du 07/03/2008 ne s'appliquait pas aux filets (« Quand j'ai vu que les filets n'avaient pas changé », `forum:28794.29`).
  - « J'ai 7 petits filets : j'ai récupéré : 5, 12, 3, 13, 9, 6, 9 / J'ai 2 grands filets : 23, 27 » (`forum:28794.20`, 07/03/2008).
  - « 11 et 19 poissons dans mes grands filets » (`forum:28794.23`).
  - « 9 et 11 poissons » (`forum:28794.24`).
- Pêche miraculeuse ×10 (Angelstar, `forum:22696.0`, « multipliée par 10 ») :
  - petit filet 100 à 150 (`forum:22696.66`, `.75`) ;
  - grand filet 180 à 300 (`forum:22696.71`, `.75`, `.76`).
  - Soit 10 à 15 et 18 à 30 hors événement, bonus d'aptitude compris.

### `fosse_a_ours` = 30 (probable faible, compatible)

- « elle rapporte sur 50 utilisations plus de 600 viandes » (`forum:33388.27`, 21/05/2008), soit plus de 12 par relève en moyenne.
- randint(1,30) donne une moyenne de 15,5 avant bonus.

### Non tranchés

- Collet : « Un collet suffit pour obtenir 6 viandes par jour » (`forum:10888.60`, 10/08/2007), ambigu (par relève ou par jour ?).
- `traps.first_collect`, `bonus_per_point` : aucune source.
- Pêche à la canne : seulement des indices (§9).

---

## 5. Événements, Nowel, Haka, Anciens, tickets

### `nowel.season` (sûr pour les dates)

- 2008 : « Du 17 décembre 2008 au 5 janvier 2009 » (PhilouZ, `forum:48087.0`, 17/12/2008). Fin confirmée par Marsue, `forum:47769.4` (05/01/2009) : « L'île de Nowel n'est donc dorénavant plus accessible ».
- 2009 : « 23/12/09 au 04/01/10 : Event / Ile de Nowel » (Marsue, `forum:53050.0`). Clôture par Angelstar, `forum:60290.197` (04/01/2010) : « voilà voilà, c'est fini ».
- 2010 : « Ouverture de l'ïle de Nowel! (04/12/2010) … durant tout le mois » (Marsue, `forum:69491.0`).
- `until` = 01-05 est sourcé (2008) ; `from` varie de 04/12 à 23/12 et 12-15 n'est qu'une moyenne.

### `events.micro_min_minutes` / `micro_max_minutes` (sûr)

- PhilouZ, news officielle `forum:25107.0` (24/01/2008) : « Ils apparaissent et disparaissent sans prévenir. Pouvant durer de 5 minutes à plusieurs heures voir jour ».
- Donc minimum 5 min (contre 15 dans le wiki) et un maximum bien au-delà de 120 min.

### `events.weekend_chance` (probable : comptage)

- Calendrier tenu par la modératrice Marsue, `forum:53050.0` (13/04/2009, mis à jour jusqu'en 03/2010) :
  - 11/2007 → 03/2008 : 17 week-ends sur 18 ont un « Event WE ».
  - 04/2008 → 01/2009 : 3 sur environ 40.
  - 02/2009 → 10/2009 : 19 sur 38 (**≈ 0,5**).
  - Sur l'ensemble 11/2007 → 03/2010 : environ 42 sur 122, soit **≈ 0,35**.
- Horaires : vendredi 12 h → lundi 12 h en 2007-2008 (`forum:17824.0`, `forum:21077.0`), puis vendredi 14 h → lundi 14 h en 2009-2010 (`forum:47769.28` : « du vendredi 15 à 14h au lundi 18 même heure »).

### `haka.offers_per_week` : pas de tirage hebdomadaire (probable)

- caCtus (modo), `forum:29303.0` (12/03/2008) : « le stock d'Haka varie, et ce dernier change parfois l'organisation de son étalage sans prévenir qui que ce soit ».
- Angelstar, `forum:64765.2` (25/05/2010) : « Haka offrira des objets différents et je suis sûr qu'à chaque changement certains d'entre vous ne seront pas satisfait ». Les prix sont fixés par lui, « principalement en fonction de la rareté ».
- `forum:64765.12` (09/08/2010) : « Fait longtemps que Haka a pas renouvelé son store ».
- Modèle V2 : catalogue fixe, changé à la main de loin en loin, et le même sur toutes les îles.

### `ancients.offering_share` = 1 (probable)

- Marsue (modo), `forum:57969.102` (29/09/2009, lendemain de l'add-on) : « De nouveaux objectifs apparaitront … Une fois réalisés tu pourras (toujours à la statue) lui faire l'offrande de ce que tu as récolté (tous les élements de tes objectifs disparaitront de ton inventaire) ».
- `forum:57969.110` : « oui les ressources sont données à la statue, elles disparaissent de l'inventaire ».
- L'Ancien donne un objectif **propre**, « à un niveau bas (nos objectifs ne sont pas en fonction de nos stocks) » (`forum:57969.109`). L'offrande retire 100 % de cet objectif, pas une part de l'objectif de niveau.
- Exemple : « Plus qu'une offrande de 4070 coquillages » (`forum:57969.954`, 23/11/2009).

### `data/tickets.yaml` `grattageRessource` (probable)

- Pool : « poisson, viande, bois, tissu et tôle, c'est déjà pas mal, jamais rien eu d'autre » (rapadonf, `forum:24981.2`, 23/01/2008). Même liste en 2010 : « Le coffre d'abondance donne 5 éléments... Tissu, bois, tôle, viande et poissons » (`forum:62380.1`, 11/03/2010).
- Quantités vues : 10 (`forum:72187.2`), 50 (`forum:16685.644`), 100 (`forum:69238.3`, `forum:24457.183`) et 200 (`forum:24981.4`, `.6`, `forum:28686.3`).
- Un ticket perdant n'est jamais rapporté pour ce jeu (« si je n'ai pas de chance avec le thé, j'en ai beaucoup plus avec le reste », `forum:24981.0`).
- Les poids restent `guess`.

### Nowel : `faire_des_boules_de_neige` (sûr) et `rentrer_de_l_ile_de_nowel` (probable)

- Boules de neige (news officielle, `forum:47769.3`, 17/12/2008) :
  - « Vous pourrez alors fabriquer jusqu'à 2 boules de neige par essai » ;
  - les moufles de luxe permettent « plus de boules par action avec un succès assuré » ;
  - « Chaque action pour fabriquer des boules baisse la solidité de 1 de ces moufles ».
  - Donc 0 à 2 avec des moufles normales.
- Retour de Nowel :
  - 2008 : gratuit au sapin. Marsue, `forum:48090.28` (20/12/2008) : « l'avantage avec Nowel, c'est que c'est magique, et la magie s'opère encore mieux au pied du sapin ».
  - 2009 : « J'en revient aux 10% d'energie pour le voyage de retour : Moi, on me demande 150 poissons pour rentrer » (joueuse, `forum:60290.108`, 25/12/2009).
  - L'aller coûtait aussi de l'énergie en 2009 : « à partir de maintenant, l'accès à l'île de nowel ne vous coûte plus d'energie! » (Angelstar, `forum:60290.157`, 29/12/2009).

---

## 6. Données : maladies (`data/diseases.yaml`)

- Source : Le Vieux Sage, « Les Maladies », `forum:42189.1` (03/09/2008), sûr.
- Cette capture est antérieure à une correction du 26/11/2008 (`forum:47981.7`) qui a remis la fièvre à « -5% hygiène » et ajouté « -1% faim » à l'angine. Les effets actuels du remake suivent ces corrections : ils ne changent pas. Seuls la gravité et les durées sont en cause.

| id | `severity` remake | Niveau (Vieux Sage) | Durée remake | Durée VS | Citation |
|---|---:|---:|---:|---:|---|
| abces | 1 | **2** | 12 | 12 | « Abcès Maladie de Niveau 2 \| Durée normale : 12h » |
| angine | 2 | 2 | 25 | **24** | « Angine Maladie de Niveau 2 \| Durée normale : 24h » |
| asthme | 3 | 3 | 12 | 12 | « Maladie de Niveau 3 \| Durée normale : 12h » |
| bronchite | 3 | 3 | 24 | 24 | « Maladie de Niveau 3 \| Durée normale : 24h » |
| diarrhee | 1 | 1 | 20 | 20 | « Maladie de Niveau 1 \| Durée normale : 20h » |
| fievre | 2 | **1** | 15 | 15 | « Fièvre Maladie de Niveau 1 \| Durée normale : 15h » |
| grippe | 4 | 4 | 48 | 48 | « Maladie de Niveau 4 \| Durée normale : 48h » |
| infection | 2 | 2 | 30 | 30 | « Maladie de Niveau 2 \| Durée normale : 30h » |
| poison_leger | 1 | **2** | 8 | **48** | « Poison léger Maladie de Niveau 2 \| Durée normale : 48h » |
| poison_virulent | 3 | **4** | 8 | 8 | « Poison virulent Maladie de Niveau 4 \| Durée normale : 8h » |
| rhume | 1 | 1 | 20 | 20 | « Maladie de Niveau 1 \| Durée normale : 20h » |
| tuberculose | 4 | 4 | 48 | 48 | « Maladie de Niveau 4 \| Durée normale : 48h » |
| *(venin, absent)* | — | 3 | — | 10 | « Venin Maladie de Niveau 3 \| Durée normale : 10h », −5 Santé, −10 Soif, −20 Hygiène, aucun remède |

- Remèdes (même message) : identiques aux `reduce_disease_hours` du remake, sauf **Anti fièvre léger : −8 h** (« Léger (-8h) ») contre 10 h dans le remake (wiki).
- Pour les tirages (`severity_weights`) :
  - niveau 1 = diarrhée, fièvre, rhume ;
  - niveau 2 = abcès, angine, infection, poison léger ;
  - niveau 3 = asthme, bronchite, venin ;
  - niveau 4 = grippe, tuberculose, poison virulent.

## 7. Données : actions et quêtes

### `data/actions.yaml` `se_baigner_en_eau_vive` à la source : ≈ 10 à 40 (probable)

- Plusieurs joueurs, le 28/01/2008, comparent un bain normal à celui d'un micro-événement.
  - Valeurs normales relevées : « moi 32 et 25 » (`forum:25014.1791`), « 33 % » (`.1793`), « 19% » (`.1802`), « 25%... 18% » (`.1804`), « 11% » (`.1806`), « 33% d'hygiène à la source » (`forum:25014.63`, 23/01/2008).
  - « je n'ai jamais eu plus de 40 % » (`.1798`) ; « oui effectivement 35 voire 40 mais jamais 85 au 90 » (`.1800`).
- Bain d'eau de mer (`se_laver`) : un seul relevé à 2 % (`forum:26949.833`, 28/02/2008) : indice seulement.

### `quests/mon_reve_etait_trop_beau` (sûr)

Le Vieux Sage, « [Solution Quête] Mon Rêve était trop beau », `forum:47127.1` (24/11/2008).

- « Sur Shaolan ► Le joueur se rend en B7 sur Shaolan, où il découvrira l'action "Ramasser des Algues Gluantes" … Grotte (B7) ► Il devra ramasser : 150 unités ». C'est Shaolan, pas Karaho comme dans le remake. Le rendement par action (15) reste `guess`.
- `radeau_creux` demande aussi « 1 unité de «Enormes Fémur Creux» » : « Sur Inaho ► … I9 … "Chercher des os creux" (Cimetière) ». L'objet `enorme_femur_creux` existe déjà dans `data/items.yaml`.
- Sève de cactus : Karaho C8, conforme au remake. Pierre ponce : « Mokona B7 … "Chercher des pierres spéciales" (Pic du Volcan) », voir les contradictions.
- Étape 3 : « Aller sur l'ile mystérieuse », à la crique de Melanah I5 (conforme).

### `quests/juan_sebastian_devient_fou` (sûr)

Le Vieux Sage, « [Solution Quête] La lanterne éternelle », `forum:43895.0` (04/10/2008).

- `animal_bizarre` : « En se rendant sur une case de marais, le joueur verra l'action Chasser un animal bizarre. ► Il devra alors tuer un crocodile cornu. »
  - Butin du crocodile cornu : « 100 viandes, 50 pièces de cuir, 100 os, 50 amidons, 50 opales, 1 anneau de maintien, 200 points d'aventure ».
  - Autres rencontres possibles sur cette action :
    - Araignée à 20 pattes : 1 viande, 2 PA ;
    - Renard cyclope : 25 viandes, 10 PA, 5 flèches ;
    - Oie avec des dents : 5 viandes, 5 os, 1 PA ;
    - Nasique bleu : 30 viandes, 5 flèches doum-doum, 15 PA.
  - Le coût en énergie n'est pas donné.
- `lanterne` : « Le joueur pourra alors assembler sa « Lanterne éternelle », dans l'onglet Objets de la page Fabrication ».
- Rappel : la quête se déroule entièrement sur Namoha ; le bras squelettique et le rocher pourpre sont en D7, Haka en F9.

### `quests/omelette` `petit_dino` (sûr, qualitatif)

- Le Vieux Sage, `forum:41323.0` (22/08/2008) :
  - « Un bébé dino … Vous devez le nourrir 1 fois par jour avec de la viande. (Le passage du bébé dino au petit dino se passe sans soucis…) ».
  - Les deux étapes de l'œuf peuvent échouer (« œuf au plat géant »).
- Aucun nombre de jours ni quantité de viande n'est donné.

---

## 8. Contradictions avec des valeurs déjà marquées forum, wiki ou retro

| Valeur du remake (source) | Forum | Commentaire |
|---|---|---|
| `decay` faim 2 / hygiène 1 (wiki) | Faim 1, hygiène 2 (Grimoire 2007 et 2008, `forum:18034.5`, `forum:46409.5` ; FAQ `forum:8686.26`) | Trois sources forum concordantes contre le wiki. À relever sur le rétro (:59 puis :01). |
| `traps.place_energy` 0 (wiki:Actions) | 5 % (Grimoire 2007 et 2008 ; `forum:21077.66`) | Le wiki est seul contre trois sources. |
| `events.micro_min_minutes` 15 et `micro_max_minutes` 120 (wiki) | « de 5 minutes à plusieurs heures voir jour » (`forum:25107.0`, news officielle) | |
| `nowel` `s_envoler_pour_l_ile_de_nowel` energy 0 (wiki) | L'accès coûtait de l'énergie en 2009 jusqu'au 29/12 (`forum:60290.157`) | Montant inconnu ; 10 % cité pour le retour (`forum:60290.108`). |
| `nowel` coût des cadeaux 20 / 80 / 150 (wiki) | 2008 : « 25 … 80 … 170 sucre d'orge » (`forum:47769.3`) ; 2010 : 20 / 80 / 150 (`forum:69491.0`) ; fin 2009 : « presque 2 fois moins » (`forum:60290.157`) | Le wiki reflète 2010. |
| `anti_fievre_leger` −10 h (wiki) | −8 h (`forum:42189.1`, 03/09/2008) | |
| `quests/mon_reve…` `pierre_ponce` Mokona **B8** (wiki) | Mokona **B7**, Pic du Volcan (`forum:47127.1`) | |
| `quests/omelette` `oeuf_geant` Mokona B7 (wiki) | 2008 : « Temple des Devs Sur Namoha (E3) » (`forum:41323.0`) ; 2010 : l'œuf est donné par le Temple des Devs (`forum:65634.3`) | L'emplacement a peut-être changé après 2010 ; à vérifier. |
| `gather.base` [1, 10] (forum:19402) | PhilouZ : « entre 1 et 10 » (`forum:28581.5`, 06/03/2008) ; mais deux joueurs voient « 0 tissu » avec un artefact à +80 % (`forum:28581.10`, `.11`) | Seul le tissu donne 0 ; le rétro a relevé 1–6 pour le tissu. Pas de changement proposé. |
| Maladies : « les effets du temps ne sont pas implantés » (Grimoire 11/2008, retenu par la recherche §4) | PhilouZ, `forum:33088.41` (25/04/2008) : « MAJ de 04h00 : récupération de santé si au campement … Maladies / Trocs » | Le campement avait une « Résistance aux maladies » (toits +5 à +35 %, protège-feu +2/+5 %, `forum:41602.7`, 25/08/2008). Le tirage quotidien a donc existé au moins en 2008. Le Grimoire de 11/2008 dit qu'il est désactivé. |
| `ruins.entry_energy` 60 contre 90 (wiki) | 60 partout, de 2007 à 2013 | Déjà noté ; le forum ne contient aucune trace de 90. |

---

## 9. Indices non tranchants (restent `guess`)

- **`gather.mastery_per_point`** (0,02) :
  - Relevé de minigrip, `forum:43048.0` (19/09/2008), sur les os : « avec 20 points dans la maîtrise de la nature et 20 points dans la maîtrise de la terre … sur 121 relevés … une moyenne de 6,98 » ; à 30 en Maîtrise de la terre, « ma moyenne baisse à 6,88 ».
  - Avec +0,02 par point, la moyenne aurait dû monter d'environ 10 %. Indice **contre** un bonus par point de Maîtrise de la terre sur les os, à confirmer.
- **`books.other_chance`** :
  - PhilouZ : « Plus le niveau d'un livre est élevé, plus il est dur à trouver » (`forum:17465.144`, 05/11/2007). La chance dépend donc du niveau du livre.
  - Marsue : « pense à revenir sur une case si tu y croises un animal ou y trouves un objet » (`forum:72148.2`, 29/10/2011). Hypothèse : une seule trouvaille par déplacement.
- **`fishing.base` / `per_point`** :
  - « ma cane … qui en ramene quand elle a le temps (disons une fois sur trois) » (`forum:31016.62`, 01/04/2008).
  - « après 14 actions peche, j'avais obtenu 13 coups pour rien » (`forum:31016.94`) ; « 0 poissons 10 fois » (`forum:28794.38`).
  - Événement ×5 : prises de 20 à 40 (`forum:31016.11`, `.14`), donc environ 4 à 8 par prise réussie hors événement.
- **`hunt.encounter_*`** : aucun chiffre ; « quand je clique sur l'icône chasser, 9 fois sur 10 je ne trouve rien » (petit niveau, `forum:32853.64`, 22/07/2008).
- **`chercher_des_survivants`** : « Chaque point dans cette aptitude donne 2,5% de chance de trouver d'autres survivants » (fiche de troqueurs, `forum:7585.3`, 31/05/2007, texte probablement V1).
- **`boire_de_l_eau_de_source`** : « 25% pour la soif » (`forum:25014.63`, 23/01/2008), compatible avec 10–30.
- **`recolter_des_champignons`** :
  - Pendant Scout ×5 (Scout 30 compté 150), « champignons (colline) sans artefacts max à 52 » (`forum:19402.103`), soit une base de 13 au plus.
  - Le rendement serait un peu supérieur au ramassage normal (hypothèse).
- **`ruins.treasure_find_chance`** : morceaux de carte trouvés en se déplaçant, parfois en double (« mon 3ème morceau de carte (en double comme d'hab) », `forum:26949.279`). Aucun taux.
- **`hunt.move_*`, `disease.hygiene_*`, `medicine_divisor`, `severity_weights`, `traps.first_collect`, `traps.bonus_per_point`, `shop.*`, `world.seed`, `ruins.weekday`** : rien de chiffré dans le forum.
- **Temple des Devs** (absent du remake) : entrée à 30 % d'énergie (YaPaDeSouci, staff, `forum:47276.68`, 28/11/2008 : « l'entrée est à 30% et pas 60% »).

## Sources forum utilisées

7114, 559, 654, 8686, 18034, 46409, 41550, 41602, 42189, 47981, 7501, 21077, 22700, 22701, 42121, 42135, 44043, 45665, 47725, 49803, 51946, 52921, 55252, 59828, 61674, 67062, 43668, 30237, 17824, 26475, 54118, 57250, 24904, 32859, 62616, 28581, 31016, 43048, 22696, 28794, 33388, 10888, 47769, 48087, 48090, 53050, 60290, 69491, 25107, 29303, 64765, 57969, 24981, 62380, 72187, 16685, 69238, 24457, 28686, 25014, 26949, 47127, 43895, 41323, 65634, 33088, 17465, 72148, 32853, 7585, 19402, 47276.
