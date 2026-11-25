import { diamond, disc, dots, legs, lozenges, poly, rect, shoes } from "./puppets";
import type { Atlas, Costume, CostumeLook } from "./types";

/** Costumes by name (the `costume` of the scene vocabulary, plus `uniform` and `official` for focal puppets and
 *  Souls). Each is a silhouette cut for a puppet standing at the origin: a painted body with gold edges, a sash in
 *  the trim colour, headgear, and perforations the lamp shines through. */

const hair = poly([-4.6, -38.6, -4.2, -43, 0, -44.4, 4.2, -43, 4.6, -39, 1.5, -41, -2, -41]);
const bob = poly([-4.6, -38.8, -4.2, -43, 0, -44.6, 4.2, -43.2, 4.6, -39, 1.8, -41, -3.8, -41, -5.2, -34.5, -3.6, -34.5]);
const bun = hair + disc(-4.8, -40.2, 2.5);

/** A band of holes down a garment: `rows` rows of `n` dots. */
const lace = (x: number, y: number, n: number, rows: number, step = 3, r = 0.75): string =>
  Array.from({ length: rows }, (_, k) => dots(x, y + k * 4.2, n, step, r)).join("");

const look = (l: CostumeLook): CostumeLook => l;

const vietOld: Costume = {
  fill: "#8e1f2b",
  cap: "#241830",
  trim: "#e8b83c",
  m: look({
    body: poly([-5.2, -31, 5.2, -31, 6, -14, 6.6, -4, -6.6, -4, -6, -14]) + legs(-8),
    sash: rect(-5.2, -31, 10.4, 1.6) + rect(-6.1, -19.6, 12.2, 1.6),
    head: poly([-4.7, -38.5, -4.5, -43.5, -1, -46, 3.2, -45.6, 5.2, -42.5, 5, -38.8, 2.4, -40.2, -2.2, -40.2]),
    perf: lace(-3, -26, 3, 2) + lozenges(-4.5, -6.5, 4, 3, 0.9) + dots(-1.5, -43, 3, 1.5, 0.45),
  }),
  f: look({
    body: poly([-4.8, -31, 4.8, -31, 5.4, -16, 7.4, -2, -7.4, -2, -5.4, -16]) + shoes(),
    sash: rect(-4.8, -31, 9.6, 1.6),
    head: poly([-9.4, -39.4, -3.5, -45.6, 4, -45.6, 10, -39.4, 4, -41.2, -3.5, -41.2]),
    perf: lace(-3, -26, 3, 2) + lozenges(-5.5, -4.5, 5, 2.8, 0.9) + dots(-5, -42.8, 5, 2.5, 0.5),
  }),
};

const vietModern: Costume = {
  fill: "#2f5d8a",
  cap: "#1c1410",
  trim: "#f1e4c3",
  m: look({
    body: poly([-5.2, -31, 5.2, -31, 5.8, -16, -5.8, -16]) + legs(-17),
    sash: rect(-5.8, -17.4, 11.6, 1.6),
    head: hair,
    perf: lace(-3, -27, 3, 2) + dots(-3, -9, 2, 6, 0.8),
  }),
  f: look({
    body: poly([-5, -31, 5, -31, 5.4, -17, -5.4, -17]) + poly([-5.2, -17.6, 5.2, -17.6, 7.4, -5.4, -7.4, -5.4]) + legs(-6, 3.2),
    sash: rect(-5.4, -18.4, 10.8, 1.5),
    head: bun,
    perf: lace(-3, -27, 3, 2) + lozenges(-5, -9, 4, 3.3, 0.9),
  }),
};

const qing: Costume = {
  fill: "#1f4a7a",
  cap: "#17130f",
  trim: "#e8c040",
  m: look({
    body: poly([-5.6, -31, 5.6, -31, 6.6, -9, 6.8, -2, -6.8, -2, -6.6, -9]) + shoes(),
    sash: poly([-5.6, -31, 5.6, -31, 5, -28.4, -5, -28.4]) + rect(-6.2, -19.2, 12.4, 1.7),
    head:
      poly([-4.4, -39.6, -3.6, -43.8, 3.6, -43.8, 4.6, -39.6]) +
      disc(0, -45, 1) +
      poly([-4.2, -39.5, -6.2, -37.5, -8.6, -29, -9.4, -19, -8, -19, -7.2, -29, -5.2, -36]),
    perf: lace(-3.6, -26, 4, 2, 2.4) + lozenges(-4.5, -6, 4, 3, 1) + disc(0, -26.6, 1.6),
  }),
  f: look({
    body: poly([-5.6, -31, 5.6, -31, 6.6, -9, 6.8, -2, -6.8, -2, -6.6, -9]) + shoes(),
    sash: poly([-5.6, -31, 5.6, -31, 5, -28.4, -5, -28.4]) + rect(-6.2, -19.2, 12.4, 1.7),
    head: poly([-8.4, -40, -6.4, -46.4, 6.4, -46.4, 8.4, -40, 4.2, -41.4, -4.2, -41.4]),
    perf: lace(-3.6, -26, 4, 2, 2.4) + lozenges(-4.5, -6, 4, 3, 1) + dots(-5, -44, 5, 2.5, 0.55),
  }),
};

const chinaModern: Costume = {
  fill: "#3f5f4c",
  cap: "#1c1410",
  trim: "#d8d2b8",
  m: look({
    body: poly([-5.4, -31, 5.4, -31, 6, -15, -6, -15]) + legs(-16),
    sash: poly([-4, -31, 4, -31, 3.4, -28.8, -3.4, -28.8]) + rect(1.4, -24.6, 3.4, 3),
    head: poly([-4.8, -39.5, -4.4, -43.6, 3.8, -43.8, 5, -41.6, 8, -41.2, 8, -40, 4.4, -40.2, 2, -39.5]),
    perf: lace(-3, -26, 3, 1) + dots(-3, -9, 2, 6, 0.8),
  }),
  f: look({
    body: poly([-5, -31, 5, -31, 5.4, -17, -5.4, -17]) + poly([-5.2, -17.6, 5.2, -17.6, 6.6, -3.6, -6.6, -3.6]) + legs(-4, 3.4),
    sash: poly([-4, -31, 4, -31, 3.4, -28.8, -3.4, -28.8]),
    head: bob,
    perf: lace(-3, -26, 3, 1) + lozenges(-4.5, -9, 4, 3, 0.9),
  }),
};

const indian: Costume = {
  fill: "#e07a1f",
  cap: "#7a2a1a",
  trim: "#f6efe0",
  m: look({
    body: poly([-4.6, -18, 4.6, -18, 5.2, -8, 6.6, -2, -6.6, -2, -5.2, -8]) + shoes(),
    sash: poly([-5, -31, 5, -31, 5.4, -18, -5.4, -18]) + poly([-5, -31, -2, -31, 5.4, -20, 3, -18]),
    head: poly([-4.9, -38.5, -4.8, -43.5, -1.6, -46.2, 2.6, -46, 5.2, -43.2, 5.2, -39, 2.4, -40.6, -2.2, -40.6]) + disc(0.4, -47.2, 0.9),
    perf: lozenges(-3, -23, 3, 3, 0.9) + lozenges(-4, -7, 4, 2.7, 0.9) + dots(-2.6, -43.5, 4, 1.7, 0.45),
  }),
  f: look({
    body: poly([-4.8, -31, 4.8, -31, 5.4, -16, 8.4, -2, -8.4, -2, -5.4, -16]) + shoes(6),
    sash: poly([1.5, -31, 5, -31, -1, -10, -5.4, -10]) + rect(-4.8, -31, 9.6, 1.4),
    head: bun,
    perf: lace(-3, -26, 3, 1) + lozenges(-5.5, -6, 5, 2.8, 0.9) + dots(-2.6, -12, 4, 1.8, 0.5),
  }),
};

const russian: Costume = {
  fill: "#a8322c",
  cap: "#3a2a1c",
  trim: "#f0e6cf",
  m: look({
    body: poly([-5.4, -31, 5.4, -31, 6.2, -14, -6.2, -14]) + legs(-15),
    sash: poly([-5.4, -31, -1, -31, 3, -26, -1, -26]) + rect(-6.2, -16.4, 12.4, 1.6),
    head: poly([-5.4, -38.5, -5.4, -45, -1, -46.6, 4.6, -46, 5.6, -42, 5.6, -38.5, 2, -40, -3, -40]),
    perf: lace(-3, -25, 3, 1) + lozenges(-4.5, -11, 4, 3, 0.8) + dots(-3, -43, 4, 2, 0.5),
  }),
  f: look({
    body: poly([-4.8, -31, 4.8, -31, 5.2, -17, 8, -2, -8, -2, -5.2, -17]) + shoes(5.4),
    sash: rect(-4.8, -31, 9.6, 1.4) + rect(-5.4, -18.4, 10.8, 1.5),
    head: poly([-4.8, -38.5, -4.6, -46, 0, -47.4, 4.6, -46, 4.8, -38.5, 2, -40, -2, -40]),
    perf: lace(-3, -26, 3, 1) + lozenges(-5.5, -5, 5, 2.8, 0.9) + dots(-3, -44, 4, 2, 0.5),
  }),
};

const westernOld: Costume = {
  fill: "#3a2a3e",
  cap: "#17120e",
  trim: "#c9a24a",
  m: look({
    body: poly([-5.4, -31, 5.4, -31, 6.2, -15, 8, -7, -8, -7, -6.2, -15]) + legs(-8),
    sash: poly([-1.2, -31, 1.2, -31, 0.4, -22, -0.4, -22]) + rect(-6.2, -17.4, 12.4, 1.3),
    head: rect(-3.8, -47.6, 7.6, 7.4) + rect(-5.6, -40.8, 11.2, 1.6),
    perf: dots(-3.6, -26, 2, 7.2, 0.8) + dots(-4.4, -12, 3, 4.4, 0.8) + dots(-1.8, -44.6, 3, 1.8, 0.4),
  }),
  f: look({
    body: poly([-4, -31, 4, -31, 4.6, -20, 11.4, -1.8, -11.4, -1.8, -4.6, -20]) + shoes(7),
    sash: rect(-4.6, -21.5, 9.2, 1.7),
    head: poly([-4.6, -37.5, -4.2, -42.5, 2, -43.8, 5.6, -39.6, 5.6, -35.8, 3, -37.8]),
    perf: lozenges(-6, -8, 5, 3, 1) + lozenges(-3, -14, 3, 3, 0.9),
  }),
};

const westernModern: Costume = {
  fill: "#262f48",
  cap: "#2a1c12",
  trim: "#c8372d",
  m: look({
    body: poly([-5.4, -31, 5.4, -31, 6, -14, -6, -14]) + legs(-15),
    sash: poly([-0.9, -30, 0.9, -30, 1.1, -21, 0, -19, -1.1, -21]),
    head: hair,
    perf: dots(-3.4, -26, 2, 6.8, 0.8) + dots(-3.4, -20, 2, 6.8, 0.8),
  }),
  f: look({
    body: poly([-4.6, -31, 4.6, -31, 5, -19, 7.6, -8, -7.6, -8, -5, -19]) + legs(-9, 3.2),
    sash: rect(-5, -20.4, 10, 1.4),
    head: bob,
    perf: lace(-3, -27, 3, 1) + lozenges(-4.5, -12.5, 4, 3, 0.9),
  }),
};

const uniform: Costume = {
  fill: "#5a6334",
  cap: "#46502a",
  trim: "#d9b44a",
  m: look({
    body: poly([-5.4, -31, 5.4, -31, 6, -14, -6, -14]) + legs(-15),
    sash: rect(-6, -19, 12, 1.6) + poly([-5.4, -31, -3.2, -31, 5.6, -17.6, 3.4, -17.6]),
    head: poly([-4.8, -39.4, -4.6, -44.4, 4.6, -44.4, 4.8, -39.4]) + poly([4, -40.6, 8.4, -40.6, 8.4, -39, 4, -39.4]),
    perf: dots(-3.4, -27, 2, 6.8, 0.7) + dots(-1.4, -9.5, 2, 2.8, 0.55),
  }),
};

const official: Costume = {
  fill: "#232a52",
  cap: "#14182f",
  trim: "#e0b84a",
  m: look({
    body: poly([-5.6, -31, 5.6, -31, 6.6, -9, 6.8, -2, -6.8, -2, -6.6, -9]) + shoes(),
    sash: rect(-6.2, -19.2, 12.4, 1.7) + diamond(0, -26, 2.6),
    head: rect(-4, -45.4, 8, 5.4) + rect(-11, -43.8, 22, 1.4),
    perf: lace(-3.6, -26, 4, 2, 2.4) + lozenges(-4.5, -6, 4, 3, 1) + dots(-8, -44.4, 6, 3.2, 0.4),
  }),
};

export const costumes: Atlas["costumes"] = {
  viet_old: vietOld,
  viet_modern: vietModern,
  qing,
  china_modern: chinaModern,
  indian,
  russian,
  western_old: westernOld,
  western_modern: westernModern,
  uniform,
  official,
};
