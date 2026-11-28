# Fixtures AJAX (`###RAWR###`)

Réponses de `GET /jeu/action.html?id=<n>` et `GET /jeu/refresh_objectif.html`, relevées sur le rétro le 2026-11-28
(`/srv/650km/joueur/raw/2026-11-28.jsonl`). Le domaine, le nom de l'île du compte et toute donnée personnelle ont été
remplacés par des valeurs neutres. 18 blocs (0 à 17), voir `assets/javascript/ajax.js`.

| Fichier | Source | Statut |
|---|---|---|
| `ramassage_pluriel.txt` | ligne 0, id=8 « Vous récupérez 10 unités de fruits et légumes » | capture |
| `ramassage_singulier.txt` | ligne 20, id=3 « Vous récupérez 1 feuille » | capture |
| `ramassage_bois_singulier.txt` | ligne 44, id=6 « Vous récupérez 1 bois » | capture |
| `refresh_objectif_restants.html` | ligne 1 (« Niveau 0 - Objectifs restants ») | capture |
| `refresh_objectif_niveau.html` | ligne 5 (bouton de passage de niveau) | capture |
| `deplacement.guess.txt` | aucun déplacement capturé : 18 blocs comme `ajax.js` les lit, bloc 2 inventé | guess |
| `rien_trouve.guess.txt` | aucun « rien trouvé » capturé : même squelette, texte de la tâche 4 du plan | guess |
