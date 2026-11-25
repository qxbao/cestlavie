import { PERSON } from "./shapes";
import type { Atlas, Stamp } from "./types";

const ink: Stamp = { d: PERSON, fill: "ink" };
const cone: Stamp = { d: "M-9 -36L0 -46L9 -36Z", fill: "ink" }; // a conical hat
const bun: Stamp = { d: "M-2.5 -39a3 3 0 1 0 5 0a3 3 0 1 0 -5 0Z", fill: "ink" };
const hood: Stamp = { d: "M-6 -33Q0 -45 6 -33Z", fill: "ink" };
const crown: Stamp = { d: "M-5 -37h10v-6h-10Z", fill: "ink" }; // a tall cap
const skirt: Stamp = { d: "M-9 0L-4 -22h8l5 22Z", fill: "ink" }; // a long dress
const spike: Stamp = { d: "M-3 -36L0 -47L3 -36Z", fill: "accent" }; // an angular crest

/** People by Figure role (the roles of the Life's roster). */
export const figures: Atlas["figures"] = {
  default: [ink],
  mother: [ink, skirt, bun],
  spouse: [ink, skirt, bun],
  father: [ink, cone],
  sibling: [ink],
  child: [ink],
  friend: [ink],
  patron: [ink, crown],
  accomplice: [ink, hood],
  enemy: [ink, spike],
};

export const ageScale: Atlas["ageScale"] = [
  { upTo: 4, scale: 0.4 },
  { upTo: 12, scale: 0.6 },
  { upTo: 17, scale: 0.85 },
  { upTo: 200, scale: 1 },
];

const tail = "M-5 -14Q-9 -2 -2 4Q0 -2 2 4Q9 -2 5 -14Z"; // the wavy tail of a spirit
const head = "M-4.6 -33a4.6 4.6 0 1 0 9.2 0a4.6 4.6 0 1 0 -9.2 0Z";

/** Soul silhouettes: a faint wandering spirit, a soul-collector with a tablet, Yama on the throne. */
export const souls: Atlas["souls"] = {
  wanderer: { alpha: 0.55, parts: [{ d: head + "M-6 -27h12l2 13" + tail, fill: "light" }] },
  ghost: { alpha: 0.7, parts: [{ d: head + "M-6 -27h12l2 13" + tail, fill: "light" }] },
  clerk: {
    alpha: 0.95,
    parts: [
      { d: PERSON, fill: "ink" },
      { d: "M-8 -37h16l-2 -4h-12Z", fill: "ink" }, // official's hat
      { d: "M-3 -25h7v13h-7Z", fill: "accent" }, // the tablet held in front
    ],
  },
  yama: {
    alpha: 1,
    parts: [
      { d: "M-18 0h36v-14h-36ZM-14 -14h28v-26h-28Z", fill: "ink" }, // the throne and its back
      { d: "M-4.6 -42a4.6 4.6 0 1 0 9.2 0a4.6 4.6 0 1 0 -9.2 0ZM-9 -36h18l4 22h-26Z", fill: "far" },
      { d: "M-12 -48h24v-3h-24Z M-8 -51h16v-4h-16Z", fill: "accent" }, // the crown board
    ],
  },
};

export const ghost: Atlas["ghost"] = { tint: "#7aa6c9", tintOpacity: 0.32, sceneOpacity: 0.78, soulAlpha: 0.5 };
