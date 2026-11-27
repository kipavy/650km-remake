# 650km remake — conception

Date : 2026-11-21 · Statut : à valider

## 1. Intention

650km (Omegames, 2006-2019) est un jeu de survie multijoueur par navigateur. Il a fermé en 2019. Son créateur, Alain Truffier (Dekronia), le relance sous le nom de « 650km rétro » le 2026-11-28. Cette version se veut identique à la V2 et finance son nouveau jeu via Patreon.

Le propriétaire de ce projet veut **préserver le jeu pour toujours** et **l'héberger lui-même pour jouer entre amis**, indépendamment de la survie du service officiel. Le créateur a autorisé par écrit (Discord) la récupération des assets à des fins d'archivage et de préservation.

Le résultat attendu est un remake **le plus proche possible de l'identique** de la V2 telle que 650km rétro la sert. Un joueur de l'époque doit reconnaître le jeu : mêmes écrans, mêmes textes, mêmes images et SWF, mêmes règles, même rythme.

## 2. Objectifs, non-objectifs, anti-objectifs

**Objectifs**
- Reproduire le contenu complet de la V2 :
  - les 5 îles de 9×9 (Shaolan, Mokona, Inaho, Karaho, Melanah), plus Nowel en saison ;
  - les terrains et leurs actions, le ramassage, les jauges vitales, l'énergie et le coma ;
  - les maladies, la péremption, la solidité ;
  - le campement et ses équipements, la fabrication (bidouilles, vêtements, armes, boucliers), les livres et les aptitudes ;
  - les niveaux et leurs objectifs, la chasse et le combat, les points d'aventure et la Pirogue de Haka ;
  - les ruines (labyrinthes), les quêtes, les événements quotidiens et les mini-jeux (stèle, tickets à gratter) ;
  - l'add-on « Réveil des Anciens », offert ;
  - les fonctions sociales : amis, appel à l'aide, troc sur la même case, messages.
- Reprendre l'apparence d'origine : HTML et CSS calqués sur 650km rétro, images et SWF d'origine affichés par Ruffle.
- Garder le rythme d'origine en temps réel, avec un multiplicateur de temps réglable.
- Fournir une configuration simple pour toutes les valeurs devinées (probabilités, formules).
- Une instance privée, sur invitation, pour un petit groupe d'amis (une dizaine de joueurs).

**Non-objectifs**
- Les avantages Patreon du rétro et **tout paiement réel**.
- La météo (mécanique V1 seulement, absente de la V2).
- La V1, la V2.5, la V3/V3D et Nemo Point Island.
- La version espagnole.
- La montée en charge au-delà de quelques dizaines de joueurs.
- Le mobile au-delà de ce que l'original permettait.

**Anti-objectifs** (le projet échoue s'il fait cela, même s'il « marche »)
- Une réinterprétation modernisée (SPA, nouveau design, règles « améliorées »).
- Une instance publique qui concurrence le rétro officiel. L'autorisation porte sur l'archivage, pas sur une alternative publique.
- Diffuser les assets du jeu (images, SWF, textes) hors de l'instance privée.
- Une installation fragile qui nécessite de l'entretien pour continuer à tourner dans dix ans.

## 2 bis. Boutique (décision du 2026-11-27)

La boutique d'origine est reconstituée, mais **sans argent réel** :

- même page et même catalogue que l'original (objets et prix en « points boutique »), dans la mesure où les sources le donnent ;
- les points boutique sont une monnaie fictive : chaque joueur en reçoit un petit montant par jour (réglable en configuration) ;
- l'admin peut en donner facilement, à un joueur ou à tous, depuis la page d'administration ;
- l'add-on « Réveil des Anciens » est ouvert à tous, sans achat.

## 3. Contraintes

- **Droits.** Les textes, images, sons et le code de 650km appartiennent à Studio Dekronia. L'autorisation du créateur couvre l'archivage et la préservation.
  - **Le dépôt de code reste privé pour toujours.** Il n'a pas vocation à être publié (décision du 2026-11-21). Les textes de l'interface (menus, boutons, noms d'actions, messages) peuvent donc rester directement dans les gabarits, comme dans l'original.
  - **Tous les textes du jeu sont versionnés dans le dépôt** (décision du 2026-11-21). Cela couvre les textes de l'interface dans les gabarits, ainsi que les fichiers de données de contenu (5.3) avec leurs noms, descriptions, textes de quêtes et valeurs. Chaque correction est ainsi tracée dans git.
  - **Tout le reste est aussi versionné** (décision du 2026-11-21). Le dépôt est l'archive de préservation complète :
    - `assets/` : assets binaires servis par le jeu (images, SWF, sons, CSS d'origine, Ruffle figé) ;
    - `sources/` : toutes les sources brutes (dump du wiki, miroir du site, forum archivé, SWF décompilés, captures du rétro, index Wayback) ;
    - `data/` : données de contenu ;
    - le code.
  - **Exclus du dépôt :**
    - les outils retéléchargeables (JRE et JPEXS portables) ;
    - la base SQLite d'une instance en marche, sauvegardée par PBS.
  - Si le forum rend le dépôt trop lourd (plus d'environ 1 Go une fois compressé par git), il est stocké sous forme d'archive compressée dans `sources/`, plutôt qu'en milliers de fichiers.
- **Sources.** Le serveur d'origine (Java/Spring Security) n'est pas récupérable. La logique est reconstruite à partir de sources, par ordre de priorité :
  1. les captures de 650km rétro, faites à partir du 2026-11-28 (HTML de chaque écran, comportement observé) ;
  2. le wiki Fandom (archivé en entier : 3 424 pages, 2 281 images) ;
  3. l'ancien forum, archivé depuis la Wayback Machine (en cours) ;
  4. à défaut, une estimation réaliste, marquée comme telle et réglable.
- **Hébergement.** Un conteneur LXC sur le Proxmox du propriétaire, sauvegardé par PBS.
- **Calendrier.** Les écrans connectés ne seront visibles qu'à partir du 2026-11-28. Tout ce qui précède s'appuie sur le wiki.

## 4. Approches envisagées

| | Approche | Compromis |
|---|---|---|
| **A (retenue)** | **Go + SQLite, pages générées par le serveur.** Formulaires et rechargement complet, comme l'original. | Fidélité naturelle au modèle d'origine. Un binaire sans dépendances, très léger et durable. Un peu plus verbeux pour itérer sur les règles. |
| B | Bun/TypeScript (Hono) + SQLite, même principe | Itération plus rapide, mais runtime et dépendances npm à maintenir, moins durable. |
| C | SPA (React) + API | Écartée : elle s'éloigne du fonctionnement d'origine, demande plus de travail pour moins de fidélité et vieillit vite. |

Le propriétaire a choisi A.

## 5. Conception

### 5.1 Architecture

- **Un seul binaire Go** (`net/http`, `html/template`), compilable sans CGO. Pilote SQLite en Go pur, par exemple `modernc.org/sqlite`, pour compiler aussi bien pour x64 qu'ARM64.
- **SQLite** en mode WAL. Un fichier unique, sauvegardé avec le LXC.
- **Les gabarits et les données de contenu sont dans le dépôt** : HTML calqué sur les captures, plus le contenu en YAML (voir 5.3).
  - **Les assets binaires sont dans `assets/` du dépôt**, servis depuis ce répertoire : images, SWF, sons, CSS d'origine. Le chemin reste configurable pour le déploiement.
  - Les gabarits contiennent la structure HTML et les textes de l'interface. Les libellés liés au contenu (noms et descriptions d'objets, textes de quêtes) viennent des fichiers de données.
- **Ruffle** est auto-hébergé, dans une version figée, et servi depuis le répertoire d'assets.
- **Les URL reprennent celles de l'original** autant que possible : `/public/accueil.html`, `/jeu/jouer.html`, `/j_security_check`, `/media/7/...`, etc. Ainsi, les liens internes du HTML et des SWF capturés fonctionnent sans réécriture.

### 5.2 Moteur de règles et temps

- Les règles du jeu vivent dans un **paquet Go pur, sans HTTP ni base**. Il est testé par des tests en tableau, et le générateur aléatoire y est injectable pour des tests déterministes.
- **Le temps est évalué à la demande.** L'état d'un joueur stocke l'horodatage de sa dernière mise à jour. À chaque requête, une fonction `advance(state, now)` applique le temps écoulé :
  - la baisse des jauges ;
  - les effets des maladies et leur fin ;
  - la régénération d'énergie, par paliers ;
  - la fin du coma ;
  - la péremption quotidienne des ressources ;
  - l'usure éventuelle.

  Elle est idempotente et déterministe.
- **Valeurs connues du wiki** (à confirmer par les captures) :
  - faim −2 %/h, soif −1 %/h, hygiène −1 %/h (l'hygiène baisse aussi en mangeant) ;
  - action standard 5 % d'énergie, déplacement 2 %, pose ou relève de piège 0 % ;
  - énergie +30 % toutes les 30 min ;
  - coma de 4 h quand la santé atteint 0 %, avec réveil au campement ;
  - sieste au hamac une fois par jour : +100 % d'énergie, +20 % de santé ;
  - maladies : durée, effets horaires et règle de cumul (même niveau : on garde la maladie et on ajoute la moitié de la nouvelle durée ; niveau supérieur : on la remplace, avec le même calcul) ;
  - attaque et défense : +1 par tranche de 10 % de santé, puis bonus d'aptitudes et d'équipement ;
  - 6 points d'aptitude par niveau ;
  - objectifs fixes pour les niveaux 1 à 10, aléatoires et de difficulté croissante au-delà.
- **Le monde a un planificateur interne** (une goroutine, fuseau Europe/Paris). Il gère :
  - le calendrier des événements quotidiens ;
  - l'ouverture des ruines ;
  - la saison de Nowel ;
  - les remises à zéro quotidiennes (stèle, sieste).

  Ces tâches sont rattrapables au redémarrage : on les calcule depuis la date, sans dépendre d'une exécution manquée.
- **Le multiplicateur de temps sert aux tests et à l'admin**, pas à un mode de jeu accéléré. Il n'accélère que les vitesses : jauges, énergie, maladies, coma, péremption. Le calendrier reste réel (jours Europe/Paris, événements quotidiens, ouverture des ruines, Nowel, remises à zéro quotidiennes). Une horloge injectable permet aussi les tests.
- **Fichier de configuration** (`config.yaml`) :
  - multiplicateur de temps (1 par défaut) ;
  - surcharges de probabilités et de formules ;
  - chemin des assets et des données ;
  - comptes administrateurs ;
  - port d'écoute.

### 5.3 Données de contenu

- Le contenu est décrit dans des **fichiers de données YAML versionnés dans le dépôt** (`data/`). Il comprend :
  - objets, ressources et leurs durées de péremption ;
  - recettes (coût de fabrication, livre requis, aptitude requise) ;
  - terrains et leurs actions ;
  - cartes des 5 îles (9×9, terrain par case) ;
  - animaux (rareté, attaque, défense, butin, points d'aventure) ;
  - maladies et remèdes ;
  - niveaux et objectifs ;
  - aptitudes et leurs prérequis ;
  - livres ;
  - équipements du campement ;
  - offres de la Pirogue de Haka ;
  - quêtes, ruines et événements.
- **Chaque valeur porte sa provenance** : `retro`, `wiki`, `forum` ou `guess`. Un rapport (« registre de fidélité ») liste toutes les valeurs `guess` restantes.
- **Un outil d'extraction** (dans le dépôt) produit une première version de ces fichiers à partir du wikitext archivé (tableaux, modèles `{{objet|...}}`). Elle est ensuite relue et corrigée à la main.
- **Le dépôt contient aussi un schéma** et des tests de validation des fichiers de données. Les tests du moteur utilisent un mini-jeu de données fictif, pour ne pas casser à chaque correction de contenu.
- **Quêtes et ruines** : des machines à étapes décrites en données (conditions, actions disponibles, récompenses, textes). Un point d'accroche en Go est permis pour les cas que les données ne savent pas exprimer.

### 5.4 Comptes, social, administration

- **Inscription sur code d'invitation**, généré par l'admin. Identifiant et mot de passe (bcrypt), session par cookie.
- **Social** :
  - amis (invitation par pseudo, appel à l'aide sur la case) ;
  - troc entre amis sur la même case ;
  - messagerie.
- **Page d'admin** (comptes administrateurs uniquement) :
  - créer des invitations ;
  - déclencher ou programmer un événement ;
  - ouvrir les ruines ;
  - consulter et corriger l'état d'un joueur ;
  - recharger les données et la configuration sans redémarrage.

### 5.5 Déploiement

- Un LXC Debian sur le Proxmox, avec un service systemd. Le binaire, le répertoire d'assets et de données, la configuration et la base SQLite sont dans le conteneur.
- Accès privé : réseau local ou Tailscale. L'exposition HTTPS est laissée au constructeur, via le reverse proxy existant si besoin.
- Sauvegarde par PBS (déjà en place).

### 5.6 Phases

0. **Capture du rétro (dès le 2026-11-28).** Avec le compte du propriétaire et en lecture seule, constituer :
   - un catalogue des écrans : HTML de chaque page et de chaque résultat d'action observé ;
   - tous les SWF et images servis, décompilés avec JPEXS (outils portables dans l'archive) ;
   - les écarts relevés avec le wiki.

   Le compte progressera au fil de parties normales, que le propriétaire joue lui-même. Aucun automate ne joue.

   Le compte de capture **n'est pas membre Patreon**. Les valeurs observées sont donc celles de la V2 : pas d'énergie accélérée ni d'actions moins chères, et aucun écran réservé aux membres Patreon.
   - Si une capture montre un élément propre à Patreon, il est exclu du catalogue.
   - L'accès anticipé (réservé aux membres Patreon) n'est pas utilisé : la capture commence le 2026-11-28.
1. **Boucle de base**, jouable de bout en bout sur une île :
   - inscription et connexion ;
   - installation du campement ;
   - déplacement et mini-carte ;
   - ramassage ;
   - jauges, énergie et coma ;
   - inventaire et péremption ;
   - fabrication avec livres ;
   - niveaux 1 à 10 et aptitudes.
2. **Le reste du jeu solo :**
   - les 5 îles et la barque ;
   - la chasse et le combat ;
   - les armes, vêtements et boucliers, avec leur solidité ;
   - les maladies et remèdes ;
   - les pièges et la pêche ;
   - les objectifs aléatoires après le niveau 10.
3. **Social :** amis, appel à l'aide, troc, messages.
4. **Monde vivant :**
   - événements quotidiens ;
   - ruines (labyrinthes) et quêtes ;
   - points d'aventure et Pirogue de Haka ;
   - stèle et tickets à gratter ;
   - Nowel ;
   - Réveil des Anciens.
5. **Admin, finitions et audit de fidélité.**

Les phases 1 et 2 peuvent commencer avant le 28/11 en s'appuyant sur le wiki. Leurs gabarits seront recalés sur les captures ensuite.

### 5.7 Vérification de la fidélité

- Pour chaque écran du catalogue de captures, une comparaison du HTML produit par le remake avec le HTML capturé, normalisé : valeurs variables masquées, espaces ignorés. Les écarts sont listés.
- Le registre de fidélité indique la part de valeurs `guess` restantes. L'objectif est qu'il n'en reste que là où aucune source n'existe.

## 6. Laissé au constructeur

- Le découpage interne des paquets Go, le schéma SQL précis et la bibliothèque YAML.
- Le format exact des fichiers de données et de l'outil d'extraction.
- La méthode de capture en phase 0 (navigateur piloté, export HTML, HAR), à condition qu'elle reste en lecture seule et ne joue pas à la place du propriétaire.
- Le choix et la fréquence des estimations (`guess`) quand aucune source n'existe. Elles doivent rester réalistes, cohérentes avec le wiki, documentées et réglables.
- L'exposition réseau (port, reverse proxy, TLS).
