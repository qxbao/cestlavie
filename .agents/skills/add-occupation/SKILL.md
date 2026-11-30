---
name: add-occupation
description: Add a new Occupation (nghề nghiệp) to C'est la vie end to end — the occupations.yml entry with its rank ladder, the 8 rank cards it needs, credentials, outfit, dark/grey mix, Business experience links, docs and the checks. Use whenever the user wants a new job, trade, profession, career or dark occupation in the game ("thêm nghề", "nghề mới", "add a job"), even if they only name the job.
---

# Add an Occupation

An Occupation is a job with a rank ladder that the job board offers by sector share (ADR 0005/0006, `docs/game-design.md` Money, Occupations and spending). Adding one touches more than `occupations.yml`: its rank cards gate themselves to that job, the catalogue has count and mix limits, and the portrait needs an outfit. Work through the steps in order; each says whether a load, lint or test fails without it (**required**) or the game is just poorer (**recommended**).

Before writing, read `docs/content-plan.md` (is this Occupation planned, blocked by a gate?), the Occupation paragraph of `docs/game-design.md`, and two existing entries of the same sector in `content/occupations.yml`.

## 1. The entry in `content/occupations.yml` (required)

Loader: `server/content/occupation.go` `loadOccupations`.

- `id` unique, no `:`; `name` in Vietnamese (proofread, modern tone marks).
- `outfit`: one of the outfits in `content/scene_vocab.yml` `outfits:` (farmer, worker, office, trader, soldier, clergy, healer, student, underworld, artist). Prefer an existing one; a new outfit is step 5.
- `pursuit`: an id of `content/pursuits.yml`. `sector`: agriculture | industry | services. `kind`: bright | grey | dark. `skill`: a Skill id.
- `ranks`: 3 to 6, each with a unique `id`, a `name`, `income` > 0 (a multiple of the Territory–year median), `min_years` ≥ 0 (2 for the second rank and 3–4 for the top, as the existing ladders do), `growth` stats/skills, and a non-empty `cards` list (step 2).
- Optional gating: `when` / `offer_when` (expr over the `when` env, e.g. `territory startsWith "vietnam"`, `year >= 1990`, `sex == "male" || year >= 1940`), `credentials: [ids]` on the Occupation or a rank, a rank-level `when`. Keep a job to the places and years it existed with `when` (see the file head of `content/occupations.yml`: no dairy farms in 1965 Hanoi, no call centres before 2000); the job board and the Figures around a Life read it.
- Never set `proof_path: true`: one per Pursuit, reserved for the six proof paths.
- Offices (ADR 0017): the top rank of a state job can open the Office ladder above it. If the new Occupation should (a civil service, a party, a judiciary or an officer job), add its id to a `gates:` entry of `content/offices.yml` (`track: politics` or `army`; `ways: [election]` for a job that only leads to elected office, such as law or journalism; `dark: true` for a corrupt one, whose bids cost Heat and a Deed; `gang_network` is such a gate, and `business: true` opens it to a Business owner). Most Occupations open nothing. The ladders themselves (rungs per Polity, Politburo, Coups) are `content/offices.yml`, not part of an Occupation.
- Retirement follows the `retirement:` rules of `content/occupations.yml` (per Polity and year, `pension`, `age`, `female_age`). A state post (soldier, NCO 55, officer 60, civil servant 65) ends by age through the passage cards `retire_army_age` and `retire_civil_age`, only where no `pension` rule applies, and that also ends its Office bids; a new state Occupation needs no card of its own but check that it is covered. Pensions and `job_search` are global; add the Credential name to `job_search.credential_names` only for a new Credential (step 3). Do not edit the `job_search` block for anything else without checking `docs/roadmap.md` Current work (another task may own it).

Catalogue limits (checked by `server/internal/engine/occupation_catalogue_probe_test.go` and the loader): 60–95 Occupations in all, and dark + grey between 25% and 50% of the total (Occupations of the gang, corrupt and con Pursuits count as dark). Count before adding a batch of bright jobs (82 now). `content/schema/occupations.schema.json` has an editor-only `maxItems` (95); raise it if it is below the real count.

## 2. Rank cards (required: at least one per rank; target 8 per Occupation)

`linkRankCards` (`server/content/occupation.go`) rejects an unknown id, a duplicate, an Afterlife card, a debt card or `job_offer`.

Trap: listing a card in a rank's `cards` makes it drawable **only** by Lives holding that Occupation at that rank or above (`Event.InOccupation`). Never list a general card there; rank cards need no `when: occupation == ...`.

The pattern the 82 existing ladders use, about 8 cards each:
- rank 1: a shared family card + 1 own card; rank 2: a shared card + 1 own; top rank: a shared card + 3 own.
- Shared families by sector: land (`work_land_first_shift`, `work_land_read_the_weather`, `work_land_new_hands`), services (`work_service_first_day`, `work_service_taking_over`, `work_service_handover`), shop/industry (`work_shop_first_task`, `work_shop_flawed_batch`, `work_shop_late_delivery`), discreet/dark (`work_discreet_*`).
- A ladder may run to 6 ranks where the top is a career in itself: `gang_network` has `boss` and `kingpin` (cards in `content/events/gang_kingpin.yml`, ids `work_gang_boss_*`, `work_gang_kingpin_*`). Officer routes into `military_officer` are in `career_officer_route.yml`.
- Files: trades in `content/events/career_trades.yml` (+ `career_trades_w4.yml` for the top rank), services in `career_services.yml` (+ `_w4`), dark ladders in `career_ranks.yml`, offers and exams in `work_arc_b.yml`. These count for the `work` arc of the coverage report.

Each new card: id `work_<occupation>_...`, `status: draft`, a `scene: [..]` from `content/scene_vocab.yml` (probes reject a new card without one), choices with small effects. Useful hooks: `employment: demote | dismiss | search`, `odds` on `recession`, `state_jobs`, `work_years`, `gini`, `temperament`. Dark ladders carry their Heat in the cards (`effects: { heat: N }`), `sensitive: true` and `heavy:` per `content/safety.yml` where the text needs it.

Recommended: a Moment in `content/moments/career_everyday.yml` that names the new id in its `occupation in [...]`, and the id in the hard-coded lists of `content/events/career_moves.yml` when the career move fits.

## 3. Credentials (only for a job that needs a diploma)

`content/credentials.yml` entries need `id`, `name`, `recognised_when`, `study_when`, `tuition` (optional `level`, `academic: true`). Degree professions reuse the existing `bachelor_*` / `master_degree` Credentials. An unknown Credential reference fails the loader. Add a new Credential to `job_search.credential_names`.

## 4. Dark jobs, death and Businesses (recommended)

- `kind: dark` lowers promotion odds by Heat and steers the balance run's dark spends; keep the bright/dark balance in mind (step 7).
- A hazardous job: add a `case` to the `switch job.ID` in `server/internal/engine/death.go` (e.g. `boost("other_accident", 3)`), the only place a death-cause shift by Occupation lives.
- If a Business in `content/investment.yml` is the same trade, add the id to its `trade:` list so years in the job count as experience.

## 5. A new outfit (avoid unless no outfit fits)

All five places, or lint and tests fail: `content/scene_vocab.yml` `outfits:` (7–13 names, the `OutfitCatalogue` probe), the outfit enum in `content/schema/scene_vocab.schema.json` (both places), the `switch` in `server/content/scene.go`, `web/src/scene/atlas/people.ts` `workPatterns` (an `old` and a `modern` pattern), and the outfit probes `server/internal/rpc/work_outfit_contract_probe_test.go`, `web/src/workOutfitPortrait.probe.test.tsx` if they list outfits. Browser-check the portrait at desktop and 375 px.

## 6. Docs (recommended)

The Occupation count appears in `docs/game-design.md` (Occupations paragraph), `docs/roadmap.md` and a comment in `tools/contentcoverage/report.go`; update them when the total changes. Mark the unit in `docs/content-plan.md` if it is planned there.

## 7. Check and hand over

1. `cd tools && go run ./contentlint ../content` — OK.
2. Proofread every Vietnamese line you wrote (AGENTS.md "Player-facing Vietnamese text"); `make polish-check` only for rewording.
3. `make golden` (the content version changes; the offer boards and so the golden Life may change — read the diff), then `make check` (≤ 60 s).
4. `make content-coverage`: the Occupation's row should reach 8 cards.
5. After the wave: `make balance-gates` (`tools/balancesim/occupation_slow_test.go` checks the offer mix by sector and era; dark vs bright medians). A red gate means retune content, not the gate.
6. One commit per unit, English message, the test count ("+0 / −0") and "Vietnamese text proofread" in it; update `docs/roadmap.md` Current work if the unit is part of a phase.
