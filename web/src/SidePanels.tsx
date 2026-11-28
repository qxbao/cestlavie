import type { ReactNode } from "react";
import { vi } from "./i18n";
import { play } from "./play/strings";
import type { TerritoryFacts } from "./gen/cestlavie/v1/life_pb";

/** The world panels (life map, survival curve, facts) in one stack; they sit in the "Thế giới" tab or the right column. */
export function SidePanelLayout({ children }: { children: ReactNode }) {
  return <div className="space-y-3">{children}</div>;
}

export function LifeMap({ birthYear, lifeExpectancy, happiness }: {
  birthYear: number;
  lifeExpectancy: number;
  happiness: number[];
}) {
  const expectedAge = Math.round(lifeExpectancy);
  const expectedLabel = vi.sidePanels.birthLifeExpectancy(expectedAge);
  const marker = "outline-2 outline-offset-1 outline-fg";
  const columns = 10;
  return (
    <section aria-label={vi.sidePanels.lifeMap} className="panel space-y-3 p-4">
      <h2 className="panel-title">{vi.sidePanels.lifeMap}</h2>
      <ol role="list" className="grid grid-cols-10 gap-1">
          {happiness.map((value, age) => {
            const label = `${birthYear + age} · ${vi.stats.happiness} ${value}`;
            return (
              <li key={age} aria-label={label} title={label} className={`aspect-square rounded-[3px] transition-colors duration-500 ${age === expectedAge ? marker : ""}`}
                style={{ backgroundColor: `hsl(${value * 1.2} 65% 43%)` }} />
            );
          })}
        {expectedAge >= happiness.length && (
          <li aria-hidden="true" title={expectedLabel} className={`aspect-square rounded-[3px] ${marker}`}
            style={{ gridColumn: expectedAge % columns + 1, gridRow: Math.floor(expectedAge / columns) + 1 }} />
        )}
      </ol>
      <p className="text-xs text-fg-2">{expectedLabel}</p>
    </section>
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
      <h2 className="panel-title">{vi.sidePanels.cohort}</h2>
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
