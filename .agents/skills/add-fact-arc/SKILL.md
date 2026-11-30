---
name: add-fact-arc
description: Add a new life arc built on Life facts (ADR 0012) to C'est la vie — declaring the facts in facts.yml, setting and reading them from cards and Moments, planned follow-ups and their exits, wording guards, the coverage arc plumbing and the test sandboxes. Use whenever the user wants a new storyline that spans years of a Life (an addiction, a lawsuit, a long illness, a feud, prison, a career break, "mạch đời", "chuỗi sự kiện", "arc"), or a new fact that cards should remember, even if they only describe the story.
---

# Add a Life-fact arc

A Life fact is a named truth the Life keeps (`content/facts.yml`); cards set and clear it and any `when` reads it. Arcs are made of a few such facts plus cards that set them, planned cards that follow, and cards and Moments that read them. Read ADR 0012 and 0013, the facts block of a recent arc in `content/facts.yml` (courts and trials, women's lives at the end: every state has its exit card), its cards (`content/events/courts_trials.yml`, `women_arc.yml`, `prison.yml`) and `docs/content-plan.md` (is it planned, which gate?).

If the arc needs the engine to behave differently (draw only some cards, close the job board, a new condition), it is an engine feature first: follow `add-engine-feature`, then come back here for the content.

## 1. Declare the facts (`content/facts.yml`)

- A comment block above them: which arc, which files set and read them.
- Flag: `{ id, label }`. Value fact: `{ id, values: [{ id, label }, …] }` (no `label` or `apart_from` of its own). Ids lower snake case, unique; labels Vietnamese (what the player reads in the facts list), modern tone marks.
- `apart_from: [roles]` when the fact moves Figures out of the home (the household caption, scene and attachment fade follow). `upkeep` (years of median income a year) and `upkeep_while: [roles]` for a yearly cost.
- Never rename or delete a fact the engine reads by name: `in_prison`, `in_service`, `cohabiting`, `illness`, `illness_stage`, `illness_care`, `illness_early`, `survivor`, `will`, `bankrupt`, `in_care` (Go constants in `server/content/`, declared-or-error in `checkLateLife`/`checkIllness`), `enrolled`, `dropped_out`, `edu`, `family_trade` (named in `engine/home.go`, `scene.go`, not checked), the `abroad_route` values (one per route in `content/routes.yml`), the partner and `childfree` settings (`life.yml` figures), and the facts content files outside cards read: `neglects_rites` (`content/rites.yml`, ADR 0029) and `wrongly_convicted` (`content/afterlife/judgment.yml`, `facts.<id>` in Judgment conditions). Those last two are not run through `checkFactRefs`: keep them and say in the comment block who reads them.

## 2. Set, follow, read, exit

- Set on an outcome (or a Moment): `facts: { set: [flag], set_values: { fact: value }, clear: [fact] }`.
- Follow-ups: `plan: { event: <id>, in_years: N }` (also on spend rows) schedules a card; `life.yml` `figures.kin.death_cards: {role: <card id>}` plans a card for the year after a Figure of that role dies (widowhood), and the loader needs it to be a Life card; the target is a Life card with `planned: true` (never drawn at random) whose `when` must hold when it comes due. `still:` drops a queued or planned card whose premise went away. `then:` is next year's follow-up.
- Read: `facts.<flag>` and `facts.<fact> == "<value>"` (an unknown fact or value fails the loader). Reads work in card and choice `when`, `still`, Moment `when`, outcome `odds`, and `recognised_when`.
- **Every state needs an exit.** A card that sets an active state must lead, through a plan, to the card that clears it (release, recovery, end of the contract), or the Life stays stuck. Set an "aftermath" fact on exit (`served_time` style) so later cards can remember it.
- Coverage rule: each fact set by at least one card and read by two or three (the report flags `set_only`, `read_only`, `unused`).
- A defining (major) card reaches every Life, confined or not; guard it with the arc's condition when it cannot happen inside the arc.

## 3. Cards and Moments

- Every card `status: draft`, `scene: [..]` from `content/scene_vocab.yml`, weights > 0, at least one choice without `when`, ids without `:`. Moments need `ages: [min, max]`; `once: false` needs a `cooldown`.
- An arc that holds the Life for years (an illness, a sentence) needs repeatable cards and Moments (`once: false` with a cooldown) so those years are not empty.
- `heavy:` and `sensitive: true` per `content/safety.yml`; suicide and sexual violence are never a choice; never invent a help-line number.
- Proofread every Vietnamese line (AGENTS.md: modern tone marks, `bạn` with no implied gender, no English or system names, display names from `web/src/i18n.ts`, proper names capitalised; add new proper names to `tools/polishcheck/main.go` `properNames`).

## 4. Wording guards (`tools/contentlint/wording.yml`)

Phrases that presume a situation (a spouse, a parent alive, school, being away from home) need a matching guard in the card's or choice's `when` (rules `spouse_wording`, `parent_alive`, `school_wording`, `remote_call`…). A mismatch is an error: add the guard, or reword. A new arc whose words presume its own state ("trong tù", "ở doanh trại") may deserve its own rule (phrases, guards, allow, enforce). List them with `cd tools && go run ./contentlint -wording ../content`.

## 5. Coverage and sandboxes

- The coverage arc comes from the **file name**: put the arc's events and Moments in files whose base name matches a glob of `arcs` in `tools/contentcoverage/collect.go` (current rows include `hard_years`, `karma`, `kin_duties`, `courts`, `women`; for a new arc add the row, its labels in both languages in `labels.go`, and a target in `.agents/skills/content-coverage/assets/targets.yml`).
- Test sandboxes keep only some files: `server/internal/engine/kalpa_test.go` `futureSandbox` (a keep-list: a card planned from a shipped spend row must live in a kept file) and `engine_test.go` `sandboxFiles` (and the `milestoneFiles` map, `engine_test.go`). Fixture trees for tests are `server/internal/engine/testdata/fixture*`. When a new file breaks them with "broken reference", put the planned cards into a file they keep (as the India and Vietnam first-year cards went into `emigration_life.yml`), or extend the list.
- No per-card tests (ADR 0004). Behaviour that needs proof gets one seam test on a fixture (`add-engine-feature` step 5).

## 6. Check and hand over

1. `cd tools && go run ./contentlint ../content` — OK.
2. `make golden` (a facts.yml edit alone moves the content version; re-pins `golden.json` and `golden.sha256`; the golden replay can need new seeds after a card wave), then `make check`.
3. `make content-coverage`: the arc row, and the `fact` dimension shows no `set_only`/`read_only` for your facts.
4. A new `when` guard the report should count (a flag such as `disaster`) goes into `envFlags` in `tools/contentcoverage/when.go` with labels (see `add-engine-feature` step 4). Mark the unit in `docs/content-plan.md`, remove a fixed Known limit in `docs/roadmap.md`; one commit per unit, English, "Tests: +N / −M" and "Vietnamese text proofread".
5. `make balance-gates` after the wave (an arc that takes years from a Life moves pacing and Legacy).
