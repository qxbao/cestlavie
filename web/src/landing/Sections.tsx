import { useQuery } from "@tanstack/react-query";
import { useLayoutEffect, useMemo, useRef, useState, type CSSProperties } from "react";
import type { Api } from "../api";
import type { SoulSummary } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { blit } from "../scene/blit";
import { composePortrait } from "../scene/composePortrait";
import type { IndexedFrame } from "../scene/raster";
import { ConfirmDialog } from "../ui/Notice";
import { landingText } from "./strings";
import { Icon } from "../ui/icons";

function PixelPortrait({ frame, alt, className }: { frame: IndexedFrame; alt?: string; className: string }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  useLayoutEffect(() => {
    if (canvas.current) blit(canvas.current, frame);
  }, [frame]);
  return <canvas ref={canvas} width={48} height={48} className={`pixel-image ${className}`}
    role={alt ? "img" : undefined} aria-label={alt} aria-hidden={alt ? undefined : true} />;
}

const stageText = (stage: string) => landingText.stages[stage] ?? landingText.stages.life;

/** Tiếp tục: one card for each running Soul, with its delete (asked twice) and, when outdated, its restart. */
export function ContinueCards({ souls, busy, max, onResume, onRemove, onRestart }: {
  souls: readonly { soul: SoulSummary; no: number }[]; busy: boolean; max: number;
  onResume: (id: string) => void; onRemove: (id: string) => void; onRestart: (id: string) => void;
}) {
  const wanderer = useMemo(() => composePortrait({ kind: "soul" }), []);
  const [asking, setAsking] = useState("");
  if (souls.length === 0) return null;
  const t = landingText.souls;
  return (
    <section aria-labelledby="landing-continue" className="space-y-3">
      <div>
        <h2 id="landing-continue" className="panel-title text-3xl">{landingText.continueTitle}</h2>
        <p className="text-fg-2">{landingText.continueHint} · {t.count(souls.length, max)}</p>
      </div>
      <ul className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,20rem),1fr))] gap-4">
        {souls.map(({ soul }, i) => (
          <li key={soul.lifeId} className="panel landing-rise flex min-w-0 flex-wrap items-center gap-4 p-4" style={{ "--n": i } as CSSProperties}>
            <PixelPortrait frame={wanderer} className={`w-16 shrink-0 rounded-lg bg-lacquer${soul.outdated ? " opacity-50" : ""}`} />
            <div className="min-w-[9rem] flex-1">
              <p id={`soul-${soul.lifeId}`} className="panel-title">
                {soul.name || landingText.soulOrigin(soul.territoryName, soul.birthYear)}{soul.outdated && <span className="ml-2 text-sm text-son">{t.outdated}</span>}
              </p>
              <p className="text-sm">{landingText.lifeNo(soul.livesLived)} · {stageText(soul.stage)}</p>
              <p className="truncate text-sm text-fg-2">{landingText.bornAt(soul.birthYear, soul.territoryName)}</p>
            </div>
            {soul.outdated && <p className="w-full text-sm text-fg-2">{t.outdatedNote}</p>}
            {asking === soul.lifeId && (
              <ConfirmDialog title={t.removeTitle(soul.name || landingText.soulOrigin(soul.territoryName, soul.birthYear))} confirm={t.remove} busy={busy}
                onCancel={() => setAsking("")} onConfirm={() => { setAsking(""); onRemove(soul.lifeId); }}>
                {t.removeBody}
              </ConfirmDialog>
            )}
            <div className="flex shrink-0 flex-wrap gap-2">
                {soul.outdated ? (
                  <button type="button" className="btn btn-ghost" disabled={busy} title={t.restartNote}
                    aria-describedby={`soul-${soul.lifeId}`} onClick={() => onRestart(soul.lifeId)}><Icon name="restart" />{t.restart}</button>
                ) : (
                  <button type="button" className="btn btn-ghost" disabled={busy}
                    aria-describedby={`soul-${soul.lifeId}`} onClick={() => onResume(soul.lifeId)}><Icon name="resume" />{vi.cycle.continue}</button>
                )}
                <button type="button" className="btn btn-ghost" disabled={busy}
                  aria-describedby={`soul-${soul.lifeId}`} onClick={() => setAsking(soul.lifeId)}><Icon name="remove" />{t.remove}</button>
            </div>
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
      <h2 id="landing-loop" className="panel-title text-3xl">{landingText.loop.title}</h2>
      <ol className="grid items-stretch gap-6 md:grid-cols-3">
        {landingText.loop.steps.map((step, i) => (
          <li key={step.name} className="panel loop-step landing-rise min-w-0 p-5" style={{ "--n": i } as CSSProperties}>
            <p className="flex items-center gap-3 font-display text-2xl font-bold">
              <span className="loop-no" aria-hidden="true">{i + 1}</span>
              <span className="sr-only">{i + 1}. </span>{step.name}
            </p>
            <p className="mt-3 leading-relaxed text-fg-2">{step.text}</p>
          </li>
        ))}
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
          <h2 id="landing-shelf" className="panel-title text-3xl">{landingText.shelf.title}</h2>
          <p className="text-fg-2">{landingText.shelf.hint}</p>
        </div>
        <button type="button" className="btn btn-ghost" onClick={onChronicle}><Icon name="chronicle" />{vi.chronicle.title}</button>
      </div>
      <div className="panel px-5 pt-5">
        {lives.length === 0 ? (
          <p className="pb-4 text-fg-2">{landingText.shelf.empty}</p>
        ) : (
          <ul className="flex flex-wrap items-end gap-3 pb-2">
            {lives.map((life, i) => (
              <li key={`${life.no}-${life.birthYear}-${i}`} className="shrink-0">
                <PixelPortrait frame={frames[i]!} className="w-28 rounded-lg sm:w-36" alt={landingText.shelf.portrait(life.no, life.birthYear)} />
              </li>
            ))}
          </ul>
        )}
        <div className="shelf-rail -mx-1 mb-5" aria-hidden="true" />
      </div>
    </section>
  );
}
