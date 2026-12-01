import { useEffect, useRef, type ReactNode } from "react";
import type { GameApi } from "../api";
import { vi } from "../i18n";
import { ShellMenu } from "../ShellMenu";
import { SPEEDS, type LifeRun } from "../useLifeRun";
import { canChi } from "./canChi";
import { play } from "./strings";
import { SpeedSwitch } from "./SpeedSwitch";
import { Icon } from "../ui/icons";
import { prefersReducedMotion } from "../readingPreferences";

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
    const reduced = prefersReducedMotion();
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
        <div className="hud-controls order-4 flex basis-full items-center gap-2 lg:order-3 lg:basis-auto">
          <button type="button" className="btn btn-ghost hud-icon" aria-label={run.paused ? play.hud.resume : play.hud.pause} aria-keyshortcuts="Space"
            title={play.shortcuts.hint(run.paused ? play.hud.resume : play.hud.pause, "Space")} onClick={run.togglePause}>
            <Icon name={run.paused ? "play" : "pause"} filled />
          </button>
          <SpeedSwitch options={SPEEDS} value={run.speed} onChange={run.setSpeed} label={play.hud.speed} format={(s) => `${s}×`} />
          <button type="button" className="btn btn-ghost hud-icon" aria-label={vi.controls.nextDecision} title={play.shortcuts.hint(vi.controls.nextDecision, "N")} aria-keyshortcuts="N"
            disabled={!run.canSkip} onClick={run.skipToDecision}>
            <Icon name="nextDecision" filled />
          </button>
          {/* Releasing the stop button after pointerdown cancels auto without activating its replacement. */}
          {run.auto ? (
            <button key="stop-auto" type="button" className="btn btn-primary hud-btn" aria-keyshortcuts="A" title={play.shortcuts.hint(vi.controls.stopAuto, "A")} onClick={run.stopAuto}>
              <Icon name="stop" filled /><span className="hud-label">{vi.controls.stopAuto}</span>
            </button>
          ) : (
            <button key="start-auto" type="button" className="btn btn-ghost hud-btn" disabled={!run.canStartAuto} aria-keyshortcuts="A"
              title={play.shortcuts.hint(vi.controls.auto, "A")} onClick={run.startAuto}>
              <Icon name="auto" /><span className="hud-label">{vi.controls.auto}</span>
            </button>
          )}
        </div>
        <div className="order-3 lg:order-4">
          <ShellMenu api={features} label={play.menu} onOpenChange={run.holdForMenu}>{menu}</ShellMenu>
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
