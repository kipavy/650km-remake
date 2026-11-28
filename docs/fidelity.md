# Rapport de fidélité

Ce rapport compte les sources par entrée. Le détail des estimations au niveau des champs, les rapprochements carte/wiki des îles et les données ignorées sont dans `data/extract-log.md` (journal de l'extraction) et `data/CHANGES.md` (relecture et corrections).

## Provenance par fichier

| Fichier | retro | wiki | forum | guess | Total |
|---|---:|---:|---:|---:|---:|
| resources | 0 | 55 | 0 | 0 | 55 |
| terrains | 0 | 33 | 0 | 0 | 33 |
| islands | 0 | 6 | 0 | 0 | 6 |
| actions | 7 | 31 | 0 | 11 | 49 |
| items | 1 | 426 | 0 | 2 | 429 |
| recipes | 0 | 228 | 0 | 0 | 228 |
| levels | 0 | 8 | 0 | 0 | 8 |
| aptitudes | 6 | 14 | 0 | 0 | 20 |
| animals | 0 | 47 | 0 | 0 | 47 |
| diseases | 0 | 2 | 0 | 10 | 12 |
| **Total** | 14 | 850 | 0 | 23 | 887 |

## Valeurs devinées (guess)

### actions (11)

- boire_de_l_eau_d_un_cactus
- boire_de_l_eau_de_source
- boire_de_l_eau_fraiche
- boire_de_l_eau_salee
- chercher_des_survivants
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
| energy.tick (durée et alignement du palier, deviné) | 1h0m0s |
| energy.every (mode continu seulement) | 1h0m0s |
| gain « campement » de l'installation (sans image) | aucune |
| se_deplacer hors jungle (2 %) | 2 |
| vieille épave : renommage rechercher_du_tissu | deviné |
| ceuillir_des_fruits : minimum 1 (observé 4) | 1 à 10 |
| decay.faim / soif / hygiene (alignement heure / demi-heure) | 2 / 1 / 1 |
