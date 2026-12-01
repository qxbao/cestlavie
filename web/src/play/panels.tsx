import type { Figure, ImprintEffect, ImprintView, LifeView, WorkView, KarmaLine } from "../gen/cestlavie/v1/life_pb";
import { imprintEffectLines } from "./imprintEffects";
import { label, vi } from "../i18n";
import type { Roster } from "../useLifeRun";
import { play } from "./strings";
import { Notice } from "../ui/Notice";
import { Icon } from "../ui/icons";

export function WorkPanel({ work, age, busy, error, hasOfferCard, onAccept, onSearch, owns = [] }: {
  work: WorkView; age: number; busy: boolean; error: boolean;
  hasOfferCard: boolean; onAccept: (id: string) => void; onSearch: () => void;
  /** The businesses the Life owns: an owner without a job is not "without work" (2026-11-30 playtest). */
  owns?: readonly string[];
}) {
  const v = vi.work;
  const offers = work.offers ?? [];
  return (
    <section aria-label={v.occupation} className="sub-block text-sm">
      <h3 className="mb-1 font-semibold">{v.occupation}</h3>
      <p>{work.occupationName ? (work.retired ? v.retiredFrom(work.occupationName) : work.occupationName) : work.retired ? v.retired : owns.length > 0 ? v.owner : v.none}</p>
      {owns.length > 0 && (
        <dl className="flex flex-wrap gap-x-2">
          <dt className="text-fg-2">{v.owns}</dt><dd>{owns.join(", ")}</dd>
        </dl>
      )}
      {work.rankName && (
        <dl className="flex flex-wrap gap-x-2">
          <dt className="text-fg-2">{v.rank}</dt><dd>{work.rankName}</dd>
        </dl>
      )}
      {work.office && (
        <dl className="flex flex-wrap gap-x-2">
          <dt className="text-fg-2">{v.office}</dt><dd>{work.office.title}</dd>
        </dl>
      )}
      {(work.insuredYears > 0 || work.uninsured) && (
        <dl className="flex flex-wrap gap-x-2">
          <dt className="text-fg-2">{v.insured}</dt>
          <dd>
            {work.insuredYears > 0 && v.insuredYears(work.insuredYears)}
            {work.insuredYears > 0 && work.uninsured && " · "}
            {work.uninsured && <span className="text-fg-2">{v.uninsured}</span>}
          </dd>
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
        <div className="mt-2 flex flex-wrap items-center gap-x-2">
          <button type="button" className="btn btn-ghost" disabled={busy || work.searched} onClick={onSearch}>
            <Icon name="search" />{v.search}
          </button>
          {work.searched && <span className="text-xs text-fg-2">{v.searched}</span>}
        </div>
      )}
      {error && <div className="mt-2"><Notice>{v.error}</Notice></div>}
    </section>
  );
}

export const KIND_STYLE: Record<string, string> = {
  positive: "bg-emerald-900 text-emerald-200",
  negative: "bg-red-900 text-red-200",
  mixed: "bg-yellow-900 text-yellow-200",
};

/** The rarity of an Imprint (ADR 0033): how hard it is to get, and so how strong it may be. */
export const RARITY_STYLE: Record<string, string> = {
  common: "border border-line text-fg-2",
  rare: "bg-sky-900 text-sky-200",
  legendary: "bg-amber-700 text-amber-100",
};

export function RarityBadge({ rarity, className = "" }: { rarity?: string; className?: string }) {
  if (!rarity) return null;
  return (
    <span className={`rounded px-1.5 py-0.5 text-xs ${RARITY_STYLE[rarity] ?? ""} ${className}`} data-rarity={rarity}>
      {label(vi.afterlife.rarities, rarity)}
    </span>
  );
}

export function ImprintList({ imprints, pending = [] }: { imprints: ImprintView[]; pending?: ImprintView[] }) {
  if (imprints.length === 0 && pending.length === 0) return null;
  return (
    <section aria-label={vi.afterlife.imprintsTitle} className="panel space-y-3 p-4">
      <h2 className="panel-title"><Icon name="imprints" className="panel-icon" />{vi.afterlife.imprintsTitle}</h2>
      <ul className="space-y-1 text-sm">
        {imprints.map((im) => (
          <li key={im.id}>
            <details className="fold">
              <summary>
                <span className="font-medium">{im.name}</span>{" "}
                <span className={`rounded px-1.5 py-0.5 text-xs ${KIND_STYLE[im.kind] ?? ""}`}>
                  {label(vi.afterlife.kinds, im.kind)}
                </span>{" "}
                <RarityBadge rarity={im.rarity} />
                <span className="block text-xs text-fg-2">
                  {vi.afterlife.imprintLeft} {im.left} {vi.afterlife.imprintLives}
                </span>
              </summary>
              <ImprintDetail text={im.text} effects={im.effects}
                origin={im.earned ? vi.afterlife.imprintEarned(im.lifeNo) : im.lifeNo ? vi.afterlife.imprintFrom(im.from, im.lifeNo) : vi.afterlife.imprintAtStart} />
            </details>
          </li>
        ))}
        {pending.map((im) => (
          <li key={`pending/${im.id}`}>
            <details className="fold">
              <summary>
                <span className="font-medium">{im.name}</span>{" "}
                <span className={`rounded px-1.5 py-0.5 text-xs ${KIND_STYLE[im.kind] ?? ""}`}>
                  {label(vi.afterlife.kinds, im.kind)}
                </span>{" "}
                <RarityBadge rarity={im.rarity} />
                <span className="block text-xs text-fg-2">{vi.afterlife.imprintPending}</span>
              </summary>
              <ImprintDetail text={im.text} effects={im.effects} origin={vi.afterlife.imprintEarned(im.lifeNo)} />
            </details>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** The Karma Ledger ("Nợ ân oán", ADR 0028): the open debts the player remembers, each marked when it came from an
 *  earlier Life, and one line for those Meng Po's soup made the Soul forget (they still come due). Never says when. */
export function KarmaList({ lines, forgotten }: { lines: readonly KarmaLine[]; forgotten: number }) {
  if (lines.length === 0 && forgotten === 0) return null;
  const labels = vi.karma;
  return (
    <section aria-label={labels.title} className="panel space-y-2 p-4">
      <h2 className="panel-title"><Icon name="karma" className="panel-icon" />{labels.title}</h2>
      <ul className="space-y-1 text-sm">
        {lines.map((k) => (
          <li key={`${k.kind}/${k.past}`}>
            {k.text}{k.past && <span className="text-xs text-fg-2"> · {labels.past}</span>}
          </li>
        ))}
      </ul>
      {forgotten > 0 && <p className="text-sm italic text-fg-2">{labels.forgotten(forgotten)}</p>}
    </section>
  );
}

/** What an Imprint is and does: its text, one line per effect, and where it came from (ADR 0022). */
export function ImprintDetail({ text, effects, origin }: { text: string; effects?: readonly ImprintEffect[]; origin?: string }) {
  const lines = imprintEffectLines(effects ?? []);
  return (
    <div className="mt-1 space-y-1 text-xs">
      <p>{text}</p>
      {lines.length > 0 ? (
        <ul className="list-disc pl-4">{lines.map((line) => <li key={line}>{line}</li>)}</ul>
      ) : <p className="text-fg-2">{vi.afterlife.book.noEffects}</p>}
      {origin && <p className="text-fg-2">{origin}</p>}
    </div>
  );
}

/** The Afterlife Role the Soul holds and its rank on the ladder. */
export function RolePanel({ life }: { life: LifeView }) {
  const role = life.role;
  if (!role) return null;
  return (
    <section aria-label={vi.afterlife.roleTitle} className="panel space-y-3 p-4">
      <h2 className="panel-title"><Icon name="role" className="panel-icon" />{vi.afterlife.roleTitle}</h2>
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
      <h2 className="panel-title"><Icon name="quests" className="panel-icon" />{vi.afterlife.questsTitle}</h2>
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
export function LivingList({ living, starving, text }: { living: Figure[]; starving: boolean; text?: string }) {
  if (living.length === 0 && !starving) return null;
  return (
    <section aria-label={vi.living.title} className="panel space-y-3 p-4">
      <h2 className="panel-title"><Icon name="living" className="panel-icon" />{vi.living.title}</h2>
      {starving && <p className="text-sm tone-hardship">{text || vi.living.starving}</p>}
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

/** The people panel. In a Life the living Figures are aged to the shown year; the shades met in an Afterlife keep
 *  the age the engine gives them (they do not grow older), so `ageless` adds no years. */
export function FigureList({ roster, year, ageless = false }: { roster: Roster | null; year: number; ageless?: boolean }) {
  const passed = ageless ? 0 : Math.max(0, year - (roster?.year ?? year));
  // Old friends leave the list (ADR 0023); one line counts the living ones.
  const shown = (roster?.figures ?? []).filter((f) => f.role !== "old_friend");
  const oldFriends = (roster?.figures ?? []).filter((f) => f.role === "old_friend" && f.alive).length;
  return (
    <section aria-label={vi.figures.title} className="panel w-full space-y-3 p-4">
      <h2 className="panel-title"><Icon name="figures" className="panel-icon" />{vi.figures.title}</h2>
      <ul className="space-y-3 text-sm">
        {shown.map((f: Figure) => (
          <li key={f.id} className={`flex items-center gap-3 ${f.alive ? "" : "text-fg-2"}`}
            title={f.alive ? play.family.bond(f.attachment, f.loyalty) : undefined}>
            <span aria-hidden="true" className={`grid size-9 shrink-0 place-items-center rounded-full font-display font-bold ${
              f.alive ? "bg-accent/15 text-accent" : "bg-fg/10 text-fg-2"}`}>
              {play.family.initial(f.name)}
            </span>
            <span className="min-w-0">
              <span className={`block font-medium ${f.alive ? "" : "line-through"}`}>{f.name}</span>
              <span className="block text-xs text-fg-2">
                {f.kinLabel || label(vi.roles, f.role)} · {f.alive ? f.age + passed : f.age} {vi.figures.age}
                {f.alive && f.work ? ` · ${f.work}` : ""}
                {f.alive ? "" : ` · ${vi.figures.dead}`}
                {f.twin ? ` · ${vi.figures.twin}` : ""}
                {f.bestFriend ? ` · ${vi.figures.bestFriend}` : ""}
                {f.alive && f.estranged ? ` · ${vi.figures.estranged}` : ""}
                {f.alive && f.ill ? ` · ${vi.figures.ill}` : ""}
              </span>
            </span>
          </li>
        ))}
      </ul>
      {oldFriends > 0 && <p className="text-xs text-fg-2">{vi.figures.oldFriends(oldFriends)}</p>}
    </section>
  );
}
