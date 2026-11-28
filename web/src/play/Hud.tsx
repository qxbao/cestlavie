import { useEffect, useRef, type ReactNode } from "react";
import type { GameApi } from "../api";
import { vi } from "../i18n";
import { ShellMenu } from "../ShellMenu";
import { SPEEDS, type LifeRun } from "../useLifeRun";
import { canChi } from "./canChi";
import { play } from "./strings";

function Icon({ kind }: { kind: "play" | "pause" | "skip" }) {
  const shapes = {
    play: <path d="M4 2.8v8.4a.8.8 0 0 0 1.2.7l6.6-4.2a.8.8 0 0 0 0-1.4L5.2 2.1A.8.8 0 0 0 4 2.8z" />,
    pause: <><rect x="3" y="2" width="3" height="10" rx="1" /><rect x="8" y="2" width="3" height="10" rx="1" /></>,
    skip: <><path d="M2 2.8v8.4a.8.8 0 0 0 1.2.7l6-4.2a.8.8 0 0 0 0-1.4l-6-4.2A.8.8 0 0 0 2 2.8z" /><rect x="10" y="2" width="2.2" height="10" rx="1" /></>,
  };
  return <svg aria-hidden="true" viewBox="0 0 14 14" width="14" height="14" fill="currentColor">{shapes[kind]}</svg>;
}

/** The sticky HUD, one row on desktop: Age (VT323, rolls on change) | name, year and place | controls | "⋯" menu,
 *  with the progress from birth to the life expectancy at birth underneath. Mobile wraps the controls to a second
 *  row. In the Afterlife the Realm name and Realm year show in gold. */
export function Hud({ run, inAfterlife, age, year, name, realmName, kalpa, place, lifeExpectancy, features, menu }: {
  run: LifeRun; inAfterlife: boolean; age: number; year: number; name?: string; realmName?: string; kalpa: number;
  place?: string; lifeExpectancy: number; features?: GameApi; menu?: ReactNode;
}) {
  const fill = useRef<HTMLDivElement>(null);
  const { ticking, yearClock } = run;
  // Paint the clock's position after every render (frozen states), and every frame while it runs.
  useEffect(() => {
    const reduced = typeof window.matchMedia === "function" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const paint = () => {
      const p = yearClock.progress();
      if (fill.current) fill.current.style.transform = `scaleX(${reduced ? Math.floor(p * 4) / 4 : p})`;
    };
    paint();
    if (!ticking) return;
    let frame = requestAnimationFrame(function loop() {
      paint();
      frame = requestAnimationFrame(loop);
    });
    return () => cancelAnimationFrame(frame);
  });
  const percent = lifeExpectancy > 0 ? Math.min(100, Math.max(0, (age / lifeExpectancy) * 100)) : 0;
  const shownNumber = inAfterlife ? year : age;
  return (
    <header aria-label={play.hud.label} className="hud sticky top-0 z-30">
      <div className="mx-auto flex w-full max-w-[1440px] flex-wrap items-center gap-x-4 gap-y-2 px-4 py-1.5 lg:px-6">
        <div className="order-1 flex items-end gap-2">
          <span key={shownNumber} className={`age-number age-roll text-[48px] lg:text-[60px] ${inAfterlife ? "text-gold" : "text-fg"}`}>
            {shownNumber}
          </span>
          {!inAfterlife && <span className="pb-1 text-sm text-fg-2">{play.hud.age}</span>}
        </div>
        <div className="order-2 min-w-0 flex-1 leading-tight">
          {inAfterlife ? (
            <>
              <p className="truncate font-display text-[0.9375rem] font-bold text-gold">{`${realmName ?? ""} · ${vi.afterlife.yearInRealm} ${year}`}</p>
              {name && <p className="truncate text-[0.8125rem] text-fg-2">{name}</p>}
            </>
          ) : (
            <>
              <p className="truncate font-display text-[0.9375rem] font-bold">{name}</p>
              <p className="truncate text-[0.8125rem] text-fg-2">
                {year}<span className="mx-1.5">·</span><span className="italic">{canChi(year)}</span>
                {place && <><span className="mx-1.5">·</span><span>{place}</span></>}
              </p>
            </>
          )}
          {kalpa > 1 && <p className="text-xs text-fg-2">{vi.cycle.kalpa} {kalpa}</p>}
        </div>
        <div className="order-4 flex basis-full flex-wrap items-center gap-2 lg:order-3 lg:basis-auto">
          <button type="button" className="btn btn-ghost hud-icon" aria-label={run.paused ? play.hud.resume : play.hud.pause} onClick={run.togglePause}>
            <Icon kind={run.paused ? "play" : "pause"} />
          </button>
          <div className="flex gap-1 rounded-full bg-fg/5 p-0.5" role="group" aria-label={play.hud.speed}>
            {SPEEDS.map((s) => (
              <button key={s} type="button" className="pill" aria-pressed={run.speed === s} onClick={() => run.setSpeed(s)}>
                {s}×
              </button>
            ))}
          </div>
          <button type="button" className="btn btn-ghost hud-icon" aria-label={vi.controls.nextDecision} title={vi.controls.nextDecision}
            disabled={!run.canSkip} onClick={run.skipToDecision}>
            <Icon kind="skip" />
          </button>
          {/* Releasing the stop button after pointerdown cancels auto without activating its replacement. */}
          {run.auto ? (
            <button key="stop-auto" type="button" className="btn btn-primary hud-btn" onClick={run.stopAuto}>
              {vi.controls.stopAuto}
            </button>
          ) : (
            <button key="start-auto" type="button" className="btn btn-ghost hud-btn" disabled={!run.canStartAuto} onClick={run.startAuto}>
              {vi.controls.auto}
            </button>
          )}
        </div>
        <div className="order-3 lg:order-4">
          <ShellMenu api={features} label={play.menu}>{menu}</ShellMenu>
        </div>
      </div>
      {!inAfterlife && lifeExpectancy > 0 && (
        <div role="progressbar" aria-label={play.hud.progress(age, Math.round(lifeExpectancy))} aria-valuemin={0}
          aria-valuemax={Math.round(lifeExpectancy)} aria-valuenow={Math.min(age, Math.round(lifeExpectancy))} className="progress-track">
          <div className="progress-fill" style={{ width: `${percent}%` }} />
        </div>
      )}
      {/* The year clock: grows from 0 to the end of the year, frozen (never reset) by pause, speed changes, menus
          or an open card, and back to 0 only when the next year begins. */}
      <div className="year-track" aria-hidden="true" title={play.hud.yearClock}>
        <div ref={fill} className="year-fill" />
      </div>
    </header>
  );
}
