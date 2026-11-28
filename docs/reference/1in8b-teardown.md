# 1in8b.life teardown (2026-11-28)

A record of a full playthrough of 1in8b.life (v0.10.96 beta, English UI, desktop Chrome at 1568 px). It is written to compare that game with C'est la vie and to feed the redesign of the landing page and play screen. It describes structure, layout and features in our own words; it copies no text or art from the site.

**Not checked:** the mobile layout (the window could not be resized), the village view, the Keepsakes and "10 in 8 Billion" pages, classroom mode, and anything behind the paid pass.

## 1. Visual style

| Trait | What they do |
|---|---|
| Theme | Dark by default with a light toggle. Dark background is a near-black blue-green; text is a cool off-white (`rgb(225,233,230)`). The light theme uses green-grey paper (`--paper #EBF0ED`, `--card #F7FAF8`, `--ink #13212A`). |
| Accent colours | One loud accent, a raspberry pink, used for primary buttons, the age progress bar and document header strips (`--accent #8C1D3C` in light). A teal "stamp" colour (`--stamp #0F6E68`) is used for data, links and charts. Gold, good, bad and warn are tokens too. There are 3 grid colours for the life map (`--grid-lo/mid/hi`). |
| Type | Three families with clear jobs: **Hahmlet** (serif display) for names, titles and the big age number; **IBM Plex Sans KR** for body text at 14–15 px; **IBM Plex Mono** for metadata, labels, data lines, document numbers and "1 year ≈ 2 sec". The mono gives a typewritten, official-record voice. |
| Metaphor | **Official documents.** These include a "Birth registration" card with a serial number, an "Identity record" with passport MRZ lines (`I<IND…<<<`), and a "Record of death" page with a certificate header and number. Each is a card with a coloured header strip. |
| Pixel art | Small chibi pixel figures (the family lined up in front of a house), wide banner scenes (night sky, crane, city skyline, mountains), and pixel portraits on the identity card. Scenes change with place, era, time of day and life events (a cat, a funeral). |
| Panels | Flat dark cards with 1 px borders, a small radius and almost no shadow. Section titles are bold sans; small uppercase mono "kicker" labels sit in the top-right of a card (e.g. "NEWEST FIRST", "1 SQUARE = 1 YEAR"). |
| Buttons | Small rectangular segmented buttons for speed (1×…16×). Pill chips for choices and filters. One big pink primary per screen. |
| Sticky CTA | A floating bottom bar shows on the landing page and on the end page, with Continue and Be born (Share and Be born again on the end page). |
| Data voice | Almost every event can carry a teal mono **Data** line with a sourced statistic (WHO, UN WPP, EM-DAT, IPCC…). Statistics are the game's personality, not a side panel. |
| Tone | Calm, restrained, second person. Hardship lines are red, milestone lines bold, statistic lines teal. |

## 2. Landing page (top to bottom)

1. **Top bar**: "ON AIR" live indicator → a live-stream page, a Keepsakes link, a theme toggle and a language picker (20 languages).
2. **Hero**:
   - Left column: a version and data-source line in mono, then the giant serif title with the "1" in accent pink. Below it are a two-sentence premise, **live counters** (babies born and people who died since the page opened), and a link that answers the question in the title.
   - Right column: a dotted world map with pink population bubbles, and an "if you were born right now" bar chart of birth odds by country.
3. **Today's theme**: a daily theme that every life born that day passes through.
4. **Live presence**: the number of people playing now, and a ticker such as "just now · someone was born in Pakistan".
5. **Memorial strip**: cards with a pixel room scene, name, years, country, a one-line life summary and a row of candles.
6. **Shared lives**: player posts showing name, country, sex, birth year and age, a "grain" badge, a summary, the player's quote, Remember and Report.
7. **Settings, all optional, with sensible defaults**:
   - World: past, today, future or any.
   - Birthplace draw: by births or by population.
   - Life length: 30 minutes, 1 hour or 1.5 hours.
   - The player's real birth country, used for comparison.
   - Currency.
8. **Primary CTA block**: Be born, Calm music, Continue (the saved life), and a content note that frightening scenes can be left out. An age rating and the content list (ages 15+) sit next to it.
9. **Memorials carousel**, then Visit memorials, Meet a life at random and House of Past Lives.
10. **Past lives shelf**: pixel figures of the player's own past lives standing on a shelf. Below it: My grain, The life I wish for, Shelf, the village view, Looking back, a recent-lives list (See again, Give as a gift) and records kept in the browser.
11. **Three promo cards**: merch, the "how it was made" books, and the engine API.
12. **Simulation stats**: where players' lives are now, and a table comparing the game's birth share and lifespan with the real world.
13. **How it works** (collapsible), a content and safety statement, and a note that the site was made with AI.
14. **Beta box**: Send feedback, Update notes, Move my lives, Open my pass and Add to Home Screen, plus the language list.
15. **Footer**: about, privacy, terms, help resources, API, streamers, classroom mode and a teachers' guide.

## 3. Birth sequence

1. **Birthplace roll**: a black screen with the country name in giant serif, cycling like a slot machine. It stops on the result and shows the year and the odds ("1955 · odds 1.8%").
2. **Birth registration card**:
   - Header and name: a pink header with a serial number, then the name in big serif and a paragraph about the birth (city, family wealth quintile, siblings, religion).
   - A note on pacing and saving: how long the life takes, auto-save, and real history up to 2026 then projections after it.
   - A field grid in two or three columns: era, sex, country, place, family income dots, parents' ages, parents' work, home, religion, life expectancy, under-5 mortality and GDP per person.
   - A dotted world map with a pin, and an odds sentence ("2.9% of babies born in 1955 were born in Russia, about 1 in 35").
   - A comparison table of this child against the player's real birth country.
   - The **4 babies born in the same second** elsewhere, who are simulated alongside.
   - Buttons: Share birth card and **Begin this life**.

## 4. Play screen

**Header (sticky):**
- Brand, then "Age" with a very large serif number, then a mono line with the year, era, name and seconds per year.
- A thin pink progress bar from birth to expected death.
- Toolbar: Pause/Resume, 1×, 2×, 4×, 8×, 12× and 16×, Next decision, Auto mode, Set the grain, Music, A thought (a journal note), theme, Send feedback, Exit and an overflow menu (leave out frightening scenes, help resources).

**Three columns at desktop width** (about 300 / 530 / 310 px):

- **Left: who you are**
  - *Identity record* card: pixel portrait, name, sex, birth, residence, caste category where relevant, religion, family background dots, education, occupation, temperament and gifts. It ends with MRZ lines.
  - *Status*: four 0–100 bars (Health, Happiness, Knowledge, Relationships), each colour coded, with a "What do these mean?" disclosure.
  - *Money*:
    - Net worth and yearly income in US terms plus PPP, and income rank in the country and the world.
    - The year's change in net worth, broken into lines (saved from earnings +, cigarettes −, change in home value +, interest on debt −).
    - Belongings, how you get around (with commute time), Spend & invest, and a stacked bar of where a year's income goes (food, housing, transport, health, other, savings).
- **Centre: what is happening**
  - *Scene*: a wide pixel banner with the household lined up. The caption names the place, home and household ("Rural Tamil Nadu · a country house · with your parents and a sister"), and a mono line lists each member's age.
  - *This year's focus*: chips that each carry a one-line hint of what they raise or lower, for example "Family & friends — Relationships↑ Happiness↑". The player can change it at any time. Before age 6 it explains that a baby has no choice yet.
  - *Life record*: a newest-first feed in a scrolling box.
    - Each line has the age, the text and a tiny symbol; tap a line to star it.
    - Decisions appear as a small "▸ title · Decision: option" line.
    - Statistic lines carry an indented mono **Data** source.
    - Survival milestones read like "Of the boys born in India the same year as you, about 97% are still alive".
- **Right: the world around you**
  - *Family and life*: mother and father with age and work, siblings, grandparents (struck through when dead), friends and relationship state, hobbies with a level, belongings and habits.
  - *Born in the same second*: the 4 cohort peers with what each is doing at your age. Their deaths appear here too ("✿ at 54 · chronic kidney disease").
  - *Life map*: a 10 × N grid where one square is one year, coloured by happiness, with letter icons for events and an outline on the life-expectancy square.
  - *Survival curve*: your cohort compared with the world average, with a marker for your age.
  - *Country · year table*: about 20 indicators (life expectancy, under-5 mortality, GDP, Gini, urban share, schooling, internet, fertility, homicide, road deaths, tobacco, out-of-pocket health spending, child marriage…), with projections after 2026.

**Decision card (modal over the centre column):**
- A kicker ("A small choice" or "A big decision"), the age and year, and "Set aside" (defer).
- A serif title, one or two lines of text, and a teal **fact box** with a statistic and its source.
- Numbered options (keys 1–n), each with an effect hint ("Income↑ Relationships↓", "Happiness +14"), and "Leave decisions to auto from now on".
- In auto mode the card stays a moment with a countdown bar and the pre-selected option highlighted. Tap to stop, Turn off auto, or Hide decision cards.

**Other:**
- *Spend & invest* modal: see §4b (studied in full on 2026-11-28, Vietnamese UI, an adult in rural China, 1996).
- *Toasts* for passive changes ("Your work came to an end this year…").


## 4b. Spend & invest dialog in full (vi UI, adult, 2026-11-28)

The structure is reproduced here; the wording is our own summary.

1. **Header:** a small accent kicker "Chi tiêu · đầu tư" and a "Đóng" text button. The header stays fixed while the body scrolls.
2. **Title:** a serif line "Tiền tiết kiệm <amount>". Under it, one paragraph: amounts are in the player's own currency, this year's income is X, spending changes happiness, relations, health and the future, and time stops while you choose.
3. **"Nên làm lúc này"** (an uppercase label) introduces about 6 bordered rows chosen for the moment. There are two row types:
   - **Single action:** bold title on the left, with the effect line under it in grey. The effects are *exact deltas* such as "Quan hệ +4 · Hạnh phúc +2", or arrows for indirect effects such as "Sức khỏe ↑ nếu thường xuyên đạp xe". On the right is the price in monospace, with "quy theo giá Việt Nam" under it, or "Miễn phí".
   - **Grouped action:** bold title with a one-line description, then **pills**, one per variant, each showing label and price. Examples:
     - a domestic trip, with one pill per companion (spouse, friends, mother, siblings, alone);
     - courses and vocational training;
     - find a new job or work evenings and weekends;
     - hobbies, with gear for each hobby plus "find a new pastime";
     - moving to the city or looking for work abroad;
     - "plan to have a child", with pills to propose it or to look into adoption.
   - **Plans that schedule a card next year:** "Tìm hiểu việc khởi nghiệp", "Chuẩn bị ứng cử…", "Thử sức với công việc từng mong muốn", "Ngỏ lời chuyện ly hôn". The description ends with "năm sau sẽ có thẻ…".
4. **"Xem thêm (N)":** a collapsed disclosure holding the rest of the rows.
   - Goods: TV and fridge, bicycle, motorbike, car.
   - Spending on people and health: treating friends, allowance and hospital fees for parents, health check-ups.
   - Night school, donations, and a rental property with three purchase pills.
   - Unaffordable rows stay listed but are dimmed, with "· Không đủ tiền" at the end of the effect line.
5. **"Lối sống":** a collapsed disclosure whose summary line shows the current settings ("Giữ tiền ở: Tiền gửi ngân hàng · Tiền hiếu hỉ: chu đáo · Ăn uống: như mọi người"). Inside are labelled groups, each a single-choice pill row followed by an explanation paragraph:
   - **Đầu tư tiền nhàn rỗi:** bank deposit, bonds, index stocks, a property fund, or picking stocks yourself.
   - **Tiền hiếu hỉ:** generous, half, or token.
   - **Họ của con:** the father's or the mother's surname.
   - **Bảo hiểm:** basic or fuller.
   - **Ăn uống:** like those around you, lighter and healthier, or eating out.
   - **Tự động:** toggle pills for recurring spends, each with its frequency ("hằng năm", "hai năm một lần"). Examples are a check-up, courses, a job search, parents' allowance, dinners and gifts, a trip with its companion, treating friends, donations and hobby lessons. An explanation paragraph says when they fire: only when savings are several times the cost.
6. **Footer:** a centred "Đóng" button.

**What we lack.**
- **Fields:** exact effect deltas on options, a companion or variant grouping key, and a "why disabled" reason.
- **Data:** a relevance order for "Nên làm lúc này".
- **Mechanics:** Lifestyle settings (where savings are kept, gift-giving level, child surname, insurance, diet), recurring automatic spends, and plan rows that schedule next year's card.


## 4c. Starting and running a business (from 1in8b's update notes and the dialog, 2026-11-28)

Not played through. The structure below is summarised from 1in8b's public update notes and the Spend dialog's plan row.

- **Entry.** A plan row "Tìm hiểu việc khởi nghiệp", free of charge, schedules a card for the next year, and that card offers business types. Businesses are not a long list of purchases.
- **Which types are offered.** The offer fits the Life's background and setting:
  - **Past work:** a pharmacist of some years can open a neighbourhood pharmacy; an artist, dancer or writer of three or more years can open a school of their art.
  - **Place:** franchises (fried chicken, café, bakery, convenience store) in Korea; small bars, izakaya or karaoke where they are common.
  - **Era:** no private business in the years it was banned (socialist states, Vietnam included); the chance returns in the year the law allows it again.
- **Setting up.** A card asks whether to hire staff, and shows what the current job pays each year so the player can compare.
- **Running it.**
  - Every year brings a "good year" or "hard year" line.
  - Closure rates per business type follow real data. The user adds that the risk also depends on education.
  - A first-year failure is told a few months after opening.
  - After the fifth year, a business in the Life's former trade notes that the experience helped.
- **Growing it.** A small shop can become a company with staff and then a leading national company, which a recession no longer closes. The scene draws the real workplace: clinic, office, factory.
- **Money.** The business can be pledged as collateral for loans. It counts in net worth at a fair value. Opening an office or company opens a bank account. The Life holds stakes in at most two businesses.
- **Ending it.**
  - Close it from the Spend dialog at any time.
  - Sell it close to its value.
  - Hand the clients of an office to another office for a sum.
  - Hand it to one of the adult children nearby, chosen by the player.
  - Pausing work for childcare or health leads to a transfer or a closure.

## 5. End of a life

1. **Last moments**: a full-screen sequence of pixel scenes from the life's highlights, each with the age and a one-line caption. A dotted progress bar runs underneath; it advances on a tap or on its own, and Skip is always shown.
2. **Funeral scene** that follows the life's religion ("as is the Muslim custom…").
3. **Epitaph screen**: the name in serif, the years, where the person was born and buried, the days lived, and one closing line. Then "See the record".
4. **Share sheet** opens automatically:
   - A one-line prompt for how the life felt, with suggestion chips.
   - Share as image, X, Threads, Copy, Save, and All cards at once.
   - 6 card designs (photo strip, same second, same age, one line, happiness graph, life record) in 4:5 or 9:16.
5. **Record of death page**:
   - Certificate header and a summary paragraph.
   - Cause of death with a statistic and the odds of living longer.
   - Facts grid: education, last job, partner and years together, children, who said goodbye, happiest year, hobbies, wealth left behind, and where the adult years went.
   - **The colour of this life**: a flower glyph and a unique colour with its hex value, built from 4 pairs of axes.
   - **The grain of this life**: an archetype name ("the one who builds home anew") with 4 sliders (Together–Work, Roots–Wind, Stillness–Waves, Today–Tomorrow), then a player-level "My grain" that adds up all lives (auto-played lives are left out).
   - A world map of places lived and trips, and Watch the last moments again.
   - Looking back: one generated sentence about the hardest year and the recovery.
   - Today's theme moments, with help resources.
   - "A few words for…": an epitaph the player writes.
   - Real-country comparison: survival odds in the player's own country.
   - Upsell, "Keep this life" (one-time $3 or $8):
     - A memorial room in the House of Past Lives that can be decorated.
     - Generated vertical videos (a teaser, after the credits) and 10 photos.
     - A village map of all lives.
   - The life I wish for: compare moments from two lives.
   - Give as a gift, the share card again, an opt-in for news, and Post to Shared lives.
   - Meet a life lived far from mine.
   - **Five people born in the same second**: each one's whole life, shortest first, with yours highlighted.
   - "What this life went through": real organisations working on the issues the life met (disability, tuberculosis), with sourced numbers.
   - "How much was there in this life?": quick feedback on the amount of story and of cards.
   - Life map, survival curve, Moments to remember (the starred lines), the whole life record with decade tabs, and income rank and net-worth charts over age with an occupation band underneath.
   - Be born again and Back to the start.

## 6. What 1in8b has and C'est la vie lacks

C'est la vie's current state comes from `docs/roadmap.md` and `web/src` on 2026-11-28.

### Look and feel
- A **real type system**. C'est la vie sets no fonts at all and uses the Tailwind default sans; 1in8b uses a serif for display, a sans for body and a mono for data, each with a clear job.
- A **visual metaphor** that ties the screens together (official documents: registration, identity, death record). C'est la vie's screens share no metaphor.
- A **single hero number** (Age) that anchors the play screen, and a progress bar to expected death.
- **Semantic colour in the feed**: hardship, milestone, statistic and decision lines each look different.
- Pixel **household line-ups** in every scene, with a caption naming place, home and household. C'est la vie has a diorama but no household caption or member list.

### Landing and meta
- A **landing page** that sells the premise: a big title, live counters, a world map, birth odds and a daily theme. C'est la vie opens on a Soul list with a name field.
- **Setup choices**: era, draw method, life length, the player's real country and currency. C'est la vie has no year or Territory picker.
- **Live and social layer**: players online, a birth ticker, shared lives, memorials with candles, remembering and reporting.
- A **past-lives shelf** with pixel figures, and an aggregate player identity ("My grain").
- **Retention and money**: keepsake pass, gifts, merch, notify opt-in, classroom mode, 20 languages, music.

### Birth
- A **birthplace roll animation**, and a **birth registration card** with odds, a map pin, a comparison with the player's real country, and the **4 cohort peers born in the same second**.

### Play screen
- A **"This year's focus" chip row** with effect hints. C'est la vie has Focus as a select inside the Occupation panel.
- **Effect hints on every decision option and spend option**. C'est la vie shows a risk chip only.
- A **fact box with a source** on decision cards.
- **"Set aside"** to defer a decision.
- **Star a line** in the record, used later in "Moments to remember".
- **A thought**: a journal note written during play.
- **Income rank** in the country and the world, a breakdown of the year's net-worth change, and a stacked bar of where income goes.
- **Family and life panel** with every relative's age, work and death. C'est la vie has a Figures roster but not this household view.
- **Born in the same second** cohort, followed live.
- **Toasts** for passive changes.

### End of a life
- A **last-moments replay** of pixel highlights, a **religion-specific funeral scene** and an **epitaph screen**. C'est la vie goes from a summary card straight to Judgment.
- A **rich death record**: facts grid, colour and flower, grain archetype, map of places, the five cohort lives, and income and net-worth charts with an occupation band.
- **Share cards** in 6 designs and 2 ratios, plus a one-line prompt. C'est la vie has a private link only.
- An **epitaph the player writes**, Looking back, and links to real organisations working on the issues.

## 7. C'est la vie as played on 2026-11-28 (desktop, dev build)

- The whole game lives in a column about 760 px wide, centred, with huge empty margins on both sides.
- The home screen is a list of "Linh hồn N" rows with no names, faces or story, a name field, and a persistent red "Chưa tải được thông tin tài khoản" error.
- The play screen stacks these blocks vertically: control row, share button, scene, identity, 10 stat bars in a 3 × 4 grid, the decision card and the feed. The feed and the side panels (Di sản, Tiền ở Hậu kiếp, Hướng đi…) are squeezed into a nested scroll box of about 80–200 px at the bottom of the viewport. The page itself does not scroll further, so most content is hard to reach.
- Bug: Thanh danh at 0 draws a half-full bar.
- A death at age 0 goes straight to a Judgment card with one button ("Bước tiếp"), with no death moment at all.
- Decision options show only a risk chip, and nothing about what each option changes.

## 8. What C'est la vie has and 1in8b lacks

These are the strengths the redesign should put in front of the player, not hide:
- **The Afterlife and the Cycle**: Judgment, Realms, the Rebirth Gate, Meng Po, Imprints, Afterlife Roles and their ladders, quests, crossings into the mortal world, and the Kalpa ending. 1in8b ends at the funeral.
- **Four Cosmologies**, with Faith interpreting Deeds.
- **Legacy on 6 axes** in place of one score, and dark paths (Heat, Underworld ties, Power, Renown) balanced against bright ones.
- **Pursuits, Skills, 71 Occupations with rank ladders, Businesses**, and money in period currencies with redenominations.
- **Deep authored history** for 9 Territories from 1850 to 2075, plus World Line scenarios.
- **Server-authoritative, replayable lives** across devices with accounts. 1in8b keeps lives in the browser unless the player pays.
- **Watching the living** from the Afterlife (blessing and haunting descendants).
