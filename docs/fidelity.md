# Rapport de fidélité

Rapport généré par `go run ./cmd/fidelity -config config.example.yaml > docs/fidelity.md` : ne pas l'éditer à la main.

Ce rapport compte les sources par entrée. Le détail des estimations au niveau des champs, les rapprochements carte/wiki des îles et les données ignorées sont dans `data/extract-log.md` (journal de l'extraction) et `data/CHANGES.md` (relecture et corrections). Les relevés faits sur le rétro sont dans `sources/retro/releves.yaml`.

## Écarts avec le rétro

30 relevés, 0 écarts.

| id | attendu | remake | statut |
|---|---|---|---|
| attraper_poissons_range | observé 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 3, 3, 3, 3, 3, 3, 3 | 1–3 | ✓ |
| attraper_poissons_reussite | 27 sur 40 (0.675, IC 95 % 0.520–0.799) | attraper_des_poissons (1 − fail) = 0.675 | ✓ |
| bois_energy | 5 % | 5 % | ✓ |
| bois_range | observé 8, 9, 4, 5, 10 | 1–10 | ✓ |
| campement_energy | 5 % | 5 % | ✓ |
| coma_duration | coma.duration = 1h | coma.duration = 1h | ✓ |
| coma_wake_vitals | coma.wake_vitals = 20 | coma.wake_vitals = 20 | ✓ |
| energy_mode | energy.mode = hourly | energy.mode = hourly | ✓ |
| energy_regen | energy.regen = 30 | energy.regen = 30 | ✓ |
| feuilles_energy | 5 % | 5 % | ✓ |
| feuilles_range | observé 10, 9, 6 | 1–10 | ✓ |
| fruits_energy | 5 % | 5 % | ✓ |
| fruits_range | observé 7, 10, 8, 4, 4, 4, 8 | 1–10 | ✓ |
| livres_hors_objectif | books.other_chance = 1 | books.other_chance = 1 | ✓ |
| move_jungle_energy | 2 % | 2 % | ✓ |
| objet_civilise_energy | 5 % | 5 % | ✓ |
| objet_civilise_rien | 0 sur 25 (0.000, IC 95 % 0.000–0.133) | rechercher_un_objet_civilise (ne trouve rien) = 0.000 | ✓ |
| peche_canne | 1 sur 30 (0.033, IC 95 % 0.006–0.167) | pecher avec canne_a_peche = 0.050 | ✓ |
| peche_canne_gain | « Vous récupérez 6 unités de poisson » | « Vous récupérez 6 unités de poisson » | ✓ |
| start_tea | start.tea = 50 | start.tea = 50 | ✓ |
| survivants_energy | 5 % | 5 % | ✓ |
| tissu_energy | 5 % | 5 % | ✓ |
| tissu_pluriel | « 5 unités de tissu » | « Vous récupérez 5 unités de tissu » | ✓ |
| tissu_range | observé 5, 1, 6 | 1–6 | ✓ |
| tissu_singulier | « 1 tissu » | « Vous récupérez 1 tissu » | ✓ |
| tole_energy | 5 % | 5 % | ✓ |
| tole_range | observé 10, 4, 2, 9 | 2–10 | ✓ |
| travel_fish | travel.fish = 300 | travel.fish = 300 | ✓ |
| trouvaille_the_glace | « Vous récupérez 1 bouteille de thé glacé » | « Vous récupérez 1 bouteille de thé glacé » | ✓ |
| trouvailles_deplacement | 3 sur 433 (0.007, IC 95 % 0.002–0.020) | move_finds.chance = 0.007 | ✓ |

## Provenance par fichier

| Fichier | retro | wiki | forum | guess | Total |
|---|---:|---:|---:|---:|---:|
| resources | 0 | 55 | 0 | 0 | 55 |
| terrains | 2 | 31 | 0 | 5 | 38 |
| islands | 0 | 7 | 0 | 0 | 7 |
| actions | 8 | 40 | 9 | 15 | 72 |
| items | 1 | 564 | 41 | 30 | 636 |
| recipes | 10 | 244 | 0 | 22 | 276 |
| levels | 8 | 2 | 0 | 0 | 10 |
| aptitudes | 6 | 19 | 0 | 0 | 25 |
| animals | 0 | 71 | 0 | 2 | 73 |
| diseases | 0 | 11 | 2 | 0 | 13 |
| shop | 1 | 0 | 2 | 26 | 29 |
| events | 0 | 42 | 0 | 0 | 42 |
| haka | 22 | 6 | 5 | 11 | 44 |
| ruins | 0 | 384 | 1 | 0 | 385 |
| quests | 0 | 78 | 6 | 4 | 88 |
| tickets | 3 | 8 | 0 | 2 | 13 |
| nowel | 0 | 13 | 0 | 6 | 19 |
| ancients | 5 | 5 | 0 | 5 | 15 |
| presence | 31 | 0 | 0 | 0 | 31 |
| **Total** | 97 | 1580 | 66 | 128 | 1871 |

## Part des estimations

Objectif de la spec (§5.7) : la part de `guess` baisse à chaque relevé.

| Fichier | guess | Total | Part |
|---|---:|---:|---:|
| resources | 0 | 55 | 0.0 % |
| terrains | 5 | 38 | 13.2 % |
| islands | 0 | 7 | 0.0 % |
| actions | 15 | 72 | 20.8 % |
| items | 30 | 636 | 4.7 % |
| recipes | 22 | 276 | 8.0 % |
| levels | 0 | 10 | 0.0 % |
| aptitudes | 0 | 25 | 0.0 % |
| animals | 2 | 73 | 2.7 % |
| diseases | 0 | 13 | 0.0 % |
| shop | 26 | 29 | 89.7 % |
| events | 0 | 42 | 0.0 % |
| haka | 11 | 44 | 25.0 % |
| ruins | 0 | 385 | 0.0 % |
| quests | 4 | 88 | 4.5 % |
| tickets | 2 | 13 | 15.4 % |
| nowel | 6 | 19 | 31.6 % |
| ancients | 5 | 15 | 33.3 % |
| presence | 0 | 31 | 0.0 % |
| **Total des données** | 128 | 1871 | 6.8 % |
| config (clés `# guess`) | 47 | — | — |

## Valeurs devinées (guess)

### terrains (5)

- arbre_de_nowel
- banquise
- colline_enneigee
- montagne_enneigee
- plaine_enneigee

### actions (15)

- boire_de_l_eau_d_un_cactus
- boire_de_l_eau_de_source
- boire_de_l_eau_fraiche
- boire_de_l_eau_salee
- chercher_des_survivants
- faire_des_boules_de_neige
- manger_de_la_neige
- pecher
- plonger_dans_le_lac_souterrain
- rechercher_du_tissu_corsair
- rechercher_un_objet_civilise
- recolter_des_champignons
- recolter_son_champ
- se_baigner_en_eau_vive
- se_laver

### items (30)

- alambic_en_cuivre
- anti_poison_fort
- anti_poison_leger
- anti_poison_moyen
- anti_poison_parfait
- anti_venin_fort
- anti_venin_leger
- anti_venin_moyen
- anti_venin_parfait
- base_du_radeau
- canne_a_peche
- dentier_humide
- fleches_de_cupidon
- lance_razorback
- livre_d_armes_6
- livre_d_outillage_1
- livre_de_cuisine_1
- livre_de_metallurgie_1
- livre_de_poterie
- livre_de_zoologie_1
- manuel_de_survie_7
- marmite_en_cuivre
- maxi_oeuf_au_plat
- moteur
- mout_dans_une_marmite_en_cuivre
- mout_dans_une_marmite_en_fer
- plan_du_moteur
- plan_du_radeau
- radeau_a_moteur
- radeau_simple

### recipes (22)

- alambic_en_cuivre
- alambic_en_fer
- anti_poison_fort
- anti_poison_leger
- anti_poison_moyen
- anti_poison_parfait
- anti_venin_fort
- anti_venin_leger
- anti_venin_moyen
- anti_venin_parfait
- base_du_radeau
- lance_razorback
- marmite_en_cuivre
- marmite_en_fer
- moteur
- mout_dans_une_marmite_en_cuivre
- mout_dans_une_marmite_en_fer
- munitions_pour_pistolet_a_silex
- outils_de_jardinage
- plaque_de_cuivre
- radeau_a_moteur
- radeau_simple

### animals (2)

- fantome_de_philouz
- ours_blanc_en_colere

### shop (26)

- bidons_d_essence
- cadeau_de_la_saint_valentin
- cageot_de_citrouilles
- castor_aux_longues_dents
- chariot_vide
- cle_magique
- coffre_de_vetements_du_conquistador
- coffret_de_l_armure_en_ivoire
- coffret_de_l_armure_en_os
- compteur_kilometrique_portatif
- cristal_de_la_tenue_de_l_elu
- cube_philosophal
- filet_a_papillons
- graines_de_guarana_15
- grand_sac_a_papillons
- gratte_algues_parfait
- malle_de_rosiesite
- outils_tres_boooh
- paquetage_du_legionnaire
- pet_de_lapin_15
- sachet_de_the
- souvenir_du_printemps
- tonneau_des_vetements_pirate
- tonneau_du_costume_de_rackham
- trefle_a_quatre_feuilles
- valise_d_habits_du_survivant

### haka (11)

- haka_baril_de_vin
- haka_fer_de_pioche
- haka_gros_fer_de_masse
- haka_hache_de_bucheron
- haka_kit_de_couture
- haka_lame_en_fer
- haka_obsidienne
- haka_petit_fer_de_masse
- haka_pioche_de_mineur
- haka_sachet_de_the
- haka_savon_de_marseille

### quests (4)

- juan_sebastian_devient_fou / animal_bizarre
- juan_sebastian_devient_fou / lanterne
- mon_reve_etait_trop_beau / algues_gluantes
- mon_reve_etait_trop_beau / radeau_creux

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

Clés marquées `guess` dans `config.example.yaml` (elles-mêmes ou leur bloc), avec leur valeur effective.

| Clé | Valeur effective |
|---|---|
| ancients.bonus_per_point | 0.02 |
| ancients.offering_share | 0.5 |
| craft_energy | 0 |
| disease.hygiene_low | 2 |
| disease.hygiene_mid | 1.5 |
| disease.medicine_divisor | 60 |
| disease.severity_weights | [60, 25, 12, 3] |
| disease.water_mastery_per_point | 0.01 |
| events.micro_from | 8 |
| events.micro_per_day | 2 |
| events.weekend_chance | 0.5 |
| fishing.max | 0.9 |
| fishing.per_point | 0.01 |
| fishing.quantity | [1, 10] |
| fishing.secret_per_point | 0.02 |
| gather.high | [1, 20] |
| gather.high_per_point | 0.0667 |
| gather.mastery_per_point | 0.02 |
| gather.small | [1, 5] |
| haka.energy | 0 |
| hunt.encounter_per_hunt | 0.004 |
| hunt.move_base | 0.02 |
| hunt.move_per_hunt | 0.001 |
| move_finds.per_point | 0.01 |
| move_finds.rarities | {commun: 2, peu_commun: 1, rare: 0.4, precieux: 0.1} |
| move_finds.search_chance | 0.02 |
| nowel.season.from | 12-15 |
| nowel.season.until | 01-05 |
| ruins.treasure_find_chance | 0.005 |
| ruins.weekday | sunday |
| shop.cap | 500 |
| shop.daily | 50 |
| shop.grant_max | 10000 |
| traps.bonus_per_point | 0.02 |
| traps.first_collect | next_hour |
| traps.yield_max.collet | 3 |
| traps.yield_max.collet_tranchant | 6 |
| traps.yield_max.fosse_a_ours | 30 |
| traps.yield_max.grand_filet_de_peche | 30 |
| traps.yield_max.panier_a_huitres | 40 |
| traps.yield_max.panier_de_crabes | 20 |
| traps.yield_max.petit_filet_de_peche | 10 |
| traps.yield_max.piege_a_loup | 10 |
| traps.yield_max.piege_a_loup_acere | 15 |
| travel.energy | 5 |
| weather.disease_factor | 1 |
| world.seed | 650 |
