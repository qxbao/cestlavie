import { memo, useMemo, useState } from "react";
import type { CurrencyConversion, Entry, HistoryNote, Year } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { moneyNumber } from "../MoneyPanel";
import type { FeedItem } from "../useLifeRun";
import { play } from "./strings";

export function ConversionLine({ text, conversion }: { text: string; conversion: CurrencyConversion }) {
  const bands = conversion.savingsDepositQuote?.bands ?? [];
  return (
    <span className="my-1 block tone-money border-l-2 pl-2">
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

/** Infers how a line reads from the data it carries: the net of its stat effects (Heat counts against)
 *  decides hardship or good fortune; birth, death and large swings are milestones (bold). */
function toneOf(entry: Entry, milestone: boolean): Tone[] {
  const score = (entry.effects ?? []).reduce((sum, e) => sum + (e.stat === "heat" ? -e.delta : e.delta), 0);
  const tones: Tone[] = [];
  if (milestone || Math.abs(score) >= 12) tones.push("milestone");
  if (score <= -3) tones.push("hardship");
  else if (score >= 3) tones.push("fortune");
  return tones.length ? tones : ["plain"];
}

const TONE_CLASS: Record<Tone, string> = {
  milestone: "font-semibold",
  hardship: "tone-hardship",
  fortune: "tone-fortune",
  plain: "",
};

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
    <span className="mt-1 block tone-note border-l-2 pl-2 text-sm">
      {note.text} <cite className="wrap-anywhere text-xs not-italic text-fg-2">({play.feed.source}: {note.source})</cite>
    </span>
  );
}

export const FeedLine = memo(function FeedLine({ item, notes }: { item: FeedItem; notes?: HistoryNote[] }) {
  if (item.kind === "outcome") {
    return (
      <li className="ink-in border-b border-line/70 py-1.5 pl-[4.5rem] pr-2 tone-money">
        {item.entries.map((e, i) => (
          <span key={i} className="block">
            <span aria-hidden="true">▸ </span>{e.text}
            {e.explanation && <span className="block text-sm text-fg-2">{e.explanation}</span>}
          </span>
        ))}
      </li>
    );
  }
  const { year } = item;
  const last = year.entries.length - 1;
  // A quiet year writes nothing in the ledger: the life map and the Age counter still mark it.
  if (year.entries.length === 0 && !year.decision && !notes?.length) return null;
  return (
    <li className="ledger-line">
      <span className="stat-value pl-1 pt-1.5 text-right text-xl text-accent">{year.year}</span>
      <span className="row-start-2 col-start-1 pr-2 text-right text-xs text-fg-2">
        {year.realmId ? `${vi.afterlife.yearInRealm} ${year.age}` : play.feed.ageAt(year.age)}
      </span>
      <span className="ink-in col-start-2 row-span-2 row-start-1 block min-w-0 py-1.5 pl-3 pr-2 leading-relaxed">
        {year.entries.map((e, i) => (
          <EntryText key={i} entry={e} milestone={(year.age === 0 && i === 0 && !year.realmId) || (year.died && i === last)} />
        ))}
        {year.decision && (
          <span className="block text-sm text-fg-2"><span aria-hidden="true">▸ </span>{year.decision.title}…</span>
        )}
        {notes?.map((note) => <HistoryNoteLine key={note.id} note={note} />)}
      </span>
    </li>
  );
});

const PAGE = 150;

/** The ledger "Sổ đời": newest first on ruled paper. History notes show once per Territory when asked for. */
export function Feed({ feed, showNotes }: { feed: FeedItem[]; showNotes: boolean }) {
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
  const first = Math.max(0, feed.length - limit);
  const lines = [];
  for (let i = feed.length - 1; i >= first; i--) lines.push(<FeedLine key={i} item={feed[i]!} notes={notes.get(i)} />);
  return (
    <section className="ledger min-w-0">
      <h2 className="border-b border-line px-3 py-2 font-display text-xl font-bold">{play.feed.title}</h2>
      <ol aria-label="Dòng năm" className="wrap-anywhere">
        {lines}
        {feed.length === 0 && <li className="px-3 py-4 text-fg-2">{play.feed.empty}</li>}
      </ol>
      {first > 0 && (
        <button type="button" className="pixel-btn m-3" data-text onClick={() => setLimit((n) => n + PAGE)}>{play.feed.older}</button>
      )}
    </section>
  );
}
