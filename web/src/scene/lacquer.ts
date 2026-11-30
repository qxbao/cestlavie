import type { Rgba } from "./atlas/pixels";
import { bayer, hash, Layer, layerCount, materialIndex, materials, NO_EDGE, type Material, type Paint } from "./paint";
import type { IndexedFrame } from "./raster";

/** The sơn mài finish: it turns a Paint of materials into a coloured, palette-indexed frame. The ground is a lacquer
 *  gradient polished with streaks and gold flakes; the top edge of every shape catches gold (silver in the shadow
 *  Realms); eggshell is inlaid with cracks; mother-of-pearl shifts its sheen; lamps and fire glow. */

type Hex = string;
type Shades = readonly [shade: Hex, mid: Hex, light: Hex];

const colours: Readonly<Record<Material, Shades>> = {
  far: ["#2a120a", "#3e1c0e", "#5a2c14"], leaf: ["#0e120a", "#1a2210", "#34401a"], leaf2: ["#14200e", "#26381a", "#4a6026"],
  field: ["#3a220e", "#523414", "#7a5220"], ground: ["#1c100a", "#2a180e", "#3e2612"], path: ["#3a2414", "#56361a", "#7a4e22"],
  water: ["#0e0c0a", "#1c1a16", "#3a3226"], wall: ["#3a2414", "#5a3a1e", "#7e5426"], roof: ["#5a140e", "#8a2216", "#c0412f"],
  thatch: ["#4a3014", "#6e4a1e", "#a07030"], wood: ["#1e120a", "#2e1c10", "#4a2e16"], trunk: ["#1a100a", "#2a1a0e", "#432a14"],
  skin: ["#8a5a3a", "#b07a52", "#d6a070"], hair: ["#0c0806", "#140c08", "#2a1a10"], cloth1: ["#2a1a10", "#3e2616", "#5a3a1e"],
  cloth2: ["#141418", "#22202a", "#3a3444"], cloth3: ["#a99a82", "#ece3cf", "#fff8e8"], hat: ["#8a6a30", "#c9a24c", "#e8c872"],
  stone: ["#1c1612", "#2c241c", "#443a2c"], red: ["#6a160e", "#a02a1c", "#c0412f"], gold: ["#8a6420", "#c9a24c", "#f0d27a"],
  silver: ["#5e625c", "#a0a49a", "#dcdcd0"], pink: ["#9a4450", "#cc7478", "#f0b0a8"], blue: ["#141c30", "#22304e", "#3a4c74"],
  green: ["#16241a", "#24382a", "#3c5640"], ink: ["#141312", "#1c1b1a", "#2a2826"],
  lamp: ["#c0412f", "#e8a040", "#ffe0a0"], window: ["#a06020", "#e0a040", "#ffe2a0"], fire: ["#a02a1c", "#e06a28", "#ffd070"],
  soul: ["#a99a82", "#ece3cf", "#fffaf0"], cloud: ["#a99a82", "#ece3cf", "#fff8e8"], sun: ["#a99a82", "#ece3cf", "#fff8e8"],
  pearl: ["#b0dcd4", "#d8c8e0", "#f0e4c0"],
};
/** Materials that make their own light: no scene light darkens them. */
const glowingSet = new Set<Material>(["lamp", "window", "fire", "soul", "sun", "pearl"]);
/** Lacquer black: the far silhouettes keep it under every light and fog. */
const unlit = new Set<Material>(["ink"]);
/** Eggshell inlay, cracked. */
const eggshell = new Set<Material>(["cloth3", "cloud", "sun", "soul"]);
const pearlSheen = ["#cfe8e0", "#e6d4ea", "#f2e8c8", "#c8d8f0", "#f2d4d0", "#b8e0d8"].map(hex);
const crackInk: Rgb = [40, 26, 16];
const outlineInk: Rgb = [26, 18, 12];

type Rgb = readonly [number, number, number];
function hex(h: Hex): Rgb {
  return [parseInt(h.slice(1, 3), 16), parseInt(h.slice(3, 5), 16), parseInt(h.slice(5, 7), 16)];
}
const mix = (a: Rgb, b: Rgb, f: number): Rgb => [a[0] + (b[0] - a[0]) * f, a[1] + (b[1] - a[1]) * f, a[2] + (b[2] - a[2]) * f];

/** How a scene is lit: the lacquer ground, the rim metal, the flakes, the light on the materials and the fog. */
export interface Look {
  sky: readonly Hex[];
  rim: Hex;
  flake: Hex;
  light: readonly [number, number, number];
  /** Fog per layer (sky, far, mid, back, actors, weather). */
  fog: readonly number[];
  /** Darkening of cast shadows and of the corners. */
  shadow: number;
  vignette: number;
}

const baseFog = [0, 0.42, 0.22, 0.05, 0, 0] as const;

export const looks = {
  day: { sky: ["#300c06", "#5a160c", "#8a2814", "#b8501e", "#dc9a48"], rim: "#f0cf6e", flake: "#f0c86e", light: [1.18, 1.02, 0.9] },
  night: { sky: ["#07060a", "#0e0c10", "#1a1418", "#2a1e1c", "#3e2a1e"], rim: "#d9b45a", flake: "#b8923c", light: [0.72, 0.68, 0.74] },
  shadow: { sky: ["#05070c", "#0a1220", "#122036", "#1c304a", "#2c4660"], rim: "#c8ccc0", flake: "#c8ccc4", light: [0.62, 0.8, 1.02] },
  torment: { sky: ["#0c0303", "#220806", "#4a120a", "#801e10", "#b8401a"], rim: "#eaa044", flake: "#e67832", light: [1.15, 0.72, 0.6] },
  blessed: { sky: ["#3a2208", "#6a4210", "#a8721c", "#d8a640", "#f0d080"], rim: "#fff0b0", flake: "#fff4c8", light: [1.2, 1.08, 0.86] },
  ghost: { sky: ["#080a10", "#121824", "#1e2838", "#2e3a4c", "#46566a"], rim: "#c8d4dc", flake: "#c8d4dc", light: [0.6, 0.72, 0.9] },
} as const;

export function look(name: keyof typeof looks, options: { fog?: number; light?: readonly [number, number, number] } = {}): Look {
  const base = looks[name];
  const extra = options.fog ?? 0;
  return {
    sky: base.sky, rim: base.rim, flake: base.flake, light: options.light ?? base.light,
    fog: baseFog.map((f, i) => (i > 0 && i < 4 ? Math.min(0.8, f + extra * (4 - i) / 3) : f)),
    shadow: 0.5, vignette: 0.42,
  };
}

const flags = (set: ReadonlySet<Material>) => Uint8Array.from(materials, (name) => (set.has(name) ? 1 : 0));
const glowingAt = flags(glowingSet);
const unlitAt = flags(unlit);
const eggshellAt = flags(eggshell);

function crack(x: number, y: number): boolean {
  const row = Math.floor(y / 4);
  const shift = Math.floor(hash(row * 7) * 6);
  const cell = Math.floor((x + shift) / 5);
  return ((x + shift) % 5 === 0 && hash(cell * 3 + row * 11) < 0.75)
    || ((y + (hash(cell * 13 + row * 29) < 0.5 ? 0 : 1)) % 4 === 0 && hash(cell * 17 + row * 5) < 0.6);
}
/** The fixed textures of the panel for a board size, computed once: eggshell cracks, polishing streaks, where
 *  flakes lie and the vignettes. */
interface Panel { cracks: Uint8Array; streaks: Uint8Array; flakes: Uint8Array; vignettes: Map<number, Float32Array> }
const panels = new Map<string, Panel>();
function panel(W: number, H: number, s: number): Panel {
  const key = `${W}x${H}`;
  let p = panels.get(key);
  if (!p) {
    p = {
      cracks: Uint8Array.from({ length: W * H }, (_, i) => (crack(i % W, (i / W) | 0) ? 1 : 0)),
      streaks: Uint8Array.from({ length: W * H }, (_, i) => {
        const x = i % W;
        const y = (i / W) | 0;
        return hash(Math.floor(y / 3) * 7 + 11) > 0.82 && bayer(x, y) < 0.18 ? 1 : 0;
      }),
      flakes: Uint8Array.from({ length: W * H }, (_, i) => ((i / W | 0) < 106 * s && hash((i % W) * 313 + ((i / W) | 0) * 71) < 0.005 / s ? 1 : 0)),
      vignettes: new Map(),
    };
    panels.set(key, p);
  }
  return p;
}
function vignette(p: Panel, W: number, H: number, strength: number): Float32Array {
  let v = p.vignettes.get(strength);
  if (!v) {
    v = new Float32Array(W * H);
    for (let i = 0; i < W * H; i++) {
      const dx = ((i % W) - W / 2) / (W / 2);
      const dy = (((i / W) | 0) - H / 2) / (H / 2);
      v[i] = 1 - Math.max(0, Math.floor(strength * (dx * dx * 0.7 + dy * dy * 0.5) * 8 + bayer(i % W, (i / W) | 0)) / 8);
    }
    p.vignettes.set(strength, v);
  }
  return v;
}

/** Lay the paint layers on the lacquer ground under `scene` and index the colours. `t` (seconds) moves the sheen
 *  of the pearl and the glints of the flakes; t = 0 is the still frame. */
export function finish(paint: Paint, scene: Look, t = 0): IndexedFrame {
  const { width: W, height: H, scale: S } = paint;
  const { cracks, streaks, flakes } = panel(W, H, S);
  const sky = scene.sky.map(hex);
  const [fr, fg, fb] = sky[sky.length - 1]!;
  const rim = hex(scene.rim);
  const flake = hex(scene.flake);
  const [lr, lg, lb] = scene.light;
  // lit[code * 3 ..]: every material and tone under this light; code 0 is unused.
  const lit = new Float32Array((materials.length * 4 + 1) * 3);
  materials.forEach((name, m) => {
    const [shade, mid, light] = colours[name].map(hex) as [Rgb, Rgb, Rgb];
    [shade, mid, light, mix(shade, [0, 0, 0], 0.45)].forEach((c, tone) => {
      const own = glowingAt[m] || unlitAt[m];
      const o = (m * 4 + tone + 1) * 3;
      lit[o] = own ? c[0] : c[0] * lr;
      lit[o + 1] = own ? c[1] : c[1] * lg;
      lit[o + 2] = own ? c[2] : c[2] * lb;
    });
  });
  // Light from lamps and fire, added to everything below the weather.
  const glowing = new Float32Array(W * H * 3);
  glow(glowing, paint, lit);
  const shade = vignette(panel(W, H, S), W, H, scene.vignette);
  const rgb = new Float32Array(W * H * 3);
  const pearl = materialIndex("pearl");
  const mask = NO_EDGE - 1;
  const sheenTick = Math.floor(t * 3);
  const flakeShine = (x: number) => (Math.sin(t * 1.5 + x) + 1) * 0.25;
  const layers = paint.layers;
  const fogs = Float32Array.from({ length: layerCount }, (_, l) => scene.fog[l] ?? 0);
  const glint: Rgb = [255, 255, 250];
  const bands = sky.map((_, i) => i);

  // Paint is opaque, so each pixel shows the top layer that holds paint, or the lacquer ground: a dithered
  // gradient down to the horizon with polishing streaks and glinting gold flakes. Cast shadows darken what lies
  // under the actors; the glow lights all but the weather.
  for (let i = 0; i < W * H; i++) {
    const x = i % W;
    const y = (i / W) | 0;
    let l = layerCount - 1;
    while (l >= 0 && !layers[l]![i]) l--;
    let r: number, g: number, b: number;
    if (l < 0) {
      const p = Math.min(1, y / (112 * S)) * (bands.length - 1);
      const band = Math.min(bands.length - 2, Math.floor(p));
      let c = bayer(x, y) < p - band ? sky[band + 1]! : sky[band]!;
      if (streaks[i]) c = mix(c, [255, 240, 210], 0.06);
      if (flakes[i]) c = mix(flake, c, flakeShine(x));
      r = c[0];
      g = c[1];
      b = c[2];
    } else {
      const layer = layers[l]!;
      const v = layer[i]!;
      const code = v & mask;
      const m = (code - 1) >> 2;
      const tone = (code - 1) & 3;
      if (m === pearl) {
        const k = Math.floor((x * 0.7 + y * 1.3) / 3 + t * 1.2 + tone * 2 + hash(x * 3 + y * 5) * 1.5);
        const c = hash(x * 17 + y * 29 + sheenTick) < 0.02 ? glint : pearlSheen[((k % 6) + 6) % 6]!;
        r = c[0];
        g = c[1];
        b = c[2];
      } else {
        r = lit[code * 3]!;
        g = lit[code * 3 + 1]!;
        b = lit[code * 3 + 2]!;
        if (l >= Layer.far && l <= Layer.actors && !(v & NO_EDGE) && !glowingAt[m] && i >= W) {
          // How far the paint runs up before it ends: the first scene pixel is gold, the second half gold.
          let d = 1;
          while (d <= 2 * S && i >= d * W && layer[i - d * W]! & mask) d++;
          const open = d <= 2 * S && i >= d * W && !(layer[i - d * W]! & NO_EDGE);
          if (open && d <= (l === Layer.actors ? 1 : S)) {
            r = rim[0];
            g = rim[1];
            b = rim[2];
          }
          else if (open && l >= Layer.back) {
            r += (rim[0] - r) * 0.35;
            g += (rim[1] - g) * 0.35;
            b += (rim[2] - b) * 0.35;
          }
        }
        if (eggshellAt[m] && tone < 3 && cracks[i]) {
          r += (crackInk[0] - r) * 0.5;
          g += (crackInk[1] - g) * 0.5;
          b += (crackInk[2] - b) * 0.5;
        }
      }
      const f = unlitAt[m] ? 0 : fogs[l]!;
      if (f) {
        r += (fr - r) * f;
        g += (fg - g) * f;
        b += (fb - b) * f;
      }
    }
    // A lacquer-black line where the ground meets a person or a prop, so figures read on pale grounds as on dark.
    if (l < Layer.actors) {
      const actors = layers[Layer.actors]!;
      const edge = (j: number) => j >= 0 && j < actors.length && actors[j]! & mask && !(actors[j]! & NO_EDGE);
      if (edge(i - 1) || edge(i + 1) || edge(i - W) || edge(i + W)) {
        r += (outlineInk[0] - r) * 0.6;
        g += (outlineInk[1] - g) * 0.6;
        b += (outlineInk[2] - b) * 0.6;
      }
    }
    if (l < Layer.actors && paint.shadows[i]) {
      const q = bayer(x, y) < 0.5 ? scene.shadow : scene.shadow + 0.06;
      r *= q;
      g *= q;
      b *= q;
    }
    if (l < Layer.weather) {
      r += glowing[i * 3]!;
      g += glowing[i * 3 + 1]!;
      b += glowing[i * 3 + 2]!;
    }
    const k = shade[i]!;
    rgb[i * 3] = r * k;
    rgb[i * 3 + 1] = g * k;
    rgb[i * 3 + 2] = b * k;
  }
  return indexed(rgb, W, H);
}

/** A figure on a transparent board (the portraits): its materials under `light`, the rim metal on its top edges,
 *  the eggshell cracks and a lacquer-black outline, so it reads on the paper skin and on the lacquer one alike.
 *  A translucent figure (a Soul crossing into the living world) is painted at partial alpha. */
export function finishFigure(paint: Paint, light: readonly [number, number, number], rimHex: Hex, translucent = false): IndexedFrame {
  const { width: w, height: h, layers } = paint;
  const rim = hex(rimHex);
  const outline: Rgb = [26, 18, 12];
  const alpha = translucent ? 150 : 255;
  const mask = NO_EDGE - 1;
  const pearl = materialIndex("pearl");
  const top = (i: number) => {
    for (let l = layerCount - 1; l >= 0; l--) if (layers[l]![i]) return layers[l]![i]!;
    return 0;
  };
  const codes = Int16Array.from({ length: w * h }, (_, i) => top(i));
  const solid = (x: number, y: number) => x >= 0 && y >= 0 && x < w && y < h && !!(codes[y * w + x]! & mask) && !(codes[y * w + x]! & NO_EDGE);
  const palette: Rgba[] = [[0, 0, 0, 0]];
  const seen = new Map<number, number>();
  const pixels = new Uint16Array(w * h);
  for (let i = 0; i < w * h; i++) {
    const x = i % w;
    const y = (i / w) | 0;
    const v = codes[i]!;
    let c: Rgb;
    if (!v) {
      if (!(solid(x - 1, y) || solid(x + 1, y) || solid(x, y - 1) || solid(x, y + 1))) continue;
      c = outline;
    } else {
      const code = v & mask;
      const m = (code - 1) >> 2;
      const tone = (code - 1) & 3;
      const [shade, mid, lightTone] = colours[materials[m]!].map(hex) as [Rgb, Rgb, Rgb];
      const base = [shade, mid, lightTone, mix(shade, [0, 0, 0], 0.45)][tone]!;
      c = m === pearl ? pearlSheen[(x + y * 2) % 6]! : glowingAt[m] || unlitAt[m] ? base : [base[0] * light[0], base[1] * light[1], base[2] * light[2]];
      if (!(v & NO_EDGE) && !glowingAt[m] && !(y > 0 && codes[i - w]! & mask)) c = rim;
      if (eggshellAt[m] && tone < 3 && crack(x, y)) c = mix(c, crackInk, 0.5);
    }
    const r = Math.max(0, Math.min(255, Math.round(c[0])));
    const g = Math.max(0, Math.min(255, Math.round(c[1])));
    const b = Math.max(0, Math.min(255, Math.round(c[2])));
    const key = (r << 16) | (g << 8) | b;
    let at = seen.get(key);
    if (at === undefined) {
      at = palette.length;
      seen.set(key, at);
      palette.push([r, g, b, alpha]);
    }
    pixels[i] = at;
  }
  return { width: w, height: h, pixels, palette };
}

/** Each light adds its colour in stepped, dithered rings, so the glow stays on the pixel grid. */
function glow(rgb: Float32Array, paint: Paint, lit: Float32Array) {
  const { width: W, height: H } = paint;
  for (const { x: lx, y: ly, r, material, k } of paint.lights) {
    const o3 = (materialIndex(material) * 4 + 3) * 3;
    const cr = lit[o3]! * 0.55;
    const cg = lit[o3 + 1]! * 0.55;
    const cb = lit[o3 + 2]! * 0.55;
    const strength = k * 0.75;
    for (let y = Math.max(0, Math.floor(ly - r)); y < Math.min(H, ly + r); y++) {
      const dy = y - ly;
      for (let x = Math.max(0, Math.floor(lx - r)); x < Math.min(W, lx + r); x++) {
        const dx = x - lx;
        const d2 = dx * dx + dy * dy;
        if (d2 >= r * r) continue;
        const d = 1 - Math.sqrt(d2) / r;
        const a = Math.floor((d * d * strength + bayer(x, y) * 0.12) * 8) / 8;
        if (a <= 0) continue;
        const o = (y * W + x) * 3;
        rgb[o]! += cr * a;
        rgb[o + 1]! += cg * a;
        rgb[o + 2]! += cb * a;
      }
    }
  }
}

function indexed(rgb: Float32Array, W: number, H: number): IndexedFrame {
  const palette: Rgba[] = [[0, 0, 0, 0]];
  const seen = new Map<number, number>();
  const pixels = new Uint16Array(W * H);
  let lastKey = -1;
  let lastAt = 0;
  const byte = (v: number) => (v <= 0 ? 0 : v >= 255 ? 255 : (v + 0.5) | 0);
  for (let i = 0; i < W * H; i++) {
    const r = byte(rgb[i * 3]!);
    const g = byte(rgb[i * 3 + 1]!);
    const b = byte(rgb[i * 3 + 2]!);
    const key = (r << 16) | (g << 8) | b;
    // Neighbours usually share a colour: skip the map for a run.
    if (key !== lastKey) {
      let at = seen.get(key);
      if (at === undefined) {
        at = palette.length;
        seen.set(key, at);
        palette.push([r, g, b, 255]);
      }
      lastKey = key;
      lastAt = at;
    }
    pixels[i] = lastAt;
  }
  return { width: W, height: H, pixels, palette };
}
