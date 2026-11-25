import type { CSSProperties, ReactNode } from "react";
import { THEATRE, type Atlas, type Palette, type Paint, type Stamp } from "./atlas";
import type { Actor } from "./cast";

/** Resolves a palette token ("ink", "accent"...) or passes a CSS colour through. */
export function paint(p: Paint, pal: Palette): string {
  switch (p) {
    case "ink":
    case "near":
      return pal.layers[3];
    case "far":
      return pal.layers[0];
    case "mid":
      return pal.layers[1];
    case "accent":
      return pal.accent;
    case "light":
      return pal.light;
    case "sun":
      return pal.sun;
    default:
      return p;
  }
}

/** The motion state of an actor on a change of scene: planted fresh, or being pulled down. */
export type Phase = "in" | "out";

const motion = (phase: Phase | undefined, i: number): { className?: string; style?: CSSProperties } =>
  phase ? { className: phase === "in" ? "stage-plant" : "stage-pull", style: { animationDelay: `${i * 45}ms` } } : {};

function stamps(list: Stamp[], pal: Palette, a: Atlas, far: boolean, prefix: string): ReactNode {
  return list.map((s, i) => (
    <path
      key={`${prefix}${i}`}
      d={s.d}
      fill={far ? a.far.fill : paint(s.fill ?? "ink", pal)}
      opacity={s.opacity}
      stroke={s.edge ? a.puppet.gold : undefined}
      strokeWidth={s.edge ? 0.5 : undefined}
    />
  ));
}

/** A puppet in profile, planted on the rail: painted body with gold edges, a jointed arm, headgear, and the
 *  ornament cut through it, which shows the colour of the lamp. Held-back puppets are one dark, blurred shadow. */
export function PuppetShape({ actor, atlas, pal, blur, phase, index }: {
  actor: Actor; atlas: Atlas; pal: Palette; blur?: string; phase?: Phase; index: number;
}) {
  const far = actor.depth === "far";
  const costume = actor.costume ? atlas.costumes[actor.costume] : undefined;
  const look = costume ? (actor.female && costume.f ? costume.f : costume.m) : undefined;
  const fr = atlas.puppet;
  const [upper, fore] = fr.poses[actor.pose] ?? fr.poses[0] ?? [0, 0];
  const fill = far ? atlas.far.fill : (costume?.fill ?? "");
  const gold = fr.gold;
  const skin = far ? atlas.far.fill : fr.skin;
  const m = motion(phase, index);
  return (
    <g
      {...{ [actor.kind === "prop" ? "data-prop" : "data-puppet"]: actor.name }}
      data-kind={actor.kind}
      data-depth={actor.depth}
      data-costume={actor.costume}
      data-top={actor.top.toFixed(1)}
      data-bottom={THEATRE.plant.toFixed(1)}
      data-left={actor.left.toFixed(1)}
      data-right={actor.right.toFixed(1)}
      className={m.className}
      style={m.style}
      filter={far ? blur : undefined}
    >
      <g transform={`translate(${actor.x} ${THEATRE.plant}) scale(${actor.scale})`} opacity={actor.alpha}>
        {stamps(actor.back, pal, atlas, far, "b")}
        {look && costume && (
          <>
            <path d={look.body} fill={fill} stroke={gold} strokeWidth={0.5} />
            {look.sash && <path d={look.sash} fill={far ? fill : costume.trim} />}
            <g transform={`translate(${fr.arm.shoulder[0]} ${fr.arm.shoulder[1]}) rotate(${upper})`}>
              <path d={fr.arm.upper} fill={fill} stroke={gold} strokeWidth={0.4} />
              <g transform={`translate(0 ${fr.arm.elbow}) rotate(${fore})`}>
                <path d={fr.arm.fore} fill={skin} stroke={gold} strokeWidth={0.4} />
              </g>
            </g>
            <path d={fr.head} fill={skin} stroke={gold} strokeWidth={0.5} />
            <path d={look.head} fill={far ? fill : costume.cap} stroke={gold} strokeWidth={0.5} />
            <path data-perforation d={look.perf} fill={pal.lamp} opacity={far ? 0.55 : 0.95} />
          </>
        )}
        {stamps(actor.front, pal, atlas, far, "f")}
      </g>
      <Rods actor={actor} atlas={atlas} />
    </g>
  );
}

/** The control rods of an actor: they reach below the rail, where the puppeteer holds them. */
export function Rods({ actor, atlas }: { actor: Actor; atlas: Atlas }) {
  const y0 = THEATRE.railBottom;
  const y1 = y0 + actor.rod;
  const s = actor.scale;
  return (
    <g data-rod={actor.name} data-rod-bottom={y1.toFixed(1)}>
      <path d={`M${actor.x} ${y0}V${y1}`} stroke={atlas.stage.rod} strokeWidth={1.3} strokeLinecap="round" />
      {actor.costume && (
        <path d={`M${actor.x + 6 * s} ${y0}L${actor.x + 10 * s} ${y1 - 3}`} stroke={atlas.stage.rod} strokeWidth={0.8} strokeLinecap="round" />
      )}
    </g>
  );
}
