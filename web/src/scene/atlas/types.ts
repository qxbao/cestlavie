/** The shape of the silhouette part atlas. The renderer (../SceneView.tsx) only looks names up in an Atlas, so
 *  an artist can replace the whole `atlas` folder with hand-drawn parts without touching the renderer.
 *
 *  Stage: a 320 × 120 box, ground line at y = 96. Layers are absolute paths; stamps are drawn in their own
 *  units with their feet at the origin (about 40 units tall for a person) and placed by the renderer. */
export const STAGE = { w: 320, h: 120, ground: 96 } as const;

/** A colour: a palette token ("ink", "accent", "light", "far", "mid", "near") or any CSS colour. */
export type Paint = string;

/** A flat silhouette layer; `depth` 0 is the furthest and picks the palette's layer colour. */
export interface Layer {
  depth: 0 | 1 | 2 | 3;
  d: string;
}

export interface Palette {
  sky: [string, string];
  sun: string; // the sun, the moon, the glow of a Realm
  layers: [string, string, string, string]; // far to near
  accent: string; // lanterns, flames, gilding
  light: string;
}

/** A small silhouette drawn in local units. */
export interface Stamp {
  d: string;
  fill?: Paint;
  opacity?: number;
}

/** A Soul silhouette; `alpha` is how solid it is, 1 = opaque. */
export interface SoulPart {
  parts: Stamp[];
  alpha: number;
}

/** An overlay or weather effect: stamps placed at (x, y, scale), or a stage-wide path when `at` is empty. */
export interface Effect {
  parts: Stamp[];
  at: [number, number, number][];
  /** Drawn over the whole stage instead of in the scene's depth. */
  wash?: Stamp;
}

export interface RealmPart {
  palette: string;
  layers: Layer[];
  /** A ledge repeated below the scene once per level of the Realm's depth (hell levels, heavens). */
  tier?: Layer;
}

export interface Atlas {
  palettes: Record<string, Palette>;
  /** Used when a name is missing from the tables below. */
  fallbackPalette: string;
  fallbackSetting: string;
  settings: Record<string, Layer[]>;
  /** Layers added over a setting by era. */
  eras: Record<string, Layer[]>;
  realms: Record<string, RealmPart>;
  seasons: Record<string, { tint: string; opacity: number }>;
  weather: Record<string, Effect>;
  overlays: Record<string, Effect>;
  props: Record<string, Stamp[]>;
  figures: Record<string, Stamp[]>;
  /** Scale of a Figure by age: the first entry whose `upTo` is not below the age. */
  ageScale: { upTo: number; scale: number }[];
  /** Soul silhouettes, looked up by rank id, then Role id, then `wanderer`. */
  souls: Record<string, SoulPart>;
  ghost: { tint: string; tintOpacity: number; sceneOpacity: number; soulAlpha: number };
}
