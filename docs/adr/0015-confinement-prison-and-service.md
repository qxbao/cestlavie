# ADR 0015 — Confinement: prison and conscripted service

## Context

The dark paths (gang, con, corrupt, trafficker) end many outcomes in an arrest, but nothing followed: the Life went on
with its job board, dating and weddings as before. Military service existed only as the career Occupation
`army_service`, so the conscription that shaped most twentieth-century Lives in the USSR, both Vietnams, the USA
(1940–1973) and the UK (1939–1960) had no shape. The `when` environment already had `in_prison` and `in_service`
(ADR 0013), but `in_prison` was always false and no card read either. Content plan units F2 and F3
(`docs/content-plan.md`).

## Decision

**Two Life facts, set and cleared by cards.** `in_prison` (with the value fact `sentence`: short, medium or long) and
`in_service` (conscripted service) are flags in `content/facts.yml`. A trial card sets `in_prison` and plans the
release card. A call-up card sets `in_service` and plans the discharge card. Release and discharge clear the flag
and set `served_time` or `served`, which later cards read. The engine reads the flags for the `in_prison` and
`in_service` conditions. A career soldier still counts as `in_service` through the `army_service` Occupation, but is
not confined.

**A confined Life lives apart and draws only its place.** While either flag is set:
- every household Figure is apart (`apart_from`, ADR 0012), so the household caption, the scene and the attachment
  fade follow without new code;
- the job board is closed (no offers, no applications);
- the random draw and the Moments take only the cards whose `when` names the confinement condition (`in_prison` /
  `in_service`, or the fact of the same name);
- defining (major) events follow the same rule: one reaches a confined Life only when its `when` names the
  confinement (an amnesty reads `in_prison`). Amended 2026-12-02: they used to reach the cell and the barracks unless
  guarded with `!in_prison`/`!in_service`, and 129 of 168 major cards were not (a prisoner was told to drive to
  another state for work in the 1981 recession; a conscript queued at the ration shop). A war card written for the
  barracks names `in_service`;
- a plan that comes due for a card written for the outside waits until the Life is free.

The engine finds the condition in a card's `when` once, at load, so a confined year costs no more than a free one.

**Content decides everything else.** Arrest outcomes plan the trial; the trial's choices set the sentence and plan
the release (1, 2 or 4 years on); Occupations end through `employment: dismiss`. Call-up cards gate on Polity, year,
age and sex, as conscription law did, and offer deferral, evasion or volunteering. No engine rule knows a law.

## Consequences

- A Life cannot marry, change jobs or open a business from prison, and a conscript is not offered civilian work.
- Prison and service need enough cards and Moments of their own for years with few draws; the confined pool is small
  by design (a monotonous place).
- Known limits: a queued `then` follow-up is not held back by confinement (only plans are); Spend & invest stays open
  in prison; money is not frozen (income stops because the job ends, the cost of living still runs).

## Considered options

- **An engine "sentence" state with its own clock.** Rejected: the plan hook already schedules the release, and a
  fact keeps the state in the save and the choice log as every other Life fact does.
- **Guard every ordinary card with `!in_prison`.** Rejected: thousands of cards, and every new card would need it.
