---
name: vi-voice-refine
description: Literary second pass over Vietnamese player text that vi-voice-polish already smoothed — evocative titles, Hán-Việt names, fuller spoken rhythm, weightier words, sharper images — in the author's own voice, distilled from the author's hand edits. Use when asked to refine, "nâng văn", "trau chuốt thêm", "cho văn hay hơn", "theo giọng tôi" any content file, card set or Imprint.
---

# Vietnamese voice refine

`vi-voice-polish` turns AI drafts into correct, native Vietnamese. That is not yet the author's voice:
the author re-edited polished lines by hand toward a **storyteller's** voice — fuller, weightier, more
literary, with titles that name a theme. This skill applies that voice so the author no longer has to.

What may change, the YAML rules, the guardrail and the checks are those of
`.agents/skills/vi-voice-polish/SKILL.md` ("What you may change", "Hard rules", workflow steps 3–5):
read it first. This skill replaces only the **voice** and keeps **its own ledger**.

## The voice

Read [`examples.md`](examples.md) whole before writing a line: it holds all 147 lines the author
re-edited, before → after, then the author's corrections to an agent refine ("Round 2": where an agent
overshoots). The moves below name what those edits do; the examples show how far to go.

1. **Titles name a theme, not a summary.** A short noun phrase with weight: an idiom, a Hán-Việt
   compound, a metaphor, a phrase of mood; a question mark when it asks.
   *Người ta mời bạn lên ghế* → *Cám dỗ quyền lực* · *Khi sảnh vắng người* → *Khúc nhạc tàn* ·
   *Muôn ngọn đèn* → *Biển đèn* · *Những người bị gạt đi* → *Những cái tên không trong sách sử* ·
   *Giang hồ nhận mặt* → *Giang hồ tái ngộ*. A title that explains the gift is still a summary:
   *Mạch đập quen tay* → *Nhịp đập cũ*.
2. **Names are compact and timeless.** Drop what the context already says (*cũ, kiếp trước, Dấu*),
   prefer *xưa* to *cũ*, a Hán-Việt word to a plain phrase, a persona (*Kẻ…*) for a temperament.
   *Ấn tín kiếp trước* → *Ấn tín* · *Lá cờ cũ* → *Chiến kỳ* · *Người xưa* → *Cố nhân* ·
   *Nỗi nhớ quê* → *Kẻ lạc cố hương*. A renamed name is renamed everywhere it appears (hints, lines that
   cite it, the `# ---` section header).
3. **Full spoken rhythm.** The polish pass clipped lines; give them back their breath. Restore the
   subject *bạn* (*mình* inside a clause), the object of a transitive verb (*đánh mất* → *đánh mất nó*),
   and *rằng, của, cái, lấy, đều, hẳn, đã, cũng, lại, thấy, lâu lâu* where the clipped line reads like a
   telegram; mark a contrast with *thì… nhưng…*; give a long opening clause its own sentence or comma.
   *Ra đến đường vẫn thấy…* → *Ra tới đường bạn vẫn thấy…* ·
   *Việc đó nhẹ nhàng mà lòng lại chẳng nhẹ.* → *Việc thì nhẹ nhàng, nhưng lòng lại nặng thêm.*
4. **Weight on the key word.** Pair it, double it or intensify it: *hằn* → *hằn sâu*, *tối* → *tối tăm*,
   *rã rượi* → *mệt mỏi rã rượi*, *vững* → *càng thêm vững chắc*, *tiếng xì xào* → *tiếng xì xào, bàn tán*.
   Finish a half idiom (*rối như tơ* → *rối như tơ vò*).
5. **A sensory, literary image.** Swap a flat or abstract image for one the body feels, or a plain
   word for a richer one: *bữa cơm toàn chuyện tiền* → *bữa cơm nồng nặc mùi tiền*; *cái bóng của
   những món nợ máu* → *hơi tanh của những khoản nợ máu*; *cởi một sợi dây* → *cởi một nút thắt trong
   lòng*; *chỗ cũ* → *chốn cũ*; *thúc quân* → *điều binh*; *dạy* → *rèn giũa*. Turn the sentence so the
   image leads: *Bạn từng nắm trong tay cả một quân đội* → *Cả một đội quân từng nằm gọn trong lòng bàn tay bạn*.
6. **Epic over specific in the mythic layer.** Imprints and the Afterlife speak across eras: trade a
   modern figure or a narrow mechanism for a timeless one (*đáng giá cả tỷ đô* → *hùng vĩ*; *bằng súng
   và giữ được ghế* → *bằng nước mắt và máu*). A `hint` stays exact: it tells how to earn the mark.
7. **Trim what the scene already carries.** A tail (*dè chừng bên ngoài* → *dè chừng*), a repeated
   object in a label (*Lại gần xem mâm cúng* → *Lại gần xem*), a repeated noun (*Người trẻ* the second
   time → *Người đó*).

Lines grow by about 10–25%; a title or name may shrink. **Register follows the layer**: the Hán-Việt,
kiếm hiệp register of moves 2, 5 and 6 belongs to the Afterlife, Imprints, history before 1945 and the
underworld; a modern everyday card takes moves 1, 3, 4 and 7 in plain modern words.

## Don't overshoot

The author's corrections to an agent refine all pull the same way (examples.md, "Round 2"):

- **Spoken before bookish.** The literary weight lives in titles, names and images, not in trading an
  everyday word for a bookish one: *nhớ gần trọn* → *nhớ gần hết*, *vẫn còn đeo đẳng* → *vẫn còn bám
  theo mãi*. When a plain word and a literary one say the same, keep the plain one.
- **Labels stay lean.** A label is a choice, read fast: refine its verb, never pad it with the object
  the scene already names (*Từ chối ghế đầu bàn* → *Từ chối*; *bằng tiền của* → *bằng tiền*).
- **The image must mean the act.** Check what the metaphor says before using it: a tiger *tự tháo xích*
  is set loose, the opposite of leaving the underworld; *tự tháo răng nanh* gives up the violence.

## Keep the voice clean

The literary register invites these slips; the author's own edits show each one (⚠ in `examples.md`).

- **Spelling**: *thuở*, never *thưở*; *đến*, never *đén*: reread every tone mark of a line you typed.
- **One word once**: no *gọi coi*, no doubled *bộ*, no *còn… còn* in one clause (*còn bạn nhận ra mình
  còn một món nợ* → *còn bạn nhận ra mình vẫn mang một món nợ*).
- **Hán-Việt you are sure of**: *thiết quân luật* is martial law, not strict discipline (*kỷ luật sắt*).
  When unsure of a Hán-Việt word's meaning, keep the plain word.
- **Case**: common nouns lowercase (*kim chỉ nam*); proper names capitalise their name syllables
  (polish rule 7). The Hán-Việt order *Kim Loan điện* is the author's choice, as good as *Điện Kim Loan*.
- **Not slips**: a clause opened by *Theo…* (*Theo ký ức tiền kiếp tan biến, thân thể bạn…*) is the
  author's construction; an Imprint name may be short and even numbered (*Ký ức*, *Ký ức 2*). Leave them.
- **The action stays the action**: a richer verb must not change what the choice does; the line still
  matches its `effects` and `bad` (*Hứa dẫn họ ra trận mưu việc lớn* earns power and Hiềm nghi, so the
  label must still promise a power grab).

## Workflow

1. **Scope — only what is due.** The refine ledger `content/reviews/refine.yml` is separate from the
   polish ledger; it lists what this pass already did.
   ```sh
   make refine-todo                                                     # everything due
   cd tools && go run ./polishcheck -pass refine -todo ../content/events/<file>.yml
   ```
   Refine what is due, card by card (title, text, every choice and outcome together, read with its
   `when` and `effects`). A unit not yet polished is still fine to refine: this pass does both jobs.
2. **Edit, then check** as in vi-voice-polish steps 3–5 (`make polish-check` must end with 0 errors,
   then contentlint, `make golden`, `make check`). Each length WARN is expected when it follows the
   moves above; list the others.
3. **Record** what you finished, the whole file or only the cards you did:
   ```sh
   cd tools && go run ./polishcheck -pass refine -record ../content/events/<file>.yml
   cd tools && go run ./polishcheck -pass refine -record -only card_a,card_b ../content/events/<file>.yml
   ```
4. **Do not commit.** Leave texts, golden file and ledger in the working tree for the author.

## Report

The vi-voice-polish report (table Trước | Sau | Lý do, warnings, "Needs a decision", checks), with
"Lý do" naming the move (*tựa chủ đề*, *nhịp đầy*, *nhấn từ*, *hình ảnh*, *sử thi*, *lược thừa*).
