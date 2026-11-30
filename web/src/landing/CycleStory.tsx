import { useEffect, useRef, useState } from "react";
import { storyPictures } from "./heroCycle";
import { SceneLayer } from "./SceneLayer";
import { landingText } from "./strings";

/** Luân hồi told by scrolling: the diorama stays pinned while the four stops pass beside it (below it on a phone);
 *  the stop in the middle of the screen sets the picture and the light of the whole section. */
export function CycleStory() {
  const [active, setActive] = useState(0);
  const steps = useRef<(HTMLLIElement | null)[]>([]);
  const stage = useRef<HTMLDivElement>(null);
  const t = landingText.loop;

  useEffect(() => {
    // The stop whose middle is nearest the middle of the screen is the one being read.
    let frame = 0;
    const measure = () => {
      frame = 0;
      // On a phone the pinned scene covers the top of the screen: the reading line is the middle of what is left.
      const stageBottom = window.matchMedia?.("(max-width: 767px)").matches ? Math.max(0, stage.current?.getBoundingClientRect().bottom ?? 0) : 0;
      const middle = stageBottom + (window.innerHeight - stageBottom) / 2;
      let best = 0;
      let bestDistance = Infinity;
      steps.current.forEach((step, i) => {
        if (!step) return;
        const box = step.getBoundingClientRect();
        const distance = Math.abs(box.top + box.height / 2 - middle);
        if (distance < bestDistance) { best = i; bestDistance = distance; }
      });
      setActive(best);
    };
    const onScroll = () => { if (!frame) frame = requestAnimationFrame(measure); };
    window.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("resize", onScroll);
    return () => {
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("resize", onScroll);
      cancelAnimationFrame(frame);
    };
  }, []);

  return (
    <section aria-labelledby="landing-loop" className="story" data-light={storyPictures[active]!.light}>
      <div className="story-glow" aria-hidden="true" />
      <header className="land-head story-head">
        <h2 id="landing-loop" className="land-title">{t.title}</h2>
        <p className="land-hint">{t.hint}</p>
      </header>
      <div className="story-grid">
        <div ref={stage} className="story-stage" aria-hidden="true">
          <div className="story-frame">
            {storyPictures.map((stop, i) => (
              <div key={i} className="story-layer" data-active={i === active || undefined}>
                <SceneLayer picture={stop.picture} live={i === active} />
              </div>
            ))}
            <p className="story-caption">{t.steps[active]!.name}</p>
          </div>
        </div>
        <ol className="story-steps">
          {t.steps.map((step, i) => (
            <li key={step.name} ref={(el) => { steps.current[i] = el; }} data-step={i}
              className="story-step" data-active={i === active || undefined}
              data-passed={i < active || undefined}>
              <span className="story-seal" aria-hidden="true">{i + 1}</span>
              <div>
                <h3 className="story-name">{step.name}</h3>
                <p className="story-text">{step.text}</p>
              </div>
            </li>
          ))}
        </ol>
      </div>
    </section>
  );
}
