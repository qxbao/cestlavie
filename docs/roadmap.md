# Roadmap

Every phase from the first commit to MVP and beyond. Design: `docs/game-design.md`. Each phase is one or more Bint child tickets under the parent plan ticket `01M89BPP6R8H4NW8AGPKJ1Q14K` and lands as its own commit (`… (phase N)`).

**Progress to MVP: ~69% done** (by completed phase weights below; phase 6 drafts await content review).

Effort weight is a relative size estimate (1 ≈ one medium Bint ticket), not hours. Update the status column and the progress line whenever a phase lands.

## Current work

Updated with every phase commit (see `docs/workflow.md`). Last update: 2026-11-27, after phase 6f.

**In flight**
- Phase 6a (Vietnam North and North-Central history, `01M8BK1H55NG65DG9W95P3NZP3`) landed with 12 sourced briefs and 360 draft cards. Both check gates passed, card overlap peaked at 26.9% across the 12 groups sampled, and the review page displayed all 12 groups in Orca.
- Phase 6b (Vietnam South-Central, including the Central Highlands, and Vietnam South history, `01M8BK1HDQEVJMFX84QBVTK4FW`) landed with 12 sourced briefs and 198 draft cards. Both check gates passed and the review page displayed all 12 groups. The variety report now samples eligible Pursuits. In two runs of 500 Lives per group, overlap peaked at 29.5%.
- Phase 6c (China and India history, `01M8BK1HKBRWZZ0Z7F3AV9YW47`) landed with 12 sourced briefs and 189 draft cards. A year, age and Polity audit found a legal draw for every card. In a run of 500 Lives per group, overlap peaked at 27.7%. The review page displayed all 12 groups.
- Phase 6d (Russia and UK history, `01M8BK1HRSJGDYFHXZ80MY329C`) landed with 12 sourced briefs and 244 draft cards. Overlap peaked at 29.9% in a sample of 1,000 Lives per group. The review page displayed all 12 groups.
- Phase 6e (USA history, `01M8BK1HZ0ZJENBQRR7F4GZ828`) landed with six sourced briefs and 122 draft cards. Overlap peaked at 29.8% in a sample of 1,000 Lives per group. The review page displayed all six groups.
- Phase 6g (Anomalies and historical figures, `01M8BK1JC8P92XQ2Z8SB773DBY`) landed with 100 draft cards, including 17 sourced historical encounters. The combined 6e and 6g content kept overlap below 30% across all 54 groups in a sample of 1,000 Lives per group. The review page displayed the new Afterlife and Anomaly cards.
- Phase 6f (six new Pursuits, `01M8BK1J5HH2ME2NC4VP1WA5D1`) landed with 150 draft cards. Fixed-seed progression reached the peak of every Pursuit, and matched-cohort checks passed for the new bright and dark pairs. With all phase 6 waves integrated, overlap peaked at 27.8% across 54 groups sampled with 1,000 Lives each.
- Earlier browser checks covered a Life, the End of the Three Worlds scene, the Abiding exit and a filled Chronicle on desktop. The 375 px layout, Afterlife and crossing scenes, and a Christian, Islamic or Norse Afterlife still need a browser check.

**Waiting on the user**
- Phase 6a–6g draft cards are ready for voice polish, followed by the AI wording and accuracy pass and human review.
- The 8 cards the AI pass flagged were fixed by hand and stay `draft`: c4_pushers, c3_shared_scrap, jah_red_stone, animal_hen, future_war_drone_night, civil_exam_state, civil_exam_modern (their own non-imperial exam outcomes now), military_war — read them on the review page.
- Pending Bint knowledge candidates.

**Next, in order**
1. Phase 3d Money, Occupations & spending (designed 2026-11-27, ADR 0005 and 0006), plan ticket `01M8CTN1KXBVTTMCSE7G7X6WPP`. Bint roles (planner, implementer, reviewer) run on the Codex harness. Child tickets, run in order:
   - 3d-0 Identity at birth — `01M8CTQXYK6VDHPM39ESW7KAB0` — landed: sex at historical rates, culture-structured names (SSA 1880–2025 and ONS 1996–2025 counts via `tools/namedata`, sourced estimates elsewhere), Temperament, Gifts, a chosen first-Life name, surnames down the lineage. Review follow-ups (India pools, a lineage birth's Faith/Standing, married daughters' display names, Emil patronymic) go in a separate commit.
   - 3d-1 Economic data — `01M8CTQYPFRGDX77JYFKG3TWKZ` (after 3d-0)
   - 3d-2 Money engine — `01M8CTQZDPGASEPW4CQP24Y7GH` (after 3d-1)
   - 3d-3 Occupations and Focus — `01M8CTR04JCJ1ZDSY6C0JEMPF6` (after 3d-2)
   - 3d-4 Assets, Businesses, Hobbies, Habits, spending — `01M8CTR0VNH2FBRHP6EHP119FT` (after 3d-3)
   - 3d-5 Afterlife Money — `01M8CTR1JXQTJBSVRZV1800SCK` (after 3d-2)
   - 3d-6 Money UI — `01M8CTR2A6ZH9Z934BTTMF16MA` (after 3d-4 and 3d-5)
2. Phase 3e Residence & migration — `01M8CTRG7VEPWVJYSHGA2Q8VSA` (after 3d-6); phase 3f Causes of death — `01M8CTRGZJ4BE7BQJ11PJ590AV` (after 3d-4).
3. Then 7, 8, 9, 10 per the table below.

**Known gaps**
- After-death fairness (4b-2 review): the standing metric scores Souls without a Role as 0, and Toll-houses, Limbo and Barzakh have no Role, so bright Orthodox Lives look worse than they are. The balancesim check only logs Cosmologies with fewer than 40 Souls of a kind. Check Norse coverage in phase 9 because its floor is 0.5 and entry depends on Conversion, including the Ásatrú Anomaly added in phase 6g. Compare Role holders only or add a second measure, and fail when an expected Cosmology is skipped.
- Familiar Souls (5a review): the other Souls are recorded at Judgment, so a Soul's first Life never meets familiar Souls, while balancesim reports a rate as if it could; Dissolved/Abiding Souls still count as familiar and as lineages to be reborn into (decide whether a closed Soul's living lineage stays open); rebirth into one's own lineage reuses only the lineage's place and year, not its family.
- 5b: a Life alive at the End that holds 3 Imprints now still sees the Kalpa scene after dropping one (fixed by hand after review). A child recorded as 'no religion' in the USA is judged into Limbo while the Chronicle shows 'Không tôn giáo': check the default Faith of a no-religion birth per Territory.
- Balance: dark paths' worst 10% do not fall harder than bright ones yet (reported as KNOWN GAP in `make check-slow`, tuned in phase 9).
- Wall-time checks (`make check` budget, the balance run) swing with machine load; the balance run warns above 60 s and fails above 120 s.
- `make check` takes 34–41 s after running its steps in parallel and trimming the slowest tests; history cards are gated by their brief bucket before their `when`, so phase 6 cards should not slow the simulations much. The balance run in `make check-slow` takes ~105 s under parallel load (warns above 60 s, fails above 120 s): watch it during phase 6.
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
| 6 | Content waves | Historical events and Pursuit content per Territory and era (wars, famines, revolutions, colonial rule, partition…), more dark and bright paths, Anomalies, historical figures in the Afterlife (died before 1950). Several waves, each a ticket; LLM-drafted, human-reviewed | 20 | ⏳ 6a–6g drafts landed, review pending |
| 3d | Money, Occupations & spending | Identity at birth (sex per ADR 0006, culture-structured names, Temperament, Gifts); Money as the truth with Wealth derived (ADR 0005); period currencies with inflation and redenominations; income, cost of living, debt, inheritance; Occupations with rank ladders, job offers by sector shares, Credentials, retirement, Focus; Assets, Businesses, Hobbies, Habits and the Spend & invest panel (bright and dark); Afterlife Money per Cosmology (Islam left out); money panel UI. Child tickets: 3d-0 identity → 3d-1 economic data → 3d-2 Money engine → 3d-3 Occupations + Focus → 3d-4 Assets, Businesses, spending, Hobbies, Habits; 3d-5 Afterlife Money (after 3d-2); 3d-6 UI (after 3d-4 and 3d-5) | 15 | ⏳ tickets created |
| 3e | Residence & migration | Rural/urban Residence by urbanisation rate; migration between Territories with content (card or spend, risky illegal routes); history cards follow the Territory of Residence (needs an ADR) | 5 | ⏳ ticket created |
| 3f | Causes of death | Cause drawn from the Territory–era cause-of-death mix, shifted by Habits and Occupation; shown on the death line and read by Judgment | 2 | ⏳ ticket created |
| 7 | Accounts & persistence | Guest → OAuth upgrade (Google/Discord), save sync, share/replay a Life by seed | 3 | ⏳ |
| 8 | UX & visual design | Visual polish on top of the scene renderer, onboarding, content warning, accessibility, mobile layout, PWA install; life map, birth-cohort survival curve, Territory–year facts panel, history-notes toggle (off by default); controls: to next decision, auto mode, light/dark theme | 4 | ⏳ |
| 9 | Playtest & balance pass | Bulk-simulation tuning across all paths and Cosmologies (incl. the known gap: dark paths' worst 10% must fall harder than bright ones — today the floor is set by early deaths, so the rule is reported, not asserted), pacing check (≈18 min Life, comparable Afterlife), bug bash | 5 | ⏳ |
| 10 | Launch | Single Go binary with embedded web, managed Postgres, Docker, Fly.io/VPS, monitoring, credits/licenses page | 3 | ⏳ |
| | **Total** | | **131** | |

Completed phase weight: 74 / 131 ≈ 56%.

### Order and dependencies

- 4a needs 3a (Deeds, Figures). 4c needs 4a. 4b needs 4a and 4c (its Role content), and runs after 6t (its content goes through the review pipeline) and 8a (its cards carry scene tags): order 6t → 8a → 4b.
- 5a needs 4a (Rebirth Gates, Imprints) and the Figures roster (lineage, Veneration).
- 5b can run in parallel with 4b (world data only).
- 6 can start after 3b for Life content; Afterlife content waves start after 4b.
- 3d runs after phase 6 (its `wealth:` → `money:` migration touches every content file) and before 9; design in `docs/game-design.md` (Money, Occupations and spending; Identity, daily life and the gaps against the genre). 3e runs after 3d; 3f after 3d-4 (it needs Habits).
- 8 can start any time after 4a; 9 and 10 come last.

## After MVP

Not scheduled; ordered roughly by expected value.

1. **English localization** (content is Vietnamese-first; i18n keys exist from day one).
2. **Full Islam and Norse Cosmologies**, plus cross-Cosmology Anomalies. Goal: Islam as rich in content as the other Faiths, including its own Afterlife Money (left out of phase 3d).
3. **More countries/Territories** (e.g. Japan, Korea, France, Germany, Indonesia, Nigeria, Brazil), each a data + content wave.
4. **Player influence on the World Line** (a powerful enough Life shifts the 2025–2075 scenarios for its Soul).
5. **Steam (Tauri) and mobile (Capacitor) packaging.**
6. **Social layer**: shared Chronicles, comparing Cycles, possibly meeting other players' Souls.
7. **Content packs** as the only monetization (never selling RNG advantages).
8. **Era before 1850** or a surreal far-future era beyond 2075.
9. **Music and sound**: gamelan or đàn bầu matching the shadow-puppet stage.
