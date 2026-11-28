import type { Figure, ImprintView, LifeView, WorkView } from "../gen/cestlavie/v1/life_pb";
import { label, vi } from "../i18n";
import { stageOf, type Roster } from "../useLifeRun";
import { play } from "./strings";

/** "Năm nay dồn sức cho": the Occupation context, then one chip per Focus with its effect hint beneath (see engine focus.go). */
export function FocusChips({ value, age, context, busy, onFocus }: {
  value: string; age: number; context: string; busy: boolean; onFocus: (id: string) => void;
}) {
  return (
    <div role="group" aria-label={vi.work.focus} className="space-y-2">
      <div>
        <p className="font-display text-lg font-bold leading-tight">{play.focus.title}</p>
        <p className="text-sm text-fg-2">{context}</p>
      </div>
      {age < 6 && <p className="text-sm">{play.focus.babyNote}</p>}
      <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
        {Object.entries(vi.work.focuses).map(([id, name]) => (
          <button key={id} type="button" className="focus-chip" aria-pressed={value === id} disabled={busy}
            onClick={() => onFocus(id)}>
            <span className="text-sm font-semibold leading-tight">{name}</span>
            <small>{play.focus.hints[id as keyof typeof play.focus.hints]}</small>
          </button>
        ))}
      </div>
    </div>
  );
}

export function WorkPanel({ work, age, busy, error, hasOfferCard, onAccept, onSearch }: {
  work: WorkView; age: number; busy: boolean; error: boolean;
  hasOfferCard: boolean; onAccept: (id: string) => void; onSearch: () => void;
}) {
  const v = vi.work;
  const offers = work.offers ?? [];
  return (
    <section aria-label={v.occupation} className="sub-block text-sm">
      <h3 className="mb-1 font-semibold">{v.occupation}</h3>
      <p>{work.occupationName || (work.retired ? v.retired : v.none)}</p>
      {work.rankName && (
        <dl className="flex flex-wrap gap-x-2">
          <dt className="text-fg-2">{v.rank}</dt><dd>{work.rankName}</dd>
        </dl>
      )}
      {!hasOfferCard && offers.length > 0 && (
        <div className="mt-3">
          <h4 className="font-medium">{v.offers}</h4>
          <ul className="mt-1 space-y-1">
            {offers.map((offer) => (
              <li key={offer.id}>
                <button type="button" className="btn btn-ghost w-full justify-start" disabled={busy} onClick={() => onAccept(offer.id)}>
                  {offer.name}
                </button>
              </li>
            ))}
          </ul>
        </div>
      )}
      {age >= 18 && !work.retired && offers.length === 0 && (
        <button type="button" className="btn btn-ghost mt-2" disabled={busy} onClick={onSearch}>
          {v.search}
        </button>
      )}
      {error && <p role="alert" className="mt-2 tone-hardship">{v.error}</p>}
    </section>
  );
}

/** Main and secondary Pursuit. Usable while the clock runs: the server re-simulates from here.
 *  `open` holds the Pursuits that can be taken in the displayed year (age, era, Territory). */
export function PursuitPicker({
  life, open, busy, onChange,
}: { life: LifeView; open: string[]; busy: boolean; onChange: (main: string, secondary: string) => void }) {
  // Realm Pursuits that travel or open the Rebirth Gate only work as the main one.
  const withSecondary = stageOf(life) === "life";
  const usable = (id: string) => {
    return open.includes(id);
  };
  const select = (name: string, value: string, withNone: boolean, set: (v: string) => void) => (
    <label className="flex items-center justify-between gap-2 text-sm">
      <span className="text-fg-2">{name}</span>
      <select
        aria-label={name}
        className="rounded-lg border border-line bg-surface px-2 py-1.5 text-fg"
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
      <h3 className="font-semibold">{vi.pursuit.title}</h3>
      {select(vi.pursuit.main, life.pursuitMain, false, (v) => onChange(v, life.pursuitSecondary === v ? "" : life.pursuitSecondary))}
      {withSecondary && select(vi.pursuit.secondary, life.pursuitSecondary, true, (v) => onChange(life.pursuitMain, v))}
    </section>
  );
}

export const KIND_STYLE: Record<string, string> = {
  positive: "bg-emerald-900 text-emerald-200",
  negative: "bg-red-900 text-red-200",
  mixed: "bg-yellow-900 text-yellow-200",
};

export function ImprintList({ imprints }: { imprints: ImprintView[] }) {
  if (imprints.length === 0) return null;
  return (
    <section aria-label={vi.afterlife.imprintsTitle} className="panel space-y-3 p-4">
      <h2 className="panel-title">{vi.afterlife.imprintsTitle}</h2>
      <ul className="space-y-1 text-sm">
        {imprints.map((im) => (
          <li key={im.id} title={im.text}>
            <span className="font-medium">{im.name}</span>{" "}
            <span className={`rounded px-1.5 py-0.5 text-xs ${KIND_STYLE[im.kind] ?? ""}`}>
              {label(vi.afterlife.kinds, im.kind)}
            </span>
            <span className="block text-xs text-fg-2">
              {vi.afterlife.imprintLeft} {im.left} {vi.afterlife.imprintLives}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** The Afterlife Role the Soul holds and its rank on the ladder. */
export function RolePanel({ life }: { life: LifeView }) {
  const role = life.role;
  if (!role) return null;
  return (
    <section aria-label={vi.afterlife.roleTitle} className="panel space-y-3 p-4">
      <h2 className="panel-title">{vi.afterlife.roleTitle}</h2>
      <p className="text-sm">
        <span className="font-medium">{role.name}</span>
        <span className="block text-fg-2">
          {vi.afterlife.rank} {role.rankName} ({role.rankNo}/{role.ranks})
          {role.reigning && <span className="ml-2 rounded bg-violet-900 px-1.5 py-0.5 text-xs text-violet-200">{vi.afterlife.reigning}</span>}
        </span>
      </p>
    </section>
  );
}

/** The quest log: every quest started, with its state and the step waiting. */
export function QuestLog({ life }: { life: LifeView }) {
  const quests = life.quests ?? [];
  if (quests.length === 0) return null;
  return (
    <section aria-label={vi.afterlife.questsTitle} className="panel space-y-3 p-4">
      <h2 className="panel-title">{vi.afterlife.questsTitle}</h2>
      <ul className="space-y-1 text-sm">
        {quests.map((q) => (
          <li key={q.id}>
            <span className="font-medium">{q.name}</span>{" "}
            <span className="text-xs text-fg-2">({label(vi.afterlife.questStates, q.state)})</span>
            <ol className="ml-4 list-decimal text-xs text-fg-2">
              {q.played.map((p, i) => (
                <li key={i}>{p}</li>
              ))}
              {q.current && <li className="text-accent">{q.current}</li>}
            </ol>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** The descendants and old enemies of the dead Life the Afterlife watches: who still lives, blessed or haunted. */
export function LivingList({ living, starving }: { living: Figure[]; starving: boolean }) {
  if (living.length === 0 && !starving) return null;
  return (
    <section aria-label={vi.living.title} className="panel space-y-3 p-4">
      <h2 className="panel-title">{vi.living.title}</h2>
      {starving && <p className="text-sm tone-hardship">{vi.living.starving}</p>}
      <ul className="space-y-1 text-sm">
        {living.map((f) => (
          <li key={f.id} className={f.alive ? "" : "text-fg-2 line-through"}>
            <span className="font-medium">{f.name}</span>{" "}
            <span className="text-fg-2">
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

export function FigureList({ roster, year }: { roster: Roster | null; year: number }) {
  const passed = Math.max(0, year - (roster?.year ?? year));
  return (
    <section aria-label={vi.figures.title} className="panel w-full space-y-3 p-4">
      <h2 className="panel-title">{vi.figures.title}</h2>
      <ul className="space-y-3 text-sm">
        {(roster?.figures ?? []).map((f: Figure) => (
          <li key={f.id} className={`flex items-center gap-3 ${f.alive ? "" : "text-fg-2"}`}
            title={f.alive ? play.family.bond(f.attachment, f.loyalty) : undefined}>
            <span aria-hidden="true" className={`grid size-9 shrink-0 place-items-center rounded-full font-display font-bold ${
              f.alive ? "bg-accent/15 text-accent" : "bg-fg/10 text-fg-2"}`}>
              {play.family.initial(f.name)}
            </span>
            <span className="min-w-0">
              <span className={`block font-medium ${f.alive ? "" : "line-through"}`}>{f.name}</span>
              <span className="block text-xs text-fg-2">
                {label(vi.roles, f.role)} · {f.alive ? f.age + passed : f.age} {vi.figures.age}
                {f.alive ? "" : ` · ${vi.figures.dead}`}
              </span>
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
