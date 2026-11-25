/** The shape of the shadow-puppet part atlas. The renderer (../SceneView.tsx) only looks names up in an Atlas, so
 *  an artist can replace the whole `atlas` folder with hand-drawn parts without touching the renderer.
 *
 *  Two coordinate spaces:
 *  - the backdrop, a 320 × 120 painting on the screen cloth (`STAGE`, ground line at y = 96): settings, Realm
 *    backdrops, weather and overlays are absolute paths in it;
 *  - the theatre, a 320 × 180 box (`THEATRE`) holding the lit screen, the rail where puppets are planted, the
 *    gunungan on both sides and the audience. Puppets and props are drawn in their own units with their feet at the
 *    origin (an adult is about `puppet.height` tall) and placed on the rail by the renderer. */
export const STAGE = { w: 320, h: 120, ground: 96 } as const;

export const THEATRE = {
  w: 320,
  h: 180,
  /** Top of the rail: the line puppets stand on. */
  rail: 140,
  /** Where the origin of a puppet sits: just inside the rail, so the feet are hidden by it. */
  plant: 141.5,
  /** Bottom edge of the rail: the control rods hang below it. */
  railBottom: 151,
  /** The lit screen cloth. */
  screen: { x: 24, y: 8, w: 272, h: 134 },
} as const;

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
  /** The colour of the oil lamp behind the screen. */
  lamp: string;
}

/** A small silhouette drawn in local units. */
export interface Stamp {
  d: string;
  fill?: Paint;
  opacity?: number;
  /** Outlined in gold, like the painted parts of a puppet. */
  edge?: boolean;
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

/** One cut of a costume: paths in puppet units. `body` and `head` (headgear) are painted and gold-edged; `sash`
 *  is painted in the trim colour; `perf` is the ornament cut through the body, where the lamp shines. */
export interface CostumeLook {
  body: string;
  sash?: string;
  head: string;
  perf: string;
}

/** The dress of a puppet: its colours and a look; `f` is the cut worn by women, the same look when missing. */
export interface Costume {
  fill: string;
  trim: string;
  /** The colour of the headgear (hair is dark, a turban is not). */
  cap: string;
  m: CostumeLook;
  f?: CostumeLook;
}

/** What every puppet shares: the profile head, the jointed arm, the proportions. Feet at the origin, facing right. */
export interface PuppetFrame {
  skin: string;
  gold: string;
  head: string;
  /** An arm hangs from `shoulder`; the forearm turns at `elbow` (the length of the upper arm). */
  arm: { upper: string; fore: string; shoulder: [number, number]; elbow: number };
  /** Arm poses as [upper, fore] angles in degrees; a figure takes one by its role, a Soul or a focal by name. */
  poses: [number, number][];
  /** Height of an adult with headgear, and the half width of the widest costume, in puppet units. */
  height: number;
  halfWidth: number;
}

/** How a Figure role is dressed and posed. */
export interface RoleLook {
  female?: boolean;
  pose: number;
}

/** What the stage puts at its centre for a card: a puppet in a costume, parts, or both; `scale` sizes it. */
export interface Focal {
  costume?: string;
  female?: boolean;
  pose?: number;
  /** Drawn behind the puppet, and in front of it. */
  parts: Stamp[];
  front?: Stamp[];
  scale: number;
  half?: number;
  tall?: number;
}

/** A Soul silhouette; `alpha` is how solid it is, 1 = opaque. With a `costume` it is a puppet, else just `parts`. */
export interface SoulPart {
  parts: Stamp[];
  front?: Stamp[];
  alpha: number;
  costume?: string;
  female?: boolean;
  pose?: number;
  scale: number;
  /** Half width and height in puppet units when they differ from an adult puppet's (parts-only figures). */
  half?: number;
  tall?: number;
}

/** The fixtures of the shared stage. */
export interface StageParts {
  /** The screen cloth: lit centre, dim edge. */
  cloth: [string, string];
  /** Behind the cloth and around it. */
  dark: string;
  /** How strongly the time-of-day sky tints the cloth, 0..1. */
  skyOpacity: number;
  /** A gunungan, tree of life, drawn at the left edge standing on the rail; the right one is its mirror. */
  gunungan: { body: string; inner: string; perf: string; fill: string; edge: string; width: number };
  rail: { trunk: string; grain: string; fill: string; line: string };
  /** The audience silhouettes along the bottom edge. */
  audience: { d: string; fill: string };
  rod: string;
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
  stage: StageParts;
  puppet: PuppetFrame;
  costumes: Record<string, Costume>;
  fallbackCostume: string;
  /** Figures by role (the roles of the Life's roster); `default` is used for a role that is not listed. */
  roles: Record<string, RoleLook>;
  /** The focal puppet or prop by prop tag. */
  focals: Record<string, Focal>;
  /** Scale of a Figure by age: the first entry whose `upTo` is not below the age. */
  ageScale: { upTo: number; scale: number }[];
  /** Puppets held back from the screen: bigger, dark and blurred. */
  far: { scale: number; blur: number; fill: string; opacity: number };
  /** Soul silhouettes, looked up by rank id, then Role id, then `wanderer`. */
  souls: Record<string, SoulPart>;
  ghost: { tint: string; tintOpacity: number; sceneOpacity: number; soulAlpha: number };
}
