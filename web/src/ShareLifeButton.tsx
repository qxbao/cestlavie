import { useMutation } from "@tanstack/react-query";
import { useState } from "react";
import type { GameApi } from "./api";
import { vi } from "./i18n";
import { Icon } from "./ui/icons";
import { Notice } from "./ui/Notice";

/** Makes a link to this Life and copies it. Compact so it fits in the play bar as well as on a record page. */
export function ShareLifeButton({ api, lifeId, lifeNo, displayedYear, menu = false, onLink }: {
  api: GameApi; lifeId: string; lifeNo: number; displayedYear: number; menu?: boolean;
  /** Told the link once it is made (the epitaph card prints it). */
  onLink?: (url: string) => void;
}) {
  const share = useMutation({
    mutationFn: (year: number) => api.createLifeShare({ lifeId, lifeNo, displayedYear: year }),
    onSuccess: (res) => onLink?.(new URL(`/#/kiem/${res.shareId}`, window.location.origin).href),
  });
  const [copy, setCopy] = useState<"copied" | "copyFailed">();
  const url = share.data ? new URL(`/#/kiem/${share.data.shareId}`, window.location.origin).href : undefined;
  const buttonClass = "btn btn-ghost min-h-8 px-3 py-1 text-xs";
  return (
    <div className={menu ? "min-w-0 space-y-1" : "min-w-0 space-y-1 text-xs"}>
      {!url && (
        <button type="button" className={menu ? "menu-item" : buttonClass} disabled={share.isPending} onClick={() => share.mutate(displayedYear)}>
          {menu ? <span className="menu-label"><Icon name="share" />{vi.share.create}</span> : <><Icon name="share" />{vi.share.create}</>}
        </button>
      )}
      {url && (
        <div className="flex min-w-0 flex-wrap gap-1">
          <input
            aria-label={vi.share.link}
            className="field min-h-8 min-w-0 flex-1 px-2 py-1 text-xs"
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
            <Icon name="copy" />{vi.share.copy}
          </button>
        </div>
      )}
      {copy && <p role="status" className="text-fg-2">{vi.share[copy]}</p>}
      {share.isError && <Notice floating onClose={() => share.reset()}>{vi.share.createFailed}</Notice>}
    </div>
  );
}
