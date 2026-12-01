import { RiskMark } from "./ui/RiskMark";
import { useEffect, useRef, useState } from "react";
import type { BusinessAction, BusinessHolding, Entry, SpendOption } from "./gen/cestlavie/v1/life_pb";
import { vi } from "./i18n";
import { compactMoney, nominalMoney } from "./money";
import "./play/decision.css";
import "./business.css";
import { Notice } from "./ui/Notice";
import { Icon } from "./ui/icons";

/** A sale, a closure or a handover cannot be undone: the first press asks, the second does it. */
const risky = (verb: string) => verb === "sell" || verb === "close" || verb.startsWith("heir");

/** The groups of the manager's actions, in the order a player thinks of them. */
const GROUPS: { key: keyof typeof vi.biz.groups; verbs: (verb: string) => boolean }[] = [
  { key: "grow", verbs: (verb) => verb === "expand" || verb === "shrink" },
  { key: "run", verbs: (verb) => verb === "manage" || verb === "borrow" },
  { key: "handover", verbs: (verb) => verb.startsWith("heir") },
  { key: "end", verbs: (verb) => verb === "sell" || verb === "close" },
];

/** The level of a closure risk: what the meter's colour and word say. */
export function riskLevel(risk: number): "low" | "medium" | "high" {
  return risk >= 0.15 ? "high" : risk >= 0.06 ? "medium" : "low";
}

export function RiskChip({ risk }: { risk: number }) {
  const level = riskLevel(risk);
  return <RiskMark level={level}>{`${vi.biz.riskLevel[level]} ${Math.round(risk * 100)}%`}</RiskMark>;
}

/** The owner's profit of the last years as bars around a zero line, gains above and losses below. */
function ProfitBars({ profits, factor, unit }: { profits: readonly number[]; factor: number; unit: string }) {
  if (profits.length < 2) return null;
  const top = Math.max(...profits.map(Math.abs), 1e-9);
  return (
    <figure className="biz-profits">
      <figcaption className="text-xs text-fg-2">{vi.biz.profitsTitle(profits.length)}</figcaption>
      <div className="biz-profit-bars">
        {profits.map((p, i) => (
          <span key={i} className="biz-profit-slot" title={nominalMoney(p * factor, unit)}>
            <span className="biz-profit-bar" data-loss={p < 0} style={{ height: `${Math.max(3, (50 * Math.abs(p)) / top)}%` }} />
          </span>
        ))}
      </div>
    </figure>
  );
}

function ActionRow({ action, unit, busy, asking, onPress }: {
  action: BusinessAction; unit: string; busy: boolean; asking: boolean; onPress: () => void;
}) {
  const amount = action.amount?.nominal ? compactMoney(action.amount.nominal, unit) : "";
  const verb = action.verb.startsWith("heir") ? "heir" : action.verb;
  const help = vi.biz.help[verb as keyof typeof vi.biz.help] ?? "";
  return (
    <li>
      <button
        type="button"
        disabled={busy || !action.enabled}
        data-locked={!action.enabled}
        data-danger={risky(action.verb)}
        onClick={onPress}
        className="spend-option biz-action"
      >
        <span className="biz-action-head">
          <span className="font-semibold">{action.title}</span>
          {amount && (
            <span className={`whitespace-nowrap font-semibold tabular-nums ${action.gain ? "tone-fortune" : ""}`} title={action.amount ? nominalMoney(action.amount.nominal, unit) : undefined}>
              {action.gain ? "+" : "−"}{amount}
            </span>
          )}
        </span>
        <span className="block text-xs text-fg-2">{help}</span>
        {!action.enabled && action.reason && <span className="biz-action-why">{action.reason}</span>}
        {asking && <span className="block text-sm font-semibold text-son">{vi.money.businessConfirm}</span>}
      </button>
    </li>
  );
}

function Detail({ business, unit, factor, busy, asking, onPress }: {
  business: BusinessHolding; unit: string; factor: number; busy: boolean; asking: string; onPress: (action: BusinessAction) => void;
}) {
  const v = vi.money;
  const b = vi.biz;
  const money = (real: number) => <span title={nominalMoney(real * factor, unit)}>{compactMoney(real * factor, unit)}</span>;
  const actions = business.actions ?? [];
  const level = riskLevel(business.closureRisk);
  return (
    <div className="space-y-4">
      <header>
        <h3 className="decision-title text-xl">{business.title}</h3>
        <p className="text-sm text-fg-2">{business.stage}</p>
        <div className="mt-2 flex flex-wrap gap-2 text-xs">
          {business.venture && <span className="biz-tag tone-fortune">{b.tags.venture}</span>}
          {business.dark && <span className="biz-tag text-son">{b.tags.dark}</span>}
          {business.managed && <span className="biz-tag">{b.tags.managed}</span>}
          {business.pledged > 0 && <span className="biz-tag">{b.tags.pledged}</span>}
          {business.tone && <span className={`biz-tag ${business.tone === "good" ? "tone-fortune" : "tone-hardship"}`}>{business.tone === "good" ? v.businessGood : v.businessHard}</span>}
        </div>
      </header>
      {business.trouble && <p className="biz-warning">{v.businessTrouble}</p>}
      {business.dark && <p className="text-xs text-fg-2">{v.darkBusiness}</p>}
      <dl className="biz-figures">
        <div><dt>{v.businessProfit}</dt><dd className={business.lastProfit < 0 ? "tone-hardship" : ""}>{money(business.lastProfit)}</dd></div>
        <div><dt>{v.businessValue}</dt><dd>{money(business.value)}</dd></div>
        <div><dt>{v.businessStaff}</dt><dd>{v.businessStaffCount(business.staff)}</dd></div>
        <div><dt>{v.businessYears}</dt><dd>{v.businessYearsCount(business.years)}</dd></div>
        {business.ownerShare > 0 && business.ownerShare < 1 && (
          <>
            <div><dt>{v.businessShare}</dt><dd>{v.businessSharePercent(business.ownerShare)}</dd></div>
            <div><dt>{v.businessValuation}</dt><dd>{money(business.valuation)}</dd></div>
          </>
        )}
        {business.fund > 0 && <div><dt>{v.businessFund}</dt><dd>{money(business.fund)}</dd></div>}
      </dl>
      <ProfitBars profits={business.profits ?? []} factor={factor} unit={unit} />
      <section aria-label={b.riskTitle} className="biz-risk" data-level={level}>
        <div className="flex items-baseline justify-between gap-2">
          <h4 className="text-xs font-semibold text-fg-2">{b.riskTitle}</h4>
          <RiskChip risk={business.closureRisk} />
        </div>
        <div className="biz-risk-meter" aria-hidden="true"><span style={{ width: `${Math.min(100, (100 * business.closureRisk) / 0.3)}%` }} /></div>
        <p className="mt-1 text-xs text-fg-2">{business.trouble ? b.riskTrouble : b.riskText}</p>
      </section>
      {GROUPS.map((group) => {
        const rows = actions.filter((action) => group.verbs(action.verb));
        if (!rows.length) return null;
        return (
          <section key={group.key} aria-label={b.groups[group.key]} className="space-y-2">
            <h4 className="text-[0.8125rem] font-semibold text-fg-2">{b.groups[group.key]}</h4>
            <ul className={`grid gap-2 ${rows.length > 1 ? "sm:grid-cols-2" : ""}`}>
              {rows.map((action) => (
                <ActionRow key={action.choiceId} action={action} unit={unit} busy={busy} asking={asking === action.choiceId} onPress={() => onPress(action)} />
              ))}
            </ul>
          </section>
        );
      })}
    </div>
  );
}

/** "Quản lý cơ nghiệp": every business at a glance on the left (a row of tabs on a phone), the chosen one in full on
 *  the right with its profits, its risk and its actions in groups; the plan row to look for a new one at the foot. */
export function BusinessDialog({ businesses, maxStakes, unit, factor, saved, explore, outcome, busy, error, onAction, onClose }: {
  businesses: readonly BusinessHolding[];
  maxStakes: number;
  unit: string;
  /** Real to nominal money. */
  factor: number;
  /** The money in hand, nominal. */
  saved: number;
  /** The plan row "Tìm hiểu việc khởi nghiệp", when the Life may use it. */
  explore?: SpendOption;
  outcome: readonly Entry[];
  busy: boolean;
  error?: boolean;
  onAction: (choiceId: string) => void;
  onClose: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const [picked, setPicked] = useState(businesses[0]?.id ?? "");
  const [asking, setAsking] = useState("");
  const b = vi.biz;
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (!dialog.showModal) {
      dialog.dataset.inline = "true";
      dialog.open = true;
      return;
    }
    dialog.showModal();
    // The sheet takes the focus itself: no ring lights up on its close button when it opens by pointer.
    dialog.focus();
    return () => dialog.close();
  }, []);
  useEffect(() => {
    if (!asking) return;
    const timer = setTimeout(() => setAsking(""), 6_000);
    return () => clearTimeout(timer);
  }, [asking]);
  // A business sold or closed leaves the list: the next one is shown.
  const current = businesses.find((business) => business.id === picked) ?? businesses[0];
  const press = (action: BusinessAction) => {
    if (risky(action.verb) && asking !== action.choiceId) {
      setAsking(action.choiceId);
      return;
    }
    setAsking("");
    onAction(action.choiceId);
  };
  const totalValue = businesses.reduce((sum, business) => sum + business.value, 0);
  const totalProfit = businesses.reduce((sum, business) => sum + business.lastProfit, 0);
  const exploreLocked = explore ? explore.locked || (explore.taken ? vi.work.searched : "") : "";
  return (
    <dialog
      ref={ref}
      tabIndex={-1}
      aria-label={b.title}
      aria-modal="true"
      className="spend-dialog biz-dialog modal-card panel m-auto break-words"
      data-busy={busy}
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <header className="spend-header">
        <p className="decision-kicker inline-flex items-center gap-2 font-semibold text-accent"><Icon name="business" />{b.title}</p>
        <button type="button" onClick={onClose} className="btn btn-ghost dialog-close" aria-label={vi.money.close} title={vi.money.close}><Icon name="close" /></button>
      </header>
      <div className="spend-body">
        <dl className="biz-summary">
          <div><dt>{b.summary.value}</dt><dd>{compactMoney(totalValue * factor, unit)}</dd></div>
          <div><dt>{b.summary.profit}</dt><dd className={totalProfit < 0 ? "tone-hardship" : ""}>{compactMoney(totalProfit * factor, unit)}</dd></div>
          <div><dt>{b.summary.saved}</dt><dd>{compactMoney(saved, unit)}</dd></div>
          <div><dt>{b.summary.stakes}</dt><dd>{businesses.length}/{maxStakes}</dd></div>
        </dl>
        {error && <div className="mt-3"><Notice>{vi.money.spendError}</Notice></div>}
        {outcome.length > 0 && (
          <div role="status" className="mt-3 space-y-1 rounded-xl bg-la/15 p-3 text-sm">
            {outcome.map((entry, i) => <p key={i}>{entry.text}</p>)}
          </div>
        )}
        {businesses.length > 0 && current ? (
          <div className="biz-layout mt-4">
            <div role="tablist" aria-label={b.listLabel} className="biz-list">
              {businesses.map((business) => (
                <button
                  key={business.id}
                  type="button"
                  role="tab"
                  aria-selected={business.id === current.id}
                  onClick={() => { setPicked(business.id); setAsking(""); }}
                  className="biz-tab"
                >
                  <span className="block truncate font-semibold">{business.title}</span>
                  <span className="block truncate text-xs text-fg-2">{business.stage}</span>
                  <span className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-xs">
                    <span className={`tabular-nums ${business.lastProfit < 0 ? "tone-hardship" : "tone-fortune"}`}>
                      {business.lastProfit >= 0 ? "+" : ""}{compactMoney(business.lastProfit * factor, unit)}
                    </span>
                    {business.trouble ? <RiskMark level="high">{b.troubleShort}</RiskMark> : <RiskChip risk={business.closureRisk} />}
                  </span>
                </button>
              ))}
            </div>
            <div role="tabpanel" className="min-w-0">
              <Detail business={current} unit={unit} factor={factor} busy={busy} asking={asking} onPress={press} />
            </div>
          </div>
        ) : <p className="mt-4 text-sm text-fg-2">{b.empty}</p>}
        {explore && (
          <section className="mt-6 border-t border-line pt-4">
            <button
              type="button"
              disabled={busy || Boolean(exploreLocked)}
              data-locked={Boolean(exploreLocked)}
              data-plan="true"
              onClick={() => onAction(explore.choiceId)}
              className="spend-row spend-option"
            >
              <span className="min-w-0 space-y-1">
                <span className="block font-semibold">{explore.title}</span>
                <span className="block text-xs text-fg-2">{exploreLocked || explore.hint}</span>
              </span>
              <span className="shrink-0 font-semibold">{vi.money.free}</span>
            </button>
          </section>
        )}
      </div>
    </dialog>
  );
}
