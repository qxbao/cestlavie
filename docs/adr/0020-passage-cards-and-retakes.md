# ADR 0020 — Passage cards come on time, and an exam can be retaken

## Context

The schooling arc (ADR 0012, third arc) is a chain of entrance cards: primary school at 6–9, lower secondary at 11–14, upper secondary at 14–17, the graduation cards reached through `plan`, then the university entrance exam at 17–24. The cards were written as "forced" (`weight: 10000`, `once: true`), but weight only ranks a card inside the yearly draw, which first rolls `event_chance` (0.395) and draws at most one card a year. A probe of 200 Lives per Territory × birth period (2026-11-29), playing a player who wants university (Focus "Chăm học" from 6 to 17, always choosing school), found:

- about one Life in five never met the primary card in its window and so never went to school at all, and the evening classes that should bring them back required `dropped_out`, which such a Life never had;
- a third more stopped at primary or lower secondary because the next stage's card never came;
- outside Vietnam and China a Life whose upper-secondary card came at 16–17 graduated at 19–20 and barely met the exam;
- the exam cards plan themselves a year (three for the imperial exam) after a failure, as their text says (*đành ôn thi thêm một năm*), but `duePlan` drops a plan to a `once` card already played, so nobody ever sat an exam twice.

End to end only 5–15% of those determined players held a degree (0% in France, which has no card), against real enrolment of roughly 25–60% in the modern period. The user asked (2026-11-29) for a fix that stays close to reality, "thực tế được thi lại mà".

## Decision

1. **Passage cards.** A new `salience: passage` (requires `once`, not `planned`, not a debt decision, Life cards only). In `pickEvent`, after the queued follow-up, the due plan and the major card, the first eligible passage card in content order is taken without the event-chance roll and without any RNG draw. The schooling entrance cards and the exam cards become passage cards.
2. **Retakes.** A `plan` hook whose target is the card that carries it is a retake (`plan.retry`). `duePlan` lets a retake through although its card is `once` and already played, but only while the card's `when` holds then (as for a `planned` card) and its `still` holds. Leaving the exam (work, a trade) plans nothing, so the card does not come back.
3. Retake limits stay content: each exam card's `still` (age and family means).

## Consequences

- A Life that qualifies meets every stage of schooling at the first age it can; the share of degrees now follows the cards' odds and windows, which are content and can be tuned against reality.
- A passage card uses no RNG, so adding one does not shift unrelated draws in a year it is not eligible; in the year it is drawn it replaces the roll, so the golden replay moves (re-pinned with `make golden`).
- At an era boundary a retake whose `when` no longer holds is dropped, and the next era's exam card (another id, not yet played) comes instead.
- A year still holds one card: a passage card waits a year behind a major card or a due plan.
- Only the schooling cards use the key now; other always-meant cards (the age milestones, legal retirement) can adopt it later.

## Considered options

- Treat `weight: 10000` as "forced": rejected, a magic weight is invisible in the content model and other cards use large weights for ranking.
- Reuse `salience: major`: rejected, major means a defining historical event and is counted per Territory and period by the coverage tool.
- Chain every stage through `plan` from the previous one: rejected, the first stage has no predecessor, and Lives that become eligible later (a family that gets richer) would never get the card.
- Drop `once` from the exam cards: rejected, a Life that chose work would then be asked again every year of the window.
