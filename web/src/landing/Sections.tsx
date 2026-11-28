import { useQuery } from "@tanstack/react-query";
import { useLayoutEffect, useMemo, useRef, type CSSProperties } from "react";
import type { Api } from "../api";
import type { SoulSummary } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { blit } from "../scene/blit";
import { composePortrait } from "../scene/composePortrait";
import type { IndexedFrame } from "../scene/raster";
import { landingText } from "./strings";

function PixelPortrait({ frame, alt, className }: { frame: IndexedFrame; alt?: string; className: string }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  useLayoutEffect(() => {
    if (canvas.current) blit(canvas.current, frame);
  }, [frame]);
  return <canvas ref={canvas} width={48} height={48} className={`pixel-image ${className}`}
    role={alt ? "img" : undefined} aria-label={alt} aria-hidden={alt ? undefined : true} />;
}

const stageText = (stage: string) => landingText.stages[stage] ?? landingText.stages.life;

/** Tiếp tục: one card for each running Soul. */
export function ContinueCards({ souls, busy, onResume }: {
  souls: readonly { soul: SoulSummary; no: number }[]; busy: boolean; onResume: (id: string) => void;
}) {
  const wanderer = useMemo(() => composePortrait({ kind: "soul" }), []);
  if (souls.length === 0) return null;
  return (
    <section aria-labelledby="landing-continue" className="space-y-3">
      <div>
        <h2 id="landing-continue" className="font-display text-3xl font-bold">{landingText.continueTitle}</h2>
        <p className="text-fg-2">{landingText.continueHint}</p>
      </div>
      <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {souls.map(({ soul, no }, i) => (
          <li key={soul.lifeId} className="pixel-frame landing-rise flex min-w-0 flex-wrap items-center gap-3 p-3" style={{ "--n": i } as CSSProperties}>
            <PixelPortrait frame={wanderer} className="w-16 shrink-0 bg-lacquer" />
            <div className="min-w-[10rem] flex-1">
              <p id={`soul-${soul.lifeId}`} className="font-display text-xl font-bold leading-tight">{landingText.soulNo(no)}</p>
              <p className="text-sm">{landingText.lifeNo(soul.livesLived + 1)} · {stageText(soul.stage)}</p>
              <p className="truncate text-sm text-fg-2">{landingText.bornAt(soul.birthYear, soul.territoryName)}</p>
            </div>
            <button type="button" className="pixel-button shrink-0" disabled={busy}
              aria-describedby={`soul-${soul.lifeId}`} onClick={() => onResume(soul.lifeId)}>
              {vi.cycle.continue}
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** Luân hồi: the loop in three framed panels. */
export function LoopPanels() {
  return (
    <section aria-labelledby="landing-loop" className="space-y-3">
      <h2 id="landing-loop" className="font-display text-3xl font-bold">{landingText.loop.title}</h2>
      <ol className="grid items-stretch gap-3 md:grid-cols-[1fr_auto_1fr_auto_1fr]">
        {landingText.loop.steps.flatMap((step, i) => {
          const panel = (
            <li key={step.name} className="pixel-frame landing-rise p-4" style={{ "--n": i } as CSSProperties}>
              <p className="font-display text-2xl font-bold">{i + 1}. {step.name}</p>
              <p className="mt-1">{step.text}</p>
            </li>
          );
          return i < 2
            ? [panel, <li key={`${step.name}-arrow`} aria-hidden="true" className="landing-arrow mx-auto hidden h-6 w-9 self-center bg-son md:block" />]
            : [panel];
        })}
      </ol>
    </section>
  );
}

/** Kệ Kiếp: the portraits of past Lives standing in a row, linking to the Chronicle. */
export function LifeShelf({ api, onChronicle }: { api: Api; onChronicle: () => void }) {
  const chronicle = useQuery({ queryKey: ["chronicle"], queryFn: () => api.getChronicle({}), retry: false });
  const lives = useMemo(() => (chronicle.data?.souls ?? []).flatMap((soul) => soul.lives).slice(-12), [chronicle.data]);
  const frames = useMemo(() => lives.map((life) => life.identity
    ? composePortrait({ kind: "life", sex: life.identity.sex, age: life.age })
    : composePortrait({ kind: "soul" })), [lives]);
  return (
    <section aria-labelledby="landing-shelf" className="space-y-3">
      <div className="flex flex-wrap items-end justify-between gap-2">
        <div>
          <h2 id="landing-shelf" className="font-display text-3xl font-bold">{landingText.shelf.title}</h2>
          <p className="text-fg-2">{landingText.shelf.hint}</p>
        </div>
        <button type="button" className="pixel-outline" onClick={onChronicle}>{vi.chronicle.title}</button>
      </div>
      <div className="pixel-frame px-3 pt-3">
        {lives.length === 0 ? (
          <p className="pb-3 text-fg-2">{landingText.shelf.empty}</p>
        ) : (
          <ul className="flex flex-wrap items-end gap-1 pb-1">
            {lives.map((life, i) => (
              <li key={`${life.no}-${life.birthYear}-${i}`} className="shrink-0">
                <PixelPortrait frame={frames[i]!} className="w-20 sm:w-24" alt={landingText.shelf.portrait(life.no, life.birthYear)} />
              </li>
            ))}
          </ul>
        )}
        <div className="-mx-3 h-3 border-t-2 border-line bg-rule" />
      </div>
    </section>
  );
}
