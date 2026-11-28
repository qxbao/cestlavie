import type { AfterlifeIncome, AfterlifeMoney, InvestmentView, Money, MoneyAmount } from "./gen/cestlavie/v1/life_pb";
import type { ReactNode } from "react";
import { vi } from "./i18n";
import { ContextHint } from "./ContextHint";
import { play } from "./play/strings";

const numbers = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 2 });

export function moneyNumber(amount: number | bigint): string {
  return numbers.format(amount);
}

export function nominalMoney(amount: number, unit: string): string {
  return unit ? `${moneyNumber(amount)} ${unit}` : moneyNumber(amount);
}

const compact = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 1 });

/** A readable amount: "7,4 triệu đồng", "1,2 tỷ đồng", "224.000 đồng". Below one million the full number shows. */
export function compactMoney(amount: number, unit: string): string {
  const abs = Math.abs(amount);
  let text = moneyNumber(amount);
  if (abs >= 1e9 || Math.round(abs / 1e5) / 10 >= 1000) text = `${compact.format(amount / 1e9)} tỷ`;
  else if (abs >= 1e6) text = `${abs >= 1e8 ? moneyNumber(Math.round(amount / 1e6)) : compact.format(amount / 1e6)} triệu`;
  return unit ? `${text} ${unit}` : text;
}

const BUDGET_COLOURS: Record<string, string> = {
  food: "#c9722b", housing: "#7a8f3a", transport: "#3f7fa6", health: "#b04a4a", other: "#8a7aa8", savings: "#4c9a5a", debtPayment: "#6b6b6b",
};

/** The income rank in words. */
function incomeRankWords(rank: number): string {
  const r = play.money.rank;
  return rank >= 90 ? r.top : rank >= 70 ? r.high : rank >= 40 ? r.middle : rank >= 20 ? r.low : r.bottom;
}

function Figure({ name, amount, unit, divideBy = 1, signed = false, children }: {
  name: string; amount?: MoneyAmount; unit: string; divideBy?: number; signed?: boolean; children?: ReactNode;
}) {
  if (!amount) return null;
  const nominal = amount.nominal / divideBy;
  const tone = signed ? nominal > 0 ? "tone-fortune" : nominal < 0 ? "tone-hardship" : "" : "";
  const text = compactMoney(nominal, unit);
  return (
    <div>
      <dt className="text-[0.8125rem] text-fg-2">{name}</dt>
      <dd>
        <span className={`money-figure block ${tone}`} title={nominalMoney(nominal, unit)}>{signed && nominal > 0 ? "+" : ""}{text}</span>
        <small className="block text-xs text-fg-2">{vi.money.realDollars(moneyNumber(amount.real / divideBy))}</small>
        {children}
      </dd>
    </div>
  );
}

export function MoneyPanel({ money, investments, action }: { money: Money; investments?: InvestmentView; action?: ReactNode }) {
  const v = vi.money;
  const unit = money.currencyUnit || money.currencySymbol;
  const budget = money.budget;
  const assets = investments?.assets ?? [];
  const transport = [...new Set(assets.map((asset) => asset.transport).filter(Boolean))];
  const lines = Object.keys(v.budget).flatMap((key) => {
    const amount = budget?.[key as keyof typeof v.budget];
    return amount && amount.nominal > 0 ? [{ key, name: v.budget[key as keyof typeof v.budget], amount }] : [];
  });
  const total = lines.reduce((sum, line) => sum + line.amount.nominal, 0);
  return (
    <section aria-label={v.title} className="panel p-4">
      <h2 className="panel-title mb-2 tone-money">{v.title}</h2>
      <ContextHint topic="money" />
      <dl className="grid grid-cols-2 gap-3 text-sm">
        <Figure name={v.netWorth} amount={money.netWorth} unit={unit} />
        <Figure name={v.yearlyIncome} amount={money.yearlyIncome} unit={unit}>
          <small className="block text-xs text-fg-2">{play.money.monthly(compactMoney((money.yearlyIncome?.nominal ?? 0) / 12, unit))}</small>
        </Figure>
      </dl>
      <dl className="mt-3 space-y-2 text-sm">
        <div>
          <dt className="text-[0.8125rem] text-fg-2">{v.incomeRank}</dt>
          <dd>{incomeRankWords(money.incomeRank)}
            <small className="block text-xs text-fg-2">{play.money.above(moneyNumber(money.incomeRank))}</small>
          </dd>
        </div>
        {money.householdIncome && <p className="text-xs text-fg-2">{v.householdIncome}</p>}
        <div className="grid grid-cols-2 gap-3">
          <Figure name={v.lastYearChange} amount={money.lastYearChange} unit={unit} signed />
          <Figure name={v.savings} amount={money.savings} unit={unit} />
          {!!money.debt?.real && <Figure name={v.debt} amount={money.debt} unit={unit} />}
        </div>
        {investments && (
          <>
            <div>
              <dt className="text-[0.8125rem] text-fg-2">{v.assets}</dt>
              <dd>{assets.length ? assets.map((asset) => asset.title).join(", ") : <span className="text-fg-2">{v.noAssets}</span>}</dd>
            </div>
            <div>
              <dt className="text-[0.8125rem] text-fg-2">{v.transport}</dt>
              <dd>{transport.join(", ") || <span className="text-fg-2">{v.noTransport}</span>}</dd>
            </div>
          </>
        )}
      </dl>
      {action && <div className="mt-3 flex">{action}</div>}
      {total > 0 && (
        <div className="mt-3 border-t border-line pt-3">
          <h3 className="text-[0.8125rem] text-fg-2">{play.money.where}</h3>
          <div className="money-bar mt-2" role="img" aria-label={play.money.where}>
            {lines.map(({ key, name, amount }) => (
              <span key={key} title={`${name}: ${compactMoney(amount.nominal, unit)}`}
                style={{ width: `${(100 * amount.nominal) / total}%`, background: BUDGET_COLOURS[key] }} />
            ))}
          </div>
          <ul className="mt-2 space-y-0.5 text-xs">
            {lines.map(({ key, name, amount }) => (
              <li key={key} className="flex items-center gap-2">
                <span aria-hidden="true" className="size-2 shrink-0 rounded-full" style={{ background: BUDGET_COLOURS[key] }} />
                <span className="min-w-0 flex-1 text-fg-2">{name}</span>
                <span className="tabular-nums" title={`${nominalMoney(amount.nominal, unit)} · ${v.realDollars(moneyNumber(amount.real))}`}>{compactMoney(amount.nominal, unit)}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}

export function BusinessPanel({ businesses }: { businesses: InvestmentView["businesses"] }) {
  const v = vi.money;
  return (
    <section aria-label={v.business} className="panel p-4 text-sm">
      <h2 className="panel-title mb-3 tone-money">{v.business}</h2>
      {businesses.length ? (
        <ul className="divide-y divide-line">
          {businesses.map((business) => (
            <li key={business.id} className="py-2 first:pt-0 last:pb-0">
              <h3 className="font-medium">{business.title}</h3>
              {business.dark && <p className="text-xs tone-money">{v.darkBusiness}</p>}
              <dl className="mt-1 grid grid-cols-2 gap-x-2 gap-y-1 text-xs">
                <dt className="text-fg-2">{v.businessSize}</dt>
                <dd>{moneyNumber(business.size)}</dd>
                <dt className="text-fg-2">{v.businessValue}</dt>
                <dd>{v.realDollars(moneyNumber(business.value))}</dd>
                <dt className="text-fg-2">{v.businessProfit}</dt>
                <dd>{v.realDollars(moneyNumber(business.lastProfit))}</dd>
              </dl>
            </li>
          ))}
        </ul>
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
      <h2 className="panel-title tone-money">{v.afterlifeTitle}</h2>{" "}
      <p className="mt-2"><span className="money-figure whitespace-nowrap">{moneyNumber(balance)}</span> <span className="text-sm text-fg-2">{wallet.name}</span></p>
      {income && (
        <dl className="mt-2 grid grid-cols-2 gap-x-2 gap-y-1 text-xs">
          <dt className="text-fg-2">{v.offerings}</dt><dd>{moneyNumber(income.offerings)}</dd>
          <dt className="text-fg-2">{v.rolePay}</dt><dd>{moneyNumber(income.role)}</dd>
          <dt className="text-fg-2">{v.pursuitPay}</dt><dd>{moneyNumber(income.pursuit)}</dd>
        </dl>
      )}
      {action && <div className="mt-4 flex">{action}</div>}
    </section>
  );
}
