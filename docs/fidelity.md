# Rapport de fidélité

Ce rapport compte les sources par entrée. Le détail des estimations au niveau des champs, les rapprochements carte/wiki des îles et les données ignorées sont dans `data/extract-log.md` (journal de l'extraction) et `data/CHANGES.md` (relecture et corrections).

## Provenance par fichier

| Fichier | retro | wiki | forum | guess | Total |
|---|---:|---:|---:|---:|---:|
| resources | 0 | 55 | 0 | 0 | 55 |
| terrains | 0 | 33 | 0 | 5 | 38 |
| islands | 0 | 7 | 0 | 0 | 7 |
| actions | 7 | 31 | 0 | 13 | 51 |
| items | 1 | 562 | 0 | 2 | 565 |
| recipes | 0 | 228 | 0 | 0 | 228 |
| levels | 0 | 8 | 0 | 0 | 8 |
| aptitudes | 6 | 19 | 0 | 0 | 25 |
| animals | 0 | 56 | 0 | 0 | 56 |
| diseases | 0 | 2 | 0 | 10 | 12 |
| events | 0 | 33 | 0 | 0 | 33 |
| haka | 0 | 27 | 0 | 0 | 27 |
| ruins | 0 | 253 | 0 | 1 | 254 |
| quests | 0 | 41 | 0 | 5 | 46 |
| tickets | 3 | 8 | 0 | 2 | 13 |
| nowel | 0 | 13 | 0 | 6 | 19 |
| ancients | 5 | 5 | 0 | 5 | 15 |
| **Total** | 22 | 1381 | 0 | 49 | 1452 |

## Valeurs devinées (guess)

### terrains (5)

- arbre_de_nowel
- banquise
- colline_enneigee
- montagne_enneigee
- plaine_enneigee

### actions (13)

- boire_de_l_eau_d_un_cactus
- boire_de_l_eau_de_source
- boire_de_l_eau_fraiche
- boire_de_l_eau_salee
- chercher_des_survivants
- faire_des_boules_de_neige
- manger_de_la_neige
- pecher
- rechercher_un_objet_civilise
- recolter_des_champignons
- recolter_son_champ
- se_baigner_en_eau_vive
- se_laver

### items (2)

- canne_a_peche
- collet_tranchant

### diseases (10)

- abces
- angine
- asthme
- bronchite
- fievre
- grippe
- infection
- poison_leger
- poison_virulent
- rhume

### ruins (1)

- action salle_de_l_elu__explorer_la_salle

### quests (5)

- juan_sebastian_devient_fou / animal_bizarre
- juan_sebastian_devient_fou / lanterne
- mon_reve_etait_trop_beau / algues_gluantes
- mon_reve_etait_trop_beau / radeau_creux
- omelette / petit_dino

### tickets (2)

- grattageRessource / lot 1
- grattageRessource / lot 2

### nowel (6)

- action lancer_une_boule_de_neige_b2
- action lancer_une_boule_de_neige_b7
- action lancer_une_boule_de_neige_e5
- action lancer_une_boule_de_neige_f8
- action lancer_une_boule_de_neige_g5
- action rentrer_de_l_ile_de_nowel

### ancients (5)

- inaho / offrande
- karaho / offrande
- melanah / offrande
- mokona / offrande
- shaolan / offrande

## Config (guess)

| Clé | Valeur effective |
|---|---|
| gather.mastery_per_point | 0.02 |
| gather.high / high_per_point | [1 20] / 0.0667 |
| gather.small | [1 5] |
| books.other_chance | 0.25 |
| travel.energy | 5 |
| craft_energy | 0 |
| energy.mode (retro : palier ; continu = V2) | hourly |
| energy.tick (palier à chaque heure pleine, relevé) | 1h0m0s |
| energy.every (mode continu seulement) | 1h0m0s |
| gain « campement » de l'installation (sans image) | aucune |
| se_deplacer hors jungle (2 %) | 2 |
| vieille épave : renommage rechercher_du_tissu | deviné |
| ceuillir_des_fruits : minimum 1 (observé 4) | 1 à 10 |
| decay.faim / soif / hygiene (alignement heure / demi-heure) | 2 / 1 / 1 |
| world.seed (tirages du monde) | 650 |
| events.weekend_chance / micro_per_day (calendrier) | 0.5 / 2 |
| haka.offers_per_week (rotation du lundi 4:00) | 12 |
| haka.energy (troc) | 0 |
| avis de recherche : minimum (niveau × 10 PA) | 10 PA |
| ruins.entry_energy (forum 60, wiki 90, FAQ 40 : à relever) | 60 |
| ruins : horaires du dimanche | 00:00 à 24:00 |
| ruins : probabilités des issues, tirage des salles par session | uniformes, graine (île, session, case) |
| ruins : une action de salle par case et par partie | oui |
| ruins.treasure_find_chance | 0.005 |
| tickets : probabilités (tickets.yaml) | stèle 50/35/12/3 %, thé 40/40/15/5 %, coffre 40 % |
| nowel.season | 15/12 au 05/01 |
| nowel : chasse au Grinch | une par jour |
| ancients.offering_share / bonus_per_point | 0.5 / 0.02 |
