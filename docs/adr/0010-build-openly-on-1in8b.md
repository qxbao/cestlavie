# ADR 0010 — Build openly on 1in8b, and beat its UI

## Context

C'est la vie began as a game in the "live a random life drawn from real statistics" genre that 1in8b.life defines. To keep the two apart, the earlier rule (AGENTS.md, `docs/game-design.md`, ADR 0009) forbade copying 1in8b's names, text or UI, and said the look must not resemble it.

In practice the rule kept the game from learning the genre's proven patterns, and the web UI fell below playable. A playtest on 2026-11-28 (`docs/reference/1in8b-teardown.md`) found three problems:
- the layout is a narrow column whose feed and side panels sit in nested scroll boxes;
- options say nothing about what they change;
- there is no birth moment and no death moment.

## Decision

C'est la vie openly builds on 1in8b.

**Allowed, and expected to be bettered:** its interaction patterns, layout structure and feature set. Examples are a large age counter, effect hints on options, sourced fact boxes, a three-column play screen, a last-moments replay and share cards.

**Never copied:** its text, names, art or sprites, logo, its pink–teal palette, or its modern civil-registry voice (serial numbers, MRZ lines, "Record of death").

**Our own identity:**
- The Sổ Sinh Tử ledger kept by Nam Tào and Bắc Đẩu.
- Đông Hồ woodblock colours on giấy điệp paper for a Life.
- Sơn mài lacquer for the Afterlife.
- Pixel sprites drawn for this game (ADR 0009).

**Every deviation is justified.** Wherever C'est la vie differs from 1in8b, `docs/reference/1in8b-deviations.md` must record three things:
- whether the change is an improvement;
- why;
- whether to keep it.

A deviation that is neither an improvement nor forced, by this ADR or by our own mechanics, reverts to the 1in8b pattern. The register is updated in the same commit as the change.

This replaces the sentence in ADR 0009 that said the game "must not resemble 1in8b". The rest of ADR 0009 stands. The design system is `docs/ui-design.md`.

## Considered options

- **Keep the ban.** It protects distinctness, but it is the cause of the unplayable UI.
- **Drop all limits.** This is the fastest route, but a look-alike invites legal trouble and gives players no reason to choose this game.
