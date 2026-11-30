/** The paint buffer of the sơn mài renderer. A pixel holds a material and a tone, never a colour: the finish
 *  (lacquer.ts) decides the light, the fog, the gold rims and the inlay at the end, so every drawing in the atlas
 *  stays the same under day, night, a Realm's light or a ghostly crossing. */

export const W = 320;
export const H = 180;

export const materials = [
  "far", "leaf", "leaf2", "field", "ground", "path", "water", "wall", "roof", "thatch", "wood", "trunk", "skin",
  "hair", "cloth1", "cloth2", "cloth3", "hat", "stone", "red", "gold", "silver", "pink", "blue", "green", "ink",
  "lamp", "window", "fire", "soul", "cloud", "sun", "pearl",
] as const;
export type Material = (typeof materials)[number];
const index = Object.fromEntries(materials.map((name, i) => [name, i])) as Record<Material, number>;
export const materialIndex = (name: Material) => index[name];

/** 0 shade, 1 mid, 2 light, 3 line (the darkest, for joints, tiles and cracks). */
export type Tone = 0 | 1 | 2 | 3;
/** A fixed tone, or a shading rule over the shape's box: "cyl" lights the left side, "box" the top edge,
 *  "sph" a ball lit from the upper left. */
export type ToneSpec = Tone | "cyl" | "box" | "sph";

/** The depth layers, back to front. Fog thins with depth; actors stand in front of everything but the weather. */
export const Layer = { sky: 0, far: 1, mid: 2, back: 3, actors: 4, weather: 5 } as const;
export const layerCount = 6;
/** Set on pixels that take no gold rim and do not outline their neighbours (mist, glints, translucent Souls). */
export const NO_EDGE = 512;

const bayerMatrix = [0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5].map((v) => (v + 0.5) / 16);
/** The 4×4 ordered-dither threshold of a pixel, in [0, 1). */
export const bayer = (x: number, y: number) => bayerMatrix[(y & 3) * 4 + (x & 3)]!;

/** A stable pseudo-random number in [0, 1) for an integer: the renderer's only source of variety. */
export function hash(n: number): number {
  let h = Math.floor(n) | 0;
  h = Math.imul(h ^ (h >>> 16), 0x45d9f3b);
  h = Math.imul(h ^ (h >>> 16), 0x45d9f3b);
  h ^= h >>> 16;
  return (h >>> 0) / 4294967296;
}

export interface Light { x: number; y: number; r: number; material: Material; k: number }

type ToneAt = (x: number, y: number) => Tone;

/** Device pixels per scene pixel. The atlas draws in the 320×180 scene grid; shapes are rasterised on the finer
 *  device grid, so curves and diagonals are smoother, and `fine` reaches single device pixels for detail. */
export const S = 2;

export class Paint {
  readonly layers: Int16Array[];
  /** Cast shadows on the ground, darkened before the actors are laid. */
  readonly shadows: Uint8Array;
  readonly lights: Light[] = [];
  layer: number = Layer.sky;
  /** Below 1, shapes are painted through the ordered dither: mist, smoke, a translucent Soul. */
  density = 1;
  noEdge = false;
  /** Rows at or below this scene y take no paint: a figure seen behind a counter. */
  floor = Infinity;
  readonly width: number;
  readonly height: number;

  /** A scene is 320×180 scene pixels (640×360 device pixels); a portrait paints the same figures on a smaller board. */
  constructor(width = W, height = H, readonly scale = S) {
    this.width = width * scale;
    this.height = height * scale;
    this.layers = Array.from({ length: layerCount }, () => new Int16Array(this.width * this.height));
    this.shadows = new Uint8Array(this.width * this.height);
  }

  /** One device pixel. */
  set(x: number, y: number, material: Material, tone: Tone) {
    if (x < 0 || y < 0 || x >= this.width || y >= this.height || y >= this.floor * this.scale) return;
    if (this.density < 1 && bayer(x, y) >= this.density) return;
    const flags = this.noEdge || this.density < 1 ? NO_EDGE : 0;
    this.layers[this.layer]![y * this.width + x] = (index[material] * 4 + tone + 1) | flags;
  }

  /** A scene pixel: an S×S block. */
  dot(x: number, y: number, material: Material, tone: Tone) {
    const s = this.scale;
    const bx = Math.floor(x) * s;
    const by = Math.floor(y) * s;
    for (let j = 0; j < s; j++) for (let i = 0; i < s; i++) this.set(bx + i, by + j, material, tone);
  }

  /** The device pixel under a scene-grid point (fractions reach the half pixels). */
  fine(x: number, y: number, material: Material, tone: Tone) {
    this.set(Math.floor(x * this.scale), Math.floor(y * this.scale), material, tone);
  }

  /** Paint `draw` on another layer, density or edge setting, then restore the current ones. */
  with(options: { layer?: number; density?: number; noEdge?: boolean }, draw: () => void) {
    const { layer, density, noEdge } = this;
    if (options.layer !== undefined) this.layer = options.layer;
    if (options.density !== undefined) this.density = Math.min(density, options.density);
    if (options.noEdge !== undefined) this.noEdge = options.noEdge;
    draw();
    Object.assign(this, { layer, density, noEdge });
  }

  /** The tone rule over a box in device pixels. */
  private toneAt(spec: ToneSpec, x0: number, y0: number, w: number, h: number): ToneAt {
    if (typeof spec === "number") return () => spec;
    const s = this.scale;
    if (spec === "cyl") {
      return (x, y) => {
        const u = (x - x0) / Math.max(1, w - 1) + (bayer(x, y) - 0.5) * 0.18;
        return u < 0.24 ? 2 : u > 0.7 ? 0 : 1;
      };
    }
    if (spec === "box") return (x, y) => (y < y0 + s ? 2 : x >= x0 + w - s || y >= y0 + h - s ? 0 : 1);
    const cx = x0 + w / 2;
    const cy = y0 + h / 2;
    return (x, y) => {
      const v = ((x + 0.5 - cx) / Math.max(1, w / 2)) * 0.55 + ((y + 0.5 - cy) / Math.max(1, h / 2)) * 0.75
        + (bayer(x, y) - 0.5) * 0.3;
      return v < -0.4 ? 2 : v > 0.38 ? 0 : 1;
    };
  }

  rect(x: number, y: number, w: number, h: number, material: Material, tone: ToneSpec = 1) {
    const s = this.scale;
    x = Math.floor(x) * s;
    y = Math.floor(y) * s;
    w = Math.round(w) * s;
    h = Math.round(h) * s;
    if (typeof tone === "number" && this.density >= 1) {
      // A flat fill: write the rows straight into the layer.
      const x0 = Math.max(0, x);
      const x1 = Math.min(this.width, x + w);
      const y1 = Math.min(this.height, y + h, this.floor * s);
      if (x1 <= x0) return;
      const code = (index[material] * 4 + tone + 1) | (this.noEdge ? NO_EDGE : 0);
      const layer = this.layers[this.layer]!;
      for (let j = Math.max(0, y); j < y1; j++) layer.fill(code, j * this.width + x0, j * this.width + x1);
      return;
    }
    const at = this.toneAt(tone, x, y, w, h);
    for (let j = y; j < y + h; j++) for (let i = x; i < x + w; i++) this.set(i, j, material, at(i, j));
  }

  /** A polygon in scene coordinates, filled on the device grid. */
  poly(points: readonly (readonly [number, number])[], material: Material, tone: ToneSpec = 1) {
    this.polyDevice(points.map(([x, y]) => [x * this.scale, y * this.scale] as const), material, tone);
  }

  private polyDevice(points: readonly (readonly [number, number])[], material: Material, tone: ToneSpec) {
    let x0 = Infinity, x1 = -Infinity, y0 = Infinity, y1 = -Infinity;
    for (const [x, y] of points) {
      x0 = Math.min(x0, x);
      x1 = Math.max(x1, x);
      y0 = Math.min(y0, y);
      y1 = Math.max(y1, y);
    }
    const at = this.toneAt(tone, Math.floor(x0), Math.floor(y0), Math.ceil(x1 - x0), Math.ceil(y1 - y0));
    for (let y = Math.floor(y0); y <= Math.ceil(y1); y++) {
      const yc = y + 0.5;
      const xs: number[] = [];
      points.forEach(([ax, ay], i) => {
        const [bx, by] = points[(i + 1) % points.length]!;
        if ((ay <= yc && by > yc) || (by <= yc && ay > yc)) xs.push(ax + ((yc - ay) / (by - ay)) * (bx - ax));
      });
      xs.sort((a, b) => a - b);
      for (let k = 0; k + 1 < xs.length; k += 2) {
        for (let x = Math.round(xs[k]!); x < Math.round(xs[k + 1]!); x++) this.set(x, y, material, at(x, y));
      }
    }
  }

  /** An ellipse; `part` keeps only its upper or lower half. */
  ell(cx: number, cy: number, rx: number, ry: number, material: Material, tone: ToneSpec = 1, part?: "top" | "bottom") {
    const s = this.scale;
    cx *= s;
    cy *= s;
    rx *= s;
    ry *= s;
    const x0 = Math.floor(cx - rx);
    const y0 = Math.floor(cy - ry);
    const at = tone === "sph" ? undefined : this.toneAt(tone, x0, y0, Math.ceil(rx * 2), Math.ceil(ry * 2));
    for (let y = y0; y <= Math.ceil(cy + ry); y++) {
      for (let x = x0; x <= Math.ceil(cx + rx); x++) {
        const nx = (x + 0.5 - cx) / rx;
        const ny = (y + 0.5 - cy) / ry;
        if (nx * nx + ny * ny > 1 || (part === "top" && ny > 0) || (part === "bottom" && ny < 0)) continue;
        let t: Tone;
        if (at) t = at(x, y);
        else {
          const v = nx * 0.55 + ny * 0.75 + (bayer(x, y) - 0.5) * 0.3;
          t = v < -0.4 ? 2 : v > 0.38 ? 0 : 1;
        }
        this.set(x, y, material, t);
      }
    }
  }

  ring(cx: number, cy: number, r: number, material: Material, tone: Tone, from = 0, to = Math.PI * 2) {
    const steps = Math.max(4, Math.ceil(r * 8 * this.scale));
    for (let i = 0; i <= steps; i++) {
      const a = from + ((to - from) * i) / steps;
      this.dot(cx + Math.cos(a) * r, cy + Math.sin(a) * r, material, tone);
    }
  }

  /** A line one scene pixel thick, stepped on the device grid. */
  line(x0: number, y0: number, x1: number, y1: number, material: Material, tone: Tone = 1) {
    const s = this.scale;
    const steps = Math.max(1, Math.ceil(Math.max(Math.abs(x1 - x0), Math.abs(y1 - y0)) * s));
    for (let i = 0; i <= steps; i++) {
      const x = Math.floor((x0 + ((x1 - x0) * i) / steps) * s);
      const y = Math.floor((y0 + ((y1 - y0) * i) / steps) * s);
      for (let j = 0; j < s; j++) for (let k = 0; k < s; k++) this.set(x + k, y + j, material, tone);
    }
  }

  /** A line one device pixel thick, in scene coordinates. */
  hair(x0: number, y0: number, x1: number, y1: number, material: Material, tone: Tone = 1) {
    const s = this.scale;
    const steps = Math.max(1, Math.ceil(Math.max(Math.abs(x1 - x0), Math.abs(y1 - y0)) * s));
    for (let i = 0; i <= steps; i++) this.fine(x0 + ((x1 - x0) * i) / steps, y0 + ((y1 - y0) * i) / steps, material, tone);
  }

  shadow(cx: number, cy: number, rx: number, ry: number) {
    const s = this.scale;
    cx *= s;
    cy *= s;
    rx *= s;
    ry *= s;
    for (let y = Math.floor(cy - ry); y <= cy + ry; y++) {
      for (let x = Math.floor(cx - rx); x <= cx + rx; x++) {
        const nx = (x + 0.5 - cx) / rx;
        const ny = (y + 0.5 - cy) / ry;
        if (nx * nx + ny * ny <= 1 && x >= 0 && x < this.width && y >= 0 && y < this.height) this.shadows[y * this.width + x] = 1;
      }
    }
  }

  /** A light source: the finish adds its glow, in the light tone of `material`. */
  light(x: number, y: number, r: number, material: Material, k = 1) {
    const s = this.scale;
    this.lights.push({ x: x * s, y: y * s, r: r * s, material, k });
  }
}
