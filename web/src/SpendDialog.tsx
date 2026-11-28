import { useEffect, useRef, type ReactNode } from "react";
import type { AfterlifeSpendOption, Entry, SpendOption } from "./gen/cestlavie/v1/life_pb";
import { vi } from "./i18n";
import { compactMoney, moneyNumber, nominalMoney } from "./money";
import { decisionStrings } from "./play/decisionStrings";
import { effectHint } from "./play/effects";
import "./play/decision.css";

type Option = SpendOption | AfterlifeSpendOption;
type Group = { key: string; title: string; options: { option: Option; variant: string }[] };

/** Kinds that are not a purchase: they sit in the closed "Lối sống" disclosure. */
const WAYS_OF_LIVING = new Set(["sell", "quit"]);
/** How many rows "Nên làm lúc này" shows before the rest go under "Xem thêm". */
const FEATURED = 6;
/** Holdings to buy, not a spend or a plan: they never lead the list. */
const HOLDING_KINDS = new Set(["asset", "business"]);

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
    const free = option.price === 0n;
    return { text: free ? "" : compactMoney(Number(option.price), unit), exact: `${moneyNumber(option.price)} ${unit}`, real: "", free };
  }
  if (!option.price) return { text: "", exact: "", real: "", free: false };
  const free = option.price.nominal === 0;
  return {
    text: free ? "" : compactMoney(option.price.nominal, unit),
    exact: nominalMoney(option.price.nominal, unit),
    real: free ? "" : vi.money.realDollars(moneyNumber(option.price.real)),
    free,
  };
}

function isDark(option: Option) {
  return "dark" in option && option.dark;
}

/** The expected direction of an option's effects, summed: the more it helps, the earlier it is listed. */
function usefulness(option: Option) {
  if (!("effects" in option)) return 0;
  return option.effects.reduce((sum, e) => sum + (e.key === "money" ? 0 : e.direction), 0);
}

const groupAffordable = (group: Group) => group.options.some(({ option }) => option.affordable);
const groupScore = (group: Group) => Math.max(...group.options.map(({ option }) => usefulness(option)));

function Marks({ option }: { option: Option }) {
  const riskId = "risk" in option ? option.risk : undefined;
  const risk = riskId && riskId !== "low" ? vi.risk[riskId as keyof typeof vi.risk] : undefined;
  if (!risk && !isDark(option)) return null;
  return (
    <span className="flex flex-wrap items-center gap-x-2 text-xs">
      {risk && <span className="risk-chip !ml-0" data-risk={riskId}>{risk}</span>}
      {isDark(option) && <span className="font-medium text-son">{decisionStrings.dark}</span>}
    </span>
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
  const affordable = groupAffordable(group);
  const hint = [("effects" in first ? effectHint(first.effects) : ""), affordable ? "" : `· ${vi.money.unaffordable}`]
    .filter(Boolean)
    .join(" ");
  const description = hint && <span className="block text-xs text-fg-2">{hint}</span>;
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
          <span className="min-w-0 space-y-1">
            <span className="block font-semibold">{option.title}</span>
            {description}
            <Marks option={option} />
          </span>
          {(price.text || price.free) && (
            <span className="shrink-0 text-right" title={price.exact || undefined}>
              <span className="block font-mono text-sm font-semibold tabular-nums">{price.free ? vi.money.free : price.text}</span>
              {price.real && <span className="block text-xs text-fg-2">{price.real}</span>}
            </span>
          )}
        </button>
      </li>
    );
  }
  return (
    <li className="spend-row spend-group" data-dark={group.options.some(({ option }) => isDark(option))} data-dim={!affordable}>
      <div className="min-w-0 space-y-1">
        <span className="block font-semibold">{group.title}</span>
        {description}
        <div className="flex flex-wrap gap-2 pt-1">
          {group.options.map(({ option, variant }) => {
            const price = priceOf(option, unit);
            const label = variant || option.title;
            const priceText = price.free ? vi.money.free : price.text;
            return (
              <span key={option.choiceId} className="flex flex-col items-start gap-1">
                <button
                  type="button"
                  disabled={busy || !option.affordable}
                  aria-label={`${group.title}: ${label}${priceText ? ` ${priceText}` : ""}`}
                  title={price.exact || undefined}
                  onClick={() => onSpend(option.choiceId)}
                  className="spend-pill"
                >
                  {label}{priceText && <> <b className="font-mono tabular-nums">{priceText}</b></>}
                </button>
                <Marks option={option} />
              </span>
            );
          })}
        </div>
      </div>
    </li>
  );
}

export function SpendDialog({ children, unit, saved, income, options, outcome, busy, error, onSpend, onClose }: {
  /** The embedded financing card; when given it replaces the list. */
  children?: ReactNode;
  unit: string;
  /** The money in hand, in the place's currency. */
  saved: number;
  /** This year's income in the same currency; unknown in the Afterlife. */
  income?: number;
  options: readonly Option[];
  outcome: readonly Entry[];
  busy: boolean;
  error?: boolean;
  onSpend: (choiceId: string) => void;
  onClose: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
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

  // Affordable spends and plans lead, the strongest effects first; holdings, unaffordable rows and the
  // overflow past FEATURED go under "Xem thêm".
  const purchases = groupOptions(options.filter((option) => !WAYS_OF_LIVING.has(option.kind)));
  const ways = groupOptions(options.filter((option) => WAYS_OF_LIVING.has(option.kind)));
  const featured = purchases
    .filter((group) => groupAffordable(group) && !HOLDING_KINDS.has(group.options[0]?.option.kind ?? ""))
    .sort((a, b) => groupScore(b) - groupScore(a))
    .slice(0, FEATURED);
  const more = purchases.filter((group) => !featured.includes(group));
  const rows = (groups: Group[]) => (
    <ul className="space-y-2">
      {groups.map((group) => <Row key={group.key} group={group} unit={unit} busy={busy} onSpend={onSpend} />)}
    </ul>
  );
  const custom = children !== undefined && children !== null;

  return (
    <dialog
      ref={ref}
      aria-label={vi.money.spend}
      aria-modal="true"
      className="spend-dialog modal-card panel m-auto wrap-anywhere"
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <header className="spend-header">
        <p className="decision-kicker font-semibold text-accent">{vi.money.spendKicker}</p>
        <button type="button" autoFocus onClick={onClose} className="spend-close">{vi.money.close}</button>
      </header>
      <div className="spend-body">
        <h2 className="decision-title spend-title" title={nominalMoney(saved, unit)}>
          {vi.money.savedTitle(compactMoney(saved, unit))}
        </h2>
        <p className="mt-2 text-sm text-fg-2">
          {vi.money.spendIntro}
          {income !== undefined && ` ${vi.money.spendIncome(compactMoney(income, unit))}`}
        </p>
        {error && <p role="alert" className="mt-3 text-sm text-son">{vi.money.spendError}</p>}
        {outcome.length > 0 && (
          <div role="status" className="mt-3 space-y-1 rounded-xl bg-la/15 p-3 text-sm">
            {outcome.map((entry, i) => <p key={i}>{entry.text}</p>)}
          </div>
        )}
        {custom ? children : (
          <>
            {options.length === 0 && <p className="mt-4 text-sm text-fg-2">{vi.money.noOptions}</p>}
            {featured.length > 0 && (
              <>
                <h3 className="mt-4 mb-2 text-xs font-semibold text-fg-2">{vi.money.worthIt}</h3>
                {rows(featured)}
              </>
            )}
            {more.length > 0 && (
              <details className="spend-more mt-3">
                <summary>{vi.money.seeMore(more.length)}</summary>
                <div className="mt-2">{rows(more)}</div>
              </details>
            )}
            {ways.length > 0 && (
              <details className="spend-more mt-3">
                <summary>{vi.money.waysOfLiving}</summary>
                <div className="mt-2">{rows(ways)}</div>
              </details>
            )}
          </>
        )}
        <div className="mt-4 flex justify-center">
          <button type="button" onClick={onClose} className="btn btn-ghost">{vi.money.close}</button>
        </div>
      </div>
    </dialog>
  );
}
