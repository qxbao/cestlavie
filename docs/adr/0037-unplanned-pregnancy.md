# ADR 0037 — Unplanned pregnancy

## Context

Children came by choice ("Có con?") and, silently, by a flat unplanned chance: 0.07 a year before 1965 and 0.015
after, the same in every country, never once a couple chose no children, written as one cheerful line. On
2026-12-07 the user asked that having a child not always be a choice: sometimes a plan breaks, at a rate that
depends on the country. Settled the same day (options recommended in the session):

- **A decision card**, not a line: keep the child, give it to another family, or end the pregnancy where the law
  of the Territory and era allowed it. The text never fixes the player's gender.
- **Sourced rates** per Territory.
- **A couple that chose no children** still meets it, at a quarter of the rate (contraception fails too).

## Decision

1. `life.yml figures.unplanned` holds `event` (the card), `childfree_mult` (0.25) and `rates`: per Territory, the
   yearly chance from a year on. The modern rate is Bearak et al. 2022's unintended pregnancies per 1,000 women
   aged 15–49 (2015–2019) / 1,000, from the year modern contraception reached about half of married women (UN);
   1.5× that while it spread from about 30%; the old 0.07 before. North Korea's is estimated. A Territory without
   rows keeps the old `child_chance`/`child_chance_modern`.
2. The yearly draw (same place, same main-stream draw as before, so other draws do not shift) plans the card for
   the same year instead of adding a child; a card already planned is not planned twice.
3. The card `unplanned_pregnancy` (`events/love_family.yml`, `sensitive: true`, draft): "Giữ lại đứa bé" (the
   child is born; a hard outcome more likely for a poor or large family or a parent over 40), "Sinh ra rồi gửi
   người khác nuôi", and "Quyết định không giữ", shown only where its `when` holds: the law on request or on broad
   grounds per Territory and year (`docs/data-sources.md`). In the US after Dobbs (2022) the choice stays, and 4
   in 10 outcomes travel to another state at a cost.
4. A child born on any card (this one or "Có con?") now meets the childbirth risk (maternal mortality) at the next
   year's step; before, only the silent unplanned birth drew it.

## Consequences

- Children from unplanned pregnancies are now the player's decision, so Lives have fewer automatic children; the
  balance gates and the golden replay moved (re-pinned).
- Limits: no clandestine abortion where it was banned (it happened, with real danger); the US is one Territory,
  so the post-Dobbs ban is a share of outcomes, not a state of residence; giving the child up still risks nothing
  at birth; the rates do not move with the couple's age.

## Considered options

- A ledger line only, with the effect scaled by circumstances: rejected by the user, who wanted the choice.
- Estimated rates without sources: rejected by the user.
- No unplanned pregnancy after choosing no children: rejected by the user.
