# Diff de structure des pages

Rapport généré par `go run ./cmd/pagediff > docs/pagediff.md` (correspondances dans `cmd/pagediff/pages.yaml`) : ne pas l'éditer à la main. Seule la structure est comparée (balises, `id`, classes) ; aucun texte des captures n'est recopié. Sous-arbres exclus (capture-ecarts §19) : `li.patreon-badge`, `#npi-patreon-trouve`, `#cadre-droite`, `#ile-npi`, `#decor-npi`, `#footer`, `#avert-wiki`.

Écarts admis (ids de la capture que le remake n'a pas, par décision sourcée ; hors score) :

- `mma1` : §21.13 et §19 : News (/jeu/accueil.html, pastille « Nouveau », news 2026) ; pas de page de news dans le remake
- `banniereobj` : §21.14 : bannière SWF d'environnement absente des assets (une seule capturée) ; remplacée par img#banniereimg

## Scores

| Page | Capture | ids communs | Score | Seuil | Statut |
|---|---|---:|---:|---:|---|
| jouer | `sources/retro/2026-11-28-jeu/pages/jeu/jouer.html` | 105 / 105 | 1.00 | 1.0 | ✓ |
| coma | `sources/retro/2026-11-28-coma/pages/jeu/coma.html` | 35 / 35 | 1.00 | 1.0 | ✓ |
| objectifs | `sources/retro/2026-11-28-jeu/pages/jeu/objectifs.html` | 35 / 35 | 1.00 | 1.0 | ✓ |
| inventaire | `sources/retro/2026-11-28-jeu/pages/jeu/inventaire.html` | 34 / 34 | 1.00 | 1.0 | ✓ |
| artefacts | `sources/retro/2026-11-28-jeu/pages/jeu/artefacts.html` | 35 / 35 | 1.00 | 1.0 | ✓ |
| bidouilles | `sources/retro/2026-11-28-jeu/pages/jeu/bidouilles.html` | 35 / 35 | 1.00 | 1.0 | ✓ |
| livres | `sources/retro/2026-11-28-jeu/pages/jeu/livres.html` | 32 / 32 | 1.00 | 1.0 | ✓ |
| outils | `sources/retro/2026-11-28-jeu/pages/jeu/outils.html` | 34 / 34 | 1.00 | 1.0 | ✓ |
| objets_quete | `sources/retro/2026-11-28-jeu/pages/jeu/objets_quete.html` | 33 / 33 | 1.00 | 1.0 | ✓ |
| equipement | `sources/retro/2026-11-28-jeu/pages/jeu/equipement.html` | 38 / 38 | 1.00 | 1.0 | ✓ |
| aptitudes | `sources/retro/2026-11-28-jeu/pages/jeu/aptitudes.html` | 33 / 33 | 1.00 | 1.0 | ✓ |
| fabrication | `sources/retro/2026-11-28-jeu/pages/jeu/fabrication.html` | 34 / 34 | 1.00 | 1.0 | ✓ |
| campement | `sources/retro/2026-11-28-jeu/pages/jeu/campement.html` | 32 / 32 | 1.00 | — | informatif |
| boutique | `sources/retro/2026-11-28-jeu/pages/jeu/boutique.html` | 33 / 33 | 1.00 | — | informatif |

## jouer (`/jeu/jouer.html`, état capture)

ids du remake absents de la capture (4) :

- `npi-montagne`
- `mma1`
- `banniereimg`
- `resultat-texte`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-H6.element : capture 1 / remake 0`
- `carte > div.element : capture 79 / remake 80`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`
- `seNourrir > input : capture 0 / remake 1`


## coma (`/jeu/coma.html`, état coma)

ids du remake absents de la capture (4) :

- `npi-montagne`
- `mma1`
- `banniereimg`
- `coma-sans-pet`

Éléments sans id sous un id commun (comptes différents) (11) :

- `coma-bas > a : capture 1 / remake 0`
- `coma-bas > b : capture 1 / remake 0`
- `coma-bas > div.img-option : capture 1 / remake 0`
- `coma-bas > div.sous-img-option : capture 1 / remake 0`
- `coma-bas > img : capture 1 / remake 0`
- `coma-bas > span.bold_rouge : capture 0 / remake 1`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## objectifs (`/jeu/objectifs.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## inventaire (`/jeu/inventaire.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## artefacts (`/jeu/artefacts.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## bidouilles (`/jeu/bidouilles.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## livres (`/jeu/livres.html`, état capture)

ids du remake absents de la capture (5) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`
- `elements`

Éléments sans id sous un id commun (comptes différents) (10) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `jeu > div : capture 0 / remake 1`
- `jeu > div.spacer2 : capture 0 / remake 1`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## outils (`/jeu/outils.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## objets_quete (`/jeu/objets_quete.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## equipement (`/jeu/equipement.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## aptitudes (`/jeu/aptitudes.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## fabrication (`/jeu/fabrication.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## campement (`/jeu/campement.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (8) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`


## boutique (`/jeu/boutique.html`, état capture)

ids du remake absents de la capture (4) :

- `position-actuelle`
- `npi-montagne`
- `mma1`
- `banniereimg`

Éléments sans id sous un id commun (comptes différents) (28) :

- `carte > div.Shaolan-B3.element : capture 0 / remake 1`
- `carte > div.element : capture 0 / remake 80`
- `carte > img : capture 1 / remake 0`
- `environnement > object : capture 1 / remake 0`
- `maincol > div : capture 2 / remake 0`
- `menu-extras > a : capture 7 / remake 8`
- `menu-extras > font : capture 1 / remake 0`
- `menu-extras > li : capture 7 / remake 9`
- `npi-bq > b : capture 0 / remake 20`
- `npi-bq > button : capture 0 / remake 20`
- `npi-bq > div : capture 0 / remake 4`
- `npi-bq > div.b-carte : capture 0 / remake 2`
- `npi-bq > div.b-carte.large : capture 0 / remake 2`
- `npi-bq > div.b-cartes : capture 0 / remake 1`
- `npi-bq > div.b-ligne : capture 0 / remake 20`
- `npi-bq > div.b-tete : capture 0 / remake 1`
- `npi-bq > form : capture 0 / remake 20`
- `npi-bq > h2 : capture 0 / remake 1`
- `npi-bq > h3 : capture 0 / remake 4`
- `npi-bq > img : capture 0 / remake 76`
- `npi-bq > input : capture 0 / remake 60`
- `npi-bq > p : capture 0 / remake 1`
- `npi-bq > p.b-contenu : capture 0 / remake 20`
- `npi-bq > p.b-nom : capture 0 / remake 20`
- `npi-bq > p.b-pied : capture 0 / remake 1`
- `npi-bq > p.b-solde : capture 0 / remake 1`
- `npi-bq > p.eff : capture 0 / remake 2`
- `npi-bq > span : capture 0 / remake 20`

