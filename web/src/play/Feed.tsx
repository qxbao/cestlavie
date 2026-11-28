import { memo } from "react";
import type { CurrencyConversion, HistoryNote } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { moneyNumber } from "../MoneyPanel";
import type { FeedItem } from "../useLifeRun";

export function ConversionLine({ text, conversion }: { text: string; conversion: CurrencyConversion }) {
  const bands = conversion.savingsDepositQuote?.bands ?? [];
  return (
    <span className="my-1 block border-l-2 border-page-amber-border pl-2 text-page-amber">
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

export const FeedLine = memo(function FeedLine({ item, notes }: { item: FeedItem; notes?: HistoryNote[] }) {
  if (item.kind === "outcome") {
    return (
      <li className="ml-12 text-page-amber">
        {item.entries.map((e, i) => (
          <span key={i}>
            {e.text}{" "}
            {e.explanation && <span className="block text-sm text-page-muted">{e.explanation}</span>}
          </span>
        ))}
      </li>
    );
  }
  const { year } = item;
  return (
    <li className="flex gap-3">
      <span className="w-12 shrink-0 text-right text-page-muted">{year.year}</span>
      <span>
        <span className="mr-2 text-page-muted">
          {year.realmId ? `(${vi.afterlife.yearInRealm} ${year.age})` : `(${year.age} tuổi)`}
        </span>
        {year.entries.map((e, i) => (
          <span key={i}>
            {e.conversion ? (
              <ConversionLine text={e.text} conversion={e.conversion} />
            ) : <>{e.text}{" "}</>}
            {e.explanation && <span className="block text-sm text-page-muted">{e.explanation}</span>}
          </span>
        ))}
        {year.decision && <span className="text-page-amber">{year.decision.title}…</span>}
        {notes?.map((note) => (
          <span key={note.id} className="mt-1 block border-l-2 border-page-border pl-2 text-sm text-page-muted">
            {note.text} <cite className="wrap-anywhere text-xs">({note.source})</cite>
          </span>
        ))}
      </span>
    </li>
  );
});
