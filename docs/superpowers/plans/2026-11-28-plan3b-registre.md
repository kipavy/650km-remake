# SDD ledger — plan: docs/superpowers/plans/2026-11-28-plan3b-recalage.md
Branch: plan3b-recalage (from main 83d28df)

## Progress
Task 1: implementer DONE_WITH_CONCERNS (54bfd89) — transitional CSS kept, no screenshot (no browser), JS under /javascript/ (plan typo)
Task 1: review CHANGES_REQUESTED — 1 important (Bientôt hides existing inventory sections/objectifs → 302), 5 minor; ajax.js « Dekronia » comment kept (byte-exact asset), noted in test
Task 1: fix round 1 dispatched
Task 1: fix round 1 (73a9d69) — 6/6 addressed, verified active-class loop covers the 4 real pages
Task 1: complete (83d28df..73a9d69, 1 fix round)
Task 2: implementer DONE_WITH_CONCERNS (ebec18d) — JS 405 until T3 (noscript fallback), level-up as POST+CSRF (no state-changing GET), 39 guessed retro_ids ≥1000, recoloured jaune/rouge bars → replacing with real crawl
Task 2: review CHANGES_REQUESTED — 1 critical (input type=image x/y refused by formFields), ajax.js w/o GET route until T3, 7 minor; ids 19/28 carried to T4; fix round 1 dispatched
Task 2: fix round 1 (e6b5a2a) — 7/7 verified by controller (button, lowercase, meteo, guesses, no auto-numbering, ids test, dead code)
Task 2: complete (73a9d69..e6b5a2a, 1 fix round)
Task 3: implementer DONE_WITH_CONCERNS (c244c37) — 18 blocks, action_choix POST guess for dolphin/trap, coma=1/true (rétro mechanism)
Task 3: review CHANGES_REQUESTED — 1 critical (camp/nap links not bound by ajax.js → restore rétro campement actionner.html?id GET), energy colours, absent Sec-Fetch-Site → 403 per plan, choice forms not refreshed, 7 minor; fix round 1 dispatched
Obs 14:19: énergie +30 % par palier horaire (pas continu) → T4
Task 3: fix round 1 (e28d573) 11/11; controller fix (fieldset white bg was invented, rétro CSS gives #F5EDE1)
Task 3: complete (e6b5a2a..HEAD, 1 fix round)
Task 4: implementer DONE (ca2b23c) — energy hourly mode, crash-site ids 19/26/27/28, ranges, guarana
Task 4: review CHANGES_REQUESTED — hourly tick contradicted (no tick at 13:00; one +30 between 13:43–14:19) → tick period/alignment configurable+guess, feuilles max 10, guarana per-seed, 7 minor; fix round 1 dispatched (concurrently with T5 implementer, named git add only)
Joueur: relevé d'énergie à chaque cycle, cycles 10–15 min jusqu'à ~16:30 pour trancher la période
Task 4: fix round 1 (ed87a7b) 9/10; point 5 (guarana text in inventory effects pages.go:282) carried to T6
Task 4: complete (10587e8..ed87a7b, 1 fix round; tick period pending observations)
Task 5: implementer DONE_WITH_CONCERNS (af87aad) — hamac still auto-given at camp install; only abri (73) constructible via fabriquer_campement
Task 5: review dispatched ∥ Task 6 implementer dispatched (named git add)
Task 5: review CHANGES_REQUESTED — level-up msg internal level, récupérateur (id 75) not campement-buildable + camp items via fabrication bypass Build, hamac auto-given vs rétro free build (405), 8 minor; fix round 1 dispatched (∥ T6)
Task 5: fix round 1 (22bb2eb) 11/11 — hamac 405 free build, récupérateur 75, camp items out of Craft; committed via update-ref beside T6 WIP (lesson: no more concurrent implementers in one tree → use worktrees)
Task 5: complete (ed87a7b..22bb2eb, 1 fix round)
Task 6: implementer DONE (f88fbf1) — known: item retro_ids guessed by order from 3000 (must be explicit table)
Task 6: review dispatched ∥ Task 7 implementer in isolated worktree (branch plan3b-t7 from f88fbf1)
Task 6: review CHANGES_REQUESTED — BLOCKER outil-slot items (canne, collet) not equippable (level objectives impossible), item retro_ids auto-numbered → explicit table, invisible-item test, coma tests, markup nits; fix round 1 dispatched
Task 6: fix round 1 (e534640) 6/6
Task 6: complete (22bb2eb..e534640, 1 fix round)
Task 7: implementer DONE_WITH_CONCERNS (033b8e5 on plan3b-t7, isolated worktree) — merged into plan3b-recalage cleanly; full tests green, extractor idempotent; known: recipe fabricable ids auto-numbered from 5000
Task 7: review dispatched
Task 7: review CHANGES_REQUESTED — fabricable auto-numbered → = product item id (284, 280-283 retro), intermediate energy, empty sections, capture GIFs, 6 minor; fix round 1 dispatched (main tree)
Task 7: fix round 1 (2a29b27, ff from plan3b-t7-fix) 10/10; full tests green, extractor idempotent
Task 7: complete (e534640..2a29b27, 1 fix round)
Final branch review dispatched (incl. end-to-end new player run, migration from main DB)
Final review: CHANGES_REQUESTED — ~70 camp elements unobtainable (only 73/75/405 buildable), generated objectives may target them; fidelity.md stale, CHANGES contradiction, U+200E image 404, book objective text; e2e run otherwise clean (no 500), migration from main DB OK. Fix dispatched. Point 7 (Dekronia credit on public pages, pre-existing) → plan 5 audit.
Final review fix (cf8e6a9): 64 camp recipes buildable (build_id 6000+ guess, 73/75/405 retro), obtainable objectives, fidelity regen, U+200E strip
Controller fix (9981245): Sec-Fetch-Site absent over LAN HTTP → same-host Referer required (browsers send Fetch Metadata only to secure origins)
Plan 3b complete — merged into main.
