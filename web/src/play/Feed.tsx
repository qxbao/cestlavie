import { memo, useEffect, useMemo, useRef, useState } from "react";
import type { CurrencyConversion, Entry, HistoryNote, Year } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { moneyNumber } from "../money";
import { HelpBox } from "../safety";
import { MAX_KEPT_MOMENTS, momentKey, type FeedItem, type MomentTarget } from "../useLifeRun";
import { play } from "./strings";
import { Icon } from "../ui/icons";

export function ConversionLine({ text, conversion }: { text: string; conversion: CurrencyConversion }) {
  const bands = conversion.savingsDepositQuote?.bands ?? [];
  return (
    <span className="my-1 block tone-money">
      <strong className="mr-2">{vi.money.conversion}</strong>
      <span>{text || vi.money.conversionRate(moneyNumber(conversion.rate))}</span>
      {bands.length > 0 && (
        <span className="mt-1 block text-sm">
          <span className="font-medium">{vi.money.savingsDeposit}</span>
          {bands.map(({ rate, upTo }, index) => {
            const lower = bands[index - 1]?.upTo;
            return (
              <span key={upTo ?? "unbounded"} className="block">
                {vi.money.savingsDepositBand(
                  moneyNumber(rate),
                  lower === undefined ? undefined : moneyNumber(lower),
                  upTo === undefined ? undefined : moneyNumber(upTo),
                )}
              </span>
            );
          })}
        </span>
      )}
    </span>
  );
}

type Tone = "milestone" | "hardship" | "fortune" | "plain";

/** Stats where a rise is bad for the player: Heat, Underworld ties and the Realm stats of guilt, burden or
 *  hell depth. Everything else (Health, Happiness, merit, grace, glory…) is good when it rises. */
const BAD_WHEN_HIGHER = new Set(["heat", "underworld", "karma", "depth", "sin", "burden", "rancor", "stain", "papa", "kegare"]);

/** How a line reads from what it does (1in8b's life record): green when it leaves the player better off (stats
 *  or money up), red when worse, no colour when it changes nothing or the changes cancel out. Birth, death and
 *  large swings are milestones (bold). */
function toneOf(entry: Entry, milestone: boolean): Tone[] {
  const stats = (entry.effects ?? []).reduce((sum, e) => sum + (BAD_WHEN_HIGHER.has(e.stat) ? -e.delta : e.delta), 0);
  // Buying an asset turns cash into a holding of the same value: the price is not a loss.
  const purchase = /^invest:\d+:asset:/.test(entry.eventId ?? "");
  const money = (purchase ? 0 : Math.sign(entry.moneyChange || 0)) + Math.sign(Number(entry.afterlifeMoneyChange || 0));
  const score = stats + money;
  const tones: Tone[] = [];
  if (milestone || Math.abs(stats) >= 12) tones.push("milestone");
  if (score < 0) tones.push("hardship");
  else if (score > 0) tones.push("fortune");
  return tones.length ? tones : ["plain"];
}

const TONE_CLASS: Record<Tone, string> = {
  milestone: "font-semibold",
  hardship: "tone-hardship",
  fortune: "tone-fortune",
  plain: "",
};

/** The sign of a line for those who do not see its colour: "+" or "−", shown in the margin under the age. */
function markOf(entry: Entry, milestone: boolean): "fortune" | "hardship" | "" {
  if (entry.conversion) return "";
  const tones = toneOf(entry, milestone);
  return tones.includes("fortune") ? "fortune" : tones.includes("hardship") ? "hardship" : "";
}

function EntryText({ entry, milestone }: { entry: Entry; milestone: boolean }) {
  if (entry.conversion) return <ConversionLine text={entry.text} conversion={entry.conversion} />;
  const cls = toneOf(entry, milestone).map((t) => TONE_CLASS[t]).join(" ");
  return (
    <span className={`block ${cls}`}>
      {entry.text}
      {entry.explanation && <span className="block text-sm font-normal text-fg-2">{entry.explanation}</span>}
    </span>
  );
}

function HistoryNoteLine({ note }: { note: HistoryNote }) {
  return (
    <span className="mt-1 block tone-note text-sm italic">
      {note.text} <cite className="wrap-anywhere text-xs not-italic text-fg-2">({play.feed.source}: {note.source})</cite>
    </span>
  );
}

/** One row of "Ghi chép cuộc đời": a single entry, note or decision, with the age it happened at. */
type Row =
  | { kind: "entry"; key: string; age: string; year?: number; entry: Entry; milestone: boolean; moment?: MomentTarget }
  | { kind: "note"; key: string; age: string; year?: number; note: HistoryNote }
  | { kind: "decision"; key: string; age: string; title: string; choice?: string };

function ageLabel(age: number, afterlife: boolean): string {
  return afterlife ? `${vi.afterlife.yearInRealm} ${age}` : play.feed.ageAt(age);
}

/** Flattens the stream into rows, newest first everywhere (1in8b's life record): later years first, and within a
 *  year its last line first; a choice shows its outcome above the "▸ card · Quyết định: option" line. */
function rowsOf(feed: FeedItem[], notes: Map<number, HistoryNote[]>, limit: number, revealed?: number): Row[] {
  const rows: Row[] = [];
  let lastAge = "";
  let at = { lifeNo: 0, year: 0, age: 0, afterlife: false }; // where the stream is, for the lines of a choice
  const chronological: Row[][] = [];
  // The year still being played: only its first `revealed` lines are in the ledger.
  const playing = revealed === undefined ? -1 : feed.findLastIndex((item) => item.kind === "year");
  feed.forEach((item, i) => {
    const group: Row[] = [];
    if (item.kind === "year") {
      const { year } = item;
      const age = ageLabel(year.age, !!year.realmId);
      lastAge = age;
      at = { lifeNo: item.lifeNo, year: year.year, age: year.age, afterlife: !!year.realmId };
      const last = year.entries.length - 1;
      year.entries.forEach((entry, j) => {
        if (!entry.text.trim() && !entry.conversion) return;
        group.push({
          kind: "entry", key: `${i}.${j}`, age, year: year.year, entry,
          milestone: (year.age === 0 && j === 0 && !year.realmId) || (year.died && j === last),
          moment: entry.conversion ? undefined : { ...at, text: entry.text.trim() },
        });
      });
      const total = group.length;
      if (i === playing) group.splice(revealed!);
      // History notes come with the last line of the year.
      if (i !== playing || revealed! >= total) {
        notes.get(i)?.forEach((note) => group.push({ kind: "note", key: `${i}.n.${note.id}`, age, year: year.year, note }));
      }
    } else {
      const age = item.age === undefined ? lastAge : ageLabel(item.age, !!item.afterlife);
      if (item.decision) group.push({ kind: "decision", key: `${i}.d`, age, title: item.decision, choice: item.choice });
      item.entries.forEach((entry, j) => {
        if (entry.text.trim()) {
          const place = item.age === undefined ? at : { ...at, age: item.age, afterlife: !!item.afterlife };
          group.push({ kind: "entry", key: `${i}.${j}`, age, entry, milestone: false, moment: { ...place, text: entry.text.trim() } });
        }
      });
    }
    chronological.push(group);
  });
  for (let g = chronological.length - 1; g >= 0 && rows.length < limit; g--) {
    const group = chronological[g]!;
    for (let r = group.length - 1; r >= 0; r--) rows.push(group[r]!);
  }
  return rows.slice(0, limit);
}

function StarButton({ starred, disabled, onClick }: { starred: boolean; disabled: boolean; onClick: () => void }) {
  return (
    <button type="button" className="ledger-star" aria-pressed={starred} disabled={disabled && !starred}
      aria-label={starred ? play.feed.unstar : play.feed.star} title={disabled && !starred ? play.feed.starFull(MAX_KEPT_MOMENTS) : starred ? play.feed.unstar : play.feed.star}
      onClick={onClick}>
      <Icon name="star" filled={starred} />
    </button>
  );
}

const RowLine = memo(function RowLine({ row, starred, full, onStar }: {
  row: Row; starred: boolean; full: boolean; onStar?: (m: MomentTarget) => void;
}) {
  const moment = row.kind === "entry" ? row.moment : undefined;
  return (
    <li className="ledger-row ink-in" data-year={"year" in row && row.year ? row.year : undefined}>
      <span className="ledger-age" title={"year" in row && row.year ? String(row.year) : undefined}>
        {row.age}
        {row.kind === "entry" && markOf(row.entry, row.milestone) && (
          <span aria-hidden="true" className={`ledger-mark tone-${markOf(row.entry, row.milestone)}`}>
            {markOf(row.entry, row.milestone) === "fortune" ? "+" : "−"}
          </span>
        )}
      </span>
      <span className="min-w-0 ledger-body">
        {moment && onStar && <StarButton starred={starred} disabled={full} onClick={() => onStar(moment)} />}
        {row.kind === "entry" && <EntryText entry={row.entry} milestone={row.milestone} />}
        {row.kind === "entry" && <HelpBox tags={row.entry.heavy} />}
        {row.kind === "note" && <HistoryNoteLine note={row.note} />}
        {row.kind === "decision" && (
          <span className="block text-fg-2">
            <span aria-hidden="true" className="text-accent">▸ </span>{row.title}
            {row.choice && <> · {play.feed.decided}: {row.choice}</>}
          </span>
        )}
      </span>
    </li>
  );
});

const PAGE = 200;

/** "Ghi chép cuộc đời" (1in8b's life record): one line per event, newest first. History notes show once per
 *  Territory when asked for. */
export function Feed({ feed, showNotes, revealed, kept = [], onStar }: {
  feed: FeedItem[]; showNotes: boolean; revealed?: number;
  /** The Moments starred in this Soul; a star toggles through `onStar`. */
  kept?: readonly { lifeNo: number; year: number; afterlife: boolean; text: string }[]; onStar?: (m: MomentTarget) => void;
}) {
  const [limit, setLimit] = useState(PAGE);
  const notes = useMemo(() => {
    const result = new Map<number, HistoryNote[]>();
    if (!showNotes) return result;
    const seen = new Set<string>();
    feed.forEach((item, i) => {
      if (item.kind !== "year") return;
      const fresh = (item.year as Year).residence?.historyNotes?.filter((note) => {
        const key = `${item.lifeNo}/${note.id}`;
        if (seen.has(key)) return false;
        seen.add(key);
        return true;
      });
      if (fresh?.length) result.set(i, fresh);
    });
    return result;
  }, [feed, showNotes]);
  const rows = useMemo(() => rowsOf(feed, notes, limit + 1, revealed), [feed, notes, limit, revealed]);
  const more = rows.length > limit;
  const keptKeys = useMemo(() => new Set(kept.map(momentKey)), [kept]);
  const lifeNo = feed.findLast((item) => item.kind === "year")?.lifeNo ?? 0;
  const keptHere = kept.filter((m) => m.lifeNo === lifeNo).length;
  const section = useRef<HTMLElement>(null);
  const list = useRef<HTMLOListElement>(null);
  const top = useRef<HTMLLIElement>(null);
  // "Mới nhất": the newest line scrolled away above (inside the record's box on a desktop, with the page on a phone).
  // `since` is the newest row when it went away, so the bubble can count the lines written since.
  const [since, setSince] = useState<string | null>(null);
  const newest = rows[0]?.key ?? "";
  const newestRef = useRef(newest);
  useEffect(() => { newestRef.current = newest; }, [newest]);
  useEffect(() => {
    const mark = top.current;
    if (!mark || typeof IntersectionObserver !== "function") return;
    const observer = new IntersectionObserver(([entry]) => {
      if (!entry) return;
      const box = list.current?.getBoundingClientRect().top ?? 0;
      const above = entry.boundingClientRect.top < Math.max(0, box);
      setSince(!entry.isIntersecting && above ? newestRef.current : null);
    }, { rootMargin: "-112px 0px 0px 0px" });
    observer.observe(mark);
    return () => observer.disconnect();
  }, []);
  const fresh = since === null ? 0 : Math.max(0, rows.findIndex((row) => row.key === since));
  const toNewest = () => {
    list.current?.scrollTo({ top: 0, behavior: "smooth" });
    const head = section.current?.getBoundingClientRect().top ?? 0;
    if (head < 112) section.current?.scrollIntoView({ block: "start", behavior: "smooth" });
  };
  return (
    <section ref={section} className="panel ledger-panel min-w-0 overflow-hidden">
      <div className="flex flex-wrap items-baseline justify-between gap-2 px-4 pb-2 pt-3">
        <h2 className="panel-title"><Icon name="feed" className="panel-icon" />{play.feed.title}</h2>
        <span className="text-xs text-fg-2">
          {onStar && keptHere > 0 && <>{play.feed.kept(keptHere, MAX_KEPT_MOMENTS)} · </>}{play.feed.newestFirst}
        </span>
      </div>
      <div className="ledger-box">
      {since !== null && (
        <button type="button" className="ledger-newest" onClick={toNewest}>
          <Icon name="back" className="ledger-newest-icon" />
          {play.feed.newest}
          {fresh > 0 && <span className="ledger-newest-count">{play.feed.fresh(fresh)}</span>}
        </button>
      )}
      <ol ref={list} aria-label="Dòng năm" tabIndex={0} className="ledger-scroll wrap-anywhere">
        <li ref={top} aria-hidden="true" className="ledger-top" />
        {rows.slice(0, limit).map((row) => (
          <RowLine key={row.key} row={row} onStar={onStar} full={keptHere >= MAX_KEPT_MOMENTS}
            starred={row.kind === "entry" && !!row.moment && keptKeys.has(momentKey(row.moment))} />
        ))}
        {rows.length === 0 && <li className="px-4 pb-4 text-fg-2">{play.feed.empty}</li>}
      </ol>
      </div>
      {more && (
        <button type="button" className="btn btn-ghost m-4" onClick={() => setLimit((n) => n + PAGE)}><Icon name="more" />{play.feed.older}</button>
      )}
    </section>
  );
}
