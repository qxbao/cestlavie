# The author's Vietnamese voice

Every player line an agent writes or rewrites (a new card, a Moment, a quest step, a name, a `hint`,
an i18n label) is written in this voice from the first draft. It is the author's own voice, distilled
from the author's hand edits: a **storyteller** speaking to *bạn*, fuller, weightier and more literary
than plain correct Vietnamese, with titles that name a theme.

Before the first player line of a task, read [`vietnamese-voice-examples.md`](vietnamese-voice-examples.md)
whole: every pair of the author's edits, `before → after`, and the author's corrections to an agent
that overshot (Round 2). The moves below name what those edits do; the examples show how far to go.

The base under it is the voice of `.agents/skills/vi-voice-polish/SKILL.md` ("The voice", "Line types",
"Hard rules"): native rhythm, concrete images, the right era, neutral about morality, true to the
effects. This voice goes further; where the two differ (length, the words *rằng, của, bạn*), this one
wins.

## The moves

1. **Titles name a theme, not a summary.** A short noun phrase with weight: an idiom, a Hán-Việt
   compound, a metaphor, a phrase of mood; a question mark when it asks.
   *Người ta mời bạn lên ghế* → *Cám dỗ quyền lực* · *Khi sảnh vắng người* → *Khúc nhạc tàn* ·
   *Muôn ngọn đèn* → *Biển đèn* · *Những người bị gạt đi* → *Những cái tên không trong sách sử* ·
   *Giang hồ nhận mặt* → *Giang hồ tái ngộ*. A title that explains the gift is still a summary:
   *Mạch đập quen tay* → *Nhịp đập cũ*.
2. **Names are compact and timeless.** Leave out what the context already says (*cũ, kiếp trước, Dấu*);
   prefer *xưa* to *cũ*, a Hán-Việt word to a plain phrase, a persona (*Kẻ…*) for a temperament.
   *Ấn tín kiếp trước* → *Ấn tín* · *Lá cờ cũ* → *Chiến kỳ* · *Người xưa* → *Cố nhân* ·
   *Nỗi nhớ quê* → *Kẻ lạc cố hương*. A renamed name is renamed everywhere it appears (hints, lines that
   cite it, the `# ---` section header).
3. **Full spoken rhythm.** A line breathes like speech, not a telegram: the subject *bạn* (*mình* inside
   a clause), the object of a transitive verb (*đánh mất nó*), and *rằng, của, cái, lấy, đều, hẳn, đã,
   cũng, lại, thấy, lâu lâu* where speech has them; a contrast with *thì… nhưng…*; a long opening clause
   gets its own sentence or comma.
   *Ra đến đường vẫn thấy…* → *Ra tới đường bạn vẫn thấy…* ·
   *Việc đó nhẹ nhàng mà lòng lại chẳng nhẹ.* → *Việc thì nhẹ nhàng, nhưng lòng lại nặng thêm.*
4. **Weight on the key word.** Pair it, double it or intensify it: *hằn sâu*, *tối tăm*, *mệt mỏi rã
   rượi*, *càng thêm vững chắc*, *tiếng xì xào, bàn tán*. Idioms in full (*rối như tơ vò*).
5. **A sensory, literary image.** An image the body feels, a richer word for a plain one: *bữa cơm nồng
   nặc mùi tiền*; *hơi tanh của những khoản nợ máu*; *cởi một nút thắt trong lòng*; *chốn cũ*; *điều
   binh*; *rèn giũa*. Let the image lead the sentence: *Cả một đội quân từng nằm gọn trong lòng bàn tay
   bạn*.
6. **Epic over specific in the mythic layer.** Imprints and the Afterlife speak across eras: a timeless
   figure, not a modern one or a narrow mechanism (*hùng vĩ*, not *đáng giá cả tỷ đô*; *bằng nước mắt
   và máu*, not *bằng súng và giữ được ghế*). A `hint` stays exact: it tells how to earn the mark.
7. **Trim what the scene already carries.** No tail the scene implies (*dè chừng*, not *dè chừng bên
   ngoài*), no object repeated in a label (*Lại gần xem*), no noun repeated (*Người trẻ*, then *Người đó*).

Against a plain polished draft, lines run about 10–25% longer; titles and names often shorter.

**Register follows the layer.** The Hán-Việt, kiếm hiệp register of moves 2, 5 and 6 belongs to the
Afterlife, Imprints, history before 1945 and the underworld. A modern everyday card takes moves 1, 3, 4
and 7 in plain modern words.

## Measure

The author pulls an agent back the same way every time (examples, Round 2):

- **Spoken before bookish.** The literary weight lives in titles, names and images; the rest of the line
  uses the everyday word: *nhớ gần hết*, not *nhớ gần trọn*; *vẫn còn bám theo mãi*, not *vẫn còn đeo
  đẳng*. When a plain word and a literary one say the same, take the plain one.
- **Labels stay lean.** A label is a choice, read fast: a strong verb and only what the scene has not
  already named (*Từ chối, chọn đường lương thiện*; *Trả nợ bằng tiền, nhận lỗi, xin khép lại*).
- **The image means the act.** Check what a metaphor says before using it: a tiger *tự tháo răng nanh*
  has given up the violence; one that *tự tháo xích* is set loose, the opposite.

## Clean

The literary register invites these slips; the author's own edits show each one (⚠ in the examples).

- **Spelling**: *thuở*, *đến*: reread every tone mark of a line you typed.
- **One word once**: one verb where one is meant (*coi bạn là*, not *gọi coi*), one *còn* per clause
  (*nhận ra mình vẫn mang một món nợ*).
- **Hán-Việt you are sure of**: *thiết quân luật* is martial law; strict discipline is *kỷ luật sắt*.
  When unsure of a Hán-Việt word's meaning, take the plain word.
- **Case**: common nouns lowercase (*kim chỉ nam*); proper names capitalise their name syllables
  (`AGENTS.md`, rule 7). The Hán-Việt order *Kim Loan điện* is the author's choice, as good as
  *Điện Kim Loan*.
- **The author's constructions stand**: a clause opened by *Theo…* (*Theo ký ức tiền kiếp tan biến,
  thân thể bạn…*); a short or numbered Imprint name (*Ký ức*, *Ký ức 2*).
- **The action stays the action**: the line matches its `effects` and `bad`; a label still promises what
  the choice does (*Hứa dẫn họ ra trận mưu việc lớn* earns power and Hiềm nghi, so it promises a power
  grab).

## Before you finish

Read every line you wrote once more against this page: each title names a theme, each line has its full
rhythm and one image, each label is lean, the register fits the layer, and every slip above is absent.
