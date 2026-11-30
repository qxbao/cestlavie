import { useId, useLayoutEffect, useRef } from "react";
import { blit } from "./blit";
import { composeScene } from "./composeScene";
import { sceneDescription } from "./description";
import type { ScenePicture } from "./picture";
import { onMotionChange, prefersReducedMotion } from "../readingPreferences";

export type { ScenePicture } from "./picture";

/** Frames per second of the living scene: water, flames, smoke, rain and birds move on the pixel grid. */
const fps = 12;

export function SceneView({ picture, className, turn, realmName, worldScene }: {
  picture: ScenePicture;
  className?: string;
  turn?: number;
  realmName?: string;
  worldScene?: "end" | "kalpa";
}) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const renderedPicture = useRef<string>(undefined);
  const previousTurn = useRef<number>(undefined);
  const descriptionId = useId();
  const { title, description } = sceneDescription(picture, realmName, worldScene);
  const key = JSON.stringify(picture);

  useLayoutEffect(() => {
    const target = canvas.current;
    if (!target) return;
    if (key !== renderedPicture.current && blit(target, composeScene(picture))) renderedPicture.current = key;
    // The scene lives only while motion is welcome and the page is visible; a still frame otherwise.
    if (prefersReducedMotion(true) || typeof requestAnimationFrame === "undefined") return;
    let frame = 0;
    let last = 0;
    const start = performance.now();
    const tick = (now: number) => {
      frame = requestAnimationFrame(tick);
      if (document.hidden || now - last < 1000 / fps) return;
      last = now;
      blit(target, composeScene(picture, (now - start) / 1000));
    };
    const stop = () => {
      if (!prefersReducedMotion(true)) return;
      cancelAnimationFrame(frame);
      blit(target, composeScene(picture));
    };
    frame = requestAnimationFrame(tick);
    const unsubscribe = onMotionChange(stop);
    return () => {
      unsubscribe();
      cancelAnimationFrame(frame);
    };
    // The picture is compared by value: a new object with the same content keeps the running scene.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [key]);

  useLayoutEffect(() => {
    const last = previousTurn.current;
    previousTurn.current = turn;
    if (last === undefined || turn === undefined || last === turn) return;
    if (prefersReducedMotion(true)) return;
    const fade = canvas.current?.animate?.([{ opacity: 0.55 }, { opacity: 1 }], { duration: 150, easing: "ease-out" });
    const cancel = () => fade?.cancel();
    const unsubscribe = onMotionChange(cancel);
    return () => {
      unsubscribe();
      cancel();
    };
  }, [turn]);

  return (
    <div className={`scene-viewport ${className ?? ""}`}>
      <canvas ref={canvas} width={320} height={180} className="scene-width pixel-image"
        data-scene={picture.kind} role="img" aria-label={title} aria-describedby={descriptionId} />
      <span id={descriptionId} className="sr-only">{description}</span>
    </div>
  );
}
