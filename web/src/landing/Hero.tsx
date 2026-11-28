import { useLayoutEffect, useRef, type CSSProperties, type PointerEvent, type ReactNode } from "react";
import { blit } from "../scene/blit";
import { composeScene } from "../scene/composeScene";
import { heroSlots } from "./heroCycle";
import { landingText } from "./strings";
import "./landing.css";

function Slide({ index }: { index: number }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const slot = heroSlots[index]!;
  useLayoutEffect(() => {
    if (!canvas.current || typeof CanvasRenderingContext2D === "undefined") return;
    blit(canvas.current, composeScene(slot.picture));
  }, [slot]);
  return (
    <div className="hero-slide" style={{ "--i": index } as CSSProperties} data-tint={slot.tint}>
      <canvas ref={canvas} width={320} height={180} className="pixel-image" aria-hidden="true" />
      <div className="hero-tint" />
    </div>
  );
}

const embers = Array.from({ length: 16 }, (_, i) => ({
  left: `${(i * 37 + 11) % 97}%`, delay: `${(i * 1.7) % 9}s`, duration: `${7 + (i * 5) % 6}s`, drift: `${((i * 13) % 9) - 4}vw`,
}));

/** The full-viewport title screen: the looping pixel Cycle with parallax mist, incense smoke and rising embers.
 *  The animation is decoration only (aria-hidden); its text alternative is the label of the region. */
export function Hero({ children }: { children: ReactNode }) {
  const root = useRef<HTMLElement>(null);
  const move = (event: PointerEvent) => {
    const box = root.current?.getBoundingClientRect();
    if (!box || !box.width || !root.current) return;
    root.current.style.setProperty("--px", String(((event.clientX - box.left) / box.width - 0.5) * 2));
    root.current.style.setProperty("--py", String(((event.clientY - box.top) / box.height - 0.5) * 2));
  };
  return (
    <section ref={root} className="hero" aria-label={landingText.heroLabel} onPointerMove={move}>
      <div className="hero-stage" aria-hidden="true">
        <div className="hero-slides">
          <div className="hero-drift">
            {heroSlots.map((_, i) => <Slide key={i} index={i} />)}
          </div>
        </div>
        <div className="hero-mist hero-mist-far" />
        <div className="hero-mist hero-mist-near" />
        <div className="hero-smoke">
          {[0, 1, 2].map((i) => (
            <svg key={i} viewBox="0 0 40 160" style={{ "--k": i } as CSSProperties}>
              <path d="M20 160 C 6 130, 34 110, 18 82 S 30 34, 20 0" fill="none" stroke="currentColor" strokeWidth="5" strokeLinecap="round" />
            </svg>
          ))}
        </div>
        {embers.map((e, i) => (
          <span key={i} className="hero-ember" style={{ left: e.left, animationDelay: e.delay, animationDuration: e.duration, "--drift": e.drift } as CSSProperties} />
        ))}
        <div className="hero-scrim" />
      </div>
      <div className="hero-copy">{children}</div>
    </section>
  );
}
