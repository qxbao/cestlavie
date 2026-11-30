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
    <details className="book" aria-label={t.title}>
      <summary className="book-summary">
        <Icon name="imprints" className="book-icon" />
        <span className="book-title">{t.title}</span>
        {entries.length > 0 && <span className="book-count">{entries.filter((im) => im.met).length}/{entries.length}</span>}
        <Icon name="more" className="book-chevron" />
      </summary>
      <div className="book-body">
        <p className="land-hint">{t.hint}</p>
        {book.isError && <p className="text-sm text-fg-2">{t.error}</p>}
        <ul className="grid gap-3 sm:grid-cols-2">
          {entries.map((im) => (
            <li key={im.id} className="book-entry" data-met={im.met || undefined}>
              <p>
                <span className="font-semibold">{im.name}</span>{" "}
                <span className={`rounded px-1.5 py-0.5 text-xs ${KIND_STYLE[im.kind] ?? ""}`}>{label(vi.afterlife.kinds, im.kind)}</span>{" "}
                <span className="text-xs text-fg-2">{vi.afterlife.imprintLasts(im.lives)}</span>
              </p>
              {im.met ? <ImprintDetail text={im.text} effects={im.effects} /> : <p className="text-xs text-fg-2">{t.unmet}</p>}
              {(im.lines ?? []).length > 0 && (
                <div className="text-xs">
                  <p className="font-semibold">{t.lines}</p>
                  <ul className="list-disc pl-4">
                    {im.lines.map((line, i) => (
                      <li key={i} data-opened={line.opened || undefined}>
                        {line.opened ? line.name : t.lineHidden} <span className="text-fg-2">· {line.afterlife ? t.lineAfterlife : t.lineLife}</span>
                        {!line.opened && <span className="block text-fg-2">{line.hint}</span>}
                      </li>
                    ))}
                  </ul>
                </div>
              )}
              <p className="text-xs text-fg-2">{t.howTo}: {im.hint}</p>
            </li>
          ))}
        </ul>
      </div>
    </details>
  );
}
