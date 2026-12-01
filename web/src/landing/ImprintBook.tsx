import { useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import type { Api } from "../api";
import { vi } from "../i18n";
import { Icon } from "../ui/icons";
import { ImprintDetail, ImprintSeal, ImprintTags } from "../ui/ImprintMarks";

/** The Imprint Book query, shared by the book and the starting-Imprint choice (ADR 0022). */
export function useImprintBook(api: Api) {
  return useQuery({ queryKey: ["imprintBook"], queryFn: () => api.getImprintBook({}), retry: false });
}

const pageSize = 10;
const filters = ["all", "met", "unmet"] as const;
type Filter = (typeof filters)[number];

/** Sổ dấu ấn: every Imprint, in full when the account's Souls have met it, by its hint otherwise. Its pages open like
 *  a book, a left and a right page of entries, each entry as tall as its own text. */
export function ImprintBook({ api }: { api: Api }) {
  const book = useImprintBook(api);
  const t = vi.afterlife.book;
  const all = book.data?.imprints ?? [];
  const met = all.filter((im) => im.met).length;
  const [filter, setFilter] = useState<Filter>("all");
  const [page, setPage] = useState(0);
  const top = useRef<HTMLDivElement>(null);
  const entries = filter === "all" ? all : all.filter((im) => im.met === (filter === "met"));
  const pages = Math.max(1, Math.ceil(entries.length / pageSize));
  const at = Math.min(page, pages - 1);
  const shown = entries.slice(at * pageSize, (at + 1) * pageSize);
  const turn = (to: number) => {
    setPage(to);
    // The new page starts at its first entry, not wherever the old one was left.
    const box = top.current?.getBoundingClientRect();
    if (box && box.top < 0) top.current?.scrollIntoView({ block: "start", behavior: "smooth" });
  };
  return (
    <details className="book" aria-label={t.title}>
      <summary className="book-summary">
        <Icon name="imprints" className="book-icon" />
        <span className="book-title">{t.title}</span>
        {all.length > 0 && (
          <span className="book-progress">
            <span className="sr-only">{t.progress(met, all.length)}</span>
            <span className="book-count" aria-hidden="true">{met}<span className="book-count-of">/{all.length}</span></span>
            <span className="book-meter" aria-hidden="true"><span style={{ width: `${(met / all.length) * 100}%` }} /></span>
          </span>
        )}
        <Icon name="more" className="book-chevron" />
      </summary>
      <div ref={top} className="book-body">
        <div className="book-bar">
          <p className="land-hint">{t.hint}</p>
          {all.length > 0 && (
            <div role="radiogroup" aria-label={t.filterLabel} className="book-filters">
              {filters.map((f) => (
                <button key={f} type="button" role="radio" aria-checked={filter === f} className="book-filter"
                  onClick={() => { setFilter(f); setPage(0); }}>
                  {t.filters[f]}
                  <span className="book-filter-n">{f === "all" ? all.length : f === "met" ? met : all.length - met}</span>
                </button>
              ))}
            </div>
          )}
        </div>
        {book.isError && <p className="land-hint">{t.error}</p>}
        {!book.isError && book.data && shown.length === 0 && <p className="book-empty">{t.empty}</p>}
        <ul className="book-pages-spread">
          {shown.map((im) => (
            <li key={im.id} className="book-entry" data-met={im.met || undefined}>
              <ImprintSeal kind={im.kind} rarity={im.rarity} met={im.met} />
              <div className="book-entry-body">
                <h3 className="book-entry-name">
                  {im.name}
                  {!im.met && <span className="sr-only"> ({t.unmet})</span>}
                </h3>
                <ImprintTags kind={im.kind} rarity={im.rarity} lives={im.lives} />
                {im.met && <ImprintDetail text={im.text} effects={im.effects} />}
                {(im.lines ?? []).length > 0 && (
                  <div className="book-lines">
                    <p className="book-label">{t.lines}</p>
                    <ul>
                      {im.lines.map((line, i) => (
                        <li key={i} data-opened={line.opened || undefined}>
                          <span className="book-line-name">{line.opened ? line.name : t.lineHidden}</span>
                          <span className="book-line-where"> · {line.afterlife ? t.lineAfterlife : t.lineLife}</span>
                          {!line.opened && <span className="book-line-hint">{line.hint}</span>}
                        </li>
                      ))}
                    </ul>
                  </div>
                )}
                <p className="book-howto"><span className="book-label">{t.howTo}</span> {im.hint}</p>
              </div>
            </li>
          ))}
        </ul>
        {pages > 1 && (
          <nav className="book-pages" aria-label={t.pages}>
            <button type="button" className="book-turn" disabled={at === 0} aria-label={t.prev} onClick={() => turn(at - 1)}>
              <Icon name="back" />
            </button>
            <span className="book-page" aria-live="polite">
              <span aria-hidden="true">{t.page(at + 1, pages)}</span><span className="sr-only">{t.pageLabel(at + 1, pages)}</span>
            </span>
            <button type="button" className="book-turn" disabled={at >= pages - 1} aria-label={t.next} onClick={() => turn(at + 1)}>
              <Icon name="next" />
            </button>
          </nav>
        )}
      </div>
    </details>
  );
}
