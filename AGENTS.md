# C'est la vie — agent guide

A life-simulation game (Life → Afterlife → Life…). Design: `docs/game-design.md`. Terminology: `GLOSSARY.md` (use the exact terms, avoid the _Avoid_ words). Hard-to-reverse decisions: `docs/adr/`.

All repo documents, code comments and commit messages are written in English. Only player-facing game content (events, UI strings) is Vietnamese.

## Layout

- `server/` Go: `engine` (pure, no I/O, seeded RNG), `content` (loads + validates YAML), `internal/rpc` (ConnectRPC), `internal/store` (pgx + sqlc + goose).
- `web/` React 19 + Vite + strict TS + Tailwind v4 + TanStack Query. The year clock runs on the client; the server keeps no clock.
- `server/balance` bulk-simulation library (public so `tools/balancesim` can use it); `tools/balancesim` prints per-axis Legacy distributions of the six proof paths and its `slow` test asserts the balance target (dark median within ±10% of bright, spread ≥ 1.2×). Retune `content/` (never engine code) when it fails.
- `proto/` buf. `content/` YAML + schema. `tools/contentlint` content linter. `tools/worlddata` rebuilds `content/world/<territory>.yml` (generated, never edited by hand: change `tools/worlddata/anchors.yml` or the generator and run `make world-data`); sources and licenses in `docs/data-sources.md`.
- Generated code (`server/gen`, `web/src/gen`, `server/internal/store/sqlcgen`) is committed: edit the source, then run `make gen`; never edit it by hand.

## Test-writing rules (ADR 0004) — read before adding a test

A bloated test suite is a defect, not diligence. Fewer tests than you expect is **intentional**.

1. **Test only at seams**: the public API of the `engine` package (`Start`/`Advance`/`Choose`/`Replay` with a fixed seed), the RPC flow, the content linter, one UI smoke test. **Never** test internal functions, getters, mappings or structs.
2. **No per-item content tests** (events, cards, Realms…). Content is checked only by schema + `contentlint` and by bulk simulation. Adding content must not slow `make check` down.
3. **Scenarios use golden replay**: seed + choice log → `server/internal/engine/testdata/golden.json`. Change the golden file only for an intended behavior change (`go test ./internal/engine -run Golden -update`) and say so in the evidence.
4. **Two gates**:
   - `make check` — fast, Bint runs every step. Budget ≤ 60 seconds, **fails above 120 seconds**. Covers Go/web lint, Go/web tests, `contentlint`.
   - `make check-slow` — Postgres integration (testcontainers, needs Docker), build tag `slow`, **one container per package** (started in `TestMain`). Runs in CI or when touching storage/RPC.
5. Test behavior through the public interface; take expected values from an independent source, not by recomputing the way the code does.
6. **Every task records the number of tests added/removed in its evidence** (e.g. "+2 / −0").
7. When `make check` gets slower: cut tests, do not raise the budget.

## Conventions

- The engine is deterministic: no `time.Now`, no global `math/rand`, no map iteration that influences the RNG. A Life's state is a function of (seed, birth year, content version, choice log).
- Content is declarative data (ADR 0003): do not write events in code and do not generate content with an LLM at runtime. Conditions are written in expr-lang.
- Do not copy names, text or UI of 1in8b.life.
- goose migrations live in `server/internal/store/schema/`; to change the schema add a new file, never edit an old one.
- Go 1.26 (required by connect-go), pnpm, TypeScript 6 (typescript-eslint does not support 7 yet).
