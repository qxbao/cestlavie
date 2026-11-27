import { useId, useLayoutEffect, useRef } from "react";
import { blit } from "./blit";
import { composeScene } from "./composeScene";
import { sceneDescription } from "./description";
import type { ScenePicture } from "./picture";

export type { ScenePicture } from "./picture";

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

  useLayoutEffect(() => {
    const key = JSON.stringify(picture);
    if (canvas.current && key !== renderedPicture.current) {
      if (blit(canvas.current, composeScene(picture))) renderedPicture.current = key;
    }
  }, [picture]);

  useLayoutEffect(() => {
    const last = previousTurn.current;
    previousTurn.current = turn;
    if (last === undefined || turn === undefined || last === turn) return;
    const motion = window.matchMedia?.("(prefers-reduced-motion: no-preference)");
    if (!motion?.matches) return;
    const fade = canvas.current?.animate?.([{ opacity: 0.55 }, { opacity: 1 }], { duration: 150, easing: "ease-out" });
    const cancel = () => fade?.cancel();
    motion.addEventListener("change", cancel);
    return () => {
      motion.removeEventListener("change", cancel);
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
