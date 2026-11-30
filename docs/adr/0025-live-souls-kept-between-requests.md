# ADR 0025 — Live Souls are kept between requests

## Context

The server keeps no game state: every request rebuilds the Soul by replaying its whole action log (ADR 0001, ADR
0018). The cost grows with the Soul: measured 2026-11-30 on the developer machine under load, a replay took 0.44 s at
12 Lives (300 actions), 1.3 s at 24 and 2.6 s at 51, once per click, and the server runs on a Pi. The roadmap
tech-debt list named it ("a live Soul has played past its log; needs a checkpoint design"). The user chose an
in-memory cache over engine checkpoints on 2026-11-30.

## Decision

1. **What is kept.** After a request that plays a Soul and saves it succeeds (Advance, Choose, SetPursuit,
   ActOnWork), the server keeps that `*engine.Soul` in memory (`rpc.soulCache`, at most 32 Souls, least recently used
   out), with the version, the length and a hash of the log it was saved on, and whether its state is that of a
   replay of exactly that log (`atLog`: the request ended on a logged answer, Choose) or played on past it to the next
   decision (Advance, a dated action).
2. **When it is used.** The next request on the same Soul takes it out (no two requests ever share one) when the
   version and log match and the request is one the kept state serves: a Soul at its log serves any request (an
   Afterlife spend right after a logged Advance excepted: its replay stops that Advance early); a Soul past its log
   serves only an answer to the decision it stopped at (`engine.IsAnswer`), after `AdvanceForChoice`, as the replay
   does. Anything else replays, as before. GetLife, the list of Souls, shares and migrations always replay.
3. **Proof.** With `CLV_SOULCACHE_VERIFY=1` every hit is replayed too and compared (snapshot, the full LifeView, the
   played years); a difference panics. The slow RPC tests set it: 242 hits in the suite, all equal to their replay.
4. A deleted Soul is dropped. A changed log (migration, card annotation, ADR 0024) or version misses by its key.
   `cestlavie_soul_cache_total{result=hit|miss}` counts both.

## Consequences

- A player clicking through a Soul pays one replay after a server restart or after 32 other Souls were played, not
  one per click.
- Memory: up to 32 Souls in RAM.
- The cache trusts that a live Soul equals its replay, which the engine already promises (ADR 0001) and the verify
  mode checks in tests; a new request type must decide whether it ends at its log before it puts a Soul back.

## Considered options

- **Checkpoints per Life** (snapshot the engine at each rebirth, replay only the current Life): fast after a restart
  too, but needs a deep copy or serialisation of every engine structure and its random streams.
- **Leave it**: the replay cost grows with every Life a player lives.
