# ADR 0031 — World Line Shift: a powerful Life bends its Soul's future

## Context

Each Soul draws a fixed World Line in a Kalpa (`DrawWorldLine(soulSeed, kalpa)`): every authored scenario of
2025–2075 (`content/future/scenarios.yml`) either happens or not. No new Life is born after the present (ADR 0026),
so every Life of a Soul lives through the same 2025–2075 again. `docs/game-design.md` said "In MVP the player cannot
change the World Line"; the roadmap kept "Player influence on the World Line" as After MVP item 4, and ADR 0017 ("The
world does not bend, yet") made Offices its first hook but left the rule to its own ADR.

On 2026-12-01 the user settled the rules in a grill round (two rounds, every recommended answer accepted).

## Decision

1. **A Shift, not a redraw.** A World Line Shift turns one scenario off (`avert`) or on (`provoke`) in one Territory
   from one year on. Ending a running scenario early and averting one that has not begun are the same `avert`: off
   from that year. `provoke` turns it on from that year to the end of the scenario's own window (from the window's
   start when acted before it; nothing when acted after it), whether or not the World Line drew it, and even in a
   Territory it does not list. The draw is never redone: the other scenarios stay as they were.
2. **The Territory the Life lives in.** A head of a Polity bends their own country only: the Shift applies to the
   Territory the Life lives in that year. A scenario of every Territory (a pandemic) can be kept out of one.
3. **Written by content.** A Life-card outcome takes `world: {avert: <scenario>}` or `world: {provoke: <scenario>}`
   (Afterlife cards cannot). Who is powerful enough is the card's `when` (`office.top`, a Pursuit, an Occupation
   rank), and the price and the failure are its choices and outcomes, like any card (ADR 0003). The first content
   wave writes deliberate, costly choices only.
4. **From its year, for the Soul, until the Kalpa turns.** The Shift bends the rest of the Life (economy, mortality,
   war deaths, scenario cards) and every later Life of the Soul at the same calendar years: a Life born before the
   Shift's year lives the scenario up to it. A later Shift of the same scenario and Territory overrides an earlier
   one, by the order they were made. A Kalpa crossing draws a new World Line and leaves the Shifts behind.
5. **Judged.** The hook records the Deed `avert_catastrophe` or `provoke_catastrophe`. Judgment counts the first with
   the good Deeds (charity, devotion, service) and the second with the dark ones (theft, bribery, violence, fraud)
   in every Faith's rules.
6. **Replay and old saves.** Nothing new is drawn: a Shift is a function of the choice log, and the Soul carries the
   Shifts into the next Life (`Mods.Shifts`, engine `worldline.go`), so `ReplaySoul` rebuilds them. A Shift of a
   scenario no longer in the content is dropped when a Soul replays on newer content (ADR 0018); the loader and
   contentlint refuse a hook naming an unknown scenario.
7. **What the player sees.** The outcome's line in the year, and in the Chronicle's "Thế tuyến đã sống qua" a mark on
   each shifted scenario (where and when). No separate panel and no notice to a later Life.

## Addendum (2026-12-01, first content wave): boons and reading the World Line

- **Boons.** A scenario the world is better for carries `boon: true` (`clean_energy_boom`, `machine_abundance`,
  `medical_breakthrough`). Provoking a boon records the Deed `service` instead of `provoke_catastrophe`, and averting
  one records no Deed: without it, the first wave's researcher who brings a medical breakthrough would have been
  judged with the thieves.
- **`world_now.<id>` and `world_ahead.<id>`** in every `when`: the scenario bends the Life's Territory this year, or
  will in a later year of its window, Shifts included. A card offers a Shift only when it changes something (no free
  `avert_catastrophe` for averting a war the World Line never drew); the head of a Polity hears of a coming war through
  intelligence reports, which is the fiction of `world_ahead`.

## Consequences

- The Soul's World Line is now "drawn scenarios + Shifts"; `Soul.WorldLine()` still lists the draw, and
  `Life.Scenarios()` lists what bent the Life's Territories while it lived there, Shifts included.
- The lineage simulated during the Afterlife (ADR 0019) lives under the Shifts of the Life that died.
- Out of scope: a coup or an election that changes the Polity (ADR 0017 keeps it deferred), Shifts made by an
  Afterlife Role through a crossing, and Shifts that reach other Souls of the account or other players.
- Known limit: a Shift is all or nothing; softening a scenario (scaling its modifiers) is left for later.

## Considered options

- **Change the scenario's probability and redraw.** Rejected: one redraw moves every later scenario of the draw,
  so ending a war could start a pandemic, with no cause the player can see.
- **Shift the whole world.** Rejected: one Life ending a pandemic for every country is out of scale.
- **An engine rule** (top Office plus a Legacy threshold shifts on its own). Rejected: content decides who may act,
  at what price, with which failure, as for every other hook.
- **Apply only to later Lives.** Rejected: engine already reads the World Line year by year, and seeing the change
  in the Life that made it is half the point.
