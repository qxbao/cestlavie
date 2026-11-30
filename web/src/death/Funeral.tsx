import type { CSSProperties } from "react";
import type { Figure } from "../gen/cestlavie/v1/life_pb";
import { label, vi } from "../i18n";
import { SceneView, type ScenePicture } from "../scene/SceneView";
import { strings } from "./strings";

type Rite = keyof typeof strings.rites;
const FAITHS = Object.keys(strings.rites) as Rite[];
const riteOf = (faith: string): Rite => (FAITHS.includes(faith as Rite) ? (faith as Rite) : "other");

/** Incense wisps, candles or neither, by the Faith the funeral follows. */
const SMOKE = [18, 33, 52, 70, 84];
const CANDLES: Record<Rite, number[]> = {
  buddhist: [], folk: [], hindu: [], other: [], muslim: [], shinto: [],
  christian: [22, 38, 62, 78], jewish: [30, 70], none: [50],
};
const SMOKY: Rite[] = ["buddhist", "folk", "hindu", "other", "shinto"];

const MOURNER_ROLES = ["mother", "father", "sibling", "partner", "spouse", "child", "friend", "patron"];
const mourners = (figures: Figure[]) =>
  figures.filter((f) => f.alive && MOURNER_ROLES.includes(f.role)).sort((a, b) => b.attachment - a.attachment);

/** The funeral: the last Picture of the Life at night, an altar and the people who came, with the rite of its Faith. */
export function Funeral({ faith, picture, figures }: { faith: string; picture: ScenePicture; figures: Figure[] }) {
  const rite = riteOf(faith);
  const people = mourners(figures);
  const scene: ScenePicture = {
    ...picture,
    kind: "life",
    time: "night",
    props: ["altar"],
    overlays: [],
    focal: undefined,
    figures: people.slice(0, 5).map((f) => ({ role: f.role, age: f.age })),
  };
  return (
    <div className="mx-auto w-full max-w-[640px] text-center">
      <p className="font-pixel text-2xl text-gold">{strings.funeralFaith(label(vi.faiths, faith))}</p>
      <figure className="death-frame mt-3">
        <div className="death-scene" style={{ "--fade": 0.45 } as CSSProperties}>
          <SceneView picture={scene} />
        </div>
        <div className="rite-overlay" aria-hidden="true">
          {SMOKY.includes(rite) && SMOKE.map((left, i) => (
            <span key={left} className="rite-smoke" style={{ left: `${left}%`, animationDelay: `${i * 1.1}s` }} />
          ))}
          {CANDLES[rite].map((left, i) => (
            <span key={left} className="rite-candle" style={{ left: `${left}%`, animationDelay: `${i * 0.2}s` }} />
          ))}
        </div>
      </figure>
      <p className="death-rise mt-4 font-display text-xl italic leading-snug text-eggshell md:text-2xl">{strings.rites[rite]}</p>
      <p className="mt-2 text-sm text-fg-2">{people.length > 0 ? strings.mourners(people.length) : strings.noMourners}</p>
    </div>
  );
}
