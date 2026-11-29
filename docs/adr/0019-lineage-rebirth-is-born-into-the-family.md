# ADR 0019 — A rebirth into one's own lineage is born into that family

## Context

The Rebirth Gate may offer a rebirth into the player's own lineage (a Soul's descendants, simulated by `lineage.go` while its Afterlife runs, or the lineage another Soul of the same account holds, passed in as recorded `Kin`). `docs/game-design.md` says the Figure roster is the base for rebirth into the family, that inheritance raises the heirs' Wealth "and therefore the birth fifth of a rebirth into the lineage", and that surnames pass down the lineage.

The mechanism was mostly there: `Kin.Family` (`BirthFamily`) carries the parent Figures and the income fifth, `StartWith` puts them into the new Life (`bornInto`, `Origin.IncomeFifth`, the surname through the father's `PersonName`). Two gaps were left:

1. The parent was the first living descendant of 18 or older, whatever their age at the rebirth year: after a long Afterlife a heir of 75 became the mother of a newborn, and a lineage of minors took a "new sibling" from the first living descendant even when that was an old heir.
2. A Gate already open kept the heir drawn when it opened. A Soul whose lineage-holder Soul closed while it waited could still pick that lineage, and a Gate opened by a spend during `Choose` used the Kin of the last batch.

## Decision

1. **Parent by age.** `lineage.birthFamily` picks the first living descendant whose age lies in the lineage's own `child_age` range (`content/afterlife/cycle.yml`, the ages at which the simulation lets descendants have children). A male descendant is the father; a female one the mother, with the husband the simulation gave her (or a drawn partner) as the father. The surname follows the father, as in every Life. The income fifth is the parent's simulated Wealth (`Wealth/20+1`), which inheritance has already raised.
2. **No descendant of that age.** The Soul is born one generation off, from the youngest living descendant: if all are younger than `child_age`, a new sibling of theirs (their paternal father, or one drawn at `age+25`); if all are older, a grandchild: a father drawn in the middle of the `child_age` range with the heir's surname. The fifth is the heir's Wealth. No new content key is added.
3. **Gate re-check.** `Soul.SetKin` (so also `UpdateKin`) at an open chosen Gate draws the lineage offer again from the Kin it now has (`refreshGate`, same seeded stream, other options untouched): the option disappears or is replaced when the Soul that held it is gone. The RPC `Choose` records a Kin update (`update-kin:`) just before a lineage choice at the Gate, so the decision sees the Souls that are open now. If the option is gone the refreshed Gate is saved and the choice is refused with a failed precondition, so the next view no longer offers it.

## Consequences

- Replay is exact: the Kin update is an ordinary action-log entry applied at the same position.
- The golden replay does not move (the lineage option is rare and no golden Soul takes it).
- A daughter's child takes the husband's surname unless the culture's marriage rule says otherwise: the surname follows the father line, as for any Life. A lineage held only through daughters changes surname; that is intended.
- A Soul that waits at a Gate sees a changed offer only after the next Kin read (a lineage choice, or the next batch); the page does not poll.
- Siblings of the new Life are still drawn fresh; the roster of the dead Life's other descendants is not copied.

## Considered options

- Carry every living descendant into the new Life's roster: rejected, it would need a Figure model for relatives beyond parents and a larger content surface for little visible effect.
- A new `parent_age` content key: rejected, `child_age` already is the simulation's definition of parenthood.
- Refuse the stale lineage in the engine without refreshing: simpler, but the player would keep seeing an option that always fails.

Numbering: the version-policy ADR of Wave 5 is 0018; this one follows it.
