# ADR 0018 — Saved Souls move to new content

## Context

A saved Soul is its seed, birth and choice log, replayed on the content it was created with. The server refused any
Soul whose content version differed from the running content, and the version hashes every content file, player
wording included. Once the game went public at clv.qxbao.dev, every deploy that touched content (a typo fix, a new
card) left every running Soul "Đã cũ", playable only by restarting from birth. On 2026-11-29 the user chose to fix it
in two steps (Phase 10, saved Lives and content versions).

## Decision

When a running Soul saved on older content is listed or opened, the server replays its log on the current content.

1. **Wording only.** If the whole log plays and, caught up to the saved position, lands on the saved snapshot (year,
   age, stats, Skills, facts, stage, Lives), nothing the player did changed: the Soul moves to the current version
   silently.
2. **The world changed.** Otherwise the Soul keeps the longest start of its log that still plays (found by binary
   search: every shorter start of a playable log plays too) and moves to the current version there. The snapshot
   carries `world_changed_year`; `GetLife` reports it once as `LifeView.world_changed_year` and the client shows a
   notice that stays until closed. The next save writes a snapshot without it.

A Soul whose birth no longer plays (its Territory or year removed) stays outdated and keeps the restart.

## Consequences

- Text fixes and polish no longer cost players their Souls.
- When gameplay changes, a Soul can go on under a log whose later answers met different cards than they were given to
  (a logged option id that still exists on another card). The snapshot check makes this visible as a world change,
  but the log keeps those answers. Recording the card of every answer in the log would let the cut happen at the
  first card that changed; old saves cannot carry it.
- Listing Souls can replay up to eight Souls once after a content change (about ten replays each in the worst case).
- Shared pages keep their own content-version handling.

## Considered options

- Hash only gameplay fields for the save version: needs a list of every wording key, which drifts as content grows,
  and still strands Souls on any gameplay change.
- Keep old content bundles on the server: nothing lost, but memory on the Pi and a bundle per deploy.
- Keep refusing outdated Souls: the old behaviour.
