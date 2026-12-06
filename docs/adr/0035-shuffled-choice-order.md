# ADR 0035 — Card choices are shown in a shuffled order

## Context

An outside benchmark of the reviewed content (2026-12-06) found that in 67.1% of 2,766 mortal cards with a clear
"prudent and virtuous" winner, the winning choice is the first one written in the YAML. Cards showed their choices
in that declared order, so a player could learn that the first answer is the safe one without reading it. On
2026-12-06 the user asked to shuffle the order.

## Decision

1. **What is shuffled.** The choices of every Life event card (`decisionOf`, also the business round card), every
   Afterlife event card and every Afterlife quest step or crossing. Not shuffled: the route board (`abroad_scout`,
   its ways abroad keep their own order), the job board, business and investment cards, debt cards and the stage
   cards of the Soul (Judgment, Gate, potion, Imprint, End of the Three Worlds), which build their choices in code
   in a meaningful order.
2. **How.** `displayOrder` (`engine/choiceorder.go`) draws a permutation from the Life's (or Afterlife's) seed, the
   year and an FNV-1a hash of the card id, on its own stream. It reads no RNG state, so no other draw moves and the
   same card in the same year always shows the same order, on every fetch and every replay.
3. **Where.** The engine keeps `Decision.Choices` in the declared order and puts the permutation in
   `Decision.Order` (not serialised); `Decision.Shown()` applies it. Only the RPC (`decisionPB`) reads `Shown()`, so
   the web, the playtest CLI and every RPC client see the shuffled order, while the engine, the golden replay, the
   balance sims and the engine tests, which take `Choices[0]` as "the first written answer", are unchanged.
   Answers are logged by choice id (ADR 0024), so saved Souls replay as before.

## Consequences

- Golden replay, balance gates and saved Souls do not move.
- A Life's next card of the same id in another year may show another order; that is intended.
- RPC slow tests that answer the first shown choice now take another answer than before on some cards; they assert
  flows, not particular answers.
- Authors no longer need to think about choice order, and nothing in content can rely on it.

## Considered options

- **Shuffle `Decision.Choices` in the engine.** Simplest, but dozens of tests, the balance sims (the love arc's
  "first answer goes forward") and the golden file read `Choices[0]` as the declared first answer; all would move.
- **Shuffle in the web client.** Leaves the playtest CLI and other clients with the bias, and the client has no
  stable seed to keep the order the same on a reload.
- **An `ordered: true` opt-out on cards.** A scan of the 6,321 multi-choice cards found no graded scale whose order
  carries meaning; left out until one is written.
