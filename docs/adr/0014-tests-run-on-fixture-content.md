# ADR 0014 — Engine tests run on fixture content, not the shipped catalogue

## Context

Many engine tests pinned a seed against the shipped content. For example, "seed 34 reaches the Ten Courts with a rich descendant", or "seed 2676 with this choice log emigrates and is judged in the Underworld". Any new card changes the candidate list, which shifts every later draw. So every content wave broke a dozen tests that guarded working code, and each one needed a seed hunt by hand. ADR 0013 wave 2 left fifteen such tests skipped. The user decided on 2026-11-29 that adding content must not break tests.

## Decision

**Fixture first.** An engine behaviour test loads a small, frozen fixture content tree under `server/internal/engine/testdata/` (or its package's `testdata/`). The tree holds only the cards, Moments, Realms and rules the behaviour needs. It is test data, never game content, and it changes only when the behaviour under test changes. Adding shipped content never moves these tests.

**Shipped content only when the behaviour needs it.** A test that must run on the shipped catalogue, because it checks how many systems interact, never pins a seed. It searches a seed range for a Life that shows the behaviour and asserts on that Life. Two rules apply:
- The search plays its candidate seeds in parallel, one Life per goroutine.
- It takes the lowest matching seed, so the result is deterministic.
- It fails only when no seed in the range qualifies. That failure is a real signal: the behaviour has become rare.

**Golden replay stays, and it is one command.** The golden chain still runs on the shipped content on purpose, because its diff shows what a change did. `make golden` regenerates the golden file and the `TestWorkOutfitReplayProbe` fingerprint together. A content change that moves them is reviewed by reading the golden diff, not by hunting seeds.

**Independent random streams.** Engine subsystems draw from their own streams wherever practical: names, weather, Moments, illness and kin already do. Then a card added in one area does not shift draws in another, and the golden diff stays readable.

This refines ADR 0004: tests remain at the seams, and fixtures are how a seam test stays independent of content.

## Considered options

- **Re-pin seeds after every content wave.** Rejected: it is slow and manual, and it hides real breakage among pin noise.
- **Skip seed-dependent tests while content changes.** Rejected as a standing practice: it removes the guard exactly when the code changes most. It was used once, as a stopgap, at a8e68b25.
