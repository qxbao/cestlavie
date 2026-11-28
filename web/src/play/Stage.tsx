import { SceneView, type ScenePicture } from "../scene/SceneView";

/** The diorama and the narrator's line at its lower edge. */
export function Stage({ picture, line, turn, realmName, worldScene }: {
  picture: ScenePicture; line?: string; turn?: number; realmName?: string; worldScene?: "end" | "kalpa";
}) {
  return (
    <figure className="mx-auto w-full shrink-0 max-w-[max(320px,calc(33dvh*16/9))]">
      <SceneView
        picture={picture}
        realmName={realmName}
        worldScene={worldScene}
        turn={turn}
        className={line ? "rounded-t" : "rounded"}
      />
      {line && (
        <figcaption className="scene-width scene-caption mx-auto max-w-full rounded-b px-3 py-2 text-sm md:text-base">{line}</figcaption>
      )}
    </figure>
  );
}
