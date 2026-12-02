---
name: vi-voice-refine
description: Literary second pass over Vietnamese player text that vi-voice-polish already smoothed — evocative titles, Hán-Việt names, fuller spoken rhythm, weightier words, sharper images — in the author's own voice, distilled from the author's hand edits. Use when asked to refine, "nâng văn", "trau chuốt thêm", "cho văn hay hơn", "theo giọng tôi" any content file, card set or Imprint.
---

# Vietnamese voice refine

The author's voice is [`docs/vietnamese-voice.md`](../../../docs/vietnamese-voice.md): read it and its
examples (`docs/vietnamese-voice-examples.md`) whole before you change a line. New content is written in
that voice from the start; this skill brings existing text, drafted or polished before, up to it.

What may change, the YAML rules, the guardrail and the checks are those of
`.agents/skills/vi-voice-polish/SKILL.md` ("What you may change", "Hard rules", workflow steps 3–5):
read it first. This skill replaces only the **voice** and keeps **its own ledger**.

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
   voice's moves; list the others.
3. **Record** what you finished, the whole file or only the cards you did:
   ```sh
   cd tools && go run ./polishcheck -pass refine -record ../content/events/<file>.yml
   cd tools && go run ./polishcheck -pass refine -record -only card_a,card_b ../content/events/<file>.yml
   ```
4. **Do not commit.** Leave texts, golden file and ledger in the working tree for the author.

## Report

The vi-voice-polish report (table Trước | Sau | Lý do, warnings, "Needs a decision", checks), with
"Lý do" naming the move (*tựa chủ đề*, *nhịp đầy*, *nhấn từ*, *hình ảnh*, *sử thi*, *lược thừa*).
