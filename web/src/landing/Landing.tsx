import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { playerError, type Api, type GameApi } from "../api";
import { AccountControls } from "../AccountControls";
import { vi } from "../i18n";

export function StartSoulForm({ title, busy, onStart }: {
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
export function SoulList({ api, busy, onResume, onStart, onChronicle }: {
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

/** The first screen: no Life is open. Phase 9c replaces this with the game-like landing (docs/ui-design.md §7). */
export function Landing({ api, features, busy, error, onResume, onStart, onChronicle, onOpenWelcome }: {
  api: Api; features?: GameApi; busy: boolean; error: Error | null;
  onResume: (id: string) => void; onStart: (name: string) => void; onChronicle: () => void; onOpenWelcome?: () => void;
}) {
    return (
      <main className="mx-auto w-full max-w-xl px-4 py-6 text-center sm:p-8">
        <h1 tabIndex={-1} className="text-3xl font-semibold">C'est la vie</h1>
        {onOpenWelcome && (
          <button type="button" className="mt-4 rounded px-2 py-1 underline" onClick={onOpenWelcome}>
            {vi.welcome.open}
          </button>
        )}
        {features && <AccountControls api={features} />}
        <SoulList api={api} busy={busy} onResume={onResume} onStart={onStart} onChronicle={onChronicle} />
        {error && <p role="alert" className="mt-4 text-page-error">{playerError(error, vi.lifeActionFailed)}</p>}
      </main>
    );
}
