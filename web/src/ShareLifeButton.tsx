import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import type { GameApi } from "./api";
import { vi } from "./i18n";

export function ShareLifeButton({ api, lifeId, lifeNo, displayedYear }: {
  api: GameApi; lifeId: string; lifeNo: number; displayedYear: number;
}) {
  const share = useMutation({ mutationFn: (year: number) => api.createLifeShare({ lifeId, lifeNo, displayedYear: year }) });
  const [copy, setCopy] = useState<"copied" | "copyFailed">();
  const url = share.data ? new URL(`/#/kiem/${share.data.shareId}`, window.location.origin).href : undefined;
  const buttonClass = "rounded border border-page-border px-3 py-1 disabled:opacity-50";
  return (
    <div className="my-2 min-w-0 space-y-2 text-sm">
      {!url && (
        <button type="button" className={buttonClass} disabled={share.isPending} onClick={() => share.mutate(displayedYear)}>
          {vi.share.create}
        </button>
      )}
      {url && (
        <div className="flex flex-wrap gap-2">
          <input
            aria-label={vi.share.link}
            className="min-w-0 flex-1 rounded border border-page-border bg-page-panel px-2 text-page-ink"
            value={url}
            readOnly
            onFocus={(event) => event.currentTarget.select()}
          />
          <button
            type="button" className={buttonClass}
            onClick={async () => {
              try {
                await navigator.clipboard.writeText(url);
                setCopy("copied");
              } catch {
                setCopy("copyFailed");
              }
            }}
          >
            {vi.share.copy}
          </button>
        </div>
      )}
      {copy && <p role="status">{vi.share[copy]}</p>}
      {share.isError && <p role="alert" className="text-page-error">{vi.share.createFailed}</p>}
    </div>
  );
}
