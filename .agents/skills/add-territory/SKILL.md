---
name: add-territory
description: Add a new country or Territory (quốc gia, lãnh thổ: France, Japan, Korea…) to C'est la vie end to end — world data through tools/worlddata, names, the six briefs and history waves, scenes and costumes, the landing picker and birth map, emigration routes to and from every Territory with real flows, hard years and rites, Afterlife rebirth options, help lines, the hard-coded Territory lists in tests, and docs. Use whenever the user wants a new country, region or Territory to be born in or to move to, even if they only name the country.
---

# Add a Territory

A Territory is a large unit: data, names, about 450 cards, scenes, routes and tests. Run it as a wave of tickets in the order of `docs/content-plan.md` "Standard units for one Territory" (T1–T11; this skill's T-numbers follow the work, so T1b, T1c, T10 and T11 differ from the plan's) and check the plan's gates first (G2 route table is done; G3 review backlog). Past waves to copy: Japan (`git log --grep="Japan T"`), Korea (two Territories, one Country: `git show --stat 37e81360 4f10ea01 8c68df29`). The ADR 0016 rule holds: a place is a destination only once it is a Territory with its own data.

Decide with the user before starting: the Territory id(s) (a split country such as Korea or Germany needs two, like the four Vietnamese ones), the Country id, the Polity timeline 1850–2150 (`world.yml` `to`, ADR 0026; sourced data ends at 2075 and `tools/worlddata` extrapolates the rest), `default_faith`, and how its main religion maps to the 9 Faith ids (`FaithIDs`, `server/content/world.go`; a new Faith is `add-faith-cosmology`, as Shinto was for Japan).

## T1. World data (required; generated, never hand-edit `content/world/<t>.yml`)

1. `content/world/world.yml`: the Country (`{id, name_vi}`) and the Territory (`id`, `country`, `name`, `name_vi`, `era_names` ascending after 1850, `default_faith` ≠ none, `branches` summing to 1, `polities` from 1850 to 2150 with no gap or overlap). Polity ids are global and cards read them (`polity == "x"`): never reuse one.
2. `tools/worlddata/build.go`: the country in the `countries` map (`{ISO3, gapminder geo}`); the key is the Country id (`nationOf`: the Territory id up to the first `_`), or the Territory id itself when the halves of a split country have their own series (`korea_north`, `korea_south`: `seriesKey` tries the Territory id, then the Country). The national keys below follow the same rule. The one-series split of Vietnam is hard-coded on `vietnam_` (`vietnam_split`).
3. `tools/worlddata/anchors.yml`: national `e0`, `u5` (before 1950), `gini`, `gdp_growth`; per Territory `faith` shares (every id of `FaithIDs`), `standing`, `urban_share` (≥ 2 anchors).
4. `tools/worlddata/economy.yml`: `currencies`, `currency_timelines[<t>]` from 1850 with each switch and rate and its `source`, `price_estimates` (continuous, 2010 = 100, 1850–2075), `employment_estimates[<country or territory>]` (sum 1); `nominal_income_anchors` optional (then `content/life.yml` `nominal_units_2010[<t>]` is required).
5. `tools/worlddata/death_causes.yml`: `timelines[<country or territory>]` from 1850, era `profiles` summing to 100, `maternal_per_100000_births` (same key), `shocks` (wars).
6. `content/world/sources.yml`: every source id the data cites. `docs/data-sources.md`: the Territory count, the currency source row, names row, known limits.
7. `make world-data` (needs network for `fetch`), commit the generated file.

## T1b. Life tables that list Territories

- `content/life.yml`: `assisted_dying.laws` (no entry = not allowed), `bankruptcy.laws`, `cost_discounts`, `remembrance.lines` (optional), `nominal_units_2010` if anchored.
- `content/material.yml`: a `territories` entry (required: "territory X has no entry") with `home_has` series, `stock_exchange`, `state_housing`.
- `content/offices.yml` (ADR 0017, required: contentlint refuses a Polity with a year that has no Office row): one row per new Polity, or per span of years where titles or term rules change, with its way up (`election`, `appointment`, `court`), a `politics` ladder and usually an `army` one, `men_only` for years closed to women, `coup: true` where coups happened, `follows: [old_polity]` when the new Polity kept the old one's Offices (a dominion becoming a republic), and `crossings` (a general standing for the top office). Colonial Polities get a lower ceiling for native Lives. Titles in Vietnamese, proofread; never a throne or a hereditary rank. History cards that name the holder of an Office (a head of government's assassination) get `office.id != "<id>"` in their `when`.
- `content/occupations.yml` `retirement:` rules by Polity (no rule = no pension); Occupations and `content/credentials.yml` entries whose `when` lists Territories.
- `content/investment.yml`: the loader requires bright and dark spend options in every Territory–year; check `business_bans` and rows with Territory lists.
- `content/pursuits.yml` Pursuits gated by Territory lists; `server/internal/engine/figures.go` `westernMarriage()` (the wife's surname rule) and `takeSurname(surname, territory)` (name order).
- Audit shared cards that list Territories and would skip the new one: `grep -rnE 'territory (==|in|startsWith|!=)|territories:' content`.

## T1c. Hard years and rites (ADR 0027, ADR 0029)

- `content/disasters.yml`: `seasons[<t>]` (hazard table; optional for the loader, but every Territory has one) and sourced `events` that list the Territory (large Territories list only nation-wide disasters); sources in `docs/data-sources.md` "Disasters and seasons".
- `content/rites.yml`: add the Territory to the `territories:` of each rite its custom keeps (a rite that does not list it never fires). `content/karma.yml` kinds are not tied to a Territory.

## T2. Names (required)

`content/names/<t>.yml`: `base: <territory>` or a full book (culture, source, ≥ 100 surnames, periods 1850–2150 without gaps (`compile` checks `world.yml` from/to), ≥ 150 given names per sex per period, variants). A new culture (Japanese order; Korea reuses it, `4f10ea01`) also needs the `compile()` and `DrawName` switches in `server/content/names.go` and the enum in `content/schema/names.schema.json`. Sources in `docs/data-sources.md` "Names".

## T3–T6. Briefs, history, defining events, place Moments

- `content/briefs/<t>/<period>.yml` for the six periods (`1850-1900 1900-1945 1945-1975 1975-2000 2000-2025 2025-2075`): sourced `facts[]` and history notes (`id: history-…`, `status: draft`). The sixth period stays `2025-2075`; its cards' `when` may reach past 2075 (the timeline ends 2150). Disputed events follow `docs/game-design.md` "Disputed events and defining events".
- History cards in `content/events/history_<t>*.yml` (waves as `_wave2`, `_w6`…), each with `brief: <t>/<period>`; 75–100 per period (matrix targets 100/90/60/50/50/100 = 450). A brief gates by the Territory of **Residence** (ADR 0007); when its cards are written for the people born there, give each brief file `natives: [<t>, …]` (India, the four Vietnamese Territories, the two Korean ones) so a foreigner living there draws only the major cards. Avoid an id that is a substring of another Territory id (the coverage tool matches file names).
- One `salience: major` + `once: true` card per period (shapes: `content/events/history_major_2000_2025.yml`, or one file per Territory, `history_korea_south_major.yml`); add the Territory to the 2025–2075 scenarios it touches in `content/future/scenarios.yml` and write its scenario cards (`scenario: <id>`, `salience: major`) as `content/events/future_<t>.yml`.
- About 20 place Moments in `content/moments/place_<t>.yml` (or one file per period, as `place_japan_1850.yml`) with `brief:`.
- All `status: draft`, `scene` tags, Vietnamese proofread; new proper names into `tools/polishcheck/main.go` `properNames`.
- The balance gate needs card overlap below 30% in every Territory × period bucket: thin periods fail it.

## T7. Emigration routes (required for the destination to be reachable)

Follow `add-emigration-route` for each pair with real flows, in both directions: routes into the new Territory from every existing Territory that sent people there, routes out of it, `flows` rows, a `migrated` value, a first-year card, and a `kin_abroad` value with its reunion outcome.

## T8. Scenes and the landing (required)

- `content/scene_vocab.yml` `settings[<t>]` (from ≤ 1850, `{from, setting, era, costume}`); a new setting or costume is first added to its `setting:` / `costumes:` list there, then drawn: a setting in `web/src/scene/atlas/settings.ts` (the `drawSetting` switch; see also `frontLine` and `settingsDrawn` in `web/src/scene/composeScene.ts`), a costume in `web/src/scene/atlas/figures.ts` (`costumes`, `childTops`, `territoryDye`; a new hat type in `Hat`; mortals are drawn in `atlas/people.ts`), plus the lists in `web/src/scene/composePortrait.test.ts` (costumes) and `web/src/scene/composeScene.test.ts` (settings), and the label in `web/src/i18n.ts` `settings`.
- `web/src/scene/atlas/territoryCostumes.ts` mirrors the settings table (fallback without a Picture).
- `web/src/landing/startOptions.ts` `countryIds` (Country ids) and `web/src/landing/strings.ts` `countries` / `territories`; `web/src/birth/BirthMap.tsx` `PLACES` (latitude, longitude).
- Browser-check at desktop and 375 px.

## T9. Afterlife and safety

- Rebirth `gate_options` with the Territory and its years in the Realms of every Cosmology its Faiths reach (`content/afterlife/realms*.yml`, `hells*.yml`, `hindu.yml`, `judaism.yml`, `shinto.yml`); `years` end at `last_birth` (a rebirth is a birth, the loader refuses later); keep 2–3 always-offered options per Realm. Check that Judgment covers `default_faith` and its `branches`.
- `content/helplines.yml` `territories[<t>]`, every entry `verified: false`; never invent a number.

## T10. Tests that hard-code the Territory list (required)

`server/internal/engine/scene_probe_test.go` `spTerritories` (and the count in its header, subtest name and `Fatalf`), `tools/afterlifeprobe/probe_test.go` (`len(ids) != 15`), `tools/contentpipelineprobe/probe_test.go` `territories` (and the count in its header), `tools/worlddata/nominal_income_probe_test.go` (re-pin the money fingerprint; add the country, or each Territory of a split country, to `writeIncomeBuildSources`), `tools/worlddata/economic_probe_test.go` (the currency-era rows of `CirculatingCurrency` and the reform rows, for the new currency switches). Optional: `underworld_probe_test.go` `uwTerritories`.

## T11. Docs, checks, hand-over

1. Docs: the country and Territory counts (now 11 and 15; buckets = Territories × 6) in `README.md` (stat tile, with the route count), `docs/roadmap.md`, `docs/game-design.md` (the "MVP:" line), `docs/data-sources.md` (first paragraph); unit status in `docs/content-plan.md`; `docs/reference/1in8b-deviations.md` if the picker changes.
2. `make content-lint`, `make golden` (read the diff), `make check`, `make content-coverage` (the matrix row and the major cells), `make balance-gates` after the wave.
3. One commit per unit (T1, T2, … each its own), English, "Tests: +N / −M", "Vietnamese text proofread".
