# Capture rétro du 2026-11-28 : écarts avec le remake

Comparaison page par page entre les pages réelles de 650km rétro, capturées le 2026-11-28 en lecture seule depuis le compte du propriétaire, et le remake Go (`internal/web/templates/*.tmpl`, `internal/web/*.go`, `assets/`, `data/`, `config.example.yaml`). Ce document ne modifie rien. Il sert de base au recalage.

## Conventions

Références de capture (numéros de ligne du fichier HTML brut ISO-8859-15, identiques après conversion UTF-8) :

- `[J]` = `archive/retro/2026-11-28-jeu/pages/jeu/`
- `[C]` = `archive/retro/2026-11-28-coma/pages/jeu/`
- `[D]` = `archive/retro/2026-11-28-details/pages/jeu/`
- `[A]` = `archive/retro/2026-11-28-jeu/assets/` (CSS et JS d'origine)
- `[F]` = `archive/retro/2026-11-28-*/forms/jeu/*.json` (formulaires relevés)

État du compte au moment de la capture : niveau 0, 7 jours sur Shaolan, en B-3 (site de crash), sans campement, juste sorti du coma (Énergie 100 %, Santé, Faim, Hygiène et Soif à 50 %), inventaire vide sauf 50 sachets de thé et 3 tubes d'aspirine. Beaucoup de pages sont donc « vides » (inventaire, livres, outils, objets de quête, bidouilles). Leur balisage de liste n'est pas connu par cette capture.

Pages comparées : 33 pages HTML distinctes (26 sous `/jeu/` dans `[J]`, plus coma, reparer_compte et les vues `?id=` de `[D]` : 4 inventaire, 7 artefacts, 10 bidouilles, 6 fabrication), et 4 pages `/public/`. Les éléments marqués **[NPI]** sont propres au rétro (promotion, Patreon, paiement). Ils sont listés au §19 et ne doivent pas être copiés.

---

## 0. Gabarit commun (toutes les pages `/jeu/`)

Source : `[J]jouer.html:22-48, 51-442, 471-591, 977-1008`. Notre gabarit : `internal/web/templates/layout_jeu.tmpl`.

### 0.1 `<head>`

| Rétro | Remake | Écart |
|---|---|---|
| `style.css?v=2` (`:33`) | `/media/7/css/style.css` (l. 8) | **Contenu identique** : `diff` entre `[A]media/7/css/style.css__v=2` et `assets/media/7/css/style.css` vide (3021 lignes). Rien à faire sur style.css. |
| 5 CSS de bloc (`:36-40`) : `carac/carac.css?v=1`, `nourrir/nourrir.css?v=1`, `deplacement/deplacement.css?v=1`, `carte/carte.css?v=2`, `equipement/equipement.css?v=1` | absents | À ajouter (voir §17). Ils sont chargés sur **toutes** les pages `/jeu/`, y compris coma. |
| JS : `infobulle.js`, `mootools.js`, `ajax.js?v=3`, `divers.js?v=1` (`:42-45`) | `infobulle.js` seul (l. 9) | Ajouter `mootools.js`, `ajax.js`, `divers.js` (voir §2.3). |
| 3 `<style>` en ligne (`:46-48`) : `#menu-jeu` réduit à 560 px avec un bouchon `:after` (sprite `menujeu.png` à -590px) ; `#main-menu-div` avec `Menu_Haut_Connecte_2026.png` et positions `mma6/7/8` ; `#cadre-droite` | gros bloc « glue » (l. 11-74) qui remplace des règles absentes de style.css | La glue l. 14-64 recopie à la main ce que font les CSS de bloc. Elle devient inutile si on reprend le balisage réel et ces CSS. Le `#menu-jeu` 560 px sert à masquer l'onglet Dévotion (voir 0.4). `#cadre-droite` = encart **[NPI]**. |
| Ruffle chargé en tête (`:25`) | idem (l. 10) | OK. |
| Charset ISO-8859-15 | UTF-8 | À garder en UTF-8 (pas d'écart visible). |

### 0.2 Ordre des blocs du `<body>`

Rétro (`[J]jouer.html`) : `#bulle`, `#bulle-image` **avant** `#page` (`:51-52`) → `#menu` (horloge, `#menu-extras` avec `#bloc-carte`) → `#cadre-droite` **[NPI]** (`:420-433`) → `#main-menu-div` (`:436-442`) → `#maincol > #content > #environnement` (bannière, `:446-469`) → `#jeu > ul#menu-jeu` (`:471-486`) → scripts → contenu de page → `#footer` (`:977-989`) → `#main-bottom` → `#decor-npi` **[NPI]** et pied légal Dekronia **[NPI]** (`:995-1007`).

Remake : `#bulle` et `#bulle-image` sont **dans** `#page` (l. 79-80), la bannière est un `<img id="banniereimg">` ou `header.swf` directement dans `#content` (l. 111-113), sans conteneur `#environnement`, et `#menu-jeu` est **hors** de `#jeu` (l. 115-128 puis `#jeu` l. 130).

### 0.3 Menu de gauche `#menu-extras`

| Rétro (`:406-415`) | Remake (l. 91-100) |
|---|---|
| mini-carte `#bloc-carte > li#carteli` | `li#mini-carte` |
| Jouer | Jouer |
| Amis `(n)` en rouge `#ce4f3e` (demandes en attente) | — |
| Messagerie | — |
| Trocs | — |
| Boutique (`color:#FF8C00`) | Boutique (même couleur) |
| Mini-jeux (`/jeu/extras.html`) | — |
| Fond d'écran (`/jeu/goodies.html`) | — |
| `<li id="last"/>` | `<li id="last">` |
| (rien d'autre) | Inventaire, Fabrication, Campement, Aptitudes, Carte, Admin, Déconnexion |

Le rétro ne met **ni** Inventaire, Fabrication, Campement, Aptitudes, Carte **ni** Déconnexion dans ce menu : ces pages passent par `#menu-jeu` (icônes), la carte par la mini-carte, Déconnexion par `#main-menu-div`.

### 0.4 Menu du haut `#main-menu-div`

Rétro (`:436-442`) : `mma1` News → `/jeu/accueil.html` (avec pastille « Nouveau »), `mma2` Aide → wiki Fandom avec fenêtre d'avertissement `avertirWiki()` (`:568-591`), `mma6` Options → `/jeu/options.html`, `mma7` Profil → `/jeu/profil.html`, `mma8` Déconnexion → `/j_acegi_logout`. Remake (l. 104-107) : `mma2` et `mma8` seulement, sur le `Menu_Haut_Connecte.png` d'origine. `Menu_Haut_Connecte_2026.png` n'est pas capturé (image rétro). La pastille « Nouveau » et l'avertissement wiki sont des ajouts rétro (avertissement : facultatif, voir §19).

### 0.5 Barre d'icônes `ul#menu-jeu`

Rétro (`:473-486`), liens **sans texte** (sprite CSS) avec infobulle `affiche('', '…')` :

| id | href rétro | infobulle | href remake (l. 116-127) |
|---|---|---|---|
| `aobjectifs` | `/jeu/objectifs.html` | Objectifs | `/jeu/jouer.html` ✗ |
| `acampement` | `/jeu/campement.html` | Campement | idem ✓ |
| `aaptitudes` | `/jeu/aptitudes.html` | Aptitudes | idem ✓ |
| `aressources` | `/jeu/inventaire.html` | Ressources | idem ✓ |
| `aartefacts` | `/jeu/artefacts.html` | Artefacts | `inventaire.html#artefacts` ✗ |
| `alivres` | `/jeu/livres.html` | Livres | `inventaire.html#livres` ✗ |
| `aequipment` | `/jeu/equipement.html` | Equipement | `inventaire.html#equipements` ✗ |
| `abidouilles` | `/jeu/bidouilles.html` | Bidouilles | `inventaire.html#bidouilles` ✗ |
| `aoutils` | `/jeu/outils.html` | Chasse et pêche | `inventaire.html#outils` ✗ (titre « Outils ») |
| `aobjets_quete` | `/jeu/objets_quete.html` | Objets de quêtes | `inventaire.html#objets-quete` ✗ |
| `afabrication` | `/jeu/fabrication.html` | Fabrication d'objets | idem ✓ |
| — | (masqué par `#menu-jeu{width:560px}`, `:46`) | — | `adevotion` (sans lien) |
| `li.patreon-badge` | Patreon **[NPI]** | Soutenir | — |

L'onglet courant porte `class="active"` (ex. `[D]aptitudes.html:150`). Sur jouer, aucun onglet n'est actif ; le remake met `active` en dur sur `aobjectifs` (l. 116). Le remake met du texte et un `title` dans chaque lien : le rétro n'a que l'infobulle `affiche()` (et `<i>objectifs</i>` pour le premier).

### 0.6 Bannière

Rétro : `div#environnement` contient `<object id="banniereobj">` 700×140, `wmode=transparent`, SWF d'**environnement** par terrain (`media/7/data/environnements/17/4982376.swf`, `:446-469`). Ce bloc est rafraîchi par AJAX après chaque action (`ajax.js:54`). Remake : `<img id="banniereimg">` (image wiki du terrain) ou `header.swf`, `id="banniereobj"` sur le `<param>`, pas de `#environnement`.

### 0.7 Pied de page

Rétro (`:977-989`) : Crédits, Contact (dekronia.com) **[NPI]**, Conditions d'utilisation, Confidentialité, Conditions de vente **[NPI : vente]**, puis `#decor-npi` et pied légal Studio Dekronia **[NPI]**. Remake : Conditions d'utilisation, Confidentialité, « archive privée ». Garder le nôtre ; reprendre seulement `style="height:40px"` et `ul style="margin-top:10px"` si l'on veut la même hauteur.

### 0.8 Scripts ajoutés par le rétro sur toutes les pages

- Popup Patreon `#npi-patreon-trouve` + XHR `/patreon/rappel.html` (`:490-510`) **[NPI]**.
- Anti double-envoi des formulaires (`:514-525`) : ajout rétro, utile, facultatif.
- Mémoire de défilement + bulle de message hors écran (`:528-566`) : ajout rétro (news « La page ne remonte plus après une action »), facultatif.
- Avertissement wiki (`:568-591`) : ajout rétro, facultatif.

---

## 1. jouer — `/jeu/jouer.html`

Remake : oui (`templates/jouer.tmpl`, `game.go:jouer`). Source : `[J]jouer.html` (statique) et `[J]jouer.html.live.html` (DOM après scripts).

Le DOM « live » ne diffère du statique que par l'encodage, `<object>` → `<ruffle-object>`, l'horloge et des feuilles injectées par une extension Chrome. Aucune action n'est ajoutée par script dans le DOM : les écouteurs `click` sont posés par `ajax.js` (voir 1.6).

### 1.1 Structure

Rétro :

```
#jouer-top
  #deplacer-stats-maladie
    #deplacement                       (deplacement.css)
      #deplacement-fleche  a#d36..d43 (8 flèches) + #deplacement-case > img 70×70
      #deplacement-texte   « Site de crash <br/>(B-3) »
      #meteo > img (media/7/data/meteo/1/….gif)
    #stats-joueur > fieldset
      #info-joueur (#info-joueur-nom, #info-joueur-ile « sur <span id=info-joueur-nom-ile>Shaolan</span> depuis 7 jour(s) »)
      #stats-energie (#energie-texte > #icone-energie + <p>Energie</p> ; #energie-barre 3 GIF + <p id=energie>100 %</p>)
      #etat-sante > #survivant-sante / #survivant-faim / #survivant-hygiene / #survivant-soif
         chacun : .petite-barre > .petite-barre-texte (#icone-xxx + libellé) + .petite-barre-image
                  (.petite-barre-image-barre 3 GIF + .petite-barre-image-interrogation « ? » avec alert())
      #maladie (dans le fieldset)
  #inventaire-joueur > fieldset          (equipement.css)
    #inventaire-attaque <p>5</p>, #inventaire-tete, #inventaire-defense <p>5</p>, #inventaire-arme,
    #inventaire-torse, #inventaire-bouclier, #inventaire-main-droite, #inventaire-jambes,
    #inventaire-main-gauche, #inventaire-bottes (chacun avec #icone-inventaire-xxx)
#jouer-bottom
  #actions > fieldset legend « Actions disponibles »
    #actions-environnement > .action-icone > a#<id> href="#" > img 60×60 (infobulle)
    #actions-objet
  #resultat > fieldset (fond #FFFFFF) > #loading + #bloc-resultat-message
#jouer-middle
  #objectifs > fieldset legend « Niveau 0 - Objectifs restants »
  #manger > fieldset legend « Se nourrir » > form#seNourrir     (nourrir.css)
```

(`[J]jouer.html:598-970`.)

Remake (`jouer.tmpl`) :

| Rétro | Remake | Écart |
|---|---|---|
| `#deplacement` + `#deplacement-fleche` (fond `fleches_deplacement_vertes.gif`) + 8 `a#d36…d43` | `#position-div > #deplacer` (fond `/wiki-img/SeDeplacer.jpg`), 8 `<form>` POST avec `<button class="fleche-xx">` (l. 4-8) | Reprendre ids et balisage réels. |
| `#deplacement-case > img` 70×70, image d'île `media/7/data/iles/1/55569790.png` | `img.case-terrain` (tuile wiki) | Idem. |
| `#deplacement-texte` : nom du terrain + `<br/>(B-3)` | `p#position-texte` | Renommer. |
| `#meteo` (GIF météo) | absent | Ajouter (météo non modélisée : au minimum une image fixe). |
| `#energie-texte` = `#icone-energie` + « Energie » (sans accent) | `<p>Énergie</p>` sans icône | Libellé et icône. |
| Jauges = 3 GIF (`barre_etat_<couleur>_01/02/03.gif`), largeur du milieu = 2,4 × valeur pour l'énergie (240 px à 100 %), 1,6 × valeur pour les petites barres (80 px à 50 %) | `span.jauge` coloré en CSS (`levelColors`, `game.go:126-131`) | Remplacer par les GIF. Seuls `verte` et `orange` sont capturés : il manque `jaune`/`rouge`. |
| `#survivant-sante/faim/hygiene/soif` avec `#icone-sante…` (sprite `carac.gif`) | `div.petite-barre` sans id, `<img>` icône wiki 12×12 (l. 26-29) | Ids et sprite. |
| Bouton « ? » (`.icone-interrogation`) avec `alert()` explicatif par jauge (`:671, 696, 721, 746`) | `title` seulement | Ajouter (textes au §1.4). |
| `#maladie` dans `#stats-joueur` (`:752-754`) | `#maladie` dans `#resultat` (l. 49) | Déplacer. |
| `#inventaire-joueur` (positions absolues, sprite `equipement.gif`) | `#equipement` (grille 3×3, glue CSS l. 35-44, `bg-attaque-52.gif`) | Reprendre le balisage `#inventaire-*`. |
| `#actions` : `#actions-environnement` + `#actions-objet`, liens `a#<id>` | `<form>` POST par action, `<button>` (l. 44) ; `<select>` pour l'île (dauphin) et le piège | Voir 1.6. Capturé le 2026-12-01 (Shaolan I-9) : pas de choix, une action a#id par île (« Voyager vers Inaho (-300 poissons) », a#143) ; le remake fait de même pour l'île et, par analogie (`guess`), pour chaque piège possédé. |
| `#resultat > fieldset > #loading + #bloc-resultat-message` | `#resultat` direct (flash, combat, coma, maladie, journal) | Reprendre le fieldset et les ids. |
| `#objectifs` : légende « Niveau 0 - Objectifs restants », **pas** de lien Actualiser (rafraîchi automatiquement depuis le 8 nov. 2026, `ajax.js:68-75`) | « > Actualiser » (l. 55) | Retirer le lien, ou garder `#refreshObjectif`. |
| Objectif « possession » : image 60×60 sans nombre ; objectif « ressource » : image 45×45 + nombre restant (`:884-905`) | image 40×40 + reste ou `ok.png` | Tailles 60/45. |
| `#manger` (nourrir.css) : 4 champs **toujours** affichés (coquillages, fruits, poissons, viande), icônes sprite `nourrir.gif`, stock au-dessus du champ, `+` entre les champs (`.manger-plus`), envoi par clic sur `#manger-icone` | `#se-nourrir` : seulement les aliments en stock, bouton « Manger », sinon « Vous n'avez rien à manger. » (l. 60-71) | Reprendre tel quel. |

### 1.2 Images utilisées

`heure.swf`, `ici.gif` (marqueur mini-carte), `media/7/data/environnements/<n>/<hash>.swf` (bannière), `media/7/data/iles/<n>/<hash>.png` (case), `media/7/data/meteo/<n>/<hash>.gif`, `barre_etat_verte_0[1-3].gif`, `barre_etat_orange_0[1-3].gif`, `media/7/data/actions/<id>/<hash>.gif` (icônes d'action), `media/7/data/objets/<id>/<hash>.gif` (objectifs). Sprites appelés par les CSS de bloc et **non capturés** : `images/carac.gif`, `images/nourrir.gif`, `images/fleches_deplacement_vertes.gif`, `images/fleches_deplacement_grises.gif`, `images/equipement.gif`, `images/carte/{inaho,karaho,melanah,mokona,namoha,nowel,shaolan}.gif`. Aucun n'existe dans `assets/media/7/images/` ni ailleurs dans `archive/` (vérifié).

### 1.3 Actions présentes sur la case

Site de crash B-3 (`:841-847`) : `19` Chercher des survivants, `26` Rechercher de la tôle, `27` Rechercher du tissu, `28` Rechercher un objet civilisé.

Remake (`data/terrains.yaml:626-635`) : `ramasser_des_toles` (« Ramasser des tôles »), `ramasser_du_tissu` (« Ramasser du tissu »). **Écart** : noms différents, et « Chercher des survivants » et « Rechercher un objet civilisé » manquent (liés aux aptitudes Appel à l'aide et Recherche, §6). Pas d'action de déplacement listée dans `#actions` : les déplacements sont les 8 flèches.

### 1.4 Valeurs de jeu lues sur la page

- Faim, Soif, Hygiène, Santé à 50 % → libellés « Fringale », « Gorge sèche », « Attire les mouches », « Amoché » : **concordent** avec `game.go:118-122`. Couleur orange à 50 : concorde avec `vitalLevel` (26-50 = orange).
- Attaque 5, Défense 5 à Santé 50 % sans équipement (`:760, 769`) : **concorde** avec `floor(santé/10)` (`internal/game/combat.go:65-89`).
- Infobulles des aliments (`:921-956`) : coquillages Faim +1 % / Hygiène −1 % ; fruits et légumes Faim +1 % / Soif +1 % ; poissons Santé +1 % / Faim +2 % / Hygiène −1 % ; viande Santé +2 % / Faim +5 % / Hygiène −2 %. **Concordent** avec `data/resources.yaml` (coquillage l. 71, fruits l. 136, poisson l. 278, viande l. 379).
- Alertes « ? » : Faim 0 % → −1 santé/h ; Soif 0 % → −2 santé/h ; Hygiène 0 % → −1 % santé toutes les 2 h ; santé : « manger de la viande, utilisez des artefacts ou passez la nuit dans votre campement ». **Concordent** avec `internal/game/advance.go:55-65`. Le soin par la nuit au campement est à vérifier dans notre code.

### 1.5 Mini-carte (bloc `#menu-extras`)

Voir §11.

### 1.6 Déclenchement des actions (AJAX, `ajax.js`)

`[A]javascript/ajax.js__v=3` :

- Au `domready`, `ajax_action('#deplacement-fleche a')` et `ajax_action('#actions-environnement a')` (`:89-93`) posent un `click` qui annule le lien et fait `GET /jeu/action.html?id=<id>&amp;t=<horodatage>` (`:16-18`). Pour les flèches, l'id est `element.id.substring(1,3)` : `d36` → `id=36` (`:10-14`). Le `&amp;` littéral dans l'URL est un bug d'origine (le paramètre réellement envoyé s'appelle `amp;t`), sans effet.
- Réponse texte découpée sur `###RAWR###` (`:39`) :
  - `[0] == 11` → `location.replace('/jeu/combat.html')` (rencontre d'un animal, `:63-64`).
  - `[1]` contient `true` → `location.replace('/jeu/jouer.html')` (rechargement complet, `:42-43`).
  - Sinon remplacement de 17 blocs : `[2]` `#resultat`, `[3]` `#stats-energie`, `[4]` `#survivant-sante`, `[5]` `#survivant-faim`, `[6]` `#survivant-hygiene`, `[7]` `#survivant-soif`, `[8]` `#maladie`, `[9]` `#deplacement-case`, `[10]` `#deplacement-texte`, `[11]` `#environnement`, `[12]` `#actions-environnement` (puis re-pose des écouteurs), `[13]` `#actions-objet`, `[14]` `#manger`, `[15]` `#inventaire-joueur`, `[16]` `#bloc-carte`, `[17]` `#info-joueur-nom-ile`, puis `rafraichirObjectifs()` (`:45-61`).
- `rafraichirObjectifs()` : `GET /jeu/refresh_objectif.html?t=…` → HTML qui remplace `#objectifs` (`:69-75`, ajout rétro daté du 8 nov. 2026). `ajax_objectif('#refreshObjectif')` fait la même chose sur clic (`:23-36`).
- Pendant la requête : `#bloc-resultat-message` vidé, `#loading` reçoit `.ajax-loading` (règle déjà dans style.css l. 23, `barre_anime.gif`, que nous avons).

`divers.js` : `oc()` ouvre `/jeu/carte.html` en popup 700×700 (`[A]javascript/divers.js__v=1`).

Remake : chaque action est un `POST /jeu/action.html` (formulaire, champs `_csrf`, `action`, `dir`, `ile`, `objet`, `eat[<id>]` ; `game.go:465-529`, route `server.go:84`), suivi d'une redirection 303 vers jouer.

### 1.7 Points d'entrée d'action identifiés (rétro)

| Méthode | URL | Paramètres | Déclencheur | Remake |
|---|---|---|---|---|
| GET (XHR) | `/jeu/action.html` | `id` (action numérique ; 36-43 = déplacements NO, N, NE, E, O, SO, S, SE selon `a#d36…d43`), `t` | clic sur action ou flèche (`ajax.js:16`) | POST `/jeu/action.html` `action`=slug, `dir`=no/n/… |
| GET (XHR) | `/jeu/refresh_objectif.html` | `t` | après chaque action (`ajax.js:74`) | — |
| GET | `/jeu/combat.html` | — | réponse `[0]==11` | combat affiché dans `#resultat` |
| POST | `/jeu/se_nourrir.html` | `coquillages`, `fruits`, `poissons`, `viandes` (text) | lien `javascript:…submit()` sur `#manger-icone` (`jouer.html:917-964`) | POST `/jeu/action.html` `action=manger`, `eat[<id>]` |
| GET | `/jeu/sortir_coma.html` | — | lien image sur coma.html (`[C]coma.html:301`) | POST `/jeu/action.html` `action=sortir_du_coma` |
| GET | `/jeu/utiliser.html` | `id` (objet numérique : 13 = sachet de thé, 18 = tube d'aspirine) | lien « utiliser » (`[D]artefacts.html:304`) | POST `/jeu/inventaire.html` `use`, `n` |
| POST | `/jeu/fabriquer_objet.html` | `quantite` (text, défaut 1), `fabricable` (hidden, id numérique) | bouton « fabriquer » (`[D]fabrication.html__id=16:321-355`, `[F]fabrication.html__id=16.json`) | POST `/jeu/fabrication.html` `item`, `n` |
| GET | `/jeu/augmente_aptitude.html` | non visible (aucun point disponible) | lien (`[D]aptitudes.html:734`) | POST `/jeu/aptitudes.html` `apt`, `pts` |
| GET | `/jeu/carte.html` | — | popup `oc()` | page normale |
| GET | `/jeu/inventaire.html?id=`, `artefacts.html?id=`, `bidouilles.html?id=`, `fabrication.html?id=`, `equipement.html?id=` | id de catégorie | sous-menus | — |
| POST | `/jeu/profil.html` | `ancienPassword`, `password`, `password2`, `joueur.email` | `[F]profil.html.json` | — |
| POST | `/jeu/trouver_ami.html` | `login`, `submit` | `[F]trouver_ami.html.json` | — |
| GET | `/jeu/supprimer_ami.html?ami=&nb=`, `/jeu/supprimer_liste_noire.html?ami=` | — | JS confirm (`[J]amis.html:271-276`, `liste_noire.html:271-276`) | — |
| GET | `/jeu/options.html?action=flash|bulles|amitie|pause|desinscription&id=` | — | liens / JS confirm (`[J]options.html:269-280`) | — |
| GET | `/jeu/reparer_compte.html`, `/jeu/vider_cache.html` | — | profil | — |
| GET | `/jeu/gratter_ticket.html?minijeu=grattageRessource|grattageSachet|grattageAventure` | — | extras | — |
| GET | `/jeu/jouer_tir_lapin.html?d=<ts>`, `classement_semaine_lapin.html`, `historique_lapin.html?date=` | — | extras | — |
| GET | `/jeu/news-lue.jsp?id=` | — | news | — |
| GET | `/j_acegi_logout` | — | menu | idem |
| POST | `/jeu/boutique.html` | `op=acheter`, `code`, `jeton`, `accord` | **[NPI] argent réel** | POST `/jeu/boutique.html` `entree`, `n` (points fictifs) |
| GET/XHR | `/patreon/rappel.html`, `/patreon/lier.html` | — | **[NPI]** | — |

Non capturés (à relever) : l'équipement/déséquipement (aucun objet équipable possédé), l'envoi d'un message, une proposition de troc, la réponse brute de `action.html` et de `refresh_objectif.html`, `combat.html`, `carte.html`.

---

## 2. coma — `/jeu/coma.html`

Remake : **non**. Le coma est un texte dans `#resultat` de jouer (`jouer.tmpl:49`) et la sortie une action POST.

Rétro (`[C]coma.html:268-309`) : page à part, avec le gabarit complet (`#menu-jeu` normal, `:146-160`).

- `#coma-gauche` : `<h2>Coma</h2>`, `.souligne5`, texte : « Vous êtes dans le coma suite à une attaque puissante ou à une maladie. La durée du coma est d'une heure. Une fois ce laps de temps écoulé, vous pourrez vous réveiller pour vous retrouver immédiatement dans votre campement. » (`:272`), puis « Quand vous vous réveillerez, vous aurez les statistiques suivantes: » et `span.bold_vert` : Energie: 100% | Santé: 50% | Faim: 50% | Soif: 50% | Hygiène: 50% (`:274-278`), puis « De plus, votre coma ne vous aura fait perdre aucune ressource » (`:280`).
- `#coma-droit` : `combat_mort_joueur.gif` (`:283`).
- `#coma-bas` : `<h2>Avancement de la phase de réveil</h2>`, « **Vous pouvez à présent sortir du coma** », puis `.img-option > .sous-img-option > a[href=/jeu/sortir_coma.html] > img sortir_coma.jpg` (`:285-305`).
- Mini-carte remplacée par `clic_carte.jpg` 90×90 (`:70`).

Règles CSS déjà dans style.css (`#coma-gauche` l. 2089, `#coma-droit`, `#coma-bas`). Images à ajouter : `combat_mort_joueur.gif`, `sortir_coma.jpg`, `clic_carte.jpg` (capturées dans `archive/retro/2026-11-28-coma/assets/media/7/images/`).

Le texte affiché avant la fin du coma (barre d'avancement) n'est pas capturé : le compte était déjà réveillable. La redirection de jouer vers coma pendant le coma est à confirmer.

**Valeurs** : durée **1 h** (`:272`) contre `coma.duration: "4h"` (`config.example.yaml:26-27`, `internal/config/config.go:54`). Valeurs au réveil 100/50/50/50/50 : **concordent** (`wake_vitals: 50`). Attention : la news du 28/11 dit « Le coma ne dure plus qu'une heure » et celle du 26/11 « Le coma dure désormais 1 heure, et le texte le dit enfin correctement » (`[J]accueil.html:299, 327`). Le 1 h est donc un **changement du rétro**, pas la valeur de 2009 (4 h, `docs/research/2026-11-27-mecaniques.md:256`). À trancher par le propriétaire (voir §20).

---

## 3. inventaire (ressources) et catégories — `/jeu/inventaire.html[?id=]`

Remake : oui, mais une seule page pour tout (`inventaire.tmpl`, sections `<h2>` par catégorie et ancres).

Rétro (`[D]inventaire.html:268-281`) :

- Sous-menu `#menu-fabrication` : « - De base (`?id=2`) | Chimiques (`?id=74`) | Minérales (`?id=58`) | Végétales (`?id=30`) - ».
- `#elements` (vide ici), `.spacer2`.
- Les vues `?id=` sont identiques (inventaire vide).

Remake : pas de sous-menu, pas de catégories de ressources (`data/resources.yaml` n'a pas de champ catégorie). Équiper et Utiliser sont des formulaires POST dans la liste (`inventaire.tmpl:14-15`).

**Artefacts** — `/jeu/artefacts.html[?id=]` (remake : section de inventaire) :

- Sous-menu : Amélioration (35) | Caractéristique (8) | Chasse (37) | Ressource (6) | Recherche (36) | Santé (1) | Spéciaux (5) (`[D]artefacts.html:268-277`). Sans `id`, la page montre la catégorie Caractéristique.
- `#message` vide, puis `#elements > h2 « Artefacts de caractéristiques » > .souligne > .inventaire-bloc > .inventaire-element-gauche > img (infobulle nom) + .inventaire-element-texte > .inventaire-element-quantite (lien « utiliser » → /jeu/utiliser.html?id=13 ; « 50 en stock ») + .inventaire-element-description (« Un sachet contenant du très bon thé. <br> A usage unique. <br> Energie : +30% »)` (`:284-317`).
- Santé (`artefacts.html__id=1:290-315`) : « Artefacts de santé », tube d'aspirine, 3 en stock, « Un tube de petits comprimés de paracétamol. <br> A usage unique. <br> Soigne la fièvre et les infections. »

Écarts : le nom de l'objet n'est **pas** en gras en tête de description (le remake met `<b>{{.Name}}</b>`, `inventaire.tmpl:18`) ; le stock s'écrit « N en stock » ; « utiliser » est un lien sans quantité (une unité par clic) ; titres `h2` « Artefacts de <catégorie> » + `.souligne`. Nos artefacts n'ont pas de sous-catégorie (`data/items.yaml`, `category: artefact`).

**Bidouilles** — `/jeu/bidouilles.html[?id=]` : sous-menu Outillage (47) | Chasse (56) | Cuisine (48) | Fixation (45) | Fonderie (68) | Matière première (49) | Mécanique (72) | Pêche (23) | Poterie (71) | Santé (32) (`[D]bidouilles.html:270-282`). Vide.

**Livres** — `/jeu/livres.html` : aucun contenu entre le gabarit et le pied (`[D]livres.html:277`). Pas de sous-menu.

**Outils (« Chasse et pêche »)** — `/jeu/outils.html` : `#message` + `#elements` vides (`[D]outils.html:269-286`).

**Objets de quête** — `/jeu/objets_quete.html` : script `poponclick(url)` (popup 450×700) puis `#elements` vide (`[D]objets_quete.html:266-284`).

Valeurs : 50 sachets de thé offerts (concorde avec `start.tea: 50`), 3 tubes d'aspirine (concorde avec `startChoices["18"]`, `public.go:122-126`), thé Énergie +30 % (concorde, `items.yaml:3630-3640`), aspirine fièvre et infection (concorde, `items.yaml:3871-3881`). Identifiants numériques d'objets : 5 = fruits et légumes, 13 = sachet de thé, 14 = campement, 18 = tube d'aspirine, 280-283 = morceaux de carte 1-4, 284 = carte au trésor.

---

## 4. fabrication et livres — `/jeu/fabrication.html[?id=]`

Remake : oui (`fabrication.tmpl`), recettes groupées **par livre**, `POST /jeu/fabrication.html` (`item`, `n`).

Rétro :

- Script `confirmation()` (`[D]fabrication.html__id=16:271`) : « Cette construction nécessite des objets intermédiaires que vous ne possédez pas. La fabrication va directement essayer de les construire. Si vous avez les ressources nécessaires elles seront déduites automatiquement. Etes-vous sû[r]… ». La fabrication rétro construit donc **automatiquement les intermédiaires manquants**. À vérifier dans `internal/game/craft.go`.
- Sous-menu par **catégorie d'objet** : Armes (11) | Artefacts (7) | Bidouilles (12) | Objets (16) | Outils (13) | Vêtements (15) (`:287-295`). Catégories vides : rien sous le sous-menu.
- Objets (16), seule catégorie non vide au niveau 0 sans livre (`:301-394`) : `div.fabrication > h2 « Fabriquer des objets de quête » + .souligne + .spacer-10h`, puis par recette `.fabrication-element-gauche` : `img.fabrication-img` (infobulle nom + description), `.nbr_fabrication > form[method=post action=/jeu/fabriquer_objet.html]` (bouton `input.submit value="fabriquer" onClick="return confirmation();"`, champ `quantite` size 6, « unité(s) », hidden `fabricable=284`), `.nbr_ingredients > .element-unite` (image + infobulle « N en stock » + quantité requise), `.presentation-element` « 0 en stock ».
- Recette visible : **carte au trésor** = morceaux de carte 1, 2, 3, 4 (×1 chacun). **Absente** de `data/recipes.yaml` et `data/items.yaml` (aucun `carte_au_tresor` ni `morceau_de_carte`). La news du 28/11 dit « La carte au trésor fonctionne de nouveau ».

Écarts : groupement par catégorie et non par livre ; libellés « fabriquer » (minuscule), « unité(s) », « en stock » ; pas de mention « (manque) » en rouge ; bouton actif même sans ressources (avec confirmation).

---

## 5. campement — `/jeu/campement.html`

Remake : oui (`campement.tmpl`, 3 fieldsets : Campement, Équipements, Actions du campement).

Rétro sans campement (`[D]campement.html:267`) : **seulement** `<img src="media/7/images/pasdecampement.jpg"/>`. Aucun texte, aucun fieldset. Image capturée (`archive/retro/2026-11-28-details/assets/media/7/images/pasdecampement.jpg`). Remake : « Vous n'avez pas encore de campement. » + fieldset « Équipements » avec la liste « non possédé ».

La vue avec campement n'est pas capturée.

---

## 6. aptitudes — `/jeu/aptitudes.html`

Remake : oui (`aptitudes.tmpl`), avec **en plus** les objectifs du niveau et le bouton « Passer au niveau suivant » (`POST /jeu/niveau.html`), et un formulaire POST par aptitude (`apt`, `pts`).

Rétro (`[D]aptitudes.html:266-739`) :

- `#message` vide, puis un `div.niveau-aptitude` par aptitude : `span.bold_vert` (nom), `.souligne`, `.niveau-aptitude-description`, `div.aptitude` (vide sans point, 64 lignes de gabarit), `.aptitude-amelioration` « Niveau 0 <br /> ».
- 6 aptitudes au niveau 0, dans cet ordre : **Appel à l'aide** (« Chaque point de cette compétence augmente les chances de trouver de nouveaux amis survivants. »), **Bivouaque** (orthographe du jeu ; « … augmente la solidité des futures constructions mais n'influence pas la solidité de celles déjà construites. »), **Chasse** (« … augmente la probabilité de réussir à chasser un animal. »), **Maîtrise de la nature** (« … donne des bonus aux actions des compétences maîtrise du feu, maîtrise de la terre et maîtrise de l'eau. »), **Pêche** (« … augmente la probabilité de réussir à pêcher un poisson. »), **Recherche** (« … augmente les chances de trouver un artefact civilisé. ») (`:274-717`).
- Augmentation par lien `augmente_aptitude.html` (script de mémoire de défilement `:726-739`).

Écarts : le rétro n'affiche que les 6 aptitudes de premier rang (les 14 autres de `data/aptitudes.yaml` sont des sous-aptitudes à prérequis, cachées) ; nom « Bivouaque » contre « Bivouac » (`aptitudes.yaml:12`) ; descriptions absentes chez nous ; pas d'objectifs ni de passage de niveau sur cette page (ils sont sur `objectifs.html`, §7).

---

## 7. objectifs — `/jeu/objectifs.html`

Remake : **non** (les objectifs sont sur jouer et aptitudes ; `aobjectifs` pointe vers jouer).

Rétro (`[D]objectifs.html:268-372`) :

- `#message > #message-information` : « Vous êtes au **niveau 0**. Pour passer au niveau suivant, vous devez : ».
- `#cadre-objectif > .cadre-sous-objectif` par objectif : image 60×60 `class="objectif-non-atteint"`, « Posséder `<span class=bold_vert>` 1 campement. » / « Posséder 50 unités de fruits et légumes. », phrase d'aide (« Vous pouvez installer votre campement où cela vous semble judicieux. » ; « Certaines compétences et artefacts peuvent vous aider à ramasser cette ressource. »), état (« Vous n'avez pas encore rempli cet objectif. » ; « Il vous manque encore `<span class=bold-orange>` 50 unité(s)</span> de fruits et légumes pour remplir cet objectif. »).
- Image de ressource différente de jouer : `objets/5/71125274.gif` ici (60×60) contre `objets/5/67282134.gif` sur jouer (45×45).
- Pas de bouton de passage de niveau visible (objectifs non remplis) : vue « objectifs atteints » à capturer.

**Valeur** : le premier niveau s'appelle **Niveau 0** (`objectifs.html:272`, `jouer.html:875`). Le remake démarre à `Level: 1` (`internal/game/state.go:76`) et numérote ces mêmes objectifs `n: 1` (`data/levels.yaml:1-8`). Objectifs identiques (1 campement + 50 fruits et légumes), seul le numéro est décalé d'un cran.

---

## 8. equipement — `/jeu/equipement.html[?id=]`

Remake : **non** (ancre `inventaire.html#equipements`).

Rétro (`[J]equipement.html:271-409`) : sous-menu Armes (`?id=11`) | Vêtements (`?id=15`) ; `#elements > div 339 px > #equipement-perso` : `#attaque-equipement` (« Attaque » / 5), puis `.element-equipe` (tête), `#defense-equipement` (« Défense » / 5), puis arme, veste, bouclier, main droite, pantalon, main gauche, (vide), pieds, (vide). Chaque case : image `media/7/images/equipement/<slot>_grand.gif` (tete, arme, veste, bouclier, maind, pantalon, maing, pieds — capturées), `.equipement-jauge`, « 0 % ». Une colonne droite `<div>` vide (liste des objets équipables). Règles `#equipement-perso` déjà dans style.css.

---

## 9. boutique — `/jeu/boutique.html`

Remake : oui (`boutique.tmpl`), en points fictifs, CSS `#npi-bq` reprise du rétro.

Rétro (`[J]boutique.html:264-367`) : page construite en JS. Produits : `guarana-5/15/40` (modèle 16, 1,99 / 4,99 / 9,99 €) et `pet-lapin-5/15` (modèle 312), images `media/7/data/boutique/guarana.jpg` et `lapin.jpg` (capturées). Case d'accord Stripe, historique d'achats, encart « Tu es dans le coma ? » si `?depuis=coma`. Tout le paiement est **[NPI]**.

Valeurs utiles :

- Graine de guarana : « Chaque graine redonne 50 % d'énergie à ton survivant **(quand son énergie est à 50 % ou moins)** ». Notre `graines_de_guarana` (`items.yaml:1711-1721`) donne +50 sans condition et `internal/game/use.go` n'a aucun test d'énergie. **Écart.**
- Pet de lapin : « sort ton survivant du coma immédiatement » : concorde (`items.yaml:3194-3203`, `leave_coma: true`).
- Le rétro ne vend que guarana et pet de lapin ; notre `data/shop.yaml` vend en plus thé, arbuste, valises et kits (choix assumé du remake, à garder).

Reprendre éventuellement l'encart « coma → pet de lapin » (lien depuis coma.html), sans prix en euros.

---

## 10. amis, liste noire, trouver un ami — `/jeu/amis.html`, `liste_noire.html`, `trouver_ami.html`

Remake : **non**.

Rétro (`[J]amis.html:269-306`) : `SupprimerAmi(id, nom, courante)` → `/jeu/supprimer_ami.html?ami=&nb=` ; `#message-information` « Vous avez **1/3 amis** et vous vous trouvez en **B-3** sur **Shaolan**. (`span#rechercheAmi` lien « Vous voulez chercher un ami? ») » ; sous-menu `#menu-fabrication` : 5 étoiles … 1 étoile, Nouveau (`?nb=5…0`), Liste noire. `trouver_ami.html:293-299` : `form#form-recherche-ami` POST (`login`, `submit` « Rechercher »). Valeur : **3 amis maximum** au niveau 0 (« 1/3 »).

---

## 11. carte et mini-carte — `/jeu/carte.html`

Remake : mini-carte = image entière de l'île réduite et décalée + `span` marqueurs (`layout_jeu.tmpl:90`, glue l. 15-20) ; grande carte = page normale (`carte.tmpl`).

Rétro (`[J]jouer.html:63-405`, `carte.css`) : `div#bloc-carte > li#carteli > a[href=# onclick=oc()] > div#carte` contenant **81** `div.element` de 10×10 px en flottant ; les cases découvertes portent la classe `<Île>-<Case>` (ex. `element Shaolan-B3` `:117`, `Shaolan-H6` `:345`), dont le fond est le sprite `images/carte/<île>.gif` (81 positions par île, `carte.css` lignes `.Inaho-A4 …`) ; la case courante est suivie de `div#position-actuelle > img ici.gif` (`:118`). `#image-campement` existe dans carte.css pour le campement. Le clic ouvre la grande carte en **popup** 700×700 (`divers.js`). Pendant le coma : `clic_carte.jpg` à la place (`[C]coma.html:70`). Le bloc est remplacé par AJAX après chaque action (`ajax.js:60`).

`carte.html` elle-même n'est pas capturée. Sprites `carte/*.gif` non capturés.

---

## 12. messagerie — `/jeu/messagerie.html[?id=0|1]`

Remake : **non**.

Rétro (`[J]messagerie.html:269-309`) : sous-menu Reçus (`?id=0`) | Envoyés (`?id=1`) ; `#etat-boite` « Messages stockés : 0/50 » ; `#liste-messages > .menu-messages > .message-non-lu > .courrier-table` (en-têtes Sujet, De, Reçu le, Actions) ; `.viewport` vide. Valeur : **50 messages** maximum. Écriture d'un message non capturée.

---

## 13. trocs — `/jeu/trocs.html`

Remake : **non**.

Rétro (`[J]trocs.html:269-303`) : `#message-information` « Vous êtes en **B-3** sur **Shaolan**. Vous pouvez encore effectuer **2** proposition(s) de troc. » ; `#liste-messages` avec en-têtes De, Position, Reçu le, Etat de la proposition ; `.viewport` vide. Valeur : **2 propositions** de troc restantes (par jour ?). Création d'un troc non capturée (pas de formulaire sur la page).

---

## 14. profil — `/jeu/profil.html`

Remake : **non**.

Rétro (`[C]profil.html:268-345`) : `#fond-inscription > img profil_vertical.jpg` (capturée) ; `.inscription` avec un `<style>` correctif rétro ; formulaire POST sans action (même URL) : « Informations de connexion » (Login + « (ID: n) », `ancienPassword`, `password`, `password2`), « Informations personnelles » (`joueur.email`), bouton « Valider » ; bloc « Soutien Patreon » **[NPI]** ; « Outil - Correcteur de compte » : liens `/jeu/reparer_compte.html` et `/jeu/vider_cache.html`.

`reparer_compte.html` (`[C]reparer_compte.html:266-277`) : « Votre compte ne comportait pas d'erreur » + texte et lien « Retour au jeu ».

---

## 15. options — `/jeu/options.html`

Remake : **non**.

Rétro (`[J]options.html:266-395`) : sections « Options graphiques » (désactiver les en-têtes flash `?action=flash`, désactiver les infobulles `?action=bulles`), « Option de jeu » (bloquer les demandes d'amitié `?action=amitie`), « Mode pause » (`Pause()` → `?action=pause` après confirmation), « Désinscription » (`Desinscrire()` → `?action=desinscription&id=…`, avec envoi d'un e-mail de confirmation). Images `desactiver-header_flash.jpg`, `desactiver-infos-bulles.jpg`, `bloquer_demande_amities.jpg`, `se-mettre-en-pause.jpg`, `se-desinscrire.jpg` (capturées). Le paragraphe Patreon de la désinscription (`:384`) est **[NPI]**.

Valeur : pause **3 jours** minimum ; pendant la pause, retour au campement, aucune perte de ressources, pas de maladie, pas d'attaque (`:362-363`).

---

## 16. accueil (news en jeu) — `/jeu/accueil.html`

Remake : la page publique `/public/accueil.html` existe (`accueil.tmpl`, SWF + inscription) ; pas de page de news en jeu.

Rétro (`[J]accueil.html:268-365`) : `#npi-news` avec la news du jour et les anciennes en `<details>`, bouton « J'ai lu, retour au jeu » (`/jeu/news-lue.jsp?id=68`), boutons Discord. Contenu entièrement rétro (2026) et en grande partie **[NPI]** ; ne pas copier les textes. Valeurs utiles (`:299`) :

- « L'énergie revient deux fois plus vite (**+30 % par heure**) » → la valeur de 2009 était donc +15 %/h.
- « Le coma ne dure plus qu'**une heure** ».
- « Équiper un objet remplace directement celui que vous portez ».
- « La page ne remonte plus après une action » (script de défilement, §0.8).
- « Les ruines chaque dimanche (et le mercredi pour les Fondateurs et Mécènes) » (mercredi = **[NPI]**).
- Quêtes de la lance empoisonnée et de la lanterne éternelle, carte au trésor, fosse à ours (`:300, 327`).

---

## 17. goodies et extras — `/jeu/goodies.html`, `/jeu/extras.html`

Remake : **non**.

**goodies** (`[J]goodies.html:287-339`) : « Fonds d'écran », `#wallpapers > .wallpaper` × 4, vignette + liens 800×600 … 1600×1200 ; le n° 2 a six couleurs (`changeWallpaper('blanc'|'bleu'|'jaune'|'noir'|'rose'|'vert')`). Les images des fonds 1 à 4 (version blanche du 2) sont capturées dans `assets/media/7/images/wallpapers/`. Page simple à reprendre telle quelle (contenu d'origine de 650km).

**extras** (« Mini-jeux », `[J]extras.html:269-393`) : trois tickets à gratter, **une fois par jour** chacun : « Le coffre d'abondance » (ressources, `grattageRessource`), « Le thé ça gratte ! » (sachets de thé, `grattageSachet`), « La stèle des aventuriers ! » (points d'aventure, `grattageAventure`), image `extra_grattertticket.jpg`, « Parties Restantes: 1 ». « Tir aux lapins » : jeu Flash, 1 partie de 60 s par jour, meilleur score de la semaine, palmarès le dimanche soir, lots aux 10 meilleurs le lundi matin ; tableau `#scorePersonnel`, classement `.classement` (noms de joueurs réels : ne pas copier), liens `classement_semaine_lapin.html` et `historique_lapin.html`. Le SWF du tir aux lapins et le contenu des tickets ne sont pas capturés.

---

## 18. CSS de bloc à ajouter

Fichiers d'origine dans `[A]media/7/css/` (aussi dans `2026-11-28-coma` et `-details`) :

| Fichier | Taille | Ce qu'il couvre | À faire |
|---|---|---|---|
| `carac/carac.css?v=1` | 7 règles | `#icone-energie/sante/faim/hygiene/soif/maladie`, `.icone-interrogation` (sprite `../../images/carac.gif`) | Copier vers `assets/media/7/css/carac/carac.css` + sprite |
| `nourrir/nourrir.css?v=1` | 18 lignes | `#manger`, `#manger-icone`, `#manger-champs`, `.manger-plus`, `.manger-champ`, `#icone-coquillage/fruit/poisson/viande`, variante `#manger-ruine` (sprite `nourrir.gif`) | Copier + sprite |
| `deplacement/deplacement.css?v=1` | 17 lignes | `#deplacement`, `#deplacement-fleche` (`fleches_deplacement_vertes.gif`), `-ruine` (`_grises.gif`), `#deplacement-case`, `#deplacement-texte`, `#meteo`, `a#d36…d43` en position absolue (top 201-284 px, left 38-123 px) | Copier + 2 sprites |
| `carte/carte.css?v=2` | 660 lignes | `#carte`, `.element`, `#position-actuelle`, `#image-campement`, `li#carteli` + 7 × 81 classes `.<Île>-<Case>` (sprites `carte/<île>.gif`) | Copier + 7 sprites |
| `equipement/equipement.css?v=1` | 25 lignes | `#inventaire-joueur` et ses 10 cases (sprite `equipement.gif`) | Copier + sprite |
| `style.css?v=2` | 3021 lignes | — | **Identique au nôtre**, rien à faire. Garder l'URL sans `?v=2` ou l'ajouter, au choix. |

Une fois ces fichiers en place avec le balisage réel, la glue de `layout_jeu.tmpl` l. 14-64 (mini-carte, jauges, `#deplacer`, `#jouer-top #equipement`, `#se-nourrir`, boutons d'action) est à supprimer. Les sprites manquent dans toutes les captures (ils ne sont appelés que par CSS) : il faut une capture complémentaire des URL `media/7/images/{carac,nourrir,fleches_deplacement_vertes,fleches_deplacement_grises,equipement}.gif`, `media/7/images/carte/*.gif`, `barre_etat_{jaune,rouge}_0[1-3].gif` (noms supposés), `menujeu.png` à jour (le nôtre vient de `archive/site/`).

JS à ajouter dans `assets/javascript/` : `mootools.js` (7101 lignes, licence MIT), `ajax.js`, `divers.js` (capturés dans `[A]javascript/`).

---

## 19. Ce que le rétro a et que nous ne copions PAS

- **Patreon** : badge `li.patreon-badge` + `badge-soutenir.png` dans `#menu-jeu` (`jouer.html:474`) ; popup `#npi-patreon-trouve` + XHR `/patreon/rappel.html` et lien `/patreon/lier.html` (`:490-510`) ; bloc « Soutien Patreon » du profil (`profil.html:328-334`) ; paragraphe Patreon de la désinscription (`options.html:384`) ; ruines du mercredi pour Fondateurs et Mécènes, tirage Patreon (news).
- **Nemo Point Island** : encart `#cadre-droite > #ile-npi` (`:420-433`) et son style (`:48`) ; bandeau `#decor-npi` (`:995-1005`) ; liens infolettre ; mentions « Soutenir Nemo Point Island » dans les news.
- **Paiement réel** : boutique Stripe (case d'accord, prix en €, `jeton`, `op=acheter`, historique d'achats, « Mode test », carte de test) (`boutique.html:264-367`) ; lien « Conditions de vente » du pied ; pages `/public/boutique.html` et `/public/conditions_vente.html`.
- **Identité de l'éditeur** : pied légal Studio Dekronia (NEQ, adresse, e-mail) (`:1007`), liens Crédits et Contact dekronia.com, texte « Studio Dekronia n'est pas responsable… » de l'avertissement wiki.
- **Discord** et contenu des news 2026 (`accueil.html`), pastille « Nouveau » sur News.
- **`Menu_Haut_Connecte_2026.png`** et le style qui le place : image rétro ; garder notre `Menu_Haut_Connecte.png` d'origine (ajouter Options/Profil seulement si l'image d'origine a ces zones).
- **Données personnelles** visibles dans la capture (login, identifiant numérique et e-mail du compte, noms d'autres joueurs dans les classements et les news) : ne jamais les reprendre.

---

## 20. Valeurs de jeu : écarts et concordances

| Valeur | Rétro (source) | Remake | Statut |
|---|---|---|---|
| Durée du coma | 1 h (`[C]coma.html:272`) ; changement rétro (`[J]accueil.html:299, 327`) ; 2009 : 4 h | `coma.duration: 4h` (`config.example.yaml:27`, `config.go:54`) | **Écart, décision** : V2 = 4 h, rétro = 1 h |
| Réveil du coma | Énergie 100, autres 50, aucune perte de ressources, réveil au campement (`coma.html:272-280`) | `wake_vitals: 50`, énergie 100 | Concorde |
| Récupération d'énergie | « +30 % par heure », « deux fois plus vite » (`accueil.html:299`) → 2009 : +15 %/h | 30 toutes les 30 min = **60 %/h** (`config.example.yaml:18-20`, `config.go:51-52`) | **Écart** : 2× le rétro, 4× la V2 |
| Premier niveau | « Niveau 0 » (`objectifs.html:272`, `jouer.html:875`) | `Level: 1` (`state.go:76`), `levels.yaml` `n: 1` | **Écart** de numérotation |
| Objectifs du premier niveau | 1 campement + 50 fruits et légumes | idem (`levels.yaml:1-8`) | Concorde |
| Attaque / Défense de base | 5 / 5 à Santé 50 % sans équipement | `floor(santé/10)` | Concorde |
| Effets des aliments | coquillage F+1 H−1 ; fruit F+1 S+1 ; poisson Sa+1 F+2 H−1 ; viande Sa+2 F+5 H−2 | `resources.yaml` | Concorde |
| Pertes à 0 % | Faim −1 santé/h, Soif −2/h, Hygiène −1 toutes les 2 h | `advance.go:55-65` | Concorde |
| Libellés des jauges à 50 % | Amoché, Fringale, Attire les mouches, Gorge sèche | `game.go:118-122` | Concorde |
| Thé de départ | 50 sachets | `start.tea: 50` | Concorde |
| Graine de guarana | +50 % énergie **si énergie ≤ 50 %** (`boutique.html:300`) | +50 sans condition | **Écart** |
| Fabrication | fabrique automatiquement les intermédiaires manquants (`fabrication.html__id=16:271`) | à vérifier (`craft.go`) | À vérifier |
| Carte au trésor | recette 4 morceaux → carte (`fabrication.html__id=16:318-374`) ; objets 280-283 (morceaux) et 284 (carte), `fabricable=284` | recette extraite du wiki, ids et icônes de la capture (`quest.go`) | Concorde |
| Morceaux de carte : obtention | selon le wiki, tirés au hasard en se déplaçant, après le Vieux parchemin pirate | non modélisée : les morceaux sont introuvables en jeu (`extract-log.md`) | **À suivre (plan 4)** |
| Recettes visibles au niveau 0 | fabrication.html n'affiche que la carte (Objets) ; Armes, Bidouilles, etc. vides | `Craftable` montre ce qui n'a pas de livre : la brique et la lance empoisonnée (le wiki ne leur donne aucun livre) | **Écart `guess`** : données laissées telles quelles, faute de source |
| Actions du site de crash | Chercher des survivants, Rechercher de la tôle, Rechercher du tissu, Rechercher un objet civilisé | Ramasser des tôles, Ramasser du tissu | **Écart** (noms + 2 actions manquantes) |
| Aptitudes visibles au niveau 0 | 6 (Appel à l'aide, Bivouaque, Chasse, Maîtrise de la nature, Pêche, Recherche) | 20 | **Écart** d'affichage |
| Amis | 3 maximum (« 1/3 », niveau 0) | — | Info |
| Trocs | 2 propositions restantes | — | Info |
| Messagerie | 50 messages stockés maximum | — | Info |
| Pause | 3 jours minimum | — | Info |
| Mini-jeux | 3 tickets à gratter par jour, tir aux lapins 1 × 60 s par jour | — | Info |
| Équiper | remplace directement l'objet porté (changement rétro) | à vérifier | À vérifier |

---

## 21. Liste de recalage priorisée (le plus visible d'abord)

1. **Gabarit — CSS et JS** : ajouter les 5 CSS de bloc et `mootools.js`, `ajax.js`, `divers.js` dans `layout_jeu.tmpl`. Source : `[J]jouer.html:36-45`, `[A]media/7/css/*/`, `[A]javascript/`.
2. **Sprites manquants** : capture complémentaire de `carac.gif`, `nourrir.gif`, `fleches_deplacement_vertes.gif` / `_grises.gif`, `equipement.gif`, `carte/<île>.gif` × 7, `barre_etat_jaune_*` / `rouge_*`. Sans eux, les points 3 à 6 restent à moitié faits. Source : URL dans `carac.css:1-7`, `nourrir.css:3-19`, `deplacement.css:2-3`, `equipement.css:4-25`, `carte.css:6+`.
3. **jouer — bloc déplacement** : remplacer `#position-div/#deplacer` par `#deplacement > #deplacement-fleche (a#d36…d43) + #deplacement-case + #deplacement-texte + #meteo`. Source : `[J]jouer.html:600-625`.
4. **jouer — jauges** : `#icone-*`, libellé « Energie », GIF `barre_etat_*` (240 px / 160 px max), `#survivant-*`, boutons « ? » avec les alertes, `#maladie` dans `#stats-joueur`. Source : `[J]jouer.html:626-756`.
5. **jouer — équipement** : remplacer `#equipement` par `#inventaire-joueur` (10 cases). Source : `[J]jouer.html:758-832`, `equipement.css`.
6. **Mini-carte** : 81 `div.element` + classes `<Île>-<Case>` + `#position-actuelle > ici.gif` + `#image-campement`, popup `oc()` ; `clic_carte.jpg` pendant le coma. Source : `[J]jouer.html:63-405`, `[C]coma.html:70`, `carte.css`.
7. **jouer — Se nourrir** : `#manger` + `form#seNourrir` POST `/jeu/se_nourrir.html` (`coquillages`, `fruits`, `poissons`, `viandes`), 4 champs toujours visibles, stock au-dessus, envoi par l'icône. Source : `[J]jouer.html:914-969`.
8. **jouer — actions** : `#actions-environnement` / `#actions-objet`, liens `a#<id>` + img 60×60 + infobulle ; `#resultat > fieldset > #loading + #bloc-resultat-message`. Décider : (a) AJAX `GET /jeu/action.html?id=` avec réponse `###RAWR###` (fidèle, exige une route GET qui modifie l'état et une autre protection CSRF), ou (b) garder nos POST mais avec le balisage réel. Source : `[J]jouer.html:835-866`, `ajax.js:1-93`.
9. **jouer — objectifs** : légende sans « Actualiser », images 60×60 (possession) et 45×45 + reste (ressource). Source : `[J]jouer.html:870-913`.
10. **Niveau 0** : démarrer au niveau 0 (ou afficher `Level-1`) pour que « Niveau 0 - Objectifs restants » corresponde. Source : `[D]objectifs.html:272`, `[J]jouer.html:875`.
11. **`#menu-extras`** : Jouer, Amis, Messagerie, Trocs, Boutique, Mini-jeux, Fond d'écran ; retirer Inventaire, Fabrication, Campement, Aptitudes, Carte, Déconnexion (Admin : à garder en plus, hors fidélité). Source : `[J]jouer.html:406-415`.
12. **`#menu-jeu`** : liens vers `objectifs.html`, `artefacts.html`, `livres.html`, `equipement.html`, `bidouilles.html`, `outils.html`, `objets_quete.html` ; liens sans texte avec `affiche()` ; `class="active"` sur la page courante ; retirer `adevotion` (ou le masquer comme le rétro, largeur 560 px). Source : `[J]jouer.html:473-486, 46`.
13. **`#main-menu-div`** : ajouter `mma6` Options et `mma7` Profil (et `mma1` News si l'on fait une page de news). Source : `[J]jouer.html:436-442`.
14. **Bannière** : `div#environnement > object#banniereobj` (SWF d'environnement par terrain, `wmode=transparent`). Les SWF d'environnement ne sont pas dans nos assets (1 seul capturé : `data/environnements/17/4982376.swf`). Source : `[J]jouer.html:446-469`.
15. **coma.html** : créer la page (textes, images, lien `/jeu/sortir_coma.html`) et y rediriger pendant le coma. Source : `[C]coma.html:268-309`.
16. **Durée du coma et récupération d'énergie** : trancher (rétro 1 h et +30 %/h, ou V2 4 h et +15 %/h). Dans les deux cas, 30 %/30 min est faux. Source : `[C]coma.html:272`, `[J]accueil.html:299`.
17. **Actions du site de crash** : renommer en « Rechercher de la tôle » / « Rechercher du tissu » et ajouter « Chercher des survivants » et « Rechercher un objet civilisé » (valeurs à sourcer). Source : `[J]jouer.html:841-847`.
18. **Pages d'inventaire séparées** : `inventaire.html?id=` (4 catégories de ressources), `artefacts.html?id=` (7), `bidouilles.html?id=` (10), `livres.html`, `outils.html`, `objets_quete.html`, `equipement.html?id=` (2), avec `#menu-fabrication` ; « N en stock », lien « utiliser » (`/jeu/utiliser.html?id=`), description sans nom en gras. Il faut ajouter des sous-catégories aux données. Source : `[D]inventaire.html:268-274`, `[D]artefacts.html:268-317`, `[D]bidouilles.html:270-282`, `[J]equipement.html:275-409`.
19. **objectifs.html** : créer la page (`#message-information` + `#cadre-objectif > .cadre-sous-objectif`), y déplacer le passage de niveau. Source : `[D]objectifs.html:268-372`.
20. **aptitudes** : n'afficher que les aptitudes débloquées, ajouter les descriptions, « Niveau N », nom « Bivouaque », retirer les objectifs de cette page. Source : `[D]aptitudes.html:274-717`.
21. **fabrication** : sous-menu par catégorie (Armes, Artefacts, Bidouilles, Objets, Outils, Vêtements), balisage `.fabrication-element-gauche` / `.nbr_fabrication` / `.nbr_ingredients` / `.presentation-element`, formulaire POST `/jeu/fabriquer_objet.html` (`quantite`, `fabricable`), confirmation et fabrication des intermédiaires ; ajouter la carte au trésor et les 4 morceaux. Source : `[D]fabrication.html__id=16:271-394`.
22. **campement sans campement** : afficher seulement `pasdecampement.jpg`. Source : `[D]campement.html:267`.
23. **Graine de guarana** : n'agir que si l'énergie est ≤ 50 %. Source : `[J]boutique.html:300`.
24. **Boutique** : lien depuis coma (« Tu es dans le coma ? ») vers le pet de lapin, sans euros. Source : `[J]boutique.html:344-350`.
25. **Pages sociales** (amis, liste noire, trouver un ami, messagerie, trocs) : à créer si le multijoueur est dans le périmètre ; maxima 3 amis, 50 messages, 2 trocs. Source : `[J]amis.html`, `messagerie.html`, `trocs.html`, `trouver_ami.html`.
26. **profil et options** : profil (mot de passe, e-mail, réparer le compte) et options (infobulles, en-têtes flash, amitié, pause 3 jours, désinscription), sans Patreon. Source : `[C]profil.html:268-345`, `[J]options.html:266-395`.
27. **goodies** : page des fonds d'écran (images capturées). **extras** : tickets à gratter et tir aux lapins, plus tard (contenus non capturés). Source : `[J]goodies.html:287-339`, `[J]extras.html:269-393`.
28. **Captures complémentaires** à prévoir : sprites (point 2), `carte.html`, `combat.html`, coma en cours, réponse brute de `action.html` et `refresh_objectif.html`, une page d'inventaire non vide (balisage des listes de ressources, livres, outils, objets de quête), un objet équipé, un campement installé, l'augmentation d'une aptitude, les objectifs atteints.

## Relevés en jeu (2026-11-28, compte du propriétaire, Shaolan)

| Heure | Action | Résultat | Énergie après |
|---|---|---|---|
| 12:20 | Rechercher de la tôle (site de crash B-3) | 10 tôles | 95 % |
| 12:20 | Rechercher de la tôle | 4 | 90 % |
| 12:21 | Rechercher du tissu | 5 | 85 % |
| 12:21 | Rechercher de la tôle | 2 | 80 % |
| 12:22 | Rechercher un objet civilisé | « Vous n'avez rien trouvé » | 75 % |
| 12:22 | Rechercher du tissu | 1 (« 1 tissu ») | 70 % |
| 12:22 | Chercher des survivants | « Vous n'avez trouvé aucun survivant » | 65 % |
| 12:23 | Rechercher de la tôle | 9 | 60 % |
| 12:23 | Rechercher du tissu | 6 | 55 % |
| 12:27 | Déplacement ouest → Jungle (B-2) | — | 53 % (**coût 2 %**) |
| 12:27 | Installer son campement | « Vous récupérez 1 campement » | 48 % (**coût 5 %**, le wiki disait 0) |
| 12:27 | Cueillir des fruits | 7 fruits et légumes | 43 % |
| 13:02–13:04 | Cueillir des fruits ×6 (B-2) | 10, 8, 4, 4, 4, 8 | 43 → 13 % |
| 13:08 | Passer le niveau (`/jeu/niveau_suivant.html`, lien image `objectif_passeniveau.jpg` dans `#objectifs`) | « Bravo, vous avez passé un niveau ! » | 13 % (gratuit) |
| 13:09 | Inventaire | tissu 12, tôle 25, fruits 69 ; fruits « Périssables : 5 unités perdues chaque jour » | — |
| 13:09 | Objectifs niveau 1 | Posséder 50 feuille, 50 bois, 50 pierre, 1 abri de fortune, 1 récupérateur d'eau | — |
| 13:09 | Campement niveau 1 | abri de fortune (10 feuille, 10 pierre, 10 bois, « Sécurité du campement : +5 points ») ; hamac sans coût affiché (« récupérer 100% d'énergie une fois par jour ») ; `GET /jeu/fabriquer_campement.html?id=73` (abri), `?id=405` (hamac) | — |
| 13:09 | Campement | « Résistance aux maladies : 0% », « Durée du feu de camp : éteint », « Sécurité du campement : 0 » ; 6 points d'aptitude à dépenser | — |
| 13:04–13:11 | Énergie | 13 % stable pendant 7 min | — |
| 13:13 | Se nourrir 20 fruits | « Vos caractéristiques ont été modifiées : Faim : 20 Soif : 20 » | 13 % |
| 13:10 | Construire hamac (`fabriquer_campement.html?id=405`) | « Vous avez fabriqué 1 hamac », gratuit ; action « Faire une sieste dans le hamac (1 fois par jour) » sur la page campement, `GET /jeu/actionner.html?id=6644` (id de l'élément) | 13 % |
| 13:13 | Ramasser des feuilles | 9 | 8 % |
| 13:20 | Sieste dans le hamac (`actionner.html?id=6644`) | « Une bonne sieste enfin ! Vous récupérez 100% d'énergie et 20% de santé. » | 8 → 100 % |
| 13:14–13:20 | Énergie | 8 % stable pendant 6 min | — |
| 13:28–13:43 | Énergie | 15 % stable | — |
| 14:19 | Énergie au cycle suivant | 45 % : **+30 % d'un coup au passage de 14:00** (aucune hausse entre 13:04–13:11, 13:14–13:20, 13:28–13:43) → régénération par palier horaire de +30 %, pas continue | 45 % |
| 14:19–14:21 | Ramasser du bois ×5 | 8, 9, 4, 5, 10 | 45 → 20 % |
| 14:21 | Ramasser des feuilles | 6 | 15 % |
| 19:22 | Construire abri de fortune (`fabriquer_campement.html?id=73`) | « Vous avez fabriqué 1 abri de fortune » ; campement : « Sécurité du campement : 5 », abri « Solidité: 50 » ; lien « Evoluer » vers l'abri en bois (100 feuille, 100 pierre, 100 bois) | 34 % (gratuit) |
| 19:22 | Constructions disponibles (niveau 1) | barrière en bois `id=76` (5 feuille, 10 pierre, 50 bois), digue de retenue `211` (10, 10, 50), douche `74` (5, 5, 20), muret de pierre `218` (50 pierre, 25 silex, 10 bois), protège feu `224` (5 tissu, 30 pierre, 5 bois), récupérateur d'eau `75` (50 feuille, 5 pierre, 10 bois), toit de feuilles `77` (50, 5, 20) ; ordre alphabétique | — |
| 21:44 | Construire récupérateur d'eau (`?id=75`) | objectif restant « pierre 3 » → « pierre 8 » : l'objectif « Posséder 50 pierre » compte le stock, que la construction a consommé | 94 % (gratuit) |
| 21:46 | `GET /jeu/niveau_suivant.html` objectifs non remplis | bloc résultat « joueurManager.nonPassageObjectif inconnue ! » (clé de traduction manquante du rétro) | 94 % |
| 21:54 | Passer le niveau 1 | « Bravo, vous avez passé un niveau ! » ; niveau 2 : manuel de couture 1, pantalon en tissu, veste en tissu | 48 % |
| 29/11 00:21 | Déplacement sur la case du manuel (tour de Shaolan) | « Vous récupérez 1 manuel de couture 1 » ; d'autres trouvailles en marchant : « Vous récupérez 1 barre de céréales » (01:08), « 1 vieux parchemin pirate » (02:26) | 2 % |
| 29/11 nuit | Déplacement vers l'eau | « Vous ne pouvez pas vous déplacer sur l'eau sans barque. » ; hors carte : « Impossible de se déplacer dans cette direction. » ; un déplacement réussi n'affiche aucun résultat | — |
| 29/11 17:06 | Construire douche (`?id=74`) | « Vous avez fabriqué 1 douche » ; actions du campement : `actionner.html?id=6644`, `18610`, `9069` | 31 % (gratuit) |
| 29/11 22:59 | `fabrication.html` | sans `?id`, seulement le menu Armes (11) · Artefacts (7) · Bidouilles (12) · Objets (16) · Outils (13) · Vêtements (15) | — |
| 29/11 23:00 | `fabrication.html?id=15` (Vêtements, couture 1) | calot `fabricable=262` (20 tissu), chaussettes `251` (30), gant droit `260` (10), gant gauche `261` (10), pantalon `80` (50), veste `81` (100) ; formulaire POST `fabriquer_objet.html` (quantite, fabricable) | — |
| 29/11 23:01 | Fabriquer pantalon puis veste | « Vous avez fabriqué <b>1 unité(s) de pantalon en tissu</b> » (gras sur la quantité et le nom seulement) ; aucune énergie | 100 % |
| 29/11 23:05 | `equipement.html?id=15` | colonne droite : image, lien GET `equiper.html?id=80` « équiper », « 1 en stock », description « Un pantalon en tissu fait main. », « Solidité : 15 \| Défense : +2 » (veste : « Une veste en tissu faite main. », « Solidité : 15 \| Défense : +3 ») | — |
| 29/11 23:08 | `GET equiper.html?id=80` puis `81` | renvoie la page équipement ; Défense 6 → 11, cases pantalon et veste à 100 % | — |
| 29/11 23:09 | Objectifs niveau 2 | « Etre équipé d'un(e) pantalon en tissu » / « veste en tissu » (le wiki dit « Posséder ») ; passage : niveau 3 = livre d'armes 1, 25 viande, être équipé d'une fronde | 100 % |
| 29/11 23:15–23:29 | Chasser ×8 au campement (B-2, Chasse 0) | **8 rencontres sur 8**, toutes une araignée matoutou (attaque 5–10, vie 17–23) ; `action.html` répond 11 puis `combat.html` (page à part) | 5 % chacune |
| 29/11 23:15–23:29 | Feuille de combat (`combat.html`) | le **joueur frappe en premier**, de 0 à son attaque (0 : « Vous frappez mais ratez lamentablement votre coup ») ; l'animal de 0 à son attaque (0 : « L'animal frappe mais rate son coup »), paré jusqu'à la défense, sinon « Vous perdez N point(s) de vie » (10 contre 8 : 2) ; l'animal meurt quand le total atteint sa vie (20 sur 20) et ne riposte pas ce round-là ; 5 rounds, puis « Vous n'avez pu abattre votre adversaire, l'animal fuit avec N points de vie » ; « Votre santé est de N% à l'issue du combat » | — |
| 29/11 23:26 | Victoire | « L'animal est mort, vous gagnez l'affrontement », « Belle chasse, vous récupérez 1 unité(s) de viande », « Belle chasse, vous récupérez **2** unité(s) de point d'aventure » (le wiki n'en donne aucun) | — |
| 29/11 23:15–23:29 | Usure | veste et pantalon (solidité 15) détruits en 5 combats : « veste en tissu a été détruit(e). » ; la défense passe de 11 à 8 | — |
| 29/11 23:45 | Combat à 28 % de santé | attaque 2, défense 2 (santé/10) ; « Votre adversaire a été trop puissant cette fois, vous êtes dans le coma », « Vous ne perdez aucune ressource suite à ce coma », « … ramené à votre campement dans un délai de 1 heure », « … santé globale moyenne », sur `combat.html` | — |
| 30/11 00:55 | Sortie du coma, puis manger 10 fruits sans fruits | « Amoché » ; « Vous n'avez pas assez de fruits! » | 100 % |

Constats :
- Chaque action de ramassage coûte 5 % d'énergie, déplacement 2 % (jungle).
- Plages observées : tôle 2–10, tissu 1–6, fruits 7.
- Message singulier « 1 tissu » vs pluriel « N unités de tissu ».
- Niveau 0 = objectifs « campement » + « 50 fruits et légumes » ; le compteur affiche le reste (50 → 43).
- Jungle sans outil : Chasser, Cueillir des fruits, Installer son campement, Ramasser des feuilles, Ramasser des ossements, Ramasser du bois (pas de « couper »).
- Actions = `GET /jeu/action.html?id=<id>&t=<ms>` (AJAX), puis `GET /jeu/refresh_objectif.html?t=<ms>`.
- Énergie : 100 % à 12:07 (réveil), aucune régénération visible entre 12:07 et 12:25. **Régénération par palier : +30 % d'un coup à chaque heure pleine** (heure de Paris ; 15 % → 45 % au passage de 14:00, aucune hausse entre deux heures pleines). Pas de régénération continue.
- **Réserve sur le palier horaire (revue de la tâche 4)** : l'énergie est à 43 % à 12:27 et toujours à 43 % à 13:01 (heure de Paris), donc **pas de palier à 13:00** ; le seul palier vu (+30) se situe entre 13:43 et 14:19. L'« heure pleine » est donc contredite. Hypothèses ouvertes : palier toutes les 2 h aux heures paires, ou toutes les N heures depuis un instant de référence (réveil du coma à 12:07). **Tranché par les relevés suivants : palier à chaque heure pleine.** 15:53 → 15 %, 15:06 → 45 % (palier de 15:00) ; 15:59:23 → 15 %, 16:01:48 → 45 % (palier de 16:00, relevé ciblé). Paliers vus à 14:00, 15:00 et 16:00 ; 2 h est exclu. Seule exception : aucun palier à 13:00, 53 min après le réveil du coma (12:07) — peut-être un premier palier différé après le réveil, à revérifier au prochain coma. Le remake les rend paramétrables (`energy.tick`, 1 h par défaut, `guess`, alignement sur les multiples du palier depuis minuit local ; `since_wake` non implémenté).
- Feuilles : un 10 a été observé à 12:24:08Z, la plage est 1–10 (et non 1–9). Fruits : minimum observé 4, 1 est un `guess`.
- Hamac : construction gratuite au niveau 1, sieste 1 fois par jour : +100 % d'énergie, +20 % de santé (texte « Une bonne sieste enfin ! Vous récupérez 100% d'énergie et 20% de santé. »).
- Fruits et légumes : « Périssables : 5 unités perdues chaque jour ».
- Niveau 1 : objectifs « Posséder » 50 feuille, 50 bois, 50 pierre, 1 abri de fortune, 1 récupérateur d'eau ; passer le niveau ne coûte pas d'énergie.
- Plages : fruits 4–10, feuilles 1–10, bois 1–10, pierres (colline) 1–10 vus (10, 8, 6, 9, 8, 3 à 20:49–20:51) (« 1 bois », « 1 feuille », « 1 pierre » au singulier).
- Déplacement : 2 % aussi vers et dans la plaine (B-3 → B-4 → B-5) et vers la colline (B-6).
- Jauges : faim et soif −1 point (sur 100) par heure environ, hygiène −2 (relevés de 14:40 à 16:06, `w` des petites barres sur 160 px).
- Carte de Shaolan, 50 cases vues sur le rétro (nom affiché dans « position ») :
  - A9 est de l'eau (refus depuis A8 et B8) et H7 s'affiche « Jungle » : corrigé dans `internal/extract/grids/shaolan.txt`. La carte compte alors 67 cases terrestres et 14 maritimes, comme la légende de l'image d'origine.
  - D4 (pirogue du Haka) est refusée « sur l'eau sans barque » depuis C3 et C4, alors que le forum dit la case devenue terrestre à l'arrivée du Haka (`forum:19035.8`, 11/2007). Non corrigé : peut-être que le Haka n'est pas présent sur le rétro en ce moment.
  - Noms affichés différents du terrain : B7 « Grotte » (grotte humide chez nous), C2 « Jungle » (statue de l'Ancien), D8 « Marae huna » (ruine : nom de la ruine de Shaolan, `wiki:Ruines`), G7 « Clairière » (arbre creux). Non corrigé : les lieux spéciaux sont peut-être masqués hors événement ou quête.
  - Trouvailles aléatoires en marchant (barre de céréales, vieux parchemin pirate) : à comparer avec le remake.

- **Campement, constructions et évolutions** (joueur/pages `crawl-jeu_campement.html`, `…2026-11-28T18-22-26-220Z…`,
  `…2026-11-28T20-44-38-566Z…`, `…2026-11-29T17-06-52-228Z…`, `…2026-11-29T22-59-38-622Z-goto-jeu_campement.html`) :
  - Corrigé : « Constructions disponibles » listait à plat ~70 éléments (toute recette de campement sans livre). Le rétro
    n'offre que l'abri de fortune et le hamac sans élément, puis, l'abri construit, le premier élément des sept autres chaînes
    (barrière en bois, digue de retenue, douche, muret de pierre, protège feu, récupérateur d'eau, toit de feuilles), et un
    élément construit passe dans « Elements de votre campement » (`game.Buildable`). Les éléments suivants ne s'obtiennent
    que par « Evoluer ». guess : les éléments à livre (atelier de poterie, forge, presse, bassins, alambic) attendent aussi
    l'abri ; un monument n'est offert qu'avec ses 40 points de dévotion (la capture n'en montre aucun, alors que tout joueur
    a le journal des anciens).
  - Corrigé : « Elements de votre campement » reprend le balisage du rétro : infobulle « <b>nom</b><br />Solidité: N »
    (« <b>hamac</b> » seul), coûts de l'élément suivant, bloc `campement-element-evolution` avec
    `lien-evoluer` → `/jeu/evoluer_campement.html?id=<id de l'élément possédé>` et l'image de l'élément suivant à droite ;
    le hamac n'a ni coûts ni évolution. Nouvelle route `GET /jeu/evoluer_campement.html` (mêmes gardes que
    `fabriquer_campement.html`) : prend la recette de l'élément suivant et remplace l'élément (`game.Evolve`). guess : le
    message (« Vous avez fabriqué 1 abri en bois », comme une construction), les refus, et l'absence du bloc « Evoluer » tant
    que les conditions du wiki pour le niveau suivant ne sont pas remplies.
  - Corrigé : descriptions des sept éléments de la capture (douche, récupérateur d'eau, barrière, digue, muret, protège feu,
    toit de feuilles) ; ordre des coûts tissu, feuille, pierre, silex, bois ; sécurité = somme des « Sécurité : +N » du wiki
    (guess ; 5 sur la capture avec abri, douche, hamac et récupérateur).
  - Corrigé (guess) : sans campement, un refus de `fabriquer_campement.html` était perdu ; il s'affiche au-dessus de
    `pasdecampement.jpg`.
- **Icônes trop grandes** (campement et `fabrication.html?id=15`) : le remake affiche les images du wiki (60×60, et 250×250
  pour le récupérateur d'eau filtrée, le toit de bois renforcé et le toit en tôle renforcé), là où le rétro a deux icônes par
  objet : une grande (inventaire, produit, élément de campement) et une petite dans les lignes d'ingrédients
  (`objets/7/61507078.gif` pour le tissu de la fabrication, `objets/7/58576106.gif` dans l'inventaire). Les gifs du rétro vus
  dans les captures (33 couples nom/chemin : abri de fortune 73, abri en bois 78, barrière en bois 76, digue 211, douche 74,
  douche fermée 195, hamac 405, muret 218, protège feu 224, récupérateur d'eau 75 et propre 196, toit de feuilles 77, bois 2,
  feuille 4, pierre 3, silex 9, tissu 7, tôle 11, viande 10, fruits et légumes 5, vêtements en tissu 80, 81, 251, 260–262) ne
  sont ni dans `joueur/pages/crawl-*` ni dans l'archive, sauf fruits et légumes (objets/5) ; non téléchargés. Corrigé (guess) :
  `layout_jeu.tmpl` borne les images `/wiki-img/` à 60 px (produits, éléments), 25 px dans les lignes d'ingrédients (taille des
  petites icônes archivées, objets/280–283 et 309) et 40 px pour l'élément suivant d'« Evoluer ». Le titre de la section
  Vêtements devient « Fabriquer des vêtements en tissu », comme la capture (seule section vue, avec le manuel de couture 1).
