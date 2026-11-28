# C'est la vie: settled design

Summary of decisions from the grill session on 2026-11-25. Terms follow `GLOSSARY.md`; hard-to-reverse decisions live in `docs/adr/`.

## Vision

A life simulation inspired by the "live a random life drawn from real statistics" genre (reference: 1in8b.life), differing in three ways:

1. **Norm-breaking choices do not inherently lead to bad outcomes.** Dark paths have expected success comparable to bright paths.
2. **Afterlife and the Cycle.** Life → Afterlife → Life…, each phase affecting the others, looping endlessly until the player chooses to end it.
3. **Controlled surrealism.** The earthly world follows history with rare Anomalies; the Afterlife is fully surreal.

The game builds openly on 1in8b and must beat its UI (ADR 0010): its patterns, layout and features may be reused; its text, names, art, logo, palette and civil-registry voice may not. The UI design system is `docs/ui-design.md`.

## Platform & architecture

- Responsive web + PWA first; package for Steam (Tauri) / mobile (Capacitor) later.
- Server-authoritative Go engine with seeded RNG (ADR 0001). The `engine` package is pure, with no I/O.
- Frontend: React 19 + Vite + strict TypeScript, Tailwind v4, Motion, TanStack Query.
- API contract: ConnectRPC (protobuf, `buf`), generating types for Go and TS.
- Storage: PostgreSQL (`pgx`, `sqlc`, `goose`). Each Life stores seed + choice log + content version + snapshot, and can be replayed exactly.
- Accounts: anonymous guest (device token), upgradable to OAuth (Google/Discord) for sync.
- Deployment: one Go binary embedding the built web app + managed Postgres, Docker, Fly.io/VPS.
- Monorepo: `server/`, `web/`, `content/`, `proto/`, `tools/`.
- No monetization in MVP; later content packs are possible, **never sell RNG advantages**.

## Scenes and graphics

- Every year and every card is shown as a **pixel-art diorama** (ADR 0009): the setting of the Territory and era, with the Figures of the roster at their age in front of it. The palette, composition and sprites are this game's own and are never drawn from 1in8b art (ADR 0010).
- Figures' costume and silhouette follow the Territory and era (áo dài/khăn đóng, Qing robes, sari/dhoti, Western dress, period uniforms).
- Depth is shown by shadow: near Figures are drawn in colour, far Figures are dark, colourless silhouettes (never blurred).
- In the Afterlife the light colour follows the Realm (Underworld cold blue, Hell red, Heavenly Court gold) and the backdrop changes. Decision cards appear as the narrator's line at the lower edge of the scene; all motion is off under reduced motion.
- Drawn from a sprite atlas kept apart from the renderer, so hand-drawn sprites can replace it later.
- A **portrait** sits beside the name in the identity block. In a Life (and at Judgment and on the death screen) it is the player at their age band (child, teen, adult, elder), in the Territory–era costume, or in the work outfit of their Occupation while they hold one; every Occupation names one outfit from a short list (farmer, worker, office, trader, soldier, clergy, healer, student, underworld, artist…) drawn in an old and a modern cut and tinted by the Territory costume. In the Afterlife and at the Rebirth Gate the identity block shows the Soul: a sprite per Role, a rank marker (none, headgear, headgear with gold trim, a halo while reigning) or a faint wandering spirit without a Role, lit by the Realm, translucent during a crossing.
- The engine sends a **scene descriptor** with every year and card (Life: setting by Territory and era, time/season/weather, Figures from the roster at their age, Pursuit props, event overlays; Afterlife: Realm backdrop and depth, Soul by Role and rank; crossing: mortal scene tinted ghostly, the Soul as a translucent shadow). Cards may add scene tags from a vocabulary checked by contentlint.

## Content

- Content is declarative YAML + expr-lang conditions, with a schema and a linter (ADR 0003). Heavy statistical systems (mortality, income, birthplace, war) are Go code reading data tables.
- LLMs only help draft content offline, reviewed by a human; no runtime content generation.
- **MVP content target** (~1,300 cards): ~15 historical/context events for each of 54 buckets (9 Territories × 6 periods: 1850–1900, 1900–1945, 1945–1975, 1975–2000, 2000–2025, 2025–2075) ≈ 800; six more paths (e.g. monk, spy, human trafficker, artist, revolutionary, healer) ≈ 150; Afterlife, Roles and Anomalies ≈ 350.
- **Variety measure**: two random Lives of the same Territory and period share under 30% of the cards they saw (measured by `balancesim`).
- **Content pipeline**, four layers: (1) a sourced fact brief per bucket, AI-drafted and skimmed by a human, which the drafts must follow; (2) machine checks: `contentlint` and `balancesim`; (3) a separate AI pass that reads only wording (AGENTS.md rules) and historical accuracy against the brief; (4) human review. Every card carries a status: `draft` (new), `checked` (passed the AI pass of layer 3) or `reviewed` (approved by a human). The release gate (`make content-release`) requires sensitive cards (Vietnamese politics, religion, sex, children, genocide) to be `reviewed`, every other card to be at least `checked`, and in each group (brief bucket, or file when a card follows no brief) at least 20% of the cards `reviewed`; a group with a card a human flagged must be reviewed in full; one content editor on the team owns tone and wording; a dev-mode review page lays cards out like in-game cards, with approve/flag and a per-group "20% sample" filter showing exactly the cards a human still has to read.
- i18n from day one; Vietnamese is the source language, English later.
- Rated 18+. Crime, drugs, prostitution, violence, war, genocide, slavery… are allowed in narrative form with real consequences; sex is allowed but never described explicitly. Forbidden: any sexual content involving minors, and real-world how-to instructions (drug synthesis, weapons). Content warning at game start.
- Hells are vivid but not gore-driven: punishments follow folk temple paintings and Dante in short, evocative sentences, without lingering on bodily destruction; play time goes to what the Soul does there (endure, bargain, escape, climb, become a torturer), not to torture for its own sake.

## World

- Time span 1850–2075. The past (≤2025) is fixed. 2025–2075: UN WPP 2024 medium-variant baseline + authored scenarios drawn by probability; each Soul draws a fixed World Line. In MVP the player cannot change the World Line.
- Data per Territory–year, each value with a source and an `estimated` flag; gaps interpolated/estimated; "true to the spirit of the era". Sources: Gapminder, HYDE, Maddison, Clio-Infra, HMD, OWID, UCDP/COW, UN WPP. Territories are tied to Polities that change over the years.
- MVP: 6 countries (Vietnam, China, USA, UK, Russia, India) as 9 Territories.
- Vietnam is split into four Territories (North = Tonkin; North-Central = Thanh Hóa to Quảng Bình; South-Central = Quảng Trị to Bình Thuận with the Central Highlands; South = Cochinchina), so each has exactly one Polity per year across both the colonial split (French Cochinchina vs. protectorates from 1862) and the 17th-parallel partition (1954–1975). The other five countries are one Territory each, within modern borders.
- Polities are named neutrally by their historical names (e.g. State of Vietnam, Republic of Vietnam, Democratic Republic of Vietnam) and described by facts only; no side is taken and no self-censorship is applied.
- Birth Standing is drawn at historical rates: slaves (USA before 1865), serfs (Russia before 1861), castes including Dalit (India), persecuted minorities (Jews in Imperial Russia, Native Americans, Hoa in Vietnam…). A low Standing never fixes the outcome: escape, revolt, wealth and dark paths stay open.
- Child mortality stays true to the data (30–45% under-5 deaths around 1850). A child death leads into a full Afterlife with Realms specific to children who died young (Limbo, child spirits…).
- Default first-Life birth: the year is drawn uniformly over 1850–2075, then the Territory is drawn by real births in that year. The player can still pick the year when creating a Soul.

## Life

- Time runs in real time, year by year, like 1in8b (1×–16×, pause, auto mode). The server simulates up to the next decision and returns the event stream; the client plays it back on a clock. Decision cards always stop the clock; no penalty for hesitating.
- **Two streams per year** (phase 9c, 2026-11-28, modelled on 1in8b's density). Decision cards keep their phase 9 pacing, one every 2–3 years. A second stream of **Moments** fills the ledger with at least 2 lines a year on average:
  - **Moment cards** (`content/moments/*.yml`, schema `moments.schema.json`): small passive lines of everyday life with no choice. They are banded by age, can be generic or tied to a Territory and era, and carry only tiny nudges (±3 stats, ±0.1 years of income). The engine draws 1–3 a year.
  - **System lines** built from data the engine already holds:
    - birth-cohort survival milestones;
    - family events (a birth, marriage or death among the Figures, a change of work);
    - money milestones;
    - sourced statistic lines from the Territory–year data and briefs.
- First Life's birthplace: drawn from real births of that year, normalized over Territories that have content (year drawn uniformly, see World); the player may pick year/Territory when creating a Soul. From the second Life on, the Afterlife skews the distribution. Rebirth year is decided by the Realm/Judgment, anywhere in 1850–2075 (the Afterlife is outside time).
- Core stats 0–100: Health, Happiness, Relationships, Knowledge. Resource: Money, with Wealth (era-adjusted) derived from it (see Money, Occupations and spending). Plus: Power, Renown (can be negative), Heat (cools down), Underworld ties. Stats raise odds; they never decide outcomes.
- **Stats fade (hedonic adaptation, ADR 0013).** Happiness and Relations do not pin at 80–100: at the start of each year they drift toward a baseline. `baseline = clamp(base + Σ delta of the shifts whose when holds)`; above it, `v −= round((v − baseline) × gain_fade)` (about half of a gain is gone in a year, most in two); below it, `v += round((baseline − v) × loss_recovery)` (a loss heals more slowly, so hard things linger). Shifts read lasting state only, never this year's events: Temperament, the Focus in force (a family Focus raises the Relations baseline), a living partner's bond, living alone, and facts such as widowed or divorced for a few years (`fact_age`). The drift is deterministic, writes no ledger line (the bars just move) and leaves the ledger tone to the events' own effects. Health, Knowledge and Devotion do not fade here. All numbers live in `content/life.yml` `adaptation`; the formula is in `server/internal/engine/adaptation.go`.
- Outcomes are probability tables of consequences. Dark actions: odds depend on skill, Underworld ties, Heat and the Territory–year context (rule of law, corruption, war). Failure has many branches (bribery, flight, switching sides); arrest is one branch, not an endpoint.
- No total score. A Life ends with a multi-axis Legacy, separate from Judgment.
- Agency besides decision cards is the **Pursuit**: one main and at most one secondary Pursuit (study, trade, gang, religious life, family…), kept across years until the player changes it (any time, even while the clock runs). Each year it decides which stats and Skills grow and unlocks Pursuit-specific events and cards. Available Pursuits depend on age, Birth Standing, era and Territory.
- **Skills** (0–100), grown by Pursuit and experience: Scholarship, Commerce, Combat, Craft, Persuasion, Deception, Stealth, Spirituality. Dark Skills are first-class, equal to bright ones.
- Each Life keeps a roster of about 20 persistent **Figures** (parents, siblings, spouse, children, close friends, enemies, accomplices, patrons), each with name, age, alive/dead, attachment and loyalty. They age, die, betray and have children; accomplice loyalty matters for dark paths. The roster is the base for Veneration, rebirth into the family and meeting familiar Souls.
- Choices show a qualitative risk (low / medium / high / reckless), never exact percentages; after the roll, one line explains why (e.g. "high Heat + an incorruptible judge").
- Pacing: about 15 seconds per year at 1× (a 70-year Life ≈ 18 minutes plus decision pauses), up to 16×; on average one decision card every 2–3 years (25–35 per Life), denser in turning-point years (war, marriage, arrest).
- Legacy axes: wealth, power, longevity, happiness, lineage, historical mark. Infamy counts toward historical mark exactly like fame.
- `balancesim` reports median Life years and decision cards for each Pursuit. The 1× play-time estimate adds five seconds per decision card to the 15 seconds per Life year. The pacing check expects a 70-year equivalent to take 15–22 minutes.
- Lineage counts child Figures. The original single-Pursuit simulation recorded zero lineage on Daily, Study, Faith and Revolutionary because those Pursuits offer no spouse encounters of their own. When a Pursuit offers no spouse encounters, the simulation takes Family as a secondary Pursuit when available in half of the sample. The monk sample models celibacy with a single active Pursuit, so its lineage stays at zero.
- Historical mark reflects the magnitude of a Life's Renown. The Revolutionary path previously awarded no Renown on its own cards, leaving historical mark at zero through P90 in the simulation. Public outcomes, such as publishing an article, now award Renown.
- Phase 3 proves balance with 3 bright paths (exams/civil service, trade, military) and 3 dark paths (organized crime from runner to boss, corrupt official, con artist), playable in every era and Territory.
- Balanced by bulk simulation (`balancesim`), for each bright/dark pair:
  1. composite Legacy median within ±10%;
  2. dark spread 1.2×–2.0× the bright one (a ceiling so dark paths are not a pure lottery);
  3. tails: dark P90 above bright P90 (higher ceiling) and dark P10 below bright P10 (harder falls);
  4. axis profile: the dark path wins on wealth or power and may lose on longevity, lineage or happiness.
  After phase 4b also: 30–70% of dark Lives are never caught, and no Cosmology punishes dark Lives systematically (at least one treats them equal or better).
- No shared morality stat; a Life records neutral Deeds and the Faith interprets them (ADR 0002).
- **Household context** (ADR 0013): a derived per-year view so a line never contradicts the state. `when` reads `home.with` (the Figure roles living under the same roof), `home.parents`, `home.partner` (`none`, `dating`, `spouse` or `apart`), `home.children_here`, and the booleans `abroad` (Territory differs from the Territory of birth), `in_school` (a schooling plan is pending, or primary/lower stage at that age and not dropped out), `in_service` (Occupation army service), `in_prison` and `in_care` (no cards set them yet). Parents and siblings share the roof only while the Life is under the household leave age and not abroad; partners and children follow the `apart_from` facts. Contentlint checks a table of phrases (remote calls, *vợ/chồng*, school words, parents rejoicing or mentioned) against the card's `when` and fails on a line without a matching guard.
- **Illness arcs and social ties in mortality** (ADR 0013 decision 4; every rate is data in `content/life.yml`, `illness` and `mortality_modifiers.social_ties`). The death hazard stays the Territory–year table scaled by Standing, income and Health. On top of it:
  - *Arc.* A sudden death draw whose cause is a disease's `from` cause (cancer, lung cancer, cardiovascular, liver disease, other) may instead start that disease's arc, with the disease's `share` at an eligible age, sex, Territory and year. The cause mix stays the source of truth: an arc is how a long-illness cause plays out. Symptoms line → after the disease's delay, a planned diagnosis card (`content/events/illness.yml`) where the Life picks the care (none, traditional, standard, intensive; the modern two only from the disease's `care_from` year) → treatment years with a yearly cost (years of median income, lowered where public health care exists) and Health loss → remission (survivor, a lasting small hazard) or death with the arc's cause. While active, the arc adds a yearly death chance (`death_chance`, growing by `escalate` per year, scaled by the care) and fixes the death cause. State is Life facts (`illness`, `illness_stage`, `illness_care`, `illness_early`, `survivor`) plus two engine fields, so replay rebuilds it; the draws use their own streams.
  - *Check-up and screening.* The lifestyle group "Khám sức khỏe" (`checkup`, from 1950) finds hidden chronic conditions much sooner and may catch a screenable arc early (higher remission, lower death chance, no symptoms phase).
  - *Chronic conditions.* Hypertension and diabetes start unseen, raise the hazard until they are found (at a check-up, or by chance), then raise it less. The "Ăn uống" lifestyle group scales the hazard and the onset (`risk_mods`).
  - *Social ties.* After 60, no living spouse or partner, no living child, neither, and low Relations each multiply the hazard (capped), about one to one and a half years shorter for a Life with no ties.
  - Moments (`content/moments/illness.yml`) colour treatment, decline, survival, check-ups and loneliness; they read the facts. Assisted dying (ADR 0013 decision 10) will attach to this arc later.
- Rare Anomalies (past-life memories, meeting familiar Souls, divine intervention), mostly triggered by Imprints.
- Rebirth into one's own descendants or meeting old Souls is possible, rare and weighted; limited to the player's own Souls, no multiplayer in MVP.

## Money, Occupations and spending

Settled in the grill session of 2026-11-27 (ADR 0005). Planned as phase 3d, after phase 6.

- **Money is the truth, Wealth is derived.** The engine counts Money (net worth and debts) in constant international dollars. Wealth (0–100) is the percentile of that Money within the Territory–year society, so existing `when` conditions keep their meaning. Content writes changes as `money: N`, in years of the Territory–year's median income. All `wealth:` effects are migrated once to `money: N/10`, and contentlint rejects new ones.
- **Display**: the currency that circulated in that Territory and year, at nominal prices with historical inflation, including hyperinflation. On a redenomination or a currency switch, balances convert and an event line shows the rate (e.g. "10 đồng cũ = 1 đồng mới"). A secondary line shows the value in today's dollars. Currency, redenomination and price-level tables live in `tools/worlddata`, with sources and `estimated` flags.
- **Money panel**: net worth; yearly and monthly income; income rank within the Territory (no world rank, since the data cover only six countries); change since last year and savings; Assets; getting around; an estimated budget breakdown (food, housing, transport, health, other, savings), with shares following Engel's law.
- **Income**: children show household income from their birth income fifth (the family's situation, not their own pay). Adults earn the Territory–year median income × the multiplier of their Occupation rank, scaled by the Occupation's main Skill, plus Asset yields, plus or minus events. The birth fifth is only a starting point.
- **Children own no household money** (ADR 0011). The household's wealth is kept apart from the Life's own Money and only shows as the family situation ("Gia cảnh", "Thu nhập gia đình · nhóm n/5"); the Money panel shows net worth as "—" with "Vẫn sống cùng bố mẹ" while the Life has nothing of its own. Own Money comes only from the Life's own work (child labour, part-time, later an Occupation), a gift from the family on leaving home at `household.leave_age` (sized by the income fifth, in years of the Territory–year's median income), an inheritance when a parent dies (a share of the household's wealth, split with the living siblings), and event cards. A child's Wealth follows the family's standing (the household's wealth plus anything of its own), so Legacy is not distorted; it is the Life's own Money alone from the day it leaves home. A child cannot go into debt: a cost beyond its own cash falls on the household, and the Spend dialog only lets it pay from its own money.
- **Cost of living** is deducted automatically each year. A Life below subsistence loses Health and Happiness, and cards such as selling land, borrowing or stealing become more likely.
- **Occupations**: a concrete job within a Pursuit, with a rank ladder; the same shape as an Afterlife Role. Job offers (2–4) appear at working age, when unemployed, or when the player looks for work. They are filtered by age, Skills, Credentials, Birth Standing, era and Territory, and weighted by the Territory–year's agriculture/industry/services employment shares. The player may also apply anywhere, at lower odds. Promotion is checked yearly (main Skill, years at rank, Relationships, patron Figures, and Heat for dark jobs) and reported on a card with a reason. There is also demotion, dismissal, and job loss from historical events. Retirement and pensions follow the Polity and era; without pensions, old age relies on savings, children or a Business. The six proof paths of phase 3b become Occupation ladders. MVP target: 60–95 Occupations (the schooling arc adds the degree professions) with 3–6 ranks each, about a third dark or grey.
- **Credentials** open some Occupations and ranks. They are valid only where and when they are recognised (e.g. Confucian exam degrees after 1919). They are earned through study or a night-school spend, and can be bought or forged (a dark spend with a risk of exposure). Degrees of the schooling ladder (lower secondary, a bachelor's degree per field, master's, doctorate) are `academic` Credentials: they are earned only through the schooling cards (ADR 0012, third arc), never studied for, bought or forged, and the passport lists only the highest rung held.
- **Business**: an enterprise owned rather than worked for. It is opened with capital (Money or a loan) through a decision card. It has a size that grows or shrinks and yearly profit or loss (Commerce, the Territory–year economy, events), and it can be sold, go bankrupt, be nationalised or seized, or be inherited. Dark Businesses (gambling den, brothel, smuggling ring, laundering pawnshop) are on a par with bright ones: higher profit, more Heat, raids. MVP target: 20–30 Business kinds.
- **Assets**: a declarative catalogue (rice fields, house, buffalo, boat, bicycle, motorbike, car, shop, gold, shares…). Each has a price, a yearly yield or upkeep, optional effects, and era/Territory conditions; some are means of getting around. Assets can be lost through historical events written as content (land reform, collectivisation, nationalisation, socialist transformation 1975–78, the 1929/1997/2008 crises). There is no simulated stock market.
- **Spend & invest panel**: a catalogue of spending options in content YAML (`when`, price in median-income years, effects, qualitative risk for dark options, recorded Deed, how often it can be taken). It can be opened at any time and stops the clock while open, with no penalty for taking time. Auto mode just lives on its income. Dark spending (bribing officials, buying off witnesses, keeping henchmen, buying weapons, laundering, loan-sharking) is on a par with bright spending and checked by `balancesim`.
- **Debt**: lenders by era (relatives, landlords and moneylenders, rotating credit circles, banks, modern credit, loan sharks), with interest. Default branches into seizure, flight, working off the debt, or being hunted by dark creditors; prison is one branch among them.
- **Inheritance**: at death the estate goes to heir Figures (spouse, children). It raises their Wealth in the lineage simulation, and therefore their offerings and the birth fifth of a rebirth into the lineage.
- **Afterlife Money**: each Cosmology has its own Money, never converted to or from mortal Money. Underworld – Six Paths: spirit money (minh tệ, absurd Hell Bank denominations), full depth. Christianity: obols (Dante's Charon) plus masses and indulgences in Purgatory. Norse: gold rings (thin). Islam: none for now. It comes from descendants' burnt offerings (scaled by each living descendant's Wealth; Veneration stays a separate resource), from a funeral endowment scaled by the estate, and from Role and Pursuit earnings. It is spent through the same panel, on Realm-specific options: bribing guards or Judges, passage at Naihe Bridge, a better Rebirth Gate option, buying off Meng Po, guides between Realms, buying a rank. It raises odds and never decides outcomes. Judgment never reads it; bribery is a Deed. Leftover Afterlife Money is lost at rebirth.
- **The material world by era** (ADR 0013, decision 5). `content/material.yml` holds, per Territory, authored anchor years (interpolated linearly by the loader, estimates marked `estimated: true`, source `material_estimate`) for the share of households with electricity (town and country), a bank account, TV, fridge, computer, landline, mobile phone and internet, plus the years a stock exchange is open to private buyers and the state allocates urban housing (waiting lists). It is hand-authored rather than generated by `tools/worlddata` because the series are a few anchors each, and the probes treat every file in `content/world/` as a generated Territory table. A Life draws, once per home (at birth and again on every move between Territories or between town and country), one number per item from its own RNG stream; the home has an item in a year when that number is below the year's share, so a home gains an item exactly when adoption passes its number. Appliances need electricity, and are as common among powered households as they are nationally; a bank account follows electrification, and wages paid outside farming raise its odds (`rules.formal_pay_bank_factor`). `when` reads `home_has.electricity|tv|fridge|computer|landline|mobile|phone|internet|video_call`, `bank`, `stock_market` and `state_housing`; Moments such as phone messages, video calls and watching TV are guarded with them. **Savings** (Lối sống, "Giữ tiền ở"): bank deposits, bonds and funds need a bank account, shares and funds also an open exchange; a Life without an account keeps cash, which earns nothing. **Crisis years**: when a Territory's price level rises by at least `crisis.inflation` in a year (world data `price_level`), cash and bank savings lose the share of their value the rise took away (at most `crisis.max_loss`), while "Giữ vàng hoặc đô la", shares and property funds (`keeps_value`) keep theirs. State housing: in its years a town household cannot buy a house; a draft Moment tells of the waiting list. Not done yet: showing owned appliances in the Money panel's "Những thứ bạn có" (needs a proto field).
- **Legacy and balance**: the Legacy wealth axis stays Wealth at death. The bright/dark balance rules are unchanged and must still pass.

## Identity, daily life and the gaps against the genre

Settled on 2026-11-27 after comparing against the reference genre's play screen.

- **Sex** (ADR 0006): drawn at birth from the Territory–year's sex ratio at birth. It shapes mortality, Occupations, Credentials, conscription, property, marriage and cards (`when`), but never fixes the outcome. Text still says *bạn*.
- **Name**: the protagonist has a name drawn by Territory, era, sex, Faith and Birth Standing, from the same generator as the Figures. The player may rename it when creating a Soul. Name data must be rich (see the name system below).
- **Name system**: one generator for the protagonist, Figures and simulated descendants, structured by culture. Vietnam: family + middle + given name, with the middle name following sex and era (*Văn*/*Thị* before 1975) and denser Sino-Vietnamese names in the 19th century; Hoa in Vietnam carry Chinese-style names. China: mostly one-character surnames at real frequencies, era-marked given names (*Kiến Quốc*, *Vệ Đông* after 1949). Russia: given name + patronymic + surname with gendered endings, including 1920s Soviet names. India: by Faith (Hindu, Muslim, Sikh, Christian), caste or community, and region. USA/UK: given name + surname by decade frequency, with slave and freedmen names by Birth Standing. Surnames pass down the lineage (children take the father's surname; in the UK/USA a wife takes her husband's by the custom of the time). Sources: US SSA baby names (1880–, public domain), England and Wales ONS baby names (1996–, OGL) plus sourced historical lists; Vietnam, China, Russia and India use published surname-frequency tables plus sourced, AI-drafted, human-reviewed lists flagged `estimated`. Data lives in `content/names/<territory>.yml`, generated where open data exists. contentlint enforces at least 150 given names per Territory × period × sex (80 in thin cells) and at least 100 surnames per Territory. In Vietnamese text Chinese names use the Sino-Vietnamese reading (*Lý Kiến Quốc*), Russian names a common Latin transliteration, and English and Indian names stay as written. Chinese names are stored with characters, Sino-Vietnamese reading and pinyin, and the English localisation must use pinyin.
- **Temperament and Gifts**: one Temperament (5–6 kinds) and 0–2 Gifts are drawn at birth, so even a first Life has its own traits. Imprints add on top.
- **Focus**: a third layer beside the Pursuit and the Occupation. It sets where this year's time goes, can be changed any time, and has mild effects. The offered set is age-banded and content-driven (`content/focuses.yml`): none before 6; 6-17 chores, study (only where schooling is plausible), friends, sports, hobby, child labour or part-time work (only where plausible); 18-64 work, balance, family and friends, health, self-improvement, hobby; 65+ a gentler set. A chosen Focus that no longer fits the age falls back to the band default.
- **Hobbies** (up to three, with levels, taken up through the Spend panel) and **Habits** (tobacco, alcohol, opium, gambling), with a chance of addiction, Health and Money costs, and quitting cards.
- **Residence and migration** (phase 3e, after 3d): a rural/urban Residence weighted by the Territory–year urbanisation rate. Lives can migrate between Territories with content (1954 North-to-South, boat people, contract labour to Cochinchina or New Caledonia, Irish emigrants…), by card or by a "move" spend, with risk on illegal routes. After migrating, history cards follow the Territory of Residence instead of the Territory of birth; this changes the brief gating rule and needs an ADR when 3e is designed.
- **Cause of death**: drawn from the cause-of-death mix of the Territory and era (cholera, tuberculosis, war, road accidents, cancer…), shifted by Habits and Occupation. It is shown on the death line and read by Judgment (dying in battle, the wrongly dead). Separate ticket after 3d.
- **Side panels** (phase 8): a life map (one square per year, coloured by Happiness, outlined at life expectancy); a survival curve of the birth cohort with milestone lines ("97% of those born with you are alive"); a Territory–year facts panel with sources. Inline sourced "history notes" in the feed sit behind a toggle that is off by default, so they do not break the shadow-play mood. No "born in the same second" peers.
- **Controls** (phase 8): "to next decision", auto mode, light/dark theme. Music (gamelan or đàn bầu, matching the stage) comes after MVP.

## Afterlife

- As complex as a Life, sharing the same engine with different data: the Realm's own time (on the same clock), Cosmology-specific stats + a shared "past-life memory" stat, inhabitants and factions, movement between Realms of the same Cosmology (crossing Cosmologies only via Anomalies), a second death that never erases the Soul: it forces an immediate rebirth through a forced Rebirth Gate with a heavy negative Imprint (e.g. a shattered soul: past-life memory wiped, frail health). Target length comparable to a Life. The Afterlife reuses the Pursuit mechanic with Realm-specific Pursuits.
- Norm-breaking choices in the Afterlife are not inherently punished either.
- Every Realm has a Rebirth Gate (chosen at a cost, or forced). A chosen Gate offers 2–3 concrete rebirth options (e.g. "a fishing village in Cochinchina in troubled times", "a mandarin household in late-19th-century Tonkin", "a US city in 2040"), each with a stated cost; a better Afterlife gives more and better options; a forced Gate gives one random option. The exact year and Territory are still drawn within the chosen option. A Soul may Abide.
- Veneration: descendants keep being simulated in the background after death; worship/prayers/masses become Afterlife resources; extinct or forgotten lineages leave the Soul starving.
- Afterlife results: Imprints + rebirth conditions. A Soul holds at most 3 Imprints; each lasts 1–3 Lives then fades; some are negative and some mixed (e.g. "obsessed genius": Scholarship up, Happiness down). Gaining a fourth means the player drops one of their choice.
- Watching the living: an Afterlife Pursuit that spends Veneration to bless or haunt living Figures (descendants, old enemies) — built in phase 5a with descendant simulation.
- Historical figures only if they died before 1950; no political judgment of real modern Vietnamese figures; after that cutoff use fictional archetypes. (Religious figures are not limited: see Afterlife Roles.)

### Afterlife Roles

- An **Afterlife Role** is an Afterlife Pursuit with a rank ladder, travel rights and its own quest lines and way of life. Examples:
  - Underworld: hungry ghost / wandering spirit → demon servant → soul-collector (Black and White Impermanence) → Judge → Yama.
  - Christianity: lost soul → demon → prince of Hell; guardian angel on the Heaven side.
  - Norse: Einherjar → Valkyrie; draugr on the Hel side.
  - Hinduism: preta → Yamaduta.
- Entry depends on Judgment and conditions (e.g. starving or unvenerated → hungry ghost; a powerful cruel Life → recruited as a demon). Starting at the bottom never closes the top (ADR 0002).
- Travel rights depend on Role and conditions: own Realm, other Realms of the same Cosmology, and the **mortal world** (wandering spirits in the seventh lunar month, soul-collectors fetching the dying, demons possessing the living, Valkyries choosing the slain).
- **Mortal time while dead**: the mortal world keeps running from the death year, one Afterlife year = one mortal year; a crossing sees that year with descendants and enemies at the right age. Rebirth can still target any year in 1850–2075.
- The top of a ladder is reachable but rare and long. Reigning is playable (trials, power struggles, resisting overthrow) and ends by leaving through a Rebirth Gate, by Abiding on the throne, or by being overthrown (forced rebirth). Judging the player's own other Souls is post-MVP.
- **No limit on sacred figures**: any religious figure (God, Jesus, the Buddha, Muhammad, Allah, saints, gods) may appear as a character or be part of a Role ladder, and Islam has Roles like every other Faith.
- Reaching Buddhahood/Nirvana is a variant of Abiding (leaving the Cycle), not a Role.

### End of the Three Worlds

- At the last year of the timeline (2075 for now) the **End of the Three Worlds** happens: an event that ends the mortal world, the Afterlife and the heavens together. It moves to the new last year whenever the timeline is extended. Lives alive in that year and Afterlives whose mortal time reaches it meet it.
- Outcome: a **Kalpa** turns. Every Soul survives; the Kalpa counter goes up by one; the timeline restarts at 1850 and every Soul draws a new World Line. Souls present at the end play a dedicated scene and choose either to cross the Kalpa (rare Imprint "Kalpa-crosser") or to use the collapse of the three worlds to Abide or reach Buddhahood — an exit from the Cycle that only opens then. Memories of a former Kalpa feed Anomalies (e.g. remembering a world that had a year 2075).

### Cosmologies

| Cosmology | Faiths | MVP depth |
|---|---|---|
| Underworld – Six Paths | Buddhism, folk religion/ancestor worship, Hinduism | Full |
| Abrahamic | Christianity (Catholic Purgatory), Islam | Christianity full, Islam thin |
| Norse | Ásatrú (via Conversion) or Anomaly | Thin |
| Atheism | — | Dissolution |

### Realms of the first Cosmologies (phase 4b)

- **Underworld – Six Paths** (Buddhism, Vietnamese/Chinese folk religion, Hinduism):
  - each Faith has its own Judgment rules: the Pure Land is Buddhism's alone; devout Hindus rise to the heavens (svarga) and the rites of the living open the ancestors' realm (pitrloka);
  - the Underworld of the Ten Courts of Yama, where every Soul arrives and is tried, with the Homeward Terrace (looking back at home; the gate to mortal crossings) and the City of the Wrongly Dead (for unjust and early deaths, incl. children);
  - Hell of 18 levels (depth is a stat; climb or sink level by level);
  - Hungry-ghost realm; Asura realm (endless battle, where violent and dark Lives fare equal or better);
  - Animal path: a short Afterlife existence in an animal body (plough buffalo, guard dog, fish…) with its own events, then the Cycle goes on — not a full Life;
  - Heaven / the Jade Emperor's court; Ancestors' realm (rest for venerated Souls, shared with Veneration and the Hindu Pitrloka); Pure Land (the Abiding/Buddhahood exit);
  - Naihe Bridge and Meng Po's soup at the Rebirth Gate: drinking wipes past-life memory (default); refusing keeps it at a cost and feeds Anomalies in the next Life.
- **Christianity**: Heaven; Purgatory (Catholics only); Hell in nine circles (structure borrowed from Dante, public domain); Limbo for children who died unbaptized; the Orthodox aerial toll-houses as the Orthodox Judgment scene (one sin per toll-house); Protestants go straight to Heaven or Hell.
- **Role ladders**:
  - Underworld: wandering spirit / hungry ghost → demon guard (ox-head, horse-face) → soul-collector (Black and White Impermanence) → Judge → King of a Court → King of the Tenth Court (rules rebirth); Ksitigarbha appears as a character;
  - folk deities (for venerated Lives of merit): earth god → village tutelary god (Thành hoàng) → mountain/river god → official of the Heavenly Court → Jade Emperor;
  - Heavenly Court (for practitioners): heavenly soldier → heavenly general → immortal official;
  - Christianity, Hell: damned soul → demon → duke of Hell → prince of Hell → Lucifer; Heaven: saved soul → guardian angel → archangel; Purgatory: penitent soul with an atonement quest line that rises;
  - Islam (thin): Barzakh → one short ladder in Jannah and one in Jahannam; Norse (thin): Einherjar → Valkyrie; draugr in Hel.

## Cycle & meta

- Many Souls per account. Dissolution happens only when the player deliberately chooses atheism through a confirmed decision card (available any time during a Life) and the Life ends that way. A Life recorded as "no religion" at birth (common in post-1950 China/Vietnam census data) defaults to its Territory's folk religion/ancestor worship and goes to the Underworld.
- Devotion (0–100) measures how deeply a Life holds its Faith: raised by a religious Pursuit, rites and religious Deeds; it shapes Judgment (a lukewarm Christian leans to Purgatory, a devout Buddhist transforms karma more strongly) and how hard Conversion is. Dissolution and Abiding are player-chosen endings, not failures; finished Souls enter the Chronicle.

## Delivery

Phases, status and progress to MVP: see `docs/roadmap.md`.
