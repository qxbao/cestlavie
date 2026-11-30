# ADR 0029 — Rites: the yearly duties of kin and village where ancestors are honoured

## Context

A Life in Vietnam, China, Korea or Japan lived its kin only through Figures and occasional cards: the death
anniversaries of parents, the clan fund, the village festival — the steady pressure of duty on money and standing —
were absent, and the Afterlife's Veneration (descendants feeding a dead Soul) had no mirror among the living. The
roadmap review of 2026-11-29 proposed "Village and kin duties"; on 2026-11-30 the user chose (grill round in the
session): the East Asian Territories, an automatic yearly cost with its line, neglect that costs Relations and its
own cards, plus village, clan and ancestral-land cards.

## Decision

1. **`content/rites.yml`** declares rites: Territories, a `when`, a cost in years of the Territory-year's median
   income, how often the kept line is shown (`every`), and an optional `neglect` condition with its line and effects.
   The first wave: the anniversaries of dead parents and of a dead spouse (all eight East Asian Territories) and a
   rural clan fund (not Japan; not China in 1966–1976, not North Korea from 1958).
2. **The engine keeps them every year** after the budget is settled (`keepRites`): a due rite takes its cost from the
   household's purse while the Life lives at home and from its own Money after; its line comes the first year it is
   kept and every `every` years after, so a duty kept for decades does not crowd the ledger. A Life whose `neglect`
   holds pays nothing and takes the neglect line and effects every year.
3. **Neglect is a Life fact** (`neglects_rites`, declared in `content/facts.yml`): cards set it (a move to town or
   abroad, a Conversion, a campaign against "superstition", a quarrel with the clan) and clear it (a dream of a
   parent, a child's question, old age). No draw: replay rebuilds it from the log.
4. **Village, clan and land are cards** (`content/events/kin_duties.yml`, draft): the clan head, the family register,
   the ancestral land and its sale, the ancestral hall, the village festival and the communal house.

## Consequences

- Golden replay moves only for a Life in those Territories with a dead parent or spouse (the cost and lines).
- Grandparents are not modelled as Figures, so the anniversaries of grandparents are not kept; nor does keeping or
  neglecting a rite reach the dead parent's own Soul (they are not player Souls).
- ~~Known limit: a Life abroad still keeps the rite of its Territory of residence only if that Territory has it; a
  Vietnamese Life in France keeps none.~~ Addendum 2026-12-01 (playtest): a Life abroad also keeps the rites of its
  Territory of birth, since the family altar travels with an emigrant; a rite that belongs to the village (the clan
  fund) says `!abroad` in its `when`. The move cards can still set the neglect fact.

## Considered options

- **Cards only.** Rejected by the user: the steady cost of duty is the point, and a card comes too rarely to carry it.
- **A rite as a Spend row the player buys each year.** Rejected: duty is not optional shopping; neglect is a choice
  made once, on a card, with consequences every year.
