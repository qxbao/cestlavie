import { costumeAt } from "./scene/atlas/territoryCostumes";
import type { ScenePicture } from "./scene/SceneView";

export function portraitCostume(picture: ScenePicture | undefined, territory: string, year: number, pictureTerritory = territory) {
  if (pictureTerritory !== territory) return costumeAt(territory, year);
  if (picture?.costume && picture.era) return { costume: picture.costume, era: picture.era };
  const fallback = costumeAt(territory, year);
  return { costume: picture?.costume || fallback.costume, era: picture?.era || fallback.era };
}
