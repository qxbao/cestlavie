# ADR 0030 — Imprints earned in a Life, hidden lines, stronger effects

## Context

Imprints (ADR 0022) were only received in the Afterlife (a Realm, a Gate option, the potion, a second death, the
Kalpa) and the Soul held at most 3. There were 16, their effects were tuned small so the balance gates would not
notice them, and the only content they opened was a handful of echo cards. On 2026-12-01 the user asked for
Imprints to matter more and settled, in the session:

- Imprints should open **hidden quest lines**, in the Life and in the Afterlife.
- Their effects should be **much larger**, and they are **not held to the balance gates**.
- A Soul can also **earn an Imprint while alive** (saving a drowning child, killing, living past a hundred); it acts
  **from the next Life on**, never in the Life that earned it.
- A Soul holds **at most 5** Imprints (was 3).
- The catalogue grows to **50** Imprints.
- Every time an Imprint is gained or a hidden line opens, the player sees a **notice** in the style of an
  achievement toast.

## Decision

1. **Earned in a Life.** Two ways, both content:
   - An Imprint may declare `earn: <expr>`, read on the Life's own `when` env the moment the Life ends (age, facts,
     deeds, stats, Office, Occupation…). Every Imprint whose `earn` holds is earned.
   - A Life-card outcome (and a Moment outcome) may carry `imprint: <id>`: the Life earns it at once.

   An earned Imprint is noted on the Life (replay rebuilds it from the choice log) and does nothing in that Life:
   `imprint.<id>` in the Life's `when` still reads only the Imprints it was born with. When the Life ends, after
   the held Imprints fade by one Life, the earned ones are taken by the Soul: held at once while there is room (so
   the Afterlife and its hidden quests already read them), otherwise they wait for the Gate and its drop-one choice,
   like an Imprint of the Afterlife. An earned Imprint already held is renewed.
2. **Hidden lines.** An Imprint may declare:
   - `lines:` Life lines, each `{id, name, hint, cards: [..]}`: the ids of ordinary Life cards, first to last. The
     cards are written as any fact arc (ADR 0012), with `imprint.<id>` in the first card's `when` and `plan`/facts
     chaining the rest. The line opens when its first card is seen and is finished when its last one is.
   - `quests:` Afterlife quest lines, shaped like a Role's (ADR 0022), offered to a Soul that holds the Imprint, Role
     or none, when no Role quest is active. They carry no crossing (crossings belong to Roles).

   A quest choice may carry `imprint: <id>` as a reward (taken at the next Gate, as an Imprint of the Afterlife).
3. **Stronger effects.** New lasting effects: `income` (percent on the Life's positive yearly income) and `yearly`
   (stat points added every year of the Life). The loader's ranges widen (Skill growth and Heat to 300 %, mortality
   −60…+150 %). Start changes may be large.
4. **Not in the balance gates.** The bulk simulations of `server/balance` play every Life without Imprint effects,
   so the gates measure the paths, not the luck of what a Soul carries. Imprints still apply in play, in the golden
   replay and in every other test.
5. **At most 5 held** (`content.MaxImprints`). The sixth asks the drop-one choice.
6. **Notices.** The Imprint Book remembers, per account, every Imprint received or earned and every hidden line
   opened (lines are stored in `account_imprints` as `line:<imprint>:<line>`; no new table). A play response lists
   what this action recorded for the first time, and the web shows one toast per item. The Book shows a met
   Imprint's hidden lines by name once opened and as "???" with their hint otherwise.

## Consequences

- An earned Imprint is part of Soul state rebuilt from the log; a content change to an `earn` condition moves which
  Souls hold it on their next replay (ADR 0018 migration covers it like any content change).
- Imprints can now swing a Life hard. That is intended; the balance gates do not see it (decision 4), so a strong
  Imprint can make a Life easy. The Book's hints and the Imprint panel show every effect in numbers.
- A Life line is only as hidden as its cards: its cards are drawn by their `when`, the line declaration only names
  them for the Book and the notice.
- Known limit: Afterlife cards other than quest steps cannot give an Imprint.
- Notices come once, with the action that first recorded them: a retried Advance (after a lost response) reproduces
  the batch but not its notices. The Imprint Book still holds what was met.

## Considered options

- Earned Imprints acting at once in the Life that earned them: rejected by the user (an Imprint is what a Soul
  carries forward).
- Keeping 3 held, or no limit: 3 fills too fast with 50 Imprints and earned ones; no limit removes the choice.
- A new table for hidden lines: the existing `account_imprints` rows take a prefixed id, so no migration.
- One hidden line per Imprint (about 250 cards): too heavy for one wave; lines go on the Imprints that tell a story.
