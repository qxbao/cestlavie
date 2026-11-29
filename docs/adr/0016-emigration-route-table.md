# ADR 0016 — Emigration routes come from a table

## Context

The emigration arc (ADR 0012) started at the card `abroad_scout`, whose choices were the routes abroad. Each one was
written by hand, with a condition naming every origin and the years it was open: `uk_work` alone listed India and
the USA from 1948, China from 1985, Russia from 1992 and Vietnam from 1990. A new country would have needed a new
choice for every way into it, and a new clause in every choice it could leave by, so the work grows with the square
of the number of Territories. Whole directions were missing for that reason: no route led out of Britain or America
before the Second World War, although the transatlantic migration of 1850–1924 is one of the largest in history.
Every open route was offered at once, so a Life in India in 2000 saw nine, whatever the real flows were. Content plan
unit M1 (`docs/content-plan.md`). The user decided on 2026-11-29 that a destination becomes reachable only once it
is a Territory with its own data, and that the engine builds the board.

## Decision

**A table in content.** `content/routes.yml` lists the routes. A route has a destination Territory, a kind (work,
study, marriage, resettlement), an age range, a relative weight, an optional first gate (`then`), and its origins.
An origin is a Country or a Territory, with the years the route was open to it and an optional condition such as a
Polity. The file also holds `flows`: a rough index (0–1) of migrants from an origin to a destination, by the first
year of each span, sourced (UN DESA International Migrant Stock for 1990–2020, national histories before).

**The loader writes the choices.** Each route becomes a choice of `abroad_scout` whose `when` is built from the table
(not in the destination, of age, in one of the origins within its years and condition). Its outcome sets the fact
`abroad_route` to the route id and opens the first gate. The route ids stay the values of `abroad_route`, so the gates
(`abroad_exit_check`, `abroad_visa`, `abroad_arrive`) and every card that reads the fact keep working unchanged. The
loader refuses a route that is not a value of `abroad_route` or has no arrival outcome in `abroad_arrive`. The card
keeps its own choices (reunion, the irregular route, later) after the table's.

**The engine draws the board.** Of the open routes, the board offers at most `offers` (4) a year. Each is drawn
without replacement, with its weight times the flow index from where the Life lives (its Territory, else its
Country) to the destination; a pair with no flow row weighs `floor`. The draw has its own random stream and depends
only on the Life's seed, year and state. A choice is checked against the same draw, so a replay takes the same
routes and an unoffered route cannot be taken.

**A destination is a Territory.** Japan, Korea, Taiwan, Germany or France can be a destination only once they are
Territories with world data (income, mortality, prices). A new Territory needs a route row for each way into it and
out of it, flow rows for the pairs with real migration, an `abroad_route` value and an arrival outcome per route, and
ideally a first-year card.

## Consequences

- The move to the table changes no route: for every Territory, year from 1850 to 2075 and age from 10 to 100, the
  table opens exactly the routes the old card choices did (checked once, by script, when the table was written).
- A Life now meets two to four routes, the likelier ones those that many people really took.
- Two routes that the card form made too costly were added as the first use of the table: the crossing to America
  before 1924 (from Britain and Ireland, the Russian Empire, and China until the 1882 Exclusion Act) and missionary
  work in China for British and American Lives until 1949. Both go straight to the arrival, since neither era asked
  for a visa.
- The gate cards still name routes in their odds lines, so a new route gets the generic odds only until someone
  writes lines for it.

## Considered options

- **Keep the card choices and read the table from `when`** (a function such as `route_open("usa", "work")`). Rejected
  by the user: every destination would still need a hand-written choice, and nothing would weigh routes by real
  flows.
- **Lightweight destinations without world data** (a Life "abroad" in Japan on its home Territory's tables). Rejected
  by the user: its income, prices and life expectancy would be wrong.
