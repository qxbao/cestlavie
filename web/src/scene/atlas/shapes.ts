/** Path builders for the silhouettes of the atlas. Pure string helpers; nothing here knows a Territory or Realm. */
import { STAGE } from "./types";

const G = STAGE.ground;

export const box = (x: number, y: number, w: number, h: number) => `M${x} ${y}h${w}v${h}h${-w}Z`;

/** A thatched hut: a wall and a steep roof with an overhang. */
export const hut = (x: number, w: number, h: number) =>
  box(x, G - h, w, h) + `M${x - 5} ${G - h}L${x + w / 2} ${G - h - w * 0.5}L${x + w + 5} ${G - h}Z`;

/** A tile-roofed house with upswept eaves. */
export const tileHouse = (x: number, w: number, h: number) =>
  box(x + 3, G - h, w - 6, h) +
  `M${x - 8} ${G - h + 3}Q${x + w / 2} ${G - h - 22} ${x + w + 8} ${G - h + 3}Q${x + w / 2} ${G - h - 9} ${x - 8} ${G - h + 3}Z`;

/** A western facade with a gable and a chimney. */
export const gable = (x: number, w: number, h: number) =>
  box(x, G - h, w, h) +
  `M${x - 2} ${G - h}L${x + w / 2} ${G - h - w * 0.42}L${x + w + 2} ${G - h}Z` +
  box(x + w * 0.68, G - h - w * 0.42, 4, 11);

/** A pagoda: stacked tiers that narrow towards a spire. */
export const pagoda = (x: number, w: number, tiers: number) => {
  let d = "";
  for (let t = 0; t < tiers; t++) {
    const y = G - t * 15;
    const inset = t * (w / (tiers * 2.6));
    d += box(x + inset + 3, y - 12, w - 2 * inset - 6, 12);
    d += `M${x + inset - 5} ${y - 11}Q${x + w / 2} ${y - 22} ${x + w - inset + 5} ${y - 11}Q${x + w / 2} ${y - 15} ${x + inset - 5} ${y - 11}Z`;
  }
  return d + box(x + w / 2 - 1, G - tiers * 15 - 14, 2, 14);
};

/** A skyline of plain blocks: [x, width, height] each. */
export const blocks = (list: [number, number, number][]) => list.map(([x, w, h]) => box(x, G - h, w, h)).join("");

/** A clump of tall thin stalks (bamboo, reeds). */
export const stalks = (x: number, n: number, h: number, gap = 5) => {
  let d = "";
  for (let i = 0; i < n; i++) {
    const sx = x + i * gap;
    d += `M${sx} ${G}l1.4 ${-(h - (i % 3) * 7)}l1.4 0l0.4 ${h - (i % 3) * 7}Z`;
  }
  return d;
};

/** A row of waves along y, from x0 to x1. */
export const waves = (x0: number, x1: number, y: number, amp = 3, len = 16) => {
  let d = `M${x0} ${y + 40}V${y}`;
  for (let x = x0; x < x1; x += len) d += `q${len / 4} ${-amp} ${len / 2} 0t${len / 2} 0`;
  return d + `V${y + 40}Z`;
};

/** A hut on stilts over the water. */
export const stiltHouse = (x: number, w: number, h: number) =>
  box(x, G - 26 - h, w, h) +
  `M${x - 5} ${G - 26 - h}L${x + w / 2} ${G - 26 - h - w * 0.45}L${x + w + 5} ${G - 26 - h}Z` +
  box(x + 3, G - 26, 2, 26) + box(x + w - 5, G - 26, 2, 26) + box(x + w / 2 - 1, G - 26, 2, 26) +
  box(x - 3, G - 27, w + 6, 2);

/** A jagged row of spikes along the ground: [x, width, height] each. */
export const spikes = (list: [number, number, number][]) =>
  list.map(([x, w, h]) => `M${x} ${G}L${x + w / 2} ${G - h}L${x + w} ${G}Z`).join("");

/** A cloud: a flat base with round tops. */
export const cloud = (x: number, y: number, s: number) =>
  `M${x} ${y}a${6 * s} ${6 * s} 0 0 1 ${8 * s} ${-6 * s}a${8 * s} ${8 * s} 0 0 1 ${15 * s} ${-2 * s}a${6 * s} ${6 * s} 0 0 1 ${10 * s} ${8 * s}Z`;

/** A flame in local units, tip up, base at the origin. */
export const FLAME =
  "M0 0C-8 0 -9 -9 -4 -15C-3 -10 -1 -9 0 -9C0 -16 3 -22 6 -26C8 -17 13 -13 10 -5C9 -1 5 0 0 0Z";

/** A person in local units: feet at the origin, about 40 tall. */
export const PERSON =
  "M-4.6 -33a4.6 4.6 0 1 0 9.2 0a4.6 4.6 0 1 0 -9.2 0ZM-6 -27h12l3 27h-18Z";

/** Moves a path of absolute M/C/L/Z commands (such as FLAME) to (x, y) at scale s. */
export const place = (d: string, x: number, y: number, s: number): string =>
  d.replace(/([MCL])([^A-Za-z]*)/g, (_m, cmd: string, args: string) => {
    const n = args.trim().split(/[\s,]+/).map(Number);
    const out: number[] = [];
    for (let i = 0; i < n.length; i += 2) out.push(x + (n[i] ?? 0) * s, y + (n[i + 1] ?? 0) * s);
    return cmd + out.join(" ");
  });
