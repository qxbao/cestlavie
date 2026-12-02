/** What the landing's Tùy chọn block can ask of a new Soul. Both fields go straight into StartLifeRequest; an
 *  empty one lets the server draw it (year uniformly, Territory by real births of that year). The player picks a
 *  country; within one the server draws the Territory by real births (docs/reference/1in8b-deviations.md, row 21). */
/** dailyLot: the daily Fate Lot fixes the seed, year and place (the server refuses it with any of the others). */
export interface StartOptions { birthYear?: number; country?: string; imprint?: string; dailyLot?: boolean }

export type Era = "random" | "past" | "present";
export const eras: readonly Era[] = ["random", "past", "present"];
// A new Life is never born after the present: content/world/world.yml last_birth (ADR 0026).
const eraYears: Record<Exclude<Era, "random">, readonly [number, number]> = {
  past: [1850, 1949], present: [1950, 2026],
};

/** The country ids of content/world/world.yml, in the order the options list them. */
export const countryIds = ["vietnam", "china", "india", "russia", "uk", "usa", "france", "japan", "korea", "indonesia", "norway", "germany"] as const;

/** A chosen era becomes one year inside its span; "random" leaves the draw to the server. */
export function resolveStartOptions(era: Era, country = "", pick: () => number = Math.random, imprint = ""): StartOptions {
  const options: StartOptions = {};
  if (imprint) options.imprint = imprint; // a starting Imprint from the Imprint Book (ADR 0022)
  if (era !== "random") {
    const [from, to] = eraYears[era];
    options.birthYear = from + Math.floor(pick() * (to - from + 1));
  }
  if (country) options.country = country;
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
