import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import type { GameApi } from "./api";
import { vi } from "./i18n";

/** Makes a link to this Life and copies it. Compact so it fits in the play bar as well as on a record page. */
export function ShareLifeButton({ api, lifeId, lifeNo, displayedYear }: {
  api: GameApi; lifeId: string; lifeNo: number; displayedYear: number;
}) {
  const share = useMutation({ mutationFn: (year: number) => api.createLifeShare({ lifeId, lifeNo, displayedYear: year }) });
  const [copy, setCopy] = useState<"copied" | "copyFailed">();
  const url = share.data ? new URL(`/#/kiem/${share.data.shareId}`, window.location.origin).href : undefined;
  const buttonClass = "border border-line bg-surface-2/60 px-2 py-1 text-fg hover:bg-surface-2 disabled:opacity-50";
  return (
    <div className="min-w-0 space-y-1 text-xs">
      {!url && (
        <button type="button" className={buttonClass} disabled={share.isPending} onClick={() => share.mutate(displayedYear)}>
          {vi.share.create}
        </button>
      )}
      {url && (
        <div className="flex min-w-0 flex-wrap gap-1">
          <input
            aria-label={vi.share.link}
            className="min-w-0 flex-1 border border-line bg-surface px-2 py-1 text-fg"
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
      {copy && <p role="status" className="text-fg-2">{vi.share[copy]}</p>}
      {share.isError && <p role="alert" className="text-page-error">{vi.share.createFailed}</p>}
    </div>
  );
}
