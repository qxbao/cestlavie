import { useEffect, useRef } from "react";
import { SPEEDS, type LifeRun } from "../useLifeRun";

/** The play screen's keys (docs/ui-design.md, "Keyboard"). Decision cards keep their own number keys, so 1–9 are
 *  never taken here. */
export const SHORTCUTS = {
  pause: " ",
  nextDecision: "n",
  auto: "a",
  spend: "s",
  slower: "-",
  faster: "=",
} as const;

/** Where a typed key belongs to the field, a dialog or the "⋯" menu, not to the game. */
function ownedByFocus(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  if (target.isContentEditable || target.closest("input, textarea, select, dialog, [role='dialog'], .menu-panel")) return true;
  return false;
}

/** Space pauses or resumes, N runs to the next decision, A starts or stops auto, S opens Spend, − and + change the
 *  speed. Off while a card, a scene, the Spend dialog or the death screen holds the screen. */
export function usePlayShortcuts(run: LifeRun, canSpend: boolean) {
  // The listener is added once; it reads the latest run through a ref so it never sees a stale render.
  const latest = useRef({ run, canSpend });
  useEffect(() => {
    latest.current = { run, canSpend };
  });
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      const { run, canSpend } = latest.current;
      if (event.defaultPrevented || event.repeat || event.isComposing || event.altKey || event.ctrlKey || event.metaKey) return;
      if (ownedByFocus(event.target)) return;
      if (run.decision || run.scene || run.spendingOpen || run.dead) return;
      const key = event.key === "+" ? SHORTCUTS.faster : event.key.toLowerCase();
      const at = SPEEDS.indexOf(run.speed);
      switch (key) {
        case SHORTCUTS.pause:
          if (run.auto) run.stopAuto();
          run.togglePause();
          break;
        case SHORTCUTS.nextDecision:
          if (!run.canSkip) return;
          run.skipToDecision();
          break;
        case SHORTCUTS.auto:
          if (run.auto) run.stopAuto();
          else if (run.canStartAuto) run.startAuto();
          else return;
          break;
        case SHORTCUTS.spend:
          if (!canSpend || run.skipping) return;
          run.openSpending();
          break;
        case SHORTCUTS.slower:
          if (at <= 0) return;
          run.setSpeed(SPEEDS[at - 1]!);
          break;
        case SHORTCUTS.faster:
          if (at >= SPEEDS.length - 1) return;
          run.setSpeed(SPEEDS[at + 1]!);
          break;
        default:
          return;
      }
      // Handled: Space must not also press the focused button or scroll the page.
      event.preventDefault();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);
}
