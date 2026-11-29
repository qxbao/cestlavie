import type { ReactNode } from "react";
import { vi } from "./i18n";
import { play } from "./play/strings";
import type { TerritoryFacts } from "./gen/cestlavie/v1/life_pb";
import { Icon } from "./ui/icons";

/** The world panels (life map, survival curve, facts) in one stack; they sit in the "Thế giới" tab or the right column. */
export function SidePanelLayout({ children }: { children: ReactNode }) {
  return <div className="space-y-3">{children}</div>;
}

/** Bản đồ Kiếp (1in8b's life map pattern): one square a year in rows of ten, reaching past the life expectancy.
 *  Lived years take a warmer tone the happier they were; the year shown now is ringed in red and the expected
 *  last year in light; big turns of the year (a marriage, a child, a move) carry a small mark. */
export function LifeMap({ birthYear, lifeExpectancy, happiness, age, marks = {}, sex = "", place = "" }: {
  birthYear: number;
  lifeExpectancy: number;
  happiness: number[];
  age: number;
  marks?: Record<number, string>;
  sex?: string;
  place?: string;
}) {
  const t = vi.sidePanels;
  const expectedAge = Math.round(lifeExpectancy);
  const lived = happiness.length;
  const squares = Math.ceil((Math.max(expectedAge, lived - 1) + 10) / 10) * 10;
  const tone = (value: number) => `color-mix(in srgb, var(--color-gold) ${Math.round(18 + Math.max(0, Math.min(100, value)) * 0.72)}%, var(--skin-surface-2))`;
  const years = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 1 }).format(lifeExpectancy);
  return (
    <section aria-label={t.lifeMap} className="panel space-y-3 p-4">
      <div className="flex items-baseline justify-between gap-2">
        <h2 className="panel-title"><Icon name="lifeMap" className="panel-icon" />{t.lifeMap}</h2>
        <span className="text-xs text-fg-2">{t.mapScale}</span>
      </div>
      <ol role="list" className="life-map">
        {Array.from({ length: squares }, (_, year) => {
          const value = year < lived ? happiness[year] : undefined;
          const mark = marks[year];
          const label = value === undefined ? `${birthYear + year}`
            : `${birthYear + year} · ${vi.stats.happiness} ${value}${mark ? ` · ${t.mapMarkNames[mark] ?? ""}` : ""}`;
          return (
            <li key={year} title={label} aria-label={value === undefined ? undefined : label} aria-hidden={value === undefined ? true : undefined}
              className="life-map-year" data-now={year === age} data-expected={year === expectedAge}
              style={value === undefined ? undefined : { backgroundColor: tone(value) }}>
              {mark && <span aria-hidden="true">{t.mapMarks[mark]}</span>}
            </li>
          );
        })}
      </ol>
      <p className="flex flex-wrap items-center gap-1.5 text-xs text-fg-2">
        {t.mapScale} · {t.mapLess}
        {[20, 55, 90].map((v) => <span key={v} aria-hidden="true" className="life-map-swatch" style={{ backgroundColor: tone(v) }} />)}
        {t.mapMore}
      </p>
      <p className="text-xs text-fg-2">
        {place ? t.mapExpected(t.mapWho[sex] ?? "một người", place, years, birthYear) : t.birthLifeExpectancy(expectedAge)} {t.mapNow}
      </p>
    </section>
  );
}

/** The switch for the history notes in the life record, beside the local facts they come from. */
export function HistoryNotesSwitch({ on, onChange }: { on: boolean; onChange: (on: boolean) => void }) {
  return (
    <button type="button" aria-pressed={on} className="panel menu-item px-4 py-3" onClick={() => onChange(!on)}>
      {vi.sidePanels.historyNotes}
      <span aria-hidden="true" className="menu-switch" />
    </button>
  );
}

const milestones = [90, 75, 50, 25, 10];

export function SurvivalCurve({ survival, age }: { survival: number[]; age: number }) {
  const lastAge = survival.length - 1;
  const shownAge = Math.min(Math.max(age, 0), lastAge);
  const share = survival[shownAge] ?? 0;
  const x = (year: number) => 31 + 205 * year / Math.max(lastAge, 1);
  const y = (value: number) => 10 + 100 * (1 - value);
  return (
    <section aria-label={vi.sidePanels.cohort} className="panel space-y-3 p-4">
      <h2 className="panel-title"><Icon name="cohort" className="panel-icon" />{vi.sidePanels.cohort}</h2>
      <svg viewBox="0 0 248 130" className="w-full" role="img" aria-label={vi.sidePanels.cohort}>
        {milestones.map((percent) => (
          <g key={percent} className="text-fg-2">
            <line x1={31} x2={236} y1={y(percent / 100)} y2={y(percent / 100)}
              stroke="currentColor" strokeOpacity={0.55} strokeDasharray="3 3" />
            <text x={0} y={y(percent / 100) + 3} fill="currentColor" fontSize={10}>{percent}%</text>
          </g>
        ))}
        <path d="M31 10V110H236" fill="none" className="stroke-line" />
        <polyline points={survival.map((value, year) => `${x(year)},${y(value)}`).join(" ")}
          fill="none" className="stroke-hoe" strokeWidth={2} />
        <circle cx={x(shownAge)} cy={y(share)} r={3} className="fill-hoe" />
        <text x={31} y={125} className="fill-fg-2" fontSize={10}>0</text>
        <text x={236} y={125} textAnchor="end" className="fill-fg-2" fontSize={10}>{vi.sidePanels.age(lastAge)}</text>
      </svg>
      <p className="text-sm">{vi.sidePanels.stillAlive(Math.round(100 * share))}</p>
    </section>
  );
}

const number = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 2 });
const percent = new Intl.NumberFormat("vi-VN", { style: "percent", maximumFractionDigits: 2 });

export function FactsPanel({ facts, territoryName }: { facts: TerritoryFacts; territoryName: string }) {
  const labels = vi.sidePanels;
  const rows = [
    [labels.population, facts.population && number.format(facts.population.value), facts.population?.sourceId],
    [labels.lifeExpectancy, facts.lifeExpectancy && `${number.format(facts.lifeExpectancy.value)} tuổi`, facts.lifeExpectancy?.sourceId],
    [labels.gdpPerCapita, facts.gdpPerCapita && labels.gdpValue(number.format(facts.gdpPerCapita.value)), facts.gdpPerCapita?.sourceId],
    [labels.urbanShare, facts.urbanShare && percent.format(facts.urbanShare.value), facts.urbanShare?.sourceId],
    [labels.gini, facts.gini && number.format(facts.gini.value), facts.gini?.sourceId],
    [labels.faithShares, facts.faithShares.map(({ faith, share }) =>
      `${vi.faiths[faith as keyof typeof vi.faiths] ?? vi.faiths.other} ${percent.format(share)}`).join(" · "), facts.faithSourceId],
    [labels.currency, facts.currency?.name, facts.currency?.sourceId],
    [labels.polity, facts.polity?.name, facts.polity?.sourceId],
  ];
  return (
    <section aria-label={labels.facts} className="panel p-4">
    <details className="fold">
      <summary>
        <span>
          <span className="panel-title block">{labels.facts}</span>
          <span className="block text-sm text-fg-2">{territoryName} · {facts.year}</span>
        </span>
      </summary>
      <dl className="mt-3 space-y-2 text-sm">
        {rows.map(([label, value, source]) => {
          const sourceName = source ? play.sources[source] : undefined;
          return value && (
            <div className="border-t border-line pt-2" key={label}>
              <dt className="text-fg-2">{label}</dt>
              <dd>{value} {sourceName && <span className="text-xs text-fg-2">(<span>{sourceName}</span>)</span>}</dd>
            </div>
          );
        })}
      </dl>
    </details>
    </section>
  );
}
