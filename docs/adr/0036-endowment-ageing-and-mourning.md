# ADR 0036 — Endowment, ageing and mourning

## Context

Every Life started with the same Health (70) and Knowledge (20); only the Temperament and the Gifts were drawn.
Nothing wore with age: Health moved only by illness, events and the Focus, so a Life of 85 could stand at Health
100, and Knowledge never declined outside the dementia illness arc. A death in the family cost at most 12
Happiness once; only widowhood moved the Happiness baseline (−8 for four years). On 2026-12-07 the user asked for
three things and settled them the same day (options recommended in the session):

- **Ageing as a falling ceiling.** From middle age the highest Health a Life can hold falls a little more each
  year, and later Knowledge too; how fast depends on the Life's body and on how it lives.
- **Endowment.** Children are born with different Health and Knowledge, by luck nudged by the family's means;
  the endowment also sets how fast the body wears.
- **Mourning.** A death in the family is a hard shock (a child about −30 to −40 Happiness) and leaves a lasting
  weight on the Happiness baseline for years, more for a child than a parent.

## Decision

1. **Endowment** (`life.yml endowment`, engine `ageing.go`). At birth Health and Knowledge each draw an offset
   `round((u1 + u2 − 1) × spread + (income_fifth − 3) × fifth)` from their own stream (a triangular draw: most
   children near the start value). Spreads 15 (Health) and 12 (Knowledge). An offset of +10/−10 (Health) or
   +8/−8 (Knowledge) sets the value facts `constitution` (sturdy, frail) and `wits` (quick, slow), so the Sổ Nam
   Tào names a marked endowment and cards may read it.
2. **Ageing** (`life.yml ageing`). From `onset` (Health 45, Knowledge 65) the stat's ceiling, 100 before, falls
   each year by `(base + accel × (age − onset)) × mult`; mult is the product of the `mods` whose `when` holds (the
   Health Focus, wealth, heavy manual work; for Knowledge self-improvement or hobbies and a degree) times
   `1 − birth offset × constitution`, never below `min_mult`. The ceiling stays at or above `floor`. A stat above
   its ceiling is pulled down to it at the start of the year; a gain cannot lift a stat past it. The first year the
   ceiling cuts a stat writes one line (`ageing_health`, `ageing_knowledge`).
3. **No double count in mortality.** The mortality tables already carry age. The Health hazard modifier now weighs
   Health against `min(start Health, the typical ceiling at that age)` (a Life whose mult is 1 all along), not
   against start Health, so ageing itself adds no risk; a Life worn faster than typical, or ill, still runs more.
   A sturdy Life born above the start value runs a little less.
4. **Mourning.** `figures.kin.grief` is steeper (attachment_div 10, role weights up to 3.5, cap 40, Relations share
   0.3). Its new `facts` map sets a flag fact when a felt death takes that role (`bereaved_child`,
   `mourned_mother`, `mourned_father`), renewing its year at each such death; `adaptation.happiness` shifts read
   them with `fact_age` (a child: −15 for 3 years, −7 to 8 years, −3 for life; a parent: −6 for 2 years).
5. Numbers are estimates tuned for play, not sourced; all live in content.

## Consequences

- Every Life plays differently from birth, so the golden replay moved whole (re-pinned) and saved Souls replay to
  different stats; ADR 0018 migration still cuts at the first changed card.
- Old Lives are weaker: lower Health late in life and lower Knowledge for the very old. The balance gates
  (`make balance-gates`, nightly) must be read after this change; retune content, not the engine, if they fail.
- Limits: the ceiling is per stat, not per illness; mourning reads the role, not the cause of death; the endowment
  does not change across eras (the mortality tables carry the era).

## Considered options

- A flat yearly loss instead of a ceiling: simpler, but a Life could not keep its Health up by living well, and it
  would double the mortality tables' age effect.
- Health only, leaving Knowledge: rejected by the user; dementia stays the illness arc on top of the slow wear.
- A shock without lasting mourning: rejected by the user.
