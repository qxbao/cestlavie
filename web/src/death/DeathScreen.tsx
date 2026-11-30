import { useCallback, useEffect, useRef, useState, type CSSProperties } from "react";
import type { GameApi } from "../api";
import { vi } from "../i18n";
import { portraitCostume } from "../portrait";
import { SceneView, type ScenePicture } from "../scene/SceneView";
import type { FeedItem, LifeRun } from "../useLifeRun";
import { Closing } from "./Closing";
import { CrossFade } from "./CrossFade";
import { Funeral } from "./Funeral";
import { useHelpLines } from "../safety";
import { pickMoments, type Moment } from "./highlights";
import { MemorialPortrait } from "./MemorialPortrait";
import { LifeRecord } from "./LifeRecord";
import { ShellMenu } from "../ShellMenu";
import { strings } from "./strings";
import "./death.css";
import { Icon } from "../ui/icons";

type Step = { kind: "moment"; index: number } | { kind: "funeral" } | { kind: "epitaph" } | { kind: "record" };

function lastLifePicture(feed: FeedItem[]): ScenePicture | undefined {
  for (const item of feed.toReversed()) {
    if (item.kind === "year" && item.year.picture && !item.year.realmId) return item.year.picture;
  }
  return undefined;
}

const days = new Intl.NumberFormat("vi-VN");

function Epitaph({ name, birthYear, deathYear, bornIn, restedIn, age, line }: {
  name: string; birthYear: number; deathYear: number; bornIn: string; restedIn: string; age: number; line: string;
}) {
  return (
    <div className="death-rise relative mx-auto w-full max-w-xl px-4 text-center">
      <div className="flex items-end justify-center gap-6">
        <span className="rite-candle !static" aria-hidden="true" />
        <h2 className="epitaph-name font-display text-4xl leading-tight text-gold md:text-6xl">{name}</h2>
        <span className="rite-candle !static" aria-hidden="true" />
      </div>
      <p className="mt-3 font-pixel text-3xl text-eggshell md:text-4xl">{birthYear} – {deathYear}</p>
      <div className="epitaph-rule mx-auto my-5 w-3/4" aria-hidden="true" />
      <dl className="grid gap-x-8 gap-y-2 text-sm sm:grid-cols-2">
        <div>
          <dt className="font-pixel text-lg text-fg-2">{strings.bornIn}</dt>
          <dd className="font-display text-xl">{bornIn}</dd>
        </div>
        <div>
          <dt className="font-pixel text-lg text-fg-2">{strings.restedIn}</dt>
          <dd className="font-display text-xl">{restedIn}</dd>
        </div>
      </dl>
      <p className="mt-4 text-fg-2">
        {age > 0 ? strings.daysLived(days.format(Math.round(age * 365.25))) : strings.lessThanYear}
      </p>
      {line && <p className="mt-6 font-display text-xl italic leading-snug md:text-2xl">{line}</p>}
    </div>
  );
}

function MomentScene({ moment, position, total }: { moment: Moment; position: number; total: number }) {
  const progress = total > 1 ? position / (total - 1) : 1;
  const style = { "--fade": (0.15 + progress * 0.65).toFixed(2), "--vignette": (0.3 + progress * 0.45).toFixed(2) } as CSSProperties;
  return (
    <div className="mx-auto w-full max-w-[640px] text-center">
      <p className="font-pixel text-xl text-fg-2">{strings.momentCount(position + 1, total)}</p>
      <figure className="death-frame mt-2" style={style}>
        <div className="death-scene">
          <SceneView picture={moment.picture} />
        </div>
      </figure>
      <p className="mt-4 font-pixel text-2xl text-gold">
        {moment.year} · {vi.sidePanels.age(moment.age)} · {moment.kicker}
      </p>
      <p className="death-rise mt-2 font-display text-xl italic leading-snug md:text-2xl">{moment.line}</p>
    </div>
  );
}

/**
 * A Life has ended, before Judgment (docs/ui-design.md §7): its last moments, the funeral, the epitaph, the life
 * record, then Bắc Đẩu's seal and the vàng-mã burn. The way to Judgment is always one tap away.
 */
/** onBranch opens a "what if" branch as a Soul already begun (no birth page). */
export function DeathScreen({ run, features, onBranch }: { run: LifeRun; features?: GameApi; onBranch?: (lifeId: string) => void }) {
  const life = run.life!;
  const { acknowledgeDeath } = run;
  const territory = run.shown?.residence?.territory ?? life.residence?.territory ?? run.snapshot?.residence?.territory ?? life.territory;
  const costume = portraitCostume(run.shown?.picture, territory, life.year, run.shown?.pictureTerritory);
  const deathPicture: ScenePicture = run.shown?.picture ?? lastLifePicture(run.feed) ?? { kind: "life" };
  const name = life.identity?.name || strings.anonymous;

  const { hideInShares } = useHelpLines(features, "");
  const moments = pickMoments(run.feed, life.livesLived, {
    year: life.year, age: life.age, line: life.deathLine, picture: deathPicture,
  }, run.kept, hideInShares);
  const short = life.age < 1;
  const steps: Step[] = short ? [{ kind: "epitaph" }] : [
    ...moments.map((_, index): Step => ({ kind: "moment", index })),
    { kind: "funeral" }, { kind: "epitaph" }, { kind: "record" },
  ];
  const [at, setAt] = useState(0);
  const [closing, setClosing] = useState(false);
  const step = steps[Math.min(at, steps.length - 1)]!;
  const last = at >= steps.length - 1;
  const recordAt = steps.findIndex((s) => s.kind === "record");
  const nextButton = useRef<HTMLButtonElement>(null);

  useEffect(() => { nextButton.current?.focus({ preventScroll: true }); }, [at, closing]);

  const advance = () => (last ? setClosing(true) : setAt((i) => i + 1));
  const skip = () => (recordAt >= 0 ? setAt(recordAt) : setClosing(true));
  const finish = useCallback(() => acknowledgeDeath(), [acknowledgeDeath]);

  const portrait = life.identity && (
    <MemorialPortrait sex={life.identity.sex} portrait={{
      age: life.age,
      work: run.shown?.work ?? life.work,
      ...costume,
    }} />
  );

  if (closing) {
    return (
      <main className="lacquer-ground flex min-h-0 flex-1 flex-col overflow-y-auto" aria-label={strings.ariaLabel}>
        <h1 className="sr-only">{strings.title}</h1>
        <Closing name={name} birthYear={life.birthYear} deathYear={life.year} onDone={finish} />
      </main>
    );
  }

  const stepName = step.kind === "moment" ? strings.steps.moments : strings.steps[step.kind];
  const interactive = step.kind !== "record";
  return (
    <main className="lacquer-ground flex min-h-0 flex-1 flex-col overflow-y-auto" aria-label={strings.ariaLabel}>
      <header className="relative flex items-center gap-3 px-4 pt-4 md:px-8">
        {portrait}
        <div>
          <h1 className="font-display text-2xl text-gold">{strings.title}</h1>
          <p className="text-sm text-fg-2">{stepName}</p>
        </div>
        <div className="ml-auto"><ShellMenu api={features} /></div>
      </header>
      {/* A tap anywhere on the scene is the same as the Next button, which holds the focus for the keyboard. */}
      <section
        aria-label={stepName}
        className={`flex flex-1 flex-col items-center justify-center py-4 md:px-8 ${interactive ? "cursor-pointer" : ""}`}
        onClick={interactive ? advance : undefined}
      >
        {step.kind === "moment" && (
          <CrossFade id={`m${step.index}`}>
            <MomentScene moment={moments[step.index]!} position={step.index} total={moments.length} />
          </CrossFade>
        )}
        {step.kind === "funeral" && (
          <Funeral faith={life.faith} picture={deathPicture} figures={life.figures} />
        )}
        {step.kind === "epitaph" && (
          <Epitaph name={name} birthYear={life.birthYear} deathYear={life.year} age={life.age}
            bornIn={life.territoryName} restedIn={life.residence?.territoryName || life.territoryName} line={life.deathLine} />
        )}
        {step.kind === "record" && (
          <div className="paper-sheet w-full max-w-4xl overflow-hidden rounded-2xl shadow-2xl">
            <LifeRecord life={life} moments={moments} features={features} onBranch={onBranch}
              portrait={{ age: life.age, work: run.shown?.work ?? life.work, ...costume }} />
          </div>
        )}
      </section>
      <footer className="sticky bottom-0 flex flex-wrap items-center justify-between gap-2 bg-surface/90 px-4 py-3 backdrop-blur md:px-8">
        <div className="flex flex-wrap items-center gap-2">
          {step.kind !== "record" && (
            <button type="button" className="btn btn-ghost" onClick={skip}>
              {strings.skip}
            </button>
          )}
          <button type="button" className="btn btn-ghost" onClick={finish}>
            {vi.afterlife.toJudgment}
          </button>
        </div>
        <button ref={nextButton} type="button" className="btn btn-primary px-6" onClick={advance}>
          {step.kind === "record" || (short && last) ? strings.record.close : <>{strings.next}<Icon name="next" /></>}
        </button>
      </footer>
    </main>
  );
}
