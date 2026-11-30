---
name: add-pursuit
description: Add a new Pursuit (hướng đi, a life path such as monk, spy, healer, trafficker) to C'est la vie — the pursuits.yml entry, its 25–30 path cards in tiers, the lint fixtures that copy pursuits.yml, the balance cohorts and bright/dark pairs, the path-classification probe, Occupations, secondary-Pursuit and interlude cards, milestone choices and scene props. Use whenever the user wants a new way of living, career path, calling or dark path for Lives ("hướng đi mới", "con đường mới", "thêm path"), even if they only describe the kind of life.
---

# Add a Pursuit

A Pursuit is what a Life puts its years into (`content/pursuits.yml`); its cards (`pursuits: [id]`) make the path, the balance gates measure its pacing and Legacy, and dark paths are paired with a bright one. Not to be confused with a Realm Pursuit in the Afterlife (`content/afterlife/*.yml`, unique per Realm, Cosmology stats). Read `docs/game-design.md` (Pursuits, proof paths), a recent path (`content/events/path_healer.yml`, `path_spy.yml`) and `docs/content-plan.md`.

## 1. The entry (`content/pursuits.yml`, required)

`id`, `name`, `group`, `summary`, `matters`, optional `min_age`/`max_age`, `growth.stats` (only health, happiness, relations, knowledge, power, renown, heat, underworld, devotion), `growth.skills` (real Skills), `meets` (addable roles, chance 0–1). A gated Pursuit (`when`) needs a `locked` reason. Exactly one default Pursuit exists (`daily`): do not add another.

Lint fixtures copy the whole file: add the new entry to `tools/contentlint/testdata/no-default-pursuit/pursuits.yml`, `pursuit-bad-skill/pursuits.yml` and `pursuit-bad-when/pursuits.yml`, or the shipped path cards that name the id raise a second error and the fixture test fails ("a bad fixture must produce exactly its own error").

## 2. Path cards (required for play; target 30)

- `content/events/path_<id>.yml`: 25 cards in five tiers `path_<id>_<1..5>_<name>`, five per tier, banded by skill or age, each with `pursuits: [<id>]`, `once: true`, `status: draft`, `scene`, choices whose `odds` read the path's skill (and Temperament where it fits). Up to 30 with wave files (`path_wave2.yml`, `path_wave4_a.yml`, `path_wave4_b.yml`). The year's draw weighs a card of the main Pursuit 1.5× and of the secondary 1.2× (`pursuit_weight` in `content/life.yml`), so a new path moves pacing: check it in step 3.
- The tier-5 cards need an outcome with a positive `power` effect (the ladder test `TestPhase6fPursuitProgression` in `server/balance/pursuits_slow_test.go` plays tiers 1, 3 and 5; add the id and a birth to its list of paths, and a dark path to its `dark :=` check).
- A dark path records `deeds: [fraud]` or `[violence]` and leads arrests into the shared flow with `then: arrest` (`content/events/paths_shared.yml`: arrest → `prison_life`, which confines the Life, ADR 0015); it needs at least three of the arrest continuations (bribe, flee, inform, trial).
- Era probe: text naming modern things (internet, email, điện thoại thông minh, thẻ tín dụng, chứng khoán…) needs a `year >=` guard.

## 3. Balance (required for the gates)

- Cohorts for an era- or Territory-gated Pursuit, or the gates sample births that never take it: `tools/balancesim/main.go` `phase6fCohorts` (id, birth cohort, and `bright:` pair for a dark path; read by `TestPhase6fPursuitBalance` in `tools/balancesim/pursuits_slow_test.go` and by `TestPursuitPacing`), and the `cohorts` map in `TestPhase9PacingGoal` (`tools/balancesim/phase9_pacing_goal_test.go`, which runs every Pursuit).
- Targets the gates assert: one random decision card per 2–3 years, a 70-year Life in 15–22 min at 1×, Lives that take the Pursuit at all; for a dark path, median within ±10% of its bright pair, spread 1.2–2.0×, higher P90, lower worst decile, 30–70% never caught.
- A Pursuit whose Lineage or Historical Mark P90 is zero by design (as monk) needs a paragraph in `docs/game-design.md` naming it (the gate reads the doc) and a case in the special-case `switch` of `TestPursuitPacing` in `tools/balancesim/balance_slow_test.go`.

## 4. The path-classification probe (`tools/pathsprobe`)

It classifies Pursuits by a regex over id and name (corrupt official, con artist, organized crime, military, civil service, trade: words such as study, trade, official, gang, buôn, lừa, đèn sách). A Pursuit that matches is held to that proof path's rules: its cards must fire for adults in every Territory across the eras, its card sets must differ between 1850 and 2050, and no Go code under `server/` may name its id in quotes. Choose the id and name knowingly.

## 5. Linked content (recommended)

- Occupations with `pursuit: <id>` (`add-occupation`); `proof_path: true` only for the six proof paths.
- `content/events/secondary_pursuit.yml`: a `secondary_<id>` card reading `secondary == "<id>"`.
- `content/events/pursuit_interludes.yml`: add the id to the fitting `pursuit in [..]` lists.
- `content/events/milestones.yml`: a choice that offers the Pursuit (`pursuit: { main: <id> }`) at the ages it fits.
- `content/scene_vocab.yml` `pursuit_props`: its prop (a new prop tag also needs `tags.prop`, a sprite in `web/src/scene/atlas/things.ts` (its prop table) and the list in `web/src/scene/composeScene.test.ts`).
- Wording guards (`tools/contentlint/wording.yml`) on lines that presume a spouse, a parent or school.
- Offices (ADR 0017): a political Pursuit (a movement, a party, a cause) reaches state power through an Occupation gate in `content/offices.yml` `gates:` or through cards with the outcome hook `office: {do: enter, track: politics|army, rank: N}`, as the revolutionary path does in `content/events/office_revolution.yml` (a defining card in the first years of the Polity its movement founds). Cards about holding an Office read `office.rank >= 1` and may write `{office}` for its title.

## 6. Check and hand over

1. `cd tools && go run ./contentlint ../content`; the probe `go test ./pathsprobe` (`TestSixPathsProbe`); proofread every Vietnamese line; `make golden` (read the diff); `make check`.
2. `make check-slow` runs the ladder test (`slow` tag); `make balance-gates` after the wave (pacing, Legacy, dark vs bright). A red gate means retune content.
3. `make content-coverage`: the Pursuit row should reach 30.
4. Docs: the path count in `docs/game-design.md`, unit status in `docs/content-plan.md`, `docs/roadmap.md`. One commit per unit, English, "Tests: +N / −M", "Vietnamese text proofread".
