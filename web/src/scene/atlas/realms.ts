import { blocks, box, cloud, FLAME, pagoda, place, spikes, stalks, waves } from "./shapes";
import { STAGE, type RealmPart } from "./types";

const G = STAGE.ground;
const ground = `M0 ${G}h320v24h-320Z`;

/** The three backdrops the Realms share (phase 4a). Each names its palette. */
const backdrops: Record<"blessed" | "shadow" | "torment", RealmPart> = {
  // The Heavenly Court: gold-jade clouds, steps and a pavilion with upswept roofs.
  blessed: {
    palette: "blessed",
    layers: [
      { depth: 0, d: cloud(10, 54, 1.6) + cloud(150, 44, 1.3) + cloud(236, 60, 1.8) },
      { depth: 1, d: pagoda(120, 80, 3) },
      { depth: 2, d: box(70, G - 8, 180, 8) + box(86, G - 16, 148, 8) + box(100, G - 24, 120, 8) + box(18, G - 40, 3, 40) + box(299, G - 40, 3, 40) },
      { depth: 3, d: ground + cloud(0, G + 2, 1.8) + cloud(240, G + 4, 2) },
    ],
    tier: { depth: 2, d: cloud(120, 116, 2.4) },
  },
  // The Underworld: grey-blue mist, a river, a humped bridge and gate pillars.
  shadow: {
    palette: "shadow",
    layers: [
      { depth: 0, d: `M0 ${G}V50L40 28L80 54L130 24L190 56L240 30L320 58V${G}Z` },
      { depth: 1, d: waves(0, 320, G - 16, 2, 20) },
      { depth: 2, d: `M70 ${G - 12}Q160 ${G - 52} 250 ${G - 12}V${G - 6}Q160 ${G - 44} 70 ${G - 6}Z` + box(40, G - 40, 6, 40) + box(274, G - 40, 6, 40) + box(36, G - 44, 14, 5) + box(270, G - 44, 14, 5) },
      { depth: 3, d: waves(0, 320, G - 4, 2.5, 26) + stalks(6, 3, 26, 5) + stalks(296, 3, 24, 5) },
    ],
    tier: { depth: 1, d: waves(0, 320, 112, 2, 24) },
  },
  // Hell: red-black spikes, a cauldron and flames at the front.
  torment: {
    palette: "torment",
    layers: [
      { depth: 0, d: spikes([[0, 26, 60], [24, 20, 44], [50, 30, 66], [86, 22, 40], [200, 28, 62], [230, 24, 46], [258, 32, 70], [294, 26, 48]]) },
      { depth: 1, d: blocks([[110, 12, 34], [198, 10, 30]]) },
      { depth: 2, d: `M120 ${G - 30}h80l-6 26a8 8 0 0 1 -8 6h-52a8 8 0 0 1 -8 -6Z` + box(116, G - 33, 88, 4) + box(126, G - 6, 4, 6) + box(190, G - 6, 4, 6) },
      { depth: 3, d: ground + [30, 70, 250, 290].map((x) => place(FLAME, x, G + 2, 1.1)).join("") },
    ],
    tier: { depth: 2, d: spikes([[0, 40, 12], [60, 40, 12], [120, 40, 12], [180, 40, 12], [240, 40, 12]]) },
  },
};

const { blessed, shadow, torment } = backdrops;
const hells = Object.fromEntries(Array.from({ length: 18 }, (_, i) => [`hell_${i + 1}`, torment]));
const circles = Object.fromEntries(Array.from({ length: 9 }, (_, i) => [`circle_${i + 1}`, torment]));

/** Realm backdrops by Realm id: the Realms of every Cosmology (phases 4b, 4b-2) share the three backdrops until
 *  they get hand-drawn art of their own: the Ten Courts and the places of the dead in grey-blue, the eighteen
 *  hells, the hungry-ghost and Asura realms in red-black, Heaven, the ancestors and the Pure Land in gold-jade. */
export const realms: Record<string, RealmPart> = {
  blessed, shadow, torment,
  ten_courts: shadow, homeward_terrace: shadow, wrongly_dead: shadow, animal: shadow,
  hungry_ghosts: torment, asura: torment, ...hells,
  heaven: blessed, ancestors: blessed, pure_land: blessed,
  // Christianity, Islam and the Norse (phase 4b-2): the nine circles of Hell in red-black, Paradise, Jannah and
  // Valhalla in gold-jade, the places of waiting (Purgatory, Limbo, the toll-houses, Barzakh, Hel) in grey-blue.
  ...circles, jahannam: torment,
  paradise: blessed, jannah: blessed, valhalla: blessed,
  purgatory: shadow, limbo: shadow, toll_houses: shadow, barzakh: shadow, hel: shadow,
};
