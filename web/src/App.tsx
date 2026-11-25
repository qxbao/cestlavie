import { useEffect, useRef } from "react";
import type { Api } from "./api";
import type { Figure, Legacy, LifeView, Stats, Year } from "./gen/cestlavie/v1/life_pb";
import { label, vi } from "./i18n";
import { SPEEDS, useLifeRun, type FeedItem, type Roster } from "./useLifeRun";

type StatKey = keyof typeof vi.stats;
const STAT_KEYS = Object.keys(vi.stats) as StatKey[];

/** Bar fill in percent; Renown runs from −100 to 100. */
function fill(key: StatKey, v: number): number {
  return key === "renown" ? (v + 100) / 2 : v;
}

function StatBars({ stats }: { stats?: Stats }) {
  if (!stats) return null;
  return (
    <dl className="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-3">
      {STAT_KEYS.map((key) => (
        <div key={key}>
          <dt className="text-xs text-stone-400">{vi.stats[key]}</dt>
          <dd className="mt-1 h-2 rounded bg-stone-800" title={`${stats[key]}`}>
            <div
              className={`h-2 rounded ${key === "heat" ? "bg-red-500" : "bg-amber-500"}`}
              style={{ width: `${fill(key, stats[key])}%` }}
            />
          </dd>
        </div>
      ))}
    </dl>
  );
}

const RISK_STYLE: Record<string, string> = {
  low: "bg-emerald-900 text-emerald-200",
  medium: "bg-yellow-900 text-yellow-200",
  high: "bg-orange-900 text-orange-200",
  reckless: "bg-red-900 text-red-200",
};

function FeedLine({ item }: { item: FeedItem }) {
  if (item.kind === "outcome") {
    return (
      <li className="ml-12 text-amber-300">
        {item.entries.map((e, i) => (
          <span key={i}>
            {e.text}{" "}
            {e.explanation && <span className="block text-sm text-stone-400">{e.explanation}</span>}
          </span>
        ))}
      </li>
    );
  }
  const { year } = item;
  return (
    <li className="flex gap-3">
      <span className="w-12 shrink-0 text-right text-stone-500">{year.year}</span>
      <span>
        <span className="mr-2 text-stone-500">({year.age} tuổi)</span>
        {year.entries.map((e, i) => (
          <span key={i}>
            {e.text}{" "}
            {e.explanation && <span className="block text-sm text-stone-400">{e.explanation}</span>}
          </span>
        ))}
        {year.decision && <span className="text-amber-300">{year.decision.title}…</span>}
      </span>
    </li>
  );
}

/** Main and secondary Pursuit. Usable while the clock runs: the server re-simulates from here.
 *  `open` holds the Pursuits that can be taken in the displayed year (age, era, Territory). */
function PursuitPicker({
  life, open, busy, onChange,
}: { life: LifeView; open: string[]; busy: boolean; onChange: (main: string, secondary: string) => void }) {
  const usable = (id: string) => {
    return open.includes(id);
  };
  const select = (name: string, value: string, withNone: boolean, set: (v: string) => void) => (
    <label className="flex items-center justify-between gap-2 text-sm">
      <span className="text-stone-400">{name}</span>
      <select
        aria-label={name}
        className="rounded border border-stone-600 bg-stone-900 px-2 py-1"
        disabled={busy}
        value={value}
        onChange={(e) => set(e.target.value)}
      >
        {withNone && <option value="">{vi.pursuit.none}</option>}
        {(life.pursuits ?? []).map((p) => (
          <option key={p.id} value={p.id} disabled={!usable(p.id) && p.id !== value}>
            {p.name}
          </option>
        ))}
      </select>
    </label>
  );
  return (
    <section aria-label={vi.pursuit.title} className="space-y-2">
      <h2 className="font-semibold">{vi.pursuit.title}</h2>
      {select(vi.pursuit.main, life.pursuitMain, false, (v) => onChange(v, life.pursuitSecondary === v ? "" : life.pursuitSecondary))}
      {select(vi.pursuit.secondary, life.pursuitSecondary, true, (v) => onChange(life.pursuitMain, v))}
    </section>
  );
}

function SkillBars({ skills }: { skills: Record<string, number> }) {
  return (
    <section aria-label={vi.skillsTitle} className="space-y-1">
      <h2 className="font-semibold">{vi.skillsTitle}</h2>
      {Object.entries(vi.skills).map(([id, name]) => (
        <div key={id} className="flex items-center gap-2 text-sm">
          <span className="w-24 shrink-0 text-stone-400">{name}</span>
          <div className="h-2 flex-1 rounded bg-stone-800" title={`${skills[id] ?? 0}`}>
            <div className="h-2 rounded bg-sky-500" style={{ width: `${skills[id] ?? 0}%` }} />
          </div>
        </div>
      ))}
    </section>
  );
}

function FigureList({ roster, year }: { roster: Roster | null; year: number }) {
  const passed = Math.max(0, year - (roster?.year ?? year));
  return (
    <section aria-label={vi.figures.title} className="space-y-1">
      <h2 className="font-semibold">{vi.figures.title}</h2>
      <ul className="space-y-1 text-sm">
        {(roster?.figures ?? []).map((f: Figure) => (
          <li key={f.id} className={f.alive ? "" : "text-stone-500 line-through"}>
            <span className="font-medium">{f.name}</span>{" "}
            <span className="text-stone-400">
              {label(vi.roles, f.role)}, {f.alive ? f.age + passed : f.age} {vi.figures.age}
              {f.alive ? "" : ` (${vi.figures.dead})`}
            </span>
            {f.alive && (
              <span className="block text-xs text-stone-500">
                {vi.figures.attachment} {f.attachment} · {vi.figures.loyalty} {f.loyalty}
              </span>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}

function LegacyPanel({ legacy }: { legacy: Legacy }) {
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
            <dt className="w-32 shrink-0 text-stone-400">{vi.legacy[key]}</dt>
            <dd className="h-2 flex-1 rounded bg-stone-800" title={`${v}`}>
              <div className="h-2 rounded bg-amber-500" style={{ width: `${v}%` }} />
            </dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

export function App({ api, msPerYear }: { api: Api; msPerYear?: number }) {
  const run = useLifeRun(api, msPerYear);
  const endRef = useRef<HTMLLIElement>(null);
  useEffect(() => endRef.current?.scrollIntoView?.({ block: "end" }), [run.feed.length]);

  if (!run.life) {
    return (
      <main className="mx-auto max-w-xl p-8 text-center">
        <h1 className="text-3xl font-semibold">C'est la vie</h1>
        <button
          className="mt-8 rounded bg-amber-500 px-6 py-2 font-medium text-stone-900 disabled:opacity-50"
          disabled={run.busy}
          onClick={run.start}
        >
          Bắt đầu Kiếp
        </button>
        {run.error && <p role="alert" className="mt-4 text-red-400">{run.error.message}</p>}
      </main>
    );
  }

  if (run.dead) {
    const last = run.life;
    return (
      <main className="mx-auto max-w-xl p-8 text-center" aria-label="Màn hình chết">
        <h1 className="text-3xl font-semibold">Kiếp đã kết thúc</h1>
        <p className="mt-2 text-stone-400">
          {last.birthYear} – {last.year}, thọ {last.age} tuổi
        </p>
        <p className="mt-1 text-sm text-stone-500">
          {last.territoryName} · {last.polityName}
        </p>
        {last.legacy && <LegacyPanel legacy={last.legacy} />}
        <div className="mt-6 text-left">
          <StatBars stats={last.stats} />
        </div>
        <button className="mt-8 rounded bg-amber-500 px-6 py-2 font-medium text-stone-900" onClick={run.start}>
          Sống một Kiếp khác
        </button>
      </main>
    );
  }

  const now: Year | null = run.shown;
  const life = run.life;
  const year = now?.year ?? life.birthYear;
  const age = now?.age ?? 0;
  return (
    <main className="mx-auto flex h-dvh max-w-4xl flex-col gap-4 p-4">
      <header className="flex flex-wrap items-center gap-3">
        <button className="rounded border border-stone-600 px-3 py-1" onClick={run.togglePause}>
          {run.paused ? "Tiếp tục" : "Tạm dừng"}
        </button>
        <div className="flex gap-1" role="group" aria-label="Tốc độ">
          {SPEEDS.map((s) => (
            <button
              key={s}
              aria-pressed={run.speed === s}
              className={`rounded px-2 py-1 ${run.speed === s ? "bg-amber-500 text-stone-900" : "border border-stone-600"}`}
              onClick={() => run.setSpeed(s)}
            >
              {s}×
            </button>
          ))}
        </div>
        <span className="text-stone-400">{year} · {age} tuổi</span>
      </header>
      <StatBars stats={now?.stats ?? life.stats} />
      <div className="flex min-h-0 flex-1 flex-col gap-4 md:flex-row">
        <ol className="flex-1 space-y-1 overflow-y-auto" aria-label="Dòng năm">
          {run.feed.map((item, i) => (
            <FeedLine key={i} item={item} />
          ))}
          <li ref={endRef} />
        </ol>
        <aside className="w-full shrink-0 space-y-4 overflow-y-auto md:w-72">
          <PursuitPicker life={life} open={now?.openPursuits ?? []} busy={run.pursuitBusy} onChange={run.setPursuit} />
          <SkillBars skills={now?.skills ?? life.skills ?? {}} />
          <FigureList roster={run.roster} year={year} />
        </aside>
      </div>
      {run.decision && (
        <section aria-label="Thẻ quyết định" className="rounded border border-amber-500 bg-stone-900 p-4">
          <h2 className="text-lg font-semibold">{run.decision.title}</h2>
          <p className="mt-1 text-stone-300">{run.decision.text}</p>
          <div className="mt-3 flex flex-wrap gap-2">
            {run.decision.choices.map((c) => (
              <button
                key={c.id}
                disabled={run.busy}
                className="rounded bg-amber-500 px-4 py-2 text-left font-medium text-stone-900 disabled:opacity-50"
                onClick={() => run.choose(c.id)}
              >
                {c.label}
                <span className={`ml-2 rounded px-2 py-0.5 text-xs font-normal ${RISK_STYLE[c.risk] ?? ""}`}>
                  {label(vi.risk, c.risk)}
                </span>
              </button>
            ))}
          </div>
        </section>
      )}
      {run.error && <p role="alert" className="text-red-400">{run.error.message}</p>}
    </main>
  );
}
