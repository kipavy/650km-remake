# SDD ledger — plan: C:\Users\kikik\650km-remake\docs\superpowers\plans\2026-11-21-plan1-fondations-boucle-de-base.md

Spec: docs/superpowers/specs/2026-11-21-650km-remake-design.md
Branch: plan1-boucle-de-base (from main f9522c4)

## Pre-flight scan

| Tasks | Shared file/interface | Finding |
|---|---|---|
| T1 self | .gitignore | Does not list `.superpowers/` (SDD workspace) → Ruling A |
| T2→T4 | wikitext.Templates/Tables/FileLinks/Inner/PlainText | consistent |
| T3→T4,T5-8,T10 | content.* types, Load, Validate, testdata/mini | consistent; game tests reach mini via ../content/testdata/mini |
| T3 self | tests vs Validate rules | consistent |
| T4 self | TestIslandShaolan "± cases rares" vague | Ruling B |
| T5↔T10 | config.Config / Load | fixed in plan: T5 Default only, T10 Load; consistent |
| T5→T6,T7,T8 | State, Advance, RNG, Config fields (CraftEnergy, ComaWakeHealth) | consistent |
| T6↔T7 | actions.go Do (T7 adds book find into Do) | T7 modifies T6 file — allowed, noted |
| T6 self | move into sea needs item `barque` | id must match T4 extraction; Ruling C |
| T7→T13 | Craft(s,c,cfg,item,n,now), Equip | consistent |
| T8→T13 | Progress, LevelUp, Allocate | consistent |
| T9→T11-14 | store API, WithPlayer | consistent |
| T11→T12-14 | web.New(cfg,c,st,now) | consistent |
| T12 self | TestConcurrentActions energy math (20×5=100) needs fixed clock | covered by injected now |
| T15 self | forum import depends on external download finishing | Ruling D |

Rulings:
- Ruling A: T1 .gitignore also lists `.superpowers/` — workspace scratch must not be committed — cost if wrong: none.
- Ruling B: TestIslandShaolan asserts exact per-terrain counts from Shaolan.wiki for the classic terrains, counting rare-terrain cells separately; any wiki inconsistency is documented in data/CHANGES.md and the test asserts the corrected value — vague "±" otherwise untestable — cost: small rework.
- Ruling C: boat item id is whatever T4 extracts for "Barque" (expected `barque`); T6 references it via a constant `BoatItem = "barque"` and TestDataLoads/T6 ensure it exists in data — cost: rename.
- Ruling D: if forum download not finished when T15 runs, T15 imports what exists is NOT allowed (partial archive); instead T15 skips step 4 and ledger notes it as a follow-up for the controller — cost: one manual import later.

## Progress
Task 1: dispatched (base f9522c4, implementer sonnet)
Task 1: implementer DONE_WITH_CONCERNS (247a87b). Forum not imported (download running). Wiki images: archive has 0 images (all 2281 got 403 from Fandom CDN) — controller misread earlier; surfaced to user, not worked around.
Ruling E: plan tasks referencing /wiki-img/ proceed with images absent (broken <img> until phase-0 capture provides game images) — cost: cosmetic only.
Task 1: complete (commits f9522c4..247a87b, review clean; go1.27.4 verified)
Task 2: dispatched (base 247a87b)
Task 2: implementer DONE_WITH_CONCERNS (6e1cc7b) — no RED run recorded (TDD order skipped); reviewer judges test strength
Task 2: complete (commits 247a87b..6e1cc7b, review clean; minors noted: triplicated depth scan, PlainText leaves templates)
Task 3: dispatched (base 6e1cc7b)
Ruling F (T3 dispatch): Terrain.Animals not validated (animals = phase 2); CellLabel/ParseCell helpers added to content/types.go for T4/T6; error id for island cells = '<island> <cell>' — cost: none.
Task 3: implementer DONE (7a404cc)
Task 3: minor (deferred): yaml non-strict (KnownFields) lets field typos pass
Task 3: minor (deferred): island error filename derived from id, id==basename unchecked
Task 3: minor (deferred): loose substrings in TestValidateOtherRules; missing tests for non-book Book, unknown Special terrain, bad kind/category
Task 3: fix round 1/5 (1 addressed, 0 open — duplicate/empty ids; commits 7a404cc..1c6fe44)
Task 3: complete (commits 6e1cc7b..1c6fe44, review clean after 1 fix round)
Ruling G (T4): wiki images absent → Step 6 grid check against Carte_<île>.jpg impossible; instead cross-check each island against the terrain-count table on its island page (Shaolan.wiki, Mokona.wiki, …) and the rare-terrain coordinate table; document mismatches in data/CHANGES.md — cost: some grid cells may be wrong until phase-0 capture (in-game mini-map).
Task 4: dispatched (base 1c6fe44, implementer opus)
Task 4: implementer DONE_WITH_CONCERNS (5df82b4) — grids have ocean placeholders where wiki lacks coords (Plage/Plaine everywhere); quest books book_level 0; levels only 1-8 in wiki
Task 4: review Needs fixes — 3 Important: (1) ocean placeholders contradict wiki (plan-mandated via Ruling G), Shaolan has no plage → no start cell; (2) book_level 0 quest books would be found at level 1 by T7 rule; (3) quantity `low` outside normal|high.
Ruling H (T4 #1): uncovered cells are land per island-page count tables → fill with the terrain(s) whose island-page count is short (plage/plaine/lisière), source wiki when the counts determine them uniquely, else plage + source guess; drop `ocean` from grids. Map images (Carte_*.jpg) being recaptured may refine later — cost: some cells wrong until maps/capture.
Ruling I (T4 #2): book_level 0 means "not obtainable by gathering" (quest/ruin/building books); data stays; Task 7 brief amended at dispatch: book-find skips BookLevel==0 — cost: none.
Task 4: minor (deferred): recipes with empty book vote for gated items (lance_empoisonnee, brique) craftable from start; unmodelled camp unlock conditions craftable immediately; unlocks last-write-wins; repeated parsing; only first `requires` alternative kept (douche/récupérateur upgrades); duplicate glaive items.
Ruling J: images recaptured via user's Chrome (user authorized): zip1 1367 GIFs sha1-ok; non-GIF zip pending user allowing multi-download (83 sha1-ok, 405 size+type ok, 503 cdn-optimized); 4 GIFs with broken escaped names lost.
Task 4: fix round 1/5 (2 addressed [ocean filled, low→normal], residual count mismatches; commits 5df82b4..574c7d8)
Controller: imported 2277 wiki images (de8c56e) — <Île>_environnement.jpg are exact 9x9 terrain-icon grids.
Ruling H2: island grids transcribed from environnement images become authoritative (source wiki), supersedes Ruling H heuristic — cost: transcription errors, caught by caption-count tests.
Task 4: fix round 2 dispatched (base 574c7d8)
Task 4: fix round 2 commit ffc71fd landed before session restart; implementer fix report missing — controller ran go test ./... (all ok) as evidence.
Task 4: fix round 2/5 (2 addressed; commits 574c7d8..ffc71fd; transcription spot-checked Shaolan+Mokona OK)
Ruling K: Shaolan caption says 67/14 but consistent counting (same rule as Mokona, which matches its caption exactly) gives 68/13; accept 68/13, caption likely wrong — cost: one cell classification.
Task 4: complete (commits 1c6fe44..ffc71fd, 2 fix rounds, minors deferred)
Task 5: dispatched (base ffc71fd, implementer opus)
Task 5: implementer DONE_WITH_CONCERNS (d499b8d)
Ruling L: accept T5 open choices — coma exit only via T6 'Sortir du coma' action (plan); decay applied before health check within a tick; energy regen continues in coma (guess); spoiled-to-0 consumables removed from inventory map; NewState uses defaults; multiplier<=0 treated as 1 (T10 Load rejects it anyway); Advance with earlier time is a no-op — cost: small rule tweaks after phase-0 capture.
Task 5: complete (commits ffc71fd..d499b8d, review clean)
Task 5: minor (deferred): non-integer multiplier distorts rates (per-tick rounding); no test for energy regen x multiplier
Task 5: carry→T6: coma exit must set Sante=ComaWakeHealth (>0) and InComa=false; carry→T9: GetPlayer/WithPlayer must ensure non-nil Vitals/Inventory/Equipped/Aptitudes maps after JSON decode
Task 6: dispatched (base d499b8d, implementer sonnet)
Ruling M (T6 dispatch): BoatItem=barque, NapItem=hamac consts; built-in actions sortir_du_coma and manger (not in data); directions n/s/e/o French; camp-only actions listed at camp when Requires owned; empty Quantity = normal; State gains Start Pos if needed — cost: small.
Open issue (deferred): hamac has no recipe in data → nap unreachable in play until a source for hamac is found (wiki Équipement du campement / capture).
Task 6: implementer DONE_WITH_CONCERNS (f1edb43) — no RED run; Available uses time.Now()
Ruling N: plan defect — Available needs the clock; public signature becomes Available(s *State, c *content.Content, now time.Time) (web layer injects now) — fixed in T6 fix loop; downstream briefs (T12) use this signature — cost: none.
Task 6: ⚠ own_camp resolved: plan T8 Progress evaluates own_camp as Camp != nil — no state needed.
Task 6: minor (deferred): camp_install/nap check but don't deduct act.Energy; TestMoveDirections skips 'no'; refusal tests snapshot via clone(); no test for gather-requires refusal and wash; gather message prints id not Name; hardcoded grid bound 8; builtinMove lacks Source.
Task 6: fix round 1/5 (1 addressed; commits f1edb43..f80246e)
Task 6: complete (commits d499b8d..f80246e, review clean after 1 fix round)
Task 7: dispatched (base f80246e, implementer sonnet)
Task 7: implementer DONE (d6b02b9)
Task 7: minor (deferred): consuming an equipped item leaves Equipped dangling; no test for Equip replacing occupied slot; RNG drawn even when no eligible book.
Task 7: fix round 1/5 (1 addressed; commits d6b02b9..47f2e5e)
Task 7: complete (commits f80246e..47f2e5e, review clean after 1 fix round)
Task 8: dispatched (base 47f2e5e, implementer sonnet)
Task 8: implementer DONE (4a95f4a)
Task 8: complete (commits 47f2e5e..4a95f4a, review clean)
Task 8: minor (deferred): TestAllocateInvalid lacks unchanged-state asserts; TestLevelUpRefusedNoNextLevel doesn't check points; TestProgressLevel1 first loop vacuous if nil.
Task 9: dispatched (base 4a95f4a, implementer opus)
Task 9: implementer DONE_WITH_CONCERNS (e783025) — CountActiveSessions counts rows; >72-byte password returns bcrypt error
Task 9: minor (deferred): invite lookup case-sensitive (web layer should upper-case); WithPlayer fn must not call Store write methods (doc); failed ROLLBACK returns conn to pool; plaintext session tokens; DSN concat.
Ruling O: #enligne counter = COUNT(DISTINCT user_id) of active sessions — T11 brief clarification; store may keep row count if T11 adds distinct, decided at T11 dispatch — cost: none.
Task 9: fix round 1/5 (2 addressed; commits e783025..c9ecacc)
Task 9: complete (commits 4a95f4a..c9ecacc, review clean after 1 fix round)
Task 10: dispatched (base c9ecacc, implementer sonnet)
Task 10: implementer DONE (a1ce582) — fidelity: 756 values, 10 guess
Task 10: complete (commits c9ecacc..a1ce582, review clean)
Task 10: minor (deferred, final review should fix pointer): fidelity report is per-entity only — add pointer to data/extract-log.md (field-level guesses, map-vs-wiki island reconciliations, ignored data); EOF string compare; setStr ignores empty string; nondeterministic gather error order; weak tests (vacuous 'guess' contains, partial default comparison).
Task 11: dispatched (base a1ce582, implementer opus)
Controller: added missing Ruffle chunks (core.ruffle.*.js + 2 wasm, 28 MB) to assets/ruffle — ruffle.js loads them relative to publicPath /ruffle/.
Task 11: implementer DONE_WITH_CONCERNS (c2fc533)
Ruling P: accept T11 deviations — registration → accueil?inscrit=1 (no auto-login); logout via GET link like original (CSRF-logout harmless); extra templates OK; inscription email/newsletter dropped. FOLLOW-UP (fidelity, deferred to phase-0/plan 2): original inscription offers a starting-object choice (radios) + '50 sachets de thé' — a game mechanic to restore once captured.
Task 11: complete (commits 215ba46..c2fc533, review clean)
Task 11: minor (deferred): '..' substring check 404s two real wiki-img files (segment check instead); no dotfile filter; checkCSRF accepts query-string token (use PostFormValue); old sessions not revoked at login; TestPathTraversal lacks backslash + legit-'..' cases; flaky bad-token check.
Controller: project moved to C:\Users\kikik\650km\{archive,remake} at user request (3d8e4a0 fixes paths in plan); old paths in this ledger are historical.
Task 12: dispatched (base 3d8e4a0, implementer opus)
Task 12: implementer DONE_WITH_CONCERNS (b9ae2d8)
Ruling Q: GET jouer.html persisting Advance + creating state on first GET is acceptable (Advance idempotent, lazy time model) — cost: none.
Task 12: complete (commits 3d8e4a0..b9ae2d8, review clean)
Task 12: minor (deferred): web tests don't pin eat=-5/overflow/unknown food/dir=zz/unknown action end-to-end; nondeterministic refusal message with several bad fields; oversized body → 403 not 413; /wiki-img/ URLs rely on html/template normaliser (? #); duplicate id=footer, inline menu CSS override, News link; TerrainAt lost doc comment.
Task 13: dispatched (base b9ae2d8, implementer sonnet)
Task 13: implementer DONE_WITH_CONCERNS (b6dbe91) — manual level-2 run not done; jouer() not using new loadState helper
Ruling R: separate POST /jeu/niveau.html for level-up accepted; camp actions via /jeu/action.html (no retour) accepted.
Task 13: minor (deferred): no test equipping an unowned equippable item; craft-negative test checks inventory only; decodeFlash ok unchecked in tests; allocate flash relies on Allocate validating ids.
Task 13: fix round 1/5 (3 addressed; commits b6dbe91..be1d2f6)
Task 13: complete (commits b9ae2d8..be1d2f6, review clean after 1 fix round)
Task 14: dispatched (base be1d2f6, implementer sonnet)
Task 14: implementer DONE (751b8d6)
Task 14: minor (deferred): chrome() IsAdmin query per render with error discarded; requireAdmin ignores ok (safe under requireUser).
Task 14: fix round 1/5 (1 addressed; commits 751b8d6..c88a244). Nit log-injection moot: logins restricted to [A-Za-z0-9_-].
Task 14: complete (commits be1d2f6..c88a244, review clean after 1 fix round)
Task 15: dispatched (base c88a244, implementer sonnet) — forum still downloading → step 4 skipped per Ruling D
Task 15: implementer DONE_WITH_CONCERNS (0f0f1cc) — step 4 forum import skipped (Ruling D, pending)
Controller (user request): README rewritten (55a78b0); private GitHub repo kipavy/650km-remake created, main + plan1 pushed, default branch = plan1-boucle-de-base (until merge).
Task 15: complete (commits c88a244..0f0f1cc, review clean; tzdata concern moot — internal/config embeds time/tzdata)
Task 15: minor (deferred): DEPLOY.md:182 rsync pseudo-command with '...'; unsourced ~200 Mo figure; no startup warning on 'change-me' admin password.
Final review: With fixes — 3 Important + 2 must-fix deferred + player-facing minors; single fix wave dispatched (list: final-fix-list.md, base 55a78b0, implementer opus)
Ruling S: deferred to later plans (not in fix wave): state schema version/position repair, Secure cookie behind TLS proxy, anti-framing headers, State.Log display, plaintext session tokens, ROLLBACK-failure conn discard, remaining test-gap minors — cost: none for a private LAN instance now.
Task 16 (addendum, owner request after playtest): visual recalibration of game page on Screenshot_V2.jpg + mini-map island illustration + big map with discovered cells — brief written, dispatch after final fix wave re-review.
Final fix wave: implementer DONE_WITH_CONCERNS (b949788..7d61f66)
Task 16: dispatched (base 7d61f66, implementer opus) in parallel with read-only final-fix re-review
Final fix wave re-review: 14/14 ADDRESSED, no Critical/Important (55a78b0..7d61f66).
Final: parked — noWriteDeadline unlimited for slow static readers — Ruling: acceptable on private LAN/Tailscale; revisit with 10 min deadline later — cost: a slow client can hold a connection.
Final: parked — Shutdown timeout path closes store without srv.Close; second Ctrl-C not forced — Ruling: rare, transactions keep DB consistent — cost: ugly exit.
Final: parked — no hamac backfill for camps installed before e429df4 — Ruling: no deployed DB exists yet (only throwaway playtest) — cost: none.
Final: minor (deferred): levels.go:98 prerequisite message shows aptitude id not name.
Task 16: implementer DONE_WITH_CONCERNS (202d19e); review Needs fixes — 1 Important (broken fruits_et_legumes image) + archive-fixable fidelity minors folded into round 1 (owner asked for max fidelity). Dark panels = user's Dark Reader extension, not a page defect.
Task 16: fix round 1/5 dispatched result 148cbb7 (9 items)
Task 16: fix round 1/5 (9 addressed; commits 202d19e..148cbb7)
Task 16: complete (commits 7d61f66..148cbb7, review clean after 1 fix round)
