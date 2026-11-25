import { eras, settings } from "./settings";
import { ageScale, figures, ghost, souls } from "./figures";
import { overlays, weather } from "./effects";
import { palettes } from "./palettes";
import { props } from "./props";
import { realms } from "./realms";
import type { Atlas } from "./types";

export * from "./types";

/** The silhouette atlas drawn in code. A hand-drawn atlas replaces this object; the renderer does not change. */
export const atlas: Atlas = {
  palettes,
  fallbackPalette: "neutral",
  fallbackSetting: "village",
  settings,
  eras,
  realms,
  seasons: {
    spring: { tint: "#9bc47a", opacity: 0.1 },
    summer: { tint: "#e9b84a", opacity: 0.08 },
    autumn: { tint: "#d1763a", opacity: 0.14 },
    winter: { tint: "#b7cde4", opacity: 0.16 },
  },
  weather,
  overlays,
  props,
  figures,
  ageScale,
  souls,
  ghost,
};
