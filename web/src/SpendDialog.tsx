import { useEffect, useId, useRef, type ReactNode } from "react";
import type { AfterlifeSpendOption, Entry, SpendOption } from "./gen/cestlavie/v1/life_pb";
import { vi } from "./i18n";
import { compactMoney, moneyNumber, nominalMoney } from "./money";
import { decisionStrings } from "./play/decisionStrings";
import { effectHint } from "./play/effects";
import "./play/decision.css";

type Option = SpendOption | AfterlifeSpendOption;
type Group = { key: string; title: string; options: { option: Option; variant: string }[] };

/** Kinds that are not a purchase: they sit in the closed "Cách sống" disclosure. */
const WAYS_OF_LIVING = new Set(["sell", "quit"]);

/** "Đi biển (cùng bạn bè)" and "Đi biển – một mình" share the stem before " (" or " – "; the rest is the variant. */
function stemOf(title: string): { stem: string; variant: string } {
  const cut = title.search(/ \(| – /);
  if (cut < 0) return { stem: title, variant: "" };
  const variant = title.slice(cut).replace(/^ – /, "").replace(/^ \(/, "").replace(/\)$/, "").trim();
  return { stem: title.slice(0, cut), variant };
}

/** Options that share a kind and a title stem become one row, in order of first appearance. */
function groupOptions(options: readonly Option[]): Group[] {
  const groups = new Map<string, Group>();
  for (const option of options) {
    const { stem, variant } = stemOf(option.title);
    const key = `${option.kind}/${stem}`;
    const group = groups.get(key) ?? { key, title: stem, options: [] };
    group.options.push({ option, variant });
    groups.set(key, group);
  }
  return [...groups.values()];
}

function priceOf(option: Option, unit: string) {
  if (typeof option.price === "bigint") {
    return { text: compactMoney(Number(option.price), unit), exact: `${moneyNumber(option.price)} ${unit}`, real: "" };
  }
  if (!option.price) return { text: "", exact: "", real: "" };
  return {
    text: compactMoney(option.price.nominal, unit),
    exact: nominalMoney(option.price.nominal, unit),
    real: vi.money.realDollars(moneyNumber(option.price.real)),
  };
}

function isDark(option: Option) {
  return "dark" in option && option.dark;
}

function Marks({ option }: { option: Option }) {
  const riskId = "risk" in option ? option.risk : undefined;
  const risk = riskId && riskId !== "low" ? vi.risk[riskId as keyof typeof vi.risk] : undefined;
  return (
    <>
      {risk && <span className="risk-chip !ml-0" data-risk={riskId}>{risk}</span>}
      {isDark(option) && <span className="font-medium text-son">{decisionStrings.dark}</span>}
      {!option.affordable && <span className="font-medium text-son">{vi.money.unaffordable}</span>}
    </>
  );
}

function Row({ group, unit, busy, onSpend }: {
  group: Group;
  unit: string;
  busy: boolean;
  onSpend: (choiceId: string) => void;
}) {
  const [head] = group.options;
  if (!head) return null;
  const first = head.option;
  const hint = "effects" in first ? effectHint(first.effects) : "";
  if (group.options.length === 1) {
    const { option } = head;
    const price = priceOf(option, unit);
    return (
      <li>
        <button
          type="button"
          disabled={busy || !option.affordable}
          data-dark={isDark(option)}
          onClick={() => onSpend(option.choiceId)}
          className="spend-row spend-option"
        >
          <span className="min-w-0">
            <span className="block font-semibold">{option.title}</span>
            {hint && <span className="block text-xs text-fg-2">{hint}</span>}
            <span className="flex flex-wrap items-center gap-x-2 text-xs"><Marks option={option} /></span>
          </span>
          {price.text && (
            <span className="shrink-0 text-right" title={price.exact || undefined}>
              <span className="block font-semibold tabular-nums">{price.text}</span>
              {price.real && <span className="block text-xs text-fg-2">{price.real}</span>}
            </span>
          )}
        </button>
      </li>
    );
  }
  return (
    <li className="spend-row" data-dark={group.options.some(({ option }) => isDark(option))}>
      <div className="min-w-0">
        <span className="block font-semibold">{group.title}</span>
        {hint && <span className="block text-xs text-fg-2">{hint}</span>}
      </div>
      <div className="flex flex-wrap justify-end gap-1.5">
        {group.options.map(({ option, variant }) => {
          const price = priceOf(option, unit);
          const label = variant || option.title;
          return (
            <span key={option.choiceId} className="flex flex-col items-end gap-0.5">
              <button
                type="button"
                disabled={busy || !option.affordable}
                aria-label={`${group.title}: ${label}${price.text ? ` ${price.text}` : ""}`}
                title={price.exact || undefined}
                onClick={() => onSpend(option.choiceId)}
                className="spend-pill"
              >
                {label}{price.text && <> <b className="tabular-nums">{price.text}</b></>}
              </button>
              <span className="flex flex-wrap items-center justify-end gap-x-2 text-xs"><Marks option={option} /></span>
            </span>
          );
        })}
      </div>
    </li>
  );
}

export function SpendDialog({ children, unit, saved, options, outcome, busy, error, onSpend, onClose }: {
  children?: ReactNode;
  unit: string;
  /** The money in hand, in the place's currency. */
  saved: number;
  options: readonly Option[];
  outcome: readonly Entry[];
  busy: boolean;
  error?: boolean;
  onSpend: (choiceId: string) => void;
  onClose: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const kickerId = useId();
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (!dialog.showModal) {
      dialog.open = true;
      return;
    }
    dialog.showModal();
    return () => dialog.close();
  }, []);

  const worthIt = groupOptions(options.filter((option) => !WAYS_OF_LIVING.has(option.kind)));
  const ways = groupOptions(options.filter((option) => WAYS_OF_LIVING.has(option.kind)));
  const rows = (groups: Group[]) => (
    <ul className="space-y-2">
      {groups.map((group) => <Row key={group.key} group={group} unit={unit} busy={busy} onSpend={onSpend} />)}
    </ul>
  );

  return (
    <dialog
      ref={ref}
      aria-labelledby={kickerId}
      aria-modal="true"
      className="spend-dialog modal-card panel m-auto wrap-anywhere"
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <header className="flex items-center justify-between gap-3">
        <p id={kickerId} className="decision-kicker font-semibold text-accent">{vi.money.spend}</p>
        <button type="button" autoFocus onClick={onClose} className="spend-close">{vi.money.close}</button>
      </header>
      <h2 className="decision-title spend-title" title={nominalMoney(saved, unit)}>
        {vi.money.savedTitle(compactMoney(saved, unit))}
      </h2>
      <p className="mt-2 text-sm text-fg-2">{vi.money.spendIntro}</p>
      {error && <p role="alert" className="mt-3 text-sm text-son">{vi.money.spendError}</p>}
      {outcome.length > 0 && (
        <div role="status" className="mt-3 space-y-1 rounded-xl bg-la/15 p-3 text-sm">
          {outcome.map((entry, i) => <p key={i}>{entry.text}</p>)}
        </div>
      )}
      {children ?? (options.length ? (
        <>
          {worthIt.length > 0 && (
            <>
              <h3 className="mt-4 mb-2 text-xs font-semibold text-fg-2">{vi.money.worthIt}</h3>
              {rows(worthIt)}
            </>
          )}
          {ways.length > 0 && (
            <details className="spend-ways mt-4">
              <summary className="cursor-pointer text-xs font-semibold text-fg-2">{vi.money.waysOfLiving}</summary>
              <div className="mt-2">{rows(ways)}</div>
            </details>
          )}
        </>
      ) : <p className="mt-4 text-sm text-fg-2">{vi.money.noOptions}</p>)}
      <div className="mt-5 flex justify-center">
        <button type="button" onClick={onClose} className="btn btn-ghost">{vi.money.close}</button>
      </div>
    </dialog>
  );
}
