import { SceneView, type ScenePicture } from "../scene/SceneView";

/** The diorama in a pixel frame, with the narrator's line at its lower edge. */
export function Stage({ picture, line, turn, realmName, worldScene }: {
  picture: ScenePicture; line?: string; turn?: number; realmName?: string; worldScene?: "end" | "kalpa";
}) {
  return (
    <figure className="w-full min-w-0">
      <div className="pixel-frame overflow-hidden">
        <SceneView picture={picture} realmName={realmName} worldScene={worldScene} turn={turn} />
        {line && <figcaption className="stage-caption border-t-2 border-fg bg-surface-2 px-3 py-2 text-fg">{line}</figcaption>}
      </div>
    </figure>
  );
}
