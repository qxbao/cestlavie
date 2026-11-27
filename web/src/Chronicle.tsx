import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import { playerError, type Api, type GameApi } from "./api";
import type { ChronicleLife, ChronicleSoul, Legacy } from "./gen/cestlavie/v1/life_pb";
import { LifeIdentity } from "./Identity";
import { label, vi } from "./i18n";
import { ShareLifeButton } from "./ShareLifeButton";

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
    <dl className="mt-2 grid grid-cols-1 gap-1 sm:grid-cols-2" aria-label={vi.legacyTitle}>
      {axes.map(([key, v]) => (
        <div key={key} className="flex items-center gap-2 text-sm">
          <dt className="w-28 shrink-0 text-page-muted">{vi.legacy[key]}</dt>
          <dd className="h-2 flex-1 rounded bg-page-track" title={`${v}`}>
            <div className="h-2 rounded bg-amber-500" style={{ width: `${v}%` }} />
          </dd>
        </div>
      ))}
    </dl>
  );
}

export function ChronicleLifeCard({ life, action }: { life: ChronicleLife; action?: ReactNode }) {
  const row = (name: string, value: string) =>
    value ? (
      <div className="flex flex-wrap gap-x-2 text-sm">
        <dt className="text-page-muted">{name}:</dt>
        <dd>{value}</dd>
      </div>
    ) : null;
  return (
    <li className="rounded border border-page-border bg-page-panel p-3 text-page-ink">
      <h4 className="font-medium">
        {vi.chronicle.life} {life.no} · {vi.chronicle.kalpa} {life.kalpa} · {life.birthYear} · {life.territoryName} · {life.age} {vi.figures.age}
      </h4>
      {life.identity && <LifeIdentity identity={life.identity} />}
      <dl className="mt-1 space-y-0.5">
        {row(vi.chronicle.faith, label(vi.faiths, life.faith))}
        {row(vi.chronicle.judged, life.realmName)}
        {row(vi.chronicle.realms, life.realmNames.join(" → "))}
        {row(vi.chronicle.role, [life.roleName, life.rankName].filter(Boolean).join(" · "))}
        {row(vi.chronicle.ending, label(vi.chronicle.endings, life.ending))}
        {row(vi.chronicle.worldLine, life.scenarios.length > 0 ? life.scenarios.join(", ") : vi.chronicle.noScenarios)}
      </dl>
      {life.legacy && <LegacyBars legacy={life.legacy} />}
      {action}
    </li>
  );
}

function SoulEntry({ soul, no, features }: { soul: ChronicleSoul; no: number; features?: GameApi }) {
  return (
    <li className="space-y-2">
      <h3 className="font-semibold">
        {vi.cycle.soul} {no} · {label(vi.cycle.status, soul.status)}
        <span className="ml-2 text-sm font-normal text-page-muted">
          {vi.chronicle.kalpa} {soul.kalpa}
        </span>
        {soul.closedAt && (
          <span className="ml-2 text-sm font-normal text-page-muted">
            {vi.chronicle.closed} {soul.closedAt.slice(0, 10)}
          </span>
        )}
      </h3>
      <ol className="space-y-2" aria-label={`${vi.chronicle.title} ${no}`}>
        {soul.lives.map((l) => (
          <ChronicleLifeCard key={l.no} life={l} action={features && (
            <ShareLifeButton api={features} lifeId={soul.lifeId} lifeNo={l.no} displayedYear={l.birthYear + l.age} />
          )} />
        ))}
      </ol>
    </li>
  );
}

/** The Chronicle: every Soul of the account that Dissolved or Abided, with each of its Lives. */
export function Chronicle({ api, onBack, features }: { api: Api; onBack: () => void; features?: GameApi }) {
  const { data, isPending, error } = useQuery({ queryKey: ["chronicle"], queryFn: () => api.getChronicle({}), retry: false });
  // A Soul keeps the number it has in the account's list (creation order), open or closed.
  const souls = useQuery({ queryKey: ["souls"], queryFn: () => api.listSouls({}), retry: false });
  const numbers = new Map((souls.data?.souls ?? []).map((s, i) => [s.lifeId, i + 1]));
  return (
    <main className="mx-auto max-w-2xl space-y-4 p-4 md:p-8" aria-label={vi.chronicle.title}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h1 className="text-2xl font-semibold">{vi.chronicle.title}</h1>
        <button className="rounded border border-page-border px-3 py-1" onClick={onBack}>
          {vi.chronicle.back}
        </button>
      </div>
      {isPending && <p className="text-page-muted">…</p>}
      {error && <p role="alert" className="text-page-error">{playerError(error, vi.chronicle.loadFailed)}</p>}
      {data && data.souls.length === 0 && <p className="text-page-muted">{vi.chronicle.empty}</p>}
      <ul className="space-y-6">
        {(data?.souls ?? []).map((s, i) => (
          <SoulEntry key={s.lifeId} soul={s} no={numbers.get(s.lifeId) ?? i + 1} features={features} />
        ))}
      </ul>
    </main>
  );
}
