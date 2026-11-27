import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { vi } from "./i18n";
import type { TerritoryFacts } from "./gen/cestlavie/v1/life_pb";

export function SidePanelLayout({ children }: { children: ReactNode }) {
  const [open, setOpen] = useState(false);
  const id = useId();
  const toggle = useRef<HTMLButtonElement>(null);
  const closeButton = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (open && closeButton.current?.getClientRects().length) closeButton.current.focus();
  }, [open]);
  const close = () => {
    setOpen(false);
    toggle.current?.focus();
  };
  return (
    <div>
      <button ref={toggle} type="button" aria-controls={id} aria-expanded={open}
        className="rounded border border-page-border bg-page-panel px-3 py-2 text-sm md:hidden"
        onClick={() => setOpen((value) => !value)}>
        {vi.sidePanels.title}
      </button>
      <section id={id} aria-label={vi.sidePanels.title} className={`${open ? "fixed inset-x-0 bottom-0 z-40 max-h-[72svh] overflow-y-auto rounded-t-xl border-t border-page-border bg-page-panel p-4 pb-[max(1rem,env(safe-area-inset-bottom))] shadow-xl" : "hidden"} space-y-3 md:static md:block md:max-h-none md:overflow-visible md:rounded-none md:border-0 md:bg-transparent md:p-0 md:shadow-none`}
        onKeyDown={(event) => {
          if (event.key === "Escape" && open) close();
        }}>
        {open && <button ref={closeButton} type="button" className="block rounded border border-page-border px-3 py-1 text-sm md:hidden"
          onClick={close}>{vi.sidePanels.close}</button>}
        {children}
      </section>
    </div>
  );
}

export function LifeMap({ birthYear, lifeExpectancy, happiness }: {
  birthYear: number;
  lifeExpectancy: number;
  happiness: number[];
}) {
  const expectedAge = Math.round(lifeExpectancy);
  const expectedLabel = vi.sidePanels.birthLifeExpectancy(expectedAge);
  const marker = "outline-2 outline-offset-1 outline-page-ink";
  const columns = 12;
  return (
    <section aria-label={vi.sidePanels.lifeMap} className="space-y-2 rounded border border-page-border p-3">
      <h2 className="font-medium">{vi.sidePanels.lifeMap}</h2>
      <ol role="list" className="grid w-fit auto-rows-3 grid-cols-[repeat(12,0.75rem)] gap-1">
          {happiness.map((value, age) => {
            const label = `${birthYear + age} · ${vi.stats.happiness} ${value}`;
            return (
              <li key={age} aria-label={label} title={label} className={`size-3 rounded-xs ${age === expectedAge ? marker : ""}`}
                style={{ backgroundColor: `hsl(${value * 1.2} 65% 43%)` }} />
            );
          })}
        {expectedAge >= happiness.length && (
          <li aria-hidden="true" title={expectedLabel} className={`size-3 rounded-xs ${marker}`}
            style={{ gridColumn: expectedAge % columns + 1, gridRow: Math.floor(expectedAge / columns) + 1 }} />
        )}
      </ol>
      <p className="text-xs text-page-muted">{expectedLabel}</p>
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
    <section aria-label={vi.sidePanels.cohort} className="space-y-2 rounded border border-page-border p-3">
      <h2 className="font-medium">{vi.sidePanels.cohort}</h2>
      <svg viewBox="0 0 248 130" className="w-full" role="img" aria-label={vi.sidePanels.cohort}>
        {milestones.map((percent) => (
          <g key={percent} className="text-page-muted">
            <line x1={31} x2={236} y1={y(percent / 100)} y2={y(percent / 100)}
              stroke="currentColor" strokeOpacity={0.55} strokeDasharray="3 3" />
            <text x={0} y={y(percent / 100) + 3} fill="currentColor" fontSize={10}>{percent}%</text>
          </g>
        ))}
        <path d="M31 10V110H236" fill="none" className="stroke-page-border" />
        <polyline points={survival.map((value, year) => `${x(year)},${y(value)}`).join(" ")}
          fill="none" className="stroke-page-amber" strokeWidth={2} />
        <circle cx={x(shownAge)} cy={y(share)} r={3} className="fill-page-amber" />
        <text x={31} y={125} className="fill-page-muted" fontSize={10}>0</text>
        <text x={236} y={125} textAnchor="end" className="fill-page-muted" fontSize={10}>{vi.sidePanels.age(lastAge)}</text>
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
    <section aria-label={labels.facts} className="space-y-2 rounded border border-page-border p-3">
      <h2 className="font-medium">{labels.facts}</h2>
      <p className="text-sm text-page-muted">{territoryName} · {facts.year}</p>
      <dl className="space-y-2 text-sm">
        {rows.map(([label, value, source]) => value && (
          <div className="border-t border-page-border pt-1" key={label}>
            <dt className="text-page-muted">{label}</dt>
            <dd>{value} {source && <span className="text-xs text-page-muted">(<span>{source}</span>)</span>}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
