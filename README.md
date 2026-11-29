# C'est la vie

A life-simulation game grounded in real history that chains Lives together through Afterlives and reincarnation. Design: [`docs/game-design.md`](docs/game-design.md). Current phase: world data (Territory–year tables for 1850–2075) feeding where and when a Life is born and how it dies; events are still sample content.

## Requirements

Go 1.26+, Node 22+ with pnpm, Docker (Postgres), `golangci-lint`, `sqlc`.

## Run it

```sh
make dev-db                        # Postgres via docker compose on port 55432 (avoids a local Postgres on 5432; override with PG_PORT)
go run ./server/cmd/server         # from the repo root: ConnectRPC API on :8080 (CONTENT_DIR defaults to "content")
cd web && pnpm install && pnpm dev # UI at http://localhost:5173 (proxies RPC to :8080)
```

Set `DATABASE_URL` if Postgres is not on the default `127.0.0.1:55432`.

## Verify

```sh
make check        # fast (≤ 60s, fails above 120s): lint + Go/web tests + content linter
make check-slow   # Postgres integration (testcontainers, needs Docker) + the proof-path balance run (~20 s)
make balancesim   # Legacy distributions of the six proof paths, 10k Lives each, then the variety measure per Territory × period
(cd tools && go run ./balancesim -afterlife 6000 -variety=false ../content)  # whole cycles: where Judgment sends Souls, Role ladders climbed, Realms reached, Afterlife vs Life length
make content-release  # release gate: fails while any card is still `draft`
make gen          # regenerate code from proto/SQL
make world-data   # download the raw sources (not committed) and rebuild content/world/
```

Test-writing rules: see [`AGENTS.md`](AGENTS.md) and [ADR 0004](docs/adr/0004-seam-only-tests-two-gates.md).

## Content pipeline

Cards (events, quest steps, crossings) carry `status: draft|reviewed`, a `sensitive` flag and an optional `brief` id; a brief (`content/briefs/<territory>/<period>.yml`) holds the sourced facts of one Territory × period bucket.

```sh
cd tools && go run ./contentreview print  ../content vietnam_north/1945-1975          # a bucket's brief + cards, compact, for a reviewing agent
cd tools && go run ./contentreview record ../content vietnam_north/1945-1975 <card> ok|flag "note"   # AI verdict into content/reviews/
make dev-server   # server with the dev-only review API; then `pnpm --dir web dev` and open http://localhost:5173/#/review
```

The review page (dev builds only) approves a card (`status: reviewed`) or flags it back to `draft` with a note; production builds contain neither the page nor the API.

## Layout

`server/` (engine, content, rpc, store) · `web/` · `proto/` · `content/` (YAML + schema; `content/world/` holds the generated Territory–year tables) · `tools/` (contentlint, contentreview, balancesim, worlddata). Data sources and licenses: [`docs/data-sources.md`](docs/data-sources.md).

## License

Code: [GNU AGPL v3.0 or later](LICENSE). Game content (`content/`), art (`web/src/scene/atlas/`, `web/public/`) and player-facing text: [CC BY-NC-SA 4.0](LICENSE-CONTENT.md). Third-party data and fonts: [`NOTICE`](NOTICE).
