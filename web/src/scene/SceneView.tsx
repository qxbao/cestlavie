import { useId, type ReactNode } from "react";
import { atlas as defaultAtlas, STAGE, type Atlas, type Layer, type Palette, type Paint, type Stamp } from "./atlas";

/** What the engine sends for a year or card (the Picture message). Every name is looked up in the atlas;
 *  nothing here knows a Territory, a Realm or a Role. */
export interface ScenePicture {
  kind: string; // life | afterlife | crossing
  setting?: string;
  era?: string;
  time?: string;
  season?: string;
  weather?: string;
  figures?: { role: string; age: number }[];
  props?: string[];
  overlays?: string[];
  realm?: string;
  depth?: number;
  soul?: { role?: string; rank?: string };
  ghostly?: boolean;
}

/** Layers drawn over the sky, furthest first; `data-layer` names each group. */
const DEPTH_GROUP = ["far", "mid", "mid", "near"] as const;

function paint(p: Paint, pal: Palette): string {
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

function stampPath(s: Stamp, pal: Palette, key: string, at?: [number, number, number]): ReactNode {
  const transform = at ? `translate(${at[0]} ${at[1]}) scale(${at[2]})` : undefined;
  return <path key={key} d={s.d} transform={transform} fill={paint(s.fill ?? "ink", pal)} opacity={s.opacity} />;
}

function layerPath(l: Layer, pal: Palette, key: string, dy = 0): ReactNode {
  return <path key={key} d={l.d} transform={dy ? `translate(0 ${dy})` : undefined} fill={pal.layers[l.depth]} />;
}

function figureScale(a: Atlas, age: number): number {
  return (a.ageScale.find((s) => age <= s.upTo) ?? a.ageScale[a.ageScale.length - 1])?.scale ?? 1;
}

/** A layered paper-cut scene: flat silhouette layers stacked in depth, composed from a Picture and an atlas. */
export function SceneView({ picture, atlas = defaultAtlas, className }: { picture: ScenePicture; atlas?: Atlas; className?: string }) {
  const gradient = useId();
  const realm = picture.realm ? atlas.realms[picture.realm] : undefined;
  const paletteKey = realm?.palette ?? (picture.kind === "afterlife" ? atlas.fallbackPalette : (picture.time ?? "day"));
  const pal = atlas.palettes[paletteKey] ?? atlas.palettes[atlas.fallbackPalette];
  if (!pal) return null;

  const layers: Layer[] = realm
    ? realm.layers
    : [...(atlas.settings[picture.setting ?? ""] ?? atlas.settings[atlas.fallbackSetting] ?? []), ...(atlas.eras[picture.era ?? ""] ?? [])];
  const byGroup = (group: (typeof DEPTH_GROUP)[number]) => layers.filter((l) => DEPTH_GROUP[l.depth] === group);
  const tiers = realm?.tier ? Array.from({ length: Math.min(picture.depth ?? 0, 6) }, (_, i) => i) : [];

  const people = (picture.figures ?? []).slice(0, 8);
  const gap = Math.min(30, 190 / Math.max(people.length, 1));
  const x0 = 160 - ((people.length - 1) * gap) / 2;
  const props = (picture.props ?? []).filter((p) => atlas.props[p]);
  const soul = picture.soul ? (atlas.souls[picture.soul.rank ?? ""] ?? atlas.souls[picture.soul.role ?? ""] ?? atlas.souls.wanderer) : undefined;
  const ghostly = !!picture.ghostly;
  const season = picture.season ? atlas.seasons[picture.season] : undefined;
  const weather = picture.weather ? atlas.weather[picture.weather] : undefined;
  const overlays = (picture.overlays ?? []).flatMap((o) => (atlas.overlays[o] ? [[o, atlas.overlays[o]] as const] : []));
  const ground = STAGE.ground + 12;

  return (
    <svg
      viewBox={`0 0 ${STAGE.w} ${STAGE.h}`}
      preserveAspectRatio="xMidYMid slice"
      aria-hidden="true"
      className={className}
      data-scene={picture.kind}
      data-palette={paletteKey}
      data-ghostly={ghostly || undefined}
    >
      <defs>
        <linearGradient id={gradient} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor={pal.sky[0]} />
          <stop offset="1" stopColor={pal.sky[1]} />
        </linearGradient>
      </defs>
      <g opacity={ghostly ? atlas.ghost.sceneOpacity : 1}>
        <g data-layer="sky">
          <rect width={STAGE.w} height={STAGE.h} fill={`url(#${gradient})`} />
          <circle cx="262" cy="26" r={realm ? 16 : 9} fill={pal.sun} />
          {season && <rect width={STAGE.w} height={STAGE.h} fill={season.tint} opacity={season.opacity} />}
        </g>
        <g data-layer="far">{byGroup("far").map((l, i) => layerPath(l, pal, `f${i}`))}</g>
        <g data-layer="mid">{byGroup("mid").map((l, i) => layerPath(l, pal, `m${i}`))}</g>
        <g data-layer="near">
          {byGroup("near").map((l, i) => layerPath(l, pal, `n${i}`))}
          {realm?.tier && tiers.map((i) => layerPath(realm.tier as Layer, pal, `t${i}`, i * 5))}
        </g>
        {(people.length > 0 || props.length > 0) && (
          <g data-layer="figures">
            {props.map((p, i) => (
              <g key={`p${i}`} data-prop={p}>
                {(atlas.props[p] ?? []).map((s, j) => stampPath(s, pal, `p${i}-${j}`, [30 + i * 36, ground, 1]))}
              </g>
            ))}
            {people.map((f, i) => (
              <g key={`f${i}`} data-figure={f.role}>
                {(atlas.figures[f.role] ?? atlas.figures.default ?? []).map((s, j) =>
                  stampPath(s, pal, `f${i}-${j}`, [x0 + i * gap, ground, figureScale(atlas, f.age)]),
                )}
              </g>
            ))}
          </g>
        )}
        {soul && (
          <g data-layer="soul" opacity={ghostly ? atlas.ghost.soulAlpha : soul.alpha}>
            {soul.parts.map((s, i) => stampPath(s, pal, `s${i}`, [ghostly ? 118 : 160, ground, 1.2]))}
          </g>
        )}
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
      {ghostly && (
        <g data-layer="tint">
          <rect width={STAGE.w} height={STAGE.h} fill={atlas.ghost.tint} opacity={atlas.ghost.tintOpacity} />
        </g>
      )}
    </svg>
  );
}
