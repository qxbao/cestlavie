import { eras, settings } from "./settings";
import { costumes } from "./costumes";
import { ageScale, far, focalProps, focals, ghost, roles, souls } from "./figures";
import { overlays, weather } from "./effects";
import { palettes } from "./palettes";
import { props } from "./props";
import { puppet } from "./puppets";
import { realms } from "./realms";
import { stage } from "./stage";
import type { Atlas } from "./types";

export * from "./types";

/** The shadow-puppet atlas drawn in code. A hand-drawn atlas replaces this object; the renderer does not change. */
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
  props: { ...props, ...focalProps },
  stage,
  puppet,
  costumes,
  fallbackCostume: "viet_modern",
  roles,
  focals,
  ageScale,
  far,
  souls,
  ghost,
};
