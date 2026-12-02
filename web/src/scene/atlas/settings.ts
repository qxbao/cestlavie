import { hash, Layer, type Material, type Paint } from "../paint";
import { buffalo, flock, mortal, person } from "./figures";
import { lookup } from "./pixels";
import { letter, textWidth } from "./lettering";
import { dragonTail, jar, lantern, orb, palm, roof, scrollCloud, smoke, tree } from "./ornament";

/** The mortal backdrops (content/scene_vocab.yml `setting` × `era`) in sơn mài: each draws the far, middle and back
 *  layers and leaves the ground in front (y 140–180) for the household and the props. */

export interface Place {
  setting?: string;
  modern: boolean;
  night: boolean;
  season?: string;
  weather?: string;
  /** Shop signs spell Vietnamese words only in a Vietnamese costume; elsewhere they carry abstract glyphs. */
  lettering: boolean;
  /** The household trade (a business id or the family_trade value): it names the shop in the middle of the street. */
  trade?: string;
  t: number;
}

/** The sign over the household's own shop or workshop, by trade (Vietnamese lettering only). */
const tradeWords: Readonly<Record<string, string>> = {
  grocery: "TẠP HÓA", tailor_shop: "MAY ĐO", bakery: "BÁNH MÌ", bicycle_repair: "SỬA XE", auto_repair: "SỬA XE",
  rice_mill: "XAY XÁT", brick_kiln: "LÒ GẠCH", print_shop: "NHÀ IN", vegetable_stall: "RAU",
};


export const horizon = 104;

export function mortalSky(p: Paint, s: Place) {
  p.layer = Layer.sky;
  const overcast = s.weather === "rain" || s.weather === "snow";
  if (s.weather !== "fog" && !overcast) orb(p, s.night ? 64 : 262, 50, s.night ? 9 : 10, s.night ? "moon" : "sun");
  const clouds = overcast ? 5 : 3;
  p.with({ density: overcast ? 0.7 : 1 }, () => {
    for (let i = 0; i < clouds; i++) {
      scrollCloud(p, ((i * 130 + s.t * 2.2) % 470) - 60, [22, 40, 14, 32, 48][i]!, [1, 0.8, 0.7, 0.9, 0.75][i]!,
        overcast || s.night ? "stone" : "cloud");
    }
  });
  if (!s.night && !overcast && s.season !== "winter") flock(p, s.t, 58, 3, "stork");
}

const windowGlass = (p: Paint, night: boolean, x: number, y: number, w: number, h: number, seed: number) => {
  const lit = night && hash(seed) < 0.7;
  p.rect(x, y, w, h, lit ? "window" : "wood", lit ? 1 : 3);
  if (lit) p.light(x + w / 2, y + h / 2, Math.max(w, h) * 1.6, "window", 0.5);
};

function karst(p: Paint) {
  for (const [px, py, hw] of [[-4, 62, 22], [34, 52, 24], [82, 70, 18], [124, 50, 26], [176, 64, 20], [220, 48, 28], [274, 60, 24], [322, 54, 22]] as const) {
    for (let x = Math.floor(px - hw); x <= px + hw; x++) {
      const u = (x - px) / hw;
      const top = py + u * u * (horizon - py) * 0.55 + u ** 4 * (horizon - py) * 0.45;
      for (let y = Math.floor(top); y < horizon + 2; y++) {
        const s = u + ((x * 7 + y * 3) % 5) * 0.04 - 0.08;
        p.dot(x, y, "far", (x * 7 + y * 3) % 23 === 0 ? 3 : s < -0.35 ? 2 : s > 0.3 ? 0 : 1);
      }
    }
  }
}

function rolling(p: Paint, base: number, amp: number, material: Material) {
  for (let x = 0; x < 320; x++) {
    const y = Math.round(base + amp * Math.sin(x * 0.05) + amp * 0.6 * Math.sin(x * 0.13 + 2));
    p.rect(x, y, 1, horizon + 4 - y, material, x % 9 === 0 ? 2 : 0);
  }
}

function bamboo(p: Paint, t: number) {
  for (let x = 0; x < 320; x += 9) p.line(x, horizon, x + 3 + Math.sin(t * 1.1 + x * 0.1) * 1.5, 80 + hash(x * 7) * 8, "leaf", 0);
  for (let x = -6; x < 330; x += 7) p.ell(x, 100 + hash(x * 13) * 5, 6, 8 + hash(x) * 4, "leaf", "sph");
}

/** Rice fields by season: young green in spring, ripening in summer, gold at harvest, fallow and frosted in winter. */
function fields(p: Paint, season: string | undefined, y0: number, y1: number) {
  const m: Material = season === "autumn" ? "gold" : season === "winter" ? "ground" : season === "spring" ? "leaf2" : "field";
  p.rect(0, y0, 320, y1 - y0, m, 1);
  for (let y = y0 + 2; y < y1; y += y < y0 + 10 ? 2 : 3) p.rect(0, y, 320, 1, m, 2);
  const tuft: Material = season === "autumn" ? "thatch" : season === "winter" ? "cloud" : "leaf2";
  for (let y = y0 + 2; y < y1; y += 3) for (let x = (y * 5) % 7; x < 320; x += 7) p.dot(x, y - 1, tuft, 2);
  if (season !== "autumn") p.with({ density: 0.55, noEdge: true }, () => {
    for (let k = 0; k < 5; k++) p.rect(k * 70 + 12, y0 + 5 + (k % 2) * 7, 38, 1, "pearl", 1);
  });
}

function brickYard(p: Paint, x0: number, x1: number, y0: number) {
  p.rect(x0, y0, x1 - x0, 180 - y0, "path", 1);
  p.rect(x0, y0, x1 - x0, 1, "path", 2);
  for (let y = y0 + 4; y < 180; y += 4) {
    p.rect(x0, y, x1 - x0, 1, "path", 3);
    for (let x = x0 + ((y >> 2) & 1) * 5; x < x1; x += 10) p.rect(x, y - 3, 1, 3, "path", 3);
  }
}

/** Bare ground with pebbles, and what the season leaves on it: new grass, summer weeds, fallen leaves, frost. */
function groundPlane(p: Paint, material: Material, season: string | undefined, y0 = 128) {
  p.rect(0, y0, 320, 180 - y0, material, 1);
  for (let i = 0; i < 70; i++) p.dot(hash(i) * 320, y0 + 2 + hash(i + 99) * (178 - y0), material, hash(i + 7) < 0.5 ? 0 : 2);
  const litter: Material | undefined = { spring: "leaf2", summer: "leaf", autumn: "thatch", winter: "cloud" }[season ?? ""] as Material | undefined;
  if (!litter) return;
  for (let i = 0; i < 90; i++) {
    const x = hash(i * 5 + 1) * 320;
    const y = y0 + 3 + hash(i * 3 + 2) * (176 - y0);
    p.rect(x, y, season === "winter" ? 3 : 2, 1, litter, season === "summer" ? 1 : 2);
  }
}

function tileHouse(p: Paint, night: boolean) {
  p.rect(10, 131, 104, 5, "stone", "box");
  p.rect(16, 104, 92, 27, "wall", "box");
  for (const b of [25, 51, 77]) {
    if (b === 51 && night) {
      p.rect(b, 110, 20, 21, "window", 1);
      p.light(b + 10, 120, 30, "window", 0.7);
      continue;
    }
    p.rect(b, 110, 20, 21, "wood", b === 51 ? 3 : 1);
    if (b !== 51) {
      for (let k = b + 2; k < b + 20; k += 3) p.rect(k, 110, 1, 21, "wood", 3);
      for (let y = 113; y < 130; y += 5) p.rect(b, y, 20, 1, "wood", 3);
    }
  }
  for (const c of [22, 48, 74, 100]) p.rect(c, 104, 3, 27, "wood", 0);
  for (const c of [46, 72]) {
    p.rect(c, 111, 2, 18, "red", 1);
    for (let y = 113; y < 128; y += 3) p.dot(c, y, "gold", 2);
  }
  p.rect(52, 105, 18, 4, "hair", 1);
  for (let x = 54; x < 68; x += 4) p.rect(x, 106, 2, 2, "gold", 2);
  roof(p, 4, 120, 106, 82, "roof");
  dragonTail(p, 1, 101, -1);
  dragonTail(p, 123, 101, 1);
  p.ell(62, 78, 2, 2, "gold", "sph");
  p.line(56, 79, 59, 78, "gold", 1);
  p.line(65, 78, 68, 79, "gold", 1);
}

function concreteHouse(p: Paint, night: boolean) {
  p.rect(10, 131, 104, 5, "stone", "box");
  p.rect(16, 84, 92, 47, "thatch", "box");
  p.rect(16, 106, 92, 2, "thatch", 3);
  p.rect(12, 104, 100, 2, "stone", 2);
  for (let k = 14; k < 110; k += 3) p.rect(k, 99, 1, 5, "silver", 1);
  p.rect(12, 98, 100, 1, "silver", 2);
  for (const [x, seed] of [[24, 1], [46, 2], [70, 3], [90, 4]] as const) {
    p.rect(x - 3, 87, 3, 10, "green", 1);
    p.rect(x + 10, 87, 3, 10, "green", 0);
    windowGlass(p, night, x, 87, 10, 10, seed);
  }
  p.rect(44, 112, 26, 19, "red", "box");
  for (let k = 47; k < 68; k += 4) p.rect(k, 114, 1, 16, "gold", 1);
  if (night) p.light(57, 120, 28, "window", 0.5);
  windowGlass(p, night, 22, 114, 14, 10, 5);
  windowGlass(p, night, 82, 114, 14, 10, 6);
  roof(p, 10, 114, 84, 74, "roof", 6);
  p.rect(88, 64, 10, 8, "silver", "cyl");
  p.rect(87, 63, 12, 1, "silver", 2);
}

function hut(p: Paint, modern: boolean, night: boolean) {
  p.rect(222, 112, 52, 22, modern ? "wood" : "wall", "box");
  if (modern) for (let x = 224; x < 274; x += 4) p.rect(x, 112, 1, 22, "wood", 3);
  if (night) {
    p.rect(242, 118, 12, 16, "window", 1);
    p.light(248, 126, 22, "window", 0.6);
  } else p.rect(242, 118, 12, 16, "wood", 3);
  p.rect(226, 116, 10, 8, "wood", 3);
  if (modern) {
    p.poly([[212, 114], [284, 114], [276, 100], [220, 100]], "silver", "cyl");
    for (let x = 214; x < 284; x += 3) p.line(x, 113, x + (x - 248) * -0.08, 101, "silver", 3);
    return;
  }
  p.poly([[212, 114], [284, 114], [270, 92], [226, 92]], "thatch", "cyl");
  for (let y = 96; y < 114; y += 3) for (let x = 214; x < 284; x += 4) p.dot(x + (y % 2), y, "thatch", 3);
  p.rect(226, 90, 44, 2, "thatch", 0);
}

function well(p: Paint) {
  p.ell(200, 132, 9, 3, "stone", "sph");
  p.rect(191, 124, 18, 8, "stone", "box");
  p.ell(200, 124, 9, 2.5, "stone", 2);
  p.ell(200, 124, 7, 1.5, "pearl", 1);
  p.rect(192, 110, 1, 14, "wood", 1);
  p.rect(207, 110, 1, 14, "wood", 0);
  p.rect(192, 110, 16, 1, "wood", 2);
  p.line(200, 111, 200, 117, "hair", 1);
  p.rect(198, 117, 4, 3, "wood", 1);
}

function banana(p: Paint, x: number, ground: number, t: number) {
  for (let k = 0; k < 5; k++) {
    const a = -1.3 + k * 0.55 + Math.sin(t * 0.8 + k) * 0.08;
    const y = ground - 18;
    p.poly([[x, y], [x + Math.cos(a) * 20, y + Math.sin(a) * 14], [x + 1 + Math.cos(a) * 16, y + 3 + Math.sin(a) * 12]], "leaf2", "cyl");
    p.line(x, y, x + Math.cos(a) * 19, y + Math.sin(a) * 13, "leaf2", 3);
  }
  p.rect(x - 1, ground - 18, 3, 18, "leaf2", 1);
}

function banyan(p: Paint, season: string | undefined, t: number) {
  p.poly([[298, 138], [316, 138], [312, 74], [303, 74]], "trunk", "cyl");
  for (const rx of [294, 300, 309, 318]) p.line(rx, 72, rx + (rx > 310 ? 2 : -2) + Math.sin(t * 0.5 + rx) * 0.6, 138, "trunk", 0);
  const leaf: Material = season === "autumn" ? "thatch" : "leaf";
  for (const [x, y, a, b] of [[300, 56, 30, 20], [320, 70, 22, 18], [278, 70, 18, 12], [306, 38, 22, 12]] as const) {
    if (season === "winter") p.with({ density: 0.5 }, () => p.ell(x, y, a, b, leaf, "sph"));
    else p.ell(x, y, a, b, leaf, "sph");
  }
  for (let k = 0; k < 40; k++) p.dot(278 + hash(k) * 44, 30 + hash(k + 5) * 52, season === "spring" ? "pink" : "leaf2", 2);
}

function wires(p: Paint, poles: readonly number[], y0: number) {
  for (const x of poles) p.rect(x, y0 - 4, 3, 146 - y0, "wood", 0);
  const spans = [-10, ...poles, 330];
  for (let k = 0; k < 4; k++) {
    for (let s = 0; s + 1 < spans.length; s++) {
      const a = spans[s]!;
      const b = spans[s + 1]!;
      for (let x = a; x <= b; x++) {
        const u = ((x - a) / (b - a)) * 2 - 1;
        p.dot(x, y0 + k * 3 + (1 - u * u) * (6 + k * 1.5), "hair", 3);
      }
    }
  }
}

function village(p: Paint, s: Place) {
  const { t, night, season, modern } = s;
  p.layer = Layer.far;
  karst(p);
  p.layer = Layer.mid;
  rolling(p, 94, 5, "far");
  for (const [x, top] of [[132, 60], [142, 66], [198, 62]] as const) palm(p, x, top, horizon, t);
  bamboo(p, t);
  fields(p, season, 106, 130);
  if (!night && season !== "winter") {
    buffalo(p, 158 + Math.sin(t * 0.25) * 5, 126, t, true);
    person(p, 64, 121, { h: 14, top: "cloth2", bottom: "cloth1", hat: s.lettering ? "non" : "turban", hair: "short" });
  }
  p.layer = Layer.back;
  groundPlane(p, "ground", season);
  brickYard(p, 40, 290, 138);
  if (modern) {
    concreteHouse(p, night);
    wires(p, [128, 290], 70);
  } else tileHouse(p, night);
  for (let k = 0; k < 3; k++) jar(p, 118 + k * 9, 137);
  const workshop = s.trade === "rice_mill" || s.trade === "brick_kiln" ? s.trade : undefined;
  hut(p, modern, night);
  if (workshop) {
    // The household's workshop: a signboard on the shed, and the kiln's smoke.
    const word = tradeWords[workshop]!;
    const w = s.lettering ? textWidth(word) + 6 : 20;
    p.rect(248 - w / 2, 100, w, 9, "red", "box");
    if (s.lettering) letter(p, word, 251 - w / 2, 102, "gold", 2);
    else p.rect(242, 103, 12, 1, "gold", 1);
  }
  well(p);
  banana(p, 288, 136, t);
  banyan(p, season, t);
  p.with({ layer: Layer.weather }, () => smoke(p, 262, modern ? 98 : 90, 8, t));
}

const signWords = ["PHỞ", null, "CÀ PHÊ", "TẠP HÓA", null, "BÁNH MÌ", null, "PHỞ"] as const;

function sign(p: Paint, s: Place, x: number, y: number, w: number, i: number, home = false) {
  p.rect(x, y, w, 9, "red", "box");
  const own = home ? lookup(tradeWords, s.trade) : undefined;
  const word = !s.lettering ? null : own ?? signWords[i % signWords.length];
  if (word && textWidth(word) <= w - 4) {  // a word too wide for its board keeps the plain glyphs
    letter(p, word, x + Math.round((w - textWidth(word)) / 2), y + 2, "lamp", 2);
    if (s.night) p.light(x + w / 2, y + 4, 22, "lamp", 0.4);
  } else for (let k = x + 4; k < x + w - 5; k += 3) p.rect(k, y + 3, 2, 3, "gold", 1);
}

function shopfronts(p: Paint, s: Place) {
  let x = -6;
  for (let i = 0; x < 326; i++) {
    // Narrow tube-house fronts are Vietnamese; elsewhere the street is wider blocks.
    const w = (s.lettering ? 34 : 58) + Math.floor(hash(i * 11) * 10);
    const top = (s.modern ? 24 : 58) + Math.floor(hash(i * 7) * (s.modern ? 34 : 16));
    const face: Material = (["wall", "thatch", "cloth3", "stone", "red"] as const)[i % 5]!;
    p.rect(x, top, w, 118 - top, face, "box");
    if (s.modern) {
      p.rect(x - 1, top - 2, w + 2, 2, face, 3);
      if (hash(i * 3 + 1) < 0.5) {
        p.rect(x + w - 12, top - 9, 8, 7, "silver", "cyl");
        p.rect(x + w - 13, top - 10, 10, 1, "silver", 2);
      } else {
        p.line(x + 6, top - 2, x + 6, top - 12, "silver", 1);
        p.line(x + 3, top - 9, x + 9, top - 9, "silver", 1);
      }
    } else roof(p, x - 2, x + w + 2, top + 1, top - 9, "roof", 4);
    for (let fy = top + 5; fy < 100; fy += 18) {
      const wx = x + 7;
      const ww = w - 14;
      p.rect(wx - 4, fy, 3, 10, "green", 1);
      p.rect(wx + ww + 1, fy, 3, 10, "green", 0);
      for (let k = fy + 1; k < fy + 10; k += 2) {
        p.dot(wx - 3, k, "green", 3);
        p.dot(wx + ww + 2, k, "green", 3);
      }
      windowGlass(p, s.night, wx, fy, ww, 10, i * 97 + fy);
      for (let k = wx + 4; k < wx + ww; k += 5) p.rect(k, fy, 1, 10, face, 3);
      p.rect(wx - 4, fy + 11, ww + 8, 1, "hair", 1);
      for (let k = wx - 4; k < wx + ww + 4; k += 2) p.rect(k, fy + 12, 1, 3, "hair", 2);
      const pick = hash(i * 13 + fy);
      if (pick < 0.3) {
        p.ell(wx + ww - 2, fy + 10, 3, 3, "leaf", "sph");
        p.ell(wx + 2, fy + 10, 2.5, 2.5, "leaf2", "sph");
      } else if (s.modern && pick < 0.55) {
        p.rect(x + w - 8, fy + 3, 7, 5, "silver", "box");
        for (let k = fy + 4; k < fy + 8; k++) p.dot(x + w - 6, k, "silver", 3);
      } else if (pick < 0.75) {
        p.line(wx - 3, fy + 2, wx + ww + 3, fy + 2, "silver", 0);
        for (let k = 0; k < 3; k++) {
          const sway = Math.round(Math.sin(s.t * 1.5 + k + fy) * 0.6);
          p.rect(wx + 2 + k * 6 + sway, fy + 3, 4, 5, (["red", "cloth3", "blue"] as const)[k]!, "box");
        }
      }
      if (pick > 0.92) {
        p.ell(wx + ww - 1, fy + 9, 2, 1.5, "hair", 1);
        p.dot(wx + ww, fy + 7, "hair", 1);
        p.dot(wx + ww - 2, fy + 7, "hair", 1);
        p.line(wx + ww - 3, fy + 10, wx + ww - 5, fy + 13 + Math.sin(s.t * 2), "hair", 1);
      }
    }
    const open = hash(i * 5) < 0.65;
    p.rect(x + 2, 118, w - 4, 22, open ? (s.night ? "window" : "wood") : "stone", open ? (s.night ? 2 : 0) : 1);
    if (open) {
      if (s.night) p.light(x + w / 2, 130, 26, "window", 0.45);
      for (let k = 121; k < 134; k += 4) p.rect(x + 4, k, w - 8, 1, "wood", 1);
      for (let k = x + 5; k < x + w - 5; k += 3) p.dot(k, 120 + ((k * 7) % 4) * 4, "red", 1);
      p.rect(x + 5, 134, w - 10, 6, "wood", "box");
    } else for (let k = 120; k < 140; k += 2) p.rect(x + 2, k, w - 4, 1, "stone", 3);
    sign(p, s, x + 2, 108, w - 4, i, x <= 160 && 160 < x + w);
    if (s.modern && hash(i * 19) < 0.35) {
      p.rect(x + w - 5, top + 8, 5, 24, "cloth2", "box");
      for (let k = top + 11; k < top + 30; k += 4) p.rect(x + w - 4, k, 3, 2, "lamp", 1);
    }
    if (!s.modern && s.night) lantern(p, x + w - 3, 104, s.t, 0.6);
    x += w;
  }
}

function street(p: Paint, s: Place, cobbled: boolean) {
  p.rect(0, 140, 320, 7, "path", 1);
  for (let k = 0; k < 320; k += 6) p.rect(k, 140, 1, 7, "path", 3);
  p.rect(0, 143, 320, 1, "path", 3);
  p.rect(0, 147, 320, 1, "stone", 2);
  p.rect(0, 148, 320, 32, "stone", 0);
  if (cobbled) for (let y = 150; y < 180; y += 3) for (let x = (y * 3) % 6; x < 320; x += 6) p.rect(x, y, 4, 1, "stone", 1);
  else for (let k = 0; k < 320; k += 32) p.rect(k, 170, 12, 1, "cloth3", 0);
  if (s.weather === "rain") {
    for (let k = 0; k < 40; k++) {
      const x = hash(k * 3) * 320;
      const y = 150 + hash(k * 5) * 28;
      if (s.night) p.with({ noEdge: true }, () => p.rect(x, y, 3 + hash(k) * 8, 1, "window", 0));
    }
  }
}

function streetLamp(p: Paint, x: number, night: boolean, oil: boolean) {
  p.rect(x, oil ? 96 : 66, 2, oil ? 50 : 80, "stone", 3);
  if (oil) {
    p.rect(x - 2, 90, 6, 7, "hair", "box");
    p.rect(x - 1, 92, 4, 4, night ? "lamp" : "hat", 1);
  } else {
    p.rect(x - 12, 66, 14, 2, "stone", 3);
    p.ell(x - 9, 69, 5, 2, "stone", 3, "top");
    p.rect(x - 12, 70, 6, 2, night ? "lamp" : "silver", 2);
  }
  if (night) p.light(oil ? x + 1 : x - 9, oil ? 94 : 72, oil ? 34 : 60, "lamp", 1);
}

function wheelbarrow(p: Paint, x: number, y: number, kind: "cyclo" | "rickshaw") {
  p.ell(x - 9, y - 5, 5, 5, "hair", 1);
  p.ell(x - 9, y - 5, 2, 2, "silver", 2);
  p.ell(x + 9, y - 4, 4, 4, "hair", 1);
  p.poly([[x - 16, y - 18], [x - 2, y - 18], [x, y - 8], [x - 16, y - 8]], kind === "cyclo" ? "red" : "wood", "cyl");
  p.ell(x - 9, y - 18, 8, 4, "cloth2", "sph", "top");
  p.line(x, y - 9, x + 10, y - 6, "hair", 1);
  if (kind === "cyclo") p.line(x + 9, y - 4, x + 6, y - 18, "hair", 1);
}

function motorbike(p: Paint, x: number, y: number, f: 1 | -1, rider: Material | undefined) {
  p.ell(x - 11 * f, y - 4, 4.5, 4.5, "hair", 1);
  p.ell(x - 11 * f, y - 4, 2, 2, "silver", 2);
  p.ell(x + 11 * f, y - 4, 4.5, 4.5, "hair", 1);
  p.ell(x + 11 * f, y - 4, 2, 2, "silver", 2);
  p.poly([[x - 12 * f, y - 7], [x + 4 * f, y - 7], [x + 9 * f, y - 14], [x + 5 * f, y - 16], [x - 2 * f, y - 9], [x - 10 * f, y - 11]], "red", "cyl");
  p.rect(f > 0 ? x - 12 : x + 1, y - 13, 11, 2, "hair", 1);
  p.line(x + 8 * f, y - 15, x + 12 * f, y - 4, "silver", 2);
  p.line(x + 6 * f, y - 18, x + 10 * f, y - 19, "hair", 1);
  p.dot(x + 11 * f, y - 15, "lamp", 2);
  if (!rider) return;
  const body = person(p, x - 3 * f, y - 9, { h: 26, face: f, top: rider, bottom: "cloth2", hair: "short", arm: "forward" });
  p.poly(f > 0 ? [[x - 8, body.top], [x + 2, body.top], [x + 6, y - 9], [x - 14, y - 8]] : [[x + 8, body.top], [x - 2, body.top], [x - 6, y - 9], [x + 14, y - 8]], rider, "cyl");
  p.ell(x - 3 * f + 0.5, body.hcy - 1, body.hr + 1.5, body.hr + 1, "silver", "sph", "top");
  p.light(x + 12 * f, y - 15, 14, "lamp", 0.7);
}

function city(p: Paint, s: Place) {
  p.layer = Layer.far;
  if (s.modern) {
    let x = -4;
    for (let i = 0; x < 330; i++) {
      const w = 10 + Math.floor(hash(i * 3) * 16);
      const top = 48 + Math.floor(hash(i * 5 + 1) * 36);
      p.rect(x, top, w, 82, "stone", "cyl");
      for (let y = top + 3; y < 118; y += 4) for (let xx = x + 2; xx < x + w - 2; xx += 3) if (s.night && hash(xx * 31 + y * 17) < 0.16) p.dot(xx, y, "window", 1);
      x += w + 1;
    }
  } else {
    rolling(p, 88, 4, "far");
    roof(p, 120, 200, 86, 72, "far", 10);
    p.rect(150, 46, 8, 28, "far", "cyl");
    p.poly([[148, 46], [160, 46], [154, 34]], "far", 1);
    for (const x of [30, 70, 250, 292]) p.ell(x, 84, 16, 12, "far", "sph");
  }
  p.layer = Layer.back;
  shopfronts(p, s);
  if (s.modern) wires(p, [95, 235], 62);
  street(p, s, !s.modern);
  tree(p, 18, 142, 40, s.season, 3);
  streetLamp(p, 276, s.night, !s.modern);
  const drive = ((s.t * 34) % 440) - 60;
  if (s.modern) motorbike(p, 320 - drive, 156, -1, "gold");
  else wheelbarrow(p, 250, 160, s.lettering ? "cyclo" : "rickshaw");
}

function stiltHouse(p: Paint, s: Place, x: number, w: number, seed: number) {
  for (let k = x + 2; k < x + w; k += 7) {
    p.rect(k, 112, 2, 22, "wood", 0);
    p.with({ density: 0.4, noEdge: true }, () => p.rect(k, 134, 2, 6, "wood", 1));
  }
  p.rect(x, 110, w, 2, "wood", 2);
  p.rect(x + 2, 92, w - 4, 18, s.modern ? "wood" : "thatch", "box");
  for (let y = 94; y < 110; y += 3) p.rect(x + 2, y, w - 4, 1, s.modern ? "wood" : "thatch", 3);
  windowGlass(p, s.night, x + w / 2 - 4, 97, 8, 8, seed);
  if (s.modern) {
    p.poly([[x - 4, 93], [x + w + 4, 93], [x + w - 4, 80], [x + 4, 80]], "silver", "cyl");
    for (let k = x - 2; k < x + w + 2; k += 3) p.line(k, 92, k + (k - x - w / 2) * -0.1, 81, "silver", 3);
  } else {
    p.poly([[x - 5, 93], [x + w + 5, 93], [x + w / 2, 72]], "thatch", "cyl");
    for (let y = 78; y < 92; y += 3) for (let k = x; k < x + w; k += 4) p.dot(k + (y % 2), y, "thatch", 3);
  }
}

function boat(p: Paint, x: number, y: number, modern: boolean, t: number) {
  p.poly([[x - 16, y - 4], [x + 16, y - 4], [x + 12, y], [x - 12, y]], "wood", "cyl");
  p.rect(x - 16, y - 5, 32, 1, "wood", 2);
  if (modern) {
    p.rect(x - 4, y - 11, 10, 6, "silver", "box");
    p.with({ density: 0.5, noEdge: true }, () => p.line(x - 18, y - 1, x - 34, y + 1, "pearl", 1));
  } else {
    p.ell(x - 4, y - 8, 6, 4, "thatch", "sph", "top");
    const paddle = Math.sin(t * 2) * 3;
    person(p, x + 9, y - 4, { h: 18, top: "cloth1", bottom: "hair", hat: "non", hair: "short" });
    p.line(x + 11, y - 12, x + 16 + paddle, y + 2, "wood", 1);
  }
}

function riverland(p: Paint, s: Place) {
  p.layer = Layer.far;
  rolling(p, 96, 2, "far");
  for (let k = 0; k < 12; k++) palm(p, k * 29 + hash(k) * 10, 82 + hash(k * 3) * 8, 99, s.t, hash(k * 5) - 0.5);
  p.layer = Layer.mid;
  p.rect(0, 100, 320, 40, "water", 1);
  for (let y = 102; y < 140; y += 3) p.rect(0, y, 320, 1, "water", 0);
  p.with({ noEdge: true }, () => {
    for (let y = 101; y < 140; y += 2) {
      const off = Math.floor(s.t * (4 + (y % 5) * 2));
      for (let x = 0; x < 330; x += 13) if (hash(x + y * 31) < 0.4) p.rect(((x + off) % 340) - 6, y, 3 + ((y - 100) >> 2), 1, "pearl", 1);
    }
  });
  boat(p, ((s.t * 6) % 400) - 40, 124, s.modern, s.t);
  for (let k = 0; k < 6; k++) {
    const x = ((k * 57 + s.t * 3) % 360) - 20;
    p.ell(x, 132 + (k % 3) * 2, 5, 2, "leaf2", "sph");
    p.dot(x, 129 + (k % 3) * 2, "pink", 2);
  }
  p.layer = Layer.back;
  stiltHouse(p, s, 6, 52, 1);
  stiltHouse(p, s, 236, 56, 2);
  p.rect(0, 140, 320, 40, "ground", 1);
  p.rect(0, 140, 320, 1, "ground", 2);
  for (let i = 0; i < 50; i++) p.dot(hash(i) * 320, 142 + hash(i + 9) * 36, "ground", hash(i + 3) < 0.5 ? 0 : 2);
  for (let k = 120; k < 200; k += 5) p.rect(k, 134, 4, 8, "wood", "box");
  p.rect(118, 133, 84, 1, "wood", 2);
  for (const [x, lean] of [[86, -0.6], [214, 0.5], [306, -0.4]] as const) palm(p, x, 70, 142, s.t, lean);
}

function terrace(p: Paint, s: Place, x: number, w: number, i: number) {
  const brick: Material = i % 2 ? "roof" : "wall";
  const top = 46 + Math.floor(hash(i * 7) * 14);
  p.rect(x, top, w, 140 - top, brick, "box");
  for (let y = top + 3; y < 140; y += 3) p.rect(x, y, w, 1, brick, 3);
  p.rect(x + w - 10, top - 12, 6, 12, brick, "cyl");
  p.with({ layer: Layer.weather }, () => smoke(p, x + w - 7, top - 14, 4, s.t + i, 24, "stone"));
  for (let fy = top + 6; fy < 112; fy += 22) {
    for (const wx of [x + 5, x + w - 15]) {
      p.rect(wx - 1, fy - 1, 12, 16, "cloth3", "box");
      windowGlass(p, s.night, wx, fy, 10, 14, i * 31 + fy + wx);
      p.rect(wx, fy + 7, 10, 1, "cloth3", 1);
    }
  }
  if (s.modern) {
    p.rect(x + 2, 114, w - 4, 24, s.night ? "window" : "water", s.night ? 1 : 2);
    if (s.night) p.light(x + w / 2, 126, 26, "window", 0.5);
    for (let k = x + 2; k < x + w - 2; k += 4) p.poly([[k, 108], [k + 4, 108], [k + 4, 113], [k, 115]], k % 8 < 4 ? "red" : "cloth3", 1);
  } else {
    p.rect(x + w / 2 - 5, 118, 10, 20, "wood", 3);
    p.rect(x + 3, 112, w - 6, 4, "hair", 1);
    for (let k = x + 6; k < x + w - 7; k += 3) p.rect(k, 113, 2, 2, "gold", 1);
  }
}

function car(p: Paint, x: number, y: number) {
  p.ell(x - 12, y - 4, 4, 4, "hair", 1);
  p.ell(x + 12, y - 4, 4, 4, "hair", 1);
  p.poly([[x - 20, y - 5], [x + 20, y - 5], [x + 19, y - 11], [x + 9, y - 12], [x + 4, y - 18], [x - 10, y - 18], [x - 15, y - 12], [x - 20, y - 11]], "blue", "cyl");
  p.poly([[x - 9, y - 17], [x + 3, y - 17], [x + 7, y - 12], [x - 13, y - 12]], "pearl", 1);
  p.rect(x + 18, y - 10, 2, 2, "lamp", 2);
}

function westernStreet(p: Paint, s: Place) {
  p.layer = Layer.far;
  for (let x = 0; x < 320; x += 18) p.rect(x, 70 + hash(x) * 20, 16, 40, "far", "cyl");
  p.rect(206, 30, 10, 60, "far", "cyl");
  p.poly([[204, 30], [218, 30], [211, 12]], "far", 1);
  p.layer = Layer.back;
  let x = -8;
  for (let i = 0; x < 328; i++) {
    const w = 40 + Math.floor(hash(i * 13) * 12);
    terrace(p, s, x, w, i);
    x += w;
  }
  street(p, s, !s.modern);
  streetLamp(p, 60, s.night, !s.modern);
  streetLamp(p, 250, s.night, !s.modern);
  tree(p, 300, 146, 36, s.season, 9);
  if (s.modern) {
    car(p, 28, 166);
    p.rect(130, 100, 2, 46, "stone", 3);
    p.rect(128, 92, 6, 10, "hair", "box");
    p.dot(130, 94, s.night ? "fire" : "red", 2);
    p.dot(130, 99, "leaf2", 2);
  } else wheelbarrow(p, 228, 162, "rickshaw");
}

function stall(p: Paint, x: number, y: number, s: Place, seed: number, greens = false) {
  const goods: Material[] = greens ? ["leaf2", "leaf"] : ["red", "gold", "leaf2", "pink", "thatch"];
  // The seller sits behind the counter: only the head and shoulders rise above it, under the awning.
  p.floor = y - 11;
  mortal(p, x - 4, y + 14, { age: 40, sex: hash(seed + 1) < 0.6 ? "female" : "male", costume: s.lettering ? (s.modern ? "viet_modern" : "viet_old") : undefined, face: 1 });
  p.floor = Infinity;
  if (s.modern) {
    p.line(x, y - 30, x, y, "silver", 1);
    p.ell(x, y - 30, 18, 6, hash(seed) < 0.5 ? "red" : "blue", "sph", "top");
    for (let k = -2; k <= 2; k++) p.line(x, y - 35, x + k * 8, y - 30, "cloth3", 2);
  } else {
    p.rect(x - 16, y - 28, 2, 28, "wood", 1);
    p.rect(x + 14, y - 28, 2, 28, "wood", 0);
    p.poly([[x - 22, y - 26], [x + 22, y - 26], [x + 14, y - 36], [x - 14, y - 36]], "thatch", "cyl");
    for (let k = x - 20; k < x + 20; k += 3) p.dot(k, y - 30 + (k % 2), "thatch", 3);
  }
  p.rect(x - 15, y - 12, 30, 2, "wood", 2);
  for (let k = 0; k < 3; k++) {
    const bx = x - 10 + k * 10;
    p.ell(bx, y - 4, 5, 3.5, "thatch", "sph", "bottom");
    p.rect(bx - 5, y - 5, 10, 1, "thatch", 3);
    const good = goods[Math.floor(hash(seed * 7 + k) * goods.length)]!;
    for (let j = 0; j < 5; j++) p.ell(bx - 3 + j * 1.5, y - 6 - (j % 2), 1.4, 1.4, good, "sph");
  }
}

function market(p: Paint, s: Place) {
  p.layer = Layer.far;
  rolling(p, 86, 6, "far");
  p.layer = Layer.mid;
  if (s.modern) {
    p.rect(60, 70, 200, 36, "stone", "box");
    for (let k = 0; k < 5; k++) p.ell(80 + k * 40, 70, 20, 10, "silver", "sph", "top");
    for (let k = 70; k < 252; k += 20) p.rect(k, 82, 12, 22, "window", s.night ? 1 : 0);
    if (s.lettering) letter(p, "CHỢ", 152, 74, "gold", 2);
  } else {
    p.rect(110, 86, 100, 20, "wood", "box");
    roof(p, 100, 220, 88, 66, "roof", 16);
    dragonTail(p, 97, 84, -1);
    dragonTail(p, 223, 84, 1);
    tree(p, 40, 106, 34, s.season, 5);
    tree(p, 270, 106, 30, s.season, 6);
  }
  p.layer = Layer.back;
  groundPlane(p, s.modern ? "stone" : "ground", s.season, 120);
  for (const [k, x] of [26, 92, 228, 294].entries()) stall(p, x, 142, s, k + 1, s.trade === "vegetable_stall" && x === 92);
  if (!s.modern) for (let k = 0; k < 4; k++) p.with({ layer: Layer.weather }, () => smoke(p, 60 + k * 70, 104, 3, s.t + k, 16));
}


function nordicHarbor(p: Paint, s: Place) {
  p.layer = Layer.far;
  p.poly([[0, 104], [0, 66], [39, 40], [106, 79], [156, 101], [206, 82],
    [261, 47], [320, 67], [320, 104]], "far", "cyl");
  p.poly([[0, 106], [0, 80], [52, 58], [98, 83], [146, 105], [235, 105],
    [288, 70], [320, 64], [320, 106]], "stone", 0);
  if (s.season === "winter") {
    p.poly([[19, 54], [39, 40], [64, 55], [42, 51]], "cloud", 1);
    p.poly([[243, 59], [261, 47], [283, 55], [260, 55]], "cloud", 1);
  }

  p.layer = Layer.mid;
  p.rect(0, 103, 320, 41, "water", 1);
  p.with({ noEdge: true }, () => {
    for (let y = 106; y < 144; y += 3) {
      for (let x = 0; x < 320; x += 13) {
        if (hash(x + y * 31) < 0.42) p.rect((x + s.t * 4) % 320, y, 3 + (y - 103) / 8, 1, "pearl", 0);
      }
    }
  });
  for (const [x, width, top, wall] of [
    [9, 25, 66, "red"], [35, 23, 71, "wall"], [59, 25, 63, "thatch"],
    [85, 21, 72, "red"], [224, 25, 72, "wall"], [251, 25, 63, "red"],
  ] as const) {
    p.rect(x, top, width, 105 - top, wall, "box");
    p.poly([[x - 2, top], [x + width + 2, top], [x + width / 2, top - 13]], "roof", "cyl");
    for (let y = top + 2; y < 105; y += 3) p.rect(x, y, width, 1, wall, 0);
    for (let y = top + 6; y < 95; y += 11) {
      for (const bay of [x + 4, x + width - 9]) windowGlass(p, s.night, bay, y, 5, 6, x + y + bay);
    }
    p.rect(x + width / 2 - 3, 94, 6, 11, "wood", "box");
  }
  p.rect(0, 105, 110, 5, "wood", "box");
  p.rect(221, 105, 99, 5, "wood", "box");
  if (s.modern) {
    p.rect(297, 65, 4, 40, "stone", "cyl");
    p.line(273, 66, 311, 66, "silver", 2);
    p.line(299, 70, 312, 66, "stone", 1);
    p.line(274, 67, 274, 92, "wood", 1);
  }
  const ferryX = 120 + (s.t * 7) % 84;
  p.poly([[ferryX - 24, 121], [ferryX + 24, 121], [ferryX + 16, 128],
    [ferryX - 16, 128]], s.modern ? "blue" : "wood", "cyl");
  p.rect(ferryX - 15, 115, 27, 6, "wall", "box");
  for (let x = ferryX - 12; x < ferryX + 9; x += 5) windowGlass(p, s.night, x, 117, 3, 2, x);
  p.rect(ferryX + 4, 109, 4, 6, s.modern ? "red" : "hair", "box");

  p.layer = Layer.back;
  groundPlane(p, s.modern ? "stone" : "wood", s.season, 143);
  p.rect(0, 143, 320, 3, "wood", "box");
  for (const x of [16, 61, 259, 304]) p.rect(x, 137, 4, 10, "wood", "cyl");
  streetLamp(p, 270, s.night, !s.modern);
}

function koreanTown(p: Paint, s: Place) {
  p.layer = Layer.far;
  rolling(p, 79, 9, "far");
  p.layer = Layer.mid;
  if (s.modern) {
    for (let i = 0; i < 7; i++) {
      const x = 12 + i * 44;
      const top = 55 + hash(i + 71) * 37;
      p.rect(x, top, 35, 113 - top, "stone", "cyl");
      p.rect(x - 1, top, 37, 2, "silver", 1);
      for (let y = top + 5; y < 104; y += 7) {
        for (let col = 0; col < 4; col++) {
          windowGlass(p, s.night, x + 3 + col * 8, y, 4, 3, i * 37 + col * 11 + y);
        }
      }
    }
  } else {
    for (let i = 0; i < 6; i++) tree(p, 10 + 59 * i, 117, 21 + i % 3 * 6, s.season, i + 18);
  }
  p.layer = Layer.back;
  groundPlane(p, s.modern ? "stone" : "ground", s.season, 130);
  for (const [x, w] of [[-8, 68], [63, 77], [183, 68], [248, 79]] as const) {
    p.rect(x + 5, 104, w - 10, 30, "wall", "box");
    roof(p, x, x + w, 106, 91, "roof", 9);
    for (let beam = x + 9; beam < x + w - 6; beam += 15) p.rect(beam, 106, 2, 27, "wood", 1);
    for (let bay = x + 14; bay < x + w - 14; bay += 23) {
      const lit = s.night && hash(bay + 91) < 0.65;
      p.rect(bay, 110, 12, 17, lit ? "lamp" : "cloth3", 1);
      p.rect(bay + 5, 110, 1, 17, "wood", 2);
      p.rect(bay, 117, 12, 1, "wood", 2);
    }
    jar(p, x + 8, 134);
  }
  brickYard(p, 137, 189, 132);
  if (s.modern) streetLamp(p, 175, s.night, false);
}

function indonesianTown(p: Paint, s: Place) {
  p.layer = Layer.far;
  // Volcanic foothills behind the low tiled rooflines of a Javanese town.
  p.poly([[0, 97], [44, 84], [91, 68], [125, 49], [154, 52], [182, 77], [241, 89], [320, 90], [320, 108], [0, 108]], "far", "cyl");
  p.layer = Layer.mid;
  if (s.modern) {
    for (const [i, x] of [15, 71, 201, 246, 290].entries()) {
      const top = 67 - hash(i + 38) * 11;
      p.rect(x, top, 29, 109 - top, "stone", "box");
      for (let y = top + 5; y < 102; y += 7) {
        for (let col = 0; col < 3; col++) windowGlass(p, s.night, x + 4 + col * 8, y, 4, 3, x + col + y);
      }
    }
  }
  palm(p, 12, 64, 129, s.t, -9);
  palm(p, 267, 56, 126, s.t, 12);
  palm(p, 310, 70, 125, s.t, 4);
  p.layer = Layer.back;
  groundPlane(p, s.modern ? "stone" : "ground", s.season, 129);
  // The steep upper roof and broad lower eaves echo the proportions of a joglo.
  for (const [x, w, base] of [[23, 115, 104], [190, 91, 110]] as const) {
    const center = x + w / 2;
    p.rect(x + 14, base, w - 28, 127 - base, "wall", "box");
    p.poly([[x, base + 2], [x + w, base + 2], [center + 29, base - 9], [center - 29, base - 9]], "roof", "cyl");
    p.poly([[center - 32, base - 8], [center + 32, base - 8], [center + 14, base - 24], [center - 14, base - 24]], "roof", "box");
    p.line(center - 15, base - 24, center + 15, base - 24, "wood", 2);
    for (let column = x + 17; column < x + w - 12; column += 19) {
      p.rect(column, base + 4, 2, 127 - base - 4, "wood", 1);
      windowGlass(p, s.night, column + 5, base + 6, 7, 9, column);
    }
  }
  brickYard(p, 109, 204, 140);
  if (s.modern) streetLamp(p, 174, s.night, false);
}

function germanTown(p: Paint, s: Place) {
  p.layer = Layer.far;
  rolling(p, 91, 7, "far");
  // The church stands above a row of narrow gabled houses.
  p.rect(149, 60, 19, 49, "stone", "cyl");
  p.poly([[145, 63], [158, 34], [172, 63]], "roof", "cyl");
  p.rect(155, 66, 7, 8, "wood", 2);
  p.layer = Layer.mid;
  for (const [x, y, w] of [[-9, 78, 54], [44, 88, 45], [92, 77, 47], [181, 84, 44], [226, 73, 49], [276, 85, 54]] as const) {
    const center = x + w / 2;
    const beam = s.modern && x > 179 ? "stone" : "wood";
    p.rect(x, y, w, 135 - y, "wall", "box");
    p.poly([[x - 3, y + 1], [center, y - 28], [x + w + 3, y + 1]], "roof", "cyl");
    p.poly([[x + 2, y], [center, y - 22], [x + w - 2, y]], "wall", "cyl");
    p.line(center, y - 22, center, 135, beam, 2);
    p.line(x, y, x + w, y, beam, 2);
    p.line(x, y + 22, x + w, y + 22, beam, 2);
    p.line(x, y + 22, center, y + 40, beam, 3);
    p.line(center, y + 40, x + w, y + 22, beam, 3);
    windowGlass(p, s.night, x + 7, y + 6, 9, 12, x);
    windowGlass(p, s.night, x + w - 16, y + 6, 9, 12, x + 22);
    p.rect(center - 8, 113, 15, 22, "wood", "box");
  }
  p.layer = Layer.back;
  brickYard(p, 0, 320, 135);
  if (s.modern) streetLamp(p, 174, s.night, false);
}

function germanBlocks(p: Paint, s: Place) {
  p.layer = Layer.far;
  rolling(p, 93, 5, "far");
  p.layer = Layer.mid;
  // Repeated concrete panels and stairwell windows define the postwar housing estate.
  for (const [x, y, w] of [[-9, 69, 102], [101, 49, 92], [207, 66, 125]] as const) {
    p.rect(x, y, w, 130 - y, "stone", "box");
    p.rect(x - 2, y, w + 4, 4, "silver", 2);
    p.rect(x + w / 2 - 6, y + 5, 12, 125 - y, "wall", 2);
    for (let row = y + 10; row < 117; row += 12) {
      p.line(x, row + 7, x + w, row + 7, "stone", 3);
      for (let col = x + 9; col < x + w - 10; col += 14) {
        windowGlass(p, s.night, col, row, 7, 5, col + row);
      }
    }
    p.rect(x + w / 2 - 6, 113, 12, 17, "wood", "box");
  }
  p.layer = Layer.back;
  groundPlane(p, "path", s.season, 130);
  p.rect(0, 147, 320, 2, "stone", 2);
  if (s.modern) streetLamp(p, 191, s.night, false);
}

export function drawSetting(p: Paint, s: Place) {
  switch (s.setting) {
    case "city": return city(p, s);
    case "korean_town": return koreanTown(p, s);
    case "indonesian_town": return indonesianTown(p, s);
    case "nordic_harbor": return nordicHarbor(p, s);
    case "german_town": return germanTown(p, s);
    case "german_blocks": return germanBlocks(p, s);
    case "stilt_house": return riverland(p, s);
    case "western_street": return westernStreet(p, s);
    case "market": return market(p, s);
    default: return village(p, s);
  }
}

/** The ground line where the household stands, per setting. */
export function frontLine(setting?: string): number {
  return setting === "city" || setting === "western_street" || setting === "indonesian_town" ||
    setting === "german_town" || setting === "german_blocks" ? 167 : 166;
}

export { motorbike };
