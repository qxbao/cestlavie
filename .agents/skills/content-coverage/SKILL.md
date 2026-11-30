---
name: content-coverage
description: Measure how widely C'est la vie's content covers the game and say what to write next. Runs `make content-coverage` (tools/contentcoverage), which counts every card (events, decisions, Moments, Afterlife events and Moments, quest steps, crossings) per Territory, period, Territory × period, life stage, Pursuit, Occupation, sector, Faith, conversion, World Line scenario, Cosmology, Realm, Afterlife Role, Life fact, file and scene tag, plus the second-wave systems (life arc, illness, major events per Territory × period, heavy tag, small choices per stage, household and material guards), against each catalog, measures each against the final content targets in `assets/targets.yml`, then writes an HTML report the agent completes with insights and ranked next steps. Use it whenever the user asks what content is missing or thin, where content is heavy, for content statistics or coverage by occupation, country, religion, era or everyday life, what to write next, or when planning a new content wave or brief, even if they never say "coverage".
---

# Content coverage

Gives the user a picture of where the content is deep and where it is missing, and turns that into a
short, ranked plan for the next content wave. The numbers come from a deterministic tool, never from
reading YAML by hand: hand counts miss cards and drift from what the engine actually draws.

## 1. Run the tool

```sh
make content-coverage                    # Vietnamese labels
COVERAGE_LANG=en make content-coverage   # English labels: use when the chat is in English
```

It writes `docs/reports/content-coverage-<date>.json` and `.html` (git-ignored snapshots), compares
against the latest earlier JSON in that folder (the deltas `+N`/`-N`), and prints a text summary. Pick
the label language from the language the user is chatting in.

Ad hoc runs: `cd tools && go run ./contentcoverage -format json ../content` (or `-format text`; other flags: `-lang vi|en`, `-targets <yml>`, `-compare <json>|auto|none`, `-out`).
If the tool fails, content does not load: run `make content-lint` and report that instead.

## 2. Read the JSON

Read the JSON, not the HTML: the HTML holds the same data on one line. What it contains:

- `totals`, `catalog` (how many Territories, Occupations, Realms… are declared).
- `dimensions[]`: `id`, `title`, `scope` (life / afterlife / all), `median`, `empty`, `thin`,
  `distinct` (each card once across the catalog rows; far below the sum of the rows means the items
  share the same cards, which a player feels as repetition), and
  `rows[]` with `key`, `label`, `cards`, `reviewed`, `draft`, `choices`, `weight`, `flag`, `detail`,
  `delta`. Rows follow the catalog, so an item with no card is there with `flag: "empty"`.
  `thin` means at most 25% of the dimension's median. The `_any` row counts cards with no restriction
  on that dimension; it is never flagged.
- `matrix`: Territory × period, the cards a Life born in that Territory can meet in that period (a card
  of that Territory without a year bound counts in every period). The `_any` row is the shared pool.
- Targets (from `assets/targets.yml`): `progress` (overall, the mean over dimensions), and per dimension
  `target`, `missing` (cards still needed below each item's target) and `progress`; per row `target`;
  `matrix.targets` (per period column), `matrix.missing`, `matrix.progress`. Dimensions without a
  target (period, sector, tone, file, scene) have none.
- Life facts use their own flags: `set_only` (set, never read: a hook with no payoff), `read_only`
  (read, never set: a card that can never fire), `unused`.

Dimensions added for the ADR 0012 and 0013 systems (each is an ordinary entry of `dimensions[]`):
- `arc`: cards and Moments per life arc: love_family, schooling, emigration, business (Cơ nghiệp), work,
  illness, late_life (with debt), kin, assisted_dying, milestones, prison and service (the confinement arcs
  of ADR 0015), hard_years (`disasters_hard_years*`, ADR 0027), karma (`karma_due`, ADR 0028), world_shift (`world_shift`, ADR 0031), kin_duties (`kin_duties`, ADR 0029), courts (`courts_trials`) and women (`women_arc`). The arc comes from the file the card lives in, through the `arcs` table in
  `tools/contentcoverage/collect.go` (base-name globs, events and moments alike); a new arc file must
  match a glob there, or the glob must be added (and its target in `assets/targets.yml`). `detail` splits events/decisions from Moments; the
  `_any` row is every card outside those files.
- `illness`: one row per disease of `content/life.yml` `illness.diseases`: cards and Moments whose `when`
  has `facts.illness == "<id>"` (or `in [..]`; `== ""` is ignored). `detail` splits events from Moments.
- `major`: cards with `salience: major`, one row per Territory × period (`<territory>/<period>`), using the
  Territory and period attribution below. An empty row is a cell with no defining event.
- `heavy`: cards and Moments per heavy tag (`HeavyTags` in `server/content/safety.go`); `sensitive` on the
  row is how many also carry `sensitive: true`. No target.
- `small`: `small: true` cards per life stage; the `_any` row has no age window.
- `env`: cards whose `when` reads each household or material guard: `home.*`, `home_has.*`, `kin.*`, `world_now.*` and `world_ahead.*` (the World Line, ADR 0031), `karma.*` (the Karma Ledger, ADR 0028; one row
  per family, `detail` lists the keys with counts) and `abroad`, `in_school`, `in_service`, `in_prison`,
  `in_care`, `bank`, `stock_market`, `state_housing`, `disaster`, `disaster_event` (ADR 0027, hard years). Any polarity counts (`!abroad` is a read). No target:
  it shows which guards have play and which are declared but unread (`empty`). `in_prison` and
  `in_service` are confinement conditions (ADR 0015): a confined Life draws only cards that name them, so a
  low count there means a thin prison or barracks year, not an unused guard.

What the tool does not count, so check it by hand when the plan needs it:
- Outcome-level `odds` are not parsed: Temperament (`temperament`), economy (`recession`, `gini`,
  `state_jobs`, `work_years`) and World Line `unrest` lines show nowhere. Count them with
  `grep -rc "temperament ==" content/events` (and the same for the other names).
- The emigration route table (`content/routes.yml`, ADR 0016) is not a card file: routes into or out of
  a Territory, and flow rows, are counted with `grep -n "to: <territory>" content/routes.yml` and by reading
  its `flows:`. Each route also needs an arrival outcome in `abroad_arrive` (the loader refuses it otherwise).
- Offices (ADR 0017) are not counted as their own catalog: the ladders live in `content/offices.yml`, and the cards
  in `content/events/office_*.yml` gate on `office.*`. Count them per way and track with
  `grep -c 'office.way == "election"' content/events/office_*.yml` (and `appointment`, `court`, `office.track == "army"`),
  and check each Polity has a row (contentlint refuses one without). A Territory whose Polities have only the shared
  cards has no Office card of its own yet; that is the next wave (ADR 0017, Consequences).
- Rites (`content/rites.yml`, ADR 0029) and the sourced disasters and seasons (`content/disasters.yml`, ADR 0027) are tables, not cards; their cards are counted under the `kin_duties` and `hard_years` arcs.
- Haunting and Veneration have no card kind: the watching scene is engine code (`content/afterlife/cycle.yml`
  `watch:`); their texts are Afterlife Moments, counted under their Realm and Cosmology.

How the counts are made, so you do not over-read them:
- Territory comes from the brief, then `territory`/`residence`/`origin` in `when`, then the file name
  of `history_*`/`place_*` files. A World Line card counts in the Territories of its scenario, and a
  scenario of `all` Territories counts in every Territory row. Period comes from the brief, else the `year` window in `when`. Life
  stage comes from a Moment's `ages`, else the `age` window in `when`.
- Only positive tests count (`==`, `in`); a value under `not`/`!=` is ignored. With `or`, year and age
  windows are widened. Choice-level `when` is not counted.
- Occupation counts only rank cards (`occupations.yml` `cards:`) and `occupation ==` conditions. Pursuit
  cards are under Pursuit, so a thin Occupation can still have play through its Pursuit; check `detail`.
- A key the catalog does not know shows with the detail "not in the catalog": often a typo in a `when`.

## 3. Find what matters

Priorities for the second-wave dimensions:
- `major`: a Territory × period with no major card is high priority for history waves, most of all where
  neighbouring periods of the same Territory have them or the roadmap names that era.
- `arc`: compare each arc with its target; an arc with events but no Moments (or the reverse, as `work`
  and `business` with no Moments) is lopsided. `milestones` and `assisted_dying` are small by design.
- `illness`: a disease with cards but no Moments in `detail` is a clean next step; read the roadmap's
  "Known limits" (Illness) before proposing cards.
- `heavy`: a tag with no card is not a gap by itself (`suicide` and `sexual_violence` are never choices);
  read it as a safety check, not a quota.
- `env`: an `empty` guard means the system exists but nothing reads it (`in_care` is a known limit in the
  roadmap); propose cards only when the roadmap wants that system played.
- `arc` prison and service: a confined year draws only from these, so they need enough repeatable cards and
  Moments (`once: false` with a cooldown) for a five-year sentence or a three-year service.
- `small`: a stage far below its target means the capped draw repeats the same few everyday choices.

Weigh what you see against where the game is going. Read `docs/roadmap.md` (**Current work** and the
next phases), `docs/content-plan.md` (the ranked content units, their status and the gates that block
them) and the relevant part of `docs/game-design.md`; use `GLOSSARY.md` terms. Name a next step by its
plan unit id when one exists (for example "C4", "F2"), and do not propose a unit the plan marks as blocked
by a gate (G1 Afterlife card ratio, G2 route table, G3 review backlog) without saying so. A gap matters
when players actually hit it: a Territory × period cell that is low while its neighbours are high, a
Pursuit or Role a Life can take that has few cards, a stage of life that repeats itself, a fact set but
never read. A gap the design does not need yet (a scene tag no art uses, a faith the world data barely
has) is a note, not a priority. Say so rather than padding the list.

The targets are the user's stated goal for a rich game: plan against `missing`, not only against the
median. The report's "Mục tiêu cuối" table lists the dimensions from least to most reached. Change
`assets/targets.yml` only when the user or the design changes the goal, and say so.

## 4. Write the insights into the report

Copy the structure of `assets/insights.html` (Summary, Strong areas, Biggest gaps, Next steps, Reading
the numbers). Write it in the chat's language, as HTML, and replace the `<!-- INSIGHTS -->` marker in
the generated `.html` with it (Edit the file; the marker appears once). Rules:

- Every number comes from the JSON. Quote the item's label and key.
- Start the summary with the overall progress to the targets and its change since the last report.
- Next steps: 5–7 items, ranked High / Medium / Low, ordered mostly by the cards missing to the target
  where players meet the gap (a Territory × period cell, a Pursuit, an Occupation) before the rest. Each one names the dimension and item, about how many
  cards to add and of which kind, the target file under `content/` (an existing file when one fits), and
  why now (the roadmap item or design goal it serves).
- New cards are always `status: draft`; content work follows `docs/workflow.md` (briefs, the content
  pipeline, Vietnamese proofreading). Mention that when a step needs a new brief.
- When a step adds a new unit rather than more cards (a Faith or Cosmology, an Occupation, a Territory, a
  Pursuit, a World Line scenario, an emigration route, a Life-fact arc, an engine system), point to its
  `add-*` skill in `.agents/skills/` so nothing the unit needs is missed.

## 5. Report back

In the chat: 5–10 lines (totals and delta, the three gaps that matter most, the top next steps), then
the full path of the HTML report so the user can open it. Then offer, in one line, to publish the page
as a private Artifact. Do not publish unless they say yes, and do not commit the report.
