import type { Legacy, LifeView, Stats } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";

type StatKey = keyof typeof vi.stats;
export const STAT_KEYS = Object.keys(vi.stats) as StatKey[];

/** Bar fill in percent; Renown runs from −100 to 100. */
export function fill(key: StatKey, v: number): number {
  return key === "renown" ? (v + 100) / 2 : v;
}

export function ValueBar({ value, percent = value, color }: { value: number; percent?: number; color: string }) {
  return (
    <>
      <span aria-hidden="true" className="h-2 flex-1 rounded bg-page-track">
        <span className={`block h-full rounded ${color}`} style={{ width: `${percent}%` }} />
      </span>
      <span className="min-w-[4ch] text-right text-xs tabular-nums text-page-ink">{value}</span>
    </>
  );
}

/** The Cosmology stats of the Afterlife (and the shared past-life memory), with their display names. */
export function RealmStatBars({ life, values }: { life: LifeView; values?: Record<string, number> }) {
  return (
    <dl className="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-3" aria-label={life.realm?.name}>
      {(life.realm?.stats ?? []).map((st) => {
        const v = values?.[st.id] ?? st.value;
        return (
          <div key={st.id}>
            <dt className="text-xs text-page-muted">{st.name}</dt>
            <dd className="flex items-center gap-2">
              <ValueBar value={v} color="bg-page-violet" />
            </dd>
          </div>
        );
      })}
    </dl>
  );
}

export function StatBars({ stats }: { stats?: Stats }) {
  if (!stats) return null;
  return (
    <dl className="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-3">
      {STAT_KEYS.map((key) => {
        const value = stats[key] ?? 0;
        return (
          <div key={key}>
            <dt className="text-xs text-page-muted">{vi.stats[key]}</dt>
            <dd className="flex items-center gap-2" title={`${value}`}>
              <ValueBar value={value} percent={fill(key, value)}
                color={key === "heat" ? "bg-page-error" : "bg-page-amber"} />
            </dd>
          </div>
        );
      })}
    </dl>
  );
}

export function SkillBars({ skills }: { skills: Record<string, number> }) {
  return (
    <section aria-label={vi.skillsTitle} className="space-y-1">
      <h2 className="font-semibold">{vi.skillsTitle}</h2>
      {Object.entries(vi.skills).map(([id, name]) => (
        <div key={id} className="flex items-center gap-2 text-sm">
          <span className="w-24 shrink-0 text-page-muted">{name}</span>
          <ValueBar value={skills[id] ?? 0} color="bg-page-sky" />
        </div>
      ))}
    </section>
  );
}

export function LegacyPanel({ legacy }: { legacy: Legacy }) {
  const axes: [keyof typeof vi.legacy, number][] = [
    ["wealth", legacy.wealth],
    ["power", legacy.power],
    ["longevity", legacy.longevity],
    ["happiness", legacy.happiness],
    ["lineage", legacy.lineage],
    ["historicalMark", legacy.historicalMark],
  ];
  return (
    <section aria-label={vi.legacyTitle} className="mt-6 text-left">
      <h2 className="font-semibold">{vi.legacyTitle}</h2>
      <dl className="mt-2 space-y-2">
        {axes.map(([key, v]) => (
          <div key={key} className="flex items-center gap-3 text-sm">
            <dt className="w-32 shrink-0 text-page-muted">{vi.legacy[key]}</dt>
            <dd className="flex flex-1 items-center gap-2">
              <ValueBar value={v} color="bg-page-amber" />
            </dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
