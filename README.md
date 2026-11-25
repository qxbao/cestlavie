# C'est la vie

A life-simulation game grounded in real history that chains Lives together through Afterlives and reincarnation. Design: [`docs/game-design.md`](docs/game-design.md). Current phase: world data (Territory–year tables for 1850–2075) feeding where and when a Life is born and how it dies; events are still sample content.

## Requirements

Go 1.26+, Node 22+ with pnpm, Docker (Postgres), `golangci-lint`, `sqlc`.

## Run it

```sh
make dev-db                        # Postgres via docker compose (PG_PORT=5433 make dev-db if 5432 is taken)
go run ./server/cmd/server         # from the repo root: ConnectRPC API on :8080 (CONTENT_DIR defaults to "content")
cd web && pnpm install && pnpm dev # UI at http://localhost:5173 (proxies RPC to :8080)
```

Set `DATABASE_URL` if Postgres is not on the default `localhost:5432`.

## Verify

```sh
make check        # fast (≤ 60s, fails above 120s): lint + Go/web tests + content linter
make check-slow   # Postgres integration (testcontainers, needs Docker) + the proof-path balance run (~20 s)
make balancesim   # Legacy distributions of the six proof paths, 10k Lives each
make gen          # regenerate code from proto/SQL
make world-data   # download the raw sources (not committed) and rebuild content/world/
```

Test-writing rules: see [`AGENTS.md`](AGENTS.md) and [ADR 0004](docs/adr/0004-seam-only-tests-two-gates.md).

## Layout

`server/` (engine, content, rpc, store) · `web/` · `proto/` · `content/` (YAML + schema; `content/world/` holds the generated Territory–year tables) · `tools/` (contentlint, balancesim, worlddata). Data sources and licenses: [`docs/data-sources.md`](docs/data-sources.md).
