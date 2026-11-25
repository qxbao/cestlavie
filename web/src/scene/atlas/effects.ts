import { FLAME } from "./shapes";
import { STAGE, type Atlas, type Effect } from "./types";

const G = STAGE.ground;

/** Slanted streaks, a fixed pattern (no randomness: the same scene always draws the same). */
const rain = (): string => {
  let d = "";
  for (let i = 0; i < 46; i++) {
    const x = (i * 37) % 330;
    const y = (i * 53) % 110;
    d += `M${x} ${y}l-2.4 9l1.2 0.3l2.4 -9Z`;
  }
  return d;
};

const snow = (): string => {
  let d = "";
  for (let i = 0; i < 50; i++) {
    const x = (i * 41) % 320;
    const y = (i * 29) % 112;
    d += `M${x} ${y}a1.6 1.6 0 1 0 3.2 0a1.6 1.6 0 1 0 -3.2 0Z`;
  }
  return d;
};

export const weather: Atlas["weather"] = {
  clear: { parts: [], at: [] },
  rain: { parts: [], at: [], wash: { d: rain(), fill: "light", opacity: 0.55 } },
  snow: { parts: [], at: [], wash: { d: snow(), fill: "light", opacity: 0.85 } },
  fog: { parts: [], at: [], wash: { d: `M0 ${G - 40}h320v34h-320Z`, fill: "light", opacity: 0.4 } },
};

const flames: Effect = {
  parts: [{ d: FLAME, fill: "accent" }, { d: "M0 0C-4 0 -4 -5 -2 -8C-1 -5 1 -5 2 -9C4 -6 6 -3 4 -1C3 0 1 0 0 0Z", fill: "light" }],
  at: [[60, G + 2, 1.5], [118, G - 14, 1.1], [196, G - 18, 1.3], [262, G + 1, 1.6]],
  wash: { d: `M0 0h320v${G}h-320Z`, fill: "accent", opacity: 0.16 },
};

const flood: Effect = {
  parts: [],
  at: [],
  wash: { d: `M0 ${G - 18}q10 -4 20 0t20 0t20 0t20 0t20 0t20 0t20 0t20 0t20 0t20 0t20 0t20 0t20 0t20 0t20 0t20 0V120h-320Z`, fill: "mid", opacity: 0.72 },
};

const famine: Effect = {
  parts: [
    { d: "M-1 0h2v-26l8 -8l1 1l-7 8l0 5l9 -6l1 1l-10 7v18Z M-1 -22l-8 -5l1 -1l7 4Z", fill: "ink" }, // a bare tree
  ],
  at: [[48, G + 2, 1.2], [270, G + 2, 1.4]],
  wash: { d: `M0 0h320v120h-320Z`, fill: "mid", opacity: 0.2 },
};

export const overlays: Atlas["overlays"] = { fire: flames, flood, famine };
