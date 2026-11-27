# SDD ledger — plan: C:\Users\kikik\650km\remake\docs\superpowers\plans\2026-11-27-plan2-survie-chasse-maladies.md
Spec: docs/superpowers/specs/2026-11-21-650km-remake-design.md ; research: docs/research/2026-11-27-mecaniques.md
Branch: plan2-survie (from main e165dac)

## Pre-flight
T1 produces content types used by T2-T10 (Animal, Disease, Item stats/Use, Aptitude.Requires, Action.Disease/OncePerDay/GainPerLevel, Quantity small). T3 Use used by T5 (cures) and T6 (pet de lapin coma). T5 disease risk hooks into T2 actions. T6 Kills used by T8 objectives. T7 replaces T7-plan1 book find. Sequential execution.
Ruling P2-A: web RNG must be injectable for e2e tests — T6/T10 may add an option to web.New (e.g. functional option WithRNG) without breaking existing callers — cost: none.
Ruling P2-B: values contested between V2 and rétro (energy regen, decay) stay untouched until the 2026-11-28 capture — cost: none.

## Progress
Task 1: dispatched (base e165dac, implementer opus)
Task 1: implementer DONE_WITH_CONCERNS (0664867) — 47 animals, 12 diseases, 132 items with stats, 60 usable
Ruling P2-C: cures with reduce_disease_hours 0 = full cure (T3/T5 follow); fronde ammo silex per wiki (forum says pierres, noted); extra parsed scope accepted.
Task 1: review Approved with 1 Important (plan-mandated Ammo string loses alternatives).
Ruling P2-D: switch Item.Ammo to []string (preference order) + add WeaponType (hast/distance/corps-a-corps) now, load-bearing for T6; also nil empty Use, log bait/hunt-location fields — fix round 1.
Task 1: minor (deferred): remedy↔cures consistency not validated; drop path untested synthetic; Allocate multi-prereq test lacks DeepEqual; vague 'negative duration' message.
Task 1: fix round 1/5 (4 addressed; 0664867..d5ea4bf)
Task 1: minor (deferred): glaive_de_legionnaire (duplicate glaive item) lacks weapon_type — melee, no impact on T6 marine rule; no test asserting empty weapon_type for non-weapons; unmapped Type values silent; animalPlaces untested/contiguous numbering.
Task 1: complete (main..d5ea4bf, review clean after 1 fix round)
Task 2: dispatched (base d5ea4bf, implementer opus)
Task 2: implementer DONE_WITH_CONCERNS (0a7421d)
Ruling P2-E: accept champ ×garden level; other-island coma → crique handled in T7 (travel) — T7 brief carries it; high-skill by action-id prefix ok.
Task 2: complete (d5ea4bf..0a7421d, review clean)
Task 2: minor (deferred): legacy wake_health now sets 4 vitals (document); shower test lacks UTC≠Paris date + DST case; map-iterated high prefixes; no coma-refusal test for 0-energy camp action.
Task 3: dispatched (base 0a7421d, implementer sonnet)
Task 3: implementer DONE_WITH_CONCERNS (132cf20) — no RED recorded
Task 3: complete (0a7421d..132cf20, review clean)
Ruling P2-F: buff durations scale with TimeMultiplier (like coma: game-time durations) — multiplier is test/admin only — cost: none in prod (multiplier 1).
Task 3: minor (deferred): weak unchanged-state assertion in use_test; misnamed 'two buffs' case; Gather-without-duration silently consumed; applyCure stub TODO; equipPost name.
Task 4: dispatched (base 132cf20, implementer sonnet)
Task 4: implementer DONE (a9e3a00)
Follow-up (capture 11-28): afficheInscription JS + objets/13/29151528.gif tooltip image not archived — fetch during capture.
Task 4: fix round 1/5 (fidelity addressed; a9e3a00..925779b)
Task 4: complete (132cf20..925779b, review clean after 1 fix round)
Task 5: dispatched (base 925779b, implementer opus)
Task 5: implementer DONE_WITH_CONCERNS (ea52352)
Ruling P2-G: stacking = kept disease (higher severity, or current if equal/lower) lasts its remaining time + half the other's time (new: full duration; current: remaining) — matches both wiki examples (same-level 20/2+5=15; higher 48+12/2=54) — cost: none.
Ruling P2-H: disease shown in #resultat #maladie block (no archived original markup); consumed remedy even if not matching — recalibrate after capture.
Task 5: complete (925779b..ea52352, review clean)
Task 5: minor (deferred): multiplier≠1 changes total disease effect (comment wrong); mini ramasser_des_feuilles disease 0.05 adds silent side effects to mini tests; CatchDisease empty msg on unknown id; redundant <br/>; disease.* action ids not checked against content.
Task 6: dispatched (base ea52352, implementer opus)
Task 6: implementer DONE_WITH_CONCERNS (82cf43c)
Task 6: review Needs fixes — Important: slot-keyed wear reset on swap = free repair (plan/controller-mandated).
Ruling P2-I (supersedes slot keying): State.Wear keyed by item id = remaining durability of the one worn exemplar of that id (other units of the same id are fresh); kept across unequip/re-equip; deleted when the exemplar is destroyed or when the inventory count of that id drops to 0 — cost: a player with 2 units can't choose which is worn (always the worn one first).
Task 6: minor folded in fix round: enterComa shared with Advance; comaLog reuse; guard ammo/wear after destruction; DeepEqual in no-energy test.
Task 6: minor (deferred): cosmetic 0-point attack line; no screenshot of sheet in #resultat.
Flaky: internal/web TestActionGather expects ≥2 feuilles with real RNG (gather now 1-10 since T2) → fix by WithRNG in T7 dispatch.
Task 6: fix round 1/5 (4 addressed; 82cf43c..20be65b)
Task 6: complete (ea52352..20be65b, review clean after 1 fix round)
Task 7: dispatched (base 20be65b, implementer opus) + flaky TestActionGather fix
Task 7: implementer DONE_WITH_CONCERNS (57d4a28 flaky fix, 5bbb9e3)
Task 7: complete (20be65b..5bbb9e3, review clean)
Task 7: minor (deferred): book on start/crique/wake cell needs leave-and-return (no find on arrival); round-robin when books > cells; old-save seed collisions negligible.
Task 8: dispatched (base 5bbb9e3, implementer opus)
Task 8: implementer DONE_WITH_CONCERNS (0260b93)
Task 8: complete (5bbb9e3..0260b93, review clean)
Task 8: minor → folded into T9 dispatch: POST path should Repair in the mutation closure (pages.go:128) so Progress writes persist consistently; findBookOnCell needless generation.
Task 8: minor (deferred): hard-coded 9x9 loops; trim drops random objectives; vital often already met.
Task 9: dispatched (base 0260b93, implementer opus)
Task 9: implementer DONE_WITH_CONCERNS (363b7bb repair-on-POST, 5e2395e traps)
Ruling P2-J: per-family trap actions from terrain data accepted; allowed cells = Terrains.wiki per-terrain lists (more specific than Pièges.wiki general rule) — recalibrate after capture.
Task 9: complete (0260b93..5e2395e, review clean)
Task 9: minor (deferred): trap resource without aptitude mapping silently 0 bonus; parseInput accepts objet with unrelated actions (ignored); one_hour/next_hour modes in one function.
Task 10: dispatched (base 5e2395e, implementer opus)
Task 10: implementer DONE_WITH_CONCERNS (8d64fd5)
Task 10: review Needs fixes — (a)(b) flash 700px in #resultat hides/overflows, (c) many item images point to unarchived hash names while Name.gif exists, (d) Équiper on equipped items, (e) inventory not on original classes (fragment in forum topic 22157) — all folded into fix round 1 (owner wants fidelity).
Task 10: fix round 1/5 (5 addressed; 8d64fd5..83e38b8)
Task 10: complete (5e2395e..83e38b8, review clean after 1 fix round)
Final review dispatched (main..83e38b8, opus)
Final review: With fixes — 2 Important (unhuntable kill objectives stored permanently; stale Equipped after non-combat break/consume) + 4 player-visible minors → single fix wave.
Deploy note: diff production config.yaml vs config.example.yaml (legacy wake_health/gather.normal/craft_energy override sourced defaults).
Capture checklist additions: wake location when camp on another island; spare re-equip after break; level 9/10 objectives.
Final fix wave: DONE_WITH_CONCERNS (132b694, bc08aed, ac21ff8)
Final fix wave re-review: 6/6 ADDRESSED, no blocking breakage; gofmt applied by controller.
Final: parked — full-cure n=1 also scales Vital effects / consumes when not sick — Ruling: no full-cure item has Vital effects in data — cost: none now.
Final: minor (deferred): TestNoAPObjectiveWithoutAPAnimals assumes start island Shaolan.
