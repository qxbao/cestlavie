import { RiskMark } from "./ui/RiskMark";
import type { AfterlifeIncome, AfterlifeMoney, InvestmentView, Money, MoneyAmount } from "./gen/cestlavie/v1/life_pb";
import type { ReactNode } from "react";
import { RiskChip } from "./BusinessDialog";
import { vi } from "./i18n";
import { ContextHint } from "./ContextHint";
import { compactMoney, compactNumber, moneyNumber, nominalMoney } from "./money";
import { play } from "./play/strings";
import { Icon } from "./ui/icons";

const BUDGET_COLOURS: Record<string, string> = {
  food: "#c9722b", housing: "#7a8f3a", transport: "#3f7fa6", health: "#b04a4a", other: "#8a7aa8", savings: "#4c9a5a", debtPayment: "#6b6b6b",
};

/** The income rank in words. */
function incomeRankWords(rank: number): string {
  const r = play.money.rank;
  return rank >= 90 ? r.top : rank >= 70 ? r.high : rank >= 40 ? r.middle : rank >= 20 ? r.low : r.bottom;
}

/** A headline figure: its name, the amount, then one short line per note (never one run-on line joined by dots). */
function Figure({ name, amount, unit, notes = [] }: { name: string; amount?: MoneyAmount; unit: string; notes?: string[] }) {
  if (!amount) return null;
  return (
    <div>
      <dt className="money-name">{name}</dt>
      <dd>
        <span className="money-figure block" title={nominalMoney(amount.nominal, unit)}>{compactMoney(amount.nominal, unit)}</span>
        {[vi.money.realDollars(compactNumber(amount.real)), ...notes].map((note) => (
          <small key={note} className="money-note">{note}</small>
        ))}
      </dd>
    </div>
  );
}

/** A line of the year's account: a name on the left, a signed amount on the right in the colour of its sign. */
function AccountLine({ name, amount, unit }: { name: string; amount: number; unit: string }) {
  return (
    <div className="money-line">
      <dt>{name}</dt>
      <dd className={amount > 0 ? "tone-fortune" : amount < 0 ? "tone-hardship" : ""} title={nominalMoney(amount, unit)}>
        {amount > 0 ? "+" : amount < 0 ? "−" : ""}{compactMoney(Math.abs(amount), unit)}
      </dd>
    </div>
  );
}

/** The money panel: the two headline figures, the debt and the partner's share as figures of their own, the income
 *  rank, the year past as an account (what was saved, what else moved the net worth), what the Life has, how it gets
 *  around, the Spend button and where a year's income goes. */
export function MoneyPanel({ money, investments, action }: { money: Money; investments?: InvestmentView; action?: ReactNode }) {
  const v = vi.money;
  const m = play.money;
  const unit = money.currencyUnit || money.currencySymbol;
  const budget = money.budget;
  const assets = investments?.assets ?? [];
  const transport = [...new Set(assets.map((asset) => asset.transport).filter(Boolean))];
  const lines = Object.keys(v.budget).flatMap((key) => {
    const amount = budget?.[key as keyof typeof v.budget];
    return amount && amount.nominal > 0 ? [{ key, name: v.budget[key as keyof typeof v.budget], amount }] : [];
  });
  const total = lines.reduce((sum, line) => sum + line.amount.nominal, 0);
  const change = money.lastYearChange?.nominal;
  const saved = budget?.savings?.nominal ?? 0;
  const partner = money.partnerIncome?.nominal ?? 0;
  const debt = money.debt?.nominal ?? 0;
  const holdings = [
    ...(money.savings && money.savings.nominal > 0 ? [m.savingsItem(compactMoney(money.savings.nominal, unit))] : []),
    ...assets.map((asset) => asset.title),
    ...(investments?.homeItems ?? []).flatMap((id) => (m.homeItems[id] ? [m.homeItems[id]] : [])),
  ];
  const own = !money.livesWithParents;
  return (
    <section aria-label={v.title} className="panel p-4">
      <h2 className="panel-title mb-2 tone-money"><Icon name="money" className="panel-icon" />{v.title}</h2>
      <ContextHint topic="money" />
      <dl className="money-figures text-sm">
        {own ? <Figure name={m.netWorth} amount={money.netWorth} unit={unit} /> : (
          <div>
            <dt className="money-name">{m.netWorth}</dt>
            <dd>
              <span className="money-figure block"><span aria-hidden="true">—</span><span className="sr-only">{m.noOwnMoney}</span></span>
              <small className="money-note">{m.livesWithParents}</small>
            </dd>
          </div>
        )}
        <Figure
          name={own ? money.householdIncome ? m.householdIncome : m.yearlyIncome : m.householdGroup}
          amount={money.yearlyIncome} unit={unit}
          notes={[
            m.monthly(compactMoney((money.yearlyIncome?.nominal ?? 0) / 12, unit)),
            ...(own ? [] : [m.incomeGroup(Math.min(5, Math.max(1, Math.ceil(money.incomeRank / 20))))]),
          ]}
        />
        {own && debt > 0 && (
          <div>
            <dt className="text-[0.8125rem] text-fg-2">{m.debt}</dt>
            <dd className="font-semibold tone-hardship" title={nominalMoney(debt, unit)}>{compactMoney(debt, unit)}</dd>
          </div>
        )}
        {partner > 0 && (
          <div>
            <dt className="text-[0.8125rem] text-fg-2">{m.partnerIncome}</dt>
            <dd title={nominalMoney(partner, unit)}>
              <span className="font-semibold">{compactMoney(partner, unit)}</span>
              <small className="text-xs text-fg-2"> · {m.monthly(compactMoney(partner / 12, unit))}</small>
            </dd>
          </div>
        )}
        <div>
          <dt className="text-[0.8125rem] text-fg-2">{money.householdIncome ? m.familyStanding : m.rankLabel}</dt>
          <dd className="font-display text-lg font-bold leading-snug">{incomeRankWords(money.incomeRank)}</dd>
        </div>
      </dl>
      {change !== undefined && (
        <div className="mt-4 text-sm">
          <p className="text-[0.8125rem] text-fg-2" title={nominalMoney(change, unit)}>
            {m.lastYear(`${change > 0 ? "+" : change < 0 ? "−" : ""}${compactMoney(Math.abs(change), unit)}`)}
          </p>
          {own && saved !== 0 && (
            <dl className="mt-1 divide-y divide-line">
              <AccountLine name={m.savedFromIncome} amount={saved} unit={unit} />
              {Math.abs(change - saved) >= 0.5 && <AccountLine name={m.otherChange} amount={change - saved} unit={unit} />}
            </dl>
          )}
        </div>
      )}
      <dl className="mt-4 space-y-3 text-sm">
        <div>
          <dt className="text-[0.8125rem] text-fg-2">{m.holdings}</dt>
          <dd>{holdings.length ? holdings.join(", ") : <span className="text-fg-2">{v.noAssets}</span>}</dd>
        </div>
        {investments && (
          <div>
            <dt className="text-[0.8125rem] text-fg-2">{v.transport}</dt>
            <dd>{transport.join(", ") || <span className="text-fg-2">{v.noTransport}</span>}</dd>
          </div>
        )}
      </dl>
      {action && <div className="money-action mt-4 flex">{action}</div>}
      {total > 0 && (
        <div className="mt-4">
          <h3 className="text-[0.8125rem] font-semibold text-fg-2">{m.where}</h3>
          <div className="money-bar mt-2" role="img" aria-label={m.where}>
            {lines.map(({ key, amount }) => (
              <span key={key} style={{ width: `${(100 * amount.nominal) / total}%`, background: BUDGET_COLOURS[key] }} />
            ))}
          </div>
          <ul className="mt-2 flex flex-wrap gap-x-3 gap-y-1 text-xs text-fg-2">
            {lines.map(({ key, name, amount }) => (
              <li key={key} className="flex items-center gap-1" title={`${nominalMoney(amount.nominal, unit)} · ${v.realDollars(moneyNumber(amount.real))}`}>
                <span aria-hidden="true" className="size-2 shrink-0 rounded-sm" style={{ background: BUDGET_COLOURS[key] }} />
                {name} {Math.round((100 * amount.nominal) / total)}%
              </li>
            ))}
          </ul>
        </div>
      )}
      <details className="mt-3 text-xs text-fg-2">
        <summary className="cursor-pointer select-none">{m.howCalculated}</summary>
        <p className="mt-1">{m.howCalculatedBody}</p>
      </details>
    </section>
  );
}

/** The factor from real to nominal money, read from any amount the Money snapshot carries. */
export function nominalFactor(money?: Money): number {
  for (const amount of [money?.netWorth, money?.yearlyIncome, money?.savings]) {
    if (amount && amount.real > 0) return amount.nominal / amount.real;
  }
  return 1;
}

/** The "Cơ nghiệp" card: one compact line per business (its stage, last year's profit, the risk of the year to come)
 *  and the button that opens the manager, where every action lives. */
export function BusinessCard({ businesses, maxStakes, unit, factor, busy, onOpen }: {
  businesses: InvestmentView["businesses"];
  maxStakes: number;
  unit: string;
  factor: number;
  busy: boolean;
  onOpen: () => void;
}) {
  const v = vi.money;
  return (
    <section aria-label={v.business} className="panel p-4 text-sm">
      <h2 className="panel-title mb-2 tone-money"><Icon name="business" className="panel-icon" />{v.business}</h2>
      {businesses.length ? (
        <>
          <p className="mb-2 text-xs text-fg-2">{v.businessStakes(businesses.length, maxStakes)}</p>
          <ul className="divide-y divide-line">
            {businesses.map((business) => (
              <li key={business.id} className="flex items-start justify-between gap-3 py-2 first:pt-0 last:pb-0">
                <span className="min-w-0">
                  <span className="block truncate font-medium">{business.title}</span>
                  <span className="block truncate text-xs text-fg-2">{business.stage}</span>
                </span>
                <span className="shrink-0 text-right text-xs">
                  <span className={`block font-semibold tabular-nums ${business.lastProfit < 0 ? "tone-hardship" : "tone-fortune"}`}
                    title={nominalMoney(business.lastProfit * factor, unit)}>
                    {business.lastProfit >= 0 ? "+" : ""}{compactMoney(business.lastProfit * factor, unit)}
                  </span>
                  <span className="mt-1 block">
                    {business.trouble ? <RiskMark level="high">{vi.biz.troubleShort}</RiskMark> : <RiskChip risk={business.closureRisk} />}
                  </span>
                </span>
              </li>
            ))}
          </ul>
        </>
      ) : <p className="text-fg-2">{v.noBusiness}</p>}
      <button type="button" className="btn btn-outline mt-3 w-full" disabled={busy} onClick={onOpen}>
        <Icon name="business" />{vi.biz.open}
      </button>
    </section>
  );
}

export function AfterlifeMoneyPanel({ wallet, balance, income, action }: {
  wallet: AfterlifeMoney; balance: bigint; income?: AfterlifeIncome; action?: ReactNode;
}) {
  const v = vi.money;
  return (
    <section aria-label={v.afterlifeTitle} className="panel p-4">
      <h2 className="panel-title tone-money"><Icon name="money" className="panel-icon" />{v.afterlifeTitle}</h2>{" "}
      <p className="mt-2"><span className="money-figure whitespace-nowrap" title={moneyNumber(balance)}>{compactNumber(Number(balance))}</span> <span className="text-sm text-fg-2">{wallet.name}</span></p>
      {income && (
        <dl className="mt-2 grid grid-cols-2 gap-x-2 gap-y-1 text-xs">
          <dt className="text-fg-2">{v.offerings}</dt><dd title={moneyNumber(income.offerings)}>{compactNumber(Number(income.offerings))}</dd>
          <dt className="text-fg-2">{v.rolePay}</dt><dd title={moneyNumber(income.role)}>{compactNumber(Number(income.role))}</dd>
          <dt className="text-fg-2">{v.pursuitPay}</dt><dd title={moneyNumber(income.pursuit)}>{compactNumber(Number(income.pursuit))}</dd>
        </dl>
      )}
      {action && <div className="mt-4 flex">{action}</div>}
    </section>
  );
}
