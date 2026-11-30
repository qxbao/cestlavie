---
name: add-engine-feature
description: Add a new engine feature or game system to C'est la vie end to end — ADR, glossary and design docs, the content model and loader, the `when` environment, the deterministic engine change, contentlint and coverage plumbing, fixture tests, golden replay, proto/RPC/web when the player sees it, and the gates. Use whenever the user wants a new mechanic, system, rule, engine hook or a change to how Lives or Souls play ("thêm tính năng", "cơ chế mới", "hệ thống mới", "sửa engine"), even for something that looks small.
---

# Add an engine feature

Recent examples to read before starting, because they show the whole shape (`git show --stat <commit>`): ADR 0027 hard years, a content file plus a yearly engine step (`5948bc22`); ADR 0028 Karma Ledger, Soul state carried across Lives plus RPC, store and web (`bc2241b6`); ADR 0029 rites, a content file, a Judgment env change, a migration and an RPC (`d5e854cf`); older: ADR 0015 confinement, ADR 0016 route table, ADR 0012 Life facts. Read `docs/content-plan.md` (is the unit planned, which gate blocks it?) and `docs/workflow.md` (Bint tickets, the checks before a commit, commands only the user may run).

First ask whether a Life fact (ADR 0012) and content already do it: a fact is saved and replayed with the Life for free, so prefer content plus a fact over new engine state. Then work through the steps below; skip a section only when it truly does not apply (and say so in the evidence).

## 1. Decide and record

- **ADR** `docs/adr/00NN-slug.md` when the decision is hard to reverse, surprising without context, or a real trade-off. Next number: one above the highest in `docs/adr/`. Shape: `# ADR 00NN — Title`, `## Context`, `## Decision`, `## Consequences` (with known limits), `## Considered options`. State the user's decisions with their date and name the content-plan unit. Format help: `.agents/skills/domain-modeling/ADR-FORMAT.md`.
- **Ask the user** before writing the ADR when a choice is theirs (scope, what the player sees, what is left out); offer a recommended option.
- **GLOSSARY.md** for every new term (`**Term** (Vietnamese):` definition, `_Avoid_:` words; `.agents/skills/domain-modeling/GLOSSARY-FORMAT.md`). Use the exact terms everywhere after.
- **docs/game-design.md** for the settled mechanic; **AGENTS.md** Layout: one terse line pointing at the new file or rule (`.agents/skills/writing-for-agents`); **docs/data-sources.md** if the feature carries sourced numbers; **docs/roadmap.md** (step 8).
- **UI**: a pattern that differs from 1in8b goes into `docs/reference/1in8b-deviations.md` (next numbered row: improvement?, why, keep?) per ADR 0010 and `docs/ui-design.md`.

## 2. Content model and loader (`server/content/`)

- A `server/content/<feature>.go` with structs (`yaml:` tags), `load…` and `check…`; report every problem through the `add(file, err)` / `bad` callbacks so errors are joined, never panic.
- Hold the result on `Bundle` (`content.go`, as `Disasters`, `Karma`, `Rites`) and wire its `load…` into `Load` in `content.go` in the right order (`loadRoutes`, `loadDisasters`, `loadKarma`, `loadWorldBirths`, `loadRites` follow `loadFacts`): anything that reads facts after `loadFacts`, anything that reads events after the event decode (and before the `checkEvent` loop if it adds choices, as `attachRoutes` does).
- A new content file: its `content/schema/<x>.schema.json` (editor-only, hand-written; Go enforces keys through `KnownFields`, so keep both in sync) and the `# yaml-language-server: $schema=` first line.
- Facts the engine reads by name: a constant (`FactInPrison` style) and the id in the "facts.yml must declare the fact" list (`checkLateLife` or the feature's own check), so a content edit cannot delete it silently. A fact only a content file reads (`neglects_rites` in `rites.yml`, `facts.wrongly_convicted` in `afterlife/judgment.yml`) gets no `checkFactRefs`: say so in its `facts.yml` comment.
- A new `when` variable: a field with an `expr:"…"` tag and a comment on the `Env` struct in `content.go`, filled in the engine's **shared** env builder `envAt` (through `setHomeEnv` / `setLateEnv` / `setContextEnv`), plus the Afterlife env if Afterlife cards read it. Never fill it only in one special env (the stat adaptation, the job search): a variable that compiles but is empty in card conditions makes every card odds line on it silently dead — that happened to `temperament`, `fact_age`, `recession`, `state_jobs` and `work_years` until they moved to `setContextEnv`. Prove it with a fixture card gated on the variable (`TestCardConditionsReadTemperamentAndFactAge` is the pattern).
- `when` already reads `office.id|track|rank|top|way|years|coup` (ADR 0017, `content/offices.go`, filled in `setOfficeEnv` from `setContextEnv`); outcomes have the hook `office: {do: enter|promote|demote|lose|seize}`, and texts may write `{office}` (filled with the other placeholders in `fillFamilyNames`, `facts.go`). A feature that changes a Life's state power goes through these, not a new stat. Likewise `disaster`, `disaster_event`, `disaster_hit` (`setDisasterEnv`, ADR 0027) and `karma.<kind>` (`env.Karma`, ADR 0028) are filled in `setContextEnv`; outcome hooks `residence: urban|rural` and `karma: {add|settle}` (`hookKarma`, Life cards only).
- A new outcome or card key: the field on `Outcome`/`Choice`/`Event` (or `Moment` in `moment.go`) and its validation; refuse it on Afterlife cards when it only makes sense in a Life.
- Data derived from a card's `when` (like confinement): compute once at load, not per draw.

## 3. Engine (`server/internal/engine/`)

- Pure and deterministic: no `time.Now`, no global `math/rand`, no I/O; state is a function of (seed, birth, content version, choice log) and `Replay`/`ReplaySoul` must rebuild it.
- Randomness: its own stream (`l.workRand(year, <featureStream>)` with a new 64-bit constant; `mix(seed, n, salt)` on the Soul side), a fixed number of draws per call, never the Life's main `l.rng` for new draws (ADR 0014: a new card must not shift unrelated draws). Iterate slices in declared order, never a map, when order touches the RNG.
- What a decision shows and what `Choose` accepts must be the same set (ADR 0016 needed a follow-up for that: the shown set is remembered on the Life).
- Hooks into the year: `pickEvent`, `drawable`, `pickMajor`, `duePlan`, `drawMoments`, `WorkOptions`, `jobOfferCard`, `decisionOf`, `Choose`; a yearly step that writes its own lines sits beside them in the year (`disasterEntry` before the draw, `keepRites` after the budget, `engine.go`). The Afterlife has its own `pickEvent`/`decisionOf`/`drawMoments` on `*Afterlife`. Defining (major) events reach every Life they touch (ADR 0013 decision 12); do not filter them away.
- Go code never names a Pursuit id in quotes: `tools/pathsprobe` fails ("paths must be content only"). Pursuits stay content.
- Inputs that are not derivable from the log go into the action log (as the gentle setting does); a value that must not enter replay is a store column (step 6).
- State a Soul carries between Lives (the Karma Ledger: `Mods.Karma`, `carriedKarma` in `soul.go`) is rebuilt by replay, so give it a lapse rule and test it across a rebirth.
- Saved Souls: an answer is logged as `<choice>@<card>` (ADR 0024) and a Soul on older content replays through `internal/rpc/migrate.go` (ADR 0018), cut at the first changed card: a change to existing cards or ids moves them, so say so. A new request type that plays a Soul must say whether it ends at its log before it goes back in `soulcache.go` (ADR 0025); the slow RPC tests run with `CLV_SOULCACHE_VERIFY=1`.

## 4. Linter, coverage, probes (`tools/`)

- `contentlint` runs the loader; add a wording rule to `tools/contentlint/wording.yml` if the new state makes a class of Vietnamese phrases wrong (phrases, guards, allow, enforce).
- `tools/contentcoverage`: a new arc → `arcs` in `collect.go` (by card file base name) + labels in both languages in `labels.go` + a target in `.agents/skills/content-coverage/assets/targets.yml`; a new boolean condition → `envFlags` in `when.go` + labels; a new `<family>.<key>` map (`karma`) → `envFamilies` + labels. Update `.agents/skills/content-coverage/SKILL.md` (and say there what the tool does not count, for a table-driven system).
- Probes that read committed content or Go files (`tools/*probe`) run in `make check`; fix their expectations only for an intended change.

## 5. Tests (ADR 0004, ADR 0014)

- Test only at seams (`Start`/`StartSoul`/`Advance`/`Choose`/`Replay`/`ReplaySoul`/`Judge`, the RPC flow, the linter, one UI smoke test). Usually one engine test is enough.
- Run it on fixture content: a card file in `server/internal/engine/testdata/fixture/events/fx_<x>.yml`, or its own tree (`testdata/fixture-<feature>/` loaded with `fixtureBundle`; existing: `fixture-confinement`, `fixture-context` — the home of the disaster, karma, rites cards —, `fixture-kin`, `fixture-office`) when its cards would crowd out other fixture tests. If it must use shipped content, search seeds with `seedsearch.First`, never pin one.
- Prove the test bites: break the feature temporarily, see the test fail, restore it; say so in the evidence.
- Sandboxes that keep only some files: `server/internal/engine/kalpa_test.go` `futureSandbox` (keep-list) and `engine_test.go` `sandboxFiles` and the `milestoneFiles` map; a planned card in a file they drop gives "broken reference".
- `make golden` re-pins the golden replay and `golden.sha256` (a new content file moves the content version at least); read the diff and say why it moved. A new engine test that searches shipped content must use `seedsearch.First` (the investments case needed seeds up to 6000 after a card wave).

## 6. Proto, RPC, web, store (only if the player sees it or it is stored)

- `proto/cestlavie/v1/*.proto` new field numbers (never renumber) → `make gen` (needs `pnpm --dir web install`) → commit `server/gen` and `web/src/gen`; never hand-edit generated code.
- `server/internal/rpc/service.go` maps engine views to protobuf; a new RPC gets its own file beside it (`lot.go`, `cohort.go`, `turning.go`), a line in `perMinute` of `ratelimit.go` when public or costly, and a slow test in `rpc_slow_test.go` or its own `*_slow_test.go`.
- `web/src/i18n.ts` display names are fixed and must match `docs/game-design.md`; UI per `docs/ui-design.md`; browser-check at desktop and 375 px.
- Store: a new goose file in `server/internal/store/schema/` (next after `00013_cohort_private.sql`; never edit an old one), `queries.sql`, `make gen`, `make check-slow`.
- Player-facing strings in `web/src/i18n.ts`; a component test or probe that lists labels may need the new name (`d5e854cf` touched two probes).

## 7. Safety and the Afterlife

- `heavy:` tags per `content/safety.yml`; never invent a help-line number (`content/helplines.yml`, `verified: false`); suicide and sexual violence are never a choice.
- Afterlife cards cannot use Life-only hooks; touch `afterlife.go`/`soul.go` only when the feature crosses Lives.

## 8. Gates and hand-over

1. `make check` (budget 60 s, fails above 120 s; cut tests rather than raise it).
2. `make check-slow` when storage or RPC changed (Docker).
3. `make balance-gates` after a content wave (tens of minutes); a red gate means retune content, not the gate.
4. Update `docs/roadmap.md` Current work (and remove a Known limit you fixed) and `docs/content-plan.md` in the same commit; one commit per unit, English, with "Tests: +N / −M", the `make check` time and "Vietnamese text proofread" when text changed.
5. Only the user may run `bint task approve`, `bint run resume --accept | --fix-round | --drop-goal | --slice`, `bint knowledge approve`; ask them to.
