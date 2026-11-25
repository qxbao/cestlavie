import { blocks, box, gable, hut, pagoda, stalks, stiltHouse, tileHouse, waves } from "./shapes";
import { STAGE, type Layer } from "./types";

const G = STAGE.ground;
const hills = (up: number): string =>
  `M0 ${G}V${G - up}Q40 ${G - up - 22} 85 ${G - up - 6}T170 ${G - up - 10}T255 ${G - up - 18}T320 ${G - up - 4}V${G}Z`;
const ground = `M0 ${G}h320v24h-320Z`;

/** Settings by tag of the scene vocabulary: the Territory and era choice is made by the engine. */
export const settings: Record<string, Layer[]> = {
  village: [
    { depth: 0, d: hills(26) },
    { depth: 1, d: stalks(18, 7, 50) + stalks(250, 6, 44) },
    { depth: 2, d: hut(70, 34, 20) + hut(122, 28, 17) + hut(190, 36, 21) },
    { depth: 3, d: ground + stalks(8, 4, 24, 4) + stalks(290, 5, 26, 4) },
  ],
  city: [
    { depth: 0, d: blocks([[0, 30, 44], [34, 24, 58], [62, 36, 40], [104, 28, 62], [136, 40, 36], [180, 26, 54], [210, 34, 46], [248, 30, 60], [282, 38, 38]]) },
    { depth: 1, d: pagoda(108, 44, 4) },
    { depth: 2, d: tileHouse(20, 42, 24) + tileHouse(70, 36, 20) + tileHouse(178, 44, 26) + tileHouse(236, 40, 22) },
    { depth: 3, d: ground + box(0, G - 6, 320, 6) },
  ],
  stilt_house: [
    { depth: 0, d: hills(22) },
    { depth: 1, d: waves(0, 320, G - 22, 2.5, 18) },
    { depth: 2, d: stiltHouse(40, 38, 18) + stiltHouse(150, 44, 21) + stiltHouse(246, 34, 17) },
    { depth: 3, d: waves(0, 320, G - 6, 3, 22) + `M118 ${G - 4}q16 8 34 0l-4 -5h-26Z` },
  ],
  western_street: [
    { depth: 0, d: blocks([[0, 26, 40], [30, 20, 52], [54, 30, 36], [90, 22, 58], [118, 34, 44], [160, 24, 50], [190, 30, 38], [226, 26, 56], [258, 36, 42], [298, 22, 50]]) },
    { depth: 2, d: gable(14, 40, 40) + gable(60, 34, 46) + gable(104, 44, 36) + gable(196, 40, 44) + gable(242, 36, 38) + gable(284, 34, 42) },
    { depth: 3, d: ground + box(0, G - 4, 320, 4) + box(158, G - 48, 2, 48) + `M154 ${G - 48}h10l-2 -8h-6Z` },
  ],
  market: [
    { depth: 0, d: hills(18) },
    { depth: 2, d: awning(24, 50) + awning(100, 46) + awning(176, 54) + awning(256, 44) },
    { depth: 3, d: ground + lanterns() },
  ],
};

/** A stall: a scalloped canopy over a counter on two posts. */
function awning(x: number, w: number): string {
  let d = `M${x} ${G - 38}h${w}v8`;
  const n = Math.round(w / 8);
  for (let i = n; i > 0; i--) d += `a${w / n / 2} 5 0 0 1 ${-w / n} 0`;
  return d + `Z${box(x + 3, G - 30, 2.5, 30)}${box(x + w - 5.5, G - 30, 2.5, 30)}${box(x, G - 12, w, 12)}`;
}

/** A string of round lanterns across the front of the stage. */
function lanterns(): string {
  let d = box(0, G - 58, 320, 1.2);
  for (let x = 20; x < 320; x += 46) d += `M${x} ${G - 57}a5 6.5 0 1 0 10 0a5 6.5 0 1 0 -10 0Z`;
  return d;
}

/** Layers an era adds over a setting. */
export const eras: Record<string, Layer[]> = {
  old: [],
  modern: [
    { depth: 1, d: blocks([[2, 22, 70], [258, 26, 78], [292, 24, 62]]) },
    { depth: 3, d: box(288, G - 52, 2.5, 52) + box(280, G - 48, 18, 2) + wire(G - 47) + wire(G - 43) },
  ],
};

/** A power line sagging from the left edge of the stage to the pole. */
function wire(y: number): string {
  return `M0 ${y - 4}Q140 ${y + 14} 288 ${y}L288 ${y + 1}Q140 ${y + 15} 0 ${y - 3}Z`;
}
