import { useEffect, useId, useState, useSyncExternalStore, type ReactNode } from "react";
import { atlas as defaultAtlas, STAGE, THEATRE, type Atlas, type Layer, type Palette, type Stamp } from "./atlas";
import { castOf } from "./cast";
import type { ScenePicture } from "./picture";
import { paint, PuppetShape, type Phase } from "./Puppet";
import { sceneDescription } from "./description";

export type { ScenePicture } from "./picture";

/** Layers drawn over the sky, furthest first; `data-layer` names each group. */
const DEPTH_GROUP = ["far", "mid", "mid", "near"] as const;

/** The backdrop is painted on the screen cloth: the 320 × 120 painting scaled to fill the lit screen. */
const BACKDROP = (() => {
  const s = THEATRE.screen;
  const k = s.h / STAGE.h;
  return `translate(${s.x + (s.w - STAGE.w * k) / 2} ${s.y}) scale(${k})`;
})();

/** How long pulled-down puppets stay in the DOM while they slide behind the rail. */
const PULL_MS = 360;

function stampPath(s: Stamp, pal: Palette, key: string, at?: [number, number, number]): ReactNode {
  const transform = at ? `translate(${at[0]} ${at[1]}) scale(${at[2]})` : undefined;
  return <path key={key} d={s.d} transform={transform} fill={paint(s.fill ?? "ink", pal)} opacity={s.opacity} />;
}

function layerPath(l: Layer, pal: Palette, key: string, dy = 0): ReactNode {
  return <path key={key} d={l.d} transform={dy ? `translate(0 ${dy})` : undefined} fill={pal.layers[l.depth]} />;
}

const motionQuery = "(prefers-reduced-motion: reduce)";

function reducedMotion(): boolean {
  return window.matchMedia?.(motionQuery).matches ?? false;
}

function subscribeToMotion(change: () => void) {
  const media = window.matchMedia?.(motionQuery);
  media?.addEventListener("change", change);
  return () => media?.removeEventListener("change", change);
}

/** The signature of what stands on the stage: when it changes, the old puppets are pulled down and new ones planted. */
function signature(p: ScenePicture, turn: string | number | undefined): string {
  return JSON.stringify([turn, p.kind, p.costume, p.focal, p.figures, p.props, p.soul, p.ghostly, p.realm]);
}

/** Keeps the previous picture for a moment so its puppets can leave while the new ones are planted. */
function useStaging(picture: ScenePicture, turn: string | number | undefined, still: boolean) {
  const sig = signature(picture, turn);
  const [st, setSt] = useState<{ sig: string; picture: ScenePicture; out: ScenePicture | null }>({ sig, picture, out: null });
  if (st.sig !== sig) setSt({ sig, picture, out: still ? null : st.picture });
  useEffect(() => {
    if (!st.out) return;
    const t = setTimeout(() => setSt((s) => (s.sig === st.sig ? { ...s, out: null } : s)), PULL_MS);
    return () => clearTimeout(t);
  }, [st.out, st.sig]);
  return st;
}

/** A shadow-puppet stage: a lit screen with a painted backdrop, puppets planted on the rail in front of it, the
 *  gunungan on both sides and the audience below. Everything is looked up in the atlas by the names of the Picture;
 *  nothing here knows a Territory, a Realm or a Role. */
export function SceneView({ picture, atlas = defaultAtlas, className, turn, still = false, realmName, endOfWorlds = false }: {
  picture: ScenePicture;
  atlas?: Atlas;
  className?: string;
  /** Changes with every new year: the puppets are replanted and the lamp flares. */
  turn?: string | number;
  /** Fast play: no stage transitions. */
  still?: boolean;
  realmName?: string;
  endOfWorlds?: boolean;
}) {
  const uid = useId().replace(/[^a-zA-Z0-9]/g, "");
  const reduce = useSyncExternalStore(subscribeToMotion, reducedMotion);
  const staticStage = still || reduce;
  const staging = useStaging(picture, turn, staticStage);
  const realm = picture.realm ? atlas.realms[picture.realm] : undefined;
  const paletteKey = realm?.palette ?? (picture.kind === "afterlife" ? atlas.fallbackPalette : (picture.time ?? "day"));
  const pal = atlas.palettes[paletteKey] ?? atlas.palettes[atlas.fallbackPalette];
  if (!pal) return null;

  const layers: Layer[] = realm
    ? realm.layers
    : [...(atlas.settings[picture.setting ?? ""] ?? atlas.settings[atlas.fallbackSetting] ?? []), ...(atlas.eras[picture.era ?? ""] ?? [])];
  const byGroup = (group: (typeof DEPTH_GROUP)[number]) => layers.filter((l) => DEPTH_GROUP[l.depth] === group);
  const tiers = realm?.tier ? Array.from({ length: Math.min(picture.depth ?? 0, 6) }, (_, i) => i) : [];
  const ghostly = !!picture.ghostly;
  const season = picture.season ? atlas.seasons[picture.season] : undefined;
  const weather = picture.weather ? atlas.weather[picture.weather] : undefined;
  const overlays = (picture.overlays ?? []).flatMap((o) => (atlas.overlays[o] ? [[o, atlas.overlays[o]] as const] : []));

  const st = atlas.stage;
  const sc = THEATRE.screen;
  const id = (n: string) => `${uid}-${n}`;
  const url = (n: string) => `url(#${id(n)})`;
  const cast = castOf(picture, atlas);
  const leaving = !staticStage && staging.out ? castOf(staging.out, atlas) : [];
  const phased = !staticStage;
  const { title, description } = sceneDescription(picture, realmName, endOfWorlds);
  const inPhase: Phase | undefined = phased ? "in" : undefined;
  const gun = st.gunungan;

  const renderCast = (list: ReturnType<typeof castOf>, phase: Phase | undefined, tag: string) => (
    <g key={tag} data-stage-cast={tag}>
      {list.map((actor, i) => (
        <PuppetShape key={actor.key} actor={actor} atlas={atlas} pal={pal} blur={url("blur")} phase={phase} index={i} />
      ))}
    </g>
  );

  const gunungan = (mirror: boolean) => (
    <g data-gunungan={mirror ? "right" : "left"} transform={mirror ? `translate(${THEATRE.w} 0) scale(-1 1)` : undefined}>
      <path d={gun.body} fill={gun.fill} stroke={gun.edge} strokeWidth={1} />
      <path d={gun.inner} fill="none" stroke={gun.edge} strokeWidth={0.7} />
      <path d={gun.perf} fill={pal.lamp} opacity={0.95} />
    </g>
  );

  return (
    <svg
      viewBox={`0 0 ${THEATRE.w} ${THEATRE.h}`}
      preserveAspectRatio="xMidYMid meet"
      role="img"
      aria-labelledby={id("title")}
      aria-describedby={id("description")}
      className={`stage ${className ?? ""}`}
      data-scene={picture.kind}
      data-palette={paletteKey}
      data-ghostly={ghostly || undefined}
      data-still={staticStage || undefined}
      data-lamp={pal.lamp}
    >
      <title id={id("title")}>{title}</title>
      <desc id={id("description")}>{description}</desc>
      <defs>
        <radialGradient id={id("cloth")} cx="0.5" cy="0.5" r="0.75">
          <stop offset="0" stopColor={st.cloth[0]} />
          <stop offset="1" stopColor={st.cloth[1]} />
        </radialGradient>
        <radialGradient id={id("glow")} cx="0.5" cy="0.5" r="0.5">
          <stop offset="0" stopColor={pal.lamp} stopOpacity="0.95" />
          <stop offset="0.55" stopColor={pal.lamp} stopOpacity="0.4" />
          <stop offset="1" stopColor={pal.lamp} stopOpacity="0" />
        </radialGradient>
        <radialGradient id={id("vignette")} cx="0.5" cy="0.45" r="0.7">
          <stop offset="0.6" stopColor={st.dark} stopOpacity="0" />
          <stop offset="1" stopColor={st.dark} stopOpacity="0.55" />
        </radialGradient>
        <linearGradient id={id("sky")} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor={pal.sky[0]} />
          <stop offset="1" stopColor={pal.sky[1]} />
        </linearGradient>
        <clipPath id={id("clip")}>
          <rect x={sc.x} y={sc.y} width={sc.w} height={sc.h} rx="3" />
        </clipPath>
        <filter id={id("blur")} x="-40%" y="-40%" width="180%" height="180%">
          <feGaussianBlur stdDeviation={atlas.far.blur} />
        </filter>
        <filter id={id("soft")} x="-10%" y="-30%" width="120%" height="160%">
          <feGaussianBlur stdDeviation="0.7" />
        </filter>
      </defs>

      <rect data-layer="curtain" width={THEATRE.w} height={THEATRE.h} fill={st.dark} />

      <g data-layer="screen" clipPath={url("clip")}>
        <g opacity={ghostly ? atlas.ghost.sceneOpacity : 1}>
          <rect x={sc.x} y={sc.y} width={sc.w} height={sc.h} fill={url("cloth")} />
          <g data-layer="sky">
            <rect x={sc.x} y={sc.y} width={sc.w} height={sc.h} fill={url("sky")} opacity={st.skyOpacity} />
          </g>
          <g transform={BACKDROP} opacity={0.88}>
            <circle cx="262" cy="26" r={realm ? 16 : 9} fill={pal.sun} data-layer="sun" />
            {season && <rect width={STAGE.w} height={STAGE.h} fill={season.tint} opacity={season.opacity} />}
            <g data-layer="far">{byGroup("far").map((l, i) => layerPath(l, pal, `f${i}`))}</g>
            <g data-layer="mid">{byGroup("mid").map((l, i) => layerPath(l, pal, `m${i}`))}</g>
            <g data-layer="near">
              {byGroup("near").map((l, i) => layerPath(l, pal, `n${i}`))}
              {realm?.tier && tiers.map((i) => layerPath(realm.tier as Layer, pal, `t${i}`, i * 5))}
            </g>
            {weather && (
              <g data-layer="weather" data-weather={picture.weather}>
                {weather.wash && stampPath(weather.wash, pal, "w")}
              </g>
            )}
            {overlays.map(([name, o]) => (
              <g key={name} data-layer="overlay" data-overlay={name}>
                {o.wash && stampPath(o.wash, pal, "wash")}
                {o.at.flatMap((at, i) => o.parts.map((s, j) => stampPath(s, pal, `${i}-${j}`, at)))}
              </g>
            ))}
          </g>
          <ellipse data-layer="lamp" className="stage-lamp" cx={THEATRE.w / 2} cy="74" rx="190" ry="120" fill={url("glow")} />
          <ellipse key={`flare-${turn ?? ""}`} className="stage-flare" cx={THEATRE.w / 2} cy="74" rx="150" ry="100" fill={url("glow")} opacity="0" />
          <rect x={sc.x} y={sc.y} width={sc.w} height={sc.h} fill={url("vignette")} />
        </g>
      </g>

      <g data-layer="gunungan">
        {gunungan(false)}
        {gunungan(true)}
      </g>

      <g data-layer="puppets" opacity={ghostly ? atlas.ghost.sceneOpacity : 1}>
        {leaving.length > 0 && renderCast(leaving, "out", `out-${staging.sig}`)}
        {renderCast(cast, inPhase, `in-${staging.sig}`)}
      </g>

      <g data-layer="rail">
        <path d={st.rail.trunk} fill={st.rail.fill} stroke={st.rail.line} strokeWidth={0.8} />
        <path d={st.rail.grain} stroke={st.rail.line} strokeWidth={0.5} opacity={0.6} fill="none" />
      </g>

      <g data-layer="audience" filter={url("soft")}>
        <path d={st.audience.d} fill={st.audience.fill} />
      </g>

      {ghostly && (
        <g data-layer="tint">
          <rect x={sc.x} y={sc.y} width={sc.w} height={sc.h} fill={atlas.ghost.tint} opacity={atlas.ghost.tintOpacity} />
        </g>
      )}
    </svg>
  );
}
