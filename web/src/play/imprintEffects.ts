import type { ImprintEffect } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";

const signed = (v: number) => (v > 0 ? `+${v}` : String(v));
const named = (names: Record<string, string>, key: string) => names[key] ?? key;

/** One line per thing an Imprint does (ADR 0022), worded with the game's own names. */
export function imprintEffectLines(effects: readonly ImprintEffect[]): string[] {
  const t = vi.afterlife.imprintEffect;
  return effects.map((e) => {
    switch (e.kind) {
      case "start_stat":
        return t.atBirth(named(vi.stats, e.key), signed(e.value));
      case "start_skill":
        return t.atBirth(named(vi.skills, e.key), signed(e.value));
      case "money":
        return t.money(signed(e.value / 10).replace(".", ","));
      case "skill_growth":
        return e.value > 0 ? t.growsFaster(named(vi.skills, e.key), e.value) : t.growsSlower(named(vi.skills, e.key), -e.value);
      case "heat":
        return e.value > 0 ? t.heatFaster(e.value) : t.heatSlower(-e.value);
      case "mortality":
        return e.value > 0 ? t.mortalityUp(e.value) : t.mortalityDown(-e.value);
      case "temperament":
        return `${vi.identity.temperament}: ${named(vi.identity.temperaments, e.key)}`;
      case "gift":
        return `${vi.identity.gifts}: ${named(vi.skills, e.key)}`;
      case "wipe_memory":
        return t.wipeMemory;
      case "card_weight_anomaly":
        return t.cards(t.anomalies, e.value);
      case "card_weight_pursuit":
        return t.cards(t.pursuitCards(e.key.toLocaleLowerCase("vi")), e.value);
      case "card_weight_scene":
        return t.cards(t.sceneCards[e.key] ?? e.key, e.value);
      case "gate_option":
        return t.gateOption(e.key);
      case "income":
        return t.income(e.value);
      case "yearly":
        return t.yearly(named(vi.stats, e.key), signed(e.value));
    }
    return e.kind;
  });
}
