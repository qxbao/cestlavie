# ADR 0020 — Passage cards come on time, and an exam can be retaken

## Context

The schooling arc (ADR 0012, third arc) is a chain of entrance cards: primary school at 6–9, lower secondary at 11–14, upper secondary at 14–17, the graduation cards reached through `plan`, then the university entrance exam at 17–24. The cards were written as "forced" (`weight: 10000`, `once: true`), but weight only ranks a card inside the yearly draw, which first rolls `event_chance` (0.395) and draws at most one card a year. A probe of 200 Lives per Territory × birth period (2026-11-29), playing a player who wants university (Focus "Chăm học" from 6 to 17, always choosing school), found:

- about one Life in five never met the primary card in its window and so never went to school at all, and the evening classes that should bring them back required `dropped_out`, which such a Life never had;
- a third more stopped at primary or lower secondary because the next stage's card never came;
- outside Vietnam and China a Life whose upper-secondary card came at 16–17 graduated at 19–20 and barely met the exam;
- the exam cards plan themselves a year (three for the imperial exam) after a failure, as their text says (*đành ôn thi thêm một năm*), but `duePlan` drops a plan to a `once` card already played, so nobody ever sat an exam twice.

End to end only 5–15% of those determined players held a degree (0% in France, which has no card), against real enrolment of roughly 25–60% in the modern period. The user asked (2026-11-29) for a fix that stays close to reality, "thực tế được thi lại mà".

## Decision

1. **Passage cards.** A new `salience: passage` (requires `once`, not `planned`, not a debt decision, Life cards only). In `pickEvent`, after the queued follow-up, the due plan and the major card, the eligible passage card of the highest weight (the first in content order on a tie) is taken without the event-chance roll and without any RNG draw. The schooling entrance cards and the exam cards (weight 10000) become passage cards. The age milestones (`milestone_15`, `milestone_15_unfree`, `milestone_18`), which an audit the same day found missed by about a fifth of Lives, were made passages first, then (after the balance gates) kept as ordinary draws with wider windows (14–17, 18–21; to 24 crowded out the love cards of the early twenties and broke the revolutionary Lineage gate): as passages they pushed the all-card cadence under two years. The primary and lower-secondary cards became automatic (no choice: the family decides for a child of six or eleven) for the same reason; `event_chance` stays at 0.395 (0.43 was tried and overshot the all-card cadence).
2. **Retakes.** A `plan` hook whose target is the card that carries it is a retake (`plan.retry`). `duePlan` lets a retake through although its card is `once` and already played, but only while the card's `when` holds then (as for a `planned` card) and its `still` holds. Leaving the exam (work, a trade) plans nothing, so the card does not come back.
3. Retake limits stay content: each exam card's `still` (age and family means).

## Consequences

- A Life that qualifies meets every stage of schooling at the first age it can; the share of degrees now follows the cards' odds and windows, which are content and can be tuned against reality.
- A passage card uses no RNG, so adding one does not shift unrelated draws in a year it is not eligible; in the year it is drawn it replaces the roll, so the golden replay moves (re-pinned with `make golden`).
- At an era boundary a retake whose `when` no longer holds is dropped, and the next era's exam card (another id, not yet played) comes instead.
- A year still holds one card: a passage card waits a year behind a major card or a due plan.
- Only the schooling cards and the officer-school call use the key; the age milestones and legal retirement keep the roll with windows wide enough to be met.
- Balance: the pacing gates bound the number of cards that skip the roll (random cards at most 3 years apart, all cards at least 2): a new passage card has to be paid for with a card that stops being a decision or with the roll.
- History cards that promised a retake or a seat "next year" (`hist_fr_1850_certificate_exam`, `hist_cn_w5_exam_notice`, `hist_uk_early_board_school_seat`) now plan themselves and so use the retake rule.

## Considered options

- Treat `weight: 10000` as "forced": rejected, a magic weight is invisible in the content model and other cards use large weights for ranking.
- Reuse `salience: major`: rejected, major means a defining historical event and is counted per Territory and period by the coverage tool.
- Chain every stage through `plan` from the previous one: rejected, the first stage has no predecessor, and Lives that become eligible later (a family that gets richer) would never get the card.
- Drop `once` from the exam cards: rejected, a Life that chose work would then be asked again every year of the window.

## Addendum 2026-12-01: passages before plans and job offers; retries of plan-only cards

A playtest Life met its university entrance exam at 24 instead of 18: a job offer, a typhoon (a major card) and its own planned card took the years in between, and the exam's window then closed. A passage card now comes before a due plan (in `pickEvent`: queued follow-up, major card, passage, due plan) and before the year's job offer (which, like a debt card behind a major card, comes the year after). A plan stays due until it is drawn, so it only waits a year.

The retake rule asked every self-planning card for its `when`, which a plan-only card (`when: "false"`, its conditions in `still`) never meets: an exit permit's or a visa's "wait until next year" was dropped and its route fact locked the way abroad for good. The `when` is now asked only of a retry that brings a `once` card back after it was played; a card that is not `once` returns through its plan as any planned card does.
