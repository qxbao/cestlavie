import type { ChoiceEffect } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";

const MONEY = "Tiền";

/** Display name of an effect key: a stat, money, or a Realm stat id resolved through `realmNames`. */
function effectName(key: string, realmNames?: Readonly<Record<string, string>>): string | undefined {
  if (key === "money") return MONEY;
  const stat = key === "relationships" ? "relations" : key;
  if (stat in vi.stats) return vi.stats[stat as keyof typeof vi.stats];
  return realmNames?.[key];
}

/** "Quan hệ +4 · Hạnh phúc +2" when the server sent exact deltas, "Hạnh phúc↑↑ · Tiền↓" for the expected direction
 *  otherwise, strongest first. Empty when none is known. */
export function effectHint(effects: readonly ChoiceEffect[], realmNames?: Readonly<Record<string, string>>): string {
  return (effects ?? [])
    .flatMap((e) => {
      const name = effectName(e.key, realmNames);
      if (!name || (e.direction === 0 && !e.delta)) return [];
      if (e.delta) return [`${name} ${e.delta > 0 ? "+" : "−"}${Math.abs(e.delta)}`];
      const arrows = (e.direction > 0 ? "↑" : "↓").repeat(Math.min(Math.abs(e.direction), 2));
      return [`${name}${arrows}`];
    })
    .join(" · ");
}
