import { hash, Layer, materialIndex, NO_EDGE, type Material, type Paint } from "../paint";

/** The fine grain of the panel: once a scene is painted, every device pixel of a known material takes a texture
 *  from its position, so leaves gather into clumps, tiles into rows of curved tiles, thatch into straw, wood into
 *  grain, plaster, soil and stone into specks. Line tones (3) and mist (no-edge paint) are left as they are. The
 *  texture is fixed to the panel, so it never flickers between frames. People keep the detail they were drawn with. */

type Rule = (x: number, y: number, tone: number) => number;

const lighter = (t: number) => (t === 0 ? 1 : 2);
const darker = (t: number) => (t === 2 ? 1 : 0);
const cell = (a: number, b: number) => hash(a * 73_856_093 + b * 19_349_663);

/** Leaves: staggered clumps, lit on their upper left, shaded on their lower right, with dark gaps between. */
const foliage: Rule = (x, y, t) => {
  const row = y >> 2;
  const shift = (row & 1) * 3;
  const cx = Math.floor((x + shift) / 6);
  const lx = (x + shift) % 6;
  const ly = y & 3;
  const c = cell(cx, row);
  if (c < 0.1) return darker(t);
  if (lx + ly <= 2 && c < 0.75) return lighter(t);
  if (lx + ly >= 7 || (lx === 5 && c > 0.5)) return darker(t);
  return t;
};

/** Tiles: each row of the roof becomes curved tiles, a highlight on the crown of each, a shadow at its joint. */
const tiles: Rule = (x, y, t) => {
  const row = y >> 2;
  const k = (x + (row & 1) * 3) % 6;
  if (k === 0) return darker(t);
  if ((y & 3) === 0 && k >= 2 && k <= 4) return lighter(t);
  if ((y & 3) === 3) return darker(t);
  return t;
};

/** Thatch: short straws laid down the slope. */
const straw: Rule = (x, y, t) => {
  const v = cell(Math.floor((x + (y >> 1)) / 2), y >> 2);
  return v < 0.2 ? lighter(t) : v > 0.82 ? darker(t) : t;
};

/** Wood and bark: grain running down, broken every few pixels. */
const grain: Rule = (x, y, t) => {
  const g = cell(x, y >> 3);
  return g < 0.13 ? darker(t) : g > 0.9 ? lighter(t) : t;
};

/** Plaster and render: fine specks and a few weathered patches. */
const plaster: Rule = (x, y, t) => {
  if (cell(x >> 3, y >> 3) < 0.1 && ((x + y) & 1)) return darker(t);
  const v = cell(x, y);
  return v < 0.03 ? darker(t) : v > 0.97 ? lighter(t) : t;
};

/** Soil, paths and fields: grit and the odd pebble. */
const soil: Rule = (x, y, t) => {
  const v = cell(x * 3 + 1, y);
  if (v < 0.05) return lighter(t);
  if (v > 0.95) return darker(t);
  return t;
};

/** Stone: blotched faces with specks. */
const stone: Rule = (x, y, t) => {
  if (cell(x >> 2, y >> 2) < 0.22 && cell(x, y) < 0.6) return darker(t);
  return cell(x, y * 5) < 0.04 ? lighter(t) : t;
};

const rules: [Material, Rule][] = [
  ["leaf", foliage], ["leaf2", foliage], ["roof", tiles], ["thatch", straw], ["wood", grain], ["trunk", grain],
  ["wall", plaster], ["ground", soil], ["path", soil], ["field", soil], ["stone", stone],
];
const byMaterial: (Rule | undefined)[] = [];
for (const [m, rule] of rules) byMaterial[materialIndex(m)] = rule;

export function detail(p: Paint) {
  const w = p.width;
  const mask = NO_EDGE - 1;
  for (const l of [Layer.mid, Layer.back, Layer.actors]) {
    const layer = p.layers[l]!;
    // On the actors' layer only plants and wood take grain: people and their clothes are drawn finely already.
    const actors = l === Layer.actors;
    for (let i = 0; i < layer.length; i++) {
      const v = layer[i]!;
      if (!v || v & NO_EDGE) continue;
      const code = (v & mask) - 1;
      const m = code >> 2;
      const tone = code & 3;
      if (tone === 3) continue;
      const rule = byMaterial[m];
      if (!rule || (actors && rule !== foliage && rule !== grain)) continue;
      const nt = rule(i % w, (i / w) | 0, tone);
      if (nt !== tone) layer[i] = (m * 4 + nt + 1) | (v & NO_EDGE);
    }
  }
}
