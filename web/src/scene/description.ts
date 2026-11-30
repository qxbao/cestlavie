import { vi } from "../i18n";
import type { ScenePicture } from "./picture";

const list = new Intl.ListFormat("vi", { type: "conjunction" });

function describeTag(tags: Readonly<Record<string, string>>, id?: string): string | undefined {
  return id && Object.hasOwn(tags, id) ? tags[id] : undefined;
}

export function sceneDescription(picture: ScenePicture, realmName: string | undefined, worldScene?: "end" | "kalpa") {
  const text = vi.scene;
  const title = picture.kind === "afterlife" ? text.afterlife : picture.kind === "crossing" ? text.crossing : text.life;
  const setting = realmName || describeTag(text.settings, picture.setting);
  const atmosphere = [
    describeTag(text.eras, picture.era),
    describeTag(text.times, picture.time),
    picture.costume === "indonesian_batik" ? undefined : describeTag(text.seasons, picture.season),
    describeTag(text.weather, picture.weather),
  ];
  const props = [...new Set([picture.focal, ...(picture.props ?? [])])].map((id) => describeTag(text.props, id));
  const events = (picture.overlays ?? []).map((id) => describeTag(text.overlays, id));
  const details = [setting, ...atmosphere, ...props, ...events, picture.ghostly ? text.ghostly : undefined]
    .filter((part): part is string => !!part);
  const description = details.length ? `${list.format(details)}.` : "";
  if (worldScene) {
    const line = worldScene === "kalpa" ? text.kalpaCrossing : text.collapse;
    return {
      title: worldScene === "kalpa" ? text.kalpa : text.endOfWorlds,
      description: description ? `${line} ${description}` : line,
    };
  }
  return { title, description: description || text.untagged };
}
