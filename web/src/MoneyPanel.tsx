import type { AfterlifeIncome, AfterlifeMoney, InvestmentView, Money, MoneyAmount } from "./gen/cestlavie/v1/life_pb";
import { vi } from "./i18n";
import { ContextHint } from "./ContextHint";

const numbers = new Intl.NumberFormat("vi-VN", { maximumFractionDigits: 2 });

export function moneyNumber(amount: number | bigint): string {
  return numbers.format(amount);
}

export function nominalMoney(amount: number, unit: string): string {
  return unit ? `${moneyNumber(amount)} ${unit}` : moneyNumber(amount);
}

function MoneyRow({ name, amount, unit, divideBy = 1 }: {
  name: string; amount?: MoneyAmount; unit: string; divideBy?: number;
}) {
  if (!amount) return null;
  return (
    <div>
      <dt className="text-page-muted">{name}</dt>
      <dd className="tabular-nums">
        {nominalMoney(amount.nominal / divideBy, unit)}
        <small className="block text-page-muted">{vi.money.realDollars(moneyNumber(amount.real / divideBy))}</small>
      </dd>
    </div>
  );
}

export function MoneyPanel({ money, investments }: { money: Money; investments?: InvestmentView }) {
  const v = vi.money;
  const unit = money.currencyUnit || money.currencySymbol;
  const budget = money.budget;
  const assets = investments?.assets ?? [];
  const transport = [...new Set(assets.map((asset) => asset.transport).filter(Boolean))];
  return (
    <section aria-label={v.title} className="money-sheet min-w-0 rounded border p-3 wrap-anywhere">
      <h2 className="mb-2 font-semibold text-page-amber">{v.title}</h2>
      <ContextHint topic="money" />
      <dl className="grid grid-cols-2 gap-3 text-sm">
        <MoneyRow name={v.netWorth} amount={money.netWorth} unit={unit} />
        <MoneyRow name={v.savings} amount={money.savings} unit={unit} />
        <MoneyRow name={v.yearlyIncome} amount={money.yearlyIncome} unit={unit} />
        <MoneyRow name={v.monthlyIncome} amount={money.yearlyIncome} unit={unit} divideBy={12} />
        <div>
          <dt className="text-page-muted">{v.incomeRank}</dt>
          <dd>{v.incomePercentile(moneyNumber(money.incomeRank))}</dd>
        </div>
        <MoneyRow name={v.lastYearChange} amount={money.lastYearChange} unit={unit} />
        {!!money.debt?.real && <MoneyRow name={v.debt} amount={money.debt} unit={unit} />}
      </dl>
      {money.householdIncome && <p className="mt-2 text-xs text-page-muted">{v.householdIncome}</p>}
      {budget && (
        <div className="mt-3 border-t border-page-amber-border/70 pt-2">
          <h3 className="text-sm font-medium text-page-amber">{v.budgetTitle}</h3>
          <dl className="mt-2 space-y-1 text-sm">
            {Object.entries(v.budget).map(([key, name]) => {
              const amount = budget[key as keyof typeof v.budget];
              if (!amount || (key === "debtPayment" && amount.nominal === 0)) return null;
              return (
                <div key={key} className="flex justify-between gap-2">
                  <dt className="min-w-0 text-page-muted">{name}</dt>
                  <dd className="min-w-0 text-right tabular-nums">
                    {nominalMoney(amount.nominal, unit)}
                    <small className="block text-page-muted">{v.realDollars(moneyNumber(amount.real))}</small>
                  </dd>
                </div>
              );
            })}
          </dl>
        </div>
      )}
      {investments && (
        <div className="mt-3 border-t border-page-amber-border/70 pt-2 text-sm">
          <h3 className="font-medium text-page-amber">{v.assets}</h3>
          {assets.length ? (
            <ul className="mt-1 space-y-1">
              {assets.map((asset) => <li key={asset.id}>{asset.title}</li>)}
            </ul>
          ) : <p className="text-page-muted">{v.noAssets}</p>}
          <dl className="mt-2">
            <dt className="text-page-muted">{v.transport}</dt>
            <dd>{transport.join(", ") || v.noTransport}</dd>
          </dl>
        </div>
      )}
    </section>
  );
}

export function BusinessPanel({ businesses }: { businesses: InvestmentView["businesses"] }) {
  const v = vi.money;
  return (
    <section aria-label={v.business} className="money-sheet min-w-0 rounded border p-3 text-sm wrap-anywhere">
      <h2 className="mb-2 font-semibold text-page-amber">{v.business}</h2>
      {businesses.length ? (
        <ul className="divide-y divide-amber-900/70">
          {businesses.map((business) => (
            <li key={business.id} className="py-2 first:pt-0 last:pb-0">
              <h3 className="font-medium">{business.title}</h3>
              {business.dark && <p className="text-xs text-page-amber">{v.darkBusiness}</p>}
              <dl className="mt-1 grid grid-cols-2 gap-x-2 gap-y-1 text-xs">
                <dt className="text-page-muted">{v.businessSize}</dt>
                <dd>{moneyNumber(business.size)}</dd>
                <dt className="text-page-muted">{v.businessValue}</dt>
                <dd>{v.realDollars(moneyNumber(business.value))}</dd>
                <dt className="text-page-muted">{v.businessProfit}</dt>
                <dd>{v.realDollars(moneyNumber(business.lastProfit))}</dd>
              </dl>
            </li>
          ))}
        </ul>
      ) : <p className="text-page-muted">{v.noBusiness}</p>}
    </section>
  );
}

export function AfterlifeMoneyPanel({ wallet, balance, income }: {
  wallet: AfterlifeMoney; balance: bigint; income?: AfterlifeIncome;
}) {
  const v = vi.money;
  return (
    <section aria-label={v.afterlifeTitle} className="money-sheet min-w-0 rounded border p-3 wrap-anywhere">
      <h2 className="font-semibold text-page-amber">{v.afterlifeTitle}</h2>{" "}
      <p className="mt-1 tabular-nums">{moneyNumber(balance)} {wallet.name}</p>
      {income && (
        <dl className="mt-2 grid grid-cols-2 gap-x-2 gap-y-1 text-xs">
          <dt className="text-page-muted">{v.offerings}</dt><dd>{moneyNumber(income.offerings)}</dd>
          <dt className="text-page-muted">{v.rolePay}</dt><dd>{moneyNumber(income.role)}</dd>
          <dt className="text-page-muted">{v.pursuitPay}</dt><dd>{moneyNumber(income.pursuit)}</dd>
        </dl>
      )}
    </section>
  );
}
