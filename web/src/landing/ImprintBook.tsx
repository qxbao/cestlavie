import { useQuery } from "@tanstack/react-query";
import type { Api } from "../api";
import { label, vi } from "../i18n";
import { ImprintDetail, KIND_STYLE } from "../play/panels";
import { Icon } from "../ui/icons";

/** The Imprint Book query, shared by the book and the starting-Imprint choice (ADR 0022). */
export function useImprintBook(api: Api) {
  return useQuery({ queryKey: ["imprintBook"], queryFn: () => api.getImprintBook({}), retry: false });
}

/** Sổ dấu ấn: every Imprint, in full when the account's Souls have met it, by its hint otherwise. */
export function ImprintBook({ api }: { api: Api }) {
  const book = useImprintBook(api);
  const t = vi.afterlife.book;
  const entries = book.data?.imprints ?? [];
  return (
    <details className="panel" aria-label={t.title}>
      <summary className="panel-title cursor-pointer select-none px-5 py-4 text-2xl">
        <Icon name="imprints" className="panel-icon" />{t.title}
      </summary>
      <div className="space-y-4 px-5 pb-5">
        <p className="text-fg-2">{t.hint}</p>
        {book.isError && <p className="text-sm text-fg-2">{t.error}</p>}
        <ul className="grid gap-3 sm:grid-cols-2">
          {entries.map((im) => (
            <li key={im.id} className="sub-block space-y-1 p-3">
              <p>
                <span className="font-semibold">{im.name}</span>{" "}
                <span className={`rounded px-1.5 py-0.5 text-xs ${KIND_STYLE[im.kind] ?? ""}`}>{label(vi.afterlife.kinds, im.kind)}</span>{" "}
                <span className="text-xs text-fg-2">{vi.afterlife.imprintLasts(im.lives)}</span>
              </p>
              {im.met ? <ImprintDetail text={im.text} effects={im.effects} /> : <p className="text-xs text-fg-2">{t.unmet}</p>}
              <p className="text-xs text-fg-2">{t.howTo}: {im.hint}</p>
            </li>
          ))}
        </ul>
      </div>
    </details>
  );
}
