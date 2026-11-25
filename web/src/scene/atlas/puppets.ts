import type { PuppetFrame } from "./types";

/** Path helpers for puppet parts. Every closed shape is drawn clockwise so that overlapping parts of one path
 *  union under the nonzero rule instead of cutting holes in each other. Nothing here knows a Territory or Realm. */

/** A polygon from a flat list of x, y pairs, wound clockwise. */
export const poly = (pts: number[]): string => {
  const n = pts.length / 2;
  const at = (k: number, axis: 0 | 1) => pts[2 * k + axis] ?? 0;
  let area = 0;
  for (let i = 0; i < n; i++) {
    const j = (i + 1) % n;
    area += at(i, 0) * at(j, 1) - at(j, 0) * at(i, 1);
  }
  const order = Array.from({ length: n }, (_, i) => i);
  if (area < 0) order.reverse();
  return order.map((k, i) => `${i ? "L" : "M"}${at(k, 0)} ${at(k, 1)}`).join("") + "Z";
};

export const rect = (x: number, y: number, w: number, h: number): string => poly([x, y, x + w, y, x + w, y + h, x, y + h]);

export const disc = (cx: number, cy: number, r: number): string =>
  `M${cx - r} ${cy}a${r} ${r} 0 1 1 ${2 * r} 0a${r} ${r} 0 1 1 ${-2 * r} 0Z`;

export const diamond = (cx: number, cy: number, r: number): string => poly([cx, cy - r, cx + r, cy, cx, cy + r, cx - r, cy]);

/** A row of round holes from (x, y), `n` of them `step` apart. */
export const dots = (x: number, y: number, n: number, step: number, r = 0.8): string =>
  Array.from({ length: n }, (_, i) => disc(x + i * step, y, r)).join("");

/** A row of small diamond holes from (x, y). */
export const lozenges = (x: number, y: number, n: number, step: number, r = 1): string =>
  Array.from({ length: n }, (_, i) => diamond(x + i * step, y, r)).join("");

/** Two legs with feet pointing forward, from `top` down to the ground. */
export const legs = (top: number, spread = 4.4): string =>
  poly([-spread, top, -0.4, top, -0.7, -1.8, -spread + 0.2, -1.8]) +
  poly([-spread, -1.8, 1, -1.8, 1, 0, -spread, 0]) +
  poly([0.4, top, spread, top, spread - 0.2, -1.8, 0.7, -1.8]) +
  poly([0.4, -1.8, spread + 1.4, -1.8, spread + 1.4, 0, 0.4, 0]);

/** Both feet under a long garment. */
export const shoes = (half = 5): string => poly([-half, -1.8, half + 1.4, -1.8, half + 1.4, 0, -half, 0]);

/** The head in profile facing right: a rounded skull, a nose, a chin, and a neck down to the shoulders. */
const HEAD =
  disc(0.4, -37, 4.3) + poly([4.2, -38.4, 6.9, -35.9, 4.4, -35.2]) + poly([-1.4, -34, 1.9, -34, 2.1, -30.5, -1.6, -30.5]);

/** The puppet frame: head, a jointed arm and the poses a role can take. */
export const puppet: PuppetFrame = {
  skin: "#e6c391",
  gold: "#e0ad3f",
  head: HEAD,
  arm: {
    upper: poly([-1.3, 0, 1.3, 0, 1.1, 9, -1.1, 9]),
    fore: poly([-1.1, 0, 1.1, 0, 0.9, 8, -0.9, 8]) + disc(0, 8.8, 1.4),
    shoulder: [0, -30],
    elbow: 9,
  },
  poses: [
    [-6, -10], // at rest
    [-50, -40], // offering a hand
    [-85, -5], // pointing
    [-140, -20], // raised
    [-20, -75], // hands clasped
    [-60, -30], // holding forward
  ],
  height: 48,
  halfWidth: 12,
};
