import { bayer, hash, Layer, type Paint } from "../paint";
import { flock, person, stork, type Body } from "./figures";
import { letter } from "./lettering";
import { lantern, orb, roof, scrollCloud, smoke, sword, tree } from "./ornament";

/** The Afterlife backdrops by Realm family: the courts of the shadow Realms (Thập Điện, Nại Hà, Mạnh Bà), the
 *  blade mountain and fire river of the torment Realms, and the cloud palaces of the blessed ones. */

export type RealmFamily = "shadow" | "torment" | "blessed";

const families: Readonly<Record<string, RealmFamily>> = {
  ten_courts: "shadow", homeward_terrace: "shadow", wrongly_dead: "shadow", animal: "shadow",
  hungry_ghosts: "torment", asura: "torment", jahannam: "torment", naraka: "torment",
  heaven: "blessed", ancestors: "blessed", pure_land: "blessed", paradise: "blessed", jannah: "blessed",
  valhalla: "blessed", gan_eden: "blessed", pitrloka: "blessed", svarga: "blessed", brahmaloka: "blessed",
  purgatory: "shadow", limbo: "shadow", toll_houses: "shadow", barzakh: "shadow", hel: "shadow", gehinnom: "shadow",
  sheol: "shadow", yamapuri: "shadow", pretaloka: "shadow", patala: "shadow",
  yomi: "shadow", lost_spirits: "shadow", tokoyo: "blessed", ancestral_mountain: "blessed",
  shadow: "shadow", torment: "torment", blessed: "blessed",
};

export function realmFamily(realm?: string): RealmFamily | undefined {
  if (!realm) return undefined;
  if (/^(hell|circle)_\d+$/.test(realm)) return "torment";
  return Object.hasOwn(families, realm) ? families[realm] : undefined;
}

function hallsFar(p: Paint, material: "stone" | "gold") {
  for (const [cx, base, sc] of [[50, 100, 0.8], [160, 94, 1.1], [272, 100, 0.85]] as const) {
    p.rect(cx - 26 * sc, base, 52 * sc, 106 - base, material, "box");
    for (let k = -2; k <= 2; k++) {
      p.rect(cx + k * 10 * sc, base + 1, 1, 105 - base, material, 3);
      if (k < 2) p.rect(cx + k * 10 * sc + 3, base + 2, 3, 3, "lamp", hash(cx + k) < 0.6 ? 1 : 0);
    }
    for (let k = 0; k < 3; k++) {
      const y = base - k * 12 * sc;
      const half = (32 - k * 8) * sc;
      roof(p, cx - half, cx + half, y, y - 7 * sc, material, 8 * sc);
      if (k < 2) {
        p.rect(cx - half * 0.5, y - 12 * sc, half, 5 * sc, material, "box");
        p.rect(cx - 2, y - 11 * sc, 4, 2, "lamp", 1);
      }
    }
    p.line(cx, base - 31 * sc, cx, base - 40 * sc, "silver", 2);
  }
}

function beamAndPillars(p: Paint, t: number, metal: "silver" | "gold") {
  p.rect(0, 0, 12, 180, "red", "cyl");
  p.rect(308, 0, 12, 180, "red", "cyl");
  for (const y of [24, 156]) for (const x of [0, 308]) p.rect(x, y, 12, 3, "gold", "cyl");
  for (const x of [3, 311]) {
    for (let y = 34; y < 146; y += 7) {
      const k = Math.floor(hash(x + y) * 4);
      p.rect(x + 1, y, 4, 1, metal, 2);
      p.rect(x + 1 + (k & 1) * 3, y + 1, 1, 3, metal, 1);
      p.rect(x + 1, y + 4, 4, 1, metal, 1);
      if (k > 1) p.dot(x + 3, y + 2, metal, 2);
    }
  }
  p.rect(0, 0, 320, 9, "wood", "box");
  for (let x = 0; x < 320; x += 4) p.rect(x, 9, 3, 2, "wood", 0);
  p.rect(118, 1, 84, 13, "hair", "box");
  p.rect(118, 1, 84, 1, metal, 2);
  for (let k = 0; k < 4; k++) {
    const gx = 128 + k * 18;
    for (let s = 0; s < 6; s++) {
      const a = hash(k * 31 + s);
      const b = hash(k * 17 + s * 5);
      if (a < 0.5) p.rect(gx + Math.floor(b * 8), 3 + Math.floor(hash(s + k) * 7), Math.floor(2 + a * 8), 1, metal, 2);
      else p.rect(gx + Math.floor(b * 9), 3 + Math.floor(a * 3), 1, Math.floor(3 + hash(k + s * 2) * 6), metal, 2);
    }
  }
  for (const x of [44, 276]) lantern(p, x, 24, t, 1.6);
}

function guards(p: Paint) {
  for (const [gx, f, ox] of [[90, 1, true], [230, -1, false]] as const) {
    p.shadow(gx, 168, 8, 2);
    const r = person(p, gx, 168, { h: 46, face: f, top: "stone", bottom: "hair", skin: ox ? "trunk" : "wall", belt: "gold" });
    for (let y = r.top + 2; y < r.hip; y += 3) p.rect(gx - r.width / 2 + 1, y, r.width - 2, 1, "stone", 3);
    p.rect(gx - r.width / 2 - 1, r.top, 3, 2, "gold", 1);
    p.rect(gx + r.width / 2 - 2, r.top, 3, 2, "gold", 0);
    // Ngưu Đầu and Mã Diện: an ox's and a horse's head over the man's shoulders, eyes lit like coals
    const hx = gx + f * 0.5;
    const hy = r.hcy;
    if (ox) {
      for (const s of [-1, 1] as const) {
        p.line(hx + s * 3.5, hy - 3, hx + s * 6.5, hy - 5, "cloth3", 2);
        p.line(hx + s * 6.5, hy - 5, hx + s * 7, hy - 8, "cloth3", 2);
        p.ell(hx + s * 4.6, hy - 1.6, 1.6, 0.9, "trunk", 0);
      }
      p.ell(hx, hy, 4.2, 4, "trunk", "sph");
      p.ell(hx + f * 1.6, hy + 2.6, 3, 2.1, "trunk", 2);
      p.fine(hx + f * 0.8, hy + 2.6, "hair", 3);
      p.fine(hx + f * 2.6, hy + 2.6, "hair", 3);
      p.ring(hx + f * 1.7, hy + 4.2, 1.2, "gold", 2, 0, Math.PI);
      p.hair(hx - 3.8, hy - 3.2, hx + 3.8, hy - 3.2, "hair", 1);
    } else {
      p.poly([[hx - f * 1.5, hy - 5], [hx + f * 1.5, hy - 4.5], [hx + f * 4.5, hy + 4], [hx + f * 3.5, hy + 5.5], [hx + f * 0.5, hy + 5],
        [hx - f * 2.5, hy + 1]], "wall", "cyl");
      p.ell(hx + f * 3.6, hy + 4.2, 1.6, 1.4, "wall", 0);
      p.fine(hx + f * 4, hy + 4.4, "hair", 3);
      for (const s of [-1, 0.6]) p.poly([[hx + s * 1.6, hy - 4.5], [hx + s * 1.6 - 0.8, hy - 7.5], [hx + s * 1.6 + 0.8, hy - 4.8]], "wall", 1);
      for (let k = 0; k < 9; k++) p.dot(hx - f * (2.5 + (k % 2) * 0.5), hy - 4 + k * 1.2, "hair", (k % 2) as 0 | 1);
    }
    for (const s of ox ? [-1, 1] : [1]) {
      p.fine(hx + (ox ? s * 2 : f * 0.6), hy - 0.8, "fire", 2);
      p.light(hx + (ox ? s * 2 : f * 0.6), hy - 0.8, 4, "fire", 0.5);
    }
    const sx = gx + f * 10;
    p.line(sx, 172, sx, 108, "wood", 1);
    p.poly([[sx - 2, 110], [sx + 2, 110], [sx, 100]], "silver", 2);
    p.poly([[sx, 112], [sx + f * 6, 108], [sx + f * 6, 116]], "silver", 1);
  }
}

function karmaMirror(p: Paint, x: number, y: number, t: number) {
  p.line(x - 6, 152, x, y + 10, "gold", 1);
  p.line(x + 6, 152, x, y + 10, "gold", 0);
  p.rect(x - 8, 151, 16, 3, "stone", "box");
  p.ell(x, y, 11, 11, "gold", "sph");
  for (let yy = y - 8; yy <= y + 8; yy++) {
    for (let xx = x - 8; xx <= x + 8; xx++) {
      const dx = xx - x;
      const dy = yy - y;
      if (dx * dx + dy * dy > 64) continue;
      const turn = Math.floor((Math.atan2(dy, dx) + t * 0.8 + Math.hypot(dx, dy) * 0.3) / (Math.PI / 3));
      p.dot(xx, yy, "pearl", (((turn % 3) + 3) % 3) as 0 | 1 | 2);
    }
  }
  for (let a = 0; a < 8; a++) p.dot(x + Math.cos(a * 0.785) * 11, y + Math.sin(a * 0.785) * 11, "gold", 2);
  p.light(x, y, 30, "pearl", 0.6);
}

/** Thập Điện by the river Nại Hà: the far halls, the bridge with its queue of Souls, Mạnh Bà's stall, the red
 *  spider lilies on the bank, the polished court floor with its guards, the karma mirror and the incense. */
export function shadowRealm(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 236, 46, 12, "silver");
  for (let i = 0; i < 3; i++) scrollCloud(p, ((i * 140 + t * 2.5) % 470) - 60, [34, 52, 24][i]!, [0.9, 0.75, 0.6][i]!);
  p.layer = Layer.far;
  for (let x = 0; x < 320; x++) p.rect(x, Math.round(72 + 10 * Math.sin(x * 0.04 + 1) + 6 * Math.sin(x * 0.11)), 1, 40, "far", 1);
  hallsFar(p, "stone");
  p.layer = Layer.mid;
  p.rect(0, 104, 320, 26, "water", 1);
  for (let y = 106; y < 130; y += 3) p.rect(0, y, 320, 1, "water", 0);
  p.with({ noEdge: true }, () => {
    for (let y = 105; y < 130; y += 2) {
      const off = Math.floor(t * (4 + (y % 5) * 2));
      for (let x = 0; x < 330; x += 13) if (hash(x + y * 31) < 0.45) p.rect(((x + off) % 340) - 6, y, 3 + ((y - 104) >> 2), 1, "pearl", 1);
    }
  });
  const arch = (x: number) => Math.round(114 - 26 * Math.sin((Math.PI * (x - 30)) / 260));
  for (let x = 30; x <= 290; x++) {
    const y = arch(x);
    p.dot(x, y, "red", 2);
    p.rect(x, y + 1, 1, 3, "red", 1);
    p.dot(x, y + 4, "red", 0);
    if (x % 4 === 0) p.dot(x, y + 2, "red", 3);
    if (x % 8 === 2) {
      p.rect(x, y - 6, 1, 6, "wood", 1);
      p.dot(x, y - 7, "silver", 2);
    }
    p.dot(x, y - 6, "wood", 2);
    p.dot(x, y - 3, "wood", 1);
  }
  for (let k = 0; k < 8; k++) {
    const lx = 46 + k * 32;
    const y = arch(lx) - 6;
    const sway = Math.sin(t * 1.6 + k) * 0.8;
    p.line(lx, y, lx + sway, y + 2, "wood", 0);
    p.ell(lx + sway + 0.5, y + 4.5, 2, 2.6, "lamp", "sph");
    p.light(lx, y + 4, 16, "lamp", 0.6);
  }
  for (let k = 0; k < 6; k++) {
    const bx = 40 + ((t * 5 + k * 44) % 250);
    person(p, bx, arch(bx), { h: 12, ghost: true, top: "soul", bottom: "soul", skin: "soul", hairColour: "soul" });
  }
  p.rect(4, 104, 30, 14, "wood", "box");
  p.poly([[0, 104], [38, 104], [32, 96], [6, 96]], "roof", "cyl");
  p.ell(14, 112, 4, 3, "hair", "sph");
  for (let k = 0; k < 3; k++) p.ell(22 + k * 4, 113, 1.5, 1, "cloth3", 2);
  person(p, 28, 117, { h: 14, top: "cloth2", bottom: "cloth2", hair: "bun", hairColour: "silver", face: -1 });
  p.light(14, 108, 14, "lamp", 0.5);
  for (let k = 0; k < 7; k++) {
    const hx = ((k * 61 + t * 4) % 360) - 20;
    const hy = 117 + (k % 3) * 5;
    p.ell(hx, hy, 3.5, 1.3, "pink", "sph");
    p.dot(hx - 1, hy - 2, "pink", 2);
    p.dot(hx + 1, hy - 2, "pink", 2);
    p.dot(hx, hy - 3, "lamp", 2);
    p.light(hx, hy - 2, 10, "lamp", 0.5);
  }
  p.rect(0, 128, 320, 3, "far", 1);
  for (let k = 0; k < 28; k++) {
    const fx = 6 + k * 11 + hash(k) * 6;
    p.line(fx, 131, fx, 127, "leaf", 1);
    for (let a = 0; a < 6; a++) {
      const an = -Math.PI + (a * Math.PI) / 5;
      p.line(fx, 126, fx + Math.cos(an) * 3, 126 + Math.sin(an) * 2.5, "red", a % 2 ? 1 : 2);
    }
  }
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "stone", 0);
  for (let y = 132, s = 2; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "stone", 3);
  for (let xs = -220; xs < 560; xs += 30) p.line(xs, 180, 160 + (xs - 160) * 0.35, 131, "stone", 3);
  p.with({ noEdge: true }, () => {
    for (const lx of [44, 276]) {
      for (let y = 146; y < 180; y += 2) {
        if (hash(y * 5 + lx) < (y - 146) / 40 + 0.15) continue;
        p.rect(lx - 2 + Math.round(Math.sin(y * 0.7 + t * 2)), y, 4, 1, "lamp", 1);
      }
    }
  });
  p.rect(108, 152, 104, 4, "stone", "box");
  p.rect(114, 148, 92, 4, "stone", "box");
  p.rect(120, 144, 80, 4, "stone", "box");
  for (const x of [100, 220]) {
    p.rect(x, 88, 2, 56, "wood", 0);
    p.rect(x - 1, 86, 4, 2, "gold", 2);
    for (let y = 92; y < 132; y++) {
      const off = Math.round(Math.sin(y * 0.25 - t * 2) * 1.4 * ((y - 92) / 40));
      p.rect(x + 2 + off, y, 7, 1, y === 129 ? "gold" : "red", y === 92 ? 2 : 1);
      if (y > 96 && y < 126 && y % 6 === 0) p.rect(x + 4 + off, y, 3, 2, "silver", 1);
    }
  }
  for (const ix of [124, 196]) {
    p.ell(ix, 142, 5, 3, "gold", "sph");
    p.rect(ix - 4, 144, 1, 3, "gold", 0);
    p.rect(ix + 3, 144, 1, 3, "gold", 0);
  }
  karmaMirror(p, 262, 120, t);
  beamAndPillars(p, t, "silver");
  p.layer = Layer.actors;
  guards(p);
  p.layer = Layer.weather;
  p.with({ density: 0.14, noEdge: true }, () => {
    for (let i = 0; i < 7; i++) p.ell(((i * 70 + t * 6) % 460) - 70, 150 + (i % 3) * 9, 42, 5, "cloud", 2);
  });
  smoke(p, 124, 136, 5, t, 26);
  smoke(p, 196, 136, 5, t + 0.5, 26);
  smoke(p, 14, 106, 4, t, 16);
}

/** The judge's seat of a court, for the Judgment: the throne with Diêm Vương in his crowned hat, holding the
 *  tablet, behind a desk with the ledger, the seal and the brush. */
/** The demon warden of the hells over a man's body: bare-chested and muscled, a tiger-skin loincloth, a wild mane,
 *  two horns curving up, eyes burning and tusks; gold bands on the arms. */
function hellDemon(p: Paint, x: number, r: Body) {
  const { hcy, hr, top, hip } = r;
  // chest and belly
  p.hair(x - 4, top + 5, x - 0.5, top + 6.5, "red", 0);
  p.hair(x + 0.5, top + 6.5, x + 4, top + 5, "red", 0);
  for (let k = 0; k < 3; k++) p.hair(x - 2, top + 9 + k * 2.4, x + 2, top + 9 + k * 2.4, "red", 0);
  p.hair(x, top + 7.5, x, hip - 1, "red", 0);
  // the tiger skin
  for (let k = 0; k < 4; k++) p.hair(x - 5 + k * 3, hip, x - 4 + k * 3, hip + 5, "hair", 1);
  p.poly([[x - 5, hip + 5], [x + 5, hip + 5], [x + 2, hip + 9], [x - 3, hip + 8]], "gold", "cyl");
  for (const s of [-1, 1]) p.rect(x + s * 6.5 - 1, top + 4, 2, 1, "gold", 2);
  // mane, horns, burning eyes and tusks
  p.poly([[x - hr * 1.6, hcy - hr * 1.2], [x + hr * 1.6, hcy - hr * 1.2], [x + hr * 2.2, hcy + hr * 2.2], [x - hr * 2.2, hcy + hr * 2.4]], "hair", 1);
  p.ell(x, hcy, hr * 1.05, hr * 1.3, "red", "sph");
  for (const s of [-1, 1]) {
    p.line(x + s * hr * 0.8, hcy - hr, x + s * hr * 1.8, hcy - hr * 2.4, "cloth3", 2);
    p.line(x + s * hr * 1.8, hcy - hr * 2.4, x + s * hr * 1.5, hcy - hr * 3.4, "cloth3", 1);
    p.fine(x + s * hr * 0.45, hcy - hr * 0.1, "fire", 2);
    p.light(x + s * hr * 0.45, hcy - hr * 0.1, 3, "fire", 0.6);
    p.hair(x + s * hr * 0.15, hcy - hr * 0.55, x + s * hr * 0.85, hcy - hr * 0.35, "hair", 3);
    p.fine(x + s * hr * 0.4, hcy + hr * 0.75, "cloth3", 2);
    p.fine(x + s * hr * 0.4, hcy + hr * 0.95, "cloth3", 2);
  }
  p.hair(x - hr * 0.5, hcy + hr * 0.6, x + hr * 0.5, hcy + hr * 0.6, "hair", 3);
}

export function courtThrone(p: Paint) {
  p.layer = Layer.back;
  p.rect(144, 106, 32, 36, "red", "box");
  p.poly([[141, 107], [179, 107], [174, 99], [160, 95], [146, 99]], "gold", "cyl");
  for (let y = 110; y < 130; y += 4) for (let x = 148; x < 174; x += 4) p.dot(x + ((y >> 2) & 1) * 2, y, "gold", 1);
  p.rect(139, 122, 5, 20, "red", 2);
  p.rect(176, 122, 5, 20, "red", 0);
  yamaKing(p);
  p.rect(130, 136, 60, 3, "wood", "box");
  p.rect(132, 139, 2, 5, "wood", 0);
  p.rect(186, 139, 2, 5, "wood", 0);
  p.rect(140, 133, 14, 3, "cloth3", 2);
  p.rect(164, 132, 6, 4, "red", "box");
  p.rect(176, 130, 3, 6, "stone", 1);
  p.line(177, 130, 176, 125, "hair", 1);
}

/** Diêm Vương on his throne: a broad, seated king in a black court robe edged and embroidered in gold, a jade
 *  belt, wide sleeves, both hands raising the ivory tablet; a dark, stern face with heavy brows, staring eyes and
 *  a long black beard; the flat-topped crown (mũ bình thiên) with strings of beads before and behind. */
function yamaKing(p: Paint) {
  const x = 160;
  // the robe: shoulders, a broad lap, the hem over the dais
  p.poly([[149, 119], [153, 116.5], [157, 116], [163, 116], [167, 116.5], [171, 119], [174, 131], [176, 138], [144, 138], [146, 131]], "cloth2", "cyl");
  for (const s of [-1, 1]) {
    // the wide sleeves, falling to the lap
    p.poly([[x + s * 9, 118], [x + s * 12.5, 121], [x + s * 14.5, 133], [x + s * 9.5, 134], [x + s * 6, 126]], "cloth2", s < 0 ? 2 : 0);
    p.hair(x + s * 12.5, 121, x + s * 14.5, 133, "gold", s < 0 ? 2 : 1);
    p.hair(x + s * 14.5, 133, x + s * 9.5, 134, "gold", 1);
    for (let k = 0; k < 4; k++) p.hair(x + s * (10 + k), 124 + k * 2, x + s * (11 + k), 126 + k * 2, "cloth2", 3);
  }
  // the gold collar, the lapels crossing to the right, the dragon roundel and the jade belt
  p.hair(156.5, 116.5, 161.5, 123, "gold", 2);
  p.hair(163.5, 116.5, 160, 121, "gold", 1);
  p.ring(x, 129.5, 2.6, "gold", 1);
  for (let a = 0; a < 7; a++) p.fine(x + Math.cos(a * 0.9) * 1.4, 129.5 + Math.sin(a * 0.9) * 1.4, "gold", 2);
  p.rect(150, 126, 20, 1, "gold", "cyl");
  for (let k = 151; k < 170; k += 2.5) p.fine(k, 126.5, "pearl", 1);
  p.hair(x, 132, x, 138, "gold", 1);
  // both hands raise the ivory tablet before the chest
  p.ell(158.4, 124.5, 1.1, 1.3, "skin", 0);
  p.ell(161.6, 124.5, 1.1, 1.3, "skin", 0);
  p.poly([[159, 117.5], [161, 117.5], [161.3, 125], [158.7, 125]], "cloth3", "cyl");
  // neck, face and ears
  p.rect(158, 114, 4, 3, "skin", 0);
  const head: [number, number][] = [];
  for (let i = 0; i < 24; i++) {
    const a = (i / 24) * Math.PI * 2;
    const s = Math.sin(a);
    head.push([x + Math.cos(a) * 3.3 * (s > 0 ? 1 - 0.2 * s * s : 1), 111 + s * 4.2]);
  }
  p.poly(head, "trunk", "sph");
  for (const s of [-1, 1]) p.ell(x + s * 3.4, 111.2, 0.8, 1.3, "trunk", 1);
  // heavy brows drawn down, staring eyes, a broad nose
  for (const s of [-1, 1]) {
    p.hair(x + s * 0.6, 109.6, x + s * 2.6, 108.6, "hair", 3);
    p.fine(x + s * 1.6, 110.3, "cloth3", 2);
    p.fine(x + s * 1.6 + 0.5, 110.3, "fire", 2);
  }
  p.fine(x - 0.5, 112, "trunk", 3);
  p.fine(x + 0.5, 112, "trunk", 3);
  // moustache and the long beard down the chest, in strands
  p.hair(x - 2.4, 113.6, x - 0.3, 113, "hair", 1);
  p.hair(x + 0.3, 113, x + 2.4, 113.6, "hair", 1);
  p.poly([[x - 2.6, 113.6], [x + 2.6, 113.6], [x + 1.6, 120], [x, 123], [x - 1.6, 120]], "hair", 1);
  for (const k of [-1.2, 0, 1.2]) p.hair(x + k, 114.5, x + k * 0.6, 121.5, "hair", 2);
  for (const s of [-1, 1]) p.hair(x + s * 3.2, 109, x + s * 3.1, 113, "hair", 1);
  // the crown: a cap, and over it the flat board with its strings of beads
  p.poly([[x - 3.6, 108.4], [x + 3.6, 108.4], [x + 3, 104.5], [x - 3, 104.5]], "hair", "cyl");
  p.hair(x - 3.6, 107.6, x + 3.6, 107.6, "gold", 2);
  p.ell(x, 106.2, 1, 1, "pearl", 1);
  p.poly([[x - 9, 104.5], [x + 9, 104.5], [x + 8.5, 102.8], [x - 8.5, 102.8]], "hair", "box");
  p.hair(x - 9, 102.8, x + 9, 102.8, "gold", 2);
  for (const bx of [-8, -6.5, -5, 5, 6.5, 8]) for (let k = 0; k < 5; k++) p.fine(x + bx, 105.2 + k * 0.9, k % 2 ? "red" : "gold", 2);
}

/** The torment Realms: a blade mountain with Souls climbing it, the river of fire, the stele, the hanging chains and
 *  the boiling cauldron. Deeper levels raise the fire, crowd the blades and darken the slope. */
export function tormentRealm(p: Paint, t: number, depth: number, lettering: boolean) {
  const deep = Math.max(0, Math.min(18, depth));
  p.layer = Layer.sky;
  p.with({ density: 0.35, noEdge: true }, () => {
    for (let i = 0; i < 6; i++) p.ell(((i * 70 + t * 2) % 440) - 60, 24 + (i % 3) * 14, 44, 7, "stone", 0);
  });
  p.layer = Layer.far;
  for (let x = 0; x < 320; x++) {
    const y = Math.round(68 + 14 * Math.sin(x * 0.05 + 2) + 8 * Math.sin(x * 0.13));
    p.rect(x, y, 1, 46, "far", 1);
    if (x % 6 === 0) p.rect(x, y - 4, 1, 4, "far", 2);
  }
  p.layer = Layer.mid;
  const fire = 112 - Math.round(deep * 0.5);
  const top = (x: number) => Math.min(80 + 16 * Math.sin(x * 0.03) + 8 * Math.sin(x * 0.071 + 1), 50 + Math.abs(x - 170) * 0.45);
  for (let x = 0; x < 320; x++) {
    const tp = top(x);
    const slope = top(x + 2) - top(x - 2);
    for (let y = Math.floor(tp); y < fire; y++) p.dot(x, y, "stone", (x * 5 + y * 3) % 17 === 0 ? 3 : slope > 1.2 ? 0 : slope < -1.2 ? 2 : 1);
  }
  for (let k = 0; k < 30 + deep * 2; k++) {
    const bx = Math.round(hash(k) * 318);
    const y0 = Math.round(top(bx) + 5 + hash(k + 5) * (fire - 8 - top(bx)) * 0.8);
    sword(p, bx, y0, Math.round(8 + hash(k + 9) * 10), (hash(k + 3) - 0.5) * 0.3);
  }
  for (let k = 0; k < 4; k++) {
    const sx = 60 + ((t * 0.03 + k * 0.25) % 1) * 100 + k * 30;
    person(p, sx, top(sx) + 2, { h: 9, ghost: true, top: "soul", bottom: "soul", skin: "soul", hairColour: "soul" });
  }
  for (let y = fire; y < 132; y++) {
    for (let x = 0; x < 320; x++) {
      const v = Math.sin(x * 0.09 - t * 1.2 + Math.sin(y * 0.6) * 1.5) + Math.sin(x * 0.023 + y * 0.21 + t * 0.7) + (bayer(x, y) - 0.5) * 0.4;
      p.dot(x, y, "fire", v > 1.1 ? 2 : v > -0.3 ? 1 : 0);
    }
  }
  for (let k = 0; k < 6; k++) {
    const cx = ((k * 67 + t * 7) % 380) - 30;
    const cy = fire + 4 + (k % 3) * 5;
    p.poly([[cx, cy], [cx + 8, cy - 1], [cx + 12, cy + 2], [cx + 5, cy + 3]], "stone", 1);
  }
  for (let x = 20; x < 320; x += 50) p.light(x, 122, 44, "fire", 0.5);
  p.layer = Layer.back;
  p.rect(0, 131, 320, 49, "trunk", 0);
  for (let k = 0; k < 140; k++) p.rect(hash(k) * 320, 132 + hash(k + 50) * 48, 2 + hash(k + 3) * 4, 1, "trunk", hash(k + 9) < 0.6 ? 1 : 2);
  for (const [a, b] of [[84, 170], [268, 176], [110, 150]] as const) {
    let cx: number = a;
    let cy: number = b;
    for (let s = 0; s < 14; s++) {
      const nx = cx + 3 + hash(a + s) * 4;
      const ny = cy + (hash(b + s) - 0.5) * 4;
      p.line(cx, cy, nx, ny, "fire", 1);
      cx = nx;
      cy = ny;
    }
  }
  for (const [bx, by] of [[96, 168], [150, 176], [290, 160]] as const) {
    p.rect(bx, by, 6, 1, "cloth3", 1);
    for (const [dx, dy] of [[-1, -1], [-1, 1], [6, -1], [6, 1]] as const) p.dot(bx + dx, by + dy, "cloth3", 1);
  }
  p.shadow(48, 170, 20, 2);
  p.rect(32, 138, 32, 32, "stone", "box");
  p.poly([[28, 139], [68, 139], [64, 132], [32, 132]], "stone", "cyl");
  p.rect(30, 168, 36, 4, "stone", "box");
  p.rect(35, 142, 26, 23, "stone", 0);
  if (lettering) {
    letter(p, "ĐAO", 41, 146, "gold", 2);
    letter(p, "SƠN", 40, 155, "gold", 2);
  } else for (let y = 146; y < 162; y += 4) p.rect(40, y, 16, 1, "gold", 1);
  for (const [cx, len] of [[24, 64], [300, 58], [130, 40 + deep]] as const) {
    for (let y = 0; y < len; y += 3) p.rect(cx + Math.sin(t * 1.2 + cx) * (y / len) * 3, y, 2, 2, "silver", y % 6 ? 1 : 0);
    p.ring(cx + Math.sin(t * 1.2 + cx) * 3 + 2, len + 3, 3, "silver", 2, -0.3, Math.PI * 1.1);
  }
  const vx = 244;
  for (let k = 0; k < 9; k++) {
    const fh = 4 + hash(k + Math.floor(t * 10) * 3) * 9;
    p.line(vx - 14 + k * 3.5, 172, vx - 14 + k * 3.5, 172 - fh, "fire", k % 2 ? 1 : 2);
  }
  p.rect(vx - 20, 156, 3, 16, "stone", 0);
  p.rect(vx + 17, 156, 3, 16, "stone", 1);
  p.ell(vx, 150, 24, 14, "silver", "sph", "bottom");
  for (let k = -16; k <= 16; k += 8) p.line(vx + k, 152, vx + k * 0.8, 162, "silver", 3);
  p.rect(vx - 24, 148, 48, 3, "silver", 1);
  p.rect(vx - 21, 146, 42, 2, "fire", 2);
  for (let k = 0; k < 3; k++) {
    const hx = vx - 12 + k * 12;
    const bob = Math.sin(t * 2 + k * 2) * 1.2;
    p.ell(hx, 145 + bob, 3, 3, "soul", "sph", "top");
  }
  for (let k = 0; k < 6; k++) {
    const ph = (t * 1.5 + k * 0.37) % 1;
    if (ph < 0.5) p.ell(vx - 17 + k * 7, 145 - ph * 5, 1.4, 1.4, "fire", 2);
  }
  p.light(vx, 146, 54, "fire", 1);
  p.light(vx, 170, 40, "fire", 0.8);
  for (let k = 0; k < Math.min(deep, 18); k++) p.rect(64 - k * 3, 133 + k, 2 * (96 + k * 3), 1, "fire", 0);
  p.layer = Layer.actors;
  p.shadow(186, 172, 10, 2);
  const demon = person(p, 186, 172, { h: 52, face: -1, top: "red", bottom: "red", skin: "red", feet: "red" });
  hellDemon(p, 186, demon);
  p.line(172, 176, 172, 114, "silver", 2);
  p.line(173, 176, 173, 114, "silver", 0);
  p.rect(166, 114, 13, 1, "silver", 2);
  for (const px of [166, 172, 178]) p.poly([[px - 1, 114], [px + 1, 114], [px, px === 172 ? 104 : 107]], "silver", 2);
  p.layer = Layer.weather;
  p.with({ noEdge: true }, () => {
    for (let k = 0; k < 80; k++) {
      const life = (t * 0.32 + hash(k)) % 1;
      p.with({ density: (1 - life) * 0.95 }, () =>
        p.dot(hash(k * 3) * 320 + Math.sin(t * 2 + k) * 5 * life, 178 - life * 175, "fire", life < 0.5 ? 2 : 1));
    }
    p.with({ density: 0.7 }, () => {
      for (let k = 0; k < 40; k++) p.dot(hash(k * 7) * 340 - 10 + Math.sin(t + k) * 6, ((t * 0.08 + hash(k * 11)) % 1) * 180, "cloud", 0);
    });
  });
  smoke(p, vx, 138, 6, t, 36, "stone");
}

/** The blessed Realms: palaces of gold on banks of scroll clouds, cranes, a jade terrace with a peach tree of the
 *  immortals and a lotus pool. */
export function blessedRealm(p: Paint, t: number) {
  p.layer = Layer.sky;
  orb(p, 160, 40, 14, "sun");
  for (let i = 0; i < 4; i++) scrollCloud(p, ((i * 110 + t * 2) % 450) - 50, [22, 36, 16, 50][i]!, [1.1, 0.9, 0.7, 1][i]!);
  flock(p, t, 52, 4, "stork");
  p.layer = Layer.far;
  hallsFar(p, "gold");
  for (let k = 0; k < 6; k++) scrollCloud(p, k * 64 - 8, 104 + (k % 2) * 3, 1.6);
  p.layer = Layer.mid;
  for (let x = 40; x <= 280; x++) {
    const y = Math.round(112 - 18 * Math.sin((Math.PI * (x - 40)) / 240));
    p.rect(x, y, 1, 2, "pearl", (Math.floor(x / 6) % 3) as 0 | 1 | 2);
  }
  for (let k = 0; k < 7; k++) scrollCloud(p, k * 52 - 6, 126 + (k % 3) * 2, 1.3);
  p.layer = Layer.back;
  // the floor sits a tone below the eggshell, so a pale Soul stands out on it
  p.rect(0, 132, 320, 48, "cloth3", 0);
  for (let y = 134, s = 3; y < 180; y += s, s += 1) p.rect(0, y, 320, 1, "gold", 1);
  for (let xs = -200; xs < 540; xs += 34) p.line(xs, 180, 160 + (xs - 160) * 0.35, 132, "gold", 1);
  for (let x = 4; x < 320; x += 10) {
    p.rect(x, 124, 2, 9, "cloth3", "cyl");
    p.dot(x, 123, "gold", 2);
  }
  p.rect(0, 124, 320, 1, "cloth3", 2);
  tree(p, 40, 140, 38, "summer", 11);
  for (let k = 0; k < 9; k++) p.ell(22 + hash(k) * 38, 96 + hash(k + 4) * 26, 2, 2, "pink", "sph");
  p.ell(262, 160, 34, 7, "water", 1);
  p.with({ density: 0.5, noEdge: true }, () => p.ell(262, 160, 30, 5, "pearl", 1));
  for (const [lx, ly] of [[246, 158], [268, 162], [284, 157]] as const) {
    p.ell(lx, ly, 4, 1.6, "leaf2", "sph");
    p.poly([[lx - 2, ly - 1], [lx + 2, ly - 1], [lx, ly - 6]], "pink", "cyl");
  }
  for (const x of [118, 202]) {
    p.ell(x, 146, 5, 3, "gold", "sph");
    smoke(p, x, 138, 4, t + x, 22);
  }
  p.rect(0, 0, 10, 180, "red", "cyl");
  p.rect(310, 0, 10, 180, "red", "cyl");
  for (const x of [0, 310]) for (const y of [20, 150]) p.rect(x, y, 10, 3, "gold", "cyl");
  p.layer = Layer.weather;
  for (let k = 0; k < 2; k++) stork(p, ((t * 9 + k * 160) % 420) - 50, 90 + k * 8, (t * 2 + k * 0.4) % 1);
  p.with({ density: 0.18, noEdge: true }, () => {
    for (let i = 0; i < 6; i++) p.ell(((i * 80 + t * 5) % 460) - 70, 150 + (i % 3) * 10, 46, 5, "cloud", 2);
  });
}
