# Content plan

What to build next in `content/`, ranked down to units of work. A unit is one reviewable change. Its size is S (an
afternoon, one commit), M (one Bint ticket) or L (several tickets, to be split when it starts). Every unit lands as
`status: draft` content and goes through the review pipeline (`docs/workflow.md`).

Skills: each kind of unit below has a checklist skill (`docs/workflow.md`, "Adding a new unit"); the section headers
name it. Measure progress with `content-coverage` and polish with `vi-voice-polish`.

Sources: the coverage report `docs/reports/content-coverage-2026-11-28.html` (6,720 cards, 92.5% of the final target),
counts taken on main `d38aab7d` (2026-11-29), `docs/roadmap.md` (known limits) and the `when` environment of the engine
(`server/content/*.go`, `expr:` tags). Update this file whenever a unit lands or the ranking changes.

## How units are ranked

Each unit is scored 1–3 on four axes. The rank is the sum, with ties broken by the lower cost.

- **Impact**: how many Lives or Souls meet the change, and how much it changes what they meet.
- **Reuse**: how much existing content, data or engine work it unlocks (an unreachable Realm with 300 cards scores 3).
- **Cost**: 3 = S, 2 = M, 1 = L.
- **Risk**: 3 = no balance or golden-replay effect beyond a re-pin, 1 = touches a slow gate or needs a design decision.

Gates that block whole tiers:

- **G1 Afterlife card ratio.** The slow balance gate fails (the Afterlife holds 1.4–1.5× a Life's cards against the
  1.35 limit, roadmap "Balance"). Fix it (an `afterlife_event_chance` or sparser quest steps) before Tier 3 adds Cosmologies.
  **Passed 2026-11-29**: the gate now counts drawn cards only (quest-line steps reported apart), 0.67× against the 0.65 floor.
- **G2 Migration route matrix** (unit M1). It must land before any new Territory (Tier 3). **Passed 2026-11-29** (ADR 0016, `content/routes.yml`).
- **G3 Review backlog.** 690 draft cards and 232 draft history notes. A wave that adds more than ~300 drafts should
  wait until the backlog is under ~300. **2026-11-30**: every card is reviewed but the nine draft last-illness cards (`kin_illness.yml`).

## Tier 0: quick wins (branch `content/quick-wins`)

| Rank | Unit | Score (I/R/C/Risk) | Size | Status |
|---|---|---|---|---|
| 0.1 | A1 Norse entry routes | 2/3/3/3 = 11 | S | done (draft) |
| 0.2 | A2 Christian circles 1, 2 and 4 reachable | 2/3/3/2 = 10 | S | done (draft) |
| 0.3 | A3 Thin Judaism Cosmology | 2/2/2/2 = 8 | M | done (draft) |

**A1 Norse entry routes.** The Norse Cosmology holds 300 cards and two Role ladders, but the only way in was
`conversion_asatru` (weight 1.5, UK/USA/Russia, once). Three new Conversion cards in `content/events/faith_norse.yml`:
`conversion_asatru_reenactment` (UK/USA from 1975), `conversion_asatru_sagas` (UK/USA/Russia from 1900; the
conversion choice only from 1972 in the UK/USA) and `conversion_asatru_midwinter` (UK/USA from 1990). Each converts
on one outcome only. Dates follow the real revival (the Ásatrú Fellowship of Iceland 1973, the Odinic Rite 1973, the
Asatru Free Assembly 1972, The Troth 1987). Done when: the Norse sample in the after-death balance run is large
enough to judge (owner of that gate: the balance tuning task).

**A2 Christian circles.** Circles 1, 2 and 4 were never reached (circles 1 and 2 had no Judgment rule). New rules in
`content/afterlife/judgment_west.yml` for Catholics and Protestants:
- circle 4 (hoarders and squanderers): `deeds.gambling >= 3`. The Deed existed (recorded by the gambling Spend) but
  no rule read it.
- circle 2 (carried off by desire): a new neutral Deed `infidelity` (`content/life.yml`), recorded when the Life
  chooses to keep a hidden affair going (`love_affair_cost` in `content/events/love_family_ext.yml`).
- circle 1 (threshold of Hell, no torment): a Protestant Life with no heavy sins and Devotion below 15. Catholics
  keep Purgatory there, since a baptized Catholic is not among Dante's virtuous unbelievers.

The heaviest sinners (nine or more dark Deeds) are now judged into circle 9 before circles 7 and 8.

Done when: `TestAfterlifeIsReachable` sees every circle through Judgment, not only through seeking Souls. Status on
2026-11-29: Judgment sends 24 of 6,000 Souls to circle 1 and 1 to circle 4. Circles 2 and 9 still depend on seeking
Souls. On main each was reached by 1 seeker of 67 (luck), and the three new Realms reshuffle the seekers' targets
(`realms[(i/2)%len(realms)]` in `server/balance/afterlife.go`), so both read 0 on this branch. Fix in the simulator:
give seekers a target in the Cosmology they were judged into. Also record `infidelity` on the first "keep" choice of
`love_affair` (`content/events/love_family.yml`) so simulated Lives reach circle 2 through Judgment.

**A3 Thin Judaism Cosmology.** Jewish Lives (Russia, the UK, the USA) were judged by the folk rules into the
Underworld – Six Paths, so they met Meng Po. `content/afterlife/judaism.yml` adds the Cosmology `judaism` with three
Realms: Gehinnom (cleansing, never final), Gan Eden and Sheol. It has its own Judgment and no Afterlife Money. The
web maps the Realms to lighting families and names the Cosmology in `web/src/i18n.ts`. Cards:
`content/events/afterlife_judaism.yml` (30 events) and `content/moments/afterlife_judaism.yml` (60 Moments). Left for
later: a Role ladder (unit R3), mortal-world crossings and a coverage target above 90.

## Tier 1: underused engine features (no new data, high reuse)

Skills: `add-fact-arc` for arcs (F2, F3), `add-engine-feature` when the engine must change.

The engine already reads these values in `when`, but almost no card uses them.

| Rank | Unit | Score | Size | What |
|---|---|---|---|---|
| 1.1 | F1 Temperament cards | 3/3/2/3 = 11 | M | **Note 2026-11-29**: until commit "engine: every condition reads the context values" these odds and choices never fired, because `temperament` was filled only for the stat adaptation. **Done (draft, 2026-11-29)**: 73 Temperament `odds` lines on existing outcomes (0.7–1.4, about even helpful and harmful per Temperament, none on the dark-path files) and 20 cards in `content/events/temperament.yml` with a choice only one Temperament sees. Was: `temperament` is read by 0 cards, only by the Happiness baseline in `life.yml`. Add `odds` on 60–80 existing choices (e.g. impetuous → fights, cautious → declines risky offers) and 20 new cards whose choices are gated on Temperament. This is the cheapest way to make two Lives differ. |
| 1.2 | F2 Prison arc | 3/3/2/2 = 10 | M | **Done (draft, 2026-11-29; ADR 0015)**: the outcomes of `prison_life` (the end of the `arrest` card) now set `in_prison` and plan `prison_release` in 1, 3 or 5 years; `content/events/prison.yml` (trial, release, parole, 12 prison cards, 4 after release) and 25 Moments. The old flat penalties of `prison_life` stay and now come on top of the years inside: retune at the balance pass. Was: `in_prison` is read and set by 0 cards. Dark paths (gang 30, con 30, corrupt 30, trafficker 30 cards) end in arrest text with no sentence. Add facts for a sentence and its length, a planned release card, and 25 Moments in prison. Needs a design note: Occupation, household and income while in prison. |
| 1.3 | F3 Service arc | 2/3/2/2 = 9 | M | **Done (draft, 2026-11-29; ADR 0015)**: `content/events/service.yml` (call-ups as major cards for the USSR, Russia before and after 2008, the DRV, the SRV, the RVN, the USA 1940–73 and the UK 1939–60, a DRV women volunteers card, discharge, 13 service cards with war fronts, 4 after discharge) and 20 Moments. A US call-up reaches every eligible man although the draft took only part of them: check at review. Was: `in_service` is read by 0 cards. Conscription per Polity and era (USSR, PRC, DRV, RVN, USA draft 1940–73, UK National Service 1949–60), barracks Moments, the return home. Reuses the military Pursuit. |
| 1.4 | F4 World Line unrest | 2/3/3/3 = 11 | S | **Done (draft, 2026-11-29)**: 51 bad outcomes of scenario cards and the 12 major cards read `unrest` in `odds`. Was: scenarios set `unrest`, which 0 cards read. Add `odds` and `when` on the 144 scenario cards and one `salience: major` card per scenario (see C2). |
| 1.5 | F5 Economic context | 2/2/3/3 = 10 | S | **Note 2026-11-29**: until the same commit `recession`, `state_jobs` and `work_years` were filled only for the job search, so these odds never fired. **Done (draft, 2026-11-29)**: 43 `odds` lines on 35 outcomes in business, business_arc_b, work_arc_b, career_services and career_trades (recession 27, gini 7, work_years 5, state_jobs 4). `debt.yml` has no outcomes (the Money engine offers loans) and `career_moves.yml` single-outcome cards need an event-level change. Was: `recession`, `gini`, `state_jobs` and `work_years` are read only by job search. Add `odds` on business, debt and work cards (layoffs, a loan refused in a recession). |
| 1.6 | F6 Haunting and Veneration | 2/2/2/3 = 9 | M | **Done (draft, 2026-11-29)**: 20 haunting and 10 Veneration Afterlife Moments (`content/moments/afterlife_haunt_w2.yml`, `afterlife_veneration_w2.yml`); the watching scene itself is engine code, so per-haunt choices would need `add-engine-feature`. Was: `haunt` has 5 cards against 35 for `bless`, and Veneration has 1. Add 20 haunt and 10 Veneration cards per Cosmology family (Underworld, Christianity). |
| 1.7 | F7 Kalpa and familiar Souls | 1/3/3/3 = 10 | S | **Done (draft, 2026-11-29)**: 15 Moments in `content/moments/kalpa.yml` (`kalpa > 1`: the counter is 1 in the first Kalpa) and 10 cards in `content/events/familiar_w2.yml`. Was: `kalpa` is read by 6 cards and `familiar` by 9. Add 15 Moments for a Kalpa-crosser and 10 cards for meeting a familiar Soul. |
| 1.8 | F8 Secondary Pursuit | 1/2/3/3 = 9 | S | **Done (draft, 2026-11-29)**: `content/events/secondary_pursuit.yml`, one card per Pursuit. Was: `secondary` is read by 2 cards. Add 16 interlude cards, one per Pursuit, that read the secondary Pursuit. |
| 1.9 | F9 Banks and markets | 1/2/3/3 = 9 | S | **Done (draft, 2026-11-29)**: `content/events/banks_markets.yml`, 12 cards (1929, 1930–33 runs, Sberkassa, 1998, 2007–09, shares, pensions, microloans, gold). Was: `stock_market` is read by 1 card and `bank` by 2. Add 12 cards: a bank run (1929, 1997, 2008), the first account, shares bought on a tip. |
| 1.10 | F10 Scene tags | 1/1/3/3 = 8 | S | **Done (2026-11-29)**: 66 cards tagged (winter 21, rifle 30, gambling_table 8, autumn 6, snow 1) where their text shows it; autumn and gambling stay short because few texts show them. Was: Autumn is on 18 cards and winter on 12, rifle on 13 and gambling table on 10. The `old`/`modern` tags are used by 0 cards (the era is derived). Tag pass on existing cards only, no new text. |

## Tier 2: gaps in the coverage matrix

| Rank | Unit | Score | Size | What |
|---|---|---|---|---|
| 2.1 | C1 Defining events 1850–2000 | 3/2/2/3 = 10 | M | **Done (draft, 2026-11-29)**: `content/events/history_major_1850_2000.yml`, the 11 cells still empty (call-up cards had filled the others): Taiping, China 1979 reform, US Civil War, 1981–82 recession, UK 1870 Education Act, miners' strike, 1861 emancipation, Virgin Lands, 1857, Bengal 1943, the Emergency. Every Territory × period now has a defining event. Was: 19 empty cells before 2000. One `salience: major` card per cell, chosen by impact and by who lived through it: China 1850 (Taiping), 1975 (Reform and Opening); USA 1850 (Civil War), 1945 (Civil Rights or Vietnam draft), 1975 (1980s farm crisis or the AIDS crisis); UK 1850 (the Irish famine exodus), 1945 (NHS and demobilisation), 1975 (the miners' strike); Russia 1850 (Emancipation 1861), 1945 (Khrushchev Thaw or deportation returns); India 1850 (1857 rebellion), 1900 (1943 Bengal famine), 1975 (the Emergency). |
| 2.2 | C2 Defining events 2000–2075 | 2/3/3/3 = 11 | S | **2025–2075 done (draft, 2026-11-29)**: `content/events/future_major.yml`, one major card per scenario; all nine 2025–2075 cells filled, empty major cells 31 → 22 (the coverage tool now counts `all`-Territory scenarios in every row). 2000–2025 done too: `content/events/history_major_2000_2025.yml`, one card per Territory from its brief (Typhoon Yagi 2024, the 2016 fish deaths, Đà Nẵng July 2020, the 2021 Hồ Chí Minh City lockdown, China WTO 2002–06, the 2008 recession, the UK 2020 lockdown, the 2014–15 ruble fall, India's 2020 lockdown). Was: 18 empty cells. For 2025–2075, write the major cards per World Line scenario rather than per Territory: one card per scenario, written for each Territory it touches, fills nine cells at once. For 2000–2025: 2008 crash (USA, UK), COVID-19 (all), WTO entry in 2007 (Vietnam), 2014 (Russia). |
| 2.3 | C3 Love and family | 2/1/3/3 = 9 | S | **Done (draft, 2026-11-29)**: a cohabiting partner can be the other parent (engine), `fact_age.<fact>` is readable in card conditions (years married), and `love_family_w3` adds 14 cards and 12 Moments (children of cohabiting couples, marrying after a child, the first years and the ten-year mark of a marriage, Temperament in quarrels). Matchmaking (2026-11-29, draft): the arranged era ends per Territory and residence instead of at one cliff year (Vietnam 1960, rural 1975; China 1950, rural 1955; Russia 1917; India's arranged cards in every year), both arranged cards reach every arranged Territory, and `love_family_match` adds introductions (xem mắt, the work unit, the park marriage market, the matrimonial column and website) and the family's say over a self-found partner (India's objection, the UK/US consent before 1914), with `facts.introduced_match`; sourced facts in the briefs. Was: 175/200. Children for cohabiting partners (needs the child hook to accept a partner), a marriage-length fact for early divorce risk. |
| 2.4 | C4 Islam Afterlife fill | 2/2/2/3 = 9 | M | **Done (draft, 2026-11-29)**: `afterlife_islam_w4` — 22 events and 30 Moments. Was: 250/300, and Realm presence is short by 76 cards. Life between Realm moves and rank changes. |
| 2.5 | C5 Milestones and late choices | 1/1/3/3 = 8 | S | **Done (draft, 2026-11-29)**: 20 milestone Moments and 6 Moments around assisted dying (`content/moments/milestones.yml`, `assisted_dying.yml`). Was: Milestones 5/30, assisted dying 1/12. |
| 2.6 | C6 Work Moments | 1/1/3/3 = 8 | S | **Done (draft, 2026-11-29)**: `content/moments/career_everyday.yml`, 14 Moments. Was: 14 Moments at the workplace, gated on Occupation and `occupation_years`. |

## Tier 3: migration and new Territories

### M1 Migration route matrix (gate G2) — L

Skill for each new route: `add-emigration-route`.

**Status 2026-11-29: M1a and M1b done (ADR 0016).** The table is authored content, `content/routes.yml`, not a
generated file: it holds the 12 routes that were card choices (same years, checked by script) plus two new ones
(America before 1924, missionaries in China), and a sourced `flows` index. The engine draws at most four routes a
year by flow. M1c is not needed in the planned form: the route ids stayed the values of `abroad_route`, so no gate
card changed. M1d is dropped: a destination becomes reachable only once it is a Territory (user decision). Next:
routes out of Britain and America to the rest of the world before 1945, and reverse routes into Vietnam, India and
Russia, each with its arrival outcome. **Done 2026-11-29**: eight more routes (British service in India, the treaty ports, Indian students in Britain and Chinese scholarship students in America before 1950, Chinese and Indian traders in Cochinchina, English teachers in Vietnam from 2000, Chinese traders in the Russian Far East from 1992) and first-year cards for India and southern Vietnam. A foreigner living in India or Vietnam draws only the major history cards there: the briefs list their `natives` (ADR 0007 addendum, 2026-11-30).

Today each destination is a hand-written value of `abroad_route` (`content/facts.yml`: USSR, Russia, UK, USA, China,
plus study, marriage and reunion routes). With N Territories, routes grow as N², so a new country cannot be added
card by card. The rule for every new Territory:

1. Routes exist in both directions between the new Territory and **every** existing Territory where real flows
   existed in that period. Their weights come from a sourced table, not from guesses.
2. Pairs with no real flow get only the generic routes (reunion, irregular), at a low weight.
3. The departure and arrival arcs stay generic, so a new destination costs data plus a few local arrival cards, not a
   full arc.

Units:

| Unit | Size | What |
|---|---|---|
| M1a | M | `tools/worlddata/migration.yml` lists origin × destination × period × kind (work, study, marriage, refugee, irregular) with a rough flow index. Sources: UN DESA International Migrant Stock (1990–2020), the Census/ONS/Rosstat foreign-born tables, historical estimates for 1850–1990 per pair. The generator writes the table into `content/world/`. |
| M1b | M | Engine: a route is (destination, kind). `abroad_route` becomes a value fact built from the table, and the emigration cards read `facts.abroad_route_kind` and `facts.abroad_dest` instead of one id per country. ADR needed. Re-pin the golden replay. |
| M1c | M | Rewrite the 29 `abroad_route` cards and 120 emigration cards to read kind and destination. Keep the special routes (USSR contract labour, Orderly Departure) as named routes. |
| M1d | S | Missing destinations for Vietnamese Lives that already exist in data: Japan, Korea, Taiwan, Germany, France, Australia, Czechia. Until those Territories exist, each is an "abroad, no Territory" destination: the Life stays on its home Territory's tables and draws arrival cards for that destination. |

### Territories, ranked

Skill: `add-territory` (it runs the T1–T11 template below and calls `add-emigration-route`).

Score: link to existing content (L), richness of 1850–2075 history (H), demographic data quality (D), interest for
Vietnamese players (V), each 1–3. Cost is the same for all (one L wave each, below), so it is not scored.

| Rank | Territory | L | H | D | V | Total | Why |
|---|---|---|---|---|---|---|---|
| 1 | France (**done as draft, 2026-11-29**, branch `content/france`: T1–T10; T11 balance gates pending) | 3 | 3 | 3 | 3 | 12 | French Indochina Polities already exist; "Pháp" appears ~116 times in cards; the Christian Cosmology is full (400/400); Vietnamese diaspora; Algeria links to Islam. HMD from 1816. |
| 2 | Japan (**done as draft, 2026-11-30**, branch `content/japan`: T1–T10 plus the school ladder; balance gates in T11) | 3 | 3 | 3 | 3 | 12 | Đông Du (1905–09), the 1940–45 occupation of Indochina and the 1945 famine (already in Vietnam cards), war with China, US occupation, today's trainee route. The Underworld fits (Enma, the Sanzu river, Datsue-ba). Ranked below France only because Shinto needs a Faith decision (R5). |
| 3 | Norway (**integrated**, T1–T10, T11 coverage and variety verified) | 3 | 2 | 3 | 1 | 9 | Four Polities, Lutheran Judgment, Ásatrú births from 1996 and a Bifrost Conversion. Six briefs, 600 history cards with six defining events, and 22 place Moments. Fifteen new migration routes include the 1850–1920 American crossing and the 1975–1995 Vietnamese resettlement. |
| 4 | Korea (two Territories, split 1945/48, playable on main) | 3 | 3 | 1 | 3 | 10 | Japanese rule, the Korean War (USA, China), Korean troops in South Vietnam, EPS labour and marriage migration today. Large Protestant share plus Buddhism and shamanism. Weak data before the 1950s: HMD only from 2003, so the series need reconstructions. Ranked 4th despite its score because of D. |
| 5 | Indonesia (playable on main, draft) | 2 | 3 | 2 | 1 | 8 | The largest Muslim population in the game and Bali's Hindu tradition. Wayang shadow theatre, Dutch rule, the 1945 revolution, 1965 and Reformasi. |
| 6 | Germany (two playable Territories, content review complete) | 2 | 3 | 3 | 2 | 10 | Vietnamese contract workers in the GDR, refugee resettlement in the west, distinct histories of division and reunification. Playable Holocaust-specific cards require a dedicated safety review. |
| 7 | Cambodia, Laos, Thailand | 3 | 2 | 1 | 2 | 8 | Close to Vietnam in 1945–89, Theravada Buddhism. Weak data; Khmer Rouge content is very heavy. |
| 8 | Brazil, Mexico, Nigeria | 1 | 3 | 2 | 1 | 7 | Rich, but little links to existing content. |

Korea on main uses the agreed 1945 occupation-zone split and 1948 state formation. Each Territory has six brief files, six defining events and 21 place Moments. T4 (Bint 01M8NZ1KE0CGRMPWQBZQMY316Y) meets the matrix targets in draft. The first wave added 292 cards. The completion wave added 345 cards, including 62 Decisions, and 11 sourced brief notes. Each Territory now has at least 100, 90, 60, 50, 50 and 100 cards in the six periods respectively. The 2025–2075 figures include shared World Line cards. The two Territories share scenes of late Joseon and colonial life where the historical context applies to both. Later cards follow their distinct Polity timelines. Names, recent North Korean material data and some currency rates use documented project estimates.

Indonesia uses one Territory with Dutch colonial rule, Japanese occupation and the Republic as its three Polities. The Territory uses Islam as its default Faith and represents Bali's Hindu tradition within the existing Hindu Cosmology. The six local briefs, 385 history and future cards (seven defining events), and 24 place Moments are draft. The 2025–2075 coverage cell also counts shared World Line cards. The route table adds eight routes and opens sixteen existing ones for Indonesian origins. Source and modeling limits are in [data sources](data-sources.md#indonesia-estimates).

The Indonesia coverage follow-up adds 192 draft events and 30 place Moments. The six period counts are 119, 134, 108, 103, 114 and 160. Each reaches the lowest count of the other Territories in that period. The 163 new Decisions bring the Territory's choice-option count to 599. Nine draft notes document additional historical subjects.

Germany adds Eastern and Western Germany as geographic Territories of one Country. The series divides the national population, births and economy while keeping each year's national totals. The wave has 12 briefs, 712 authored history and future cards (12 defining events), and 48 place Moments. The matrix reads 106 / 96 / 60 / 50 / 50 / 149 for each Territory, including applicable shared cards and Moments. The migration wave adds 21 routes, extends 12 existing ones and includes distinct arrivals for Vietnamese GDR contract workers and refugees resettling in the Federal Republic. All 829 review items are reviewed, including the two sourced Holocaust notes. Playable Holocaust cards and the Nazi-era Office path are pending the dedicated safety review.

### Standard units for one Territory (template)

Every Territory wave is split into these units, in this order. Sizes are for one Territory.

| Unit | Size | What | Done when |
|---|---|---|---|
| T1 World data | M | Polity timeline 1850–2150, era names, faith shares and branches, `default_faith`, urbanisation, GDP and Gini, prices and currency switches, sector shares, mortality and the cause-of-death mix, all through `tools/worlddata` (`anchors.yml`, `economy.yml`, `death_causes.yml`) with sources in `docs/data-sources.md`. | `make world-data` reproduces it and the probes pass. |
| T2 Names and identity | S | `content/names/<t>.yml`: culture-structured names per period and community. | contentlint OK. |
| T3 Briefs | M | Six `content/briefs/<t>/<period>.yml` with sourced facts and history notes. | Every period has a brief. |
| T4 History cards | L | 75–100 cards per period (the matrix target is 450 per Territory), decisions included, each with its `brief`. | Matrix cells at target. |
| T5 Defining events | S | One `salience: major` card per period (six). | Major cells filled. |
| T6 Place Moments | S | ~20 Moments in `content/moments/place_<t>.yml`. | — |
| T7 Migration routes | M | Rows in the M1a table to and from every existing Territory, plus local arrival cards. | Both directions present for every pair with a real flow. |
| T8 Scenes | M | Setting and costume in `content/scene_vocab.yml` and `web/src/scene/atlas/`, plus the pin in `web/src/birth/BirthMap.tsx`. | Browser check at desktop and 375 px. |
| T9 Afterlife hooks | S | The Territory added to `gate_options` in every Cosmology its Faiths reach, and to crossings. | A Soul can be reborn there. |
| T10 Law and safety | S | Retirement and pension rules, the assisted-dying law, help lines (`verified: false`), Occupations tied to the Territory. | contentlint OK. |
| T11 Balance | S | Re-run balancesim; retune content if a gate fails. | Slow gates pass. |

Norway adds a World Line card for the great-power standoff, a hard-year table, and study links with Japan and South Korea. All six history periods meet their card targets and the 30% variety limit (20 simulated Lives per Territory and period).

On 2026-12-01, the coverage pass added 150 cards in the five periods before 2025. Two more place Moments keep the 1975–2000 and 2000–2025 counts in range after integrating Indonesia. The six matrix counts are 112, 104, 99, 98, 110 and 214, each within the range of the other Territories. The future period includes shared World Line cards.

The original integration reproduced the gang and military P90 values of 53.50 and 53.83 on `origin/main` at `2bf870d`. The upstream balance retune `57d7292` is included in the branch.

## Tier 3: Faiths and Cosmologies, ranked

Skill: `add-faith-cosmology`.

| Rank | Unit | L | H | V | Total | Size | What |
|---|---|---|---|---|---|---|---|
| 1 | R1 Hindu Cosmology | 3 | 3 | 2 | 8 | L | Nearly every Life born in India is Hindu, and is judged into the Underworld under Chinese names (Thập Điện, Mạnh Bà). The Garuda Purana gives the full detail: Yama and Chitragupta's ledger, the Vaitarani river, the Narakas, Svarga, Pitrloka. Moksha can be an exit next to Abiding/Buddhahood. Split: R1a Cosmology, Realms and Judgment (M); R1b 150 Afterlife cards (M); R1c a Role ladder (Yama's messengers) and crossings (M). Gate G1. **Done 2026-11-30 as draft**: R1a `content/afterlife/hindu.yml` (seven Realms, Judgment, moksha as the Abide of Brahmaloka); R1b 63 events and 126 Moments in `afterlife_hindu_*.yml` plus 17 Haunting and Veneration Moments; R1c the `yama_service` ladder (`roles_hindu.yml`, 5 ranks, 7 quest lines, 5 crossings). Gate G1 and the Role ladder gate still to run. |
| 2 | R2 Islam full | 2 | 3 | 2 | 7 | M | Item 2 of "After MVP" in the roadmap: Islam as rich as the others (C4 first), cross-Cosmology Anomalies. Gate G1. |
| 3 | R3 Judaism, second step | 2 | 2 | 1 | 5 | M | After A3: a Role ladder (the sages' academy in Gan Eden), crossings to the mortal world, Life cards for Jewish Lives (the Pale of Settlement, emigration 1881–1924, 1941 in Soviet territory, with safety review). |
| 4 | R4 Norse in birth Territories | 3 | 1 | 1 | 5 | — | Done by the Norway Territory (rank 3 above); no Cosmology work. |
| 5 | R5 Shinto and Japanese Buddhism | 2 | 2 | 2 | 6 | M | With Japan. Decision: Shinto as a Faith of its own, or folded into folk (judged by the Underworld, as today for folk). Only Yomi would need new Realms. **Decided and done as draft 2026-11-30**: Shinto is a Faith of its own (`shinto`), with a thin Cosmology of four Realms (Yomi, the Lost Spirits, Tokoyo, the Ancestral Mountain), 108 Afterlife cards and 31 Life cards; Japanese Buddhists stay with the Underworld (Enma is Yama). R5d the `shinto_service` Role ladder (5 ranks, 6 quest lines, 4 crossings, 33 cards). No Afterlife Money, by design. |
| 6 | R6 Sikhism | 1 | 2 | 1 | 4 | S | Punjab and the 1947 partition; a thin Judgment that reuses the Hindu Realms (after R1). |
| 7 | R7 Theravada Buddhism | 1 | 2 | 1 | 4 | S | With Cambodia or Thailand; reuses the Underworld, local Realm names only. |
| 8 | R8 Zoroastrianism | 1 | 2 | 1 | 4 | S | Parsis of India; the Chinvat bridge as a cross-Cosmology Anomaly, not a Cosmology. |

(L = link to existing content, H = richness of the tradition, V = player interest.)

### Polytheistic traditions

Polytheistic traditions the game already covers: Vietnamese and Chinese folk religion (Underworld, full; the folk
deities' Role ladder), Hinduism (judged by the Underworld for now; R1 gives it its own Cosmology), the Norse gods
(Ásatrú, thin) and, with Japan, Shinto (R5). The rest are ranked below. A living tradition of an existing Territory
enters as a Faith and Conversion, like Ásatrú. A tradition with no living community at scale enters only as an
Anomaly (a dream, a past-life memory, a crossing between Cosmologies) and gets no Cosmology.

| Rank | Unit | L | H | V | Total | Size | What |
|---|---|---|---|---|---|---|---|
| 1 | P1 Slavic native faith (Rodnovery) | 3 | 2 | 1 | 6 | M | Russia is already a Territory, and the Ásatrú card wrongly offered the Norse gods to Russians. Revival from the late 1980s (after 1991 in the open). Branch `rodnovery` of the Faith `other`; a thin Cosmology (Nav, the realm of the dead; Iriy, the bright garden), or Judgment into the Norse Realms if a new Cosmology does not pass gate G1. Also drop `russia` from `conversion_asatru`. |
| 2 | P2 Korean shamanism (Muism) | 2 | 2 | 2 | 6 | S | With Korea. Folds into folk religion and the Underworld, as Vietnamese folk religion does; new folk-deity Role rungs only (the mudang as a mortal Occupation). |
| 3 | P3 Modern paganism (Wicca, Druidry) | 2 | 1 | 1 | 4 | S | UK and USA from the 1950s. A Conversion branch judged into the Norse Hel or a "Summerland" Realm, the paganism of the Afterlife. Low priority: thin sources for an afterlife. |
| 4 | P4 Yoruba orisha religion (and Candomblé, Santería) | 1 | 3 | 1 | 5 | L | Only with Nigeria or Brazil (Territory ranks 8). A full Cosmology: orun, the ancestors (egungun), rebirth inside the lineage, which fits the game's Cycle very well. |
| 5 | P5 Mesoamerican (Mictlan) | 1 | 3 | 1 | 5 | M | With Mexico; folded into the Day of the Dead of Mexican Catholicism. Mictlan's nine levels can be an Anomaly before that. |
| 6 | P6 Ancient Egypt, Greece and Rome | 1 | 3 | 1 | 5 | S | No living community: Anomaly only (the weighing of the heart, the Duat, the Styx and Charon, who already appears in the Christian circles). |
| 7 | P7 Taoism as its own Faith | 2 | 2 | 1 | 5 | M | Today it is folded into folk religion. A separate Faith only pays off with Taoist Pursuits (immortality practice) and the Heavenly Court ladder, which already exists. |

## Tier 4: the World Line

Skill: `add-scenario` (W1); `add-engine-feature` for W2.

| Rank | Unit | Size | What |
|---|---|---|---|
| 4.1 | W1 More scenarios | M | 12 scenarios today. Add 6, each with 12 cards: a demographic collapse, a sea route closure, a new space age, a world food price shock, a regional federation, a cyber blackout. |
| 4.2 | W2 Player influence | L | **Done (draft, 2026-12-01)**: World Line Shift, ADR 0031. First wave: 20 cards in `content/events/world_shift.yml` (head of the Polity 11, researcher or physician 3, head of a business group 3, head of the army 3), each Shift choice priced and able to fail. Second wave (2026-12-01): 4 cards planned after a Shift (the staged war's graves, the veterans, "nothing happened" after a prevented pandemic, the laid-off at the gate) and 20 in `world_shift_w2.yml`: the head of the Polity for the scenarios left out (machines, antibiotics, a research fund, a crash or a drought under way), ministers (politics rank 5+, smaller odds), spies, reporters, a bank officer's bubble (dark), heads of business groups, a public figure's general strike, a devout Buddhist's peace walk, a physician's campaign. Next: Afterlife Roles (out of scope of ADR 0031), Shifts read in later Lives. |

## Suggested order

Done (2026-11-29): Tier 0; Tier 1 units F1, F4, F5, F7; gate G1, C1, C2, C3, F2, F3; gate G2 (M1a and M1b; M1c not needed, M1d dropped); France (T1–T11). Next:

1. R1 the Hindu Cosmology (Lives born in India are still judged into the Underworld under Chinese names), and P1 (drop `russia` from `conversion_asatru` at least).
2. R2 and R3. Norway is in the catalogue. Japan, R5 and Korea T4 are on main in draft.
