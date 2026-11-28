# Registre — plan 4 (monde vivant)

Plan : `docs/superpowers/plans/2026-11-28-plan4-monde-vivant.md`. Branche d'intégration : `plan4-integration`, partie de
`0b8f7b8` (main : socle, plan 3 social, 4a, 4c, 4b fusionnés), puis fusion de `plan3-fixes` (`45c15ab`).

## Sous-plans

| Sous-plan | Commits | Fusion sur main |
|---|---|---|
| Task 1, socle du monde | `20b24b7` | `5d11736` |
| 4a, événements et Haka | `354b613` (Task 2), `6947c57` (Task 3) | `c453f7f` |
| 4c, tickets, Nowel, Anciens | `0ede3cf` (Task 8), `e9596c4` (Task 9), `17bc93d` (Task 10) | `00a06f0` |
| 4b, ruines et quêtes | `9872bb3` (Task 4), `365e909` (Task 5), `a2b50e7` (Task 6), `b02c5b9` (Task 7) | `0b8f7b8` |

## Intégration (plan4-integration)

| Bloc | Commit | Contenu |
|---|---|---|
| Fusion | `6546761` | `plan3-fixes` dans `plan4-integration` |
| A | `840f143` | tests de pause et de troc en ruine : un dimanche, plan d'une case, session ouverte (la partie n'est plus vidée par `advanceRuin`) ; refus conservés |
| B | `8703208` | revue 4a/4c : `Scratch` refusé en pause (+ `pauseGuard` sur `extras.html` et `gratter_ticket.html`, sans `comaGuard`) ; Grinch une fois par jour et fronde équipée si équipable ; `c.Nowel.Island` dans `travel.go` ; « Vous récupérez N <objet> » chez Haka ; avis de recherche ≥ 10 PA ; coma sur Nowel le 06/01 |
| C | `8e89dc3` | revue 4b : `ruines.js` (lie `#deplacement-fleche-ruine a` après `ajax.js`) ; `#manger` stable avec `#manger-ruine` dedans, `#deplacement-case` gardé ; recharge après déplacement ; minuit ; `actionEnergy` ; coma par une étape de quête ; `questOnMove` en ruine ; avis consommé à « traces » ; commentaire de l'extracteur |
| D | `0ef4a34` | Task 11 (`feat(world): intégration du monde vivant et registre de fidélité`) |

## Task 11

- Offres de quête de Haka branchées sur l'étape en cours (`questWants` : l'étape demande l'objet et le joueur ne l'a pas).
- Objets de 4a rebranchés sans redéfinition : 6 lots de l'Arbre de Nowel, loupe du « Tombeau perdu » (consommée), boîte de thé
  du coffre de « La carte au trésor ». Extraction relancée : seuls `nowel.yaml`, `quests/*`, `extract-log.md` changent ;
  `extract-wiki -out <copie>` puis `diff -r` : identique (hors fichiers écrits à la main).
- Grinch et modérateurs gardés en Go, documenté (`CHANGES.md`, « Intégration ») : case selon l'heure, une chasse par jour,
  modérateurs dans n'importe quel ordre ; le modèle de quêtes de 4b est une suite ordonnée à case fixe.
- Butin d'événement sur les animaux de Nowel : chemin de combat commun, testé (`TestNowelAnimalsEventLoot`).
- Points d'accroche vides retirés : `routes4a`, `routes4b`, `monde4c`, `doEvent`, `doTicket`, `TicketsConfig`.
- `TestRealDataWorld` (HTTP, vraies données, dimanche 20/12/2026) : ruines de Shaolan (entrée, une salle, sortie), stèle, troc
  chez Haka, vol pour Nowel. Les changements de case entre deux étapes passent par `setState` (le trajet à pied n'est pas
  l'objet du test).
- `TestWorldNoForbiddenContent` : pages du plan 4 sans Patreon, île partenaire, mercredi, mécène, fondateur, tir aux lapins,
  classement, ni joueur du rétro (noms lus dans la capture au moment du test). « Lapin » seul reste permis (Lapin de Nowel).
- `cmd/fidelity` compte `events`, `haka`, `ruins`, `quests`, `tickets`, `nowel`, `ancients` et liste les réglages `guess` du
  plan 4 ; `docs/fidelity.md` régénéré par `go run ./cmd/fidelity > docs/fidelity.md`.
- `data/CHANGES.md` : sections 4a/4b/4c fusionnées sous « Monde vivant (plan 4) », plus « Intégration ».
- `README.md` : état du projet.

## Correspondance des `guess` avec « Sources des valeurs »

Les `guess` du rapport (`docs/fidelity.md`) relèvent tous d'une ligne du tableau du plan ou d'une note de `CHANGES.md` :
terrains enneigés et actions de Nowel (« Nowel, grille, terrains » ; détails 4c), étapes de quêtes devinées (« Quêtes, étapes »,
écarts de 4b), lots du coffre d'abondance (« Tickets à gratter, probabilités »), actions des modérateurs et retour de Nowel
(« Nowel, quêtes des modérateurs »), offrandes (« Anciens, contenu des offrandes »), salle de l'élu (« Salles, probabilités »).
Ajouts de l'intégration, notés dans `CHANGES.md` : Grinch une fois par jour, avis de recherche ≥ 10 PA, avis consommé,
`ruines.js`.

## Réserves

- **Énergie d'entrée des ruines** : 60 % reste un `guess` à relever sur le rétro un dimanche.
- **Pause en ruine** : texte de `plan3-fixes` gardé (« Vous ne pouvez pas vous mettre en pause dans les ruines. »), pas
  « Sortez d'abord des ruines. ».
- **`#manger` en ruine** : le conteneur garde son id et perd ses dimensions par un style en ligne (`guess`) ; rendu non vérifié
  dans un navigateur (aucun disponible ici).
- **Minuit** : le message renvoyé est la dernière ligne du journal ; elle reste aussi dans le journal du joueur.
- **Temple des devs** (Namoha) et quêtes temporaires : hors de ce plan.
- Points d'accroche retirés : les préfixes `event_` et `ticket_` ne sont plus des genres d'action valides ; un plan futur qui
  voudrait une action d'événement les rétablira avec son gestionnaire.
- `-race` non exécuté (pas de compilateur C).
