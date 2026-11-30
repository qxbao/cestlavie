import { hash, type Material, type Paint } from "../paint";

/** Shared lacquer motifs and building parts: scroll clouds, the cracked-eggshell moon, curved tile roofs with their
 *  dragon-tail eaves, jars, trees by season, palms, lanterns and swords. */

export function crackle(p: Paint, x: number, y: number, r: number) {
  for (const [a, b, c, d] of [[-0.5, -0.3, 0.1, 0.2], [0.1, 0.2, 0.55, -0.1], [0.1, 0.2, -0.1, 0.7], [-0.2, -0.6, -0.5, -0.3], [0.55, -0.1, 0.6, 0.4]] as const) {
    p.line(x + r * a, y + r * b, x + r * c, y + r * d, "sun", 3);
  }
}

/** A gold-leaf sun with its rings, or an eggshell moon with cracks and a mother-of-pearl halo. */
export function orb(p: Paint, x: number, y: number, r: number, kind: "sun" | "moon" | "silver") {
  if (kind === "sun") {
    p.ell(x, y, r, r, "gold", "sph");
    p.ring(x, y, r + 3, "gold", 1);
    p.with({ density: 0.4, noEdge: true }, () => p.ring(x, y, r + 6, "gold", 2));
    p.light(x, y, r * 4, "gold", 0.6);
    return;
  }
  p.ell(x, y, r, r, "sun", "sph");
  crackle(p, x, y, r);
  p.with({ density: 0.45, noEdge: true }, () => p.ring(x, y, r + 3, "pearl", 1));
  if (kind === "silver") p.with({ density: 0.25, noEdge: true }, () => p.ring(x, y, r + 6, "pearl", 1));
  p.light(x, y, r * 3, "sun", 0.5);
}

/** The curling cloud of lacquer and woodblock art: a long body with three spiralled heads. */
export function scrollCloud(p: Paint, x: number, y: number, s: number, material: Material = "cloud") {
  p.ell(x, y, 15 * s, 3.4 * s, material, "sph");
  for (const [cx, cy, r] of [[-9, -2.5, 4], [-1, -4.5, 5.2], [8, -3, 4.3]] as const) {
    p.ell(x + cx * s, y + cy * s, r * s, r * s, material, "sph");
    for (let a = 0; a < 10; a += 0.35) {
      const rr = r * s * 0.8 * (1 - a / 10);
      p.dot(x + cx * s + Math.cos(a + 1) * rr, y + cy * s + Math.sin(a + 1) * rr * 0.9, material, 3);
    }
  }
}

/** A tile roof between eaves x0..x1 at `bottom` and its ridge at `top`, with upturned corners. */
export function roof(p: Paint, x0: number, x1: number, bottom: number, top: number, material: Material, inset = 10) {
  p.poly([[x0, bottom], [x1, bottom], [x1 - inset, top], [x0 + inset, top]], material, "cyl");
  p.poly([[x0 - 4, bottom - 4], [x0 + 3, bottom], [x0 - 1, bottom + 1]], material, 2);
  p.poly([[x1 + 4, bottom - 4], [x1 - 3, bottom], [x1 + 1, bottom + 1]], material, 0);
  for (let y = bottom - 2; y > top + 1; y -= 2) {
    const f = (bottom - y) / (bottom - top);
    const l = x0 + inset * f;
    const r = x1 - inset * f;
    p.rect(l, y, r - l, 1, material, 3);
    for (let x = Math.ceil(l) + ((y >> 1) & 1) * 2; x < r; x += 4) p.dot(x, y + 1, material, 3);
  }
  p.rect(x0 + inset - 3, top - 2, x1 - x0 - 2 * inset + 6, 2, material, 3);
}

/** The gilded dragon-tail curl at the end of a ridge. */
export function dragonTail(p: Paint, x: number, y: number, f: 1 | -1) {
  p.dot(x, y, "gold", 2);
  p.dot(x + f, y - 1, "gold", 2);
  p.dot(x + f * 2, y - 2, "gold", 1);
  p.dot(x + f, y - 3, "gold", 1);
  p.dot(x, y - 2, "gold", 0);
}

export function jar(p: Paint, x: number, y: number) {
  p.ell(x, y - 5, 4.5, 5.5, "wood", "sph");
  p.rect(x - 3, y - 10, 6, 1, "wood", 3);
  p.ell(x, y - 10, 3.2, 1.4, "stone", 2);
}

/** A broadleaf tree whose crown follows the season: blossom in spring, gold in autumn, bare and frosted in winter. */
export function tree(p: Paint, x: number, ground: number, size: number, season: string | undefined, seed: number) {
  p.poly([[x - size * 0.12, ground], [x + size * 0.12, ground], [x + size * 0.07, ground - size * 0.9], [x - size * 0.05, ground - size * 0.9]], "trunk", "cyl");
  const crowns = [[0, -1.25, 0.85, 0.55], [-0.55, -1, 0.5, 0.36], [0.6, -1.02, 0.52, 0.38], [0.1, -1.6, 0.55, 0.32]] as const;
  if (season === "winter") {
    for (const [dx, dy] of crowns) p.line(x, ground - size * 0.85, x + dx * size, ground + dy * size, "trunk", 1);
    for (let k = 0; k < 18; k++) p.dot(x + (hash(seed + k) - 0.5) * size * 1.6, ground - size * (0.9 + hash(seed + k * 7) * 0.8), "cloud", 2);
    return;
  }
  const leaf: Material = season === "autumn" ? "thatch" : "leaf";
  for (const [dx, dy, rx, ry] of crowns) p.ell(x + dx * size, ground + dy * size, rx * size, ry * size, leaf, "sph");
  const dots: Material = season === "spring" ? "pink" : season === "autumn" ? "gold" : "leaf2";
  for (let k = 0; k < Math.round(size * 1.2); k++) {
    p.dot(x + (hash(seed + k) - 0.5) * size * 1.5, ground - size * (0.85 + hash(seed + k * 3) * 0.85), dots, 2);
  }
}

/** A palm: areca when `straight`, coconut when it leans. */
export function palm(p: Paint, x: number, top: number, ground: number, t: number, lean = 0) {
  const sway = Math.sin(t * 0.9 + x) * 1.2;
  for (let y = top; y < ground; y++) {
    const u = (ground - y) / (ground - top);
    p.dot(x + lean * u * u * 8, y, "trunk", (y - top) % 4 === 0 ? 3 : 1);
  }
  const hx = x + lean * 8 + sway;
  for (let k = 0; k < 7; k++) {
    const a = -Math.PI * 0.95 + k * Math.PI * 0.15;
    p.line(hx, top, hx + Math.cos(a) * 10, top + Math.sin(a) * 4 + 6, "leaf2", k % 2 ? 1 : 2);
  }
  p.ell(hx, top + 3, 1.6, 1.6, "leaf2", 0);
}

export function lantern(p: Paint, x: number, y: number, t: number, size = 1) {
  const sway = Math.sin(t * 1.4 + x) * size;
  p.line(x, y - 6 * size, x + sway, y - 3 * size, "gold", 0);
  p.rect(x - 2 * size + sway, y - 3 * size, 4 * size + 1, 1, "red", 0);
  p.ell(x + 0.5 + sway, y + 1 * size, 3 * size, 4 * size, "lamp", "sph");
  p.rect(x - 2 * size + sway, y + 5 * size, 4 * size + 1, 1, "red", 0);
  p.light(x, y + size, 18 * size, "lamp", 0.7);
}

export function sword(p: Paint, x: number, y: number, length: number, tilt: number) {
  p.line(x, y, x + tilt * length, y - length, "silver", 2);
  p.line(x + 1, y, x + 1 + tilt * length, y - length + 1, "silver", 0);
  p.rect(x - 2, y, 6, 1, "gold", 1);
  p.rect(x, y + 1, 2, 3, "wood", 1);
  p.dot(x, y + 4, "gold", 2);
}

/** Smoke or steam: puffs rising and thinning from (x, y). */
export function smoke(p: Paint, x: number, y: number, puffs: number, t: number, rise = 40, material: Material = "cloud") {
  for (let k = 0; k < puffs; k++) {
    const a = (t * 0.45 + k / puffs) % 1;
    p.with({ density: (1 - a) * 0.55, noEdge: true }, () =>
      p.ell(x + Math.sin(a * 6 + k) * 4 * a, y - a * rise, 1.5 + a * 4, 1.5 + a * 3, material, 2));
  }
}
