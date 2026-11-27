import { useQuery } from "@tanstack/react-query";
import { memo, useEffect, useRef, useState } from "react";
import { playerError, type Api, type GameApi } from "./api";
import type { CurrencyConversion, Decision, Figure, HistoryNote, ImprintView, Legacy, LifeView, MortalView, Stats, WorkView } from "./gen/cestlavie/v1/life_pb";
import { Chronicle } from "./Chronicle";
import { ContextHint } from "./ContextHint";
import { AccountControls } from "./AccountControls";
import { LifeIdentity, SoulIdentity } from "./Identity";
import { costumeAt } from "./scene/atlas/territoryCostumes";
import { label, vi } from "./i18n";
import { AfterlifeMoneyPanel, BusinessPanel, MoneyPanel, moneyNumber } from "./MoneyPanel";
import { SceneView, type ScenePicture } from "./scene/SceneView";
import { SpendDialog } from "./SpendDialog";
import { ShareLifeButton } from "./ShareLifeButton";
import { SPEEDS, stageOf, useLifeRun, type FeedItem, type Roster } from "./useLifeRun";
import { FactsPanel, LifeMap, SidePanelLayout, SurvivalCurve } from "./SidePanels";
import { chooseWithKey, decisionKey } from "./decisionKeys";

type StatKey = keyof typeof vi.stats;
const STAT_KEYS = Object.keys(vi.stats) as StatKey[];

/** Bar fill in percent; Renown runs from −100 to 100. */
function fill(key: StatKey, v: number): number {
  return key === "renown" ? (v + 100) / 2 : v;
}

function ValueBar({ value, percent = value, color }: { value: number; percent?: number; color: string }) {
  return (
    <>
      <span aria-hidden="true" className="h-2 flex-1 rounded bg-page-track">
        <span className={`block h-full rounded ${color}`} style={{ width: `${percent}%` }} />
      </span>
      <span className="min-w-[4ch] text-right text-xs tabular-nums text-page-ink">{value}</span>
    </>
  );
}

/** The Cosmology stats of the Afterlife (and the shared past-life memory), with their display names. */
function RealmStatBars({ life, values }: { life: LifeView; values?: Record<string, number> }) {
  return (
    <dl className="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-3" aria-label={life.realm?.name}>
      {(life.realm?.stats ?? []).map((st) => {
        const v = values?.[st.id] ?? st.value;
        return (
          <div key={st.id}>
            <dt className="text-xs text-page-muted">{st.name}</dt>
            <dd className="flex items-center gap-2">
              <ValueBar value={v} color="bg-page-violet" />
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
      {STAT_KEYS.map((key) => {
        const value = stats[key] ?? 0;
        return (
          <div key={key}>
            <dt className="text-xs text-page-muted">{vi.stats[key]}</dt>
            <dd className="flex items-center gap-2" title={`${value}`}>
              <ValueBar value={value} percent={fill(key, value)}
                color={key === "heat" ? "bg-page-error" : "bg-page-amber"} />
            </dd>
          </div>
        );
      })}
    </dl>
  );
}

const RISK_STYLE: Record<string, string> = {
  low: "bg-emerald-900 text-emerald-200",
  medium: "bg-yellow-900 text-yellow-200",
  high: "bg-orange-900 text-orange-200",
  reckless: "bg-red-900 text-red-200",
};

function ConversionLine({ text, conversion }: { text: string; conversion: CurrencyConversion }) {
  const bands = conversion.savingsDepositQuote?.bands ?? [];
  return (
    <span className="my-1 block border-l-2 border-page-amber-border pl-2 text-page-amber">
      <strong className="mr-2">{vi.money.conversion}</strong>
      <span>{text || vi.money.conversionRate(moneyNumber(conversion.rate))}</span>
      {bands.length > 0 && (
        <span className="mt-1 block text-sm">
          <span className="font-medium">{vi.money.savingsDeposit}</span>
          {bands.map(({ rate, upTo }, index) => {
            const lower = bands[index - 1]?.upTo;
            return (
              <span key={upTo ?? "unbounded"} className="block">
                {vi.money.savingsDepositBand(
                  moneyNumber(rate),
                  lower === undefined ? undefined : moneyNumber(lower),
                  upTo === undefined ? undefined : moneyNumber(upTo),
                )}
              </span>
            );
          })}
        </span>
      )}
    </span>
  );
}

const FeedLine = memo(function FeedLine({ item, notes }: { item: FeedItem; notes?: HistoryNote[] }) {
  if (item.kind === "outcome") {
    return (
      <li className="ml-12 text-page-amber">
        {item.entries.map((e, i) => (
          <span key={i}>
            {e.text}{" "}
            {e.explanation && <span className="block text-sm text-page-muted">{e.explanation}</span>}
          </span>
        ))}
      </li>
    );
  }
  const { year } = item;
  return (
    <li className="flex gap-3">
      <span className="w-12 shrink-0 text-right text-page-muted">{year.year}</span>
      <span>
        <span className="mr-2 text-page-muted">
          {year.realmId ? `(${vi.afterlife.yearInRealm} ${year.age})` : `(${year.age} tuổi)`}
        </span>
        {year.entries.map((e, i) => (
          <span key={i}>
            {e.conversion ? (
              <ConversionLine text={e.text} conversion={e.conversion} />
            ) : <>{e.text}{" "}</>}
            {e.explanation && <span className="block text-sm text-page-muted">{e.explanation}</span>}
          </span>
        ))}
        {year.decision && <span className="text-page-amber">{year.decision.title}…</span>}
        {notes?.map((note) => (
          <span key={note.id} className="mt-1 block border-l-2 border-page-border pl-2 text-sm text-page-muted">
            {note.text} <cite className="wrap-anywhere text-xs">({note.source})</cite>
          </span>
        ))}
      </span>
    </li>
  );
});

function WorkPanel({ work, age, busy, error, hasOfferCard, onAccept, onSearch, onFocus }: {
  work: WorkView; age: number; busy: boolean; error: boolean;
  hasOfferCard: boolean; onAccept: (id: string) => void; onSearch: () => void; onFocus: (id: string) => void;
}) {
  const v = vi.work;
  const offers = work.offers ?? [];
  return (
    <section aria-label={v.occupation} className="money-sheet min-w-0 rounded border p-3 text-sm wrap-anywhere">
      <h2 className="mb-1 font-semibold text-page-amber">{v.occupation}</h2>
      <p>{work.occupationName || (work.retired ? v.retired : v.none)}</p>
      {work.rankName && (
        <dl className="flex flex-wrap gap-x-2">
          <dt className="text-page-muted">{v.rank}</dt><dd>{work.rankName}</dd>
        </dl>
      )}
      {!hasOfferCard && offers.length > 0 && (
        <div className="mt-3">
          <h3 className="font-medium text-page-amber">{v.offers}</h3>
          <ul className="mt-1 space-y-1">
            {offers.map((offer) => (
              <li key={offer.id}>
                <button type="button" className="w-full rounded border border-page-amber-border px-3 py-1 text-left text-page-amber disabled:opacity-50" disabled={busy} onClick={() => onAccept(offer.id)}>
                  {offer.name}
                </button>
              </li>
            ))}
          </ul>
        </div>
      )}
      {age >= 18 && !work.retired && offers.length === 0 && (
        <button type="button" className="mt-2 rounded border border-page-amber-border px-3 py-1 text-page-amber disabled:opacity-50" disabled={busy} onClick={onSearch}>
          {v.search}
        </button>
      )}
      <label className="mt-3 grid gap-1">
        <span className="text-page-muted">{v.focus}</span>
        <select
          className="min-w-0 rounded border border-page-border bg-page-panel px-2 py-1 disabled:opacity-50"
          value={work.focus || "balanced"}
          disabled={busy}
          onChange={(event) => onFocus(event.target.value)}
        >
          {Object.entries(v.focuses).map(([id, name]) => <option key={id} value={id}>{name}</option>)}
        </select>
      </label>
      {error && <p role="alert" className="mt-2 text-page-error">{v.error}</p>}
    </section>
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
      <span className="text-page-muted">{name}</span>
      <select
        aria-label={name}
        className="rounded border border-page-border bg-page-panel px-2 py-1"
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
            <span className="block text-xs text-page-muted">
              {vi.afterlife.imprintLeft} {im.left} {vi.afterlife.imprintLives}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** The diorama and the narrator's line at its lower edge. */
function Stage({ picture, line, turn, realmName, worldScene }: {
  picture: ScenePicture; line?: string; turn?: number; realmName?: string; worldScene?: "end" | "kalpa";
}) {
  return (
    <figure className="mx-auto w-full shrink-0 max-w-[max(320px,calc(33dvh*16/9))]">
      <SceneView
        picture={picture}
        realmName={realmName}
        worldScene={worldScene}
        turn={turn}
        className={line ? "rounded-t" : "rounded"}
      />
      {line && (
        <figcaption className="scene-width scene-caption mx-auto max-w-full rounded-b px-3 py-2 text-sm md:text-base">{line}</figcaption>
      )}
    </figure>
  );
}

/** The scene between two stages: the Judgment, the Rebirth Gate's options with their costs, the Imprint to
 *  drop. The clock is stopped; the answer goes through Choose. */
function Scene({ scene, life, busy, auto, onChoose }: {
  scene: Decision; life: LifeView; busy: boolean; auto: boolean; onChoose: (id: string) => void;
}) {
  const stage = stageOf(life);
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    heading.current?.focus();
  }, [stage, scene.eventId]);
  const cost = (id: string) => life.gate?.options.find((o) => o.id === id)?.costText;
  const arriving = life.arrivingImprint;
  return (
    <section aria-label={scene.title} className="rounded border border-violet-400 bg-page-panel p-4"
      onKeyDown={(event) => chooseWithKey(event, scene.choices, busy || auto, onChoose)}>
      <h2 ref={heading} tabIndex={-1} className="text-lg font-semibold">{scene.title}</h2>
      {stage === "judgment" && <ContextHint topic="judgment" />}
      {stage === "judgment" && life.judgment && !life.judgment.dissolution && (
        <p className="mt-2 text-page-violet">
          {vi.afterlife.judgmentRealm}: {life.judgment.realmName}
        </p>
      )}
      {stage === "gate" && life.gate?.forced && <p className="mt-2 text-sm text-page-muted">{vi.afterlife.forcedGate}</p>}
      {stage === "imprint" && arriving && (
        <p className="mt-2 text-sm text-page-muted">
          {vi.afterlife.imprintNew}: <span className="font-medium text-page-ink">{arriving.name}</span>. {arriving.text}
        </p>
      )}
      <div className="mt-3 flex flex-col gap-2">
        {scene.choices.map((c, i) => (
          <button
            key={c.id}
            disabled={busy}
            aria-keyshortcuts={auto ? undefined : decisionKey(i)}
            className="rounded bg-violet-300 px-4 py-2 text-left font-medium text-stone-900 disabled:opacity-50"
            onClick={() => onChoose(c.id)}
          >
            {!auto && decisionKey(i) && <kbd aria-hidden="true" className="mr-2 font-sans">{decisionKey(i)}.</kbd>}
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
        <span className="block text-page-muted">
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
            <span className="text-xs text-page-muted">({label(vi.afterlife.questStates, q.state)})</span>
            <ol className="ml-4 list-decimal text-xs text-page-muted">
              {q.played.map((p, i) => (
                <li key={i}>{p}</li>
              ))}
              {q.current && <li className="text-page-violet">{q.current}</li>}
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
    <p className="text-sm text-page-sky">
      {vi.afterlife.crossingYear} {m.year} · {m.territoryName} · {m.polityName}
      {m.figure && (
        <span className="ml-2 text-page-sky">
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
          <span className="w-24 shrink-0 text-page-muted">{name}</span>
          <ValueBar value={skills[id] ?? 0} color="bg-page-sky" />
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
      {starving && <p className="text-sm text-page-error">{vi.living.starving}</p>}
      <ul className="space-y-1 text-sm">
        {living.map((f) => (
          <li key={f.id} className={f.alive ? "" : "text-page-muted line-through"}>
            <span className="font-medium">{f.name}</span>{" "}
            <span className="text-page-muted">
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
          <li key={f.id} className={f.alive ? "" : "text-page-muted line-through"}>
            <span className="font-medium">{f.name}</span>{" "}
            <span className="text-page-muted">
              {label(vi.roles, f.role)}, {f.alive ? f.age + passed : f.age} {vi.figures.age}
              {f.alive ? "" : ` (${vi.figures.dead})`}
            </span>
            {f.alive && (
              <span className="block text-xs text-page-muted">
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
            <dt className="w-32 shrink-0 text-page-muted">{vi.legacy[key]}</dt>
            <dd className="flex flex-1 items-center gap-2">
              <ValueBar value={v} color="bg-page-amber" />
            </dd>
          </div>
        ))}
      </dl>
    </section>
  );
}

/** An event card, a quest step or a crossing: a crossing is drawn apart from the Realm scenes. */
function DecisionCard({ decision, busy, onChoose, showText, auto = false }: {
  decision: Decision; busy: boolean; onChoose: (id: string) => void; showText?: boolean; auto?: boolean;
}) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    heading.current?.focus();
  }, [decision.eventId]);
  const crossing = decision.scene === "crossing";
  const quest = decision.scene === "quest";
  const frame = crossing
    ? "border-sky-400 bg-page-sky-panel"
    : quest
      ? "border-violet-400 bg-page-panel"
      : "border-amber-500 bg-page-panel";
  const button = crossing ? "bg-sky-300" : quest ? "bg-violet-300" : "bg-amber-500";
  const aria = crossing ? vi.afterlife.crossingScene : quest ? vi.afterlife.questScene : "Thẻ quyết định";
  return (
    <section aria-label={aria} className={`rounded border p-4 ${frame}`}
      onKeyDown={(event) => chooseWithKey(event, decision.choices, busy || auto, onChoose)}>
      {(crossing || quest) && (
        <p className="text-xs uppercase tracking-wide text-page-muted">{aria}</p>
      )}
      <h2 ref={heading} tabIndex={-1} className="text-lg font-semibold text-page-ink">{decision.title}</h2>
      {decision.mortal && <MortalPlace m={decision.mortal} />}
      {showText && decision.text && <p className="mt-2 text-page-ink">{decision.text}</p>}
      <div className="mt-3 flex flex-wrap gap-2">
        {decision.choices.map((c, i) => (
          <button
            key={c.id}
            disabled={busy}
            aria-keyshortcuts={auto ? undefined : decisionKey(i)}
            className={`rounded px-4 py-2 text-left font-medium text-stone-900 disabled:opacity-50 ${button}`}
            onClick={() => onChoose(c.id)}
          >
            {!auto && decisionKey(i) && <kbd aria-hidden="true" className="mr-2 font-sans">{decisionKey(i)}.</kbd>}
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
    <form className="flex min-w-0 flex-wrap items-end gap-2" onSubmit={(event) => {
      event.preventDefault();
      if (!busy) onStart(name.trim());
    }}>
      <label className="flex min-w-0 max-w-full flex-col gap-1 text-left text-sm">
        {vi.identity.firstName}
        <input
          className="min-w-0 max-w-full rounded border border-page-border bg-page-panel px-3 py-2"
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
          <li key={s.lifeId} className="flex flex-wrap items-center justify-between gap-2 rounded border border-page-border bg-page-panel p-3 text-page-ink">
            <span className="text-sm">
              <span className="font-medium">{vi.cycle.soul} {numbers.get(s.lifeId)}</span>{" "}
              <span className="text-page-muted">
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
        <button className="rounded border border-page-border px-4 py-2" onClick={onChronicle}>
          {vi.chronicle.title}
        </button>
      </div>
    </section>
  );
}

function portraitCostume(picture: ScenePicture | undefined, territory: string, year: number, pictureTerritory = territory) {
  if (pictureTerritory !== territory) return costumeAt(territory, year);
  if (picture?.costume && picture.era) return { costume: picture.costume, era: picture.era };
  const fallback = costumeAt(territory, year);
  return { costume: picture?.costume || fallback.costume, era: picture?.era || fallback.era };
}

export function App({ api, msPerYear, features, initialLifeId, handoffStartedLife, onOpenWelcome, online = true }: {
  api: Api; msPerYear?: number; features?: GameApi; initialLifeId?: string;
  handoffStartedLife?: (id: string) => boolean;
  onOpenWelcome?: () => void;
  online?: boolean;
}) {
  const run = useLifeRun(api, msPerYear, handoffStartedLife, online);
  const { resume } = run;
  const openedLife = useRef<string | undefined>(undefined);
  const [page, setPage] = useState<"play" | "chronicle">("play");
  const feedRef = useRef<HTMLOListElement>(null);
  const [showHistoryNotes, setShowHistoryNotes] = useState(false);
  useEffect(() => {
    const feed = feedRef.current;
    if (feed) feed.scrollTop = feed.scrollHeight;
  }, [run.feed.length]);
  useEffect(() => {
    if (initialLifeId && initialLifeId !== openedLife.current) {
      openedLife.current = initialLifeId;
      resume(initialLifeId);
    }
  }, [initialLifeId, resume]);

  if (page === "chronicle") return <Chronicle api={api} features={features} onBack={() => setPage("play")} />;

  if (!run.life) {
    return (
      <main className="mx-auto w-full max-w-xl px-4 py-6 text-center sm:p-8">
        <h1 tabIndex={-1} className="text-3xl font-semibold">C'est la vie</h1>
        {onOpenWelcome && (
          <button type="button" className="mt-4 rounded px-2 py-1 underline" onClick={onOpenWelcome}>
            {vi.welcome.open}
          </button>
        )}
        {features && <AccountControls api={features} />}
        <SoulList api={api} busy={run.busy} onResume={run.resume} onStart={run.start} onChronicle={() => setPage("chronicle")} />
        {run.error && <p role="alert" className="mt-4 text-page-error">{playerError(run.error, vi.lifeActionFailed)}</p>}
      </main>
    );
  }

  if (stageOf(run.life) === "dissolved") {
    return (
      <main className="mx-auto max-w-xl p-8 text-center" aria-label={vi.afterlife.dissolvedTitle}>
        <h1 className="text-3xl font-semibold">{vi.afterlife.dissolvedTitle}</h1>
        <p className="mt-4 text-page-ink">{run.life.judgment?.text}</p>
        <div className="mt-8 flex flex-wrap justify-center gap-2">
          <StartSoulForm title={vi.afterlife.newSoul} busy={run.busy} onStart={run.start} />
          <button className="rounded border border-page-border px-4 py-2" onClick={() => setPage("chronicle")}>
            {vi.chronicle.title}
          </button>
          <button className="rounded border border-page-border px-4 py-2" onClick={run.leave}>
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
        <p className="mt-4 text-page-ink">{vi.afterlife.abidedText}</p>
        <div className="mt-8 flex flex-wrap justify-center gap-2">
          <StartSoulForm title={vi.afterlife.newSoul} busy={run.busy} onStart={run.start} />
          <button className="rounded border border-page-border px-4 py-2" onClick={() => setPage("chronicle")}>
            {vi.chronicle.title}
          </button>
          <button className="rounded border border-page-border px-4 py-2" onClick={run.leave}>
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
        {last.deathLine && <p className="mt-2">{last.deathLine}</p>}
        <p className="mt-2 text-page-muted">
          {last.birthYear} – {last.year}, thọ {last.age} tuổi
        </p>
        <p className="mt-1 text-sm text-page-muted">
          {last.territoryName} · {last.polityName}
        </p>
        {last.identity && (
          <div className="mt-4 text-left">
            <LifeIdentity identity={last.identity} portrait={{
              age: last.age,
              work: run.shown?.work ?? last.work,
              ...portraitCostume(run.shown?.picture,
                run.shown?.residence?.territory ?? last.residence?.territory ?? run.snapshot?.residence?.territory ?? last.territory,
                last.year, run.shown?.pictureTerritory),
            }} />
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

  const now = run.shown;
  const life = run.life;
  const snapshot = run.snapshot;
  const atJudgment = run.stage === "judgment" && !!run.scene;
  const afterlifeScene = !!run.scene && (run.stage === "gate" || run.stage === "potion");
  const inAfterlife = !!(now?.realmId || snapshot?.realm || (afterlifeScene && life.realm));
  const inLife = !inAfterlife && !run.scene;
  const year = now?.year ?? (inAfterlife ? snapshot?.year ?? 0 : snapshot?.money?.year ?? life.birthYear);
  const age = now?.age ?? (inAfterlife ? year : year - life.birthYear);
  const money = inLife ? now ? now.money : snapshot?.money : undefined;
  const investments = inLife ? now ? now.investments : snapshot?.investments : undefined;
  const work = inLife ? now ? now.work : snapshot?.work : undefined;
  const residence = inLife ? now?.residence ?? snapshot?.residence : undefined;
  const wallet = inAfterlife
    ? afterlifeScene ? life.afterlifeMoney : now?.realmId ? life.afterlifeMoney ?? snapshot?.afterlifeMoney : snapshot?.afterlifeMoney
    : undefined;
  const afterlifeOptions = afterlifeScene ? life.afterlifeSpending : now ? now.afterlifeSpending : snapshot?.afterlifeSpending;
  const investmentCard = run.decision && investments?.pending && run.decision.eventId === investments.pending.eventId;
  const speaking = run.scene ?? run.decision;
  const stagePicture: ScenePicture = speaking?.picture ?? now?.picture ?? (inAfterlife ? {
    kind: "afterlife",
    realm: now?.realmId || snapshot?.realm?.id || life.realm?.id,
    soul: { role: life.role?.id, rankNo: life.role?.rankNo, ranks: life.role?.ranks },
  } : { kind: "life" });
  const stageLine = speaking?.text;
  const stageRealm = life.judgment?.realm === stagePicture.realm ? life.judgment?.realmName
    : life.realm?.id === stagePicture.realm ? life.realm?.name : undefined;
  const portraitResidence = now?.residence ?? (atJudgment ? life.residence : undefined) ?? snapshot?.residence;
  const lifePicture = stagePicture.kind === "life" ? stagePicture : now?.picture;
  const visibleRealm = stagePicture.realm || now?.realmId;
  const identityRealm = visibleRealm && snapshot?.realm?.id === visibleRealm ? snapshot.realm : life.realm ?? snapshot?.realm;
  const portraitSoul = (run.scene ? run.scene.picture : speaking?.picture ?? now?.picture)?.soul;
  const portraitRole = run.scene || now ? life.role : snapshot?.role;
  const notesShown = showHistoryNotes ? new Set<string>() : undefined;
  return (
    <main className="mx-auto flex w-full max-w-4xl flex-1 flex-col gap-4 p-4 md:min-h-0">
      <header className="flex flex-wrap items-center gap-3">
        <button className="rounded border border-page-border px-3 py-1" onClick={run.togglePause}>
          {run.paused ? "Tiếp tục" : "Tạm dừng"}
        </button>
        <button type="button" className="rounded border border-page-border px-3 py-1 disabled:opacity-50"
          disabled={!run.canSkip} onClick={run.skipToDecision}>
          {vi.controls.nextDecision}
        </button>
        {/* Releasing the stop button after pointerdown cancels auto without activating its replacement. */}
        {run.auto ? (
          <button key="stop-auto" type="button" className="rounded bg-amber-500 px-3 py-1 font-medium text-stone-900"
            onClick={run.stopAuto}>
            {vi.controls.stopAuto}
          </button>
        ) : (
          <button key="start-auto" type="button" className="rounded border border-page-border px-3 py-1 disabled:opacity-50"
            disabled={!run.canStartAuto} onClick={run.startAuto}>
            {vi.controls.auto}
          </button>
        )}
        {run.autoChoosing && <span role="status">{vi.controls.autoChoosing}</span>}
        <div className="flex gap-1" role="group" aria-label="Tốc độ">
          {SPEEDS.map((s) => (
            <button
              key={s}
              aria-pressed={run.speed === s}
              className={`rounded px-2 py-1 ${run.speed === s ? "bg-amber-500 text-stone-900" : "border border-page-border"}`}
              onClick={() => run.setSpeed(s)}
            >
              {s}×
            </button>
          ))}
        </div>
        <span className="text-page-muted">
          {inAfterlife
            ? `${life.realm?.name ?? ""} · ${vi.afterlife.yearInRealm} ${year}`
            : `${year} · ${age} tuổi`}
          {life.kalpa > 1 ? ` · ${vi.cycle.kalpa} ${life.kalpa}` : ""}
        </span>
        {residence && (
          <dl className="flex flex-wrap gap-x-2 text-sm text-page-muted">
            <dt>{vi.residence.label}</dt>
            <dd>{residence.territoryName} · {residence.kind === "urban" ? vi.residence.urban : vi.residence.rural}</dd>
          </dl>
        )}
        {inLife && life.birthLifeExpectancy > 0 && (
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={showHistoryNotes} onChange={(event) => setShowHistoryNotes(event.target.checked)} />
            {vi.sidePanels.historyNotes}
          </label>
        )}
        {!run.auto && (money || (wallet && (!run.scene || afterlifeScene))) && (
          <button type="button" className="rounded border border-page-amber-border px-3 py-1 text-page-amber disabled:opacity-50"
            disabled={run.skipping} onClick={run.openSpending}>
            {vi.money.spend}
          </button>
        )}
      </header>
      {features && (
        <ShareLifeButton key={`${life.lifeId}/${life.livesLived}`} api={features} lifeId={life.lifeId} lifeNo={life.livesLived}
          displayedYear={inLife ? year : life.money?.year ?? life.year} />
      )}
      <Stage picture={stagePicture} line={stageLine} turn={now?.year} realmName={stageRealm}
        worldScene={run.scene && (run.stage === "end" || run.stage === "kalpa") ? run.stage : undefined} />
      {inAfterlife && <ContextHint topic="afterlife" />}
      {life.identity && (inAfterlife
        ? <SoulIdentity name={life.identity.name} soul={portraitSoul} fallbackRole={portraitRole} realm={identityRealm}
          ghostly={stagePicture.kind === "crossing" || !!stagePicture.ghostly || run.decision?.scene === "crossing"} />
        : <LifeIdentity identity={life.identity} portrait={{
          age: atJudgment ? life.age : now?.age ?? snapshot?.age ?? life.age,
          work: atJudgment ? now?.work ?? life.work : work,
          ...portraitCostume(lifePicture, portraitResidence?.territory ?? life.territory,
            atJudgment ? life.year : year, now?.pictureTerritory),
        }} />)}
      {inAfterlife ? <RealmStatBars life={life} values={now?.realmStats} /> : <StatBars stats={now?.stats ?? life.stats} />}
      {run.scene && <Scene scene={run.scene} life={life} busy={run.busy || !online} auto={run.auto} onChoose={run.choose} />}
      {run.decision && !(investmentCard && run.spendingOpen) && (
        <DecisionCard decision={run.decision} busy={run.busy || !online} auto={run.auto} onChoose={investmentCard ? run.spend : run.choose} />
      )}
      <div className="flex min-w-0 flex-1 flex-col gap-4 md:min-h-24 md:flex-row">
        <ol ref={feedRef} tabIndex={0} className="max-h-[35svh] min-w-0 shrink-0 space-y-1 overflow-y-auto wrap-anywhere md:max-h-none md:flex-1" aria-label="Dòng năm">
          {run.feed.map((item, i) => {
            const notes = notesShown && item.kind === "year" ? item.year.residence?.historyNotes?.filter((note) => {
              const key = `${item.lifeNo}/${note.id}`;
              if (notesShown.has(key)) return false;
              notesShown.add(key);
              return true;
            }) : undefined;
            return <FeedLine key={i} item={item} notes={notes?.length ? notes : undefined} />;
          })}
        </ol>
        <aside className="w-full min-w-0 shrink-0 space-y-4 wrap-anywhere md:w-72 md:overflow-y-auto">
          {inLife && life.birthLifeExpectancy > 0 && (
            <SidePanelLayout key={`${life.lifeId}/${life.livesLived}`}>
              <LifeMap birthYear={life.birthYear} lifeExpectancy={life.birthLifeExpectancy}
                happiness={now ? life.lifeHappiness.slice(0, age + 1) : snapshot?.lifeHappiness ?? []} />
              {!!life.cohortSurvival?.length && <SurvivalCurve survival={life.cohortSurvival} age={age} />}
              {residence?.facts && <FactsPanel facts={residence.facts} territoryName={residence.territoryName} />}
            </SidePanelLayout>
          )}
          {run.scene && run.stage === "judgment" && life.legacy && <LegacyPanel legacy={life.legacy} />}
          {money && <MoneyPanel money={money} investments={investments} />}
          {wallet && (
            <AfterlifeMoneyPanel
              wallet={wallet}
              balance={afterlifeScene ? wallet.balance : now?.afterlifeMoney ?? wallet.balance}
              income={afterlifeScene ? undefined : now?.afterlifeIncome}
            />
          )}
          {work && (
            <WorkPanel work={work} age={age} busy={run.busy || !!investmentCard} error={run.workError}
              hasOfferCard={run.decision?.eventId === "job_offer"} onAccept={run.acceptJob}
              onSearch={run.searchForWork} onFocus={run.setFocus} />
          )}
          {investments && <BusinessPanel businesses={investments.businesses ?? []} />}
          <PursuitPicker life={life} open={now?.openPursuits ?? []} busy={run.pursuitBusy} onChange={run.setPursuit} />
          {!inAfterlife && <SkillBars skills={now?.skills ?? life.skills ?? {}} />}
          {inAfterlife && <RolePanel life={life} />}
          {inAfterlife && <QuestLog life={life} />}
          {inAfterlife && <LivingList living={run.living} starving={life.starving} />}
          <FigureList roster={run.roster} year={year} />
          <ImprintList imprints={life.imprints ?? []} />
        </aside>
      </div>
      {run.error && <p role="alert" className="text-page-error">{playerError(run.error, vi.lifeActionFailed)}</p>}
      {run.spendingError && !run.spendingOpen && <p role="alert" className="text-page-error">{vi.money.spendError}</p>}
      {online && run.spendingOpen && (
        <SpendDialog
          unit={wallet?.name || money?.currencyUnit || money?.currencySymbol || ""}
          options={(inAfterlife ? afterlifeOptions : investments?.options) ?? []}
          outcome={run.spendOutcome}
          busy={run.busy}
          error={run.spendingError}
          onSpend={run.spend}
          onClose={run.closeSpending}
        >
          {investmentCard && investments.pending ? (
            <DecisionCard decision={investments.pending} busy={run.busy} onChoose={run.spend} showText />
          ) : null}
        </SpendDialog>
      )}
    </main>
  );
}
