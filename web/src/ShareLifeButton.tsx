import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import type { GameApi } from "./api";
import { vi } from "./i18n";

export function ShareLifeButton({ api, lifeId, lifeNo }: { api: GameApi; lifeId: string; lifeNo: number }) {
  const share = useMutation({ mutationFn: () => api.createLifeShare({ lifeId, lifeNo }) });
  const [copy, setCopy] = useState<"copied" | "copyFailed">();
  const url = share.data ? new URL(`/#/kiem/${share.data.shareId}`, window.location.origin).href : undefined;
  const buttonClass = "rounded border border-stone-600 px-3 py-1 disabled:opacity-50";
  return (
    <div className="my-2 min-w-0 space-y-2 text-sm">
      {!url && (
        <button type="button" className={buttonClass} disabled={share.isPending} onClick={() => share.mutate()}>
          {vi.share.create}
        </button>
      )}
      {url && (
        <div className="flex flex-wrap gap-2">
          <input
            aria-label={vi.share.link}
            className="min-w-0 flex-1 rounded border border-stone-700 bg-stone-900 px-2"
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
      {share.isError && <p role="alert" className="text-red-400">{vi.share.createFailed}</p>}
    </div>
  );
}
