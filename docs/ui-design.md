# UI design system (phase 9c)

The web client's look and layout, settled with the user on 2026-11-28 (grill rounds on the redesign; ADR 0010). Read `docs/reference/1in8b-teardown.md` for the genre patterns this builds on. Player-facing words follow AGENTS.md "Player-facing Vietnamese text"; display names come from `web/src/i18n.ts`.

## 1. Brief

- **Subject:** a Vietnamese-first life-and-afterlife simulation. A Soul is born somewhere real between 1850 and 2075, lives year by year, dies, is judged, waits in the Afterlife, and is born again.
- **Audience:** Vietnamese players aged 18+, mostly on phones and in short sessions.
- **Job of the UI:** make one Life readable at a glance and every choice meaningful, and make birth, death and crossing into the Afterlife feel like moments, not page swaps.
- **The game must look like a game, not a document.** That means pixel scenes, a HUD, a big Start button, and plenty of motion that answers what happens. The user asked for animation not to be spared, with reduced motion as the off switch.

## 1b. Play-screen layout (second pass)

Desktop:
- **HUD:** Age | name · year Can Chi · place | controls | "⋯" menu. The menu holds the account, theme, Share and history notes.
- **Left column:** compact Nam Tào card (portrait, name, seal, one meta line), the 4 core stats (+ extras), and money (net worth, income, rank, Spend). "Định hướng" is collapsed and holds the Pursuit, Occupation and Skills.
- **Centre column:** the scene with its caption overlaid at its foot, a compact row of Focus pills, then the Sổ đời ledger.
- **Right column:**
  - Family: mini portrait, relation, age and work. Attachment and loyalty show only on hover.
  - The life map, with squares filling the width.
  - Survival by birth cohort.
  - Local facts, collapsed. Sources show as readable names, never raw ids.
- **Ledger:** records only what happened and which option was chosen, not a "▸ pending title…" line.

Mobile keeps the bottom tabs, each tab holding the same blocks.

## 2. Identity: Sổ Sinh Tử

In folk belief, Nam Tào keeps the book of births and Bắc Đẩu the book of deaths. The UI is that ledger.
- **A Life** is a page being written in ink. The skin is giấy điệp paper (pearl sheen) in Đông Hồ woodblock colours, with seal marks in son red.
- **Birth** is Nam Tào opening a new page and stamping the seal.
- **Death** is Bắc Đẩu closing the page with his seal.
- **The Afterlife** is the same book turned to its dark side, in sơn mài lacquer with gold leaf. The light is tinted by the Realm, as in ADR 0009.
- **Crossing from Life to Afterlife:** the paper page burns at the edges like vàng mã and leaves lacquer behind.

Things not to use (ADR 0010):
- civil-registry chrome such as serial numbers, MRZ lines or "No.";
- 1in8b's pink and teal;
- a warm cream with a terracotta accent;
- small caps labels everywhere.

## 3. Tokens

All colours live in `web/src/styles.css` as `@theme` tokens. Tailwind classes use the token names (`bg-paper`, `text-ink`, `text-son`…).

### Life skin: giấy điệp (light)

| Token | Hex | Use |
|---|---|---|
| `paper` | `#E9E4DA` | page background (with a faint fibre texture and a pearl sheen gradient toward `#F4F0E8`) |
| `paper-2` | `#DDD5C6` | panels, pressed board |
| `rule` | `#BFB29C` | ledger ruling, borders |
| `ink` | `#1D1B18` | text (than lá tre black) |
| `ink-2` | `#5A5248` | secondary text |
| `son` | `#AE2B1F` | primary action, seals, hardship lines |
| `hoe` | `#C99316` | hoa hòe yellow: Happiness, highlights, auto countdown |
| `cham` | `#27486F` | indigo: Knowledge, links, statistics |
| `la` | `#4C7638` | leaf green: Health, gains |

### Afterlife skin: sơn mài (dark), and the dark theme of a Life

| Token | Hex | Use |
|---|---|---|
| `lacquer` | `#130E0B` | page background (deep black-brown with a subtle lacquer gloss gradient) |
| `lacquer-2` | `#20170F` | panels |
| `lacquer-rule` | `#3A2C1F` | borders |
| `eggshell` | `#ECE3CF` | text (cracked eggshell inlay) |
| `eggshell-2` | `#A99A82` | secondary text |
| `gold` | `#C9A24C` | gold leaf: headings, primary action in the Afterlife |
| `son-dark` | `#C0412F` | lacquer red |

Realm light tints the scene frame, the page glow and the primary button:
- Underworld: `#5E80A8`
- Hell: `#B9472F`
- Heavenly Court and Heaven: `#E3B94F`
- Other Realms: gold

Light/dark: a Life follows the theme toggle (paper skin in light, lacquer skin with Đông Hồ accents in dark). The Afterlife always uses the lacquer skin.

### Stat colours

| Stat | Colour |
|---|---|
| Sức khỏe | `la` |
| Hạnh phúc | `hoe` |
| Tri thức | `cham` |
| Quan hệ | `son` |
| Tài sản | shown as money, never as a bar |
| Quyền lực | `gold` |
| Thanh danh | `cham`; the bar is centred because the range is −100 to 100 |
| Hiềm nghi | `son` hatched |
| Mạng lưới ngầm | `ink-2` |
| Sùng đạo | `hoe` light |

## 4. Type

All three families are free on Google Fonts (OFL) with full Vietnamese support. They are self-hosted with `@fontsource` packages for the PWA.

| Role | Family | Use |
|---|---|---|
| Display and narrative | **Alegreya** 400/500/700, italic | names, screen titles, decision titles, the narrator's line, epitaphs |
| UI and body | **Be Vietnam Pro** 400/500/600 | everything else: labels, feed lines, buttons, panels |
| Game counters | **VT323** | the Age number, year, speed buttons, money figures, stat values, the pixel HUD; never for sentences |

- Scale, a major third on 16 px: 12 · 14 · 16 · 20 · 25 · 31 · 39 · 49. The Age counter is 56 px on mobile and 88 px on desktop in VT323.
- Body text is 16 px on mobile and 15 px in dense desktop panels. Line-height is 1.5 for sans and 1.55 for the Alegreya narrative.
- Feed and narrative lines are at most about 70 characters wide.
- Labels are sentence case. Do not add uppercase eyebrows above every heading.

### Guided first Life (settled 2026-11-30)

The first ten years of the first Life on a device run 1.5 times slower (`useLifeRun`, `cestlavie.guidedDone` once a
first Life passes ten), and one-time hints appear in place the first time each part is met (`ContextHint`): the year
clock (first Life only), "Định hướng" and the Focus chips (from age 6, when the player first chooses), the Spend
button and the risk chip of a decision. Each has "Đóng" and "Tắt hết gợi ý", which turns every hint off on the
device.

### Birth page odds and map (settled 2026-11-30)

Under "Nam Tào ghi tên bạn vào sổ sinh", one line says how rare the birthplace was that year ("Năm 1970, cứ khoảng 6
trẻ chào đời trên thế giới thì có 1 trẻ sinh ra ở Ấn Độ.": `LifeView.birth_one_in`, the world's births of
`content/world_births.yml` over the Territory's births), beside a 192×88 pixel map of the world's land (Natural Earth
1:110m, rasterized once into `birth/BirthMap.tsx`) with a red pin on the Territory.

### Daily Fate Lot and epitaph card (settled 2026-11-30)

- The landing has "Quẻ hôm nay · <nơi>, <năm>" beside "Chơi tiếp" and "Tùy chọn": today's lot (UTC day) is the same
  seed for every player, so the same birth, the same name and the same first draws (`StartLife.daily_lot`,
  `GetDailyLot`). The lot is the first seed of the day whose Life lives past its first year. A Soul from a lot keeps
  its day (`lives.lot_day`).
- The life record has "Lưu văn bia (ảnh)": a 1080×1350 PNG drawn in the browser (`death/epitaph.ts`): sơn mài ground
  and gold rim, the portrait drained of colour, the name, years, place and age, the Legacy radar, one kept Moment,
  and the lot day and the share link when there are.

### Reading settings (settled 2026-11-30)

Three rows in the settings group of the "⋯" menu, after "Bớt cảnh nặng" (`web/src/readingPreferences.tsx`). They are device preferences in localStorage like the theme, never sent to the server and never part of a Soul's action log.

- **Cỡ chữ**: three steps, *vừa / lớn / rất lớn*, shown as three growing "A"s. Only the text that is read grows (`--reading-scale` 1, 1.12, 1.25): the life record, the scene caption, decision text and choices, their effects line and the Spend rows. The HUD, buttons, tabs, headings and panels keep their size, so the 375 px layout holds (a first try that scaled the whole root to 130% made every control huge and was dropped).
- **Chữ dễ đọc**: every face (Alegreya, VT323, Be Vietnam Pro) becomes **Lexend** (OFL, Vietnamese subset, self-hosted with `@fontsource/lexend`), upright (no italics), with a little more letter and word spacing and line-height 1.6. The font files load only once the setting is first turned on.
- **Giảm chuyển động**: follows the system's `prefers-reduced-motion` until the player flips it; then the choice wins both ways (`data-motion="reduce|full"` on `<html>`). It stills the same things the system setting does (section 8) and never changes the year clock's pace.

## 5. Layout

### Hard rules
1. **One page scroll**, except for the life record ("Ghi chép cuộc đời"), which has a maximum height and scrolls inside, as in 1in8b (register row 27). No other nested scroll boxes, no `h-dvh` shell, and no `overflow-y-auto` on the feed or the panels. The only exceptions are a modal, a bottom sheet and the Spend dialog's body.
2. **Tight gutters.** Use 12 px side padding on mobile and 16–24 px on desktop, with a max content width of 1440 px. The game is dense; use the width.
3. **Mobile first.** Design at 375 px, then widen.

### Mobile (< 1024 px)

```
┌─────────────────────────────┐
│ HUD (sticky)                │ Age 34 (VT323 big) · 1987 · Huế, nông thôn
│ ▶︎ 1× 2× 4× 8× 16×  ⏭  Auto  │ progress: birth → life expectancy
├─────────────────────────────┤
│ Scene (full width, 16:9)    │ pixel diorama, narrator caption below
├─────────────────────────────┤
│ [tab content, page flow]    │ Sổ đời = "Định hướng" (Pursuit, Occupation,
│                             │   Skills), Focus chips, feed (default)
│                             │ Bản thân = identity, 4 core stats, extra stats
│                             │ Gia đình = Figures roster, household
│                             │ Thế giới = life map, survival curve, facts
│                             │ Tiền = Money, Business, Spend & invest
├─────────────────────────────┤
│ Tab bar (sticky bottom)     │ Sổ đời · Bản thân · Gia đình · Thế giới · Tiền
└─────────────────────────────┘
Decision: a centred modal (see §6).
```

"Định hướng" sits on Sổ đời on a phone (2026-11-29): the Pursuit steers every year, so it must not hide behind a tab. In the Afterlife the tabs become Sổ đời (with "Định hướng" too) · Linh hồn (Realm stats, Role, Imprints) · Nhiệm vụ (quests) · Dương gian (the living, blessings) · Tiền.

### Desktop (≥ 1024 px)

```
┌──────────────────────────────────────────────────────────────────────┐
│ HUD: Age 34 · 1987 · name · place      ▶︎ speeds ⏭ Auto  Tiền  ☾  ⋯  │
│ ───────────── progress to life expectancy ───────────────            │
├──────────────┬────────────────────────────────────┬──────────────────┤
│ Bản thân     │ Scene + caption                    │ Gia đình         │
│ portrait,    │ This year's focus chips            │ Figures, household│
│ name, seal   │ Decision card (overlays here)      │ Thế giới         │
│ 4 core stats │ Sổ đời feed (newest first)         │ life map,        │
│ extra stats  │                                    │ survival curve,  │
│ Pursuit      │                                    │ facts            │
│ Occupation   │                                    │                  │
│ Money        │                                    │                  │
└──────────────┴────────────────────────────────────┴──────────────────┘
columns ≈ 320 / fluid / 340 px; the whole page scrolls
```

## 6. Components

- **HUD:**
  - The Age number in VT323, plus a line with the year, Can Chi year (e.g. "Ất Mùi"), place and Kalpa when above 1.
  - Controls: play/pause, the speed segment, next decision, Auto and Spend.
  - A thin progress bar in `son` from birth to the life expectancy at birth.
  - In the Afterlife: the Realm name and Realm year, in gold.
- **Identity card ("trang sổ Nam Tào"):**
  - Pixel portrait, name in Alegreya, sex, Temperament, Gifts and birth place/year.
  - A round son-red seal printed with the Can Chi birth year.
  - The household line: who the player lives with.
- **Stats:**
  - The 4 core stats are always shown: Sức khỏe, Hạnh phúc, Tri thức, Quan hệ.
  - The others appear only while non-zero or when the current Pursuit uses them.
  - Values are in VT323. A change animates as the bar slides, plus a +n/−n flash in the stat colour.
  - Fix: Thanh danh at 0 must read as the centre of a centred bar, not as half full.
- **Feed (Sổ đời):**
  - Newest first, on ruled paper. The year and age sit in a narrow red margin column.
  - Line kinds are styled apart:
    - milestone: bold;
    - hardship: `son`;
    - good fortune: `la`;
    - statistic or history note: an indented `cham` line with its source;
    - decision taken: a small "▸ title · choice" line;
    - money conversion: `hoe`.
  - New lines ink in: the text fades from a blur of ink to sharp, about 300 ms.
- **Decision card:**
  - A kicker that says what kind of card it is (crossing, quest or ordinary), the age and year, the title in Alegreya, and the text.
  - An optional fact box (`cham`, with its source) for cards with a `brief`.
  - Numbered options. Each option shows its **effect hint** (e.g. "Thu nhập↑ Quan hệ↓", from the engine) and its risk chip.
  - Auto mode: a `hoe` countdown bar with "Tự động chọn…", and a tap stops it.
  - It is a **centred modal on every screen size**. The page dims and blurs behind it (`.modal-backdrop` and `.modal-card` in `styles.css`), the scene stays faintly visible, and the clock stops. The modal pops in, and options stagger in.
  - A choice presses, the modal shrinks away and the outcome inks into the ledger.
  - Judgment, Rebirth Gate, potion and Imprint scenes use the same modal in the lacquer skin.
- **Focus chips ("Năm nay dồn sức cho"):** one chip per Focus, each with a one-line hint of what it raises or lowers. They replace the `<select>` in the Occupation panel.
- **Panels** (second pass, 2026-11-28): use the shared `.panel` class in `styles.css`. It is a soft block: surface-2 at 88%, a 1 px hairline at 10% of the text colour, 14 px radius and a deep, faint drop shadow. Titles use `.panel-title` (Alegreya 700). **No pixel frames, stepped borders or notched corners anywhere.** The user rejected them: pixel art lives only inside scenes and portraits.
- **Buttons:** use the shared `.btn` with `.btn-primary` (one per screen; `son` on paper, `gold` on lacquer) or `.btn-ghost`. Both are rounded pills and press with a slight scale. The speed control is a row of small `.btn-ghost` pills, with VT323 digits and `aria-pressed` for the active one.

### Buttons (settled 2026-11-29)
- Hover and press change only the button's `filter` (brightness up on hover, a little down on press). A button keeps its own colour and size: no background swap on hover, no scale on press, so a row of buttons never ends up looking alike. Menu rows keep their quiet row highlight.

### Icons (settled 2026-11-29)
- One set only: Lucide line icons through `react-icons/lu`, imported nowhere but `web/src/ui/icons.tsx`, which names each glyph by what it means in the game (`feed`, `spend`, `nextDecision`…). Screens use `<Icon name="…" />`; add a name there rather than importing a glyph directly.
- Icons are decoration: always `aria-hidden`, and the words stay (a button keeps its label, or an `aria-label` when it is icon-only, like play/pause and "⋯").
- Where they go: HUD controls, the mobile tab bar (icon over label), panel titles (`.panel-icon`, small and muted), "⋯" menu rows (`.menu-label`), the Notice mark, close and retry, and buttons whose action is a verb with a common glyph (back, next, share, copy, delete, search, spend). Not on decision options, ledger lines or body text: those stay words.

### Keyboard (settled 2026-11-29)
- The play screen: Space pauses or resumes, N runs to the next decision, A starts or stops auto, S opens Spend, − and + change the speed (`web/src/play/shortcuts.ts`). Decision cards keep 1–9 for their options.
- The keys are off while a card, a scene, the Spend dialog or the death screen holds the screen, and when focus is in a field, a dialog or the "⋯" menu. Each control names its key in its tooltip and `aria-keyshortcuts`; the "⋯" menu lists them under "Phím tắt" (hidden on touch screens).

### Errors and confirmations (settled 2026-11-29)
- A problem is reported only through `<Notice>` (`web/src/ui/Notice.tsx`). It is a flat surface with a red mark, a short message and its way out (retry, close). In the flow of a page it sits as a block; for a transient action it floats at the bottom and closes by itself.
- An action that cannot be undone (deleting a Soul, closing a business, a sale) asks through `<ConfirmDialog>`. It is a modal, the safe choice has the focus, and the action button is red.
- Never use a bare red line of text, a coloured left border on a rounded box, or the browser's `alert`/`confirm`. An ESLint rule rejects a hand-made `role="alert"` and `alert()`/`confirm()` outside `Notice.tsx`.
- Portals mount inside `.game-shell`, where the skin tokens are defined, so modals and toasts keep their background.

### Imprint marks (settled 2026-12-02)
- An Imprint is always drawn with `ui/ImprintMarks.tsx`: `ImprintSeal`, a lacquer lozenge with the feather inlaid, whose ink is the kind (jade good, son bad, amber mixed) and whose rim is the rarity (plain; a silver outer ring for *Hiếm*; gold leaf with a soft glow for *Huyền thoại*); an Imprint not met yet is an empty outline, "no Imprint" an empty dashed seal. `ImprintTags` is the one line of words beside it: the kind in its colour, the rarity (muted, silver-blue, or gold leaf), the length muted. Each word stays whole and only the gaps wrap.
- Never a filled coloured chip or badge for kind or rarity (the user rejected stock chips as generic), and no marker glyph before the first word: every line of an entry starts on the same edge.
- In a picker, a tap only brings an Imprint into focus; a button at the foot takes it. On a phone the focused Imprint sits on top and the grid scrolls under it.

### Risk marks and labels (settled 2026-12-02)
- A risk (a choice's odds, a spend row, a business's closure) is drawn with `ui/RiskMark.tsx`: four small lozenges, as many inked as the risk is high (low 1, medium 2, high 3, reckless 4), then its word, all in the risk's colour. Never a filled chip.
- The same rule holds for every label of the play screen: a Pursuit is named as a small accent heading ("Định hướng"), a blessing or haunting is coloured words, a group heading is sentence case (no uppercase, no tracking). Lists of names or facts keep each item whole and wrap only between items ("Name age" under the scene, the facts of the Sổ Nam Tào page, the Focus effects).

### Play screen on a phone (settled 2026-12-02)
- The HUD is two rows: age, name and "⋯"; then play, the speed steps, next decision and auto on one line (auto shows its icon only, its name stays for screen readers).
- The Sổ đời tab runs scene → Focus chips → Định hướng (its Occupation and Skills folded) → the record; the other tabs drop the scene so their content starts at the top. The record has no scroll box of its own on a phone (the page scrolls), and its "+"/"−" sign sits in the margin under the age.
- Modal cards are opaque; a sheet's close is a round × at the header's end, and the sheet takes the focus when it opens.
- "Năm nay dồn sức cho" (second pass, 2026-12-02): a head row (title, what the Life does now, the "Chi tiêu" button at its end), short Focus buttons (names only, effects in the tooltip; one sideways-scrolling row on a phone, the chosen one kept in view), then one line for what the chosen Focus does.
- The tab bar: icon over a short label; the chosen tab sits in a soft accent capsule with its label in full ink; no bar on top, no coloured words.
- The record: a "Mới nhất" bubble (with the count of lines written since) appears once its newest line has scrolled away above, and brings it back.
- The household is named in the caption by role only ("sống cùng cha mẹ và 3 anh chị em"), never listed by name.
- A job offer is answered only on its card (the modal); the Occupation panel keeps "Tìm việc" and never lists offers to take (settled with the user 2026-12-02, so the two never disagree).
- Decision options: rounded panels (not pills), the label's first line centred on the number, details under it, the risk mark under them; a low risk is not shown.
- Spend: the title, one line of income, the rows; "Lối sống" is a short two-column ledger of the settings with "Điều chỉnh" to open the choices; values in today's dollars read "≈ 39 USD".
- Sổ Nam Tào on the play screen is a hanging scroll between two wooden rods (paper for a Life in either theme, lacquer for a Soul); its head rolls it up to one line (name and Can Chi year) and down again, remembered per device; the Can Chi seal (the birth page's drawing, `ui/CanChiSeal.tsx`) is stamped large in the page's lower right corner like a real seal, under the words, faded and multiplied into the paper.
- A Territory that is a region of its Country carries the Country's name wherever it is shown ("Nam Kỳ (Việt Nam)"): `qualify: true` in `content/world/world.yml`, applied by `Territory.NameAt`.
- Hồ sơ của Kiếp (after death) is a page of the Sổ: name and years at its head, facts as ruled ledger lines, Alegreya years for the moments, no boxes and no pixel digits in labels.

### Scrollbars (settled 2026-12-02)
- One thin rounded bar everywhere, no arrow buttons, a clear track; the thumb is the skin's ink (`--scroll-thumb`, gold on lacquer). It lives only in `styles.css`; a component never sets `scrollbar-width` or `scrollbar-color`, because either makes Chromium drop the styled bar and draw its arrows again.

### Scene art: sơn mài pixel diorama (settled 2026-11-30)
The user picked this look from three live prototypes (a rich modern pixel diorama, an Đông Hồ woodblock print and sơn mài), then asked for more detail. Every scene, Life and Afterlife, is a 640×360 pixel panel finished like a lacquer painting. The atlas still draws on a 320×180 scene grid; the paint buffer rasterises shapes on the device grid at twice that, so curves, diagonals and the dither are finer, and figures reach single device pixels (raised 2026-11-30: the user asked for more detail and more lifelike people, in the same look):
- **Ground and light.** The sky is a dithered lacquer gradient with polishing streaks and gold flakes: a son (vermilion) ground by day, black by night, cold blue in the shadow Realms, ember red in the torment Realms, gold in the blessed ones. A crossing into the living world is grey-blue.
- **Inlay.** The top edge of every shape catches gold leaf, in two steps on near shapes; the shadow Realms use silver. White cloth, clouds, the moon and Souls are cracked eggshell. Water, mirrors and paddy water are mother-of-pearl whose sheen shifts.
- **Depth.** Far layers fade into the horizon colour. People outside the household are small lacquer-black silhouettes behind it. Lamps, fire and Souls glow in stepped, dithered rings. Figures cast shadows.
- **Subjects.** Each setting × era has its own scenery and details: shop signs spell Vietnamese with tone marks only in a Vietnamese costume. The seasons show in fields, trees and ground; weather has rain with splashes, fog banks and snow. The Afterlife has Thập Điện with the Nại Hà bridge, Mạnh Bà's stall and the karma mirror, Diêm Vương on the throne at Judgment (in the Underworld every Judgment is held at his court, whichever Realm the verdict sends the Soul to), the blade mountain and fire river of the hells (deeper levels raise the fire), and the cloud palaces of the Heavens. The Realms of the other Cosmologies have backdrops of their own (`atlas/otherRealms.ts`), lit by the same Realm family: white city gates and Eden's trees (Christian paradise, Gan Eden), Limbo's meadow, Sheol's slabs, Purgatory's terraced mountain, the Orthodox toll houses on a stair, dark pits for the circles, Gehinnom and Naraka, Jahannam's chasm with its hair-thin bridge, Jannah's garden of domes and canals, Barzakh's veil between two horizons, Valhalla's timber hall under a rainbow, Hel's gate beyond a dark river, the temple spires and lotus pond of Svarga, Brahmaloka and Pitrloka, Yamapuri's walled city on the Vaitarani, Pretaloka's waste and Patala's jewelled halls; the court throne is drawn only in the Underworld.
- **Motion.** The scene lives at 12 frames a second: water, flames, smoke, lanterns, birds, rain and passing vehicles move on the pixel grid. It stops on a still frame under reduced motion and while the tab is hidden.
- **Crop.** The play banner shows the bottom of the frame (3:1 on desktop, y ≈ 73–180), so people and props stand low and the horizon sits near y 104.
- **Code.** `web/src/scene/paint.ts` holds materials and tones, not colours. `lacquer.ts` is the finish. The atlas (`atlas/settings.ts`, `realms.ts`, `figures.ts`, `things.ts`, `ornament.ts`, `lettering.ts`) draws each named thing from shapes. A new tag needs an entry in its atlas table.
- **Work and trade.** The Picture carries the outfit of each person's work and the household trade. People of working age wear their work and carry its tools: the hoe, the shoulder pole with baskets, the rifle, the hammer, the briefcase, the books, the medicine chest, the prayer beads, the brush. The first child outdoors on a clear day flies a kite. The household's own shop in the middle of the street, or its workshop in the village, is signed by its trade (TẠP HÓA, MAY ĐO, BÁNH MÌ, SỬA XE, XAY XÁT, LÒ GẠCH, NHÀ IN, RAU), in Vietnamese lettering only.
- **People.** Mortals are drawn in true proportion (a head about a seventh of the height; children larger), turned three quarters towards their side of the line-up: sloping shoulders, a neck, arms bent at the elbow with hands, legs that taper to the ankle, feet (bare under rolled trousers for the old farmer). Clothes show the collar, placket and buttons, folds pulled from the armpit, a belt knotted on the back hip with two hanging ends; a long tunic parts at the front, and the áo tứ thân shows the yếm. Faces have brows, eyes, nose, mouth and the ear on the back of the head; children and women have flushed cheeks; elders stoop, with a line under the eye and a white goatee for men. The nón lá has its rings, brim, strap and the shadow it throws on the brow; the khăn mỏ quạ has its point over the forehead. A market seller sits behind the counter, head and shoulders above it. A Soul has the same proportions, in a robe with long hanging sleeves whose hem trails behind and thins into mist, loose hair, the face two dark hollows. Ngưu Đầu and Mã Diện wear an ox's and a horse's head with eyes lit like coals. Diêm Vương sits broad on the throne in a black court robe edged and embroidered in gold, a jade belt, both hands raising the ivory tablet, a dark stern face with a long black beard under the flat-topped crown hung with beads; the hells' warden is bare-chested in a tiger skin, with a mane, curved horns, burning eyes and tusks. Animals are drawn on the fine grid too: the chicken with its sickle tail, comb and wattle; the water buffalo with crescent horns, jointed legs and a herder child on its back, grazing in the open field; egrets with an S-neck and trailing legs; crows with fingered wings. Every person and prop takes a thin lacquer-black line where it meets the ground behind it, so a pale Soul reads on the heavens' eggshell floor as a dark figure does on the night street.
- **Grain.** Once a scene is painted, each device pixel of a known material takes a texture fixed to the panel (`atlas/detail.ts`): leaves gather into clumps lit on their upper left, roofs into rows of curved tiles, thatch into straw, wood and bark into grain, plaster, soil and stone into specks. People keep the detail they are drawn with.
- **Portraits.** The 48×48 portraits (painted at 96×96 device pixels) (identity card, Soul card, the Continue list, Kệ Kiếp) draw the same figures on a transparent board (`composePortrait.ts`, `finishFigure` in `lacquer.ts`). They have a lacquer-black outline and a gold rim, so they read on the paper skin and the lacquer one. A working Life wears its outfit, its belt dyed in the Territory's colour. A Soul wears its Role, its rank shows as a sash, a half halo or a crown of light, and its Realm sets the light and the rim metal.

## 7. Screens

### Landing (replaces the Soul list and the separate welcome gate)
Redesigned 2026-11-30 as a game title screen in sơn mài: the whole page wears the lacquer skin whatever the theme. One orchestrated load (the lacquer curtain lifts, the gold-leaf title inks in, a sheen passes over it every 12 s) and one scroll-driven story; everything else stays quiet.
1. **Hero: a full-viewport pixel diorama.** The Cycle cross-fades through five slots of 6 s (village by day → dusk → night → the Nại Hà bridge in Underworld light → dawn with a newborn); only the slot on screen runs at 12 fps. The lettering sits left over a lacquer scrim (centred on a phone) and leaves the scene clear on the right: the title "c'est la vie" in Alegreya 800 gold leaf, one line of premise, the big **Bắt đầu** button with **Tùy chọn** beside it at the same height (a round icon on a phone), then two equal cards, "Chơi tiếp" over the name of the Soul played last and "Quẻ hôm nay" over the place and year of the day's Fate Lot (each one line, cut with "…"), and the contract link. At its foot, a timeline of the five slots (click to jump; the running one fills) and a live strip of real births and deaths since the page opened (UN WPP 2024 rates, `worldPulse` in `heroCycle.ts`).
2. **Tùy chọn** opens as a sheet over the hero (a bottom sheet on a phone), inside the landing form so its button starts the Life: first name, era, optional Country, length of a Life (about 15, 25 or 40 minutes), and a met Imprint to start with. The Country defaults to random. When chosen, the birthplace is drawn from that Country's Territories by births in the selected year.
3. **Tiếp tục:** a row for each running Soul: portrait, name, Kiếp number, stage, birth year and place, Continue and Delete (or Restart when outdated).
4. **Luân hồi** told by scrolling: the diorama stays pinned (above the text on a phone) while four stops pass, Kiếp → Phán xét → Hậu kiếp → Đầu thai, each a son seal on a thread. The stop being read sets the picture and the light of the section (warm, Underworld blue, heaven gold, dawn).
5. **Bộ sưu tập:** the portraits of past Lives standing on a lacquer shelf with a gold edge, each with its birth year, and a link to the Chronicle; then **Sổ dấu ấn**, one ruled row (with the count met and a thin gold meter) that opens into the book: filters Tất cả / Đã nhận / Chưa nhận, ten Imprints a page laid out as a left and a right page (each entry as tall as its own text, every line starting on the same edge), and round arrow buttons around "1 / 6".
6. **The intro and 18+ content warning** as a contract to sign, "Khế ước đầu thai", on the Sổ Nam Tào paper of the birth page: two short clauses, an optional third with the "Bớt cảnh nặng" box and its note, a signature line and a red seal when signed. It opens by itself on the first visit and later from a small link under the Start button. (Settled 2026-11-28: the inline note with a disclosure was too wordy.)
7. **Account controls** in a small top-right menu: one "Đăng nhập" row that opens a modal to pick the provider, or, once signed in, the account's email and "Đăng xuất". An account error is shown once, with a retry, and never left as a permanent red line.

### Birth
1. **Lot drawing:** the Territory names cycle like a lottery drum in Alegreya, then stop on the result with the year and its odds.
2. **Nam Tào's page:** the page unrolls and the seal stamps (scale 1.4 → 1 with a slight rotation and an ink spread).
3. **Birth facts:**
   - Territory, Polity, place (rural or urban), family Standing, parents' work, siblings, Faith, life expectancy and under-5 mortality;
   - the comparison with the player's real country, once English or a country setting exists (after MVP).
4. **"Bắt đầu Kiếp này"** turns the page into the play screen.

### Play: Life and Afterlife
As laid out in §5. Year ticks animate:
- the Age counter rolls;
- the scene cross-fades;
- feed lines ink in;
- stat bars slide.

### Death (before Judgment)
1. **Last moments:** 5–8 highlight scenes (picked client-side from milestone and hardship lines), each with its age and line. Tap to advance; Skip is always shown.
2. **Funeral** following the Faith.
3. **Epitaph:** the name, the years, born in and laid to rest in, the days lived, and the death line.
4. **Life record:**
   - a facts grid;
   - Legacy on 6 axes;
   - the life map and survival curve;
   - income-rank and wealth curves when the data exists;
   - moments to remember;
   - Share.
5. **Bắc Đẩu's seal** closes the book, then the vàng-mã burn transition into the Judgment scene.

A death in the first year shortens this to the epitaph and the transition.

### Chronicle
A shelf of Souls. Each opens to its Lives as ledger pages with portraits, Realms passed and Legacy.

## 8. Motion catalogue

All motion is off under `prefers-reduced-motion` or the "Giảm chuyển động" setting (section 4, "Reading settings"), which fall back to instant swaps or fades of 150 ms or less. Scripts ask `prefersReducedMotion()` (`web/src/readingPreferences.tsx`), never `matchMedia` directly.

Motion must be **smooth**: use ease-out or spring-like cubic-bézier curves, 60 fps transforms and opacity, and cross-fades between scenes. Do not use `steps()` timing to fake a pixel look; the pixel look comes from the sprites, not from choppy motion.

| Moment | Motion |
|---|---|
| Landing hero | curtain lifts and the title inks in once; the Cycle cross-fades with a slow push-in, parallax layers, drifting incense smoke, rising embers, the slot timeline fills |
| Landing story | the pinned diorama cross-fades and the section light shifts as each stop of Luân hồi is read |
| Start / Đầu thai | page-turn into the lot drawing |
| Lot drawing | drum spin with deceleration |
| Seal | stamp with ink spread |
| Year tick | Age counter rolls; scene cross-fades; feed line inks in; stat delta flash |
| Decision | sheet or card rises; options stagger in by 40 ms; auto countdown bar |
| Choice made | chosen option presses (pixel shadow collapses); the sheet drops |
| Death | scene desaturates; last moments cross-fade; candle flicker; seal closes |
| Life → Afterlife | paper edges burn into lacquer (CSS mask with a noise texture), embers rise |
| Realm change | lacquer glow shifts to the new Realm tint |
| Rebirth | lacquer cracks into light and the paper page returns |

Use CSS keyframes and the Web Animations API. A small helper may be added, and Motion (`motion` on npm) is allowed (already listed in `game-design.md`). Keep canvas scene rendering in `web/src/scene/`; animation wraps it.

## 9. Engine additions in this phase

- **Effect hint per choice:** a short summary of which stats and money tend to go up or down. It is derived from the choice's outcome table weighted by probability, is sent on `Choice`, and covers decision cards and spend options.
- **Income rank:** the player's income percentile within the Territory of Residence, shown in the money panel.

Everything else in the teardown's gap list waits until after MVP:
- the four people born in the same second;
- memorials and other social features;
- keepsakes;
- music.


## 10. Choosing a Pursuit (settled 2026-11-28, Life and Afterlife alike)

- **The "Định hướng" card** leads the right column, above the family card ("Quan hệ") (renamed and reordered 2026-11-29). It shows the current Pursuit as a chip, a one-line description and a "Đổi hướng đi" button. Below, "Nghề nghiệp và kỹ năng" (Occupation, job offers, Skills) is a fold that starts open (2026-11-29). On a phone the card sits on the Sổ đời tab.
- **"Đổi hướng đi"** opens a modal of described cards, grouped by kind.
  - Each card says what the Pursuit leads to, which stats or Skills matter, and why it is locked if it is (age, era, place, Realm, Role).
  - The player chooses a main Pursuit, then an optional secondary one (a Life only).
  - The step buttons (Tiếp tục, Quay lại, Xác nhận) sit in a fixed footer of the modal; only the list scrolls (2026-11-29).
- **Decision cards at milestones** ask for a Pursuit at the right moment:
  - in a Life: around 15, 18, after losing a job, and at retirement;
  - in the Afterlife: on arriving in a Realm and when the Role or rank changes. The moves between Realms, rebirth and Abiding are not Pursuits (ADR 0022): they come as Offer cards ("Lời mời", accept or "Ở lại") or as a Sentence line in the feed.
- **The Afterlife** uses the same card, modal and milestone cards for its Realm Pursuits. Examples are waiting for review, serving, atoning, appealing, and the Pursuits of Heaven, Purgatory and the other Realms; a Realm Pursuit only changes the Realm's stats. The lacquer skin applies.
- **As built, descriptions:** every Life Pursuit carries `group`, `summary`, `matters` and, with a `when`, a `locked` reason in `content/pursuits.yml` (all required). A Realm Pursuit's line, "what counts" and lock reason are derived from its growth and a plain `soul.<stat> >= n` condition ("Cần Công đức ≥ 70, Nghiệp ≤ 35"); an optional `summary` or `locked` in the YAML overrides them. The Afterlife group is the Realm (the Role for a rank's own Pursuits, "Dương gian" for watching the living). The age window of a Life Pursuit gives its own reason ("Từ 16 tuổi"), re-read in the client for the year on screen.
- **As built, milestone cards:** `events/milestones.yml` (Life) and `events/afterlife_milestones.yml` are all draft. The age cards (15–17 and 18–20) are drawn once, at the first card of the window. The engine plans `milestone_job_lost` and `milestone_retired` for the next year, and queues `milestone_arrive_<realm>` and `milestone_rank_<role>_<rank>` in the Afterlife when such a card exists, raising it ahead of a Role's quest card. Only the Ten Courts, Vọng Hương Đài, the hungry ghosts, Heaven and the tenth king of the Underworld ladder have cards so far; the other Realms and Cosmologies are still to do.
- **As built, tests:** the seeded scenario tests load the content without the two milestone files (`shippedFS`, `loadSample`), because the cards add decisions and shift every seeded Life; `TestPursuitMilestoneCards` covers them on the shipped content.
- **Ledger:** every change is a line in the life record, as for Lives ("▸ Đổi hướng đi · Quyết định: …").
