/** What the landing's Tùy chọn block can ask of a new Soul. Both fields go straight into StartLifeRequest; an
 *  empty one lets the server draw it (year uniformly, Territory by real births of that year). */
export interface StartOptions { birthYear?: number; territory?: string }

export type Era = "random" | "past" | "present" | "future";
export const eras: readonly Era[] = ["random", "past", "present", "future"];
const eraYears: Record<Exclude<Era, "random">, readonly [number, number]> = {
  past: [1850, 1949], present: [1950, 2025], future: [2026, 2075],
};

/** The Territory ids of content/world, in the order the options list them. */
export const territoryIds = [
  "vietnam_north", "vietnam_north_central", "vietnam_south_central", "vietnam_south",
  "china", "india", "russia", "uk", "usa",
] as const;

/** A chosen era becomes one year inside its span; "random" leaves the draw to the server. */
export function resolveStartOptions(era: Era, territory: string, pick: () => number = Math.random): StartOptions {
  const options: StartOptions = {};
  if (era !== "random") {
    const [from, to] = eraYears[era];
    options.birthYear = from + Math.floor(pick() * (to - from + 1));
  }
  if (territory) options.territory = territory;
  return options;
}

/** Length of a Life in minutes, mapped to the client clock (about 60 years at 15 s a year is 15 minutes). */
export const lifeMinutes = [15, 25, 40] as const;
export type LifeMinutes = (typeof lifeMinutes)[number];
export const msPerYearFor = (minutes: LifeMinutes) => minutes * 1000;

const paceKey = "cestlavie.lifeMinutes";
export function savedLifeMinutes(): LifeMinutes {
  try {
    const saved = Number(window.localStorage.getItem(paceKey));
    return lifeMinutes.find((m) => m === saved) ?? 15;
  } catch {
    return 15;
  }
}
export function saveLifeMinutes(minutes: LifeMinutes): void {
  try {
    window.localStorage.setItem(paceKey, String(minutes));
  } catch {
    // The choice still holds for this page.
  }
}
