import { SceneView, type ScenePicture } from "../scene/SceneView";
import { play } from "./strings";

/** The diorama as a wide, short banner, with the place line, the household and the narrator's line beneath it. */
export function Stage({ picture, line, turn, realmName, worldScene, place, household }: {
  picture: ScenePicture; line?: string; turn?: number; realmName?: string; worldScene?: "end" | "kalpa";
  /** "Place · home · with whom", only in a Life. */
  place?: string;
  /** The living household members as "Name age". */
  household?: string[];
}) {
  return (
    <figure className="stage panel w-full min-w-0">
      <SceneView picture={picture} realmName={realmName} worldScene={worldScene} turn={turn} />
      {(place || !!household?.length) && (
        <div className="stage-meta space-y-0.5">
          {place && <p className="text-sm font-semibold">{place}</p>}
          {!!household?.length && (
            <p className="text-xs text-fg-2"><span className="sr-only">{play.caption.household}: </span>{household.join(" · ")}</p>
          )}
        </div>
      )}
      {line && <figcaption key={line} className="stage-caption">{line}</figcaption>}
    </figure>
  );
}
