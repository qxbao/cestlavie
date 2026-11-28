import type { ScenePicture } from "../scene/picture";

/** One turn of the Cycle as five slots of 4 s: village by day, dusk, night, the Underworld, dawn with a newborn.
 *  Dusk and dawn are the day and night dioramas under a warm tint (the engine has no such times of day). */
export interface HeroSlot { picture: ScenePicture; tint?: "dusk" | "night" | "dawn" }

const family = [{ role: "mother", age: 31 }, { role: "father", age: 35 }, { role: "child", age: 6 }];

export const heroSlots: readonly HeroSlot[] = [
  { picture: { kind: "life", setting: "village", era: "old", costume: "viet_old", time: "day", season: "spring", weather: "clear", figures: family, props: ["hearth"] } },
  { picture: { kind: "life", setting: "village", era: "old", costume: "viet_old", time: "day", season: "autumn", weather: "fog", figures: family }, tint: "dusk" },
  { picture: { kind: "life", setting: "village", era: "old", costume: "viet_old", time: "night", season: "autumn", weather: "clear", figures: [{ role: "grandmother", age: 78 }], props: ["altar"] }, tint: "night" },
  { picture: { kind: "afterlife", realm: "ten_courts", depth: 0, soul: {} } },
  { picture: { kind: "life", setting: "village", era: "old", costume: "viet_old", time: "day", season: "summer", weather: "clear", figures: [{ role: "mother", age: 26 }, { role: "child", age: 0 }] }, tint: "dawn" },
];
