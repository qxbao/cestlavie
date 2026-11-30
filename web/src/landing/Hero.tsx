import { useEffect, useRef, useState, type CSSProperties, type PointerEvent, type ReactNode } from "react";
import { motionWelcome, SceneLayer } from "./SceneLayer";
import { heroSlots, worldPulse } from "./heroCycle";
import { landingText } from "./strings";
import "./landing.css";

/** Seconds each slot of the Cycle stays on screen before the next one fades in. */
const slotSeconds = 6;

function Slide({ index, active }: { index: number; active: boolean }) {
  const slot = heroSlots[index]!;
  return (
    <div className="hero-slide" data-active={active || undefined} data-tint={slot.tint}>
      <SceneLayer picture={slot.picture} live={active} />
      <div className="hero-tint" />
    </div>
  );
}

const embers = Array.from({ length: 14 }, (_, i) => ({
  left: `${(i * 37 + 11) % 97}%`, delay: `${(i * 1.7) % 9}s`, duration: `${8 + (i * 5) % 6}s`, drift: `${((i * 13) % 9) - 4}vw`,
}));

/** How many people the real world gained and lost since the page opened, ticking live (1in8b-deviations row 13). */
function WorldPulse() {
  const [elapsed, setElapsed] = useState(0);
  useEffect(() => {
    const start = performance.now();
    // A test that mounts the whole app never unmounts it: a tick after its DOM is torn down must do nothing.
    const id = window.setInterval(() => {
      if (typeof window !== "undefined") setElapsed((performance.now() - start) / 1000);
    }, 250);
    return () => window.clearInterval(id);
  }, []);
  const born = Math.floor(elapsed * worldPulse.birthsPerSecond);
  const died = Math.floor(elapsed * worldPulse.deathsPerSecond);
  const t = landingText.pulse;
  return (
    <div className="pulse" role="group" aria-label={t.label}>
      <p className="pulse-label">{t.label}</p>
      <p className="pulse-row"><span key={born} className="pulse-n pulse-born">{born.toLocaleString("vi-VN")}</span> {t.born}</p>
      <p className="pulse-row"><span key={`d${died}`} className="pulse-n pulse-died">{died.toLocaleString("vi-VN")}</span> {t.died}</p>
    </div>
  );
}

/** The full-viewport title screen: the Cycle cross-fading through its five slots, with parallax mist, incense smoke,
 *  rising embers, a timeline of the slots the player can click, and the live world strip. The pictures are decoration
 *  (aria-hidden); their text alternative is the label of the region. */
export function Hero({ children }: { children: ReactNode }) {
  const root = useRef<HTMLElement>(null);
  const [slot, setSlot] = useState(0);
  const [auto] = useState(motionWelcome);
  const move = (event: PointerEvent) => {
    const box = root.current?.getBoundingClientRect();
    if (!box || !box.width || !root.current || event.pointerType !== "mouse") return;
    root.current.style.setProperty("--px", String(((event.clientX - box.left) / box.width - 0.5) * 2));
    root.current.style.setProperty("--py", String(((event.clientY - box.top) / box.height - 0.5) * 2));
  };
  const next = () => setSlot((s) => (s + 1) % heroSlots.length);
  return (
    <section ref={root} className="hero" aria-label={landingText.heroLabel} onPointerMove={move}
      style={{ "--slot-s": `${slotSeconds}s` } as CSSProperties}>
      <div className="hero-stage" aria-hidden="true">
        <div className="hero-slides">
          {heroSlots.map((_, i) => <Slide key={i} index={i} active={i === slot} />)}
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
      <div className="hero-curtain" aria-hidden="true" />
      <div className="hero-copy">{children}</div>
      <div className="hero-foot">
        <ol className="cycle" aria-label={landingText.cycleLabel}>
          {landingText.cycle.map((name, i) => (
            <li key={name}>
              <button type="button" className="cycle-step" aria-current={i === slot ? "step" : undefined}
                aria-label={landingText.showScene(name)} onClick={() => setSlot(i)}>
                <span className="cycle-name">{name}</span>
                <span className="cycle-track">
                  {i === slot && auto
                    ? <span key={slot} className="cycle-fill" onAnimationEnd={next} />
                    : <span className="cycle-fill cycle-fill-still" data-done={i < slot || undefined} />}
                </span>
              </button>
            </li>
          ))}
        </ol>
        <WorldPulse />
      </div>
    </section>
  );
}
