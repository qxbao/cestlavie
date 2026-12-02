---
name: vi-voice-polish
description: Polish the Vietnamese voice of C'est la vie's player-facing text — event and card titles, narration, choice labels, outcome lines, "why" explanations, Afterlife/Realm/Role text and the web UI labels in web/src/i18n.ts — so it reads like a native Vietnamese writer, not a translation, while changing nothing but wording. Use it whenever asked to polish, rewrite, smooth, "làm mượt", "trau chuốt", "sửa giọng văn", "viết lại cho tự nhiên" any content/*.yml file, a bucket, a Pursuit path or the i18n labels of this repo, even if the request only says "check the Vietnamese" or names one file.
---

# Vietnamese voice polish

C'est la vie is a life simulation: the player reads hundreds of short Vietnamese lines per Life. The
lines were drafted by AI agents and are correct but often stiff — translated-from-English rhythm,
", và" chains, flat verbs. Your job is to make them sound like a good Vietnamese writer wrote them,
**without changing what happens in the game**. The engine, the balance tests and the human review
depend on everything except the wording staying exactly as it is.

Read `AGENTS.md` (section "Player-facing Vietnamese text") and `GLOSSARY.md` once before you start.

## What you may change

Only the **string value** of player-facing keys in these files:

- `content/events/*.yml`, `content/afterlife/*.yml`, `content/pursuits.yml`, `content/life.yml`
  - keys: `title`, `name`, `names`, `text`, `label`, `why`, `hint`, and any key ending in `_text`, `_title`,
    `_continue`, `_stay`, `_label` (e.g. `cost_text`, `figure_text`, `gate_title`), plus `prefix`, `luck`,
    `death`, `betrayal`, `child`, `meet`, `dissolution`
- `content/briefs/<territory>/<period>.yml`: only `facts[].note.text`, the Vietnamese History Note a
  player can turn on. The English `fact`, `sources` and every other key stay as they are.
- `web/src/i18n.ts`: string values only, **except** the sections `stats`, `skills`, `risk`, `legacy`,
  `roles` — those are fixed display names that must match `docs/game-design.md`.

The guardrail accepts no other file: `content/moments/`, `content/rites.yml`, `content/offices.yml`, `content/karma.yml`, `content/disasters.yml`, `content/occupations.yml`, `content/routes.yml` and the rest of `content/` fail `polishcheck` even for wording (ask the user before widening `polishable` in `tools/polishcheck/main.go`).

Everything else is off limits, because code and tests read it: ids, `when`/odds expressions, `effects`,
`weight`, `bad`, `deeds`, `then`, `status`, `sensitive`, `brief`, `scene`, YAML anchors (`&name`) and
aliases (`*name`), comments, key order, file layout. Do not add, remove, split or merge cards, choices
or outcomes. Never touch `content/world/`, `content/schema/`, the rest of `content/briefs/`, or
`content/reviews/` (except the ledger, which only `polishcheck -record` writes).

Cards of any review status may be polished (draft, checked, reviewed). Leave the `status` line alone:
the guardrail lists every changed reviewed or sensitive card for a human to glance at.

## The voice

The narrator speaks to the player as **bạn**, in present-tense, concrete Vietnamese. This is the base
of the author's voice, `docs/vietnamese-voice.md`: a line already in that voice keeps it (its theme
title, its full rhythm with *bạn, rằng, của*, its length), and where the two pages differ, that one wins.
Aim for:

- **Native rhythm, not translation.** Vietnamese rarely chains clauses with ", và". Prefer two short
  sentences, a comma pause, or a verb that carries the link.
  - Stiff: *Bạn chờ hàng tháng rồi cũng có giấy phép.* → *Chờ mòn mỏi mấy tháng, tờ giấy phép rồi cũng về tay bạn.*
  - Stiff: *Bạn có trong tay một khoản tiền ngoài dự tính.* → *Một món tiền bỗng dưng rơi vào tay bạn.*
- **Strip AI-translation tics.** Drafts often carry calques that immediately read like machine Vietnamese — rewrite them aggressively:
  - Truncated glossary or awkward titles: *hồn già / vài hồn / các hồn* → *linh hồn* (or *người* when natural; keep fixed compounds like *cô hồn, đón hồn, Hồn lực*); *bà Mạnh Bà / bà lão Mạnh Bà* → *Mạnh Bà*.
  - Adverbial calques: *một cách chậm rãi / một cách ngấu nghiến* → *chậm rãi / ngấu nghiến*.
  - Overused passive & fillers: *bị đặt dấu hỏi, được ghi nhận, nói rằng, những điều mà, của bạn* in every clause → drop *rằng / mà / của bạn* when context is clear; use active verbs.
  - Flat *"Bạn thấy lòng mình..."*: replace *"Bạn thấy lòng nhẹ đi"* / *"Bạn cảm thấy..."* with a concrete sensation or tighter phrasing (*lòng nhẹ bẫng*, *ngực thắt lại*).
- **Concrete over abstract.** A gesture, an object, a sound beats a summary (*phong bì*, *con dấu*,
  *tiếng mõ*, *bát cơm nguội*). One image per line is enough.
- **Era and place.** Vocabulary must fit the card's period and Territory (see its `when`: `year`,
  `territory`). *Quan, nha môn, lính lệ* before 1945 in Vietnam; *cán bộ, hợp tác xã, tem phiếu* only
  where and when they existed; *đô la, điện thoại, mạng* only in modern cards. When a card spans eras,
  keep the wording era-neutral rather than guessing.
  - **Shared choices (YAML anchors).** A block marked `&name` is reused by every card that writes
    `*name`, often cards of other eras (the imperial exam's choices were reused by the 1920+ and 1980+
    state exams, so *bảng vàng* and *dùi mài kinh sử* reached a modern civil-service exam). Before
    rewording a line under an anchor, read every card that uses it; the wording must fit all of them.
    If it cannot, leave it and list it under "Needs a decision" (splitting the anchor is a structure
    change, not polish).
- **Neutral about morality.** Dark choices are narrated as plainly as bright ones: no *lương tâm cắn
  rứt*, *tội lỗi*, *đáng đời*, *quả báo* unless the line already said so. Judging Deeds is the
  Afterlife's job (ADR 0002), not the narrator's. A successful bribe is told as a success.
  - Guilt can also sneak in as an image or a punchline. Tell what happened, not how the player should
    feel about it. Real cases the review pass sent back:
    - *Bạn nuốt vội, chẳng dám nhìn ai. Vị bánh chẳng bù nổi tảng đá đè nặng trong ngực sau đó.* →
      *Bạn nuốt vội mẩu bánh. Cơn đói dịu đi được một lúc.*
    - *…đàn con vẫn nguyên vẹn, chỉ có bạn cúi gằm đầu hổ thẹn.* → *…đàn con vẫn nguyên vẹn, ríu rít
      chạy ra đón bạn.*
    - *Sự mát mẻ ấy không đáng giá bằng nó đã hứa.* → *Chút hơi mát ấy giúp bạn cầm cự thêm được một lúc.*
  - Words to avoid after a dark choice: *hổ thẹn, áy náy, day dứt, cắn rứt, không đáng, chẳng bù nổi*.
    A bright choice may get warmth; a dark one gets its concrete gain or loss.
- **Truthful to the outcome.** The line must match its `effects` and `bad` flag: if health drops,
  something hurts; if wealth rises, money comes in. Never promise or hide a consequence the effects
  don't have.
- **Grammar and idiom.** Common slips the review pass caught:
  - Fixed idioms in full and in order: *mạng sống như chỉ mành treo chuông* (not *chỉ mành chuông treo*).
  - Negation: *không ai có quyền…* (not *ai cũng không có quyền…*).
  - A comma between two clauses: *bạn bị thương, may mắn không nặng*.
  - Every phrase hangs on the right subject: *con chó vểnh tai* — not *sân vườn vẫn bình yên, tai vểnh
    lên*; gestures fit who receives them (*vỗ cổ con ngựa*, not *vỗ vai*).
  - Long chains of *rồi… và… rồi* become two sentences.
- **Dry, a little dark, never preachy.** 18+ narrative tone: war, crime, sex and death may be named;
  sex is never described explicitly; nothing sexual near children; no real-world how-to.

### Line types

| Key | Shape |
|---|---|
| `title` | 2–6 words, no final period. A name for the moment, not a summary. |
| `text` (card) | 1–2 sentences that set the scene and the stake. |
| `label` (choice) | A short action, ≤ 8 words, no period, starts with a verb when it can. |
| `text` (outcome) | 1 sentence, what happened to *bạn*; match the effects. |
| `why` | A clause read after "Vì " in the UI: lowercase start, no period (*bạn có người đỡ đầu*). |
| `*_text` with `{placeholders}` | Keep every `{name}`, `{age}`, `{year}`, `{territory}`, `{polity}` exactly once each. |

Keep each line about the same length as before (cards have little room).

### Hard rules (the guardrail checks these)

1. Modern tone-mark style: *hòa, khỏe, khóe, thủy* — never *hoà, khoẻ, khoé, thuỷ*.
2. No English inside Vietnamese text (*Heat, Legacy, Pursuit…*): use the in-game names (*Hiềm nghi,
   Di sản, Hướng đi…*, see `web/src/i18n.ts`) or plain words.
3. The player's gender is unknown: *bạn*; never *anh ấy*, *hai cha con* unless the card's `when` fixes it.
4. No sexual double meanings around children (*bắt nạt*, never *hiếp*).
5. Glossary terms are fixed: Linh hồn, Kiếp, Hậu kiếp, Cõi giới, Phán xét, Hành vi, Dấu ấn, Cửa luân
   hồi, Vai trò, Âm phủ – Lục Đạo, Sùng đạo… Don't swap them for synonyms.
6. Spelling: when unsure of a word, choose a plainer one.
7. Proper names capitalise every syllable: *Uổng Tử Thành, Vọng Hương Đài, Thập Điện, Thiên Đình, Tịnh Độ,
   Ngọc Hoàng, Mạnh Bà, cầu Nại Hà*, the hells (*Đao Sơn, Vô Gián*…). A deity class used as a common noun
   stays lowercase (*một sơn thần, miếu thổ địa*); as a name or title it is capitalised (*Thổ Địa, Hà Bá*).

## Workflow

1. **Scope — only what is due.** The ledger `content/reviews/polish.yml` remembers every text unit
   (a card, the loose texts of a file, or `web/src/i18n.ts`) already polished, with a hash of its
   wording. Start by listing what is still due:
   ```sh
   make polish-todo                                       # everything due (cd tools && go run ./polishcheck -todo)
   cd tools && go run ./polishcheck -todo ../content/events/path_civil.yml   # one file
   ```
   Polish only the units it lists: they are new, or someone changed their wording after the last
   polish. Re-polishing a unit that is not listed wastes the reviewers' time and churns approved text,
   so leave it alone even if you would phrase it differently. Within what is due, polish **thoroughly**
   for whatever scope you were asked (a file, a Pursuit path, i18n, or a cross-file pattern); if the
   request has no scope at all, do one full file and stop.
2. **Read each card whole — and rewrite boldly.** Read title, text, every choice and outcome, its
   `when` and `effects` before rewriting any line, then rewrite lines together so the card reads as
   one scene. For due units, do not settle for minimal comma tweaks on stiff AI drafts: if a sentence
   has translation rhythm, flat verbs, or AI tics, recast it cleanly in natural Vietnamese.
3. **Edit in place**, string values only, keeping YAML valid: quote a value that contains `: ` or
   starts with a special character, keep one-line scalars one line.
4. **Do not fix meaning.** If a line is historically wrong, contradicts its effects, moralises in a
   way you can't remove by wording alone, or the card seems mechanically odd, leave the meaning as
   it is and list it under "Needs a decision" in your report.
5. **Run the guardrail and checks** from the repository root:
   ```sh
   make polish-check && cd tools && go run ./contentlint ../content   # polish-check = cd tools && go run ./polishcheck
   cd .. && make golden                                               # texts are in the golden replay
   make check
   ```
   Any `ERROR` from polishcheck means you changed something that is not wording: undo that change, do
   not work around the check. Read every `WARN` and either justify it in the report or revert.
   Updating the golden file is expected after a text change and is the only test file you may touch.
6. **Record what you finished**, once the checks are green, so the next run skips it:
   ```sh
   cd tools && go run ./polishcheck -record ../content/events/path_civil.yml [more files...]
   ```
   Record a file only when you went through **all** of its due units — including units you read and
   decided to keep as they are; a half-done file stays unrecorded. `-record` writes only the ledger.
7. **Do not commit.** Leave the changes (texts, golden file, ledger) in the working tree for review.

## Report

End with this report (in Vietnamese is fine):

```
## Polish report — <scope>

| Card / key | Trước | Sau | Lý do |
|---|---|---|---|
| bribe_official · choices.pay.outcomes[0].text | Viên chức nhận phong bì và giấy phép được cấp. | Phong bì vừa đặt xuống, con dấu đã đóng. | câu kể lể → hình ảnh cụ thể |

### Warnings from polishcheck
- <each WARN line> — <why it is fine, or "reverted">

### Needs a decision (meaning not changed)
- <card id>: <the problem> — <suggested fix>

### Checks
polishcheck: N texts changed, W warnings, 0 errors · contentlint OK · golden updated · make check OK
Recorded in the ledger: <files> · still due elsewhere: <polishcheck -todo summary line>
```

Keep "Lý do" to a few words (*sai chính tả*, *giọng dịch*, *lệch thời đại*, *dài dòng*, *thiếu hình ảnh*).
