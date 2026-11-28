import type { CSSProperties } from "react";
import { useEffect } from "react";
import { vi } from "../i18n";
import { strings } from "./strings";

const EMBERS = Array.from({ length: 16 }, (_, i) => ({
  left: 8 + ((i * 37) % 84),
  delay: 1.3 + (i % 8) * 0.18,
  drift: ((i * 53) % 70) - 35,
}));

const prefersReducedMotion = () => window.matchMedia?.("(prefers-reduced-motion: reduce)").matches ?? false;

/**
 * Bắc Đẩu's seal closes the book, then the page burns away from its edges like vàng mã and the Soul
 * goes on to Judgment. A tap or the button below ends it at once.
 */
export function Closing({ name, birthYear, deathYear, onDone }: {
  name: string; birthYear: number; deathYear: number; onDone: () => void;
}) {
  useEffect(() => {
    const timer = setTimeout(onDone, prefersReducedMotion() ? 700 : 3000);
    return () => clearTimeout(timer);
  }, [onDone]);
  return (
    <div className="relative flex min-h-0 flex-1 flex-col items-center justify-center gap-6 p-6" onClick={onDone}>
      <div className="relative w-full max-w-md">
        <div className="burn-page paper-sheet px-8 py-10 text-center shadow-2xl">
          <p className="font-pixel text-2xl text-fg-2">{strings.closing.book}</p>
          <p className="mt-2 font-display text-3xl">{name}</p>
          <p className="font-pixel text-2xl text-fg-2">{birthYear} – {deathYear}</p>
          <div className="my-6 grid place-items-center">
            <div className="seal" role="img" aria-label={strings.closing.seal}>{strings.closing.seal}</div>
          </div>
          <p className="font-display text-lg italic">{strings.closing.text}</p>
        </div>
        <div className="burn-glow" aria-hidden="true" />
        <div className="pointer-events-none absolute inset-0" aria-hidden="true">
          {EMBERS.map((e) => (
            <span key={e.left} className="ember"
              style={{ left: `${e.left}%`, animationDelay: `${e.delay}s`, "--drift": `${e.drift}px` } as CSSProperties} />
          ))}
        </div>
      </div>
      <button type="button" className="border border-line px-4 py-2 text-fg-2 hover:text-fg"
        onClick={(event) => { event.stopPropagation(); onDone(); }}>
        {vi.afterlife.toJudgment}
      </button>
    </div>
  );
}
