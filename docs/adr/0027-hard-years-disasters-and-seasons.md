# ADR 0027 — Hard years: sourced disasters and bad seasons by Territory

## Context

Floods, typhoons, droughts, famines and earthquakes reached a Life only as scattered history cards: nothing told a
farming household that this was a bad year, the year's income did not move, and no card could ask "is this a hard
year here?". The famine of 1944–1945 in northern Vietnam, the Volga famine or the Dust Bowl were text, not
conditions. The roadmap review of 2026-11-29 proposed "Disasters and seasons by Territory"; on 2026-11-30 the user
chose (grill round in the session): sourced historical disasters plus a yearly bad season drawn from each
Territory's hazard table; the year cuts a farming household's income on its own, opens its own cards, and pushes
migration through those cards; every Territory gets a first wave.

## Decision

1. **`content/disasters.yml`** holds the kinds (flood, typhoon, drought, famine, earthquake: a name, the share of a
   year's income a farming household loses, the share everyone else loses, and the two ledger lines), the seasons
   (per Territory, a chance per year for each kind, optionally within years) and the sourced disasters (id, kind,
   Territories, years, a Vietnamese name, optional losses and line, and a citation). Large Territories list only
   disasters felt across the country. Losses and chances are project estimates (`docs/data-sources.md`).
2. **One hard year per Territory-year at most.** When the money year opens (`openMoneyYear`), the engine takes the
   sourced disaster of the Territory of residence and year (the first listed if two overlap), else the bad season
   that one uniform draw lands on, the hazards that hold laid end to end in file order. The draw comes from its own
   stream (`disasterStream`) every year, whether or not it is used, so no other draw moves.
3. **The cut.** A household *farms* when it lives in the countryside and its earner has a farm job, or no job,
   pension or Office (a child, or an adult on the family plot). It loses `farm_loss` of the year's income, everyone
   else `town_loss` (often 0). The cut applies after the shared purse and the household income are set, so a
   spouse's pay and a child's household take it too. It does not change the income rank.
4. **One ledger line** (`disaster_<kind>`, a hard-toned system line): the sourced disaster's own line or the kind's
   farm or town line, titled with the disaster's name. A season that spares the town writes nothing in town.
5. **Cards read it.** `when` gains `disaster` (the kind, "" in a normal year), `disaster_event` (the sourced id) and
   `disaster_hit`, filled in the shared env (`setContextEnv`). Outcomes gain `residence: urban|rural`, which moves
   the Life within its Territory as the Spend rows already could (a farm job ends on the way to town). Migration
   is pushed through cards: leaving for town (`residence: urban`) or planning `abroad_scout`, not through a hidden
   multiplier on the route table.
6. Hard years are a Life mechanic only; the Afterlife does not read them.

## Consequences

- Golden replay and balance move: rural Lives lose some income in roughly one year in ten to fifteen in the
  hazard-prone Territories, and the sourced famines bite hard. `make balance-gates` must pass after the content wave.
- The hard year is the Life's own draw, not a shared one: two Lives in the same village and year can see different
  seasons. A sourced disaster is the same for everyone living there.
- Known limits: residence is "urban" or "rural" for the whole Territory, so a local disaster in a large Territory
  (Tangshan 1976, Hurricane Katrina 2005) cannot be placed and is left out; the famine of a year does not raise the
  death rate beyond the cause mix the world data already carries; a Life abroad meets its new Territory's hard
  years, never its homeland's.

## Considered options

- **Content only** (cards gated on `year in [...]`). Rejected by the user: no shared notion of a hard year, so no
  card could react to it and income would not move.
- **Disaster years in the generated world data** (`tools/worlddata`). Rejected: the list is hand-curated with a
  citation per row, not derived from a series, and `content/world/` is generated only.
- **A multiplier on the emigration routes in a disaster year.** Deferred: the route table (ADR 0016) has no odds
  hook, and leaving for town or planning the route from a card says the same thing in the player's own hands.
- **A higher death rate in famine years.** Not chosen by the user; the cause mix already carries famine deaths.
