import { useMutation, useQuery } from "@tanstack/react-query";
import type { GameApi } from "./api";
import { ChronicleLifeCard } from "./Chronicle";
import "./death/death.css";
import { vi } from "./i18n";
import { ShellMenu } from "./ShellMenu";
import { Notice } from "./ui/Notice";

/** A Life someone shared: its page of the ledger, and a button to play it again. */
export function SharedLife({ api, id, onPlay }: { api: GameApi; id: string; onPlay: (lifeId: string) => void }) {
  const life = useQuery({ queryKey: ["sharedLife", id], queryFn: () => api.getSharedLife({ shareId: id }), retry: false });
  const play = useMutation({
    mutationFn: () => api.replaySharedLife({ shareId: id }),
    onSuccess: ({ life }) => { if (life) onPlay(life.lifeId); },
  });
  const value = life.data;
  const stats = value?.replay?.stats;
  return (
    <main className="lacquer-ground min-h-dvh flex-1 overflow-y-auto">
      <div className="mx-auto w-full max-w-xl space-y-4 p-4 md:p-8">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <h1 className="font-display text-3xl text-gold">{vi.share.title}</h1>
          <div className="flex items-center gap-2">
            <a href="/" className="btn btn-ghost">{vi.share.home}</a>
            <ShellMenu api={api} />
          </div>
        </div>
        {life.isPending && <p role="status">…</p>}
        {life.isError && <Notice onRetry={() => void life.refetch()}>{vi.share.loadFailed}</Notice>}
        {value?.chronicle && (
          <>
            <h2 className="font-display text-xl text-fg-2">{value.replay ? vi.share.replayRecord : vi.share.storedRecord}</h2>
            <ol><ChronicleLifeCard life={value.chronicle} /></ol>
            {value.replay && (
              <p className="text-sm text-fg-2">
                {vi.share.year} {value.replay.year}
                {stats && ` · ${vi.stats.health} ${stats.health} · ${vi.stats.happiness} ${stats.happiness}`}
              </p>
            )}
            <button type="button" className="btn btn-primary px-6"
              disabled={play.isPending} onClick={() => play.mutate()}>
              {vi.share.replay}
            </button>
            {play.isError && <Notice floating onClose={() => play.reset()}>{vi.share.replayFailed}</Notice>}
          </>
        )}
      </div>
    </main>
  );
}
