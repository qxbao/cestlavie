import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState, type ReactNode } from "react";
import { playerError, type Api, type GameApi } from "./api";
import { CohortLine } from "./Cohort";
import { CycleMap } from "./CycleMap";
import "./death/death.css";
import { strings } from "./death/strings";
import type { ChronicleLife, ChronicleSoul, KeptMoment, Legacy } from "./gen/cestlavie/v1/life_pb";
import { LifeIdentity } from "./Identity";
import { label, vi } from "./i18n";
import { landingText } from "./landing/strings";
import { ConfirmDialog, Notice } from "./ui/Notice";
import { ShareLifeButton } from "./ShareLifeButton";
import { ShellMenu } from "./ShellMenu";
import { Icon } from "./ui/icons";

function LegacyBars({ legacy }: { legacy: Legacy }) {
  const axes: [keyof typeof vi.legacy, number][] = [
    ["wealth", legacy.wealth],
    ["power", legacy.power],
    ["longevity", legacy.longevity],
    ["happiness", legacy.happiness],
    ["lineage", legacy.lineage],
    ["historicalMark", legacy.historicalMark],
  ];
  return (
    <dl className="mt-3 grid grid-cols-1 gap-x-4 gap-y-1 sm:grid-cols-2" aria-label={vi.legacyTitle}>
      {axes.map(([key, v]) => (
        <div key={key} className="flex items-center gap-2 text-xs">
          <dt className="w-24 shrink-0 text-fg-2">{vi.legacy[key]}</dt>
          <dd className="h-2 flex-1 overflow-hidden rounded-full bg-surface-2" title={`${v}`}>
            <div className="h-full rounded-full bg-hoe" style={{ width: `${v}%` }} />
          </dd>
        </div>
      ))}
    </dl>
  );
}

/** One Life as a page of the ledger: portrait, where and when, the Afterlife it went through, the ending and Legacy. */
export function ChronicleLifeCard({ life, action, kept = [] }: { life: ChronicleLife; action?: ReactNode; kept?: readonly KeptMoment[] }) {
  const row = (name: string, value: ReactNode) =>
    value ? (
      <div className="flex flex-wrap gap-x-2 text-sm">
        <dt className="text-fg-2">{name}:</dt>
        <dd>{value}</dd>
      </div>
    ) : null;
  const endingName = label(vi.chronicle.endings, life.ending);
  const worldLine = life.scenarios.length > 0
    ? <span className="inline-flex flex-wrap gap-1">{life.scenarios.map((s) => (
      <span key={s} className="rounded-full bg-surface-2 px-2 text-xs">{s}</span>))}</span>
    : vi.chronicle.noScenarios;
  const shifts = life.shifts.length > 0 && (
    <span className="inline-flex flex-wrap gap-1">{life.shifts.map((s) => (
      <span key={`${s.scenarioName}/${s.territoryName}/${s.year}/${s.kind}`} className="rounded-full border border-son px-2 text-xs">
        {s.scenarioName} · {label(vi.chronicle.shiftKinds, s.kind)} {s.territoryName}, {s.year}
      </span>))}</span>
  );
  return (
    <li className="paper-sheet relative min-w-0 rounded-2xl p-5 text-fg shadow-lg">
      {life.ending && (
        <span className="ledger-stamp absolute right-3 top-3 px-2 py-0.5 text-xl text-son" aria-hidden="true">{endingName}</span>
      )}
      <h4 className="pr-24 font-display text-xl leading-tight">
        {vi.chronicle.life} {life.no} · {vi.chronicle.kalpa} {life.kalpa} · {life.birthYear} · {life.territoryName} · {life.age} {vi.figures.age}
      </h4>
      {kept.length > 0 && (
        <section aria-label={strings.record.keptTitle} className="mt-3 space-y-1 border-t border-line pt-3">
          <h5 className="text-sm font-semibold text-son">{strings.record.keptTitle}</h5>
          <ul className="space-y-1 text-sm">
            {kept.map((m) => (
              <li key={`${m.year}/${m.text}`}><span aria-hidden="true">★ </span><span className="text-fg-2">{m.year} · {vi.sidePanels.age(m.age)} · </span>{m.text}</li>
            ))}
          </ul>
        </section>
      )}
      {life.identity && (
        <div className="mt-3">
          <LifeIdentity identity={life.identity} portrait={{ age: life.age }} />
        </div>
      )}
      <dl className="mt-3 space-y-0.5 border-t border-line pt-3">
        {row(vi.chronicle.faith, label(vi.faiths, life.faith))}
        {row(vi.chronicle.judged, life.realmName)}
        {row(vi.chronicle.realms, life.realmNames.join(" → "))}
        {row(vi.chronicle.role, [life.roleName, life.rankName].filter(Boolean).join(" · "))}
        {row(vi.chronicle.ending, endingName)}
        {row(vi.chronicle.worldLine, worldLine)}
        {row(vi.chronicle.worldShifts, shifts)}
      </dl>
      {life.legacy && <LegacyBars legacy={life.legacy} />}
      {action && <div className="mt-3">{action}</div>}
    </li>
  );
}

function SoulBook({ no, soul, open, onOpen }: { no: number; soul: ChronicleSoul; open: boolean; onOpen: () => void }) {
  const abided = soul.status === "abided";
  const height = Math.min(11, 7 + soul.lives.length * 0.6);
  return (
    <li>
      <button
        type="button"
        aria-pressed={open}
        aria-label={strings.shelf.open(soulName(soul, no))}
        title={`${soulName(soul, no)} · ${label(vi.cycle.status, soul.status)}`}
        onClick={onOpen}
        className={`soul-book flex w-11 items-center justify-between gap-2 rounded-t-lg px-1 py-3 font-display text-lg ${abided
          ? "bg-gold text-lacquer" : "bg-cham text-eggshell"}`}
        style={{ height: `${height}rem` }}
      >
        <span aria-hidden="true" className="soul-book-name">{soulName(soul, no)}</span>
        <span aria-hidden="true" className="font-pixel text-base opacity-80">{soul.lives.length}</span>
      </button>
    </li>
  );
}

/** What a closed Soul is called: the character of its last Life, or its number when no name was kept. */
function soulName(soul: ChronicleSoul, no: number): string {
  return soul.lives.at(-1)?.identity?.name || strings.shelf.soulNo(no);
}

function SoulPages({ soul, no, features, onRemove, removing }: {
  soul: ChronicleSoul; no: number; features?: GameApi; onRemove: () => void; removing: boolean;
}) {
  const [asking, setAsking] = useState(false);
  const t = landingText.souls;
  return (
    <section aria-label={soulName(soul, no)} className="space-y-3">
      <h2 className="font-display text-2xl text-gold">
        {soulName(soul, no)} · {label(vi.cycle.status, soul.status)}
        <span className="ml-3 font-sans text-sm font-normal text-fg-2">
          {vi.chronicle.kalpa} {soul.kalpa} · {strings.shelf.lives(soul.lives.length)}
        </span>
        {soul.closedAt && (
          <span className="ml-3 font-sans text-sm font-normal text-fg-2">
            {vi.chronicle.closed} {soul.closedAt.slice(0, 10)}
          </span>
        )}
      </h2>
      <button type="button" className="btn btn-ghost" disabled={removing} onClick={() => setAsking(true)}><Icon name="remove" />{t.remove}</button>
      {asking && (
        <ConfirmDialog title={t.removeTitle(soulName(soul, no))} confirm={t.remove} busy={removing}
          onCancel={() => setAsking(false)} onConfirm={() => { setAsking(false); onRemove(); }}>
          {t.removeBody}
        </ConfirmDialog>
      )}
      {soul.marks.length > 0 && (
        <section aria-label={vi.chronicle.marks} className="rounded-xl bg-surface-2/60 p-3">
          <h3 className="text-sm font-semibold text-fg-2">{vi.chronicle.marks}</h3>
          <ul className="mt-1 space-y-0.5 font-display text-lg leading-snug">
            {soul.marks.map((m) => <li key={m}>{m}</li>)}
          </ul>
        </section>
      )}
      <ol className="grid gap-4 lg:grid-cols-2" aria-label={`${vi.chronicle.title} ${no}`}>
        {soul.lives.map((l) => (
          <ChronicleLifeCard key={l.no} life={l} kept={soul.keptMoments.filter((m) => m.lifeNo === l.no)} action={features && (
            <>
              <CohortLine api={features} territory={l.territory} birthYear={l.birthYear} place={l.territoryName} />
              <ShareLifeButton api={features} lifeId={soul.lifeId} lifeNo={l.no} displayedYear={l.birthYear + l.age} />
            </>
          )} />
        ))}
      </ol>
    </section>
  );
}

/** The Chronicle: a shelf with a book for every Soul of the account that Dissolved or Abided; opening one lays out its Lives. */
export function Chronicle({ api, onBack, features }: { api: Api; onBack: () => void; features?: GameApi }) {
  const { data, isPending, error } = useQuery({ queryKey: ["chronicle"], queryFn: () => api.getChronicle({}), retry: false });
  // A Soul keeps the number it has in the account's list (creation order), open or closed.
  const souls = useQuery({ queryKey: ["souls"], queryFn: () => api.listSouls({}), retry: false });
  const numbers = new Map((souls.data?.souls ?? []).map((s, i) => [s.lifeId, i + 1]));
  const [picked, setPicked] = useState<string>();
  const list = data?.souls ?? [];
  const open = list.find((s) => s.lifeId === picked) ?? list[0];
  const noOf = (s: ChronicleSoul) => numbers.get(s.lifeId) ?? list.indexOf(s) + 1;
  const client = useQueryClient();
  const remove = useMutation({
    mutationFn: (lifeId: string) => api.deleteSoul({ lifeId }),
    onSettled: () => {
      setPicked(undefined);
      void client.invalidateQueries({ queryKey: ["chronicle"] });
      void client.invalidateQueries({ queryKey: ["souls"] });
    },
  });
  return (
    <main className="lacquer-ground flex min-h-0 flex-1 flex-col overflow-y-auto" aria-label={vi.chronicle.title}>
      <div className="mx-auto w-full max-w-5xl space-y-6 p-4 md:p-8">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h1 className="font-display text-3xl text-gold md:text-4xl">{vi.chronicle.title}</h1>
          <div className="flex items-center gap-2">
            <button className="btn btn-ghost" onClick={onBack}>
              <Icon name="back" />{vi.chronicle.back}
            </button>
            <ShellMenu api={features} />
          </div>
        </div>
        {isPending && <p className="text-fg-2">…</p>}
        {error && <Notice>{playerError(error, vi.chronicle.loadFailed)}</Notice>}
        {data && list.length === 0 && <p className="font-display text-xl italic text-fg-2">{vi.chronicle.empty}</p>}
        {list.length > 0 && (
          <>
            <section aria-label={strings.shelf.title}>
              <ul className="flex flex-wrap items-end gap-2 px-2 pt-6">
                {list.map((s) => (
                  <SoulBook key={s.lifeId} no={noOf(s)} soul={s} open={s === open} onOpen={() => setPicked(s.lifeId)} />
                ))}
              </ul>
              <div className="shelf-plank" aria-hidden="true" />
            </section>
            {remove.error && <Notice floating onClose={() => remove.reset()}>{playerError(remove.error, landingText.souls.actionFailed)}</Notice>}
            <CycleMap api={api} lives={list.length} />
            {open && <SoulPages key={open.lifeId} soul={open} no={noOf(open)} features={features}
              onRemove={() => remove.mutate(open.lifeId)} removing={remove.isPending} />}
          </>
        )}
      </div>
    </main>
  );
}
