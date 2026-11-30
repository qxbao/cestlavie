import { bayer, hash, Layer, type Material, type Paint, type Tone } from "../paint";
import { flock, person } from "./figures";
import { orb, roof, scrollCloud, smoke, tree } from "./ornament";

/** The Afterlife backdrops of the Cosmologies outside the Underworld (Christianity, Islam, Norse, Judaism, Hindu,
 *  Shinto):
 *  each Realm has a style of its own, drawn in the same sơn mài materials. The Realm family (realms.ts) still sets
 *  the light and sky: cold blue for the shadow Realms, ember for the torment ones, gold for the blessed. */

export type OtherStyle =
  | "radiant_city" | "eden" | "meadow" | "slabs" | "terrace" | "toll_houses" | "pit" | "chasm" | "paradise_garden"
  | "veil" | "mead_hall" | "hel_gate" | "spires" | "spires_halo" | "spires_lamps" | "river_city" | "waste" | "jewel_halls"
  | "far_shore" | "torii_mountain" | "yomi_slope" | "wisps";

const styles: Readonly<Record<string, OtherStyle>> = {
  paradise: "radiant_city", gan_eden: "eden", limbo: "meadow", sheol: "slabs", purgatory: "terrace", toll_houses: "toll_houses",
  gehinnom: "pit", naraka: "pit", jahannam: "chasm", jannah: "paradise_garden", barzakh: "veil", valhalla: "mead_hall",
  hel: "hel_gate", svarga: "spires", brahmaloka: "spires_halo", pitrloka: "spires_lamps", yamapuri: "river_city",
  pretaloka: "waste", patala: "jewel_halls", tokoyo: "far_shore", ancestral_mountain: "torii_mountain", yomi: "yomi_slope",
  lost_spirits: "wisps",
};

/** The style of a Realm outside the Underworld, or undefined for an Underworld Realm (it keeps realms.ts). */
export function otherStyle(realm?: string): OtherStyle | undefined {
  if (!realm) return undefined;
  if (/^circle_\d+$/.test(realm)) return "pit";
  return Object.hasOwn(styles, realm) ? styles[realm] : undefined;
}

/** Draw the backdrop of `style`; `depth` deepens the fire of the pits (the Dante circle number, a hell level). */
export function otherRealm(p: Paint, t: number, style: OtherStyle, depth = 0) {
  switch (style) {
    case "radiant_city": return radiantCity(p, t, false);
    case "eden": return radiantCity(p, t, true);
    case "meadow": return meadow(p, t, false);
    case "slabs": return meadow(p, t, true);
    case "terrace": return terrace(p, t);
    case "toll_houses": return tollHouses(p, t);
    case "pit": return pit(p, t, depth, false);
    case "chasm": return pit(p, t, depth, true);
    case "paradise_garden": return paradiseGarden(p, t);
    case "veil": return veil(p, t);
    case "mead_hall": return meadHall(p, t);
    case "hel_gate": return helGate(p, t);
    case "spires": return spires(p, t, "plain");
    case "spires_halo": return spires(p, t, "halo");
    case "spires_lamps": return spires(p, t, "lamps");
    case "river_city": return riverCity(p, t);
    case "waste": return waste(p, t);
    case "jewel_halls": return jewelHalls(p, t);
    case "far_shore": return farShore(p, t);
    case "torii_mountain": return toriiMountain(p, t);
    case "yomi_slope": return yomiSlope(p, t);
    case "wisps": return wisps(p, t);
  }
}

/** Banks of mist across the front, on the weather layer. */
function mist(p: Paint, t: number, density: number, y = 150, count = 6, material: Material = "cloud") {
  p.layer = Layer.weather;
  p.with({ density, noEdge: true }, () => {
    for (let i = 0; i < count; i++) p.ell(((i * 80 + t * 5) % 460) - 70, y + (i % 3) * 10, 46, 5, material, 2);
  });
}

/** A floor from y 131 down to the bottom, its joints running to a vanishing point. */
function floor(p: Paint, material: Material, line: Material, tone: Tone = 1, joints = 34) {
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, material, tone === 1 ? "box" : tone);
  for (let y = 134, s = 3; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, line, 1);
  for (let xs = -200; xs < 540; xs += joints) p.line(xs, 180, 160 + (xs - 160) * 0.35, 132, line, 1);
}

function farHills(p: Paint, y0: number, amp: number, material: Material = "far") {
  for (let x = 0; x < 320; x++) {
    p.rect(x, Math.round(y0 + amp * Math.sin(x * 0.04 + 1) + (amp * 0.6) * Math.sin(x * 0.11)), 1, 40, material, 1);
  }
}

function pillar(p: Paint, x: number, w: number, top: number, bottom: number, material: Material, cap: Material) {
  p.rect(x, top, w, bottom - top, material, "cyl");
  p.rect(x - 2, top, w + 4, 3, cap, "cyl");
  p.rect(x - 2, bottom - 3, w + 4, 3, cap, "cyl");
}

/** A tower with a pointed or domed head: `cap` "dome" (a round gold dome) or "spire" (a pointed cap). */
function tower(p: Paint, cx: number, base: number, w: number, h: number, wall: Material, cap: "dome" | "spire") {
  p.rect(cx - w / 2, base - h, w, h, wall, "box");
  p.rect(cx - 1, base - h * 0.55, 2, Math.min(7, h * 0.3), "window", 2);
  if (cap === "dome") {
    p.ell(cx, base - h, w * 0.62, w * 0.62, "gold", "sph", "top");
    p.line(cx, base - h - w * 0.6, cx, base - h - w * 0.6 - 4, "gold", 2);
  } else {
    p.poly([[cx - w / 2 - 1, base - h], [cx + w / 2 + 1, base - h], [cx, base - h - w * 1.3]], "gold", "cyl");
  }
}

/** A curved Indian temple spire (shikhara) with ribs, its crowning ring, finial and flag. */
function shikhara(p: Paint, cx: number, base: number, h: number, w: number, material: Material) {
  for (let y = 0; y < h; y++) {
    const half = Math.max(1.5, w * Math.pow(1 - y / h, 0.8));
    p.rect(cx - half, base - y, half * 2, 1, material, y % 5 === 0 ? 3 : 1);
    p.dot(cx - half, base - y, material, 2);
    p.dot(cx + half - 1, base - y, material, 0);
  }
  for (const f of [-0.5, 0, 0.5]) {
    for (let y = 2; y < h - 6; y += 2) p.dot(cx + f * w * Math.pow(1 - y / h, 0.8), base - y, material, 3);
  }
  p.ell(cx, base - h * 0.84, w * 0.34 + 1, 2, "gold", "sph");
  p.ell(cx, base - h - 1, 2.5, 2.5, "gold", "sph");
  p.line(cx, base - h - 3, cx, base - h - 9, "gold", 1);
  p.poly([[cx, base - h - 9], [cx + 5, base - h - 7], [cx, base - h - 5]], "red", 1);
  p.rect(cx - w * 0.8, base - h * 0.2, w * 1.6, h * 0.2, material, "box");
  p.rect(cx - 2, base - h * 0.14, 4, h * 0.14, "lamp", 1);
}

/** Radiant stone city on clouds: a white gate with arches and towers under rays of light. Eden adds fruit trees and a
 *  spring. */
function radiantCity(p: Paint, t: number, eden: boolean) {
  p.layer = Layer.sky;
  orb(p, 160, 36, 13, "sun");
  p.with({ density: 0.3, noEdge: true }, () => {
    for (let k = -5; k <= 5; k++) p.line(160, 38, 160 + k * 46, 112, "gold", 2);
  });
  for (let i = 0; i < 4; i++) scrollCloud(p, ((i * 110 + t * 2) % 450) - 50, [24, 40, 18, 52][i]!, [1.1, 0.9, 0.7, 1][i]!);
  flock(p, t, 56, 4, "stork");
  p.layer = Layer.far;
  for (let k = 0; k < 12; k++) {
    const x = k * 28 + 8;
    const w = 12 + Math.floor(hash(k) * 6);
    tower(p, x, 106, w, 18 + Math.floor(hash(k + 9) * 26), "cloud", k % 3 === 0 ? "dome" : "spire");
  }
  p.rect(0, 98, 320, 9, "cloud", "box");
  for (let x = 0; x < 320; x += 8) p.rect(x, 95, 4, 3, "cloud", "box");
  p.layer = Layer.mid;
  for (const x of [118, 188]) {
    p.rect(x, 54, 14, 58, "cloud", "cyl");
    p.ell(x + 7, 54, 11, 10, "gold", "sph", "top");
    p.line(x + 7, 44, x + 7, 36, "gold", 2);
    p.rect(x + 5, 64, 4, 8, "window", 2);
  }
  p.rect(132, 70, 56, 42, "cloud", "box");
  p.poly([[138, 112], [138, 90], [160, 76], [182, 90], [182, 112]], "lamp", 2);
  p.light(160, 100, 56, "gold", 0.9);
  p.rect(130, 66, 60, 4, "gold", "box");
  for (let k = 0; k < 7; k++) scrollCloud(p, k * 56 - 6, 112 + (k % 2) * 3, 1.6);
  p.layer = Layer.back;
  p.rect(0, 132, 320, 48, "cloud", "box");
  for (let y = 134, s = 3; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "gold", 1);
  for (let xs = -200; xs < 540; xs += 34) p.line(xs, 180, 160 + (xs - 160) * 0.35, 132, "gold", 1);
  p.poly([[148, 132], [172, 132], [236, 180], [84, 180]], "gold", 1);
  for (let y = 136, s = 3; y < 180; y += s, s += 1) p.rect(160 - (y - 132) * 1.4, y, (y - 132) * 2.8, 1, "cloud", 2);
  for (const x of [14, 290]) pillar(p, x, 14, 14, 160, "cloud", "gold");
  p.rect(0, 0, 320, 10, "cloud", "box");
  p.rect(0, 10, 320, 1, "gold", 1);
  if (eden) {
    tree(p, 56, 150, 44, "spring", 21);
    tree(p, 262, 152, 40, "autumn", 5);
    p.ell(160, 176, 40, 4, "pearl", 1);
  }
  mist(p, t, 0.18);
}

/** Limbo's grey meadow with a low colonnade, or Sheol's dust with rows of stone slabs; souls wander in the mist. */
function meadow(p: Paint, t: number, slabs: boolean) {
  p.layer = Layer.sky;
  orb(p, 236, 42, 10, "silver");
  for (let i = 0; i < 3; i++) scrollCloud(p, ((i * 140 + t * 2.5) % 470) - 60, [30, 50, 22][i]!, [0.9, 0.75, 0.6][i]!);
  p.layer = Layer.far;
  farHills(p, 76, 10);
  p.layer = Layer.mid;
  farHills(p, 92, 6, "leaf");
  p.rect(0, 106, 320, 26, "field", 1);
  if (slabs) {
    for (let k = 0; k < 14; k++) {
      const d = k / 13;
      const x = 20 + ((k * 61) % 280);
      p.rect(x, 104 + d * 22, 4 + d * 3, 7 + d * 6, "silver", "box");
    }
  } else {
    for (let k = 0; k < 5; k++) {
      const x = 118 + k * 22;
      p.rect(x, 90, 4, 16, "cloud", "cyl");
    }
    p.rect(114, 87, 98, 4, "cloud", "box");
    p.light(160, 100, 40, "pearl", 0.5);
  }
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "field", 0);
  for (let y = 132, s = 2; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "field", 3);
  for (let k = 0; k < 90; k++) {
    const gx = hash(k) * 318;
    const gy = 133 + hash(k + 40) * 44;
    p.line(gx, gy, gx - 1, gy - 3, "leaf2", 1);
    p.line(gx + 1, gy, gx + 2, gy - 4, "leaf2", 2);
    if (k % 4 === 0) p.dot(gx, gy - 5, "cloud", 2);
  }
  p.poly([[150, 131], [170, 131], [226, 180], [96, 180]], "path", 1);
  if (slabs) {
    for (let k = 0; k < 8; k++) {
      const d = k / 7;
      const side = k % 2 ? 1 : -1;
      p.rect(160 + side * (46 + d * 90) - (4 + d * 5), 134 + d * 40, 8 + d * 10, 10 + d * 14, "silver", "box");
    }
  } else {
    tree(p, 40, 146, 34, "winter", 7);
    tree(p, 282, 142, 30, "winter", 19);
  }
  p.layer = Layer.actors;
  for (let k = 0; k < 4; k++) {
    const x = 60 + ((t * 4 + k * 70) % 220);
    person(p, x, 128 + (k % 2) * 4, { h: 12, ghost: true, top: "soul", bottom: "soul", skin: "soul", hairColour: "soul" });
  }
  mist(p, t, 0.22, 140);
}

/** Purgatory: a mountain of stone terraces ringed with green, a stair zigzagging up, souls climbing toward a light. */
function terrace(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 160, 24, 7, "silver");
  p.with({ density: 0.3, noEdge: true }, () => {
    for (let k = -3; k <= 3; k++) p.line(160, 26, 160 + k * 40, 120, "pearl", 2);
  });
  for (let i = 0; i < 3; i++) scrollCloud(p, ((i * 150 + t * 2) % 470) - 60, [40, 62, 30][i]!, [0.8, 0.7, 0.6][i]!);
  p.layer = Layer.far;
  farHills(p, 82, 8);
  p.layer = Layer.mid;
  const tiers = 7;
  for (let i = 0; i < tiers; i++) {
    const y = 132 - i * 13;
    const half = 112 - i * 14;
    p.rect(160 - half, y - 13, half * 2, 13, "stone", "box");
    p.rect(160 - half, y - 14, half * 2, 2, "leaf2", 1);
    for (let x = 160 - half + 4; x < 160 + half - 4; x += 9) p.dot(x, y - 15, "leaf2", 2);
    if (i < tiers - 1) {
      const nx = i % 2 ? -(half - 14) : half - 14;
      const bx = i % 2 ? half - 4 : -(half - 4);
      p.line(160 + bx, y - 1, 160 + nx * 0.9, y - 14, "path", 2);
      p.line(160 + bx, y, 160 + nx * 0.9, y - 13, "path", 1);
    }
  }
  p.ell(160, 132 - tiers * 13 + 2, 6, 3, "gold", "sph");
  p.light(160, 132 - tiers * 13, 36, "pearl", 0.7);
  for (let k = 0; k < 5; k++) {
    const ph = (t * 0.05 + k / 5) % 1;
    const i = Math.min(tiers - 1, Math.floor(ph * tiers));
    const half = 112 - i * 14;
    const x = 160 + Math.sin(ph * 40 + k) * (half - 10);
    person(p, x, 132 - i * 13 - 12, { h: 8, ghost: true, top: "soul", bottom: "soul", skin: "soul", hairColour: "soul" });
  }
  floor(p, "stone", "stone", 0, 30);
  mist(p, t, 0.25, 140);
}

/** The Orthodox toll houses: a stone stair climbing away between two rows of small stone booths, a lamp in each. */
function tollHouses(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 236, 38, 10, "silver");
  for (let i = 0; i < 3; i++) scrollCloud(p, ((i * 140 + t * 2.5) % 470) - 60, [32, 50, 24][i]!, [0.9, 0.75, 0.6][i]!);
  p.layer = Layer.far;
  farHills(p, 72, 10);
  p.layer = Layer.mid;
  p.rect(0, 104, 320, 28, "stone", 0);
  p.poly([[140, 104], [180, 104], [236, 180], [84, 180]], "stone", 1);
  for (let k = 0; k < 18; k++) {
    const d = (k / 17) ** 1.5;
    const y = 106 + d * 74;
    const half = 20 + d * 56;
    p.rect(160 - half, y, half * 2, 1 + d * 2, "stone", k % 2 ? 2 : 3);
  }
  for (let k = 0; k < 6; k++) {
    const d = k / 5;
    const y = 112 + d * 56;
    const s = 8 + d * 16;
    for (const side of [-1, 1] as const) {
      const x = 160 + side * (28 + d * 104);
      p.rect(x - s / 2, y - s * 1.2, s, s * 1.2, "stone", "box");
      p.poly([[x - s / 2 - 2, y - s * 1.2], [x + s / 2 + 2, y - s * 1.2], [x, y - s * 1.7]], "stone", "cyl");
      p.poly([[x - s * 0.22, y], [x - s * 0.22, y - s * 0.7], [x, y - s * 0.95], [x + s * 0.22, y - s * 0.7], [x + s * 0.22, y]], "lamp", 1);
      p.light(x, y - s * 0.5, 8 + s, "lamp", 0.5);
    }
  }
  p.layer = Layer.back;
  p.rect(0, 160, 320, 20, "stone", 0);
  mist(p, t, 0.2, 140);
}

/** Dark pit of rock walls with fire below and rising smoke. `depth` raises the fire; a chasm is wider and has a
 *  hair-thin bridge across it. */
function pit(p: Paint, t: number, depth: number, chasm: boolean) {
  const deep = Math.max(0, Math.min(12, depth));
  p.layer = Layer.sky;
  p.with({ density: 0.4, noEdge: true }, () => {
    for (let i = 0; i < 6; i++) p.ell(((i * 70 + t * 2) % 440) - 60, 24 + (i % 3) * 14, 44, 7, "stone", 0);
  });
  p.layer = Layer.far;
  farHills(p, 84, 8);
  const edge = chasm ? 66 : 96;
  p.layer = Layer.mid;
  p.poly([[0, 22], [edge - 30, 54], [edge, 100], [edge + 14, 131], [0, 131]], "stone", "cyl");
  p.poly([[320, 22], [320 - edge + 30, 54], [320 - edge, 100], [320 - edge - 14, 131], [320, 131]], "stone", 0);
  for (let k = 0; k < 40; k++) p.rect(hash(k) * 70 + (k % 2 ? 250 : 0), 40 + hash(k + 8) * 90, 3 + hash(k + 3) * 6, 1, "stone", 3);
  const fire = 120 - Math.round(deep * 0.8);
  for (let y = fire; y < 132; y++) {
    for (let x = edge + 8; x < 320 - edge - 8; x++) {
      const v = Math.sin(x * 0.09 - t * 1.2 + Math.sin(y * 0.6) * 1.5) + Math.sin(x * 0.023 + y * 0.21 + t * 0.7) + (bayer(x, y) - 0.5) * 0.4;
      p.dot(x, y, "fire", v > 1.1 ? 2 : v > -0.3 ? 1 : 0);
    }
  }
  p.light(160, 124, 80, "fire", 1);
  if (chasm) {
    p.line(edge + 6, 118, 320 - edge - 6, 118, "silver", 2);
    p.line(edge + 6, 119, 320 - edge - 6, 119, "silver", 0);
  }
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "trunk", 0);
  for (let k = 0; k < 120; k++) p.rect(hash(k) * 320, 132 + hash(k + 50) * 48, 2 + hash(k + 3) * 4, 1, "trunk", hash(k + 9) < 0.6 ? 1 : 2);
  for (const [a, b] of [[60, 160], [250, 150]] as const) {
    let cx: number = a;
    let cy: number = b;
    for (let s = 0; s < 12; s++) {
      const nx = cx + 3 + hash(a + s) * 4;
      const ny = cy + (hash(b + s) - 0.5) * 4;
      p.line(cx, cy, nx, ny, "fire", 1);
      cx = nx;
      cy = ny;
    }
  }
  for (const [x, h] of [[30, 28], [100, 18], [226, 20], [296, 30]] as const) {
    p.poly([[x - 9, 180], [x + 9, 180], [x + 2, 180 - h], [x - 2, 180 - h + 3]], "stone", "cyl");
  }
  p.layer = Layer.weather;
  p.with({ noEdge: true }, () => {
    for (let k = 0; k < 70; k++) {
      const life = (t * 0.3 + hash(k)) % 1;
      p.with({ density: (1 - life) * 0.95 }, () =>
        p.dot(100 + hash(k * 3) * 120 + Math.sin(t * 2 + k) * 5 * life, 130 - life * 125, "fire", life < 0.5 ? 2 : 1));
    }
  });
  smoke(p, 160, 118, 6, t, 50, "stone");
}

/** Jannah: a garden of white pavilions with golden domes, cypress and fruit trees round a canal and fountain. */
function paradiseGarden(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 250, 36, 10, "sun");
  for (let i = 0; i < 3; i++) scrollCloud(p, ((i * 130 + t * 2) % 450) - 50, [26, 42, 18][i]!, [1, 0.8, 0.7][i]!);
  p.layer = Layer.far;
  for (const [x, w, h, cap] of [[30, 26, 22, "dome"], [86, 16, 44, "spire"], [236, 30, 24, "dome"], [292, 16, 42, "spire"]] as const) {
    tower(p, x, 106, w, h, "cloud", cap);
  }
  p.rect(0, 100, 320, 7, "cloud", "box");
  p.layer = Layer.mid;
  p.rect(116, 78, 88, 34, "cloud", "box");
  p.ell(160, 78, 30, 24, "gold", "sph", "top");
  p.line(160, 54, 160, 46, "gold", 2);
  for (const x of [134, 160, 186]) {
    p.poly([[x - 6, 112], [x - 6, 96], [x, 86], [x + 6, 96], [x + 6, 112]], "lamp", 2);
  }
  p.light(160, 100, 50, "gold", 0.6);
  for (const x of [14, 62, 108, 214, 258, 306]) {
    p.ell(x, 96, 4, 16, "leaf", "sph");
    p.rect(x - 1, 108, 2, 4, "trunk", 1);
  }
  p.layer = Layer.back;
  p.rect(0, 112, 320, 68, "cloud", "box");
  for (let y = 114, s = 3; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "gold", 1);
  for (let xs = -200; xs < 540; xs += 34) p.line(xs, 180, 160 + (xs - 160) * 0.35, 112, "gold", 1);
  p.poly([[154, 112], [166, 112], [232, 180], [88, 180]], "pearl", 1);
  p.with({ noEdge: true }, () => {
    for (let k = 0; k < 40; k++) {
      const d = (hash(k) + t * 0.12 * (0.4 + hash(k + 3))) % 1;
      const y = 114 + d * 64;
      p.rect(160 + (hash(k + 9) - 0.5) * (12 + d * 130), y, 2 + d * 4, 1, "cloud", 2);
    }
  });
  p.ell(160, 146, 22, 6, "cloud", "box");
  p.ell(160, 145, 18, 4, "pearl", 1);
  for (let k = -5; k <= 5; k++) {
    for (let s = 0; s < 8; s++) {
      const u = ((s + (t * 4) % 1) / 8);
      p.dot(160 + k * 3.2 * u, 145 - 20 * u + 22 * u * u, "pearl", 2);
    }
  }
  tree(p, 40, 150, 40, "spring", 8);
  tree(p, 282, 152, 40, "autumn", 3);
  pillar(p, 0, 12, 0, 180, "cloud", "gold");
  pillar(p, 308, 12, 0, 180, "cloud", "gold");
  p.rect(0, 0, 320, 8, "cloud", "box");
  mist(p, t, 0.14, 160, 4);
}

/** Barzakh: a dusk plain between two horizons, a drifting veil of light standing between them. */
function veil(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 62, 46, 11, "silver");
  for (let i = 0; i < 3; i++) scrollCloud(p, ((i * 140 + t * 2) % 470) - 60, [30, 52, 22][i]!, [0.9, 0.75, 0.6][i]!);
  p.layer = Layer.far;
  for (let x = 0; x < 150; x++) p.rect(x, Math.round(82 + 8 * Math.sin(x * 0.05) + 5 * Math.sin(x * 0.13)), 1, 40, "far", 1);
  for (let x = 170; x < 320; x++) p.rect(x, Math.round(100 + 3 * Math.sin(x * 0.04)), 1, 30, "sun", 1);
  p.rect(170, 101, 150, 1, "gold", 2);
  p.light(250, 100, 90, "gold", 0.8);
  p.layer = Layer.mid;
  p.rect(0, 108, 320, 24, "stone", 1);
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "stone", 0);
  for (let y = 132, s = 2; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "stone", 3);
  p.poly([[156, 131], [164, 131], [214, 180], [106, 180]], "path", 1);
  for (let k = 0; k < 30; k++) {
    const d = hash(k);
    p.ell(hash(k + 20) * 320, 134 + d * 42, 2 + d * 3, 1 + d * 1.5, "stone", "sph");
  }
  p.layer = Layer.weather;
  p.with({ density: 0.5, noEdge: true }, () => {
    for (let pass = 0; pass < 2; pass++) {
      for (let y = 10; y < 150; y++) {
        const x = 160 + Math.sin(y * 0.11 + t * 0.9 + pass * 2) * 7 + Math.sin(y * 0.04 - t * 0.5) * 4;
        p.rect(x - 8 + pass * 3, y, 14, 1, "cloud", 2);
      }
    }
  });
  p.light(160, 80, 60, "pearl", 0.6);
  mist(p, t, 0.18, 150, 4);
}

/** Valhalla: a long timber hall under a rainbow bridge, gold shields along the eaves, the hearth glowing in the door. */
function meadHall(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 270, 34, 9, "sun");
  p.with({ density: 0.5, noEdge: true }, () => {
    const bands: Material[] = ["red", "gold", "leaf2", "blue", "pink"];
    bands.forEach((m, i) => p.ring(160, 190, 150 - i * 3, m, 2, Math.PI, Math.PI * 2));
  });
  for (let i = 0; i < 3; i++) scrollCloud(p, ((i * 150 + t * 2) % 470) - 60, [28, 46, 20][i]!, [0.9, 0.8, 0.7][i]!);
  flock(p, t, 44, 3, "crow");
  p.layer = Layer.far;
  for (const [x, h] of [[30, 38], [90, 50], [220, 46], [290, 36]] as const) {
    p.poly([[x - 36, 108], [x, 108 - h], [x + 36, 108]], "far", "cyl");
    p.poly([[x - 12, 108 - h * 0.65], [x, 108 - h], [x + 12, 108 - h * 0.65]], "cloud", 1);
  }
  p.layer = Layer.mid;
  p.rect(36, 94, 248, 38, "wood", "box");
  for (let x = 38; x < 284; x += 5) p.rect(x, 96, 1, 34, "wood", 3);
  p.poly([[26, 96], [294, 96], [262, 66], [58, 66]], "wood", "cyl");
  for (let y = 70; y < 96; y += 3) p.rect(58 - (y - 66) * 1.1 + 4, y, 204 + (y - 66) * 2.2 - 8, 1, "wood", 3);
  for (const [x, f] of [[58, 1], [262, -1]] as const) {
    p.line(x, 66, x + f * 6, 54, "gold", 2);
    p.line(x + f * 6, 66, x, 54, "gold", 1);
    p.dot(x + f * 7, 53, "gold", 2);
  }
  for (let x = 44; x < 284; x += 12) {
    p.ell(x, 99, 4.5, 4.5, "gold", "sph");
    p.dot(x, 99, "silver", 2);
  }
  p.rect(144, 104, 32, 28, "wood", 1);
  p.rect(148, 108, 24, 24, "lamp", 1);
  p.rect(158, 108, 2, 24, "wood", 1);
  p.light(160, 120, 60, "lamp", 1);
  for (const x of [36, 142, 176, 280]) p.rect(x, 94, 4, 38, "trunk", "cyl");
  smoke(p, 160, 66, 5, t, 30, "stone");
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "leaf2", 0);
  for (let k = 0; k < 90; k++) {
    const gx = hash(k) * 318;
    const gy = 133 + hash(k + 40) * 44;
    p.line(gx, gy, gx - 1, gy - 3, "leaf2", 2);
    p.line(gx + 1, gy, gx + 2, gy - 3, "leaf", 1);
  }
  p.poly([[148, 131], [172, 131], [236, 180], [84, 180]], "path", 1);
  for (const x of [50, 270]) {
    p.rect(x - 1, 150, 3, 20, "wood", 1);
    p.rect(x - 5, 146, 11, 4, "stone", "box");
    for (let k = 0; k < 5; k++) p.line(x - 3 + k * 1.5, 146, x - 3 + k * 1.5 + Math.sin(t * 6 + k) , 146 - 5 - hash(k + Math.floor(t * 8)) * 6, "fire", k % 2 ? 1 : 2);
    p.light(x, 144, 30, "fire", 0.8);
  }
  mist(p, t, 0.14, 156, 4);
}

/** Hel: a dark river under glacier peaks, a golden bridge to the shut gate of Helheim, ice floes and cold mist. */
function helGate(p: Paint, t: number) {
  p.layer = Layer.sky;
  for (let i = 0; i < 4; i++) scrollCloud(p, ((i * 120 + t * 2) % 450) - 50, [30, 46, 22, 58][i]!, [1, 0.8, 0.7, 0.9][i]!);
  p.layer = Layer.far;
  for (const [x, h] of [[24, 46], [90, 62], [210, 66], [286, 48]] as const) {
    p.poly([[x - 44, 106], [x, 106 - h], [x + 44, 106]], "silver", "cyl");
    p.poly([[x - 16, 106 - h * 0.65], [x, 106 - h], [x + 14, 106 - h * 0.7]], "cloud", 2);
  }
  p.layer = Layer.mid;
  p.rect(0, 106, 320, 26, "water", 1);
  p.with({ noEdge: true }, () => {
    for (let y = 108; y < 130; y += 2) {
      const off = Math.floor(t * (3 + (y % 4) * 2));
      for (let x = 0; x < 330; x += 17) if (hash(x + y * 29) < 0.4) p.rect(((x + off) % 340) - 6, y, 3 + ((y - 106) >> 2), 1, "pearl", 0);
    }
  });
  for (let k = 0; k < 4; k++) {
    const x = ((k * 90 + t * 3) % 380) - 30;
    p.poly([[x - 12, 122 + k], [x + 12, 122 + k], [x + 7, 127 + k], [x - 8, 127 + k]], "cloud", "cyl");
  }
  for (const x of [128, 182]) p.rect(x, 54, 10, 58, "stone", "cyl");
  p.rect(122, 50, 76, 7, "stone", "box");
  for (const x of [133, 187]) {
    p.line(x, 50, x - 5, 38, "cloud", 2);
    p.line(x, 50, x + 5, 38, "cloud", 1);
  }
  p.rect(138, 62, 44, 50, "hair", 1);
  for (let x = 142; x < 180; x += 6) p.rect(x, 62, 1, 50, "silver", 0);
  p.rect(138, 84, 44, 2, "silver", 0);
  p.poly([[150, 112], [170, 112], [190, 131], [130, 131]], "gold", "cyl");
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "cloud", 0);
  for (let y = 132, s = 2; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "silver", 3);
  for (let k = 0; k < 14; k++) {
    const x = 10 + k * 24 + hash(k) * 10;
    const h = 6 + hash(k + 4) * 14;
    p.poly([[x - 3, 150 + (k % 3) * 8], [x + 3, 150 + (k % 3) * 8], [x, 150 + (k % 3) * 8 - h]], "pearl", 1);
  }
  p.poly([[150, 131], [170, 131], [226, 180], [96, 180]], "stone", 2);
  mist(p, t, 0.3, 138, 8);
}

/** The heavens of the Hindu Cosmology: curved temple spires on clouds, a lotus pond. The halo of Brahmaloka and the
 *  floating lamps of Pitrloka are variants. */
function spires(p: Paint, t: number, variant: "plain" | "halo" | "lamps") {
  p.layer = Layer.sky;
  orb(p, 160, 40, 13, "sun");
  if (variant === "halo") {
    p.ring(160, 52, 44, "gold", 2);
    p.with({ density: 0.4, noEdge: true }, () => {
      for (let k = 0; k < 24; k++) {
        const a = (k / 24) * Math.PI * 2 + t * 0.1;
        p.line(160 + Math.cos(a) * 48, 52 + Math.sin(a) * 48, 160 + Math.cos(a) * 76, 52 + Math.sin(a) * 76, "gold", 2);
      }
    });
    p.light(160, 52, 100, "gold", 0.8);
  }
  for (let i = 0; i < 4; i++) scrollCloud(p, ((i * 110 + t * 2) % 450) - 50, [22, 36, 16, 50][i]!, [1.1, 0.9, 0.7, 1][i]!);
  flock(p, t, 52, 3, "stork");
  p.layer = Layer.far;
  for (const [x, h, w] of [[30, 38, 11], [96, 52, 14], [226, 54, 14], [292, 40, 11]] as const) shikhara(p, x, 108, h, w, "cloud");
  for (let k = 0; k < 6; k++) scrollCloud(p, k * 64 - 8, 106 + (k % 2) * 3, 1.6);
  p.layer = Layer.mid;
  shikhara(p, 160, 120, 74, 22, "gold");
  p.light(160, 114, 44, "gold", 0.6);
  p.rect(130, 118, 60, 14, "cloud", "box");
  for (const x of [134, 150, 168, 184]) p.rect(x, 120, 3, 12, "gold", "cyl");
  for (let k = 0; k < 7; k++) scrollCloud(p, k * 52 - 6, 126 + (k % 3) * 2, 1.3);
  p.layer = Layer.back;
  p.rect(0, 132, 320, 48, "cloud", "box");
  for (let y = 134, s = 3; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "gold", 1);
  p.ell(160, 156, 124, 18, "water", 1);
  p.with({ density: 0.55, noEdge: true }, () => p.ell(160, 156, 118, 15, "pearl", 1));
  p.ell(160, 156, 128, 20, "gold", 1, "top");
  for (const [lx, ly] of [[100, 154], [136, 162], [188, 156], [222, 164], [70, 164], [252, 156]] as const) {
    p.ell(lx, ly, 6, 2, "leaf2", "sph");
    p.poly([[lx - 3, ly - 1], [lx + 3, ly - 1], [lx, ly - 7]], "pink", "cyl");
    p.dot(lx, ly - 3, "gold", 2);
  }
  if (variant === "lamps") {
    p.with({ noEdge: true }, () => {
      for (let k = 0; k < 10; k++) {
        const x = 52 + ((k * 27 + t * 4) % 220);
        const y = 150 + (k % 4) * 5 + Math.sin(t + k) * 0.8;
        p.ell(x, y, 2, 1.2, "lamp", 2);
        p.light(x, y, 9, "lamp", 0.6);
      }
    });
  }
  for (const x of [8, 304]) pillar(p, x, 8, 24, 160, "cloud", "gold");
  mist(p, t, 0.16, 160, 4);
}

/** Yamapuri: the walled city of Yama behind the river Vaitarani, its gate tower torch-lit, a ferry crossing slowly. */
function riverCity(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 250, 40, 10, "silver");
  for (let i = 0; i < 3; i++) scrollCloud(p, ((i * 140 + t * 2.5) % 470) - 60, [30, 50, 22][i]!, [0.9, 0.75, 0.6][i]!);
  p.layer = Layer.far;
  farHills(p, 70, 8);
  p.layer = Layer.mid;
  p.rect(14, 80, 292, 28, "stone", "box");
  for (let x = 14; x < 306; x += 8) p.rect(x, 76, 4, 4, "stone", "box");
  for (let x = 20; x < 300; x += 14) p.rect(x, 86, 1, 20, "stone", 3);
  for (const x of [14, 296]) {
    p.rect(x - 6, 62, 18, 46, "stone", "cyl");
    p.poly([[x - 8, 62], [x + 14, 62], [x + 3, 50]], "roof", "cyl");
  }
  for (let i = 0; i < 4; i++) {
    const half = 30 - i * 6;
    p.rect(160 - half, 78 - i * 12, half * 2, 12, "stone", "box");
    p.rect(160 - half, 78 - i * 12, half * 2, 2, "red", 1);
  }
  p.ell(160, 30, 3, 3, "gold", "sph");
  p.poly([[148, 108], [148, 92], [160, 82], [172, 92], [172, 108]], "lamp", 1);
  p.light(160, 98, 50, "lamp", 0.8);
  for (const x of [128, 192]) {
    p.rect(x - 1, 96, 3, 12, "wood", 1);
    for (let k = 0; k < 4; k++) p.line(x, 96, x + Math.sin(t * 6 + k) * 1.5, 90 - hash(k + Math.floor(t * 8)) * 4, "fire", k % 2 ? 1 : 2);
    p.light(x, 94, 18, "fire", 0.7);
  }
  p.rect(0, 108, 320, 24, "water", 1);
  p.with({ noEdge: true }, () => {
    for (let y = 109; y < 130; y += 2) {
      const off = Math.floor(t * (4 + (y % 5) * 2));
      for (let x = 0; x < 330; x += 13) if (hash(x + y * 31) < 0.45) p.rect(((x + off) % 340) - 6, y, 3 + ((y - 108) >> 2), 1, "pearl", 1);
    }
  });
  const bx = 40 + ((t * 5) % 230);
  p.poly([[bx - 14, 119], [bx + 14, 119], [bx + 9, 125], [bx - 9, 125]], "wood", "cyl");
  person(p, bx, 121, { h: 11, ghost: true, top: "soul", bottom: "soul", skin: "soul", hairColour: "soul" });
  floor(p, "stone", "stone", 0, 30);
  p.layer = Layer.back;
  for (let k = 0; k < 8; k++) p.rect(60 - k * 2 + 40, 132 + k * 6, 120 + k * 4 + 80, 5, "stone", k % 2 ? 1 : 2);
  mist(p, t, 0.16, 142, 4);
}

/** Pretaloka: a dry grey waste of cracked earth, dead trees, empty bowls and gaunt figures under a pale sun. */
function waste(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 90, 54, 12, "silver");
  p.with({ density: 0.3, noEdge: true }, () => {
    for (let i = 0; i < 5; i++) p.ell(((i * 90 + t * 3) % 440) - 60, 30 + (i % 3) * 16, 50, 6, "stone", 0);
  });
  p.layer = Layer.far;
  for (const [x, w, h] of [[40, 40, 30], [130, 50, 22], [230, 44, 34], [300, 36, 24]] as const) {
    p.poly([[x - w, 106], [x - w * 0.6, 106 - h], [x + w * 0.6, 106 - h], [x + w, 106]], "far", "cyl");
  }
  p.layer = Layer.mid;
  p.rect(0, 104, 320, 28, "ground", 1);
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "stone", 1);
  for (let y = 132, s = 2; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "stone", 3);
  for (let k = 0; k < 16; k++) {
    let cx = 20 + hash(k) * 280;
    let cy = 133 + hash(k + 30) * 10;
    for (let s = 0; s < 8; s++) {
      const nx = cx + (hash(k * 9 + s) - 0.5) * 18 * (1 + (cy - 131) / 40);
      const ny = cy + 4 + hash(k * 5 + s) * 6;
      p.line(cx, cy, nx, ny, "silver", 0);
      cx = nx;
      cy = ny;
    }
  }
  for (const [x, y, s] of [[44, 150, 36], [270, 146, 30], [180, 138, 22]] as const) {
    p.line(x, y, x, y - s, "silver", 0);
    p.line(x, y - s * 0.6, x - s * 0.4, y - s * 0.95, "silver", 0);
    p.line(x, y - s * 0.4, x + s * 0.4, y - s * 0.8, "silver", 0);
  }
  for (const x of [96, 236, 150]) p.ell(x, 164 + (x % 3) * 4, 5, 2.2, "silver", "sph");
  p.layer = Layer.actors;
  for (let k = 0; k < 4; k++) {
    const x = 70 + k * 62 + Math.sin(t * 0.6 + k) * 3;
    person(p, x, 134 + (k % 2) * 3, { h: 24, ghost: true, top: "soul", bottom: "soul", skin: "soul", hairColour: "soul" });
  }
  p.layer = Layer.weather;
  p.with({ noEdge: true, density: 0.5 }, () => {
    for (let k = 0; k < 60; k++) p.dot(((hash(k) * 340 + t * (10 + hash(k + 4) * 14)) % 340) - 10, 110 + hash(k + 9) * 66, "stone", 2);
  });
}

/** Patala: a jewelled underground hall, its columns studded with gems, crystals glowing under a stalactite roof. */
function jewelHalls(p: Paint, t: number) {
  const gem: Material[] = ["red", "blue", "green", "gold", "pink"];
  p.layer = Layer.sky;
  p.rect(0, 0, 320, 40, "stone", 0);
  p.layer = Layer.far;
  for (let k = 0; k < 6; k++) {
    const x = 20 + k * 56;
    p.rect(x, 50, 10, 70, "stone", "cyl");
    p.poly([[x - 10, 120], [x - 10, 82], [x + 5, 64], [x + 20, 82], [x + 20, 120]], "stone", 0);
    for (let g = 0; g < 4; g++) p.dot(x + 2 + (g % 2) * 5, 56 + g * 14, gem[(k + g) % 5]!, 2);
  }
  p.layer = Layer.mid;
  for (let k = 0; k < 4; k++) {
    const x = 60 + k * 66;
    pillar(p, x, 14, 20, 132, "stone", "gold");
    for (let g = 0; g < 7; g++) {
      const m = gem[(k + g) % 5]!;
      p.ell(x + 7, 34 + g * 14, 3.5, 3.5, m, "sph");
      p.light(x + 7, 34 + g * 14, 12, m, 0.4);
    }
  }
  for (let k = 0; k < 40; k++) {
    const x = hash(k) * 320;
    const h = 6 + hash(k + 8) * 22;
    p.poly([[x - 4, 0], [x + 4, 0], [x, h]], "stone", "cyl");
  }
  for (let k = 0; k < 8; k++) {
    const x = 20 + k * 40;
    p.line(x, 18, x, 32, "gold", 1);
    const m = gem[k % 5]!;
    p.ell(x, 36 + Math.sin(t * 1.5 + k) * 0.8, 3, 4, m, "sph");
    p.light(x, 36, 24, m, 0.6);
  }
  const hx = 262;
  for (let k = 0; k < 5; k++) {
    const a = -Math.PI * 0.9 + k * Math.PI * 0.2;
    p.ell(hx + Math.cos(a) * 16, 112 + Math.sin(a) * 14, 3, 5, "green", "sph");
    p.dot(hx + Math.cos(a) * 16, 111 + Math.sin(a) * 14, "gold", 2);
  }
  p.rect(hx - 4, 112, 8, 20, "green", "cyl");
  floor(p, "stone", "gold", 0, 34);
  p.layer = Layer.back;
  for (const [x, y, m] of [[40, 160, 0], [286, 168, 1]] as const) {
    for (let k = -2; k <= 2; k++) {
      p.poly([[x + k * 4 - 3, y], [x + k * 4 + 3, y], [x + k * 4, y - 10 + Math.abs(k) * 2]], gem[(m + k + 5) % 5]!, "cyl");
    }
    p.light(x, y - 4, 28, gem[m]!, 0.7);
  }
  mist(p, t, 0.12, 150, 4);
}

/** A vermilion torii: two posts, the tie beam (nuki) and the upswept top beam (kasagi). */
function torii(p: Paint, cx: number, base: number, w: number, h: number) {
  const post = Math.max(1, Math.round(w * 0.09));
  for (const x of [cx - w * 0.36, cx + w * 0.36 - post]) p.rect(x, base - h, post, h, "red", "cyl");
  p.rect(cx - w * 0.44, base - h * 0.78, w * 0.88, Math.max(1, h * 0.06), "red", "box");
  p.poly([[cx - w * 0.56, base - h - 1], [cx + w * 0.56, base - h - 1], [cx + w * 0.5, base - h + h * 0.1], [cx - w * 0.5, base - h + h * 0.1]], "red", "box");
  p.rect(cx - w * 0.54, base - h - 2, w * 1.08, Math.max(1, h * 0.05), "ink", 1);
  p.rect(cx - post / 2, base - h * 0.95, post, h * 0.17, "red", 1);
}

/** A tall cryptomeria, a dark cone of tiers. */
function cedar(p: Paint, x: number, ground: number, h: number) {
  p.rect(x - 1, ground - h * 0.25, 2, h * 0.25, "trunk", "cyl");
  for (let k = 0; k < 4; k++) {
    const y = ground - h * 0.2 - k * h * 0.2;
    const half = h * (0.24 - k * 0.045);
    p.poly([[x - half, y], [x + half, y], [x, y - h * 0.34]], "leaf2", "cyl");
  }
}

/** Tokoyo: the eternal land beyond the sea, an island of pines under a low gold sun, a torii standing in the calm
 *  water and the light laid across it. */
function farShore(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 160, 80, 14, "sun");
  p.light(160, 80, 120, "gold", 0.8);
  for (let i = 0; i < 4; i++) scrollCloud(p, ((i * 120 + t * 2) % 450) - 50, [26, 44, 18, 56][i]!, [1, 0.8, 0.7, 0.9][i]!);
  flock(p, t, 50, 3, "stork");
  p.layer = Layer.far;
  p.ell(160, 98, 70, 9, "far", "cyl", "top");
  for (const [x, h] of [[118, 16], [140, 22], [162, 26], [184, 20], [204, 14]] as const) cedar(p, x, 96, h);
  p.layer = Layer.mid;
  p.rect(0, 98, 320, 34, "water", 1);
  p.with({ noEdge: true }, () => {
    for (let y = 100; y < 132; y += 2) {
      const off = Math.floor(t * (2 + (y % 3)));
      for (let x = 0; x < 330; x += 15) if (hash(x + y * 23) < 0.35) p.rect(((x + off) % 340) - 6, y, 3 + ((y - 98) >> 2), 1, "pearl", 1);
    }
    for (let y = 100; y < 132; y += 2) p.rect(160 - (y - 96) * 0.5, y, y - 96, 1, "gold", 2);
  });
  torii(p, 160, 128, 56, 40);
  p.layer = Layer.back;
  p.rect(0, 132, 320, 48, "path", 1);
  for (let y = 134, s = 3; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "path", 2);
  for (let k = 0; k < 40; k++) p.ell(hash(k) * 320, 140 + hash(k + 17) * 38, 1.5 + hash(k + 5) * 2, 1, "pearl", "sph");
  p.with({ noEdge: true }, () => {
    for (let x = 0; x < 320; x++) p.dot(x, 132 + Math.round(1.5 * Math.sin(x * 0.1 + t * 1.5)), "pearl", 2);
  });
  mist(p, t, 0.14, 108, 5);
}

/** The ancestral mountain: a wooded peak where the dead become kami, a stair of torii climbing to a shrine roof, stone
 *  lanterns at its foot. */
function toriiMountain(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 252, 34, 10, "sun");
  for (let i = 0; i < 3; i++) scrollCloud(p, ((i * 140 + t * 2) % 470) - 60, [30, 50, 22][i]!, [0.9, 0.75, 0.6][i]!);
  flock(p, t, 46, 3, "stork");
  p.layer = Layer.far;
  farHills(p, 86, 8);
  p.layer = Layer.mid;
  p.poly([[10, 132], [160, 34], [310, 132]], "leaf", "cyl");
  for (let k = 0; k < 26; k++) {
    const u = hash(k + 3);
    const side = k % 2 ? 1 : -1;
    const y = 56 + u * 72;
    const spread = (y - 34) * 1.5;
    const x = 160 + side * (14 + hash(k) * Math.max(0, spread - 20));
    cedar(p, x, y, 10 + u * 12);
  }
  for (let k = 0; k < 9; k++) {
    const d = k / 8;
    const y = 130 - d * 82;
    const x = 160 + Math.sin(d * 5) * 16 * (1 - d);
    torii(p, x, y, 26 * (1 - d * 0.7), 18 * (1 - d * 0.7));
  }
  roof(p, 148, 172, 44, 34, "roof", 5);
  p.rect(152, 44, 16, 6, "wood", "box");
  p.light(160, 42, 40, "gold", 0.7);
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "stone", 1);
  for (let y = 132, s = 2; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "stone", 3);
  p.poly([[148, 131], [172, 131], [226, 180], [94, 180]], "path", 1);
  for (const x of [112, 208]) {
    p.rect(x - 3, 146, 6, 16, "stone", "cyl");
    p.rect(x - 6, 140, 12, 6, "stone", "box");
    p.rect(x - 2, 141, 4, 4, "lamp", 2);
    p.light(x, 143, 18, "lamp", 0.6);
    p.poly([[x - 8, 140], [x + 8, 140], [x, 134]], "stone", "cyl");
  }
  cedar(p, 34, 172, 52);
  cedar(p, 288, 174, 48);
  mist(p, t, 0.18, 112, 6);
}

/** Yomi: a dark slope climbing to the mouth of the land of the dead, a great boulder rolled half across it, a peach
 *  tree at the foot of the pass and a cold soul-fire burning by the stone. */
function yomiSlope(p: Paint, t: number) {
  p.layer = Layer.sky;
  p.with({ density: 0.45, noEdge: true }, () => {
    for (let i = 0; i < 6; i++) p.ell(((i * 70 + t * 1.5) % 440) - 60, 22 + (i % 3) * 14, 46, 7, "stone", 0);
  });
  p.layer = Layer.far;
  farHills(p, 70, 12, "stone");
  p.layer = Layer.mid;
  p.poly([[0, 132], [0, 100], [120, 76], [250, 56], [320, 52], [320, 132]], "stone", "cyl");
  p.ell(240, 80, 30, 26, "ink", 0);
  p.ell(218, 86, 26, 24, "stone", "sph");
  for (let k = 0; k < 6; k++) p.line(200 + k * 6, 74 + hash(k) * 8, 204 + k * 6, 94 + hash(k + 4) * 6, "stone", 3);
  for (let k = 0; k < 40; k++) p.rect(hash(k) * 300, 90 + hash(k + 8) * 40, 3 + hash(k + 3) * 6, 1, "stone", 3);
  const fx = 270;
  p.rect(fx - 1, 92, 2, 14, "wood", 1);
  for (let k = 0; k < 4; k++) p.line(fx, 92, fx + Math.sin(t * 6 + k) * 1.5, 86 - hash(k + Math.floor(t * 8)) * 4, "soul", k % 2 ? 1 : 2);
  p.light(fx, 90, 26, "soul", 0.7);
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "ground", 0);
  for (let y = 132, s = 2; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "ground", 3);
  p.poly([[150, 131], [176, 131], [232, 180], [96, 180]], "path", 0);
  tree(p, 70, 162, 34, "spring", 33);
  for (const [x, y] of [[62, 170], [80, 174], [92, 168]] as const) p.ell(x, y, 2, 2, "pink", "sph");
  p.layer = Layer.actors;
  for (let k = 0; k < 3; k++) {
    const ph = (t * 0.04 + k / 3) % 1;
    person(p, 130 + ph * 70, 128 - ph * 28, { h: 16 - ph * 5, ghost: true, top: "soul", bottom: "soul", skin: "soul", hairColour: "soul" });
  }
  mist(p, t, 0.28, 140, 8, "stone");
}

/** The wandering dead whom no one tends: a dusk marsh of reeds where pale soul-fires drift and souls walk without a
 *  road. */
function wisps(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 70, 44, 10, "moon");
  for (let i = 0; i < 3; i++) scrollCloud(p, ((i * 140 + t * 2) % 470) - 60, [30, 52, 22][i]!, [0.9, 0.75, 0.6][i]!);
  p.layer = Layer.far;
  farHills(p, 84, 6);
  p.layer = Layer.mid;
  p.rect(0, 102, 320, 30, "water", 0);
  p.with({ noEdge: true }, () => {
    for (let y = 104; y < 132; y += 3) for (let x = 0; x < 330; x += 19) if (hash(x + y * 17) < 0.3) p.rect(x, y, 4, 1, "silver", 1);
  });
  for (let k = 0; k < 6; k++) p.ell(20 + k * 56 + hash(k) * 20, 112 + (k % 2) * 8, 22, 4, "leaf2", "sph");
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "field", 0);
  for (let y = 132, s = 2; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "field", 3);
  for (let k = 0; k < 120; k++) {
    const gx = hash(k) * 318;
    const gy = 134 + hash(k + 40) * 44;
    const h = 6 + hash(k + 9) * 10;
    const sway = Math.sin(t + k) * 1.2;
    p.line(gx, gy, gx + sway, gy - h, "leaf2", k % 3 ? 1 : 2);
    if (k % 5 === 0) p.ell(gx + sway, gy - h - 1, 1, 2, "thatch", "sph");
  }
  p.layer = Layer.actors;
  for (let k = 0; k < 4; k++) {
    const x = 50 + ((t * 3 + k * 80) % 240);
    person(p, x, 130 + (k % 2) * 5, { h: 12, ghost: true, top: "soul", bottom: "soul", skin: "soul", hairColour: "soul" });
  }
  p.layer = Layer.weather;
  p.with({ noEdge: true }, () => {
    for (let k = 0; k < 9; k++) {
      const x = 30 + hash(k) * 260 + Math.sin(t * 0.7 + k) * 10;
      const y = 70 + hash(k + 5) * 60 + Math.sin(t * 1.3 + k * 2) * 4;
      p.ell(x, y, 2.5, 3, "soul", 2);
      for (let s = 1; s < 6; s++) p.dot(x - Math.sin(t + k) * s * 0.6, y + 2 + s, "soul", s < 3 ? 2 : 1);
      p.light(x, y, 16, "soul", 0.6);
    }
  });
  mist(p, t, 0.24, 138, 7);
}
