import { useMutation, useQuery } from "@tanstack/react-query";
import type { GameApi } from "./api";
import { ChronicleLifeCard } from "./Chronicle";
import { vi } from "./i18n";

export function SharedLife({ api, id, onPlay }: { api: GameApi; id: string; onPlay: (lifeId: string) => void }) {
  const life = useQuery({ queryKey: ["sharedLife", id], queryFn: () => api.getSharedLife({ shareId: id }), retry: false });
  const play = useMutation({
    mutationFn: () => api.replaySharedLife({ shareId: id }),
    onSuccess: ({ life }) => { if (life) onPlay(life.lifeId); },
  });
  const value = life.data;
  const stats = value?.replay?.stats;
  return (
    <main className="mx-auto max-w-xl space-y-4 p-4 md:p-8">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h1 className="text-2xl font-semibold">{vi.share.title}</h1>
        <a href="/" className="text-sm underline">{vi.share.home}</a>
      </div>
      {life.isPending && <p role="status">…</p>}
      {life.isError && <p role="alert" className="text-page-error">{vi.share.loadFailed}</p>}
      {value?.chronicle && (
        <>
          <h2 className="font-medium">{value.replay ? vi.share.replayRecord : vi.share.storedRecord}</h2>
          <ol><ChronicleLifeCard life={value.chronicle} /></ol>
          {value.replay && (
            <p className="text-sm text-page-ink">
              {vi.share.year} {value.replay.year}
              {stats && ` · ${vi.stats.health} ${stats.health} · ${vi.stats.happiness} ${stats.happiness}`}
            </p>
          )}
          <button type="button" className="rounded bg-amber-500 px-4 py-2 text-stone-900 disabled:opacity-60"
            disabled={play.isPending} onClick={() => play.mutate()}>
            {vi.share.replay}
          </button>
          {play.isError && <p role="alert" className="text-page-error">{vi.share.replayFailed}</p>}
        </>
      )}
    </main>
  );
}
