import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import type { Api } from "./api";
import type { Decision, Figure, ImprintView, Legacy, LifeView, MortalView, Stats, Year } from "./gen/cestlavie/v1/life_pb";
import { Chronicle } from "./Chronicle";
import { LifeIdentity } from "./Identity";
import { label, vi } from "./i18n";
import { SceneView, type ScenePicture } from "./scene/SceneView";
import { SPEEDS, stageOf, useLifeRun, type FeedItem, type Roster } from "./useLifeRun";

type StatKey = keyof typeof vi.stats;
const STAT_KEYS = Object.keys(vi.stats) as StatKey[];

/** Bar fill in percent; Renown runs from −100 to 100. */
function fill(key: StatKey, v: number): number {
  return key === "renown" ? (v + 100) / 2 : v;
}

/** The Cosmology stats of the Afterlife (and the shared past-life memory), with their display names. */
function RealmStatBars({ life, values }: { life: LifeView; values?: Record<string, number> }) {
  return (
    <dl className="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-3" aria-label={life.realm?.name}>
      {(life.realm?.stats ?? []).map((st) => {
        const v = values?.[st.id] ?? st.value;
        return (
          <div key={st.id}>
            <dt className="text-xs text-stone-400">{st.name}</dt>
            <dd className="mt-1 h-2 rounded bg-stone-800" title={`${v}`}>
              <div className="h-2 rounded bg-violet-400" style={{ width: `${v}%` }} />
            </dd>
          </div>
        );
      })}
    </dl>
  );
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
              style={{ width: `${fill(key, stats[key] ?? 0)}%` }}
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
        <span className="mr-2 text-stone-500">
          {year.realmId ? `(${vi.afterlife.yearInRealm} ${year.age})` : `(${year.age} tuổi)`}
        </span>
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
  // Realm Pursuits that travel or open the Rebirth Gate only work as the main one.
  const withSecondary = stageOf(life) === "life";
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
      {withSecondary && select(vi.pursuit.secondary, life.pursuitSecondary, true, (v) => onChange(life.pursuitMain, v))}
    </section>
  );
}

const KIND_STYLE: Record<string, string> = {
  positive: "bg-emerald-900 text-emerald-200",
  negative: "bg-red-900 text-red-200",
  mixed: "bg-yellow-900 text-yellow-200",
};

function ImprintList({ imprints }: { imprints: ImprintView[] }) {
  if (imprints.length === 0) return null;
  return (
    <section aria-label={vi.afterlife.imprintsTitle} className="space-y-1">
      <h2 className="font-semibold">{vi.afterlife.imprintsTitle}</h2>
      <ul className="space-y-1 text-sm">
        {imprints.map((im) => (
          <li key={im.id} title={im.text}>
            <span className="font-medium">{im.name}</span>{" "}
            <span className={`rounded px-1.5 py-0.5 text-xs ${KIND_STYLE[im.kind] ?? ""}`}>
              {label(vi.afterlife.kinds, im.kind)}
            </span>
            <span className="block text-xs text-stone-500">
              {vi.afterlife.imprintLeft} {im.left} {vi.afterlife.imprintLives}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** The shadow-puppet stage, the main frame of the play screen (about a third of the viewport height). The card, when
 *  there is one, speaks as the dalang, the narrator, at the lower edge of the screen. */
function Stage({ picture, line, turn, still }: { picture: ScenePicture; line?: string; turn?: number; still: boolean }) {
  return (
    <figure className="shrink-0">
      <SceneView
        picture={picture}
        turn={turn}
        still={still}
        className={`mx-auto block aspect-video w-full max-w-[calc(33dvh*16/9)] ${line ? "rounded-t" : "rounded"}`}
      />
      {line && (
        <figcaption className="dalang mx-auto max-w-[calc(33dvh*16/9)] rounded-b px-3 py-2 text-sm md:text-base">{line}</figcaption>
      )}
    </figure>
  );
}

/** The scene between two stages: the Judgment, the Rebirth Gate's options with their costs, the Imprint to
 *  drop. The clock is stopped; the answer goes through Choose. */
function Scene({ scene, life, busy, onChoose }: {
  scene: Decision; life: LifeView; busy: boolean; onChoose: (id: string) => void;
}) {
  const stage = stageOf(life);
  const cost = (id: string) => life.gate?.options.find((o) => o.id === id)?.costText;
  const arriving = life.arrivingImprint;
  return (
    <section aria-label={scene.title} className="rounded border border-violet-400 bg-stone-900 p-4">
      <h2 className="text-lg font-semibold">{scene.title}</h2>
      {stage === "judgment" && life.judgment && !life.judgment.dissolution && (
        <p className="mt-2 text-violet-300">
          {vi.afterlife.judgmentRealm}: {life.judgment.realmName}
        </p>
      )}
      {stage === "gate" && life.gate?.forced && <p className="mt-2 text-sm text-stone-400">{vi.afterlife.forcedGate}</p>}
      {stage === "imprint" && arriving && (
        <p className="mt-2 text-sm text-stone-400">
          {vi.afterlife.imprintNew}: <span className="font-medium text-stone-200">{arriving.name}</span>. {arriving.text}
        </p>
      )}
      <div className="mt-3 flex flex-col gap-2">
        {scene.choices.map((c) => (
          <button
            key={c.id}
            disabled={busy}
            className="rounded bg-violet-300 px-4 py-2 text-left font-medium text-stone-900 disabled:opacity-50"
            onClick={() => onChoose(c.id)}
          >
            {stage === "imprint" ? `${vi.afterlife.drop} ${c.label}` : c.label}
            {stage === "gate" && cost(c.id) && (
              <span className="block text-sm font-normal text-stone-700">{cost(c.id)}</span>
            )}
          </button>
        ))}
      </div>
    </section>
  );
}

/** The Afterlife Role the Soul holds and its rank on the ladder. */
function RolePanel({ life }: { life: LifeView }) {
  const role = life.role;
  if (!role) return null;
  return (
    <section aria-label={vi.afterlife.roleTitle} className="space-y-1">
      <h2 className="font-semibold">{vi.afterlife.roleTitle}</h2>
      <p className="text-sm">
        <span className="font-medium">{role.name}</span>
        <span className="block text-stone-400">
          {vi.afterlife.rank} {role.rankName} ({role.rankNo}/{role.ranks})
          {role.reigning && <span className="ml-2 rounded bg-violet-900 px-1.5 py-0.5 text-xs text-violet-200">{vi.afterlife.reigning}</span>}
        </span>
      </p>
    </section>
  );
}

/** The quest log: every quest started, with its state and the step waiting. */
function QuestLog({ life }: { life: LifeView }) {
  const quests = life.quests ?? [];
  if (quests.length === 0) return null;
  return (
    <section aria-label={vi.afterlife.questsTitle} className="space-y-1">
      <h2 className="font-semibold">{vi.afterlife.questsTitle}</h2>
      <ul className="space-y-1 text-sm">
        {quests.map((q) => (
          <li key={q.id}>
            <span className="font-medium">{q.name}</span>{" "}
            <span className="text-xs text-stone-400">({label(vi.afterlife.questStates, q.state)})</span>
            <ol className="ml-4 list-decimal text-xs text-stone-400">
              {q.played.map((p, i) => (
                <li key={i}>{p}</li>
              ))}
              {q.current && <li className="text-violet-300">{q.current}</li>}
            </ol>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** Where and when a crossing happens: the mortal world on the mortal clock, apart from the Realm. */
function MortalPlace({ m }: { m: MortalView }) {
  return (
    <p className="text-sm text-sky-300">
      {vi.afterlife.crossingYear} {m.year} · {m.territoryName} · {m.polityName}
      {m.figure && (
        <span className="ml-2 text-sky-200">
          {m.figure.name} ({label(vi.roles, m.figure.role)}, {m.figure.age} {vi.figures.age})
        </span>
      )}
    </p>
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

/** The descendants and old enemies of the dead Life the Afterlife watches: who still lives, blessed or haunted. */
function LivingList({ living, starving }: { living: Figure[]; starving: boolean }) {
  if (living.length === 0 && !starving) return null;
  return (
    <section aria-label={vi.living.title} className="space-y-1">
      <h2 className="font-semibold">{vi.living.title}</h2>
      {starving && <p className="text-sm text-red-300">{vi.living.starving}</p>}
      <ul className="space-y-1 text-sm">
        {living.map((f) => (
          <li key={f.id} className={f.alive ? "" : "text-stone-500 line-through"}>
            <span className="font-medium">{f.name}</span>{" "}
            <span className="text-stone-400">
              {f.generation > 0 ? (vi.living.generations[f.generation] || ` `) : label(vi.roles, f.role)}, {f.age} {vi.figures.age}
              {f.alive ? "" : ` ()`}
            </span>
            {f.alive && f.blessing !== 0 && (
              <span className={`ml-2 rounded px-1.5 py-0.5 text-xs `}>
                {f.blessing > 0 ? vi.living.blessed : vi.living.haunted}
              </span>
            )}
          </li>
        ))}
      </ul>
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

/** An event card, a quest step or a crossing: a crossing is drawn apart from the Realm scenes. */
function DecisionCard({ decision, busy, onChoose }: { decision: Decision; busy: boolean; onChoose: (id: string) => void }) {
  const crossing = decision.scene === "crossing";
  const quest = decision.scene === "quest";
  const frame = crossing
    ? "border-sky-400 bg-sky-950"
    : quest
      ? "border-violet-400 bg-stone-900"
      : "border-amber-500 bg-stone-900";
  const button = crossing ? "bg-sky-300" : quest ? "bg-violet-300" : "bg-amber-500";
  const aria = crossing ? vi.afterlife.crossingScene : quest ? vi.afterlife.questScene : "Thẻ quyết định";
  return (
    <section aria-label={aria} className={`rounded border p-4 ${frame}`}>
      {(crossing || quest) && (
        <p className="text-xs uppercase tracking-wide text-stone-400">{aria}</p>
      )}
      <h2 className="text-lg font-semibold text-stone-100">{decision.title}</h2>
      {decision.mortal && <MortalPlace m={decision.mortal} />}
      <div className="mt-3 flex flex-wrap gap-2">
        {decision.choices.map((c) => (
          <button
            key={c.id}
            disabled={busy}
            className={`rounded px-4 py-2 text-left font-medium text-stone-900 disabled:opacity-50 ${button}`}
            onClick={() => onChoose(c.id)}
          >
            {c.label}
            {c.risk && (
              <span className={`ml-2 rounded px-2 py-0.5 text-xs font-normal ${RISK_STYLE[c.risk] ?? ""}`}>
                {label(vi.risk, c.risk)}
              </span>
            )}
          </button>
        ))}
      </div>
    </section>
  );
}

function StartSoulForm({ title, busy, onStart }: {
  title: string; busy: boolean; onStart: (name: string) => void;
}) {
  const [name, setName] = useState("");
  return (
    <form className="flex flex-wrap items-end gap-2" onSubmit={(event) => {
      event.preventDefault();
      if (!busy) onStart(name.trim());
    }}>
      <label className="flex flex-col gap-1 text-left text-sm">
        {vi.identity.firstName}
        <input
          className="rounded border border-stone-600 bg-stone-900 px-3 py-2"
          value={name}
          onChange={(event) => setName(event.target.value)}
          maxLength={80}
        />
      </label>
      <button className="rounded bg-amber-500 px-6 py-2 font-medium text-stone-900 disabled:opacity-50" disabled={busy}>
        {title}
      </button>
    </form>
  );
}

/** The Souls of the account: continue an unfinished one, or start another. */
function SoulList({ api, busy, onResume, onStart, onChronicle }: {
  api: Api; busy: boolean; onResume: (id: string) => void; onStart: (name: string) => void; onChronicle: () => void;
}) {
  const souls = useQuery({ queryKey: ["souls"], queryFn: () => api.listSouls({}), retry: false });
  const all = souls.data?.souls ?? [];
  const numbers = new Map(all.map((s, i) => [s.lifeId, i + 1])); // creation order: the same number in the Chronicle
  const running = all.filter((s) => s.status === "running");
  return (
    <section aria-label={vi.cycle.soulsTitle} className="mt-8 space-y-3 text-left">
      {running.length > 0 && <h2 className="font-semibold">{vi.cycle.soulsTitle}</h2>}
      <ul className="space-y-2">
        {running.map((s) => (
          <li key={s.lifeId} className="flex flex-wrap items-center justify-between gap-2 rounded border border-stone-700 bg-stone-900 p-3 text-stone-100">
            <span className="text-sm">
              <span className="font-medium">{vi.cycle.soul} {numbers.get(s.lifeId)}</span>{" "}
              <span className="text-stone-400">
                {s.livesLived} {vi.cycle.lives} · {vi.cycle.born} {s.birthYear}
                {s.territoryName ? ` · ${s.territoryName}` : ""}
              </span>
            </span>
            <button
              className="rounded bg-violet-300 px-3 py-1 font-medium text-stone-900 disabled:opacity-50"
              disabled={busy}
              onClick={() => onResume(s.lifeId)}
            >
              {vi.cycle.continue}
            </button>
          </li>
        ))}
      </ul>
      <div className="flex flex-wrap gap-2">
        <StartSoulForm title={running.length > 0 ? vi.cycle.newSoul : "Bắt đầu Kiếp"} busy={busy} onStart={onStart} />
        <button className="rounded border border-stone-600 px-4 py-2" onClick={onChronicle}>
          {vi.chronicle.title}
        </button>
      </div>
    </section>
  );
}

export function App({ api, msPerYear }: { api: Api; msPerYear?: number }) {
  const run = useLifeRun(api, msPerYear);
  const [page, setPage] = useState<"play" | "chronicle">("play");
  const endRef = useRef<HTMLLIElement>(null);
  useEffect(() => {
    // A block body: newer browsers return a Promise from scrollIntoView, and an effect may only return a cleanup.
    void endRef.current?.scrollIntoView?.({ block: "end" });
  }, [run.feed.length]);

  if (page === "chronicle") return <Chronicle api={api} onBack={() => setPage("play")} />;

  if (!run.life) {
    return (
      <main className="mx-auto max-w-xl p-8 text-center">
        <h1 className="text-3xl font-semibold">C'est la vie</h1>
        <SoulList api={api} busy={run.busy} onResume={run.resume} onStart={run.start} onChronicle={() => setPage("chronicle")} />
        {run.error && <p role="alert" className="mt-4 text-red-400">{run.error.message}</p>}
      </main>
    );
  }

  if (stageOf(run.life) === "dissolved") {
    return (
      <main className="mx-auto max-w-xl p-8 text-center" aria-label={vi.afterlife.dissolvedTitle}>
        <h1 className="text-3xl font-semibold">{vi.afterlife.dissolvedTitle}</h1>
        <p className="mt-4 text-stone-300">{run.life.judgment?.text}</p>
        <div className="mt-8 flex flex-wrap justify-center gap-2">
          <StartSoulForm title={vi.afterlife.newSoul} busy={run.busy} onStart={run.start} />
          <button className="rounded border border-stone-600 px-4 py-2" onClick={() => setPage("chronicle")}>
            {vi.chronicle.title}
          </button>
          <button className="rounded border border-stone-600 px-4 py-2" onClick={run.leave}>
            {vi.cycle.toList}
          </button>
        </div>
      </main>
    );
  }

  if (run.abided) {
    return (
      <main className="mx-auto max-w-xl p-8 text-center" aria-label={vi.afterlife.abidedTitle}>
        <h1 className="text-3xl font-semibold">{vi.afterlife.abidedTitle}</h1>
        <p className="mt-4 text-stone-300">{vi.afterlife.abidedText}</p>
        <div className="mt-8 flex flex-wrap justify-center gap-2">
          <StartSoulForm title={vi.afterlife.newSoul} busy={run.busy} onStart={run.start} />
          <button className="rounded border border-stone-600 px-4 py-2" onClick={() => setPage("chronicle")}>
            {vi.chronicle.title}
          </button>
          <button className="rounded border border-stone-600 px-4 py-2" onClick={run.leave}>
            {vi.cycle.toList}
          </button>
        </div>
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
        {last.identity && (
          <div className="mt-4 text-left">
            <LifeIdentity identity={last.identity} />
          </div>
        )}
        {last.legacy && <LegacyPanel legacy={last.legacy} />}
        <div className="mt-6 text-left">
          <StatBars stats={last.stats} />
        </div>
        <button className="mt-8 rounded bg-amber-500 px-6 py-2 font-medium text-stone-900" onClick={run.acknowledgeDeath}>
          {vi.afterlife.toJudgment}
        </button>
      </main>
    );
  }

  const now: Year | null = run.shown;
  const life = run.life;
  const inAfterlife = run.stage === "afterlife" || ((run.stage === "gate" || run.stage === "potion" || run.stage === "abiding") && !!life.realm);
  const year = now?.year ?? (inAfterlife ? 0 : life.birthYear);
  const age = now?.age ?? 0;
  const speaking = run.scene ?? run.decision;
  const stagePicture: ScenePicture = speaking?.picture ?? now?.picture ?? { kind: inAfterlife ? "afterlife" : "life" };
  const stageLine = speaking?.text;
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
        <span className="text-stone-400">
          {inAfterlife
            ? `${life.realm?.name ?? ""} · ${vi.afterlife.yearInRealm} ${year}`
            : `${year} · ${age} tuổi`}
          {life.kalpa > 1 ? ` · ${vi.cycle.kalpa} ${life.kalpa}` : ""}
        </span>
      </header>
      <Stage picture={stagePicture} line={stageLine} turn={now?.year} still={run.speed >= 8} />
      {!inAfterlife && life.identity && <LifeIdentity identity={life.identity} />}
      {inAfterlife ? <RealmStatBars life={life} values={now?.realmStats} /> : <StatBars stats={now?.stats ?? life.stats} />}
      <div className="flex min-h-0 flex-1 flex-col gap-4 md:flex-row">
        <ol className="flex-1 space-y-1 overflow-y-auto" aria-label="Dòng năm">
          {run.feed.map((item, i) => (
            <FeedLine key={i} item={item} />
          ))}
          <li ref={endRef} />
        </ol>
        <aside className="w-full shrink-0 space-y-4 overflow-y-auto md:w-72">
          <PursuitPicker life={life} open={now?.openPursuits ?? []} busy={run.pursuitBusy} onChange={run.setPursuit} />
          {!inAfterlife && <SkillBars skills={now?.skills ?? life.skills ?? {}} />}
          {inAfterlife && <RolePanel life={life} />}
          {inAfterlife && <QuestLog life={life} />}
          {inAfterlife && <LivingList living={run.living} starving={life.starving} />}
          <FigureList roster={run.roster} year={year} />
          <ImprintList imprints={life.imprints ?? []} />
        </aside>
      </div>
      {run.scene && <Scene scene={run.scene} life={life} busy={run.busy} onChoose={run.choose} />}
      {run.decision && <DecisionCard decision={run.decision} busy={run.busy} onChoose={run.choose} />}
      {run.error && <p role="alert" className="text-red-400">{run.error.message}</p>}
    </main>
  );
}
