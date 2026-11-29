# Roadmap

Every phase from the first commit to MVP and beyond. Design: `docs/game-design.md`. Each phase is one or more Bint child tickets under the parent plan ticket `01M89BPP6R8H4NW8AGPKJ1Q14K` and lands as its own commit (`… (phase N)`).

**Progress to MVP: ~93% done** (138 / 148 by completed phase weights below).

Effort weight is a relative size estimate (1 ≈ one medium Bint ticket), not hours. Update the status column and the progress line whenever a phase lands.

## Current work

Updated with every phase commit (see `docs/workflow.md`). Last update: 2026-11-29, after the balance gates passed on main and the known limits were re-checked; roadmap consistency pass (progress line, wave 5, next steps, empty backlog headings).

**In flight**
- Phase 9c UI redesign (ADR 0010, `docs/ui-design.md`): run directly with parallel subagents, not through Bint, at the user's request. It covers the landing, birth, play screen (Life and Afterlife), death sequence and Chronicle, plus the effect-hint and income-rank engine additions.

- Offices (ADR 0017): state and military Offices above the Occupations, up to the head of state or party, climbed by spending in a "Quan lộ" group, with coups. Run directly in-session, one commit per phase: 1 ADR and design ✅; 2 engine, loader, lint, proto and web ✅ (table for srv and usa only; browser check waits for content that opens a way in); 3 coups ✅ (rvn row, six draft cards in `content/events/office_coup.yml`); 4 revolution entry ✅ (four major draft cards, rows for drv, prc, revolution, ussr and India); 5 the Office table for every Polity ✅ (contentlint refuses a Polity without a row); 6 about 100 draft cards ✅ (102 in `content/events/office_{election,appointment,court,army,life}.yml`, `{office}` in card text); 7 balance and the `add-*` and `content-coverage` skills ✅ (`balancesim -offices N`; civil 4.0 % reach rung 4+, 0.6 % the top; army 5.6 % become a general; skills and `docs/workflow.md` updated). `make balance-gates` passes (2026-11-29, after a settle-down card for revolutionaries brought back Lineage P90 on the China cohort); `military_officer` is almost never topped in the simulation (its Credential), so the army ladder is reached through `army_service`.

**Done on 2026-11-29 (after wave 2)**
- SEO and README: page metadata, Open Graph and Twitter cards with a real title-screen capture, VideoGame JSON-LD, robots.txt and sitemap.xml; the README rewritten around real screenshots of a full Cycle (`docs/assets/screenshots/`).
- France, the 7th country and 10th Territory (`add-territory`, branch `content/france`, all draft): world data, names, 94 brief facts, 456 history cards with 7 defining events, 24 place Moments, 10 new emigration routes plus France on 11 existing ones, rebirth options in 18 Realms, help lines (unverified). Offices for its 7 Polities merged in (rows from the Offices session). Left: the balance gates after the wave.
- Souls: at most 8 running per account, delete, outdated Souls frozen with "Đầu thai lại"; names instead of numbers.
- UI: Notice/ConfirmDialog for every error and confirmation, the 1in8b-style Bản đồ Kiếp, Định hướng card first, hover only changes a button's filter, the speed switch, the birthplace always drawn, a start button in Tùy chọn.
- Job search: one search a year with an immediate ledger line; the next year brings a detailed job board (rank, yearly pay, change against current pay, a reason) or a line saying why nothing was found; odds in `content/occupations.yml` `job_search`.
- Tests on fixture content (ADR 0014), `make golden`.

**Next**
- New units go through their `add-*` skill (`docs/workflow.md`, "Adding a new unit"): Faith/Cosmology, Territory, emigration route, Occupation, Pursuit, World Line scenario, Life-fact arc, engine feature. Tier 0–2 of `docs/content-plan.md` are done as draft except C1 and C3; the balance gates are run once at the end of the content waves (user decision).
- Content after MVP is ranked unit by unit in `docs/content-plan.md` (tiers, gates, Territory and Cosmology rankings). Tier 0 is merged: three more Ásatrú Conversions, Judgment rules that reach circles 1, 2 and 4 (new Deed `infidelity`), and a thin Judaism Cosmology (Gehinnom, Gan Eden, Sheol), all draft.
- Balance tuning (step 3 of the final pass), measured 2026-11-29 on a 32-core machine. Fixed: the proof-path run (48 s quiet, 100+ s when the machine is busy; about 16 ms of CPU per Life), the proof-path tails, Lineage P90 (Family-Pursuit Lives answer the love arc forward; arranged-match weights 12 → 24), `migration_1954` (weight 1 → 8; `salience: major` was tried and breaks the golden seed search). Gate measures changed (2026-11-29, user decision): the Afterlife-vs-Life card gate counts drawn cards only (quest-line steps are reported apart, so Afterlife drawn cards are 16 against 24, 0.67×, close to the 0.65 floor); pacing (`TestPursuitPacing`, `TestPhase9PacingGoal`) uses `YearsPerRandomCard`, which leaves out major, brief and planned cards; the after-death gate measures Norse on its own cohort (8000 Souls born in the UK in 1900-1960 who join the Ásatrú Conversion: 84 dark and 102 bright Role holders); reachability seekers aim for a Realm of the Cosmology that judged them; the proof-path cohort is 1500 Lives per path (40 s on 4 cores) and after the dark-path retune (98aac2ad) every assertion passes, including the corrupt worst-decile gap and the gang catch rate that were noise-bound before.
- Second wave from 1in8b's update notes (ADR 0013, `docs/reference/1in8b-update-notes.md`): stats fade, repetition control, household context, illness arcs, the material world by era, then arc extensions, late life and debt, friends and kin, UI, safety (assisted dying is a choice where legal) and a Vietnamese history wave.

**Final pass after wave 2**: done on 2026-11-29. The wording lint is clean, seed-pinned tests run on fixtures or seed search (ADR 0014), the balance retune landed (5b18cbaa, then the dark-path retune merged in 98aac2ad), defining history events reach every Life they touch (`salience: major`, 4258ac11), and the content-coverage skill covers the new systems (1e513b48).

**Known limits (backlog, from wave 2; re-checked 2026-11-29)**
- **Household**
  - `in_school` is a heuristic with no explicit enrolment fact.
- **Illness**
  - Figures have no illness state, so grief is softened by age rather than by illness.
- **Material world**
  - `material_item` in `tools/contentlint/wording.yml` (enforced) allows 60 unguarded cards (2026-11-29: the six "nhắn tin" cards reworded, ten Moments guarded with `home_has`, the remaining nine Moments read and kept). The 51 non-Moment entries were reviewed in wave 2 but not re-read since.
- **Late life**
  - `retire_early` is still rare: 1.4% of Lives that reach 60 after wave 2 (savings bar 6 → 2 years, weight 6 → 12); its polity list and the savings most Lives hold keep it there.
- **Safety**
  - Every help-line number is unverified. Mental-health lines are missing for China, Russia and Vietnam, and sexual-violence lines for China, Russia, Vietnam and India.
  - The US assisted-dying shares are estimates.
  - The survivor-grief wording has no suicide content to attach to.
- **Vietnam history**
  - These brief figures need a human source check: the 1975 currency exchange, the April 1975 evacuation count, the Soviet contract-worker numbers and the HO departures.
  - `hist_w2_s_press_called` and `hist_w2_sc_press_called` (writers, teachers, clergy called to declare their old work) were softened to "some wards" (2026-11-29) for want of a source; both were already reviewed, so a human should glance at them again. Add a brief fact if a source turns up.
- **Offices**
  - `military_officer` is almost never topped in the simulation (its Credential), so the army ladder is reached only through `army_service`.
  - No browser check yet of a Life that enters an Office.
- **Balance** (`make balance-gates` passes on main, 2026-11-29)
  - Legacy Happiness medians sit at 46–53 on every path (stats fade); no gate asks for more.

**Recently landed**
- Life facts, third arc (schooling; ADR 0012): the `edu` and `field` facts, 20 university-entrance cards, 17 upper-secondary decisions, 22 master's and 25 doctorate cards (all draft), degree Credentials and 11 degree professions, field-gated dark cards and field `odds` on the existing dark-path cards. Balance re-run: dark/bright medians within ±10% and spreads ≥ 1.25×.
- Phase 9b-3 art pass (`01M8FBGK5BKPH9TW78CBH1JDP8`): refined the pixel art across all five settings in both eras, three Realm families, Figures, costumes, work outfits, props, overlays, Soul Roles and rank markers. Tuned the colours for rain, snow and fog. Browser captures at desktop and 375 px cover all settings and Realm families and show Life and Soul portrait examples. The median time to compose 10,000 crowded frames was 1.03× the baseline.
- Phase 9b-2 Occupation outfits (`01M8FBGJZGCK5Q8W454J03JJXN`): all 71 Occupations use an outfit from the validated catalogue. Life portraits use the old or modern cut and the Territory palette, update their tint on a move and return to the Territory costume on retirement. The golden replay changed only in its content version. The 10,000-Life military simulation took 1.10× the baseline time.
- Phase 9b-1 Pixel renderer and portraits (`01M8FBGJS0NW2VVQEE2GXQ044C`): the 320 × 180 Canvas diorama replaces the SVG stage. Life and Soul portraits appear beside the identity text. Checked in the game on desktop and at 375 px. In a Chrome component fixture at 375 px with 4× CPU throttling, median main-thread scene-change time fell from 9.47 ms to 4.46 ms, with a p95 of 5.28 ms and a maximum of 6.74 ms over 120 Canvas samples. The YAML comment change preserves existing content versions.
- Phase 9 Playtest & balance pass, three child tickets:
  - 9-1 Balance — `01M8EVDT11GGZEK3YVXSA8RQNW`: harsher bad outcomes on the three dark paths, so each one's worst 10% falls below its bright pair (asserted, ≥ 1 point); after-death fairness compares Role holders only and fails when any of the four Cosmologies (Norse included) has too few to judge; the Ten Courts ladder tops out from Afterlife year 60 to keep the Afterlife within 1.35× a Life's cards.
  - 9-2 Pacing — `01M8EVDT7CXVDP4VVFEN9CR9SZ`: every Pursuit at 2–3 years per decision card and a 15–22 min 70-year Life at 1× (asserted, `balancesim` reports the estimate); four draft interlude cards space out the denser Pursuits; the simulation samples Family as a secondary Pursuit, so the zero Lineage axes were a sampling artefact; Revolutionary public outcomes give Renown; every variety bucket below 30%.
  - 9-3 Bug bash — `01M8EVDTDT5ZS11P0ZAXZRX7EZ`: focus moves to the card, the Scene and the home heading; auto mode runs through death and Judgment into the Afterlife; the Kalpa scene has its own description; each history note is sent once (also on a reopened Life with a pending investment card); `make polish-check` and the vi-voice-polish skill cover `facts[].note.text` in `content/briefs/`; guest provisioning converges across tabs; a "no religion" birth falls back to folk religion and the Underworld in every Territory (design: Afterlife); Kin is recorded at birth and refreshed before every batch of years, so first Lives can meet familiar Souls and closed Souls stop counting; the currency probe fingerprints only GDP and Gini.
  - Browser-checked at desktop and 375 px: focus after the first-run screen and on a skip to Judgment (key 1 chooses), auto mode into the Afterlife, a history note shown once.
- Phase 8 UX & visual design, three child tickets:
  - 8-1 Controls — `01M8EB5ZR1QEM3JJN98K3BDYKP`: "Đến quyết định tiếp theo", auto mode (a card waits ~2 s as "Tự động chọn…", then a random option goes through the choice log; any key or tap leaves it; Spend & invest unused), light/dark theme per device that leaves the stage unchanged; a resent skip after a lost response returns the same Afterlife batch.
  - 8-2 Side panels — `01M8EB5ZZBSD7068MX9HAP33EC`: life map coloured by Happiness, birth-cohort survival curve from the engine mortality model, Territory–year facts with source ids, 356 draft Vietnamese history notes (83 sensitive) behind an off-by-default toggle; right column on desktop, closed bottom drawer at 375 px.
  - 8-3 Shell — `01M8EB606P0CSX1SGEHJF7HDTP`: first-run screen with the 18+ content warning (once per device, reopenable), first-time hints, keys 1–4 on a focused card, reduced motion, Vietnamese scene descriptions, axe in the smoke test, installable PWA (vite-plugin-pwa, shell-only precache, "Cần kết nối mạng" offline). The PWA switch and the Afterlife hint fix were finished outside Bint after the Codex sandbox could not reach the npm registry or a browser.
  - Browser-checked at desktop and 375 px in both themes; axe finds no serious or critical violations.
- Phase 7 Accounts & persistence — `01M8E0X9ZWH3KCGYN4BJ42JT6M`, fixes `01M8E4P57TTX94RGHX89KDA1QG` (ADR 0008): a device-token guest upgrades in place to a Google or Discord account, and a later sign-in merges the guest's Souls into the existing account and retires the guest token; server-side cookie sessions with a CSRF proof; private-by-link shares of one Life (`#/kiem/<id>`) capped at the year the owner had seen, replayed at the stored content version or shown from the saved Chronicle; "Chơi lại kiếp này" starts a new Soul from the same Life seed and birth year; a fake OAuth provider in dev builds only. Browser-checked at desktop and 375 px: sign-in keeps Souls, a second guest merges, sign-out in another tab, a signed-out share and a replay.
- Phase 3e Residence & migration — `01M8CTRG7VEPWVJYSHGA2Q8VSA`: a rural/urban Residence drawn from a new Territory–year urbanisation series; migration by card (1954 North-to-South from the North and North-Central, boat people, contract labour to Cochinchina, Irish emigrants via Liverpool…) or by a move spend, with risk on illegal routes; Occupations tied to the old Territory end on a move; history cards, mortality and World Line scenarios follow the Territory of Residence (ADR 0007) while Judgment keeps the Territory of birth's default Faith; Residence shown under the year clock.
- Phase 6 content waves (6a–6g): 1,363 cards (54 sourced history briefs, Anomalies and historical figures, six new Pursuits), reviewed; overlap stayed below 30% across all 54 groups.
- Phase 3d Money, Occupations & spending, plan ticket `01M8CTN1KXBVTTMCSE7G7X6WPP` (ADR 0005 and 0006), child tickets on the Codex harness:
  - 3d-0 Identity at birth — `01M8CTQXYK6VDHPM39ESW7KAB0`: sex at historical rates, culture-structured names (SSA 1880–2025 and ONS 1996–2025 counts via `tools/namedata`, sourced estimates elsewhere), Temperament, Gifts, a chosen first-Life name, surnames down the lineage.
  - 3d-1 Economic data — `01M8CTQYPFRGDX77JYFKG3TWKZ`: per Territory-year circulating currency, redenominations and currency switches with rates (holding-dependent rates such as the 1947 Soviet deposits), a price-level index and sector employment shares, generated by `tools/worlddata` from `tools/worlddata/economy.yml`.
  - 3d-2 Money engine — `01M8CTQZDPGASEPW4CQP24Y7GH`: real-terms Money (income, savings, debt ledger with loan offers and five ways to default), Wealth derived from Money as the income-fifth rank, redenominations in the feed, estates passed to living lineage children, World Line shocks applied to income; card `wealth` effects migrated to `money`.
  - 3d-3 Occupations and Focus — `01M8CTR04JCJ1ZDSY6C0JEMPF6`: 71 Occupations with 3–6 rank ladders, job boards of 2–4 offers as a decision card weighted by sector shares, direct applications, yearly promotion with a reason, demotion, dismissal, layoffs, retirement and pensions by Polity and era; Credentials (study, night school, bought or forged); the six proof paths rebuilt as ladders; Focus as a choice-log action.
  - 3d-4 Assets, Businesses, Hobbies, Habits, spending — `01M8CTR0VNH2FBRHP6EHP119FT`: Assets with yield or upkeep and transport; bright and dark Businesses from capital or a loan; declarative Spend & invest options as choice-log actions; Hobbies up to level 3; tobacco, alcohol, opium and gambling Habits with quitting cards; historical holding losses (land reform, collectivisation, nationalisation, the 1975–78 transformation, the 1929/1997/2008 crises).
  - 3d-5 Afterlife Money — `01M8CTR1JXQTJBSVRZV1800SCK`: per-Cosmology currencies (none for Islam) with a funeral endowment, descendants' offerings and Role/Pursuit pay; priced attempts quoted per displayed year and replayed through the choice log; bribery Deeds kept in the Chronicle.
  - 3d-6 Money UI — `01M8CTR2A6ZH9Z934BTTMF16MA`: Money, Business and Occupation panels with period-currency amounts over today's dollars; a Spend & invest dialog that pauses the clock; redenominations in the feed with deposit bands; Afterlife Money in each Cosmology's currency.
- Phase 3f Causes of death — `01M8CTRGZJ4BE7BQJ11PJ590AV`: every death draws a cause from a sourced Territory–era mix (`tools/worlddata/death_causes.yml`; shocks for 1918–19 influenza and the Chinese Civil War, maternal and perinatal causes, World Line war deaths), shifted by Habits and Occupation; shown on the death line and passed to Judgment (Norse battle deaths, Uổng Tử Thành for early violent deaths).
- Browser checks cover a Life on desktop and 375 px (job offer card, Money panel, Spend & invest dialog, death line, Residence line), the End of the Three Worlds scene, the Abiding exit and a filled Chronicle. A migration in the browser (needs a Vietnamese or UK Life of the right years), Afterlife and crossing scenes, the Afterlife Money panel, and a Christian, Islamic or Norse Afterlife still need a browser check.

**Waiting on the user**
- The marriage facts added to 16 briefs on 2026-11-29 (matchmaking arc) cite books and laws from memory: check each citation (the RVN Family Law number 1/59, the DRV law number 13/SL, the journal issues) before the six `love_family_match` cards are reviewed.
- Review of the remaining drafts through the dev review page: 232 history notes in `content/briefs/` and three of the four phase 9-2 interlude cards (`content/events/pursuit_interludes.yml`).
- Vietnamese Territory names now change by era (`era_names` in `content/world/world.yml`): Kỳ names until the DRV (1945) in the North or the State of Vietnam (1949) in the South, then Nam/Trung Việt (1949–1955), Nam/Trung Phần (1956–1975) and the Bộ names (from 1945 in the North, 1976 in the South). Check the choice of the RVN-era names.
- Before launch: register the Google and Discord OAuth apps with callbacks `/auth/google/callback` and `/auth/discord/callback` on `PUBLIC_ORIGIN`, and set `GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET` and `DISCORD_CLIENT_ID`/`DISCORD_CLIENT_SECRET` (ADR 0008).
- Pending Bint knowledge candidates.

**Next, in order**
1. Phase 9c UI redesign.
2. The rest of wave 5 (below): rebirth into one's own lineage and the Rebirth Gate heir gap.
3. Phase 10 Launch per the table below.

**Plan for the known limits** (agreed 2026-11-29). Each wave is one commit; small items are done in-session, not through Bint.
- **Wave 0, measure first** (no behavior change): a `balancesim -probe` report on whether a Life that passed by another route still meets `school_exam_giveup`, the rate of `retire_forced_health` and `retire_early`, the share of northern Lives that meet `migration_1954`, how fast parents and siblings fade after the Life leaves home, and Christian circle_2 reach at large n; `make content-coverage` checks the love-and-family extensions against the arc target. Limits that measure fine are dropped; the rest move to wave 2.
  Wave 0 done (2026-11-29, `balancesim -probe N`): love and family has 202 cards against a target of 200; no Life that holds another qualification meets `school_exam_giveup`; `retire_forced_health` reaches 1.75% of Lives that reach 60; kin Attachment falls from 97/82/77 (mother/father/sibling) at leaving home to 82/67/60 twenty years on; 7.2% of Christian-judged seeker Souls reach circle_2. These limits are closed; `retire_early` and `migration_1954` move to wave 2.
- **Wave 1, small engine fixes, one golden re-pin**: decide whether a year has a decision card before its Moments are drawn; `seen_weight` for Afterlife events and Moments; inflation measured cumulatively over several years instead of a 0.3 single-year threshold (India 1941–44); a field fact for `nursing_certificate`; the parents' trade stored at birth; `business: {open}` that cannot open writes a ledger line with the reason and contentlint warns on cards that promise one; intensive care gated on Money (user decision: a Life that cannot pay is offered a loan or goes without). Then `make balance-gates`.
  Wave 1 done (2026-11-29): Moments are drawn after the year's card is decided; `seen_weight` covers Afterlife events and Moments (the Soul's met-card set now includes Afterlife cards); a crisis year is also a third year in a row at +20% (`crisis.sustained`); `held.<id>` reads a held Credential whether or not it is recognised, and a nursing certificate is re-earned abroad through `abroad_licence_care`; `family_trade` is drawn at birth (`at_birth` in facts.yml) and the parent-takeover card is split per trade; a `business: {open}` that cannot open adds a line saying why (no contentlint warning: the line covers it); intensive care needs savings for two years of its cost (`care_cost`) or a loan from wealth 40 up; stroke and dementia are `screenable`. The seven illness diagnosis cards and three new takeover cards are draft.
- **Wave 2, content** (draft): `home_has` guards on events; re-education summons variants beyond military, civil and power backgrounds; a check of the land-reform majors per northern bucket; one or two interludes to lift Artist and daily-life pacing off the 2.0 floor; `retire_early` (needs fewer years of savings) and `migration_1954` (toward its historical share).
  Wave 2 done (2026-11-29): `home_has` guards on 26 events and 10 choices, and `material_item` in `wording.yml` now enforces them on events and Moments; `migration_1954_parish` (major, Catholic Lives of the North, draft) and `migration_1954_north_central` made major for Catholic Lives, so 5.9% / 7.5% of eligible northern Lives meet a 1954 card; `retire_early` from 0.05% to 1.4% of Lives that reach 60; five draft re-education cards (a relative summoned, writers/teachers/clergy called to declare, the South Central camp parcel); the land-reform majors stay one per bucket (the Rectification of Errors is the second half of the same arc, and a second major would compete with the porter-team major in 1953–54); two draft interludes for artist and daily. The guards tied gang and military at P90 (54.7), so `gang_grand_heist` wins a little more often and gives more Power (weight 2 → 2.15, power 45 → 48); `make balance-gates` passes.
- **Wave 3, UI: folded into phase 9c** (user decision): the amount missing on an unaffordable Spend row, a content flag for the Spend second tap, owned appliances in the money panel, the "Nhìn lại" child lines left without occupation or grandchildren on purpose.
  Wave 3 done (2026-11-29, ahead of 9c at the user's request): an unaffordable spend row says how much is missing (`shortfall` on Life and Afterlife spend options, deviation 44); the second tap reads the content flag `confirm` (the two Vietnamese moves and the divorce filing) instead of an id pattern; the money panel lists the home's items (`home_items`: electricity, appliances, links, a bank account); the "Nhìn lại" child lines stay without occupation or grandchildren on purpose (deviation 40).
- **Wave 4, the user only**: verify the help lines and fill the missing ones, the US assisted-dying shares and the four Vietnam history figures. The welcome contract stays without the dropped line (user decision, 2026-11-29).
- **Wave 5, opens phase 10**: saves strand on content changes. Decision (user, 2026-11-29): the content version changes only when behavior changes (display-only edits keep it), and the binary keeps the last N behavior versions so older saves still replay; written up as an ADR before the work. Rebirth into one's own lineage and the Rebirth Gate heir gap go in the same wave.
  Saves done: ADR 0018 replaces the N-version plan (a Soul on older content replays on the current one, `server/internal/rpc/migrate.go`). Left: rebirth into one's own lineage and the Rebirth Gate heir gap (see Known gaps).

**Known gaps**
- Rebirth into one's own lineage still reuses only its place and year. The new Life draws a fresh family.
- Familiar Souls (9-3 review, low): a Rebirth Gate already open keeps the heir drawn when it opened, so a Soul whose lineage-holder Soul closes while it waits at the Gate can still choose that lineage; a Gate opened by a spend during Choose uses the Kin of the last batch (`server/internal/engine/soul.go` `lineageHeir`, `afterlife_money.go`).
- Wall-time checks (`make check` budget, the balance run) swing with machine load; the balance run warns above 60 s and fails above 120 s.
- `make check` takes about 33–36 s on an idle machine (budget 60 s) after the engine and `contentlint` tests went parallel (`t.Parallel()`; the frozen probes stay serial). The proof-path balance run in `make check-slow` takes ~105 s under parallel load (warns above 60 s, fails above 120 s); with the phase 9 pacing, variety and coverage checks the whole `tools/balancesim` slow package takes ~5 min, and `make check-slow` ~8 min.
- Saved Lives and content versions: solved by ADR 0018 (a Soul on older content replays on the current one; wording changes move it silently, gameplay changes keep the start of its log that still plays and tell the player). Its log does not record the card of each answer, so the cut can come later than the first changed card.
- The team overview `cestlavie-tong-quan.html` (outside the repo) predates Afterlife Roles, the Kalpa, the review pipeline and the shadow-puppet style.

## MVP

The MVP is reached when a player can play an endless Cycle (Life → Afterlife → Life…) across 6 countries / 9 Territories and 4 Cosmologies, with enough content that two Lives rarely feel alike, deployed on the web.

| # | Phase | Scope | Weight | Status |
|---|---|---|---|---|
| 0 | Design | Vision, glossary, ADR 0001–0004, game design doc | 2 | ✅ done |
| 1 | Skeleton | Monorepo, seeded pure Go engine, content schema + linter, ConnectRPC, Postgres, React client with year clock, two test gates | 5 | ✅ done |
| 2 | World data | Territory/Polity–year tables 1850–2075 (9 Territories), birth draw, mortality with Standing/income modifiers, data sources | 5 | ✅ done |
| 3a | Life systems | Extended stats, Skills, Pursuits, Figures, Deeds, risk labels + explanations, Legacy | 6 | ✅ done |
| 3b | Proof paths & balance | 3 bright + 3 dark paths as content, `balancesim`, balance assertions in `make check-slow` | 6 | ✅ done |
| 3c | Balance rules v2 | balancesim asserts spread 1.2–2.0×, tail (P90/P10) and per-axis profile rules for every bright/dark pair | 1 | ✅ done |
| 4a | Afterlife engine | Afterlife as a second engine mode: Realm time on the same clock, Cosmology stats, past-life memory, inhabitants/factions, moving between Realms, second death as forced rebirth; Realm-specific Pursuits; Devotion; Judgment rules per Faith over Deeds; Rebirth Gates with 2–3 rebirth options; Imprints (max 3, fading); deliberate atheism choice; Conversion during a Life | 8 | ✅ done |
| 4c | Afterlife Roles engine | Role ladders with promotion/demotion, travel rights (Realms, mortal world), multi-step quest lines, mortal-world crossing scenes on the mortal clock (1 Afterlife year = 1 mortal year from the death year), playable reign at the top, End of the Three Worlds hook at the last timeline year | 8 | ✅ done |
| 6t | Content pipeline tools | Per-bucket fact briefs, `draft`/`reviewed` status with release gate in contentlint, AI wording/accuracy pass, variety metric in balancesim, dev-mode content review page | 3 | ✅ done |
| 8a | Scene renderer | Scene descriptor from the engine for every year and card; layered paper-cut SVG renderer; minimal silhouette atlas for 9 Territories × eras and the existing Realms; scene-tag vocabulary checked by contentlint; atlas swappable for hand-drawn art | 6 | ✅ done |
| 4b-1 | Underworld – Six Paths | Ten Courts, 18-level Hell, Hungry ghosts, Asura, Animal path, Heaven, Ancestors, Pure Land; Meng Po's soup; Underworld, folk-deity and Heavenly-Court Role ladders; ~193 cards; Judgment per Faith | 7 | ✅ done |
| 8a+ | Shadow-puppet stage | Wayang-style stage framing every scene (lit screen, rail, gunungan, audience), puppets with rods and perforations by Territory/era, shadow-play depth, Realm lamp colours, stage transitions | 3 | ✅ |
| 4b-2 | Christianity, Islam, Norse | Heaven, Purgatory, nine-circle Hell, Limbo, Orthodox toll-houses; Hell/Heaven/Purgatory ladders; Islam and Norse thin with Roles; after-death balance checks | 5 | ✅ |
| 5a | Cycle & Souls | Multiple Souls per account, rebirth into one's own lineage, meeting familiar Souls, Veneration from simulated descendants, watching the living (bless/haunt), Dissolution and Abiding endings, Chronicle | 5 | ✅ |
| 5b | Future & World Line | Authored 2025–2075 scenarios (conflicts, climate, AI, pandemics) drawn per Soul into a fixed World Line; End of the Three Worlds outcome: Kalpa turn (timeline restarts at 1850, new World Line, Kalpa-crosser Imprint, one-time exit to Abiding/Buddhahood) | 4 | ✅ |
| 6 | Content waves | Historical events and Pursuit content per Territory and era (wars, famines, revolutions, colonial rule, partition…), more dark and bright paths, Anomalies, historical figures in the Afterlife (died before 1950). Several waves, each a ticket; LLM-drafted, human-reviewed | 20 | ✅ |
| 3d | Money, Occupations & spending | Identity at birth (sex per ADR 0006, culture-structured names, Temperament, Gifts); Money as the truth with Wealth derived (ADR 0005); period currencies with inflation and redenominations; income, cost of living, debt, inheritance; Occupations with rank ladders, job offers by sector shares, Credentials, retirement, Focus; Assets, Businesses, Hobbies, Habits and the Spend & invest panel (bright and dark); Afterlife Money per Cosmology (Islam left out); money panel UI. Child tickets: 3d-0 identity → 3d-1 economic data → 3d-2 Money engine → 3d-3 Occupations + Focus → 3d-4 Assets, Businesses, spending, Hobbies, Habits; 3d-5 Afterlife Money (after 3d-2); 3d-6 UI (after 3d-4 and 3d-5) | 15 | ✅ |
| 3e | Residence & migration | Rural/urban Residence by urbanisation rate; migration between Territories with content (card or spend, risky illegal routes); history cards follow the Territory of Residence (ADR 0007) | 5 | ✅ |
| 3f | Causes of death | Cause drawn from the Territory–era cause-of-death mix, shifted by Habits and Occupation; shown on the death line and read by Judgment | 2 | ✅ |
| 7 | Accounts & persistence | Guest → OAuth upgrade (Google/Discord), save sync, share/replay a Life by seed | 3 | ✅ |
| 8 | UX & visual design | Visual polish on top of the scene renderer, onboarding, content warning, accessibility, mobile layout, PWA install; life map, birth-cohort survival curve, Territory–year facts panel, history-notes toggle (off by default); controls: to next decision, auto mode, light/dark theme | 4 | ✅ |
| 9 | Playtest & balance pass | Bulk-simulation tuning across all paths and Cosmologies, pacing check (≈18 min Life, comparable Afterlife), bug bash | 5 | ✅ |
| 9b | Pixel-art scenes | Pixel-art diorama on canvas replacing the shadow-puppet SVG stage (ADR 0009); Life and Soul portraits in the identity block; work outfits by Occupation; art pass | 4 | ✅ |
| 9c | UI redesign | Sổ Sinh Tử design system (ADR 0010, `docs/ui-design.md`): game-like landing, birth sequence, one-scroll play screen with HUD, mobile tab bar and desktop three columns, decision sheet with effect hints, death sequence, Chronicle; engine effect hints and income rank | 5 | ⏳ |
| 9d | Offices | State and military Offices above the Occupations up to the head of state or party, the "Quan lộ" spend group, coups, revolution entry, an Office row for every Polity, ~100 cards, `balancesim -offices` (ADR 0017) | 6 | ✅ |
| 9e | Saves and lineage (wave 5) | Souls move to new content (ADR 0018); rebirth into one's own lineage draws a family of that lineage; the Rebirth Gate re-checks its heir | 2 | ⏳ |
| 10 | Launch | Single Go binary with embedded web, managed Postgres, Docker, Fly.io/VPS, monitoring, credits/licenses page | 3 | ⏳ |
| | **Total** | | **148** | |

Completed phase weight: 138 / 148 ≈ 93%. Phases 9d and 9e were added on 2026-11-29: Offices was in-flight work missing from the table, and wave 5 must land before phase 10. France (the 7th country) is After MVP item 3 and stays out of the table.

### Order and dependencies

- 4a needs 3a (Deeds, Figures). 4c needs 4a. 4b needs 4a and 4c (its Role content), and runs after 6t (its content goes through the review pipeline) and 8a (its cards carry scene tags): order 6t → 8a → 4b.
- 5a needs 4a (Rebirth Gates, Imprints) and the Figures roster (lineage, Veneration).
- 5b can run in parallel with 4b (world data only).
- 6 can start after 3b for Life content; Afterlife content waves start after 4b.
- 3d runs after phase 6 (its `wealth:` → `money:` migration touches every content file) and before 9; design in `docs/game-design.md` (Money, Occupations and spending; Identity, daily life and the gaps against the genre). 3e runs after 3d; 3f after 3d-4 (it needs Habits).
- 8 can start any time after 4a; 9, 9c and 10 come last, in that order. 9d (Offices) needs 3d (Occupations); 9e (wave 5) comes before 10.

## After MVP

Not scheduled; ordered roughly by expected value.

1. **English localization** (content is Vietnamese-first; i18n keys exist from day one).
2. **Full Islam and Norse Cosmologies**, plus cross-Cosmology Anomalies. Goal: Islam as rich in content as the other Faiths, including its own Afterlife Money (left out of phase 3d).
3. **More countries/Territories** (e.g. Japan, Korea, Germany, Indonesia, Nigeria, Brazil), each a data + content wave (France landed 2026-11-29).
4. **Player influence on the World Line** (a powerful enough Life shifts the 2025–2075 scenarios for its Soul).
5. **Steam (Tauri) and mobile (Capacitor) packaging.**
6. **Social layer**: shared Chronicles, comparing Cycles, possibly meeting other players' Souls.
7. **Content packs** as the only monetization (never selling RNG advantages).
8. **Era before 1850** or a surreal far-future era beyond 2075.
9. **Music and sound**: gamelan or đàn bầu matching the shadow-puppet stage.
