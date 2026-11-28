# SDD ledger — plan: docs/superpowers/plans/2026-11-28-plan3-social.md
Branch: plan3-social (from main 2ffef43, socle merged)

## Progress
Task 1: déplacée dans le plan socle (déjà sur main)
Task 2: DONE (2972b24) — messagerie (reçus, envoyés, lecture avec garde crossSite, écriture POST+CSRF, suppression des deux côtés, boîte de 50, Notify muet sur boîte pleine). guess : lignes de .viewport, lecture, écriture, « Survivant disparu », « Message automatique ».
Task 3: DONE (67ff9ef) — amis (deux lignes par amitié, étoiles 0-5), invitations par message (Accepter/Refuser/Liste noire), liste noire (retire l'amitié, guess), trouver_ami, MaxFriends = clamp(niveau affiché × Appel / 10, 3, 300). Messages réservés aux amis. guess : fiche d'ami, invitations en attente affichées sous « Nouveau », textes de refus.
Task 4: DONE (c90dacc) — hook registerActionHook("chercher_des_survivants") : joueurs de la case (hors pause et liste noire dans les deux sens) + joueur de passage (site de crash ou ruine, < 24 h) avec p = 0,05 + 0,01 × Appel (guess). Bloc bloc_social_survivants dans le bloc résultat, nombre de blocs ###RAWR### inchangé.
Task 5: DONE (b1158a0) — trocs : Store.WithPlayers (verrous par uid croissant, une transaction BEGIN IMMEDIATE), AcceptTrade (UPDATE … WHERE state='en_attente', RowsAffected 1), 2 propositions/jour depuis 4 h Paris (annulées comprises, guess), 200/100 unités, ressources seules, expiration paresseuse à J+5 avec message. guess : lignes de trocs.html, détail, formulaire de proposition (champs donne_<id>/demande_<id>).
Task 6: DONE (25b229e) — profil (login + ID du joueur connecté, sans e-mail ni Patreon), ChangePassword (garde la session courante), correcteur de compte (game.RepairAccount, nouveau fichier), options (flash, infobulles, demandes d'amitié ; garde crossSite), désinscription par mot de passe (DeleteUser en cascade ; admin refusé). Images copiées octet pour octet.
Task 7: DONE (d0e6052) — pause : State.PausedUntil (omitzero), advancePaused en tête d'Advance (horloges suivent now, boutique continue), Pause au campement ou à la case de départ, sortie manuelle après 72 h. Refus dans Do, commit, Craft, Build, Use, ApplyTrade, proposition de troc. Page de pause sauf options, profil, messagerie, écrire, boutique, goodies.
Task 8: DONE (0f598b5) — goodies.html repris de la capture (URL en /media/7/…), fonds 1-4 copiés, seule la couleur blanche du n° 2 a son lien. TestNoCapturedIdentity (valeurs lues dans la capture au moment du test), TestSocialPagesNoForbiddenContent, TestSocialPagesUTF8.

## Réserves
- `-race` non exécuté : pas de compilateur C sur la machine (cgo). Les tests concurrents (TestAcceptTradeConcurrent, TestWithPlayersNoDeadlock) tournent sans le détecteur.
- TestWithPlayersNoDeadlock : 8 tours × 3 transactions (chaque COMMIT ≈ 80 ms sur ZFS) pour tenir sous 5 s.
- Parcours manuel à deux navigateurs et captures d'écran côte à côte : non faits (pas de navigateur) ; couverts par TestFriendsFlow, TestTradeFlowWeb, TestPausedActionsRefused.
- docs/fidelity.md non régénéré (à faire sur main après fusion).
- `data/*.yaml` inchangés ; `go run ./cmd/extract-wiki` idempotent.

## Fichiers partagés modifiés hors de ceux annoncés par le plan
- internal/web/templates/blocs_jeu.tmpl : `{{else if not .Options.NoFlash}}` dans bloc_environnement (la bannière flash y est rendue, aussi dans les réponses AJAX) ; layout_jeu.tmpl n'a qu'un `{{if}}` (infobulles).
- internal/web/coma.go : jeuPage = requireUser(comaGuard(pauseGuard(next))) (1 ligne).
- internal/game/actions.go, craft.go, use.go : refus pendant la pause après Advance (Do, commit, Craft, Build, Use).
- internal/game/account.go (nouveau) au lieu de modifier repair.go.
