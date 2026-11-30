import { useSyncExternalStore } from "react";
import { vi } from "./i18n";
import { Icon } from "./ui/icons";

/**
 * Reading settings of this device (docs/ui-design.md, "Reading settings"): text size, the legible font and calmer
 * motion. They change only how the page looks, so they live in localStorage like the theme and never reach the
 * server or a Soul's action log. Each one is written on <html> as a data attribute that styles.css reads:
 * data-text-size="large|larger", data-font="legible", data-motion="reduce|full".
 */

export type TextSize = "normal" | "large" | "larger";
export const TEXT_SIZES: readonly TextSize[] = ["normal", "large", "larger"];
/** "system" follows the operating system's reduced-motion setting until the player picks one. */
type Motion = "system" | "reduce" | "full";

const KEYS = { size: "cestlavie.textSize", font: "cestlavie.legibleFont", motion: "cestlavie.motion" } as const;
const memory = new Map<string, string>(); // values kept for this page when storage is blocked
const listeners = new Set<() => void>();

function read(key: string): string | null {
  try {
    const saved = localStorage.getItem(key);
    if (saved !== null) return saved;
  } catch {
    // Blocked storage falls back to the value kept for this page.
  }
  return memory.get(key) ?? null;
}

function write(key: string, value: string): void {
  memory.set(key, value);
  try {
    localStorage.setItem(key, value);
  } catch {
    // The setting still holds for this page.
  }
  apply();
  listeners.forEach((listener) => listener());
}

export function textSize(): TextSize {
  const saved = read(KEYS.size);
  return saved === "large" || saved === "larger" ? saved : "normal";
}
export const setTextSize = (size: TextSize) => write(KEYS.size, size);

export const legibleFont = () => read(KEYS.font) === "1";
export const setLegibleFont = (on: boolean) => write(KEYS.font, on ? "1" : "0");

function motion(): Motion {
  const saved = read(KEYS.motion);
  return saved === "reduce" || saved === "full" ? saved : "system";
}
const systemMotion = () => typeof window !== "undefined" && typeof window.matchMedia === "function"
  ? window.matchMedia("(prefers-reduced-motion: reduce)") : null;

/** Whether animations should stay still: the player's choice, else the operating system's. Every script that
 *  animates (the birth drum, the scene light, the death closing, the year clock's pauses) asks this. With
 *  `unknown` true, a browser that cannot say counts as asking for stillness: motion then needs an explicit
 *  "no-preference" (the scenes, which animate every frame), as before this setting existed. */
export function prefersReducedMotion(unknown = false): boolean {
  const chosen = motion();
  if (chosen !== "system") return chosen === "reduce";
  if (typeof window === "undefined" || typeof window.matchMedia !== "function") return unknown;
  return unknown
    ? !window.matchMedia("(prefers-reduced-motion: no-preference)").matches
    : window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

/** Calls `listener` whenever the answer of prefersReducedMotion may have changed (a setting or the system's). */
export function onMotionChange(listener: () => void): () => void {
  const media = systemMotion();
  listeners.add(listener);
  media?.addEventListener?.("change", listener);
  return () => {
    listeners.delete(listener);
    media?.removeEventListener?.("change", listener);
  };
}
export const setReducedMotion = (on: boolean) => write(KEYS.motion, on ? "reduce" : "full");

let legibleFontLoaded = false;

/** Writes the settings on <html>; the legible font's files load only once the setting is on. */
function apply(): void {
  if (typeof document === "undefined") return;
  const root = document.documentElement;
  const size = textSize();
  if (size === "normal") delete root.dataset.textSize;
  else root.dataset.textSize = size;
  if (legibleFont()) {
    root.dataset.font = "legible";
    if (!legibleFontLoaded) {
      legibleFontLoaded = true;
      void Promise.all([
        import("@fontsource/lexend/vietnamese-400.css"), import("@fontsource/lexend/latin-400.css"),
        import("@fontsource/lexend/vietnamese-600.css"), import("@fontsource/lexend/latin-600.css"),
      ]).catch(() => {
        legibleFontLoaded = false; // the system sans stands in; the next change tries again
      });
    }
  } else delete root.dataset.font;
  const chosen = motion();
  if (chosen === "system") delete root.dataset.motion;
  else root.dataset.motion = chosen;
}

apply(); // before first paint (imported from main.tsx)

const subscribe = onMotionChange;

/** The three rows of the "⋯" menu's settings group. */
export function ReadingSettings() {
  const size = useSyncExternalStore(subscribe, textSize);
  const legible = useSyncExternalStore(subscribe, legibleFont);
  const reduced = useSyncExternalStore(subscribe, () => prefersReducedMotion());
  const labels = vi.reading;
  return (
    <>
      <div className="menu-item" role="group" aria-label={labels.textSize}>
        <span className="menu-label"><Icon name="textSize" />{labels.textSize}</span>
        <span className="menu-steps">
          {TEXT_SIZES.map((step) => (
            <button key={step} type="button" className="menu-step" aria-pressed={size === step}
              aria-label={labels.sizes[step]} onClick={() => setTextSize(step)}>
              <span aria-hidden="true" className={`menu-step-glyph menu-step-${step}`}>A</span>
            </button>
          ))}
        </span>
      </div>
      <button type="button" aria-pressed={legible} onClick={() => setLegibleFont(!legible)} className="menu-item">
        <span className="menu-label"><Icon name="legibleFont" />{labels.legibleFont}</span>
        <span aria-hidden="true" className="menu-switch" />
      </button>
      <button type="button" aria-pressed={reduced} onClick={() => setReducedMotion(!reduced)} className="menu-item">
        <span className="menu-label"><Icon name="motion" />{labels.reduceMotion}</span>
        <span aria-hidden="true" className="menu-switch" />
      </button>
    </>
  );
}
