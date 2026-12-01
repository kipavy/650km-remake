# Mécaniques cachées de 650km (V2) — état de la recherche

Date : 2026-11-27. Cible : fin de V2 (ce que reproduit 650km rétro, ouverture le 28/11/2026).

## Méthode et conventions

- **Sources lues** : wiki Fandom (`sources/wiki/pages/Main/*.wiki`), forum SMF archivé (`archive/forum/`, converti en texte, ~6 400 fichiers dont ~150 `printpage`), page d'inscription rétro (`sources/site/public/inscription.html`), données actuelles (`data/*.yaml`, `config.example.yaml`).
- **Citations** : `forum:<topic>` = fichier `archive/forum/*topic=<topic>*.html` (le préfixe `PHPSESSID=…` est omis), désormais converti en texte dans `sources/forum/<topic>.txt` (`forum:<topic>.<N>` = message `#N`) ; `wiki:<Page>` = `sources/wiki/pages/Main/<Page>.wiki`. La date entre parenthèses est celle du message, pas de la capture.
- **Confiance** : **sûr** = règle écrite par un dev/admin ou par l'aide officielle, sans contradiction ; **probable** = aide communautaire (Vieux Sage, wiki) ou plusieurs joueurs concordants ; **hypothèse** = déduit ou indice isolé.
- **Recommandations** : toute valeur non sourcée est marquée `guess`.
- **Chronologie utile** : V1 2006 → V2 le 01/08/2007 → points d'aventure (PA) 11/2007 → ruines V2 07/2008 → amis refaits 01/10/2008 → Réveil des Anciens 28/09/2009 → peu d'évolutions après 2013 → fermeture 01/08/2019. Le forum archivé couvre surtout 2007-2009 (≈ 7 000 pages datées), très peu 2013-2019. Les aides « Grimoire » ont été rédigées en 2008 mais étaient encore en ligne telles quelles en 2016-2017 (captures du 11/09/2016 et du 02/07/2017).

---

## 1. Ramassage

### Connu

- **Coût** : action 5 % d'énergie, déplacement 2 % (sûr). `forum:46409` (Grimoire, capture 2017) : « 5% pour une action et 2% pour un déplacement ». V1 (2006) : 10 % et 5 % (`forum:130`, « 5% c'est le coût d'un déplacement »), donc hors cible.
- **Formule de quantité (normale)** : base aléatoire **1 à 10**, multipliée par (1 + somme des bonus en %) (sûr). Angelstar, alias Alain Truffier (dev), `forum:19402.50` (30/11/2007) : « vous pourrez donc ramasser entre 1 et 10 + 240% de bonus ». Et `forum:19402.100` : « Chaque point que vous mettez dans scout vaux 2% de bonus » ; « avec 30 points de scout un maximum de 16 ». 10 × 1,6 = 16, donc multiplicatif.
  - Exemple de la FAQ V1 (`forum:654`, 2007) : « si vous récuperez de base 5 et que vous avez 10 +30 % de bonus (donc 40%) vous récuperez 5 + 2 (40%) = 7 » (même formule).
  - **Arrondi** : non tranché. Une FAQ joueur (`forum:5750`) affirme qu'un +30 % est « arrondi selon les lois mathématiques » et donne une table incohérente. Hypothèse : arrondi au plus proche.
- **Bonus d'aptitudes** :
  - Scout : +2 %/point sur bois, feuille, pierre (sûr, `forum:19402.100`, même message). Le dev a aussi dit que Scout avait été revu à la hausse lors du passage en V2 (« revue à la hausse lors de la mise en place de la V2 », `forum:19402.50`).
  - Maîtrise de la nature : « Chaque point donne 2% de bonus au résultat des compétences élémentaires » (texte de jeu V1 cité dans `forum:654`). Elle n'agit pas sur Scout : un modérateur écrit « Maitrise de la nature ne joue pas sur l'aptitude scout » (`forum:19402.50`, réponse #95).
  - Maîtrise de l'eau : quantité de coquillages. Maîtrise de la terre : fruits et légumes, os (`forum:42408`, Vieux Sage 2008). Depuis le 24/03/2011, Maîtrise de la terre, Maîtrise de la nature et Symbiose s'appliquent aussi à l'argile et aux algues (`forum:559`, news du 24/03/2011). Aucun chiffre par point n'est sourcé pour ces trois aptitudes (hypothèse : 2 %/point comme Scout).
  - Aptitudes des Anciens (Colonisation, Symbiose, Main guérisseuse) : bonus de quantité sans chiffre (`wiki:Aptitudes`).
- **Bonus des artefacts** : ils s'additionnent s'ils sont différents ; deux exemplaires du même ne se cumulent pas (sûr). `forum:46409` : « vous ne pourrez pas vous équiper de deux masses ». Le maximum cité par le dev pour la tôle est 140 % (`forum:19402.50`). Machette à bois : +10 % de bois pendant 5 jours (`wiki:Artefacts de ressource`). Durées des artefacts comptées en heures de jeu (`forum:1101` : « Ne pas mettre un objet quand on a 100% de fatigue cela fait perdre 7 heures d'utilisation »).
- **Quantité « haute »** (Couper du bois/feuilles avec hache + Bûcheronnage ; Excaver avec pioche + Excavation) : aucune formule officielle.
  - Joueurs : « Bucheronnage MAX => 60 » (`forum:26475.100`, 08/02/2008) ; « vous avez 35 bois en un seul clique » (`forum:11013.50`).
  - Pendant l'événement pierre ×5, l'excavation de silex « rapporte jusqu'à 152 silex » (`forum:52336.350`), soit environ 30 hors événement.
  - Les artefacts de ramassage ne bonifient pas Bûcheronnage : « Les artefacts qui apporte un gain à la compétence ramassage ne l'apporte pas à la compétence bucheronnage » (`forum:32859`).
- **Quantité « petite »** (Ramasser des galets) : aucun chiffre.
- **Terrains spéciaux** : les épaves rendent beaucoup plus. Un joueur : « je tourne à 40 en moyenne sur l'épave contre 11 sur le site du crash » (tissu, Scout ×5, `forum:19402.50`). Ces cases sont aussi dangereuses : on peut s'y faire attaquer à tout niveau (`forum:46409`).
- **Champignons** : rendent plus que les fruits mais avec un risque de maladie. Un joueur : « ca se ramasse vite, mais on risque de tomber malade (25 c'est normal) » (`forum:25014`, 27/01/2008).
- **Trouvailles pendant le ramassage ou le déplacement** :
  - Artefacts : surtout via l'action « Chercher des objets civilisés » (site de crash), avec une chance qui dépend de Recherche. `forum:130` (V1) : « La chance de trouver un objet est conditionnée par la compétence recherche ». Le wiki (`wiki:Aptitudes`) indique aussi des artefacts trouvés en se déplaçant : « Au niveau 30, … environ un toutes les 3 cases ».
  - Livres et objets de quête : chaque livre et chaque objet a une **case fixe, propre à chaque joueur**, sur une case terrestre de l'île d'origine. Recherche n'y joue pas.
    - `forum:46409` : « L'emplacement du livre est fixe mais cet emplacement varie pour chaque livre et pour chaque joueur ».
    - Pour les objectifs ≤ niveau 10 : « trouvables à 100% si on passe sur la bonne case ».
    - Au-delà : « cette chance est nettement réduite ». De nouveaux livres sont ajoutés aux niveaux 11, 15, 20, 25, 30, 35, 40 et 45.
    - Objets de quête : « seule la chance joue … ni l'aptitude recherche » ; ils ne se trouvent pas forcément au premier passage.
    - Les livres de niveau I ne sont trouvables que s'ils sont demandés en objectif.
- **Exceptions d'énergie** :
  - Relever un collet ou un filet : 0 (sûr).
  - Poser un piège : **5 %** selon le Grimoire 2008 (`forum:41550` : « La pose vous coûtera 5% d'énergie mais le relever ne vous coûtera rien »), mais **0** selon `wiki:Actions` (« poser ou relever un piège qui elle ne coûte rien »). Voir la contradiction plus bas.
  - Relever demande d'avoir au moins 10 % d'énergie, même si l'action ne coûte rien (FAQ V1 `forum:654` : « si vous n'avez pas au maximum 90% de fatigue »).
  - Se nourrir, s'installer et les actions du campement coûtent 0 (`wiki:Actions`, `wiki:Campement`, `forum:46409` : « bonus qui ne vous demanderont pas d'énergie »).
  - Entrer dans les ruines : 60 % (section 10).

### Contradictions

- **Pose de piège** : 5 % (Grimoire 2008) contre 0 % (wiki, non daté). Le Grimoire était encore en ligne inchangé en 2017.
- **Scout** : avant l'événement, un joueur obtenait 25 à 26 feuilles avec Scout 30 sans artefact (`forum:19402.50`), ce qui dépasse le maximum de 16 annoncé par le dev. Hypothèse : feuilles prises en jungle, ou bonus de terrain non documenté.

### Recommandation pour le remake

- `quantité = round(randint(1,10) × (1 + Σbonus))` avec Σbonus = 0,02 × Scout (bois/feuille/pierre) + bonus d'artefacts (distincts, plafonnés à +140 %).
  - Maîtrise de la terre / de l'eau : `guess` 0,02 par point sur leurs ressources.
  - Maîtrise de la nature : `guess` 0,02 par point appliqué au bonus des trois maîtrises élémentaires (multiplicatif), pas à Scout.
- Haute : `guess` `randint(1,10) × (1 + 0,10 × points)` (Bûcheronnage ou Excavation). Cela donne 1 à 40 à 30 points. Pour coller au « MAX 60 » rapporté, prendre `randint(1,20) × (1 + 0,0667 × points)`, qui donne 60 au maximum (`guess`). Pas de bonus d'artefact.
- Petite : `guess` `randint(1,5) × (1 + Σbonus)`.
- Terrains d'épave : `guess` base 1 à 20 pour le tissu et le bois.
- Livres et objets de quête : tirer à l'inscription une case terrestre fixe par livre et par joueur.
  - Livre demandé en objectif (≤ niveau 10) : 100 % au passage.
  - Autre livre : `guess` 25 % au passage sur la case, et seulement si le niveau du joueur ≥ niveau d'apparition du livre.
- Artefacts trouvés en se déplaçant : `guess` p = 0,01 × Recherche par déplacement, soit environ 1 case sur 3 à 30 points (cohérent avec le wiki).

### À observer demain

- Cinq ramassages de feuilles à 0 Scout : valeurs dans 1 à 10 ? (et 0 possible ?)
- Ramasser des galets : plage de valeurs.
- Coût affiché pour poser un collet.
- Fréquence des artefacts en se déplaçant (avec 0 en Recherche).

---

## 2. Chasse et combat

### Connu

- **Rencontrer un animal** :
  - Action « Chasser » (5 %) : la probabilité dépend de la caractéristique Chasse. Sources de Chasse : aptitudes Chasse, Secret du chasseur, Instinct prédateur ; armes (jusqu'à +30) ; artefacts de chasse temporaires (jusqu'à +145) ; plafond 235 (`wiki:Caractéristiques du joueur`). Sans aptitude, « les chances de rencontrer un animal sont très faibles » (`wiki:Chasse`).
  - Aucun pourcentage n'est publié (règle de censure du forum). Un joueur écrit « ne pas dévoiler les bonus de chasse » (`forum:12034`).
- **Restriction par niveau** :
  - Sur l'action « Chasser », on ne trouve que des animaux dont le niveau de dangerosité est équivalent au sien (sûr, V2). `forum:46409` : « que des animaux ayant un niveau de dangerosité équivalent à votre niveau. (Impossible donc de chasser un ours au niveau 11) ».
  - `forum:10888` (dev, 01/08/2007) : « Vous ne pourrez plus rencontrer de gros animaux dangereux lors de vos actions de chasse, si vous êtes à un petit niveau ».
- **Attaques pendant les déplacements** : impossibles jusqu'au niveau 10 ; à partir du niveau 11, n'importe quel animal du terrain peut attaquer (sûr). `forum:46409` : « Les naufragés d'un niveau inférieur à 10 ne peuvent pas se faire attaquer … Cette immunisation disparait une fois le niveau 11 atteint ». (Le seuil exact, 10 ou 11, est ambigu dans le texte.)
- **Certaines actions exposent à une attaque quel que soit le niveau** : épaves, ruines, œufs d'aigle (`forum:46409`).
- **Choix de l'animal** : selon le terrain (bestiaire par île), puis « une grande part d'aléatoire, l'autre part étant déterminée par la rareté » (`wiki:Chasse`). « Plus vous vous éloignez de la plage, plus les animaux sont dangereux » (`forum:46409`).
- **Animaux marins** : action « Chasser un animal marin », disponible seulement avec une arme d'hast ou de jet, sur l'eau ou les épaves (sûr, `forum:46409`).
- **Appâts** : action « appâter », qui permet de chasser « à coup sûr » l'un des animaux visés présents sur la case (tirage au hasard parmi eux). Usage unique, fabrication par lots de 3. `forum:46409` : « Cette action permet de chasser à coup sûr l'un des animaux attirés par l'appât » ; `wiki:Appâts`.
- **Statistiques des animaux** (`wiki:Animaux`, 47 fiches) : niveau, attaque min/max, vie min/max, butin.
  - Dans toutes les fiches, max ≈ 3 × min (7/22, 10/30, 40/120…), ce qui suggère un tirage dans [min ; 3·min] (hypothèse).
  - « Les valeurs d'attaque et de vie de l'animal sortiront aléatoirement ; … une valeur minimum et maximum » (`wiki:Chasse`).
- **Combat** (`wiki:Chasse`, probable ; règle des 5 rounds sûre : `forum:10888` « Les rencontres avec les animaux se déroulent désormais en 5 rounds maximum ») :
  1. Chaque round, l'animal frappe d'abord avec une puissance tirée entre 1 et son attaque. Dégâts = puissance − Défense du joueur, s'ils sont positifs ; sinon « vous avez paré l'attaque ».
  2. Puis le joueur frappe avec une puissance tirée entre 1 et son Attaque. L'animal n'a pas de défense.
  3. Victoire si les dégâts cumulés dépassent la vie de l'animal. Coma si la Santé du joueur tombe à 0.
  4. Si aucun des deux n'a gagné après 5 rounds, l'animal s'enfuit (hypothèse, d'après un joueur : « je tombe sur un grizzly, heureusement pour moi, il s'enfuit », `forum:1698.msg362063`).
  - Les « points de vie » du joueur sont sa Santé en %. L'exemple du wiki (tigre, attaque 58) passe de 100 à 42.
- **Attaque et Défense** :
  - Base 0, plus 1 point de chacune par tranche de 10 % de Santé, soit floor(Santé/10) (sûr). FAQ `forum:654` : « Sans équipement ni armes entre 91 et 99% de santé vous avez 9 en attaque et en défense ».
  - Secret du chasseur : +1 d'attaque par point (`wiki:Chasse`). Instinct prédateur : bonus d'attaque sans chiffre.
  - Les armes à deux mains donnent un malus de défense (`forum:10888`). Pas de bouclier avec un arc (`forum:46409`).
  - Équipement : dégâts, défense, solidité, bonus de chasse, bonus de pêche (`forum:46409`).
  - Exemple réel en 2010 : hache de cérémonie (dégâts 80, solidité 30, défense −25, chasse +12). Avec une tenue en cuir tanné et Secret du chasseur 20 : « Attaque 110, défense 35 » (`forum:65124`).
- **Usure** :
  - Arme : −1 de solidité par attaque du joueur, donc par round joué (`wiki:Chasse` ; confirmé par un joueur en 2010, `forum:65124` : « juste 1 point en moins sur votre hache »).
  - Vêtements : 0 à 3 points par attaque de l'animal (`wiki:Chasse`). Des joueurs en 2008 pensaient que l'usure dépend de la force de l'animal et touche les pièces dans un ordre non connu (`forum:29748`).
  - Un objet à solidité 1 casse au premier round mais garde son bonus pendant tout le combat (`wiki:Chasse`).
  - Canne à pêche : s'use seulement sur les pêches réussies (`forum:10888`).
- **Munitions** :
  - La fronde utilise des pierres, la fronde de chasse des silex ; arcs et flèches ont des dégâts séparés et ne fonctionnent pas l'un sans l'autre (sûr, `forum:10888`).
  - Le wiki dit seulement « vous perdez éventuellement des munitions » : pas de taux connu.
- **Butin** : quantités fixes par espèce (probable).
  - Ours blanc, journal de chasse cité en 2010 : « vous récupérez 30 unité(s) de viande … 5 … graisse animale … 25 … os … 40 … point d'aventure … 4 … fourrure d'ours » (`forum:65124`), identique à la fiche du wiki.
  - Les PA sont donnés par l'animal (Calamar géant 50 ; Grizzly et Tigre 30 ; beaucoup de petits animaux 0). Le nombre de PA par animal a été relevé en octobre 2008 (`wiki:Points d'aventure`).
- **Santé gagnée en mangeant** : viande +2 %, poisson +1 % de santé par unité (`forum:46409`).

### Contradictions

- **Niveau des animaux** : le wiki dit qu'un Grizzly ne sort pas en chasse avant le niveau 30, mais sa fiche indique « niveau=50 ». Le champ `niveau` de la fiche n'est peut-être pas le niveau minimum du joueur.
- **Puissance minimale** : 1 selon le wiki, mais un joueur a vu une attaque à 0 (« La cinquième a été de 0 et l'animal a raté son coup », `forum:29748`, 2008). Hypothèse : tirage entre 0 et l'attaque.
- **Seuil d'immunité** : « inférieur à 10 » ou « niveau 11 » (`forum:46409`) ; le wiki dit « au-dessus du niveau 11 ».

### Recommandation pour le remake

- Rencontre sur « Chasser » : `guess` p = min(0,9 ; 0,05 + Chasse/250). Sur un déplacement (niveau ≥ 11) : `guess` p = 0,02 + Chasse/1000.
- Sélection de l'animal : animaux du terrain avec `niveau_animal ≤ niveau_joueur` (pour « Chasser » seulement), tirage pondéré par 1/rareté (`guess` : poids = 1 / max(1, niveau_animal)).
- Combat :
  - Stats de l'animal tirées uniformément dans [min, max].
  - Jusqu'à 5 rounds : l'animal frappe en premier avec randint(1, att), puis le joueur avec randint(1, Att).
  - Usure : arme −1 par round joué ; chaque vêtement porté −randint(0,3) par attaque de l'animal qui touche (`guess` : 0 si la puissance est 0).
  - Si l'animal survit après 5 rounds : « l'animal s'enfuit », sans butin.
  - Munitions : `guess` 1 munition consommée par round où le joueur attaque avec une arme à munitions.
- Butin et PA : fixes, selon la fiche du wiki.

### À observer demain

- Sur 20 actions « Chasser » à 0 en Chasse : nombre de rencontres.
- Feuille de combat : ordre des coups, attaque à 0 possible ou non, que se passe-t-il après 5 rounds, perte de solidité affichée.
- Après un combat avec fronde ou arc : munitions consommées.
- Être attaqué en se déplaçant au niveau 1 ?

---

## 3. Pièges, appâts, fosse à ours, pêche

### Connu

- **Relève** : une fois par heure, la première fois une heure après la pose. Usage limité par objet : collet 10, collet tranchant 15, piège à loup 30, piège à loup acéré 50, fosse à ours 50, petit filet 30, grand filet 50, panier de crabes 25, panier à huîtres 50 (sûr ; `wiki:Pièges` ; `forum:41550` : « Relevable 10 fois à raison d'une fois par heure »).
- **Emplacements et carte** : les pièges sont visibles sur la grande carte ; toutes les cases non marines peuvent recevoir un collet (`wiki:Pièges`). Les filets se posent sur plage, lagon, source, corail, îlot (`data/extract-log.md`).
- **Rendement** : « La quantité reçue dépend des aptitudes du joueur » (`wiki:Pièges`), sans formule. Les filets donnent des unités, pas un animal précis (`forum:46409`).
  - Indices : « Un collet suffit pour obtenir 6 viandes par jour » (joueur, `forum:10888`, 2007).
  - Pêche miraculeuse (filets ×10, 01/2008) : « avec un petit filet 100 poissons » ; « un grand filet … 300 poissons d'un coup » (`forum:22696.50`) ; « 1206 poisson en 9 relevages » (`forum:22868`). Hors événement : petit filet ≈ jusqu'à 10, grand filet ≈ jusqu'à 30 par relève (hypothèse).
- **Pêche à la canne** : réussite probabiliste (aptitudes Pêche et Secret du pêcheur, bonus de l'outil : canne +5 pendant 15 parties, lancé +10 pendant 25, lance étrange +30 pendant 50). Secret du pêcheur augmente aussi la quantité (`forum:41550`, `forum:42408`). La quantité est notée « Change » dans le wiki. La pêche était jugée peu efficace : « la fonction "pécher" n'est pas super efficace » (`forum:20568`, 2007).
- **Attraper des poissons à mains nues** (source) : quantité normale, avec des risques (`forum:46409` : « ça comporte aussi quelques risques »).
- **Bassin de pisciculture et jardin** : une fois par jour, sans énergie. Le jardin botanique donne jusqu'à 2 fois plus, le potager jusqu'à 3 fois plus. La quantité dépend de Culture, Maîtrise de la terre et Maîtrise de l'eau (jardin) ou de Secret du pêcheur (bassin) (`forum:41602`).
- **Fosse à ours** : action « Creuser / Vérifier le contenu », gros gibier, 50 relèves (`wiki:Actions`, `wiki:Pièges`). Pas de chiffre de rendement.

### Recommandation pour le remake

- Relève : `guess` rendement = randint(1, k) × (1 + bonus).
  - k : collet 3, collet tranchant 6, piège à loup 10, piège à loup acéré 15, fosse à ours 30, petit filet 10, grand filet 30, panier de crabes 20, panier à huîtres 40.
  - Bonus : 0,02 × Chasse (viande), 0,02 × Secret du pêcheur (poisson), 0,02 × Maîtrise de l'eau (coquillages).
- Pêche à la canne : `guess` réussite = min(0,9 ; 0,2 + (Pêche + bonus de l'outil)/100) ; quantité randint(1,5) × (1 + 0,02 × Secret du pêcheur).

### À observer demain

- Coût de la pose ; délai avant la première relève (60 minutes exactes, ou passage de l'heure pleine ?).
- Rendement de trois relèves d'un collet.
- Taux de réussite de dix pêches à la canne.

---

## 4. Maladies

### Connu

- **Déclencheurs en V2** : Ramasser des champignons, Se baigner en eau vive, Plonger dans le lac souterrain, Boire de l'eau vive, fraîche ou de source ; certaines actions des ruines (Manger des lichens, Examiner les statuettes) (`wiki:Maladies`). « Une faible Hygiène peut aussi contribuer » (wiki, sans chiffre).
  - Le Grimoire précise que le risque à la source dépend de la Santé : « si vous n'êtes pas en pleine santé, vous risquez de tomber malade » (`forum:46409`) ; « Eviter … de ramasser des champignons sans être en pleine forme ».
- **Météo** : en V1, des maladies étaient tirées à la mise à jour quotidienne selon la météo. En 2008 : « Pour l'instant, les effets du temps ne sont pas implantés » (`forum:46409`). Le wiki confirme le retrait en V2. **Ne pas implémenter.**
- **Niveaux** : 4 niveaux de gravité. Le niveau 1 contient la diarrhée, le niveau 4 la tuberculose (`forum:46409`).
- **Cumul** : on garde la maladie de niveau le plus élevé ; durée = reste + moitié de la durée normale de la nouvelle maladie (sûr ; `forum:46409` « la durée est allongée de la moitié de la durée normale de cette nouvelle maladie » ; même règle dans `wiki:Maladies`). À niveau égal, on garde la maladie en cours.
- **Effets par heure et durées** (`wiki:Maladies`) :

| Maladie | Effet par heure (wiki) | Durée | Remède |
|---|---|---|---|
| Abcès | −10 % Faim | 12 h | Anti abcès léger |
| Angine | −10 % Soif, −1 % Faim, −5 % Hygiène | 25 h | Anti angine léger |
| Asthme | −10 % Hygiène, −3 % Santé | 12 h | Anti asthme léger |
| Bronchite | −10 % Soif, −1 % Santé, −2 % Hygiène | 24 h | Anti bronchite léger |
| Diarrhée | −5 % Soif, −0,5 % Santé | 20 h | Anti diarrhée léger/moyen/fort, Sachet de riz |
| Fièvre | −5 % Hygiène, −1 % Santé | 15 h | Anti fièvre léger/moyen/fort, Tube d'aspirine |
| Grippe | −10 % Hygiène, −5 % Santé | 48 h | Vaccin |
| Infection | −2 % Santé | 30 h | Tube d'aspirine |
| Rhume | −1 % Santé, −1 % Faim, −5 % Soif | 20 h | Anti rhume léger/moyen/fort, Sirop |
| Tuberculose | −5 % Santé, −10 % Faim | 48 h | Vaccin |
| Poison léger | ? | 8 h | Fiole d'anti-poison léger |
| Poison virulent | −10 % Santé, −5 % Énergie | 8 h | aucun |

- **Remèdes** : ils réduisent la durée restante. Exemple : Anti fièvre léger −10 h (`wiki:Maladies`).
- **Aptitudes** : Maîtrise de l'eau réduit la durée (`forum:42408`) ; Médecine et Main guérisseuse réduisent le risque (wiki ; en 2008 le texte de Médecine parle seulement de « mauvais temps », qui n'est plus actif).
- **Coma** : ne guérit pas la maladie (`wiki:Maladies`).
- **Tick** : les maladies s'appliquent à la mise à jour horaire (`forum:33087`, 25/04/2008 : « Les mises à jour horaires (baisse des stats, récupération d'énergie, maladie etc) »).

### Contradictions (2007 contre wiki)

- `forum:12303` (14/08/2007) : Diarrhée « −6% de faim », Rhume « −6% de soif ». Le wiki donne −5 % Soif et −0,5 % Santé (diarrhée) et −5 % Soif (rhume). On retient le wiki, plus tardif.

### Recommandation pour le remake

- `guess` p(maladie) par action à risque = base × multiplicateur d'hygiène × (1 − Médecine/60).
  - Base : champignons 0,05 ; eau fraîche/de source 0,05 seulement si Santé < 100, sinon 0,01 ; se baigner en eau vive 0,05 ; plonger dans le lac 0,05 ; eau salée 0 ; ruines selon la salle.
  - Multiplicateur d'hygiène : ×1 si Hygiène ≥ 50 ; ×1,5 entre 25 et 49 ; ×2 en dessous de 25.
- `guess` tirage de la maladie : niveau 1 (Diarrhée, Rhume, Abcès) 60 % ; niveau 2 (Fièvre, Angine, Infection) 25 % ; niveau 3 (Bronchite, Asthme) 12 % ; niveau 4 (Grippe, Tuberculose) 3 %. Ce classement est un `guess` : seuls Diarrhée = 1 et Tuberculose = 4 sont sourcés.
- Durée : `guess` × (1 − 0,01 × Maîtrise de l'eau).
- Appliquer les effets à chaque tick horaire. Pour −0,5 %/h, garder un accumulateur fractionnaire.

### À observer demain

- Ramasser des champignons 20 fois à 100 % de santé puis à moins de 100 % : nombre de maladies.
- Fenêtre d'information de la maladie : texte, durée affichée, effet.
- Gravité de chaque maladie, si l'interface l'affiche.

---

## 5. Énergie, vitaux, horloge du jeu

### Connu

- **Récupération horaire en V2** : +15 % au passage de chaque heure pleine (sûr ; `forum:46409`, capture 2017 : « Attendre le passage à l'heure suivante pour récupérer 15% » ; `forum:10691` : « Chaque joueur récupère 15% d'énergie par heure »). En 2011 encore : « J'attendais l'heure ronde pour récupérer l'énergie manquante » (`forum:71693.50`).
- **650km rétro** : +30 % toutes les 30 minutes ; Patreon +50 % toutes les 20 minutes, et actions moins chères de 1 à 2 % (`wiki:650km rétro`, d'après la lettre d'information Dekronia). C'est une **nouveauté de rétro**, pas de la V2.
- **Objets** : sachet de thé +30 %, graine de guarana +50 % (`forum:46409`). Café chaud +100 % en santé, faim, soif et hygiène (`wiki:Artefacts de caractéristiques`). Arbuste à guarana : 2 graines par jour, retiré de la boutique en février 2013 (`forum:559`).
- **Sieste** :
  - Avant le 25/04/2008 : +100 % d'énergie automatique à la mise à jour quotidienne (minuit, puis 23 h) si l'on était au campement.
  - Depuis le 25/04/2008 : action « Faire la sieste », une fois par jour, qui donne 100 % d'énergie (`forum:33087` : « Cette action fonctionnera 1 fois par jour et vous redonnera 100% d'énergie »).
  - Elle donne aussi +20 % de Santé, plus le bonus des aptitudes de soin (Premiers soins, Main guérisseuse) (`forum:41602`, `forum:46409`).
  - Remise à zéro : de minuit à minuit, heure de Paris (`forum:41602`, 2008 : « une fois par jour (de minuit à minuit heure de Paris) »). En mai 2008 il y a eu un délai de 24 h glissantes, contesté par les joueurs (`forum:34565.100`).
- **Mises à jour serveur** : horaire, sur l'heure pleine (décroissance, énergie, maladies) ; quotidienne à 4 h 00 depuis 04/2008 (troc, météo, maladie) (`forum:33087`). Redémarrage quotidien à 4 h 30 à partir du 05/12/2008 (`forum:559`).
- **Décroissance par heure** :
  - `forum:46409` (Grimoire 2008, inchangé en 2017) : « perd 2 points d'hygiène, 1 point de soif et 1 point de faim par heure ».
  - `wiki:Caractéristiques du joueur` : Faim 2 %/h, Soif 1 %/h, Hygiène 1 %/h.
  - Historique : l'hygiène est passée de 5 %/h à 2 %/h en V1, le 05/09/2006 (`forum:5146`).
- **Perte de Santé quand un vital est à 0** :
  - Grimoire 2008 et wiki : Hygiène 0 → −1 toutes les 2 h ; Soif 0 → −2/h ; Faim 0 → −1/h.
  - Mais la liste officielle V2 du 01/08/2007 (`forum:10888`) dit « vous ne perdrez plus qu'1 point de santé par heure » pour chacun. Un modérateur en 2007 : « c'est 1% par heure en fait, les descriptifs sont faux » (`forum:15512`).
- **Nourriture** :
  - Viande : Faim +5, Santé +2, Hygiène −2.
  - Poisson : Faim +2, Santé +1, Hygiène −1.
  - Coquillage : Faim +1, Hygiène −1.
  - Fruits : Faim +1, Soif +1.
  - Sources : `wiki:Ressources de base`, `forum:44762`.
- **Coma** :
  - Durée 4 h. Réveil au campement ; sur le site de crash si pas de campement ; à la crique (« avec vos amis les dauphins ») si l'on est sur une autre île ; à l'entrée des ruines si le coma arrive dedans.
  - Au réveil : « vos caractéristiques seront toutes à 50% (santé, faim, soif, hygiène) et votre énergie sera de 100% » (sûr ; `forum:46409` ; `forum:10888` : « Toutes les caractéristiques de santé sont montées à 50%, l'énergie est à 100% »).
  - Les ressources sont conservées. Il faut cliquer « Sortir du coma ». Le Pet de lapin fait sortir du coma.
- **Mode pause** : 72 h minimum. Au retour, même case et même état avec 100 % d'énergie ; les artefacts équipés continuent de s'user (`forum:46409`).
- **Affichage** : le « ? » de précision disparaît au-dessus de 90 % (`forum:654`).

### Recommandation pour le remake

- Horloge : Europe/Paris ; tick sur l'heure pleine ; journée de minuit à minuit pour les actions quotidiennes ; tâches de 4 h 00 pour le troc et la météo (sans effet).
- Énergie : paramètre `regen` et `every` ; garder **30 % / 30 min alignés sur :00 et :30** si l'observation de rétro le confirme, sinon 15 %/h à :00 (valeur V2 sûre).
- Décroissance : `guess` Faim 2 / Soif 1 / Hygiène 1 (wiki) — à vérifier (voir le tableau des écarts).
- Santé à 0 de vital : `guess` Soif −2/h, Faim −1/h, Hygiène −1 toutes les 2 h (Grimoire et wiki, plus tardifs que 2007).
- Coma : 4 h, puis Santé, Faim, Soif et Hygiène à 50 et Énergie à 100.

### À observer demain

- Minute exacte et montant de la récupération d'énergie (:00 et :30 ?), en notant le pourcentage avant et après.
- Décroissance d'une heure sur la Faim, la Soif et l'Hygiène (noter les valeurs à :59 et :01).
- Texte de la fenêtre « ? » de chaque vital (elle décrit l'effet à 0).
- Valeurs au réveil d'un coma si l'occasion se présente.

---

## 6. Niveaux et aptitudes

### Connu

- **Passage de niveau** : 2 à 6 objectifs ; tous doivent être remplis, puis un lien « passer au niveau suivant » apparaît. On gagne 6 points d'aptitude (ou d'« hermitage ») ; maximum 30 par aptitude ; les points ne se retirent pas et peuvent être gardés pour plus tard (`forum:46409`, `wiki:Niveaux`, `wiki:Aptitudes`).
- **Niveaux 1 à 8** : liste fixe (`wiki:Niveaux`). Les niveaux 9 et 10 sont aussi fixes (« Les dix premiers niveaux … communs à tous les joueurs ») mais **non documentés**. Le Grimoire dit « aléatoires … à partir du niveau 10 ». Les livres ne sont plus demandés après le niveau 10.
- **Au-delà du niveau 10** : tirage aléatoire de types (ressources, fabrication, animaux, objets de quête, vitaux en %, amis, équipement porté, PA).
  - Ressources : on tire une quantité à ramasser pour ce niveau, puis on l'ajoute au stock actuel (sûr, en 2009). Modératrice Marsue (`forum:58259`, 17/10/2009) : « admettons qu'au niveau 86 il va calculer que tu dois ramasser 4 000 feuilles. Si tu as déjà en stock 30 000 feuilles, il te demandera un objectif global de 34 000 ». Avant, l'objectif était proportionnel au stock (« avant si tu avais 40000 feuilles … 150000 »).
  - Animaux : « toujours X en plus de ceux que tu as déjà tués » (`forum:16566.50`, 2008).
  - PA : depuis 09/2008 ils remplacent les objectifs d'amis, puis sont divisés par 3 en 10/2008 (`wiki:Points d'aventure`). Ils s'ajoutent aux objectifs de ressources (`forum:43668.900`). Exemples : « Objectif : 6751 PA au niveau 71 » ; « Depuis le niveau 80 on me demande 1500 PA en moyenne » (`forum:43668`).
  - Ressources consommées au passage : un joueur dit le 30/09/2009 « on perd tout le stock demandé en objectif » (`forum:57969.200`, sujet Anciens, juste après l'add-on). Hypothèse : depuis 09/2009 les ressources demandées sont retirées.
- **Points de données (quantité à atteindre)** :

| Niveau | Objectif rapporté | Source |
|---|---|---|
| 11 → 12 | 130 poissons | `forum:33823` |
| 13 | 200 pierres | `forum:16627` |
| ~20 | ~1 000 poissons | `forum:20568` (2007) |
| 25 | 5 000 coquillages, 1 250 poissons | `forum:45408.50` (2008) |
| 26 | 1 000 feuilles, 729 coquillages, 180 bois, 670 silex | `forum:4181` |
| 28 | 700 viande, 740 silex, 860 bois, 900 feuilles/fruits/tôles, 950 pierres | `forum:30020.50` |
| 31 | 1 100 tôles | `forum:18997` |
| 51 | 469 coquillages, 1 254 tôles | `forum:38423` |
| 58 | 3 × 3 400 (tôle, coquillages, fruits) + 3 machettes épaisses | `forum:17764` (2007) |
| 78 | 3 800 feuilles, 3 600 tissus, 3 900 coquillages | `forum:66325` |
| 86 | ≈ 3 000 à 4 000 à ramasser (feuilles, tôle) ; 14 565 tissus | `forum:58259` (2009) |
| 100 | 20 000 coquillages | `forum:45408.250` |

  Exemples du wiki pour 99 et 100 : 8 388 os, 13 164 viandes, 33 949 coquillages.
- **Effets des aptitudes connus** :
  - Scout : +2 % par point sur bois, feuille et pierre (sûr).
  - Secret du chasseur : +1 d'attaque par point, plus des chances de chasse (probable).
  - Appel à l'aide : nombre maximum d'amis = Niveau × Appel à l'aide / 10, avec un minimum de 3 et un maximum de 300 (sûr, `forum:46409`).
  - Premiers soins :
    - 2008 (`forum:42408`) : « redonne 1 point de santé à minuit lorsque le joueur est dans son campement ».
    - Après la sieste (wiki) : « +1 point de santé avec l'action Faire une sieste ».
    - Modèle retenu : +1 de santé par point lors de la sieste.
  - Bivouac, Construction, Architecture : solidité des futures constructions (classiques, évoluées, renforcées). Chaque niveau de campement débloque 2 niveaux d'équipement à la fois (`forum:46409`).
  - Logistique : durée de conservation (section 7).
  - Recherche : chance d'artefact (≈ 1 case sur 3 à 30 points, `wiki:Aptitudes`).
  - Maîtrise de la nature : +2 % par point aux maîtrises élémentaires.
  - Maîtrise du feu et Médecine : effets liés à la météo, sans effet en V2 (`wiki:Guide stratégique` ; `wiki:Campement`).
- **Prérequis multiples** (`forum:42408`) :
  - Secret du chasseur : Chasse 20, Bivouac 20, Scout 10, Maîtrise de la terre 10.
  - Secret du pêcheur : Pêche 20, Bivouac 20, Scout 10, Maîtrise de l'eau 10.
  - Bûcheronnage et Excavation : Scout 20, Maîtrise de la nature 10.
  - Culture : Scout 20, Maîtrise de la nature 20, Maîtrise de la terre 20, Maîtrise de l'eau 10.
  - Logistique : Bivouac 30, Scout 15.
  - Médecine : Maîtrise de l'eau 30, Premiers soins 20, Maîtrise de la nature 20.

### Recommandation pour le remake

- Générateur au-delà de 10 (`guess`) : 2 à 6 objectifs. Une catégorie « ressources » est tirée 70 % du temps, avec 1 à 4 ressources.
  - Quantité à ramasser = round(k_res × niveau × U(0,8 ; 1,2)), avec k = 40 pour bois, feuilles, pierres, tôle, silex, os, fruits, viande et poisson ; k = 120 pour coquillages et tissu.
  - Cible affichée = stock + quantité.
- Autres tirages (`guess`) : animaux (20 %), cible = tués + randint(1, 1 + niveau/10) d'un animal du terrain ≤ niveau ; fabrication de 1 à 3 objets dont le livre est possédé (30 %) ; vitaux ≥ X % (10 %) ; PA = round(15 × niveau × U(0,8 ; 1,2)) (20 %) ; amis (5 %).
- Ne pas retirer les ressources au passage (V2 avant 2009) sauf si rétro le fait.
- Niveaux 9 et 10 : à relever demain.

### À observer demain

- Recopier les objectifs exacts de chaque niveau atteint (surtout 9, 10, 11, 12) et le stock au moment du passage.
- Le stock baisse-t-il après le passage ?
- Écran Aptitudes : textes exacts et prérequis affichés.

---

## 7. Péremption et stockage

### Connu

- **Pertes par jour** :
  - Coquillages : « 10 unités perdues chaque jour ».
  - Fruits et légumes : 5 par jour.
  - Poisson : 2 par jour.
  - Viande : 2 par jour.
  - Sources : `forum:44762` (2008) et `wiki:Ressources de base` ; c'est aussi le texte en jeu (`forum:22157` : `<desc>… Périssables : 2 unités perdues chaque jour.`).
  - `forum:44762` contient aussi une ressource à « 1 unité perdue chaque jour » (non identifiée).
- **Équipements** : Garde-manger « +2 jours de conservation », Garde-manger hermétique « +5 jours » (`forum:41602`, `wiki:Équipement du campement`). Logistique et Génie logistique augmentent la durée de conservation, sans chiffre.
- **Stockage** : aucune limite d'inventaire trouvée. On cite des stocks de 30 000 à 100 000 unités (`forum:58259`).

### Contradiction

- « N unités perdues par jour » est forfaitaire, mais « +2 jours de conservation » suppose une durée de vie par lot. Hypothèse : chaque unité a une date de récolte ; une perte de N/jour s'applique aux unités plus vieilles que D jours, avec D = 0 de base + bonus.

### Recommandation pour le remake

- `guess` : à la mise à jour quotidienne de 4 h, retirer min(stock, N_res) avec N = coquillages 10, fruits 5, poisson 2, viande 2. Ne pas retirer pendant G jours après le dernier gain de la ressource, où G = garde-manger (2 ou 5) + floor(Logistique / 10) + floor(Génie logistique / 10).
- Pas de plafond de stock.

### À observer demain

- Texte de description de chaque ressource consommable.
- Stock de coquillages avant et après la mise à jour quotidienne (quelle heure ?).

---

## 8. Déplacement entre îles

### Connu

- **Barque** : permet d'aller sur les cases maritimes de sa propre île. Fabrication : Pêche 4, 5 / 200 / 350 de ressources ; pas besoin de l'équiper (`forum:41550`). Un message s'affiche si l'on n'en a pas (`forum:46409`). Coût de déplacement identique (2 %).
- **Cases maritimes par île** : Shaolan 14, Mokona 10, Inaho 17, Karaho 6, Melanah 8 (`forum:46409`).
- **Inter-îles** : depuis mars 2008, la **crique sauvage** (une case par île : Shaolan I9, Mokona B2, Inaho G2, Karaho F1, Melanah I5, Namoha H3 ; `wiki:Terrains`).
  - Un dauphin emmène vers n'importe quelle île connue, directement.
  - « Chaque voyage vous coûtera 150 unités de poissons » (`forum:46409`, 2008). Le rétro affiche 300 : « Voyager vers Inaho (-300 poissons) » (joueur autonome, Shaolan I-9, 2026-12-01), retenu.
  - La « ronde des îles » a été supprimée.
- **Namoha** : accessible après la quête « Mon rêve était trop beau » (21/03/2008), puis librement par la crique (`wiki:Namoha`, `forum:46409`).
- **Nowel** : île d'événement (décembre). On y va par l'action « S'envoler pour l'île de Nowel », pas par le dauphin (`wiki:Nowel`).
- **Bateau et barrière de corail** : « barrière de corail (nécessite d'avoir le bateau) » (`wiki:Chasse`). Aucune autre source sur un « bateau » distinct de la barque.
- **Règles sur une autre île** : les livres et objets de quête restent sur l'île d'origine ; le troc exige la même île et la même case ; un coma sur une autre île ramène à la crique d'arrivée (`forum:46409`).

### Recommandation pour le remake

- Sur la crique, une action par île de destination, comme le rétro (2026-12-01) : « Voyager vers <Île> (-300 poissons) », a#143 Inaho, a#144 Mokona, a#145 Melanah, a#146 Karaho, a#161 Namoha, listées par nom. Namoha est listée même sans la quête ; le refus (quête, île inconnue, poissons) est `guess`. `guess` 5 % d'énergie.
- Namoha : drapeau de quête. Nowel : activé par configuration (événement).

### À observer demain

- Coût affiché du dauphin : 300 poissons (vu le 2026-12-01) ; énergie non observée.
- Liste des îles proposées à un nouveau joueur : les 5 autres îles, Namoha comprise (vu le 2026-12-01).
- « Bateau » : existe-t-il un objet ou une action ?

---

## 9. Économie

### Connu

- **Points d'aventure** :
  - Sources : animaux (fiche par espèce), quêtes (Le tombeau perdu 1 220 PA ; Juan Sebastian peut en faire perdre 500), Stèle des aventuriers, boutique (200 à 5 000 PA) (`wiki:Points d'aventure`).
  - Les PA sont rangés dans les objets de quête.
- **Tickets à gratter** : un ticket par jeu et par jour (3 jeux) (`forum:46409`).
  - Coffre d'abondance : ressources de base.
  - « Le thé ça gratte » : 0, 1 ou 3 sachets selon le Grimoire (`forum:46409`), mais 0, 1, 2 ou 3 selon le wiki.
  - Stèle des aventuriers : 0, 10, 50 ou 100 PA (`wiki:Tickets à gratter`).
  - Remise à zéro : minuit (« je les ai eu hier à minuit grâce au ticket », `forum:37205`).
  - Probabilités inconnues.
- **Pirogue de Haka** : une case par île (une case « qui semble maritime »). Offres « en constante rotation », mais les joueurs disent qu'elles changent rarement : « il change pas souvent son stock » (`forum:43668.950`, 2010).
  - Liste et prix courants (`wiki:Pirogue de Haka`) : 2 Ficelle 20 ; 2 Peau argentée 50 ; 2 Fil de fer 70 ; Fer de hache, Lame en fer, Gros et Petit fer de masse, Sac de plantes 100 ; Baril de vin et 150 Obsidienne 150 ; Fer de pioche et Savon de Marseille 200 ; Poste à soudure 250 ; Épuisette et 10 Sachets de thé 300 ; Grand filet 350 ; Pioche de mineur et Hache de bûcheron 600 ; Hache de cérémonie 800 ; Scie à métaux, Loupe, Kit de couture et Hallebarde 1 000 ; 4 Boîtes de thé 1 500.
  - En 2010 : « 1000 PA pour 5 munitions de pistolet » (`forum:64765`).
- **Boutique « 650km points »** : sans objet dans un remake privé. À noter pour l'équilibrage : fin 2018, « 5 000 sachets de thé et 100 pets de lapins » offerts à tous (`wiki:650km`).

### Recommandation pour le remake

- Haka : catalogue fixe du wiki ; `guess` 12 offres tirées chaque semaine (lundi 4 h).
- Tickets (`guess`) :
  - Stèle : 0 (50 %), 10 (35 %), 50 (12 %), 100 (3 %).
  - Thé : 0 (40 %), 1 (40 %), 2 (15 %), 3 (5 %).
  - Coffre : une ressource de base, randint(10, 50) (40 %), sinon rien.

### À observer demain

- Offres de Haka sur chaque île visitée.
- Résultats des trois tickets, avec leur texte.

---

## 10. Événements et ruines

### Connu

- **Mini-événements** : les week-ends (du vendredi midi au lundi midi), des multiplicateurs (ramassage ×2, ×3, ×5, ×10 ; coût d'énergie ×0,5 ; aptitude ×5 ; butins spéciaux). Les « micro-événements des devs » sont annoncés par des phrases dans le bandeau et durent de 15 minutes à 2 heures (`wiki:Mini-évènements`, `forum:19402`). Le dev distingue deux sortes d'événements : « Les évents d'Omegames sont annoncés dans les news alors que ceux des dévs sont annoncés par les phrases dans le header » (`forum:28794`).
- **Événements quotidiens** : aucune source V2 d'un calendrier quotidien automatique.
- **Ruines** :
  - Ouvertes de temps en temps, après une annonce (sessions de 10 à 15 jours en 2011-2013 : « du 18 au 31 mai ») ; toutes les ruines de l'archipel ouvrent ensemble (`forum:67062`, 2011).
  - Entrée : **60 % d'énergie** ; une fois dedans, déplacements et actions gratuits, sauf quelques actions spéciales (armoire aux lions −15 %) (sûr, de 2007 à 2013). `forum:7114` (Angelstar, 24/01/2007) : « Pour y entrer il vous suffit d'avoir 60% d'énergie » ; `forum:559` (news de 02, 04 et 05/2013) : « Entrer dans les ruines dépensera 60% de votre énergie ».
  - Sortie à tout moment ; sortie forcée dans un cul-de-sac ; coma → retour à l'entrée.
  - Labyrinthe de 81 cases par île (`wiki:Ruines`) ; plan fixe par île ; contenu des salles variable dans 7 catégories (Bisounours → Ken), plus des salles fixes.
  - Le dev parlait en 2007 de « 200 salles de chaque labyrinthe », « plus de 50 actions » et « plus de 200 réactions » (`forum:7114`).
  - « Faire "gauche-droite" depuis une salle ne vous ramène pas là où vous étiez » (`forum:67062`).

### Contradiction

- Le wiki dit « Entrer dans les ruines qui demande 90% d'Énergie ». Toutes les annonces de 2007 à 2013 disent 60 % (une FAQ de 01/2008, `forum:22700`, mentionne 40 %). Hypothèse : 90 % est soit une erreur du wiki, soit une règle de 2014-2019.

### Recommandation pour le remake

- Ruines : ouverture par l'admin (config), entrée à 60 % (`entry_energy`, valeur V2 sûre).
- Mini-événements : système de modificateurs datés (ressource ×k, coût d'énergie ×k, aptitude ×k, butin supplémentaire par animal), pilotés par l'admin.

### À observer demain

- Coût affiché de « Entrer dans les ruines ».
- Ruines ouvertes à l'ouverture de rétro ?
- Y a-t-il un événement ou un bandeau quotidien ?

---

## 11. Social

### Connu (sûr, `forum:46409`, refonte du 01/10/2008)

- **Amis** :
  - Action « Chercher des survivants » sur les sites de crash et la case des ruines (aussi sur la statue de l'Ancien d'après `data/extract-log.md`). La chance dépend d'Appel à l'aide.
  - Invitation par pseudo (message à accepter, refuser ou mettre en liste noire).
  - Maximum d'amis = Niveau × Appel à l'aide / 10, borné entre 3 et 300.
  - Classement des amis de 0 à 5 étoiles ; onglet « Nouveau ».
  - Fiche d'ami : position, île, dernière connexion.
- **Troc** :
  - Seulement entre amis ; acceptation seulement sur la même île et la même case.
  - 2 propositions envoyées par jour au maximum (réceptions illimitées) ; au plus 200 unités par personne et 100 d'une même ressource.
  - Seulement les ressources de base, chimiques, minérales et végétales (pas de livres, artefacts, bidouilles ni objets de quête).
  - Expiration automatique après 5 jours, avec message de refus. La messagerie automatique n'envoie rien si la boîte dépasse 50 messages.
- **Messages** : messagerie interne ; boîte limitée (≈ 50 messages).
- **Appel à l'aide** : action de recherche, voir plus haut ; le multicompte est toléré.

### Recommandation pour le remake

- Implémenter tel quel.
- `guess` p(trouver un survivant) = 0,05 + 0,01 × Appel à l'aide, parmi les joueurs présents sur une case de crash ou de ruine de la même île dans les dernières 24 h.

### À observer demain

- Écran Amis : limite affichée.
- Écran Troc : limites affichées.

---

## 12. Inscription

### Connu

- **Rétro** (`sources/site/public/inscription.html`) : « Quel objet voulez vous pour débuter ? ». Choix entre :
  - « 3 tubes d'aspirine » (value 18, « soigne les infections ») ;
  - « Une machette à bois » (value 19, « pour couper plus de bois durant 5 jours ») ;
  - « 3 barres de céréales » (value 20, « pour se nourrir en cas de besoin »).
  - Plus, pour tous : « 50 sachets de thé offerts (permet de jouer plus) ».
- **Original** : le même choix des trois objets existait en V1 (`forum:6951`, sondage du 14/01/2007 : « Moi j'ai pris une machette à bois » ; PhilouZ : « j'avais pris les barres de céréales »).
- Le wiki dit « 20 sachets de thé donnés à l'inscription » (`wiki:Artefacts de caractéristiques`), donc 50 est probablement propre à rétro.
- **Île de crash** : elle dépend de la date d'inscription et change périodiquement (`forum:46409`). Pas de campement au départ.

### Recommandation pour le remake

- Formulaire avec les trois choix (identifiants d'objet 18, 19, 20).
- Dons de départ : 50 sachets de thé (rétro) ; configurable (20 en V2).
- Effets : barre de céréales Faim +30 ; tube d'aspirine = remède Fièvre et Infection (`wiki:Maladies`) ; machette à bois +10 % de bois pendant 5 jours.

---

## Questions à vérifier sur 650km rétro demain (par valeur pour le remake)

1. **Énergie** : montant et minute exacts de la récupération (+30 % à :00 et :30 ? ou +15 % à :00 ?). Coût d'un déplacement et d'une action pour un compte non Patreon.
2. **Décroissance horaire** des vitaux (Faim, Soif, Hygiène : 2/1/1 ou 1/1/2 ?), relevée à :59 et :01.
3. **Quantités de ramassage** : vingt clics de « Ramasser des feuilles » sans bonus. La plage 1 à 10 est-elle confirmée ? Plage de « Ramasser des galets ».
4. **Objectifs des niveaux 1 à 12** recopiés mot pour mot, avec le stock à chaque passage. Les ressources sont-elles retirées au passage ?
5. **Chasse** : taux de rencontre sur vingt actions « Chasser » à 0 en Chasse ; feuille de combat complète (ordre des coups, valeur 0 possible, fin après 5 rounds, usure affichée, munitions).
6. **Maladies** : fréquence sur 20 ramassages de champignons (Santé 100 contre moins de 100) ; fenêtre de description de la maladie.
7. **Coma** : valeurs au réveil (50 partout ? énergie 100 ?) et lieu.
8. **Sieste** : gain de santé (20 + Premiers soins ?) ; remise à zéro à minuit ou après 24 h.
9. **Pièges** : coût de pose ; délai avant la première relève ; rendement de trois relèves.
10. **Péremption** : stock de coquillages et de poisson avant et après la mise à jour quotidienne (et à quelle heure).
11. **Ruines** : coût d'entrée (60 ou 90 %).
12. **Inter-îles** : coût du dauphin à la crique.
13. **Tickets et Haka** : gains observés, liste et prix.
14. **Textes des aptitudes** (écran Aptitudes) et de chaque objet de départ.

## Écarts avec nos données actuelles

| Fichier / clé | Valeur actuelle | Ce que disent les sources | Action proposée |
|---|---|---|---|
| `config.example.yaml` `gather.normal` | [2, 6] (guess) | Base 1 à 10 × (1 + bonus) (dev, 2007, `forum:19402`) | Passer à [1, 10] et appliquer un multiplicateur de bonus |
| `config.example.yaml` `gather.high` | [5, 12] (guess) | Joueurs : jusqu'à 35 à 60 avec Bûcheronnage et hache ; l'excavation de silex atteint environ 30 hors événement | Formule de la section 1 (`guess`), dépendante des points d'aptitude |
| `config.example.yaml` `coma.wake_health` | 20 (guess) | Santé, Faim, Soif et Hygiène à 50 %, Énergie à 100 % (`forum:46409`, `forum:10888`) | 50, et remettre aussi les autres vitaux à 50 |
| `config.example.yaml` `decay` | Faim 2 / Soif 1 / Hygiène 1 | Le wiki concorde, mais le Grimoire (2008, toujours en ligne en 2017) dit Hygiène 2 / Soif 1 / Faim 1 | Garder, et trancher demain |
| `config.example.yaml` `energy` | 30 % toutes les 30 min | V2 : 15 % par heure pleine (sûr). Rétro annonce 30 %/30 min (wiki rétro) | Garder pour rétro ; documenter la valeur V2 |
| `config.example.yaml` `books.find_chance` | 0,03 par déplacement (guess) | Modèle original : une case fixe par livre et par joueur ; 100 % pour les livres demandés en objectif (≤ niveau 10) ; chance réduite ensuite ; apparition par niveau | Remplacer par le modèle à cases fixes (section 1) |
| `config.example.yaml` `craft_energy` | 5 (guess) | Aucune source n'indique un coût d'énergie pour fabriquer ; le chapitre Fabrication du Grimoire n'en parle pas | `guess` 0 ; vérifier demain |
| `data/actions.yaml` `boire_de_l_eau`, `prendre_une_douche` | energy 5, gain aléatoire 5 à 35 | Actions du campement gratuites, une fois par jour ; le gain est **fixe selon le niveau de l'équipement** (+5 % par niveau, 1 à 7 ; `wiki:Équipement du campement`, `forum:41602`) | energy 0, une fois par jour (minuit), gain = 5 × niveau de l'équipement |
| `data/actions.yaml` `recolter_son_champ` | energy 5, quantité normale (guess) | Gratuit, une fois par jour ; jardin ×1, botanique ×2, potager ×3 ; aptitudes Culture, Maîtrise de la terre et de l'eau (`forum:41602`) | energy 0, une fois par jour, quantité dépendant du niveau du jardin |
| `data/actions.yaml` `ramasser_des_galets` | quantité normale (guess) | Le wiki donne « Petite » (`wiki:Actions`) | `quantity: small` |
| `data/actions.yaml` boissons de terrain (eau salée, fraîche, de source, cactus) | 5 à 20 pour toutes (guess) | La source « désaltère beaucoup plus que partout ailleurs » (`forum:10888`) ; l'eau de mer est moins efficace (`forum:46409`) ; risque de maladie sauf pour l'eau salée | Différencier (`guess` : salée 2 à 8, fraîche 5 à 15, source 10 à 30) et ajouter le risque de maladie |
| `data/actions.yaml` `se_laver`, `se_baigner_en_eau_vive` | 5 à 20 (guess) | Pas de chiffre ; la baignade en eau vive comporte un risque de maladie ; un savon de Marseille équipé bonifie l'hygiène (`forum:10888`) | Ajouter le risque de maladie ; valeurs `guess` inchangées |
| `data/aptitudes.yaml` | Un seul prérequis par aptitude | Prérequis multiples (section 6, `forum:42408`) | Passer à une liste de prérequis |
| `data/levels.yaml` | Niveaux 1 à 8 | Niveaux 9 et 10 fixes mais inconnus ; générateur au-delà de 10 absent | Relever 9 et 10 demain ; générateur de la section 6 |
| `data/items.yaml` | Pas de Sachet de thé, Barre de céréales, Tube d'aspirine, Pet de lapin, Graine de guarana | Nécessaires pour l'inscription, l'énergie et le coma (`wiki:Artefacts de caractéristiques`) | Ajouter les artefacts de caractéristiques |
| Pièges (non modélisés, `data/extract-log.md`) | — | Coût de pose : 5 % (Grimoire) ou 0 (wiki) ; relève gratuite mais au moins 10 % d'énergie requis | À trancher demain |

## Sources forum effectivement utilisées

46409 (Grimoire, 2008, captures 2016/2017), 18034, 10888, 19402 (.0/.50/.100/.150), 42408, 41550, 41602, 44762, 45548, 5146, 33087, 34565, 33088, 15512, 58259, 20568, 17764, 16566, 43668 (.0/.900/.950), 57969.200, 7114, 67062, 22700, 559 (News 2008-2013), 654, 5750, 130, 1101, 6951, 29748, 65124, 12303, 25014, 22696, 22868, 26475, 32859, 52336, 11013, 10691, 71693, 1698, 12034, 64765, 37205, 28794, 22157, ainsi que les points de données d'objectifs 33823, 16627, 45408, 4181, 30020, 18997, 38423, 66325.
