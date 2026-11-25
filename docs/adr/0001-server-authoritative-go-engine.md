# Server-authoritative Go simulation engine

The whole simulation (RNG, event selection, applying consequences, Judgment) runs in a pure, I/O-free Go package on the server; the React client only renders and submits choices. Reasons: keep content and RNG odds out of the client (no spoilers, rebalancing without a client release), a single source of truth, and every Life is reproducible from seed + choice log + content version.

## Considered Options

- TypeScript engine on the client, Go only for accounts/sync: playable offline, but exposes all content and splits logic away from Go.
- Go engine compiled to WASM, shared by client and server: most flexible, most effort. Kept open: the engine does not depend on HTTP, so this path remains possible later.

## Consequences

- Playing requires being online.
- Real-time year-by-year progression (1in8b style) is a client presentation concern; the server keeps no clock.
