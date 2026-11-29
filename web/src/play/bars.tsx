import { useEffect, useId, useRef, useState } from "react";
import type { Legacy, LifeView, Stats } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { play } from "./strings";
import { Icon } from "../ui/icons";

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
    <div className={`relative grid grid min-h-7 grid-cols-[5.5rem_minmax(0,1fr)] items-center gap-2 ${tone}`} data-stat={id}>
      <dt className="text-[0.8125rem] text-fg-2">{name}</dt>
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
    <section className="panel p-4">
      <h2 className="panel-title mb-2"><Icon name="soul" className="panel-icon" />{life.realm?.name || play.stats.realmLabel}</h2>
      <dl className="grid gap-y-1" aria-label={life.realm?.name || play.stats.realmLabel}>
        {(life.realm?.stats ?? []).map((st) => {
          const v = values?.[st.id] ?? st.value;
          // Hell depth means nothing outside the hells: a soul at depth 0 does not see the row.
          if (st.id === "depth" && !v) return null;
          return <StatRow key={st.id} id={st.id} name={st.name} value={v} percent={v} tone="stat-realm" />;
        })}
      </dl>
    </section>
  );
}

/** The "?" beside "Chỉ số": what each stat means, and that a high one only raises the odds. Escape or a click
 *  outside closes it. */
function StatsHelp({ keys }: { keys: StatKey[] }) {
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLSpanElement>(null);
  const id = useId();
  useEffect(() => {
    if (!open) return;
    const away = (e: Event) => { if (!box.current?.contains(e.target as Node)) setOpen(false); };
    const esc = (e: KeyboardEvent) => { if (e.key === "Escape") setOpen(false); };
    document.addEventListener("pointerdown", away);
    document.addEventListener("keydown", esc);
    return () => { document.removeEventListener("pointerdown", away); document.removeEventListener("keydown", esc); };
  }, [open]);
  return (
    <span ref={box} className="relative">
      <button type="button" className="pill" aria-expanded={open} aria-controls={id} aria-label={play.stats.help}
        title={play.stats.help} onClick={() => setOpen((v) => !v)}><Icon name="question" /></button>
      {open && (
        <div id={id} role="region" aria-label={play.stats.help} className="help-pop">
          <p className="mb-2 font-medium">{play.stats.helpIntro}</p>
          <dl className="space-y-1">
            {keys.map((key) => (
              <div key={key}>
                <dt className="inline font-semibold">{vi.stats[key]}: </dt>
                <dd className="inline text-fg-2">{play.stats.meaning[key]}</dd>
              </div>
            ))}
          </dl>
          <button type="button" className="btn btn-ghost mt-2" onClick={() => setOpen(false)}>{play.stats.helpClose}</button>
        </div>
      )}
    </span>
  );
}

export function StatBars({ stats }: { stats?: Stats }) {
  if (!stats) return null;
  const keys = [...CORE, ...EXTRA.filter((key) => (stats[key] ?? 0) !== 0)];
  return (
    <section className="panel p-4">
      <div className="mb-2 flex items-center justify-between gap-2">
        <h2 className="panel-title"><Icon name="stats" className="panel-icon" />{play.stats.label}</h2>
        <StatsHelp keys={keys} />
      </div>
      <dl className="grid gap-y-1" aria-label={play.stats.label}>
        {keys.map((key) => {
          const value = stats[key] ?? 0;
          return (
            <StatRow key={key} id={key} name={vi.stats[key]} value={value} percent={fill(key, value)}
              centered={key === "renown"} hatched={key === "heat"} tone={`stat-${key}`} />
          );
        })}
      </dl>
    </section>
  );
}

export function SkillBars({ skills }: { skills: Record<string, number> }) {
  return (
    <section aria-label={vi.skillsTitle} className="sub-block">
      <h3 className="mb-2 font-semibold">{vi.skillsTitle}</h3>
      <dl className="space-y-1">
        {Object.entries(vi.skills).map(([id, name]) => (
          <StatRow key={id} id={id} name={name} value={skills[id] ?? 0} percent={skills[id] ?? 0} tone="stat-skill" />
        ))}
      </dl>
    </section>
  );
}

/** The Deeds the Life recorded, counted by kind, shown at Judgment beside the Legacy (ADR 0002: neutral records the
 *  Faith interprets). */
export function DeedsPanel({ deeds }: { deeds: readonly { kind: string }[] }) {
  const counts = new Map<string, number>();
  for (const d of deeds) counts.set(d.kind, (counts.get(d.kind) ?? 0) + 1);
  if (counts.size === 0) return null;
  return (
    <section aria-label={vi.deedsTitle} className="panel p-4 text-left">
      <h2 className="panel-title"><Icon name="legacy" className="panel-icon" />{vi.deedsTitle}</h2>
      <ul className="mt-2 flex flex-wrap gap-2 text-sm">
        {[...counts].sort((a, b) => b[1] - a[1]).map(([kind, n]) => (
          <li key={kind} className="spend-pill">{vi.deeds[kind] ?? kind} × {n}</li>
        ))}
      </ul>
      <p className="mt-2 text-xs text-fg-2">{vi.deedsNote}</p>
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
    <section aria-label={vi.legacyTitle} className="panel p-4 text-left">
      <h2 className="panel-title"><Icon name="legacy" className="panel-icon" />{vi.legacyTitle}</h2>
      <dl className="mt-2 space-y-1">
        {axes.map(([key, v]) => (
          <StatRow key={key} id={key} name={vi.legacy[key]} value={v} percent={v} tone="stat-legacy" />
        ))}
      </dl>
    </section>
  );
}
