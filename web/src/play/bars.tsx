import { useState } from "react";
import type { Legacy, LifeView, Stats } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { play } from "./strings";

type StatKey = keyof typeof vi.stats;
export const STAT_KEYS = Object.keys(vi.stats) as StatKey[];

/** Always shown; the others only while non-zero. Wealth is money, never a bar. */
const CORE: StatKey[] = ["health", "happiness", "knowledge", "relations"];
const EXTRA: StatKey[] = ["power", "renown", "heat", "underworld", "devotion"];

/** Bar fill in percent; Renown runs from −100 to 100. */
export function fill(key: StatKey, v: number): number {
  return key === "renown" ? (v + 100) / 2 : v;
}

/** A bar. A centred bar (Renown, −100..100) fills from the middle: 0 reads as the centre, not as half full. */
export function ValueBar({ percent, centered = false, hatched = false }: {
  percent: number; centered?: boolean; hatched?: boolean;
}) {
  const p = Math.min(100, Math.max(0, percent));
  const left = centered ? Math.min(50, p) : 0;
  const width = centered ? Math.abs(p - 50) : p;
  return (
    <span aria-hidden="true" className="stat-track block flex-1">
      <span className={`stat-fill ${hatched ? "stat-hatched" : ""}`} style={{ left: `${left}%`, width: `${width}%` }} />
      {centered && <span className="stat-centre" />}
    </span>
  );
}

/** One labelled stat: bar slides, value in VT323, and a +n/−n flash when it changes. */
function StatRow({ id, name, value, percent, centered, hatched, tone }: {
  id: string; name: string; value: number; percent: number; centered?: boolean; hatched?: boolean; tone: string;
}) {
  const [shown, setShown] = useState(value);
  const [flash, setFlash] = useState<{ delta: number; n: number } | null>(null);
  if (shown !== value) {
    setShown(value);
    setFlash((f) => ({ delta: value - shown, n: (f?.n ?? 0) + 1 }));
  }
  return (
    <div className={`relative grid grid-cols-[minmax(5.5rem,38%)_minmax(0,1fr)] items-center gap-2 ${tone}`} data-stat={id}>
      <dt className="text-sm text-fg-2">{name}</dt>
      <dd className="flex items-center gap-2" title={`${value}`}>
        <ValueBar percent={percent} centered={centered} hatched={hatched} />
        <span className="stat-value w-[3.5ch] text-right text-fg">{value}</span>
      </dd>
      {flash && flash.delta !== 0 && (
        <span key={flash.n} aria-hidden="true" className="stat-flash">{flash.delta > 0 ? "+" : "−"}{Math.abs(flash.delta)}</span>
      )}
    </div>
  );
}

/** The Cosmology stats of the Afterlife (and the shared past-life memory), with their display names. */
export function RealmStatBars({ life, values }: { life: LifeView; values?: Record<string, number> }) {
  return (
    <dl className="grid gap-x-6 gap-y-1.5 sm:grid-cols-2 lg:grid-cols-1" aria-label={life.realm?.name || play.stats.realmLabel}>
      {(life.realm?.stats ?? []).map((st) => {
        const v = values?.[st.id] ?? st.value;
        return <StatRow key={st.id} id={st.id} name={st.name} value={v} percent={v} tone="stat-realm" />;
      })}
    </dl>
  );
}

export function StatBars({ stats }: { stats?: Stats }) {
  if (!stats) return null;
  const keys = [...CORE, ...EXTRA.filter((key) => (stats[key] ?? 0) !== 0)];
  return (
    <dl className="grid gap-x-6 gap-y-1.5 sm:grid-cols-2 lg:grid-cols-1" aria-label={play.stats.label}>
      {keys.map((key) => {
        const value = stats[key] ?? 0;
        return (
          <StatRow key={key} id={key} name={vi.stats[key]} value={value} percent={fill(key, value)}
            centered={key === "renown"} hatched={key === "heat"} tone={`stat-${key}`} />
        );
      })}
    </dl>
  );
}

export function SkillBars({ skills }: { skills: Record<string, number> }) {
  return (
    <section aria-label={vi.skillsTitle} className="play-panel">
      <h2>{vi.skillsTitle}</h2>
      <dl className="space-y-1.5">
        {Object.entries(vi.skills).map(([id, name]) => (
          <StatRow key={id} id={id} name={name} value={skills[id] ?? 0} percent={skills[id] ?? 0} tone="stat-skill" />
        ))}
      </dl>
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
    <section aria-label={vi.legacyTitle} className="play-panel text-left">
      <h2>{vi.legacyTitle}</h2>
      <dl className="mt-2 space-y-1.5">
        {axes.map(([key, v]) => (
          <StatRow key={key} id={key} name={vi.legacy[key]} value={v} percent={v} tone="stat-legacy" />
        ))}
      </dl>
    </section>
  );
}
