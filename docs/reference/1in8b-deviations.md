# Deviations from 1in8b: the register

The rule (ADR 0010, 2026-11-28): wherever C'est la vie differs from 1in8b.life, the difference must answer three questions:
- **Improvement?** Yes, no, or a forced change (by ADR 0010 or by our own mechanics).
- **Why?**
- **Keep?** Keep, revert to the 1in8b pattern, or test.

A change that is not an improvement and not forced goes back to the 1in8b pattern. New deviations are added here in the same commit that introduces them. The baseline is `docs/reference/1in8b-teardown.md`.

| # | Area | 1in8b | C'est la vie | Improvement? | Why | Keep? |
|---|---|---|---|---|---|---|
| 1 | Palette | pink and teal on dark blue-green | Đông Hồ paper (son, hoa hòe, chàm, lá) for a Life, sơn mài lacquer and gold for the Afterlife | Forced | ADR 0010 forbids their palette. The lacquer skin also marks the Life → Afterlife switch, which 1in8b does not have | Keep |
| 2 | Document voice | civil registry: Birth registration, Identity record with MRZ lines, Record of death with a serial number | Sổ Sinh Tử: Nam Tào's page at birth, Bắc Đẩu's seal at death | Forced, and a plus for the Afterlife | ADR 0010 forbids their voice. The ledger leads straight into Judgment | Keep. Use the passport-like *layout* (photo, label grid), which is a generic pattern |
| 3 | Body font | IBM Plex Sans KR | Be Vietnam Pro | Yes | It is designed for Vietnamese diacritics, the game's first language | Keep |
| 4 | Display font | Hahmlet | Alegreya | Neutral | We need a serif with full Vietnamese support. Hahmlet's Vietnamese subset is not confirmed | Keep |
| 5 | Numbers font | Hahmlet serif for money and the age | VT323 pixel digits | **No** | The user found pixel money figures hard to read (2026-11-28) | **Revert** for money and stats (serif). Test keeping it only for the Age counter |
| 6 | Decision card | modal over the centre column; side columns stay visible | centred full-page modal; the whole page dims and blurs | **No, probably worse** | While deciding, the player cannot see stats, money or family, which the choice depends on | **Revert to the 1in8b pattern:** the modal sits over the centre column, side columns stay readable, and only the centre is dimmed |
| 7 | Risk chip on options | none, only effect hints | effect hints plus a risk chip (thấp / vừa / cao / liều lĩnh) | Yes | Dark paths are central to our design and the odds are hidden, so the risk label is the only honest signal | Keep |
| 8 | Stats shown | 4 core | 4 core, plus Power, Renown, Heat, Underworld ties and Devotion when non-zero | Forced | Our dark-path mechanics run on those stats | Keep, but hidden at zero |
| 9 | Scene | wide short banner (about 3:1) with the household line-up and a caption | was 16:9 and tall | No | It took the screen away from the ledger | **Revert** to a wide banner (phase 9c polish) |
| 10 | Year density | 2–4 lines a year | under 0.5 a year (one event slot at 45%) | No | The ledger felt empty | **Revert:** two streams, Moments and system lines, at least 2 a year (phase 9c) |
| 11 | Focus | chips with a context line and effect hints | a select, then bare chips | No | Options looked unexplained | **Revert:** context line plus hints under each chip |
| 12 | Saving | browser only (server only with the paid pass) | server, per account, replayable | Yes | Works across devices and enables Chronicle and sharing | Keep. A reload must still restore the ledger, which is a bug to fix |
| 13 | Landing hero | huge typographic title, live birth and death counters, world map of births, birth-odds chart | looping pixel Cycle diorama, title, Đầu thai | **Unproven** | The user asked for a game-like title screen. But 1in8b's hero sells the premise with data, and ours shows no data | **Test:** keep the diorama and add a small data strip (births per second, odds by Territory from our world data) |
| 14 | Live and social layer | players online, birth ticker, shared lives, memorials | none | No, a gap | Out of MVP scope (social layer is after MVP) | Gap, after MVP |
| 15 | Birth page extras | odds sentence, map pin, comparison with the player's real country, 4 cohort peers | none of these yet | No, a gap | Not built yet | Gap: odds sentence and map first |
| 16 | Death flow | last moments, funeral, epitaph, record page | same, plus Bắc Đẩu's seal and the vàng-mã burn into Judgment | Yes | It bridges into our Afterlife, which 1in8b does not have | Keep |
| 17 | Auto mode | the pre-selected option is highlighted during the countdown | random pick with no highlight | No | The player cannot see what auto will do | **Revert:** pick in advance and highlight it |
| 18 | Mobile | not checked | bottom tab bar (Sổ đời, Bản thân, Gia đình, Thế giới, Tiền) | Unknown | 1in8b's mobile layout was not seen | Test against 1in8b on a phone |
| 19 | Theme and account controls | visible toolbar buttons | inside a "⋯" menu | Neutral | Saves HUD space; used rarely | Keep |
| 20 | Monetisation | keepsake pass, gifts, merch | none (content packs only, after MVP) | Forced | `game-design.md`: never sell RNG advantages; no monetisation in MVP | Keep |
| 21 | Birthplace picker | countries | the four Vietnamese Territories shown separately (Bắc Bộ, Bắc Trung Bộ…) | **No** | Splitting Vietnam by region is an engine concern: history differs by region. A player picks a country | **Revert:** pick a country; within Vietnam the engine draws the Territory by real births |
| 22 | Ledger across Lives | one page per life | the previous Life's lines stayed after rebirth | No, a bug | — | **Fix:** the ledger shows only the current Life, then its Judgment and Afterlife; past Lives live in the Chronicle |
| 23 | Type scale | compact: body 14–15 px, small labels, panel titles about 18 px, tight panel padding | large type (16–28 px), generous padding | **No** | The play screen is dense. Large type ate the layout (user, 2026-11-28) | **Revert:** use the compact scale |
| 24 | Focus by age | each age band has its own focus set, with a context line ("Trẻ phải đi làm…" · place) and a note that auto mode picks the focus too | one adult set for every age, plus a "too young" note | **No** | Children do not have "Công việc" or "Trau dồi bản thân". The set must fit the age | **Revert:** age-banded focus sets defined in content; adult ids are kept for saved choice logs |
| 25 | Scene caption | "place · home · with your parents and a sister" | "Trung Quốc · Nông thôn · Nhà cùng mẹ, cha" | No | Not natural Vietnamese | **Revert:** e.g. "Nông thôn Trung Quốc · sống cùng cha mẹ và 2 anh chị em" |
| 26 | Money panel | a flat list: net worth and yearly income in readable units (triệu đồng) with PPP dollars and the monthly amount; income position in the country and the world; last year's change broken into lines; belongings; getting around; Spend; where a year's income goes, as a bar | large figures with long decimals, details collapsed | **No** | Hard to scan, and the key facts were hidden | **Revert:** use the flat 1in8b-like list; compact amounts ("7,4 triệu đồng") |
| 27 | Life record height | a fixed-height box that scrolls inside | grew with the page (one page scroll for everything) | No | A long Life pushed every panel below it out of reach | **Revert:** the record has a maximum height (about 36 rem / 70 vh) and scrolls inside; the rest of the page keeps one page scroll |
