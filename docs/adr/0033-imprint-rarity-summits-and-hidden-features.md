# ADR 0033 — Imprint rarity, Summits and hidden features

## Context

ADR 0030 made Imprints large on purpose and let a Life earn them. Played for a day, they read as too strong: the
easy ones (dying young, refusing the soup, a sentence served, the Ten Courts' own rebirth) swung a Life as hard as
the hard ones. A first-cycle measurement of 20,000 random Souls (`balancesim -imprints`) put the Ten Courts' mark on
28.6% of Souls, dying young on 27%, the refused soup on 22%, a hard life of poverty on 20%, a prison term on 16% and
the blessing of a kind house on 15%, while the marks of a sage, a saint or an Office holder never came at all.

On 2026-12-01 the user settled, in the session:

- **The harder an Imprint is to get, the stronger it is; an easy one passes lightly.** Three rarities: common,
  rare, legendary.
- **New Imprints for the hard routes**: Quan khí (the top of a Polity's political ladder: General Secretary,
  President…), Tướng hồn (the top of its army), Bá khí (power seized in a coup), Cự phú (a billion-dollar Venture),
  Văn tinh and Y thánh (the top of scholarship or medicine), Kiêu hùng (the boss of a cross-region crime ring), and
  others of the same kind.
- **Hidden content opened only by a given Imprint**: Life lines, rows of the spend menu, Rebirth Gate options and
  Afterlife quests.

## Decision

1. **Rarity.** Every Imprint declares `rarity: common | rare | legendary`. The loader holds its effects to the budget
   of its rarity (`content.ImprintCaps`), each as an absolute value:

   | | common | rare | legendary |
   |---|---|---|---|
   | Skill growth (per Skill, %) | 25 | 60 | 150 |
   | Heat (%) | 25 | 50 | 100 |
   | mortality (%) | 10 | 25 | 50 |
   | income (%) | 10 | 30 | 80 |
   | yearly (sum of points a year) | 0 | 1 | 3 |
   | each birth stat | 8 | 15 | 40 |
   | each birth Skill | 5 | 10 | 20 |
   | birth money (median incomes) | 0.5 | 1 | 3 |
   | each card weight (%) | 60 | 150 | 300 |
   | Lives | 1 | 2 | 3 |

   The rarity is set from the measurement (an Imprint more than about 5% of random Souls gain in a first cycle is
   common) and, for the Imprints random play never reaches, from how hard their road is. The Imprint Book, the
   Imprint panel and the notice show the rarity. `balancesim -imprints N` prints the measurement beside the declared
   rarity; nothing asserts on it (it measures random play, not a player who aims).
2. **Summits.** The `when` environment gains `summit`, the heights a Life has reached at least once and keeps after it
   falls from them: `summit.politics` and `summit.army` (the top rung of that Office track in the Polity's row),
   `summit.coup` (an Office seized by a Coup), `summit.billion` (a Venture valued at a billion constant dollars, the
   measure of the Venture gate) and `summit.<occupation>` (the top rank of that Occupation). The engine notes them
   whenever it builds the environment (`summit.go`), so a height held for a single year counts, and replay rebuilds
   them. The loader checks that an `earn` names only these keys.
3. **Imprints of the hard routes** (`content/afterlife/imprints_summits.yml`): legendary Quan khí, Tướng hồn, Bá khí,
   Cự phú, Kiêu hùng and Hộ thế (given by every outcome that averts a World Line scenario, ADR 0031); rare Văn tinh,
   Y thánh and Lưu danh (Renown 90 at death). Ấn tín (`seal_of_office`) now marks a Life that died in any Office
   (Quan khí covers the top).
4. **Hidden features** need no new engine: a spend row, a Gate option and an Afterlife quest already take a
   condition or belong to an Imprint. The hidden spend rows sit in their own group, "Dấu ấn kiếp trước"
   (`imprint_gifts`), which is empty, and so not shown, for a Soul without the Imprints. Life lines follow ADR 0030.

## Consequences

- Every Imprint of ADR 0030 was retuned: 13 common ones lost most of their strength and last one Life, a few rare ones
  lost their excess, and the legendary ones (a crossed Kalpa, the Brahma world, the Pure Land, a fallen throne of
  hell) grew. A Soul that holds five easy Imprints now carries little; one legendary Imprint can carry a Life.
- Imprints stay outside the balance gates (ADR 0030 decision 4).
- A new effect kind must get a column in the budget table and in `ImprintCaps`, or the loader cannot cap it.
- `summit` reads only what the engine already tracks; a height of another kind (a Pursuit's top tier, a Role's top
  rank in the Afterlife) needs a key here first.

## Considered options

- Scaling effects in the engine by rarity (one strength number per Imprint): rejected, the content would no longer
  say what an Imprint does, and the panel shows the numbers that act.
- Four rarities: more numbers to tune for little difference a player can feel.
- Reading the top Office at death only (`office.top`, as Ấn tín did): almost no Life dies in the top post, so the
  hardest road would almost never pay.
- A gate test asserting each rarity against the measured rate: random play never climbs an Office ladder, so the
  measure only bounds the easy end; it stays a report.
