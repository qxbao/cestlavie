import { THEATRE, type Atlas, type Stamp } from "./atlas";
import type { ScenePicture } from "./picture";

/** One thing planted on the rail: a puppet, a prop, a focal or a Soul. The cast is laid out here, apart from the
 *  drawing, so that what stands where (and that it stands whole inside the frame) can be checked without a DOM. */
export interface Actor {
  key: string;
  kind: "figure" | "prop" | "focal" | "soul";
  /** Role id of a Figure, prop tag, focal tag, or the Soul's rank. */
  name: string;
  x: number;
  scale: number;
  depth: "near" | "far";
  costume?: string;
  female?: boolean;
  pose: number;
  back: Stamp[];
  front: Stamp[];
  alpha: number;
  /** Extent above the feet and either side of the centre line, in stage units. */
  top: number;
  left: number;
  right: number;
  /** Length of the control rod below the rail. */
  rod: number;
}

/** Figures further from the screen than this many near ones are held back (every third one, from three Figures). */
const FAR_EVERY = 3;
const LANE: [number, number] = [52, 268];
const CENTRE = (LANE[0] + LANE[1]) / 2;

export const rodLength = (scale: number): number => Math.min(9 + 6 * scale, THEATRE.h - THEATRE.railBottom - 2);

function ageScale(a: Atlas, age: number): number {
  return (a.ageScale.find((s) => age <= s.upTo) ?? a.ageScale[a.ageScale.length - 1])?.scale ?? 1;
}

/** Moves a slot out of the zones reserved for the focal and the Soul. */
function avoid(x: number, anchors: number[], room: number): number {
  let out = x;
  for (let pass = 0; pass < 2; pass++) {
    for (const a of anchors) {
      if (Math.abs(out - a) < room) out = out >= a ? a + room : a - room;
    }
  }
  return Math.min(Math.max(out, 40), 280);
}

function extent(a: Atlas, scale: number, half?: number, tall?: number) {
  return { top: THEATRE.plant - (tall ?? a.puppet.height) * scale, half: (half ?? a.puppet.halfWidth) * scale };
}

export function castOf(p: ScenePicture, a: Atlas): Actor[] {
  const costume = p.costume && a.costumes[p.costume] ? p.costume : a.fallbackCostume;
  const focal = p.focal ? a.focals[p.focal] : undefined;
  const soul = p.soul ? (a.souls[p.soul.rank ?? ""] ?? a.souls[p.soul.role ?? ""] ?? a.souls.wanderer) : undefined;
  const ghostly = !!p.ghostly;

  const soulX = ghostly ? 88 : focal ? 214 : CENTRE;
  const focalX = soul && !ghostly ? 106 : CENTRE;
  const anchors = [...(focal ? [focalX] : []), ...(soul ? [soulX] : [])];

  const out: Actor[] = [];
  const add = (x: Omit<Actor, "top" | "left" | "right" | "rod"> & { half?: number; tall?: number }) => {
    const { half, tall, ...rest } = x;
    const e = extent(a, rest.scale, half, tall);
    out.push({ ...rest, top: e.top, left: rest.x - e.half, right: rest.x + e.half, rod: rodLength(rest.scale) });
  };

  const people = (p.figures ?? []).slice(0, 8);
  const gap = Math.min(46, (LANE[1] - LANE[0]) / Math.max(people.length, 1));
  const x0 = CENTRE - ((people.length - 1) * gap) / 2;
  const figs = people.map((f, i) => {
    const far = people.length >= FAR_EVERY && i % FAR_EVERY === FAR_EVERY - 1;
    const look = a.roles[f.role] ?? a.roles.default;
    const scale = ageScale(a, f.age) * (far ? a.far.scale : 1);
    return { f, i, far, look, scale, x: avoid(x0 + i * gap, anchors, 26) };
  });

  // Back to front: held-back shadows, then props and the puppets pressed to the screen, the focal, the Soul.
  for (const g of figs.filter((g) => g.far)) {
    add({ key: `f${g.i}`, kind: "figure", name: g.f.role, x: g.x, scale: g.scale, depth: "far", costume, female: g.look?.female, pose: g.look?.pose ?? 0, back: [], front: [], alpha: a.far.opacity });
  }
  (p.props ?? [])
    .filter((t) => a.props[t] && !(focal && t === p.focal))
    .slice(0, 3)
    .forEach((t, i) => {
      add({ key: `p${i}`, kind: "prop", name: t, x: 64 + i * 64, scale: 1.6, depth: "near", pose: 0, back: a.props[t] ?? [], front: [], alpha: 1, half: 16, tall: 30 });
    });
  for (const g of figs.filter((g) => !g.far)) {
    add({ key: `f${g.i}`, kind: "figure", name: g.f.role, x: g.x, scale: g.scale, depth: "near", costume, female: g.look?.female, pose: g.look?.pose ?? 0, back: [], front: [], alpha: 1 });
  }
  if (focal && p.focal) {
    add({ key: "focal", kind: "focal", name: p.focal, x: focalX, scale: focal.scale, depth: "near", costume: focal.costume, female: focal.female, pose: focal.pose ?? 0, back: focal.parts, front: focal.front ?? [], alpha: 1, half: focal.half, tall: focal.tall });
  }
  if (soul) {
    add({
      key: "soul", kind: "soul", name: p.soul?.rank ?? p.soul?.role ?? "wanderer", x: soulX, scale: soul.scale, depth: "near",
      costume: soul.costume, female: soul.female, pose: soul.pose ?? 0, back: soul.parts, front: soul.front ?? [],
      alpha: ghostly ? a.ghost.soulAlpha : soul.alpha, half: soul.half, tall: soul.tall,
    });
  }
  return out;
}
