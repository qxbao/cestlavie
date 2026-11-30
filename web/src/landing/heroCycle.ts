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

/** The four stops of the Luân hồi story on the landing (strings.ts loop.steps), each with its diorama and the light
 *  the section takes while it is read: a Life, Diêm Vương's court, a blessed Realm, and dawn with a newborn. */
export const storyPictures: readonly { picture: ScenePicture; light: "life" | "judgment" | "afterlife" | "rebirth" }[] = [
  { picture: { kind: "life", setting: "village", era: "old", costume: "viet_old", time: "day", season: "spring", weather: "clear", figures: family, props: ["hearth"] }, light: "life" },
  { picture: { kind: "afterlife", realm: "ten_courts", depth: 0, focal: "throne", soul: {} }, light: "judgment" },
  { picture: { kind: "afterlife", realm: "heaven", depth: 0, soul: {} }, light: "afterlife" },
  { picture: { kind: "life", setting: "village", era: "old", costume: "viet_old", time: "day", season: "summer", weather: "clear", figures: [{ role: "mother", age: 26 }, { role: "child", age: 0 }] }, light: "rebirth" },
];

/** Real births and deaths a second, for the live strip under the hero: about 132 million births and 62 million
 *  deaths a year (UN World Population Prospects 2024, estimates for 2023) over 31,557,600 seconds. */
export const worldPulse = { birthsPerSecond: 132e6 / 31_557_600, deathsPerSecond: 62e6 / 31_557_600 } as const;
