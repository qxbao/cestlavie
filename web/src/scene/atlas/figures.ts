import { diamond, disc, poly, rect } from "./puppets";
import type { Atlas, Focal, Stamp } from "./types";

/** How each Figure role of the roster stands: whether the puppet is cut as a woman, and its arm pose. */
export const roles: Atlas["roles"] = {
  default: { pose: 0 },
  mother: { female: true, pose: 1 },
  father: { pose: 0 },
  spouse: { female: true, pose: 4 },
  sibling: { pose: 5 },
  child: { pose: 5 },
  friend: { pose: 2 },
  patron: { pose: 1 },
  accomplice: { pose: 4 },
  enemy: { pose: 3 },
};

export const ageScale: Atlas["ageScale"] = [
  { upTo: 4, scale: 0.7 },
  { upTo: 12, scale: 1.05 },
  { upTo: 17, scale: 1.5 },
  { upTo: 200, scale: 1.75 },
];

/** Puppets held back from the screen: larger, a dark shadow, blurred. */
export const far: Atlas["far"] = { scale: 1.3, blur: 1.2, fill: "#17110c", opacity: 0.88 };

const head = "M-4.6 -33a4.6 4.6 0 1 0 9.2 0a4.6 4.6 0 1 0 -9.2 0Z";
const tail = "M-5 -14Q-9 -2 -2 4Q0 -2 2 4Q9 -2 5 -14Z"; // the wavy tail of a spirit
const spirit: Stamp[] = [{ d: head + "M-6 -27h12l2 13" + tail, fill: "ink" }];

/** Soul puppets: a faint wandering spirit, a soul-collector with a tablet, Yama before his throne. */
export const souls: Atlas["souls"] = {
  wanderer: { alpha: 0.55, parts: spirit, scale: 2, half: 9, tall: 36 },
  ghost: { alpha: 0.7, parts: spirit, scale: 2, half: 9, tall: 36 },
  clerk: {
    alpha: 0.95,
    costume: "official",
    pose: 5,
    scale: 1.9,
    parts: [],
    front: [{ d: rect(8, -29, 6, 11), fill: "#f0e2b0", edge: true }], // the tablet held in front
  },
  yama: {
    alpha: 1,
    costume: "official",
    pose: 1,
    scale: 1.7,
    half: 20,
    tall: 56,
    parts: [
      { d: rect(-19, -17, 38, 17) + rect(-15, -40, 30, 24), fill: "#3a1a14", edge: true }, // the throne, its seat and back
      { d: rect(-11, -34, 22, 14), fill: "#6b2a1c" },
    ],
    front: [{ d: rect(-12, -52.4, 24, 2.6) + rect(-8, -55.4, 16, 3), fill: "#e0ad3f" }], // the crown board
  },
};

export const ghost: Atlas["ghost"] = { tint: "#7aa6c9", tintOpacity: 0.32, sceneOpacity: 0.78, soulAlpha: 0.5 };

const envelope: Stamp[] = [
  { d: rect(-9, -16, 18, 12), fill: "#f3e6c2", edge: true },
  { d: poly([-9, -16, 0, -8.4, 9, -16]), fill: "#d6bf86", edge: true },
  { d: disc(0, -9.4, 1.9), fill: "#b3261e" },
  { d: diamond(-5.4, -6.4, 0.9) + diamond(5.4, -6.4, 0.9), fill: "#e8d7a6" },
];
const throne: Stamp[] = [
  { d: rect(-10, -7, 20, 7) + rect(-8, -26, 16, 20) + rect(-11, -28, 22, 2.4), fill: "#4a1d14", edge: true },
  { d: diamond(0, -17, 3.2) + diamond(0, -10.5, 1.6), fill: "#e8c872" },
];
const ledger: Stamp[] = [
  { d: poly([-10, -10, -0.6, -8, -0.6, -1, -10, -3]), fill: "#efe2bd", edge: true },
  { d: poly([10, -10, 0.6, -8, 0.6, -1, 10, -3]), fill: "#e4d3a2", edge: true },
  { d: rect(-0.7, -8.4, 1.4, 7.6), fill: "#6b2a1c" },
];
const rifle: Stamp[] = [{ d: poly([4, -14.5, 6, -15.5, 22.5, -35.5, 21, -37.2]), fill: "#2a1a10", edge: true }];

/** Small versions of the focal props, for a card that carries the tag among others (a prop on the rail). */
export const focalProps: Atlas["props"] = { envelope, throne, ledger };

/** The focal puppet or prop of a card, by prop tag: a conscript in uniform with a rifle, a bribe's envelope,
 *  a judge's throne, the Soul's ledger. */
export const focals: Record<string, Focal> = {
  rifle: { costume: "uniform", pose: 5, scale: 2.1, parts: [], front: rifle },
  envelope: { scale: 2.6, parts: envelope, half: 9, tall: 16 },
  throne: { scale: 2.4, parts: throne, half: 11, tall: 28 },
  ledger: { scale: 2.6, parts: ledger, half: 10, tall: 10 },
};
