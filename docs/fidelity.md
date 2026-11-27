# Rapport de fidélité

Ce rapport compte les sources par entrée. Le détail des estimations au niveau des champs, les rapprochements carte/wiki des îles et les données ignorées sont dans `data/extract-log.md` (journal de l'extraction) et `data/CHANGES.md` (relecture et corrections).

## Provenance par fichier

| Fichier | retro | wiki | forum | guess | Total |
|---|---:|---:|---:|---:|---:|
| resources | 0 | 55 | 0 | 0 | 55 |
| terrains | 0 | 33 | 0 | 0 | 33 |
| islands | 0 | 6 | 0 | 0 | 6 |
| actions | 0 | 38 | 0 | 9 | 47 |
| items | 0 | 421 | 0 | 2 | 423 |
| recipes | 0 | 227 | 0 | 0 | 227 |
| levels | 0 | 8 | 0 | 0 | 8 |
| aptitudes | 0 | 20 | 0 | 0 | 20 |
| animals | 0 | 47 | 0 | 0 | 47 |
| diseases | 0 | 2 | 0 | 10 | 12 |
| **Total** | 0 | 857 | 0 | 21 | 878 |

## Valeurs devinées (guess)

### actions (9)

- boire_de_l_eau_d_un_cactus
- boire_de_l_eau_de_source
- boire_de_l_eau_fraiche
- boire_de_l_eau_salee
- pecher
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

## Config (guess)

| Clé | Valeur effective |
|---|---|
| gather.mastery_per_point | 0.02 |
| gather.high / high_per_point | [1 20] / 0.0667 |
| gather.small | [1 5] |
| books.other_chance | 0.25 |
| travel.energy | 5 |
| craft_energy | 0 |
| energy.every (alignement heure / demi-heure) | 30m0s |
| decay.faim / soif / hygiene (alignement heure / demi-heure) | 2 / 1 / 1 |
