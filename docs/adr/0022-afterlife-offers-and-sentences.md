# ADR 0022 — The Afterlife moves a Soul by Offers and Sentences; its Record sets the next Life's start

## Context

An Afterlife Pursuit did three unrelated things: it changed the Cosmology stats (`growth`), it moved the Soul to another Realm (`to:`), and it opened the Rebirth Gate (`gate: true`) or left the Cycle (`abide`). Every Realm listed "Đến Cửa luân hồi" and most listed a move, so a player could walk through the Realms and the eighteen hells only to see their text, and leave whenever they liked. The user found (2026-11-30) that the Afterlife felt meaningless: Realms entered only to read them, hell levels visited "for fun", and nothing the Afterlife did mattered much to the next Life beyond a few stat points and one Imprint.

## Decision

1. **Pursuits only grow.** An Afterlife Pursuit changes Cosmology stats, earns Afterlife Money and meets Figures; it never moves the Soul, opens the Gate or Abides. The loader refuses `to`, `gate` and `abide` on a Realm Pursuit. Role quests, crossings and watching the living are unchanged.
2. **Sentences.** A Realm declares `moves`; a move of `kind: sentence` moves the Soul at once when its `when` holds (a hell level sinks or rises with the Soul's karma), with a narrated line and a new scene, and the year goes on in the new Realm.
3. **Offers.** A move of `kind: offer` (a better Realm) and the Realm's `abide` (the Pure Land, Brahmaloka, a reigning throne) come as a decision card the Soul may accept or decline; a declined Offer comes again `every` years (default 10) without limit.
4. **Rebirth Offer.** Every Realm declares `rebirth: {when, after, every, refusals}`: the Offer of rebirth comes no earlier than `after` Afterlife years (default 5) once `when` holds, then every `every` years; after `refusals` declines (default 5) the Gate is forced on the Soul. A reigning Soul's declines do not count, and accepting ends its Role.
5. **Order of a year.** Second death, then Sentences, then Offers (Abide before a better Realm before rebirth), each Offer taking the year's card slot.
6. **Afterlife Record.** When the Gate opens, the Afterlife is summed up as a Record (the Realm it ended in, the stats, the highest Role rank, whether the Soul left willingly). Each Cosmology declares `grades` (low, middle, high) as expressions over the Record; a Gate option carries a grade, a Gate offers more options at a higher grade (high 3, middle 2, low 1) drawn from its grade and below, and a forced Gate always uses the low grade. A Gate option may set the next Life's Birth Standing, Gifts, Temperament and Skills besides the existing Territory, years, stats and Imprint.
7. **Imprints act through the Life.** Besides the birth changes, an Imprint may carry lasting effects declared as data (Skill growth, Heat gain, health and illness, card weights by tag, Gift or Temperament, extra Gate options), and every `when` reads `imprint.<id>`, so some events happen only to a Soul that bears it. Each Imprint carries a `hint` (how it is gained) and `pickable`.
8. **Imprint Book.** An account remembers every Imprint its Souls received (table `account_imprints`); the Imprint Book lists all Imprints, in full when met and by their hint otherwise. A new Soul may start with one pickable Imprint the account has met, recorded in the action log as `birth-imprint:<id>`.
9. **Old Souls.** A Soul saved under the old rules moves by ADR 0018: it keeps the longest start of its log that still plays (a log that set a Pursuit which moved or opened the Gate stops there) and carries on under the new rules.
10. **Roles.** A rank's travel rights keep only `mortal` (crossings); `own` and `cosmology` are gone. A rank may declare its own Offers (`offers`, the shape of a Realm's move Offers): accepting moves the Soul and keeps its Role; away from the Role's Realm the Soul is offered the way back every `every` years, and the Role's quests wait until it is home.
11. **Afterlife Money buys time and chances, never a route.** The spends that moved the Soul now hasten an Offer: `bridge` brings the rebirth Offer the next year (its `when` must hold), `guide` brings the move Offer to its target the next year (its `when` must hold). New spends: `stay` (a bribe that defers a Sentence for some years), `cleanse` (drops a held negative Imprint, never a forced cost), `imprint` (buys an Imprint a Realm sells at its Gate), `remit` (burns money back to the living lineage, raising its Wealth) and `ease` (takes back declined rebirth Offers before the Gate is forced). Each is taken once per Afterlife at a stated chance, like the others.

## Consequences

- The player loses the freedom to tour the Afterlife; what they do there (the Pursuits they keep) is what moves them, and what they become there decides how the next Life starts.
- Every Realm of every Cosmology is rewritten (moves, rebirth, abide, grades on Gate options), and the balance gates (Afterlife reach, pacing) are retuned in content.
- An Afterlife can no longer end in its first year by choice: the earliest rebirth is `after` years, so a Soul spends at least a few years in its Realm.
- The golden replay moves.
- Kept on purpose (user decision, 2026-11-30): in the Ten Courts, a Soul that keeps arguing with the judges
  (`courts_argue`, karma and essence up each year) meets the Asura Sentence (karma >= 50, essence >= 50) before the
  first hell's (karma >= 60). The Asura realm is the realm of the wrathful and contentious, so the argument is what
  sends it there; a Soul judged with karma >= 60 still goes to the hells, whose Sentence is listed first.

## Considered options

- Keep the Gate a free choice but make it cost more: rejected, it keeps the tour and the cost was already there.
- Let Offers come every year: rejected, a declined Offer would become a yearly nag, as the job board would without its once-a-year rule.
- Decide the Gate grade in engine code from a fixed formula: rejected, each Cosmology weighs its stats differently (ADR 0002, ADR 0003).
