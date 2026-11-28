import { useEffect, useId, useRef, type ReactNode } from "react";
import type { AfterlifeSpendOption, Entry, SpendOption } from "./gen/cestlavie/v1/life_pb";
import { vi } from "./i18n";
import { compactMoney, moneyNumber, nominalMoney } from "./money";
import { ContextHint } from "./ContextHint";
import { decisionStrings } from "./play/decisionStrings";
import { effectHint } from "./play/effects";
import "./play/decision.css";

export function SpendDialog({ children, unit, options, outcome, busy, error, onSpend, onClose }: {
  children?: ReactNode;
  unit: string;
  options: readonly (SpendOption | AfterlifeSpendOption)[];
  outcome: readonly Entry[];
  busy: boolean;
  error?: boolean;
  onSpend: (choiceId: string) => void;
  onClose: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const titleId = useId();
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

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      aria-modal="true"
      className="spend-dialog modal-card panel m-auto wrap-anywhere"
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <header className="mb-4 flex items-center justify-between gap-3">
        <h2 id={titleId} className="decision-title text-accent">{vi.money.spend}</h2>
        <button type="button" autoFocus onClick={onClose} className="btn btn-ghost">
          {vi.money.close}
        </button>
      </header>
      <ContextHint topic="spend" />
      {error && <p role="alert" className="mb-3 text-sm text-son">{vi.money.spendError}</p>}
      {outcome.length > 0 && (
        <div role="status" className="mb-3 space-y-1 rounded-xl bg-la/15 p-3 text-sm">
          {outcome.map((entry, i) => <p key={i}>{entry.text}</p>)}
        </div>
      )}
      {children ?? (options.length ? (
        <ul className="space-y-2">
          {options.map((option) => {
            const kind = vi.money.actions[option.kind as keyof typeof vi.money.actions];
            const riskId = "risk" in option ? option.risk : undefined;
            const risk = riskId ? vi.risk[riskId as keyof typeof vi.risk] : undefined;
            const hint = "effects" in option ? effectHint(option.effects) : "";
            const dark = "dark" in option && option.dark;
            const exactPrice = typeof option.price === "bigint"
              ? `${moneyNumber(option.price)} ${unit}`
              : option.price && nominalMoney(option.price.nominal, unit);
            const price = typeof option.price === "bigint"
              ? compactMoney(Number(option.price), unit)
              : option.price && compactMoney(option.price.nominal, unit);
            return (
              <li key={option.choiceId}>
                <button
                  type="button"
                  disabled={busy || !option.affordable}
                  data-dark={dark}
                  onClick={() => onSpend(option.choiceId)}
                  className="spend-option flex w-full min-w-0 flex-wrap justify-between gap-x-4 gap-y-1"
                >
                  <span className="min-w-0 font-medium">{option.title}</span>
                  {price && <span title={exactPrice || undefined} className="min-w-0 font-pixel text-2xl tabular-nums text-accent">{price}</span>}
                  {hint && <span className="w-full text-sm text-fg-2">{hint}</span>}
                  <span className="flex w-full flex-wrap items-center gap-x-3 text-xs text-fg-2">
                    {kind && <span>{kind}</span>}
                    {risk && <span className="risk-chip !ml-0" data-risk={riskId}>{risk}</span>}
                    {dark && <span className="font-medium text-son">{decisionStrings.dark}</span>}
                    {typeof option.price === "object" && <span>{vi.money.realDollars(moneyNumber(option.price.real))}</span>}
                    {!option.affordable && <span className="font-medium text-son">{vi.money.unaffordable}</span>}
                  </span>
                </button>
              </li>
            );
          })}
        </ul>
      ) : <p className="text-sm text-fg-2">{vi.money.noOptions}</p>)}
    </dialog>
  );
}
