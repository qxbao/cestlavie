# ADR 0026 — The End of the Three Worlds in 2150; births up to the present

## Context

The timeline ran 1850–2075 and the End of the Three Worlds came in 2075. A Life could be born up to 2075 (a random
birth up to 2025, the landing's "future" era 2026–2045, Rebirth Gate options up to 2075), so a Life born late met the
End after a few decades, and an Afterlife's mortal clock reached it soon after. Players were stopped at the End far
more often than the design meant. On 2026-11-30 the user chose to move the End to 2150, to extend the world data to
2150 rather than freeze it at 2075, to cap every new birth at a fixed present year (2026) kept in content, and to let
a birth into the lineage keep its own year.

## Decision

1. **The timeline runs 1850–2150.** `content/world/world.yml` `to: 2150` is the last timeline year: the End of the
   Three Worlds comes in it, as before (engine `World.To`). The Polities that lasted to 2075 last to 2150, as do the
   other "until the end" windows in content (lenders, bankruptcy law, pensions, stock exchanges, name periods).
2. **World data to 2150.** `tools/worlddata` writes every year to 2150. The years 1850–2075 are byte for byte the
   same (the nominal-income fingerprints still pass on them). After 2075 (`anchorHorizon`): WPP 2024 rows to 2100,
   then the 2100 row held (`estimate`); GDP per capita keeps the long-run growth of `anchors.yml`; price levels keep
   the inflation rate of their last anchored segment; employment, urban, Faith, standing, Gini, death causes and
   maternal mortality hold their last value.
3. **Births up to the present.** `world.yml` `last_birth: 2026` is the latest year a new Life is born in. The engine
   draws a random birth year over `from`–`last_birth`; the loader refuses a Rebirth Gate option whose years end after
   it; `StartLife` refuses a chosen year after it; the landing offers Ngẫu nhiên, Xưa (1850–1949) and Hiện đại
   (1950–2026) and no future era. `last_birth` is raised by hand each year (a content change, so replay stays
   deterministic: never a server clock).
4. **The lineage keeps its time.** A Life born into its lineage (Rebirth Gate `lineage`) is born in the heir's year,
   anywhere up to 2150. The engine still accepts any timeline year for an explicit birth, so Souls saved with a
   2027–2075 birth replay unchanged (ADR 0018).

## Consequences

- A Life born by 2026 meets the End only past age 124; the End now comes mostly through long Afterlife stays and late
  lineage births.
- Lives that run past 2075 find no period cards: briefs, history cards and World Line scenarios stop at 2075, and
  2076–2150 plays on generic, Pursuit, Occupation and Moment cards over extrapolated data. A content wave for those
  years is open (unplanned).
- Balance simulations draw random births up to `last_birth`; an explicit cohort may still use any timeline year.
  The balance gates (End reach, pacing) were not re-run with this change.
- The generated tables grow by a third (75 rows per Territory).

## Considered options

- **Hold the 2075 data** past 2075 (End year separate from the data range): smaller, but the user wanted the
  numbers to keep moving.
- **The server clock as the present**: always current, but the random draw lives in the engine and would change
  under a replay; a content field keeps (seed, content version, log) the whole state.
