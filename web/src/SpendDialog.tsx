import { useEffect, useId, useRef, type ReactNode } from "react";
import type { AfterlifeSpendOption, Entry, SpendOption } from "./gen/cestlavie/v1/life_pb";
import { vi } from "./i18n";
import { moneyNumber, nominalMoney } from "./MoneyPanel";
import { ContextHint } from "./ContextHint";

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
      className="money-sheet m-auto max-h-[calc(100dvh_-_2rem)] w-[calc(100%_-_2rem)] max-w-xl overflow-y-auto rounded border p-4 text-page-ink wrap-anywhere backdrop:bg-black/75"
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <header className="mb-4 flex items-center justify-between gap-3">
        <h2 id={titleId} className="text-lg font-semibold text-page-amber">{vi.money.spend}</h2>
        <button type="button" autoFocus onClick={onClose} className="rounded border border-page-border px-3 py-1">
          {vi.money.close}
        </button>
      </header>
      <ContextHint topic="spend" />
      {error && <p role="alert" className="mb-3 text-sm text-page-error">{vi.money.spendError}</p>}
      {outcome.length > 0 && (
        <div role="status" className="mb-3 space-y-1 rounded border border-page-border p-2 text-sm">
          {outcome.map((entry, i) => <p key={i}>{entry.text}</p>)}
        </div>
      )}
      {children ?? (options.length ? (
        <ul className="space-y-2">
          {options.map((option) => {
            const kind = vi.money.actions[option.kind as keyof typeof vi.money.actions];
            const risk = "risk" in option ? vi.risk[option.risk as keyof typeof vi.risk] : undefined;
            const price = typeof option.price === "bigint"
              ? `${moneyNumber(option.price)} ${unit}`
              : option.price && nominalMoney(option.price.nominal, unit);
            return (
              <li key={option.choiceId}>
                <button
                  type="button"
                  disabled={busy || !option.affordable}
                  onClick={() => onSpend(option.choiceId)}
                  className="flex w-full min-w-0 flex-wrap justify-between gap-x-4 gap-y-1 rounded border border-page-amber-border bg-page-panel/60 px-3 py-2 text-left enabled:hover:border-amber-600 disabled:opacity-60"
                >
                  <span className="min-w-0 font-medium">{option.title}</span>
                  {price && <span className="min-w-0 tabular-nums text-page-amber">{price}</span>}
                  <span className="flex w-full flex-wrap gap-x-3 text-xs text-page-muted">
                    {kind && <span>{kind}</span>}
                    {risk && <span className="text-page-amber">{risk}</span>}
                    {typeof option.price === "object" && <span>{vi.money.realDollars(moneyNumber(option.price.real))}</span>}
                    {!option.affordable && <span>{vi.money.unaffordable}</span>}
                  </span>
                </button>
              </li>
            );
          })}
        </ul>
      ) : <p className="text-sm text-page-muted">{vi.money.noOptions}</p>)}
    </dialog>
  );
}
