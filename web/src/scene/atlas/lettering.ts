import type { Material, Paint, Tone } from "../paint";

/** A 3×5 pixel alphabet for shop signs and steles, with the Vietnamese tone marks drawn above (or below) the letter.
 *  Only the letters the scenes spell are drawn; add a glyph here before a scene uses a new word. */
const glyphs: Readonly<Record<string, readonly string[]>> = {
  A: [" # ", "# #", "###", "# #", "# #"], B: ["## ", "# #", "## ", "# #", "## "], C: [" ##", "#  ", "#  ", "#  ", " ##"],
  D: ["## ", "# #", "# #", "# #", "## "], E: ["###", "#  ", "## ", "#  ", "###"], H: ["# #", "# #", "###", "# #", "# #"],
  I: ["###", " # ", " # ", " # ", "###"], M: ["#   #", "## ##", "# # #", "#   #", "#   #"],
  N: ["#  #", "## #", "# ##", "#  #", "#  #"], O: [" # ", "# #", "# #", "# #", " # "], P: ["## ", "# #", "## ", "#  ", "#  "],
  S: [" ##", "#  ", " # ", "  #", "## "], T: ["###", " # ", " # ", " # ", " # "], U: ["# #", "# #", "# #", "# #", "###"],
  G: [" ##", "#  ", "# #", "# #", " ##"], R: ["## ", "# #", "## ", "# #", "# #"], X: ["# #", "# #", " # ", "# #", "# #"],
  L: ["#  ", "#  ", "#  ", "#  ", "###"], Y: ["# #", "# #", " # ", " # ", " # "], " ": ["  ", "  ", "  ", "  ", "  "],
};
type Mark = "grave" | "acute" | "hook" | "circumflex" | "dot" | "horn" | "bar";
const accented: Readonly<Record<string, readonly [string, ...Mark[]]>> = {
  Ở: ["O", "horn", "hook"], Ơ: ["O", "horn"], À: ["A", "grave"], Á: ["A", "acute"], Ó: ["O", "acute"], Ê: ["E", "circumflex"],
  Ạ: ["A", "dot"], Đ: ["D", "bar"], Ì: ["I", "grave"], Ư: ["U", "horn"], Ố: ["O", "circumflex", "acute"], Ợ: ["O", "horn", "dot"],
  Ò: ["O", "grave"], Ử: ["U", "horn", "hook"],
};
const marks: Readonly<Record<Mark, (w: number) => readonly (readonly [number, number])[]>> = {
  grave: () => [[0, -2], [1, -1]],
  acute: (w) => [[w - 1, -2], [w - 2, -1]],
  hook: () => [[0, -2], [1, -2], [1, -1]],
  circumflex: () => [[0, -1], [1, -2], [2, -1]],
  dot: () => [[1, 6]],
  horn: (w) => [[w, 0], [w, -1]],
  bar: () => [[-1, 2], [1, 2]],
};

function parts(ch: string): { glyph: readonly string[]; marks: readonly Mark[] } {
  const [base, ...extra] = accented[ch] ?? [ch];
  return { glyph: glyphs[base] ?? glyphs[" "]!, marks: extra };
}

export function textWidth(text: string): number {
  let w = 0;
  for (const ch of text) {
    const { glyph, marks: m } = parts(ch);
    w += glyph[0]!.length + 1 + (m.includes("horn") ? 1 : 0);
  }
  return Math.max(0, w - 1);
}

export function letter(p: Paint, text: string, x: number, y: number, material: Material, tone: Tone) {
  for (const ch of text) {
    const { glyph, marks: m } = parts(ch);
    const w = glyph[0]!.length;
    glyph.forEach((row, j) => {
      for (let i = 0; i < row.length; i++) if (row[i] === "#") p.dot(x + i, y + j, material, tone);
    });
    for (const mark of m) for (const [dx, dy] of marks[mark](w)) p.dot(x + dx, y + dy, material, tone);
    x += w + 1 + (m.includes("horn") ? 1 : 0);
  }
}
