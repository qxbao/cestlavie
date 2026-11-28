import type { ReactNode } from "react";
import { vi } from "../i18n";
import { SPEEDS, type LifeRun } from "../useLifeRun";
import { canChi } from "./canChi";
import { play } from "./strings";

function Icon({ kind }: { kind: "play" | "pause" | "skip" }) {
  const shapes = {
    play: <path d="M4 2h2v2h2v2h2v2H8v2H6v2H4z" />,
    pause: <path d="M3 2h3v10H3zM8 2h3v10H8z" />,
    skip: <path d="M2 2h2v2h2v2h2V2h2v10H8V8H6v2H4v2H2z" />,
  };
  return <svg aria-hidden="true" viewBox="0 0 14 14" width="14" height="14" fill="currentColor" shapeRendering="crispEdges">{shapes[kind]}</svg>;
}

/** The sticky HUD: Age (VT323, rolls on change), year and place, play/pause, speeds, next decision, Auto and the
 *  progress from birth to the life expectancy at birth. In the Afterlife the Realm name and Realm year show in gold. */
export function Hud({ run, inAfterlife, age, year, realmName, kalpa, place, lifeExpectancy }: {
  run: LifeRun; inAfterlife: boolean; age: number; year: number; realmName?: string; kalpa: number;
  place?: string; lifeExpectancy: number;
}) {
  const percent = lifeExpectancy > 0 ? Math.min(100, Math.max(0, (age / lifeExpectancy) * 100)) : 0;
  const shownNumber = inAfterlife ? year : age;
  return (
    <header aria-label={play.hud.label} className="hud sticky top-0 z-30">
      <div className="mx-auto flex w-full max-w-[1440px] flex-wrap items-center gap-x-4 gap-y-2 px-3 pt-2 pb-2 lg:px-6">
        <div className="flex min-w-0 items-end gap-3">
          <span key={shownNumber} className={`age-number age-roll text-[56px] lg:text-[88px] ${inAfterlife ? "text-gold" : "text-fg"}`}>
            {shownNumber}
          </span>
          <div className="min-w-0 pb-0.5 leading-tight">
            {inAfterlife ? (
              <p className="font-display text-lg font-bold text-gold">{`${realmName ?? ""} · ${vi.afterlife.yearInRealm} ${year}`}</p>
            ) : (
              <>
                <p className="font-pixel text-2xl">{play.hud.age}<span className="mx-2 text-fg-2">·</span>{year}
                  <span className="mx-2 text-fg-2">·</span><span className="font-display text-lg italic">{canChi(year)}</span></p>
                {place && <p className="truncate text-sm text-fg-2">{place}</p>}
              </>
            )}
            {kalpa > 1 && <p className="text-xs text-fg-2">{vi.cycle.kalpa} {kalpa}</p>}
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2 lg:ml-auto">
          <button type="button" className="pixel-btn" aria-label={run.paused ? play.hud.resume : play.hud.pause} onClick={run.togglePause}>
            <Icon kind={run.paused ? "play" : "pause"} />
          </button>
          <div className="pixel-btn-group" role="group" aria-label={play.hud.speed}>
            {SPEEDS.map((s) => (
              <button key={s} type="button" className="pixel-btn px-2" aria-pressed={run.speed === s} onClick={() => run.setSpeed(s)}>
                {s}×
              </button>
            ))}
          </div>
          <button type="button" className="pixel-btn" aria-label={vi.controls.nextDecision} title={vi.controls.nextDecision}
            disabled={!run.canSkip} onClick={run.skipToDecision}>
            <Icon kind="skip" />
          </button>
          {/* Releasing the stop button after pointerdown cancels auto without activating its replacement. */}
          {run.auto ? (
            <button key="stop-auto" type="button" className="pixel-btn" data-primary data-text onClick={run.stopAuto}>
              {vi.controls.stopAuto}
            </button>
          ) : (
            <button key="start-auto" type="button" className="pixel-btn" data-text disabled={!run.canStartAuto} onClick={run.startAuto}>
              {vi.controls.auto}
            </button>
          )}
        </div>
      </div>
      {!inAfterlife && lifeExpectancy > 0 && (
        <div role="progressbar" aria-label={play.hud.progress(age, Math.round(lifeExpectancy))} aria-valuemin={0}
          aria-valuemax={Math.round(lifeExpectancy)} aria-valuenow={Math.min(age, Math.round(lifeExpectancy))} className="progress-track">
          <div className="progress-fill" style={{ width: `${percent}%` }} />
        </div>
      )}
    </header>
  );
}

/** The strip under the HUD: Spend & invest, the history-notes toggle and Share (a slot). */
export function Toolbar({ spend, notes, children }: {
  spend?: ReactNode; notes?: ReactNode; children?: ReactNode;
}) {
  if (!spend && !notes && !children) return null;
  return <div className="flex flex-wrap items-center gap-x-4 gap-y-2">{spend}{notes}{children}</div>;
}
