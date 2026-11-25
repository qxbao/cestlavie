# Seam-only tests and two time-budgeted verification gates

In earlier projects the test suite grew until each verification gate took 15–30 minutes, because agents added tests for every function and every content item. Here: tests live only at seams (the public API of the `engine` package, the RPC flow); content is checked only by schema + linter and bulk simulation, never by per-event tests; scenarios use golden replay (seed + choices → golden file). There are two gates: `make check` (fast, run by Bint at every step, budget ≤ 60 seconds, fails above 120 seconds) and `make check-slow` (Postgres integration with one shared container per package, balance simulation; run in CI or when storage/RPC is touched).

## Consequences

- Fewer tests may look like missing coverage: this is deliberate, do not "add" tests for internal functions.
- Adding content does not slow the fast gate.
- Test-writing rules for agents live in `AGENTS.md`/`CLAUDE.md`; each ticket records tests added/removed in its evidence.
