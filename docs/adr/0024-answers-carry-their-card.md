# ADR 0024 — Answers in the action log carry their card

## Context

A Soul's state is a function of (seed, birth, content version, action log). An answer to a card was logged as the
bare choice id. When a Soul moves to new content (ADR 0018), a log entry that still names an existing option, now on
another card, is accepted, so the replay can run on past the first card that changed and the cut lands later than it
should; the snapshot check only notices that something changed. The "What if" rewind (roadmap, proposed features)
also needs to know which card each answer was given to. The roadmap tech-debt list (2026-11-30) asked for the fix
before many players hold saves; the user asked to work through the list the same day.

## Decision

1. **Format.** An answer to a pending decision (a Life or Afterlife card, Judgment, the Rebirth Gate, the soup, the
   Imprint to drop, the End of the Three Worlds, the Kalpa) is logged as `<choice>@<card>`, the card being the
   pending decision's `EventID` (`Soul.LogEntry`). Settings, Kin records, dated actions (focus, Pursuit, work,
   investment), Afterlife spends and `advance` keep their format. `@` never appears in a choice or card id.
2. **Replay.** Before applying an answer that carries a card, the replay checks that the pending decision is that
   card; otherwise it stops with `replay action #N`. ADR 0018's migration already keeps the start of the log before
   the failing action, so a moved Soul is cut at the first answer whose card changed. A bare answer (an older log)
   replays as before, unchecked; `<choice>@` (no card) is also unchecked.
3. **Older saves.** When a running Soul on the current version is listed or opened and its log still holds bare
   answers, the server replays it on that same content (`engine.AnnotateLog`) and writes the log back with every
   answer's card (`AnnotateChoices`: same version, same length, nothing appended since). A Soul saved on an older
   version is first moved by ADR 0018, unannotated, then annotated on the content it now plays. A log that fails to
   annotate is left as it is and not retried while it is unchanged.

The golden replay keeps its bare log, so the rules fingerprint and every saved Soul's version stay as they were.

## Consequences

- The cut of a moved Soul is exact for every answer saved or annotated after this change.
- The first deploy annotates each running Soul once, on the first request that loads it (one extra replay).
- A Soul moved across a gameplay change before it was annotated keeps ADR 0018's looser cut that one time.
- Logs grow by the length of a card id per answer.

## Considered options

- **A parallel column of card ids**: no change to log entries, but two arrays that must stay in step through every
  append, cut and merge.
- **A log-format version with a one-shot database migration**: the migration would need the old content to replay
  each log, which the server no longer has; annotating lazily on the version the Soul is on does not.
- **Leave it**: keeps the looser cut and blocks the rewind.
