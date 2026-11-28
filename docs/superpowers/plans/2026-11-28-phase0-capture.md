# Phase 0 — capture de 650km rétro (2026-11-28, ouverture 12 h)

But : récupérer le HTML exact de chaque écran du jeu connecté, avec ses images, SWF, CSS et JS, ainsi que la liste de ses formulaires, **en lecture seule**, depuis le compte du propriétaire (non Patreon). On ne joue pas à sa place : le propriétaire joue lui-même et on capture les écrans au fil de sa progression.

## Procédure

1. Le propriétaire se connecte dans Chrome sur `https://650km.nemopointisland.com` et arrive sur `/jeu/jouer.html`.
2. Ouvrir un onglet dédié sur `/jeu/jouer.html`, exécuter `sources/scrapers/capture-retro.js`, puis `await capture650.survey()`.
   - Le résultat liste les pages à lire, les liens écartés (actions, déconnexion, URL avec paramètres) et les formulaires.
   - **Relire chaque lien avant d'aller plus loin.** Tout lien qui modifie l'état du jeu doit rester écarté. Ajouter un motif à `deny` si besoin.
3. `await capture650.run({ allow: [/* pages avec paramètres jugées sûres */] })`
   - Il ne fait que des GET, sur la même origine, une requête à la fois, et s’arrête à 200 pages. À la fin, un bouton « Télécharger la capture » apparaît en haut de la page : cliquer dessus (Chrome bloque les téléchargements lancés par script).
4. (Option sans clic) lancer `node sources/scrapers/capture-receiver.mjs ../archive/retro/incoming` puis `run({ upload: "http://127.0.0.1:8765" })` : Chrome demande une seule fois l’accès au réseau local. Sinon, extraire le zip avec `node sources/scrapers/unzip-store.mjs <zip> ../archive/retro/<date>/`, puis l'importer dans `sources/retro/<date>/`.
5. Recommencer à chaque nouvel écran que le propriétaire débloque en jouant (campement installé, nouveau niveau, livre trouvé, combat, maladie, ruines ouvertes…). Pour les écrans de résultat (combat, ramassage), sauvegarder la page affichée (Ctrl+S, page complète) plutôt que de la recharger.

## Ce qu'il faut capturer en priorité

1. `jouer.html` dans plusieurs états : arrivée, campement installé, coma, maladie, sur chaque type de terrain.
2. Inventaire, fabrication (chaque livre), campement, aptitudes et niveaux, carte (petite et grande), profil, options, amis, messagerie, trocs.
3. Les formulaires : action, paramètres et champs, pour reproduire les vraies URL et les vrais noms de champs.
4. Les textes des messages de résultat (ramassage, refus, combat, coma) et les valeurs observées. La recherche `docs/research/2026-11-27-mecaniques.md` contient la liste des questions à vérifier.

## Après la capture

- Recaler les gabarits `internal/web/templates/*` sur le HTML capturé (mêmes structures, ids, textes).
- Mettre à jour `data/` avec les valeurs observées (`source: retro`) et le registre de fidélité.
- Rétablir le choix de l'objet de départ à l'inscription.
