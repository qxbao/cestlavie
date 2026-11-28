import type { CSSProperties } from "react";
import type { GameApi } from "../api";
import { vi } from "../i18n";
import { StartSoulForm } from "../landing/Landing";
import { ShellMenu } from "../ShellMenu";
import type { LifeRun } from "../useLifeRun";
import { strings } from "./strings";
import "./death.css";

const MOTES = Array.from({ length: 22 }, (_, i) => ({
  left: 6 + ((i * 41) % 88),
  top: 45 + ((i * 29) % 45),
  delay: (i % 11) * 0.65,
  drift: ((i * 47) % 90) - 45,
}));

/**
 * The end of a Soul, Dissolution or Abiding: a solemn lacquer page in gold type. Dissolution lets the Soul
 * scatter into motes; Abiding rests it in a steady halo.
 */
export function EndScreen({ run, onChronicle, features }: { run: LifeRun; onChronicle: () => void; features?: GameApi }) {
  const dissolved = !run.abided;
  const life = run.life;
  const title = dissolved ? vi.afterlife.dissolvedTitle : vi.afterlife.abidedTitle;
  const buttonClass = "btn btn-ghost";
  return (
    <main className="lacquer-ground relative flex min-h-0 flex-1 flex-col items-center justify-center overflow-y-auto px-6 py-10 text-center" aria-label={title}>
      <div className="absolute right-3 top-3 z-20"><ShellMenu api={features} /></div>
      {dissolved ? (
        <div className="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden="true">
          {MOTES.map((m, i) => (
            <span key={i} className="mote" style={{ left: `${m.left}%`, top: `${m.top}%`, animationDelay: `${m.delay}s`, "--drift": `${m.drift}px` } as CSSProperties} />
          ))}
        </div>
      ) : (
        <div className="halo pointer-events-none absolute left-1/2 top-1/2 size-[min(90vw,34rem)] -translate-x-1/2 -translate-y-1/2" aria-hidden="true" />
      )}
      <div className="relative z-10 flex max-w-xl flex-col items-center">
        <p className="font-pixel text-2xl text-fg-2">{dissolved ? strings.end.dissolvedLine : strings.end.abidedLine}</p>
        <h1 className={`mt-3 font-display text-4xl font-medium text-gold md:text-6xl ${dissolved ? "dissolve-text" : "death-rise"}`}>{title}</h1>
        <div className="epitaph-rule my-6 w-2/3" aria-hidden="true" />
        <p className="font-display text-xl italic leading-snug md:text-2xl">
          {dissolved ? life?.judgment?.text : vi.afterlife.abidedText}
        </p>
        {life && (
          <p className="mt-5 text-sm text-fg-2">
            {life.identity?.name && <>{life.identity.name} · </>}
            {strings.end.livesLived(life.livesLived)}
            {life.kalpa > 1 && ` · ${strings.end.kalpaLine(life.kalpa)}`}
          </p>
        )}
        <div className="mt-10 flex flex-wrap items-end justify-center gap-3">
          <StartSoulForm title={vi.afterlife.newSoul} busy={run.busy} onStart={run.start} />
          <button type="button" className={buttonClass} onClick={onChronicle}>{vi.chronicle.title}</button>
          <button type="button" className={buttonClass} onClick={run.leave}>{vi.cycle.toList}</button>
        </div>
      </div>
    </main>
  );
}
