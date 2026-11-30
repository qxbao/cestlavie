---
name: add-emigration-route
description: Add a new emigration route (tuyến di cư, a way abroad between two Territories) to C'est la vie — the row in content/routes.yml with its origins and years, the flow index, the abroad_route value, the arrival outcome in abroad_arrive, the first-year card, gate odds, reunion, and the tests that pin the route board. Use whenever the user wants people to be able to emigrate, study, marry or work somewhere new, a historical migration wave, or a route in the other direction, even if they only describe who went where and when.
---

# Add an emigration route

Routes come from a table (ADR 0016): the loader turns each row of `content/routes.yml` into a choice of the card `abroad_scout`, and the engine offers at most `offers` (4) open routes a year, drawn by `weight` × the flow index. The gates after it read the `abroad_route` fact, whose values are the route ids. A destination must be a Territory (a new country is `add-territory` first).

Read ADR 0016, `content/routes.yml` (its header and a route of the same kind) and the `abroad_arrive` card in `content/events/emigration.yml` first.

## 1. The route row (`content/routes.yml`, required)

- `id` (unique; becomes the `abroad_route` value), `to` (a Territory id, not a Country), `kind` (`work | education | marriage | resettlement`), `ages: [min, max]`, Vietnamese `label` (the choice) and `text` (the outcome); `needs` is the optional line under the choice (default: `needs[<kind>]` at the top of the file; the loader errors when neither exists).
- `from`: origins (a Country or a Territory id; a Country expands to all its Territories), each `[from]`, `[from, to]` or `{ years: [..], when: "…" }` — the years the route was really open to that origin, with the law or programme that opened and closed it. An origin may not be the destination. To open an existing route to a new origin, add one `<origin>: [year]` line under its `from:` (Japan and Korea did this for `uk_work`, `usa_work`, `study_*`).
- Optional: `weight` (relative to other routes of the pair, default 1), `when` (an extra condition, e.g. `wealth >= 35`), `then` (default `abroad_exit_check`; use `then: abroad_arrive` for an era that asked for no passport or visa, as `usa_early`).
- Put a short English source note in a comment above the row.

## 2. The flow (`flows:` in `content/routes.yml`, recommended)

`origin: { destination: { <first year>: <index 0–1> } }` (origin is a Country or a Territory id) for each pair with real migration; the latest span that has begun holds. The lookup takes the origin Territory row first, then its Country row, and the first row found wins for that destination. Without a row the pair weighs `floor` (rare). Add the source to `docs/data-sources.md` "Emigration routes".

## 3. Facts (`content/facts.yml`, required)

- `abroad_route` values: `{ id: <route id>, label: "Đang làm hồ sơ …" }` (the loader refuses a route that is not a value).
- A new destination: a `migrated` value `{ id: <territory>, label: "Đang sống ở …" }` and a `kin_abroad` value `{ id: <territory>, label: "Có người thân … " }`.

## 4. The arrival (`abroad_arrive` in `content/events/emigration.yml`, required)

One outcome per route: `weight: 1`, `text`, `effects`, `move_to: <territory>`, `facts: { set_values: { migrated: <territory>, status_abroad: worker | student | spouse | resident }, set: [studied_abroad] (study only), clear: [abroad_route] }`, `then: abroad_first_year_<territory>`, optionally `plan: { event: abroad_residence | abroad_naturalisation | abroad_study_end, in_years: N }` (check the planned card's text fits the era), and the discriminator `odds: [{ when: 'facts.abroad_route == "<id>"', mult: 1000000, why: "…" }]`. The loader refuses a route with no such odds line.

## 5. The first-year card (required for a new destination)

`abroad_first_year_<territory>` with `when: "false"`, `still: 'facts.migrated == "<territory>"'`, 2 choices, `status: draft`, `scene`. Put it in `content/events/emigration_life.yml` (or `emigration_arc_b.yml`): the test sandbox `server/internal/engine/kalpa_test.go` `futureSandbox` keeps only some event files, and a `then:` into any other file breaks it with "broken reference".

## 6. Gates, reunion, irregular (recommended)

- `abroad_exit_check` and `abroad_visa` odds lines name routes one by one; a new route gets only the generic odds until you add lines for its law (quotas, closures, a programme).
- Reunion: a destination needs its `kin_abroad` value, a reunion outcome in `abroad_arrive` (`facts.abroad_route == "reunion" && facts.kin_abroad == "<t>"`) and kin Moments in `content/moments/migrants.yml`; without the outcome a reunion picks a random arrival. The `reunion` choice of `abroad_scout` has its own `when` (closed years, such as `korea_north` after 1949).
- Irregular routes: the `irregular` choice of `abroad_scout` and the two irregular outcomes of `abroad_arrive` use Territory conditions; `abroad_third_country` in `emigration_arc_b.yml` lists destinations.
- The only way to the board is the spend row `explore_abroad` in `content/investment.yml`; its `when` gates only on age 16+, no `migrated`, no `abroad_route`, no `entry_bar`, so the route's own origins, years and ages decide.

## 7. Tests that pin the board

- `server/internal/engine/routes_test.go` lists the routes open to India around 2000 and expects at most `offers` of them.
- `server/internal/engine/emigration_test.go` expects `uk_work` on India's board in 1958; a new route from India in that era competes for the four places.
Adjust them only when the change is intended, and say why.

## 8. Check and hand over

1. `make content-lint` (or `cd tools && go run ./contentlint ../content`) — OK (it refuses a route without its fact value, arrival or `needs` line).
2. Proofread the Vietnamese (`label`, `text`, the arrival and first-year lines).
3. `make golden` (the board feeds the replay; read the diff), `make check`.
4. Count with `grep -n "to: <territory>" content/routes.yml` (the coverage report does not count the table).
5. One commit, English, "Tests: +N / −M", "Vietnamese text proofread"; `make balance-gates` after the wave.
