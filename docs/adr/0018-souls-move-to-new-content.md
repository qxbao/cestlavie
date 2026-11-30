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

### Addendum (2026-11-30): engine changes move Souls too

The version hashed only content files, so a deploy that changed only the engine left every Soul on the "current"
version: none was moved, and a log that no longer replayed on the new rules made its Soul fail to open. A Soul is now
saved on `rpc.SoulVersion`: the content version plus `engine.RulesFingerprint()`, the first characters of the golden
replay's fingerprint (`server/internal/engine/testdata/golden.sha256`, embedded in the binary). Every intended
behavior change re-pins it (`make golden`), so the Souls move through steps 1–2 above. An engine change the golden
replay does not see leaves the version as it is. The first deploy with this rule moves every running Soul once (the
stored versions lack the fingerprint); almost all take the silent path. Share links store the
same version, so a link made before that deploy shows its saved Chronicle without the replayed year, as after any
content change. The golden replay itself records the content version alone.

## Consequences

- Text fixes and polish no longer cost players their Souls.
- When gameplay changes, a Soul can go on under a log whose later answers met different cards than they were given to
  (a logged option id that still exists on another card). The snapshot check makes this visible as a world change,
  but the log keeps those answers. Recording the card of every answer in the log would let the cut happen at the
  first card that changed; old saves cannot carry it. Done in ADR 0024 (answers logged as `<choice>@<card>`, older logs annotated on the content they play).
- Listing Souls can replay up to eight Souls once after a content change (about ten replays each in the worst case).
- Shared pages keep their own content-version handling.

## Considered options

- Hash only gameplay fields for the save version: needs a list of every wording key, which drifts as content grows,
  and still strands Souls on any gameplay change.
- Keep old content bundles on the server: nothing lost, but memory on the Pi and a bundle per deploy.
- Keep refusing outdated Souls: the old behaviour.
