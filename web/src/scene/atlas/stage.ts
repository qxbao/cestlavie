import { diamond, disc, poly, rect } from "./puppets";
import { THEATRE, type StageParts } from "./types";

const R = THEATRE.rail;

/** A gunungan (the tree of life) standing on the rail at the left edge: a pointed leaf, an inner arch edged in
 *  gold, and a tree of holes cut through it. The renderer mirrors it for the right edge. */
const gunungan = (() => {
  const body = `M23 22C35 46 46 86 46 ${R + 1}H0C0 86 11 46 23 22Z`;
  const inner = `M23 36C31 54 39 88 39 ${R}H7C7 88 15 54 23 36Z`;
  let perf = rect(21.6, 66, 2.8, R - 66) + disc(23, 50, 2.4);
  for (let i = 0; i < 5; i++) {
    const y = 76 + i * 11;
    perf += diamond(15.5 - i * 0.2, y, 2.6) + diamond(30.5 + i * 0.2, y, 2.6) + disc(23, y - 4, 1.2);
  }
  return { body, inner, perf, fill: "#4d1f16", edge: "#e0ad3f", width: 46 };
})();

/** Heads and shoulders along the bottom edge, in a fixed pattern (the same scene always draws the same). */
const audience = (() => {
  let d = "";
  for (let i = 0; i < 20; i++) {
    const x = i * 17 + (i % 3) * 3 - 4;
    const y = 172.5 + (i % 4) * 1.2;
    const r = 5 + (i % 2) * 0.8;
    d += disc(x, y, r);
    d += poly([x - 11, 182, x - 9, y + 5, x - 3, y + r - 0.5, x + 3, y + r - 0.5, x + 9, y + 5, x + 11, 182]);
    if (i % 5 === 2) d += poly([x - 6.5, y - 2.6, x - 3, y - r - 4, x + 3, y - r - 4, x + 6.5, y - 2.6]);
  }
  return d;
})();

const grain = (() => {
  let d = "";
  for (const y of [R + 3.2, R + 6, R + 8.6]) d += `M0 ${y}H320`;
  for (let x = 14; x < 320; x += 29) d += `M${x} ${R + 0.6}V${R + 10}`;
  return d;
})();

export const stage: StageParts = {
  cloth: ["#fff3d2", "#cba873"],
  dark: "#0b0806",
  skyOpacity: 0.42,
  gunungan,
  rail: { trunk: rect(-2, R, 324, 11), grain, fill: "#6b4727", line: "#3b2410" },
  audience: { d: audience, fill: "#050302" },
  rod: "#1a120b",
};
