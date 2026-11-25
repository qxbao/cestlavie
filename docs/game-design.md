# C'est la vie: settled design

Summary of decisions from the grill session on 2026-11-25. Terms follow `GLOSSARY.md`; hard-to-reverse decisions live in `docs/adr/`.

## Vision

A life simulation inspired by the "live a random life drawn from real statistics" genre (reference: 1in8b.life), differing in three ways:

1. **Norm-breaking choices do not inherently lead to bad outcomes.** Dark paths have expected success comparable to bright paths.
2. **Afterlife and the Cycle.** Life → Afterlife → Life…, each phase affecting the others, looping endlessly until the player chooses to end it.
3. **Controlled surrealism.** The earthly world follows history with rare Anomalies; the Afterlife is fully surreal.

Do not copy the name, text or UI of 1in8b.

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

- Every year and every card is staged as a **shadow-puppet play** in the spirit of Javanese wayang kulit (reference: `docs/reference/wayang-kulit-reference.png`). One shared stage frames every scene: an ivory screen backlit by an oil lamp that flickers, a rail at the bottom where puppets are planted, gunungan (tree-of-life) shapes on both sides, a dark audience silhouette in the foreground. Each Life is one play on the stage of the Cycle.
- Figures are puppets in profile with jointed arms, visible control rods, perforated ornament the lamp shines through and painted fills with gold edges; their costume and silhouette follow the Territory and era (áo dài/khăn đóng, Qing robes, sari/dhoti, Western dress, period uniforms).
- Depth follows shadow-play physics: puppets pressed to the screen are sharp and coloured, puppets held back become larger, darker, blurred shadows; plus the screen backdrop and the audience foreground.
- In the Afterlife the lamp colour follows the Realm (Underworld cold blue, Hell red, Heavenly Court gold) and the backdrop changes; the stage stays. A new year pulls the old puppets down and plants new ones with a lamp flicker; decision cards appear as the narrator's (dalang's) lines at the edge of the screen; all motion is off under reduced motion.
- Drawn in code (SVG) from a part atlas kept apart from the renderer, so hand-drawn puppets can replace it later. Not pixel art, nothing resembling 1in8b.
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
- First Life's birthplace: drawn from real births of that year, normalized over Territories that have content (year drawn uniformly, see World); the player may pick year/Territory when creating a Soul. From the second Life on, the Afterlife skews the distribution. Rebirth year is decided by the Realm/Judgment, anywhere in 1850–2075 (the Afterlife is outside time).
- Core stats 0–100: Health, Happiness, Relationships, Knowledge. Resource: Wealth (era-adjusted). Plus: Power, Renown (can be negative), Heat (cools down), Underworld ties. Stats raise odds; they never decide outcomes.
- Outcomes are probability tables of consequences. Dark actions: odds depend on skill, Underworld ties, Heat and the Territory–year context (rule of law, corruption, war). Failure has many branches (bribery, flight, switching sides); arrest is one branch, not an endpoint.
- No total score. A Life ends with a multi-axis Legacy, separate from Judgment.
- Agency besides decision cards is the **Pursuit**: one main and at most one secondary Pursuit (study, trade, gang, religious life, family…), kept across years until the player changes it (any time, even while the clock runs). Each year it decides which stats and Skills grow and unlocks Pursuit-specific events and cards. Available Pursuits depend on age, Birth Standing, era and Territory.
- **Skills** (0–100), grown by Pursuit and experience: Scholarship, Commerce, Combat, Craft, Persuasion, Deception, Stealth, Spirituality. Dark Skills are first-class, equal to bright ones.
- Each Life keeps a roster of about 20 persistent **Figures** (parents, siblings, spouse, children, close friends, enemies, accomplices, patrons), each with name, age, alive/dead, attachment and loyalty. They age, die, betray and have children; accomplice loyalty matters for dark paths. The roster is the base for Veneration, rebirth into the family and meeting familiar Souls.
- Choices show a qualitative risk (low / medium / high / reckless), never exact percentages; after the roll, one line explains why (e.g. "high Heat + an incorruptible judge").
- Pacing: about 15 seconds per year at 1× (a 70-year Life ≈ 18 minutes plus decision pauses), up to 16×; on average one decision card every 2–3 years (25–35 per Life), denser in turning-point years (war, marriage, arrest).
- Legacy axes: wealth, power, longevity, happiness, lineage, historical mark. Infamy counts toward historical mark exactly like fame.
- Phase 3 proves balance with 3 bright paths (exams/civil service, trade, military) and 3 dark paths (organized crime from runner to boss, corrupt official, con artist), playable in every era and Territory.
- Balanced by bulk simulation (`balancesim`), for each bright/dark pair:
  1. composite Legacy median within ±10%;
  2. dark spread 1.2×–2.0× the bright one (a ceiling so dark paths are not a pure lottery);
  3. tails: dark P90 above bright P90 (higher ceiling) and dark P10 below bright P10 (harder falls);
  4. axis profile: the dark path wins on wealth or power and may lose on longevity, lineage or happiness.
  After phase 4b also: 30–70% of dark Lives are never caught, and no Cosmology punishes dark Lives systematically (at least one treats them equal or better).
- No shared morality stat; a Life records neutral Deeds and the Faith interprets them (ADR 0002).
- Rare Anomalies (past-life memories, meeting familiar Souls, divine intervention), mostly triggered by Imprints.
- Rebirth into one's own descendants or meeting old Souls is possible, rare and weighted; limited to the player's own Souls, no multiplayer in MVP.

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
