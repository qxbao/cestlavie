import { useEffect, useRef } from "react";
import type { Api } from "./api";
import type { Stats } from "./gen/cestlavie/v1/life_pb";
import { SPEEDS, useLifeRun, type FeedItem } from "./useLifeRun";

const STAT_LABELS: [keyof Omit<Stats, "$typeName" | "$unknown">, string][] = [
  ["health", "Sức khoẻ"],
  ["happiness", "Hạnh phúc"],
  ["relations", "Quan hệ"],
  ["knowledge", "Tri thức"],
];

function StatBars({ stats }: { stats?: Stats }) {
  if (!stats) return null;
  return (
    <dl className="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-4">
      {STAT_LABELS.map(([key, label]) => (
        <div key={key}>
          <dt className="text-xs text-stone-400">{label}</dt>
          <dd className="mt-1 h-2 rounded bg-stone-800" title={`${stats[key]}`}>
            <div className="h-2 rounded bg-amber-500" style={{ width: `${stats[key]}%` }} />
          </dd>
        </div>
      ))}
    </dl>
  );
}

function FeedLine({ item }: { item: FeedItem }) {
  if (item.kind === "outcome") {
    return (
      <li className="ml-12 text-amber-300">
        {item.entries.map((e, i) => (
          <span key={i}>{e.text} </span>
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
        {year.entries.map((e) => e.text).join(" ")}
        {year.decision && <span className="text-amber-300">{year.decision.title}…</span>}
      </span>
    </li>
  );
}

export function App({ api }: { api: Api }) {
  const run = useLifeRun(api);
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
        <div className="mt-6 text-left">
          <StatBars stats={last.stats} />
        </div>
        <button className="mt-8 rounded bg-amber-500 px-6 py-2 font-medium text-stone-900" onClick={run.start}>
          Sống một Kiếp khác
        </button>
      </main>
    );
  }

  return (
    <main className="mx-auto flex h-dvh max-w-2xl flex-col gap-4 p-4">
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
      </header>
      <StatBars stats={run.life.stats} />
      <ol className="flex-1 space-y-1 overflow-y-auto" aria-label="Dòng năm">
        {run.feed.map((item, i) => (
          <FeedLine key={i} item={item} />
        ))}
        <li ref={endRef} />
      </ol>
      {run.decision && (
        <section aria-label="Thẻ quyết định" className="rounded border border-amber-500 bg-stone-900 p-4">
          <h2 className="text-lg font-semibold">{run.decision.title}</h2>
          <p className="mt-1 text-stone-300">{run.decision.text}</p>
          <div className="mt-3 flex flex-wrap gap-2">
            {run.decision.choices.map((c) => (
              <button
                key={c.id}
                disabled={run.busy}
                className="rounded bg-amber-500 px-4 py-2 font-medium text-stone-900 disabled:opacity-50"
                onClick={() => run.choose(c.id)}
              >
                {c.label}
              </button>
            ))}
          </div>
        </section>
      )}
      {run.error && <p role="alert" className="text-red-400">{run.error.message}</p>}
    </main>
  );
}
