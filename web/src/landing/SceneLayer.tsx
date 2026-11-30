import { useEffect, useLayoutEffect, useRef } from "react";
import { blit } from "../scene/blit";
import { composeScene } from "../scene/composeScene";
import type { ScenePicture } from "../scene/picture";
import { prefersReducedMotion } from "../readingPreferences";

const fps = 12;

export const motionWelcome = () => typeof window !== "undefined" && !prefersReducedMotion(true);

/** One landing diorama: drawn still at once, and alive (water, smoke, lanterns at 12 fps) only while `live`, so a
 *  stack of them cross-fades with one running at a time. Decoration only: the section around it carries the words. */
export function SceneLayer({ picture, live }: { picture: ScenePicture; live: boolean }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  useLayoutEffect(() => {
    if (canvas.current) blit(canvas.current, composeScene(picture));
  }, [picture]);
  useEffect(() => {
    const target = canvas.current;
    if (!live || !target || !motionWelcome() || typeof requestAnimationFrame === "undefined") return;
    let frame = 0;
    let last = 0;
    const start = performance.now();
    const tick = (now: number) => {
      frame = requestAnimationFrame(tick);
      if (document.hidden || now - last < 1000 / fps) return;
      last = now;
      blit(target, composeScene(picture, (now - start) / 1000));
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [live, picture]);
  return <canvas ref={canvas} width={320} height={180} className="pixel-image" aria-hidden="true" />;
}
