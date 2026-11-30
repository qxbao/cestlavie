# ADR 0032 — Homesickness and the way home

## Context

A Life that emigrated (or became a citizen elsewhere) missed home only on one card met once (`abroad_homesick`), and
went home only when its papers ran out (`abroad_return_home`) or in old age with grown children
(`abroad_return_grown_children`). It never visited, and nothing knew that some ways home were shut for decades: the
17th parallel, the Korean demarcation line, the Soviet Union for its émigrés, Vietnam for those who left after 1975.
On 2026-12-01 the user asked for a homesickness mechanic and for choices to visit or return for good, depending on
conditions, and chose (grill round in the session): a derived yearly score rather than facts only; every Life living
outside its Territory of birth, moves within one Country included (with less longing while the road is open); and
spend rows for the trips, locked with a reason when the way is shut, plus cards that prompt them.

## Decision

1. **`content/homesick.yml`** holds the `terms` (numeric expressions over the Life's env: years here, years since the
   last trip home, parents left behind, a partner or child left behind, old age, children growing up here, settled
   twenty years, citizenship, a shut road, home in the same Country), the `bands` (from, label, effects, `every`,
   texts) and the `closures` (a `when` and a `why`).
2. **The score is derived, not stored.** The engine sums the terms and clamps the sum to 0–100 for a Life living away
   (`homesick` in `when`; 0 at home). Beside it `when` reads `home_visit` (years since the last trip home, or since
   arriving), `home_near` (home is another Territory of the same Country) and `home_closed` (the id of the first
   closure that holds, "" while the road is open). The only new state is the year of the last trip home, rebuilt by
   replay. The values are worked out at fixed points (start of each year, a change of facts, a move, a trip home) and
   reused by every env of that year, so a Life abroad costs no more than one at home.
3. **The band reached acts every year** (`missHome`, after the rites): it shows beside the Life facts under the id
   `homesick` (facts.yml must not declare it), and takes its effects and writes one of its lines the year it is
   reached or rises and every `every` years after. A confined Life keeps the band and takes nothing.
4. **Going home is a hook and two spend rows.** Outcomes and spend rows take `visit_home: true` (`home_visit` counts
   again from that year); spend rows also take `facts`, and `move_to: origin` is allowed on them. The "Quê nhà" spend
   group offers "Về thăm quê" and "Về hẳn quê nhà", priced by era (weeks at sea before 1950, dear flights to 1980,
   cheap ones after 2000; a bus within the Country). The loader locks every row that goes home with a closure's `why`
   while it holds, and refuses a card choice that goes home unless its `when` (or its card's) reads `home_closed`.
5. **Refugees carry the fact `exile`**, set by the arrivals of the refugee routes (ODP, boat people, the Russian
   emigration, refugee resettlement in France and Japan, the North Korean flights); closures read it.
6. **Cards** (`content/events/homeward.yml`, draft): the year after a visit, a festival far from home, a parent's last
   illness far away (the near-home illness cards now skip a Life far away), the road reopening after a closure, old
   age turning home, the first year back, and a longing that cannot go home.

## Consequences

- Every Life abroad meets the first band in its first decade unless it goes home now and then; the happiness cost is
  small (−2 every three years, −4 every two in the second band). The weights are estimates; the balance gates measure
  them with the rest.
- A partition or war can keep a Life from its dying parent; the card says so instead of offering the trip.
- A return for good clears the emigrant's facts (`migrated`, `status_abroad`, licence, family left, `exile`) and sets
  `returned`; the household moves with the Life, a business it runs itself is sold as on any move.
- Known limits: a Figure who dies or arrives mid-year shows in the next year's score; kin are not placed, so "parents
  back home" means living parents who do not share the roof; the closure table covers the Territories in the game
  and the large closures only (no Cold War travel bans between other pairs).

## Addendum — sponsoring family (2026-12-01)

The user asked the same day for a way to bring family over after settling, and chose: spouse, children and parents
(not siblings), with each country's law and era. It needs no engine change:

- **Parents**: the spend row "Bảo lãnh cha mẹ sang ở cùng" (group "Quê nhà") plans `homeward_sponsor_wait`, which
  approves (setting the existing fact `parent_care: together`, so the parents share the roof and the homesickness
  term for parents left behind falls away), waits two more years, refuses, or the parents choose to stay home. The
  row is locked, with the reason, without a resident or citizen status, while the way is shut, and by country law: the
  US only for citizens and not under the 1924–1965 national-origins quotas, the UK from its 2012 adult dependent
  relative rules, never in Japan, the Soviet Union, the People's Republic or the DPRK.
- **Spouse and children** keep the existing arc (`abroad_family_decision`, `abroad_family_join`); the join card's
  delay now weighs each country's law (Japanese labour visas before 2019, the UK income floor from 2012, the US quotas,
  the DPRK) and is halved for a citizen.
- `homeward_parents_here` follows the parents' life abroad (the compatriots, minding the grandchildren, going home).

## Considered options

- **Facts and cards only** (a homesick fact with levels raised by cards). Rejected by the user: no steady pull year
  after year, and the level would drift from the Life's real situation.
- **A stored meter** that rises and falls. Rejected: a derived score needs no save, replays for free and always agrees
  with the Life's state.
- **Trips only through cards.** Rejected by the user: the player should be able to go home when they choose.
