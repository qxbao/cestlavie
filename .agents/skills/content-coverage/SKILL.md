---
name: content-coverage
description: Measure how widely C'est la vie's content covers the game and say what to write next. Runs `make content-coverage` (tools/contentcoverage), which counts every card (events, decisions, Moments, Afterlife events and Moments, quest steps, crossings) per Territory, period, Territory × period, life stage, Pursuit, Occupation, sector, Faith, conversion, World Line scenario, Cosmology, Realm, Afterlife Role, Life fact, file and scene tag against each catalog, measures each against the final content targets in `assets/targets.yml`, then writes an HTML report the agent completes with insights and ranked next steps. Use it whenever the user asks what content is missing or thin, where content is heavy, for content statistics or coverage by occupation, country, religion, era or everyday life, what to write next, or when planning a new content wave or brief, even if they never say "coverage".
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

Ad hoc runs: `cd tools && go run ./contentcoverage -format json ../content` (or `-format text`).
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

How the counts are made, so you do not over-read them:
- Territory comes from the brief, then `territory`/`residence`/`origin` in `when`, then the file name
  of `history_*`/`place_*` files. Period comes from the brief, else the `year` window in `when`. Life
  stage comes from a Moment's `ages`, else the `age` window in `when`.
- Only positive tests count (`==`, `in`); a value under `not`/`!=` is ignored. With `or`, year and age
  windows are widened. Choice-level `when` is not counted.
- Occupation counts only rank cards (`occupations.yml` `cards:`) and `occupation ==` conditions. Pursuit
  cards are under Pursuit, so a thin Occupation can still have play through its Pursuit; check `detail`.
- A key the catalog does not know shows with the detail "not in the catalog": often a typo in a `when`.

## 3. Find what matters

Weigh what you see against where the game is going. Read `docs/roadmap.md` (**Current work** and the
next phases) and the relevant part of `docs/game-design.md`; use `GLOSSARY.md` terms. A gap matters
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

## 5. Report back

In the chat: 5–10 lines (totals and delta, the three gaps that matter most, the top next steps), then
the full path of the HTML report so the user can open it. Then offer, in one line, to publish the page
as a private Artifact. Do not publish unless they say yes, and do not commit the report.
