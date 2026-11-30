import type { AfterlifeIncome, AfterlifeMoney, InvestmentView, Money, MoneyAmount } from "./gen/cestlavie/v1/life_pb";
import { useState, type ReactNode } from "react";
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

function Figure({ name, amount, unit, children }: { name: string; amount?: MoneyAmount; unit: string; children?: ReactNode }) {
  if (!amount) return null;
  return (
    <div>
      <dt className="text-[0.8125rem] text-fg-2">{name}</dt>
      <dd>
        <span className="money-figure block" title={nominalMoney(amount.nominal, unit)}>{compactMoney(amount.nominal, unit)}</span>
        <small className="block text-xs text-fg-2">{vi.money.realDollars(compactNumber(amount.real))}{children}</small>
      </dd>
    </div>
  );
}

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
  // What the year spent: the budget without what was left over (savings) and without debt repayment.
  const spent = lines.reduce((sum, line) => (line.key === "savings" || line.key === "debtPayment" ? sum : sum + line.amount.nominal), 0);
  const change = money.lastYearChange?.nominal;
  const holdings = [
    ...(money.savings && money.savings.nominal > 0 ? [m.savingsItem(compactMoney(money.savings.nominal, unit))] : []),
    ...(money.debt && money.debt.nominal > 0 ? [m.debtItem(compactMoney(money.debt.nominal, unit))] : []),
    ...assets.map((asset) => asset.title),
    ...(investments?.homeItems ?? []).flatMap((id) => (m.homeItems[id] ? [m.homeItems[id]] : [])),
  ];
  return (
    <section aria-label={v.title} className="panel p-4">
      <h2 className="panel-title mb-2 tone-money"><Icon name="money" className="panel-icon" />{v.title}</h2>
      <ContextHint topic="money" />
      <dl className="grid grid-cols-2 gap-3 text-sm">
        {money.livesWithParents ? (
          <div>
            <dt className="text-[0.8125rem] text-fg-2">{m.netWorth}</dt>
            <dd>
              <span className="money-figure block"><span aria-hidden="true">—</span><span className="sr-only">{m.noOwnMoney}</span></span>
              <small className="block text-xs text-fg-2">{m.livesWithParents}</small>
            </dd>
          </div>
        ) : <Figure name={m.netWorth} amount={money.netWorth} unit={unit} />}
        <Figure
          name={money.livesWithParents ? m.householdGroup(Math.min(5, Math.max(1, Math.ceil(money.incomeRank / 20)))) : money.householdIncome ? m.householdIncome : m.yearlyIncome}
          amount={money.yearlyIncome} unit={unit}
        >
          {` · ${m.monthly(compactMoney((money.yearlyIncome?.nominal ?? 0) / 12, unit))}`}
          {(money.partnerIncome?.nominal ?? 0) > 0 && ` · ${m.partnerShare(compactMoney(money.partnerIncome?.nominal ?? 0, unit))}`}
        </Figure>
      </dl>
      <dl className="mt-3 space-y-2 text-sm">
        <div>
          <dt className="text-[0.8125rem] text-fg-2">{money.householdIncome ? m.familyStanding : m.rankLabel}</dt>
          <dd className="font-display font-bold">{incomeRankWords(money.incomeRank)}</dd>
        </div>
        {change !== undefined && (
          <p className="text-xs text-fg-2" title={nominalMoney(change, unit)}>
            {!money.livesWithParents && spent > 0
              ? m.yearSummary(compactMoney(money.yearlyIncome?.nominal ?? 0, unit), compactMoney(spent, unit),
                `${change > 0 ? "+" : ""}${compactMoney(change, unit)}`)
              : m.lastYear(`${change > 0 ? "+" : ""}${compactMoney(change, unit)}`)}
          </p>
        )}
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
      {action && <div className="mt-3 flex">{action}</div>}
      {total > 0 && (
        <div className="mt-3">
          <h3 className="text-xs text-fg-2">{m.where}</h3>
          <div className="money-bar mt-2" role="img" aria-label={m.where}>
            {lines.map(({ key, amount }) => (
              <span key={key} style={{ width: `${(100 * amount.nominal) / total}%`, background: BUDGET_COLOURS[key] }} />
            ))}
          </div>
          <ul className="mt-2 flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-fg-2">
            {lines.map(({ key, name, amount }) => (
              <li key={key} className="flex items-center gap-1" title={`${nominalMoney(amount.nominal, unit)} · ${v.realDollars(moneyNumber(amount.real))}`}>
                <span aria-hidden="true" className="size-2 shrink-0 rounded-full" style={{ background: BUDGET_COLOURS[key] }} />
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

/** The "Cơ nghiệp" card: each business with its size, staff and last year's profit, and what can be done with it. */
export function BusinessCard({ businesses, maxStakes, unit, factor, busy, onAction }: {
  businesses: InvestmentView["businesses"];
  maxStakes: number;
  unit: string;
  factor: number;
  busy: boolean;
  onAction: (choiceId: string) => void;
}) {
  const v = vi.money;
  // A sale, a closure or a handover cannot be undone: the first press asks, the second does it.
  const [confirm, setConfirm] = useState("");
  const risky = (verb: string) => verb === "sell" || verb === "close" || verb.startsWith("heir");
  return (
    <section aria-label={v.business} className="panel p-4 text-sm">
      <h2 className="panel-title mb-3 tone-money"><Icon name="business" className="panel-icon" />{v.business}</h2>
      {businesses.length ? (
        <>
          <p className="mb-2 text-xs text-fg-2">{v.businessStakes(businesses.length, maxStakes)}</p>
          <ul className="divide-y divide-line">
            {businesses.map((business) => (
              <li key={business.id} className="py-2 first:pt-0 last:pb-0">
                <h3 className="font-medium">{business.title}</h3>
                <p className="text-xs text-fg-2">{business.stage}</p>
                {business.dark && <p className="text-xs tone-money">{v.darkBusiness}</p>}
                {business.venture && <p className="text-xs tone-fortune">{v.businessVenture}</p>}
                {business.managed && <p className="text-xs text-fg-2">{v.businessManaged}</p>}
                {business.trouble && <p className="text-xs font-semibold tone-hardship">{v.businessTrouble}</p>}
                {business.tone && (
                  <p className={`text-xs ${business.tone === "good" ? "tone-fortune" : "tone-hardship"}`}>
                    {business.tone === "good" ? v.businessGood : v.businessHard}
                  </p>
                )}
                <dl className="mt-1 grid grid-cols-2 gap-x-2 gap-y-1 text-xs">
                  <dt className="text-fg-2">{v.businessStaff}</dt>
                  <dd>{v.businessStaffCount(business.staff)}</dd>
                  <dt className="text-fg-2">{v.businessYears}</dt>
                  <dd>{v.businessYearsCount(business.years)}</dd>
                  <dt className="text-fg-2">{v.businessValue}</dt>
                  <dd title={nominalMoney(business.value * factor, unit)}>{compactMoney(business.value * factor, unit)}</dd>
                  {business.ownerShare > 0 && business.ownerShare < 1 && (
                    <>
                      <dt className="text-fg-2">{v.businessShare}</dt>
                      <dd>{v.businessSharePercent(business.ownerShare)}</dd>
                      <dt className="text-fg-2">{v.businessValuation}</dt>
                      <dd title={nominalMoney(business.valuation * factor, unit)}>{compactMoney(business.valuation * factor, unit)}</dd>
                    </>
                  )}
                  {business.fund > 0 && (
                    <>
                      <dt className="text-fg-2">{v.businessFund}</dt>
                      <dd title={nominalMoney(business.fund * factor, unit)}>{compactMoney(business.fund * factor, unit)}</dd>
                    </>
                  )}
                  <dt className="text-fg-2">{v.businessProfit}</dt>
                  <dd title={nominalMoney(business.lastProfit * factor, unit)}>{compactMoney(business.lastProfit * factor, unit)}</dd>
                </dl>
                {business.pledged > 0 && <p className="mt-1 text-xs text-fg-2">{v.businessPledged}</p>}
                {(business.actions ?? []).length > 0 && (
                  <details className="mt-2" open>
                    <summary className="cursor-pointer select-none text-xs text-fg-2">{v.businessActions}</summary>
                    <div className="mt-2 flex flex-wrap gap-2">
                      {(business.actions ?? []).map((action) => {
                        const amount = action.amount?.nominal ? compactMoney(action.amount.nominal, unit) : "";
                        const asking = confirm === action.choiceId;
                        return (
                          <button
                            key={action.choiceId}
                            type="button"
                            disabled={busy || !action.enabled}
                            className="spend-pill"
                            title={asking ? v.businessConfirm : action.reason || undefined}
                            onClick={() => {
                              if (risky(action.verb) && !asking) {
                                setConfirm(action.choiceId);
                                return;
                              }
                              setConfirm("");
                              onAction(action.choiceId);
                            }}
                          >
                            {asking ? v.businessConfirm : action.title}
                            {!asking && amount && <> <b className="font-mono tabular-nums">{action.gain ? "+" : "−"}{amount}</b></>}
                          </button>
                        );
                      })}
                    </div>
                    {(business.actions ?? []).filter((action) => !action.enabled && action.reason).map((action) => (
                      <p key={action.choiceId} className="mt-1 text-xs text-fg-2">{action.title}: {action.reason}</p>
                    ))}
                  </details>
                )}
              </li>
            ))}
          </ul>
        </>
      ) : <p className="text-fg-2">{v.noBusiness}</p>}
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
