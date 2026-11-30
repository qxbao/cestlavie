---
name: add-territory
description: Add a new country or Territory (quốc gia, lãnh thổ: France, Japan, Korea…) to C'est la vie end to end — world data through tools/worlddata, names, the six briefs and history waves, scenes and costumes, the landing picker, emigration routes to and from every Territory with real flows, Afterlife rebirth options, help lines, the hard-coded Territory lists in tests, and docs. Use whenever the user wants a new country, region or Territory to be born in or to move to, even if they only name the country.
---

# Add a Territory

A Territory is a large unit: data, names, about 450 cards, scenes, routes and tests. Run it as a wave of tickets in the order of `docs/content-plan.md` "Standard units for one Territory" (T1–T11) and check the plan's gates first (G2 route table is done; G3 review backlog). The ADR 0016 rule holds: a place is a destination only once it is a Territory with its own data.

Decide with the user before starting: the Territory id(s) (a split country such as Korea or Germany needs two, like the four Vietnamese ones), the Country id, the Polity timeline 1850–2075, `default_faith`, and how its main religion maps to the 8 Faith ids (a new Faith is `add-faith-cosmology`).

## T1. World data (required; generated, never hand-edit `content/world/<t>.yml`)

1. `content/world/world.yml`: the Country (`{id, name_vi}`) and the Territory (`id`, `country`, `name`, `name_vi`, `era_names` ascending after 1850, `default_faith` ≠ none, `branches` summing to 1, `polities` from 1850 to 2075 with no gap or overlap). Polity ids are global and cards read them (`polity == "x"`): never reuse one.
2. `tools/worlddata/build.go`: the country in the `countries` map (`{ISO3, gapminder geo}`); the key must equal the Territory id prefix before the first `_` (`nationOf`) and the national keys below. A split country needs its own split logic (the Vietnam one is hard-coded on `vietnam_`).
3. `tools/worlddata/anchors.yml`: national `e0`, `u5` (before 1950), `gini`, `gdp_growth`; per Territory `faith` shares, `standing`, `urban_share` (≥ 2 anchors).
4. `tools/worlddata/economy.yml`: `currencies`, `currency_timelines[<t>]` from 1850 with each switch and rate and its `source`, `price_estimates` (continuous, 2010 = 100, 1850–2075), `employment_estimates[<country>]` (sum 1); `nominal_income_anchors` optional (then `content/life.yml` `nominal_units_2010[<t>]` is required).
5. `tools/worlddata/death_causes.yml`: `timelines[<country>]` from 1850, era `profiles` summing to 100, `maternal_per_100000_births`, `shocks` (wars).
6. `content/world/sources.yml`: every source id the data cites. `docs/data-sources.md`: the Territory count, the currency source row, names row, known limits.
7. `make world-data` (needs network for `fetch`), commit the generated file.

## T1b. Life tables that list Territories

- `content/life.yml`: `assisted_dying.laws` (no entry = not allowed), `bankruptcy.laws`, `cost_discounts`, `remembrance.lines` (optional), `nominal_units_2010` if anchored.
- `content/material.yml`: a `territories` entry (required: "territory X has no entry") with `home_has` series, `stock_exchange`, `state_housing`.
- `content/offices.yml` (ADR 0017, required: contentlint refuses a Polity with a year that has no Office row): one row per new Polity, or per span of years where titles or term rules change, with its way up (`election`, `appointment`, `court`), a `politics` ladder and usually an `army` one, `men_only` for years closed to women, `coup: true` where coups happened, `follows: [old_polity]` when the new Polity kept the old one's Offices (a dominion becoming a republic), and `crossings` (a general standing for the top office). Colonial Polities get a lower ceiling for native Lives. Titles in Vietnamese, proofread; never a throne or a hereditary rank. History cards that name the holder of an Office (a head of government's assassination) get `office.id != "<id>"` in their `when`.
- `content/occupations.yml` `retirement:` rules by Polity (no rule = no pension); Occupations and `content/credentials.yml` entries whose `when` lists Territories.
- `content/investment.yml`: the loader requires bright and dark spend options in every Territory–year; check `business_bans` and rows with Territory lists.
- `content/pursuits.yml` Pursuits gated by Territory lists; `server/internal/engine/figures.go` `westernMarriage()` (uk/usa surname rule).
- Audit shared cards that list Territories and would skip the new one: `grep -rnE 'territory (==|in|startsWith|!=)|territories:' content`.

## T2. Names (required)

`content/names/<t>.yml`: `base: <territory>` or a full book (culture, source, ≥ 100 surnames, periods 1850–2075 without gaps, ≥ 150 given names per sex per period, variants). A new culture (Japanese order, a new script) also needs the `compile()` and `DrawName` switches in `server/content/names.go` and the enum in `content/schema/names.schema.json`. Sources in `docs/data-sources.md` "Names".

## T3–T6. Briefs, history, defining events, place Moments

- `content/briefs/<t>/<period>.yml` for the six periods (`1850-1900 1900-1945 1945-1975 1975-2000 2000-2025 2025-2075`): sourced `facts[]` and history notes (`id: history-…`, `status: draft`). Disputed events follow `docs/game-design.md` "Disputed events and defining events".
- History cards in `content/events/history_<t>*.yml`, each with `brief: <t>/<period>`; 75–100 per period (matrix targets 100/90/60/50/50/100 = 450). A brief gates by the Territory of **Residence** (ADR 0007); when its cards are written for the people born there, give each brief file `natives: [<t>, …]` (India, the four Vietnamese Territories) so a foreigner living there draws only the major cards. Avoid an id that is a substring of another Territory id (the coverage tool matches file names).
- One `salience: major` + `once: true` card per period (shape: `content/events/history_major_2000_2025.yml`); add the Territory to the 2025–2075 scenarios it touches in `content/future/scenarios.yml`.
- About 20 place Moments in `content/moments/place_<t>.yml` with `brief:`.
- All `status: draft`, `scene` tags, Vietnamese proofread; new proper names into `tools/polishcheck/main.go` `properNames`.
- The balance gate needs card overlap below 30% in every Territory × period bucket: thin periods fail it.

## T7. Emigration routes (required for the destination to be reachable)

Follow `add-emigration-route` for each pair with real flows, in both directions: routes into the new Territory from every existing Territory that sent people there, routes out of it, `flows` rows, a `migrated` value, a first-year card, and a `kin_abroad` value with its reunion outcome.

## T8. Scenes and the landing (required)

- `content/scene_vocab.yml` `settings[<t>]` (from ≤ 1850, `{from, setting, era, costume}`); a new setting or costume needs its tag, a drawing in `web/src/scene/atlas/diorama.ts` / `people.ts` (`patterns`, `costumeDetails`), the list in `web/src/scene/composePortrait.test.ts`, and a label in `web/src/i18n.ts`.
- `web/src/scene/atlas/territoryCostumes.ts` mirrors the settings table (fallback without a Picture).
- `web/src/landing/startOptions.ts` `countryIds` and `web/src/landing/strings.ts` countries/territories.
- Browser-check at desktop and 375 px.

## T9. Afterlife and safety

- Rebirth `gate_options` with the Territory and its years in the Realms of every Cosmology its Faiths reach (`content/afterlife/realms*.yml`, `hells*.yml`, `judaism.yml`); keep 2–3 always-offered options per Realm. Check that Judgment covers `default_faith` and its `branches`.
- `content/helplines.yml` `territories[<t>]`, every entry `verified: false`; never invent a number.

## T10. Tests that hard-code the Territory list (required)

`server/internal/engine/scene_probe_test.go` `spTerritories` (and its count), `tools/afterlifeprobe/probe_test.go` (`len(ids) != 9`), `tools/contentpipelineprobe/probe_test.go` `territories`, `tools/worlddata/nominal_income_probe_test.go` (re-pin the money fingerprint; add the country to `writeIncomeBuildSources`), `tools/worlddata/economic_probe_test.go` `currencyEras`. Optional: `underworld_probe_test.go` `uwTerritories`, `soul_test.go`, `calibration_slow_test.go`.

## T11. Docs, checks, hand-over

1. Docs: the "6 countries / 9 Territories" counts in `docs/roadmap.md`, `docs/game-design.md` (54 buckets), `docs/data-sources.md`; unit status in `docs/content-plan.md`; `docs/reference/1in8b-deviations.md` if the picker changes.
2. `make content-lint`, `make golden` (read the diff), `make check`, `make content-coverage` (the matrix row and the major cells), `make balance-gates` after the wave.
3. One commit per unit (T1, T2, … each its own), English, "Tests: +N / −M", "Vietnamese text proofread".
