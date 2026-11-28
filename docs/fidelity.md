# Rapport de fidélité

Rapport généré par `go run ./cmd/fidelity -config config.example.yaml > docs/fidelity.md` : ne pas l'éditer à la main.

Ce rapport compte les sources par entrée. Le détail des estimations au niveau des champs, les rapprochements carte/wiki des îles et les données ignorées sont dans `data/extract-log.md` (journal de l'extraction) et `data/CHANGES.md` (relecture et corrections). Les relevés faits sur le rétro sont dans `sources/retro/releves.yaml`.

## Écarts avec le rétro

21 relevés, 0 écarts.

| id | attendu | remake | statut |
|---|---|---|---|
| bois_energy | 5 % | 5 % | ✓ |
| bois_range | observé 8, 9, 4, 5, 10 | 1–10 | ✓ |
| campement_energy | 5 % | 5 % | ✓ |
| coma_duration | coma.duration = 1h | coma.duration = 1h | ✓ |
| coma_wake_vitals | coma.wake_vitals = 50 | coma.wake_vitals = 50 | ✓ |
| energy_mode | energy.mode = hourly | energy.mode = hourly | ✓ |
| energy_regen | energy.regen = 30 | energy.regen = 30 | ✓ |
| feuilles_energy | 5 % | 5 % | ✓ |
| feuilles_range | observé 10, 9, 6 | 1–10 | ✓ |
| fruits_energy | 5 % | 5 % | ✓ |
| fruits_range | observé 7, 10, 8, 4, 4, 4, 8 | 1–10 | ✓ |
| move_jungle_energy | 2 % | 2 % | ✓ |
| objet_civilise_energy | 5 % | 5 % | ✓ |
| start_tea | start.tea = 50 | start.tea = 50 | ✓ |
| survivants_energy | 5 % | 5 % | ✓ |
| tissu_energy | 5 % | 5 % | ✓ |
| tissu_pluriel | « 5 unités de tissu » | « Vous récupérez 5 unités de tissu » | ✓ |
| tissu_range | observé 5, 1, 6 | 1–6 | ✓ |
| tissu_singulier | « 1 tissu » | « Vous récupérez 1 tissu » | ✓ |
| tole_energy | 5 % | 5 % | ✓ |
| tole_range | observé 10, 4, 2, 9 | 2–10 | ✓ |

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
| shop | 1 | 0 | 2 | 12 | 15 |
| events | 0 | 33 | 0 | 0 | 33 |
| haka | 0 | 27 | 0 | 0 | 27 |
| ruins | 0 | 253 | 0 | 1 | 254 |
| quests | 0 | 41 | 0 | 5 | 46 |
| tickets | 3 | 8 | 0 | 2 | 13 |
| nowel | 0 | 13 | 0 | 6 | 19 |
| ancients | 5 | 5 | 0 | 5 | 15 |
| **Total** | 23 | 1381 | 2 | 61 | 1467 |

## Part des estimations

Objectif de la spec (§5.7) : la part de `guess` baisse à chaque relevé.

| Fichier | guess | Total | Part |
|---|---:|---:|---:|
| resources | 0 | 55 | 0.0 % |
| terrains | 5 | 38 | 13.2 % |
| islands | 0 | 7 | 0.0 % |
| actions | 13 | 51 | 25.5 % |
| items | 2 | 565 | 0.4 % |
| recipes | 0 | 228 | 0.0 % |
| levels | 0 | 8 | 0.0 % |
| aptitudes | 0 | 25 | 0.0 % |
| animals | 0 | 56 | 0.0 % |
| diseases | 10 | 12 | 83.3 % |
| shop | 12 | 15 | 80.0 % |
| events | 0 | 33 | 0.0 % |
| haka | 0 | 27 | 0.0 % |
| ruins | 1 | 254 | 0.4 % |
| quests | 5 | 46 | 10.9 % |
| tickets | 2 | 13 | 15.4 % |
| nowel | 6 | 19 | 31.6 % |
| ancients | 5 | 15 | 33.3 % |
| **Total des données** | 61 | 1467 | 4.2 % |
| config (clés `# guess`) | 54 | — | — |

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

### shop (12)

- coffre_de_vetements_du_conquistador
- coffret_de_l_armure_en_ivoire
- coffret_de_l_armure_en_os
- cristal_de_la_tenue_de_l_elu
- graines_de_guarana_15
- malle_de_rosiesite
- paquetage_du_legionnaire
- pet_de_lapin_15
- sachet_de_the
- tonneau_des_vetements_pirate
- tonneau_du_costume_de_rackham
- valise_d_habits_du_survivant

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

Clés marquées `guess` dans `config.example.yaml` (elles-mêmes ou leur bloc), avec leur valeur effective.

| Clé | Valeur effective |
|---|---|
| ancients.bonus_per_point | 0.02 |
| ancients.offering_share | 0.5 |
| books.other_chance | 0.25 |
| craft_energy | 0 |
| decay.faim | 2 |
| decay.hygiene | 1 |
| decay.soif | 1 |
| disease.full_health_factor | 0.2 |
| disease.hygiene_low | 2 |
| disease.hygiene_mid | 1.5 |
| disease.medicine_divisor | 60 |
| disease.severity_weights | [60, 25, 12, 3] |
| disease.water_mastery_per_point | 0.01 |
| events.micro_from | 8 |
| events.micro_per_day | 2 |
| events.weekend_chance | 0.5 |
| fishing.base | 0.2 |
| fishing.max | 0.9 |
| fishing.per_point | 0.01 |
| fishing.quantity | [1, 5] |
| fishing.secret_per_point | 0.02 |
| gather.high | [1, 20] |
| gather.high_per_point | 0.0667 |
| gather.mastery_per_point | 0.02 |
| gather.small | [1, 5] |
| haka.energy | 0 |
| haka.offers_per_week | 12 |
| hunt.encounter_base | 0.05 |
| hunt.encounter_max | 0.9 |
| hunt.encounter_per_hunt | 0.004 |
| hunt.move_base | 0.02 |
| hunt.move_per_hunt | 0.001 |
| nowel.season.from | 12-15 |
| nowel.season.until | 01-05 |
| ruins.entry_energy | 60 |
| ruins.treasure_find_chance | 0.005 |
| ruins.weekday | sunday |
| shop.cap | 500 |
| shop.daily | 50 |
| shop.grant_max | 10000 |
| traps.bonus_per_point | 0.02 |
| traps.first_collect | next_hour |
| traps.place_energy | 0 |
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
| world.seed | 650 |
