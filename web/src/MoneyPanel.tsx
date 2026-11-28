import type { AfterlifeIncome, AfterlifeMoney, InvestmentView, Money, MoneyAmount } from "./gen/cestlavie/v1/life_pb";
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

function MoneyRow({ name, amount, unit, divideBy = 1 }: {
  name: string; amount?: MoneyAmount; unit: string; divideBy?: number;
}) {
  if (!amount) return null;
  return (
    <div>
      <dt className="text-fg-2">{name}</dt>
      <dd className="font-pixel text-2xl leading-none tabular-nums">
        {nominalMoney(amount.nominal / divideBy, unit)}
        <small className="mt-0.5 block font-sans text-xs text-fg-2">{vi.money.realDollars(moneyNumber(amount.real / divideBy))}</small>
      </dd>
    </div>
  );
}

/** The income percentile within the Territory in plain words. */
function incomeRankWords(rank: number): string {
  const r = play.money.rank;
  return rank >= 90 ? r.top : rank >= 70 ? r.high : rank >= 40 ? r.middle : rank >= 20 ? r.low : r.bottom;
}

export function MoneyPanel({ money, investments }: { money: Money; investments?: InvestmentView }) {
  const v = vi.money;
  const unit = money.currencyUnit || money.currencySymbol;
  const budget = money.budget;
  const assets = investments?.assets ?? [];
  const transport = [...new Set(assets.map((asset) => asset.transport).filter(Boolean))];
  return (
    <section aria-label={v.title} className="play-panel money-panel">
      <h2 className="mb-2 font-semibold tone-money">{v.title}</h2>
      <ContextHint topic="money" />
      <dl className="grid grid-cols-2 gap-3 text-sm">
        <MoneyRow name={v.netWorth} amount={money.netWorth} unit={unit} />
        <MoneyRow name={v.savings} amount={money.savings} unit={unit} />
        <MoneyRow name={v.yearlyIncome} amount={money.yearlyIncome} unit={unit} />
        <MoneyRow name={v.monthlyIncome} amount={money.yearlyIncome} unit={unit} divideBy={12} />
        <div>
          <dt className="text-fg-2">{v.incomeRank}</dt>
          <dd>
            {incomeRankWords(money.incomeRank)}
            <small className="block text-xs text-fg-2">{play.money.above(moneyNumber(money.incomeRank))}</small>
          </dd>
        </div>
        <MoneyRow name={v.lastYearChange} amount={money.lastYearChange} unit={unit} />
        {!!money.debt?.real && <MoneyRow name={v.debt} amount={money.debt} unit={unit} />}
      </dl>
      {money.householdIncome && <p className="mt-2 text-xs text-fg-2">{v.householdIncome}</p>}
      {budget && (
        <div className="mt-3 border-t border-line pt-2">
          <h3 className="text-sm font-medium tone-money">{v.budgetTitle}</h3>
          <dl className="mt-2 space-y-1 text-sm">
            {Object.entries(v.budget).map(([key, name]) => {
              const amount = budget[key as keyof typeof v.budget];
              if (!amount || (key === "debtPayment" && amount.nominal === 0)) return null;
              return (
                <div key={key} className="flex justify-between gap-2">
                  <dt className="min-w-0 text-fg-2">{name}</dt>
                  <dd className="min-w-0 text-right tabular-nums">
                    {nominalMoney(amount.nominal, unit)}
                    <small className="block text-fg-2">{v.realDollars(moneyNumber(amount.real))}</small>
                  </dd>
                </div>
              );
            })}
          </dl>
        </div>
      )}
      {investments && (
        <div className="mt-3 border-t border-line pt-2 text-sm">
          <h3 className="font-medium tone-money">{v.assets}</h3>
          {assets.length ? (
            <ul className="mt-1 space-y-1">
              {assets.map((asset) => <li key={asset.id}>{asset.title}</li>)}
            </ul>
          ) : <p className="text-fg-2">{v.noAssets}</p>}
          <dl className="mt-2">
            <dt className="text-fg-2">{v.transport}</dt>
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
    <section aria-label={v.business} className="play-panel money-panel text-sm">
      <h2 className="mb-2 font-semibold tone-money">{v.business}</h2>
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

export function AfterlifeMoneyPanel({ wallet, balance, income }: {
  wallet: AfterlifeMoney; balance: bigint; income?: AfterlifeIncome;
}) {
  const v = vi.money;
  return (
    <section aria-label={v.afterlifeTitle} className="play-panel money-panel">
      <h2 className="font-semibold tone-money">{v.afterlifeTitle}</h2>{" "}
      <p className="mt-1 font-pixel text-2xl tabular-nums">{moneyNumber(balance)} {wallet.name}</p>
      {income && (
        <dl className="mt-2 grid grid-cols-2 gap-x-2 gap-y-1 text-xs">
          <dt className="text-fg-2">{v.offerings}</dt><dd>{moneyNumber(income.offerings)}</dd>
          <dt className="text-fg-2">{v.rolePay}</dt><dd>{moneyNumber(income.role)}</dd>
          <dt className="text-fg-2">{v.pursuitPay}</dt><dd>{moneyNumber(income.pursuit)}</dd>
        </dl>
      )}
    </section>
  );
}
