import { useCallback, useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useQueryClient } from "@tanstack/react-query";
import type { ImprintNotice } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { Icon } from "../ui/icons";
import { ImprintSeal, ImprintTags } from "../ui/ImprintMarks";

const showMs = 6_500;

/** Imprint notices (ADR 0030): one toast, in the manner of an achievement, for each Imprint the account meets and each
 *  Hidden line it opens for the first time. They queue up and show one after another; each closes by itself. */
export function ImprintToasts({ notices }: { notices: readonly ImprintNotice[] | undefined }) {
  const [queue, setQueue] = useState<ImprintNotice[]>([]);
  const seen = useRef<readonly ImprintNotice[] | undefined>(undefined);
  const client = useQueryClient();
  useEffect(() => {
    if (!notices?.length || seen.current === notices) return;
    seen.current = notices;
    setQueue((q) => [...q, ...notices]);
    void client.invalidateQueries({ queryKey: ["imprintBook"] }); // the Book now lists them in full
  }, [notices, client]);
  const next = useCallback(() => setQueue((q) => q.slice(1)), []);
  const shown = queue[0];
  useEffect(() => {
    if (!shown) return;
    const timer = setTimeout(next, showMs);
    return () => clearTimeout(timer);
  }, [shown, next]);
  if (!shown) return null;
  const t = vi.afterlife.notice;
  const line = shown.kind === "line";
  return createPortal(
    <div role="status" aria-live="polite" className="imprint-toast" key={shown.id}>
      {line ? <span className="imprint-toast-mark" aria-hidden="true"><Icon name="imprints" /></span>
        : <ImprintSeal kind={shown.mood || "mixed"} rarity={shown.rarity} size="lg" />}
      <span className="imprint-toast-body">
        <span className="imprint-toast-head">{line ? t.line : t.imprint}</span>
        <span className="imprint-toast-name">{shown.name}</span>
        {!line && <ImprintTags kind={shown.mood} rarity={shown.rarity} />}
        <span className="imprint-toast-sub">{line ? t.lineOf(shown.imprintName) : shown.pending ? t.pending : t.held}</span>
      </span>
      <button type="button" aria-label={vi.dismissHint} className="btn btn-ghost notice-button notice-close" onClick={next}>
        <Icon name="close" />
      </button>
    </div>,
    document.querySelector<HTMLElement>(".game-shell") ?? document.body,
  );
}
