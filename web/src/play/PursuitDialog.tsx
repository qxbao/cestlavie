import { useEffect, useRef, useState } from "react";
import type { LifeView, PursuitInfo } from "../gen/cestlavie/v1/life_pb";
import { play } from "./strings";
import "./decision.css";
import { Icon } from "../ui/icons";

const s = play.pursuit;

/** Why a Pursuit cannot be taken in the displayed year ("" when it can). The server's reason is a snapshot, so the
 *  age window is read again here against the year on screen. */
export function lockedReason(p: PursuitInfo, age: number, open: string[]): string {
  if (open.length ? open.includes(p.id) : p.available) return "";
  if (p.maxAge > 0) {
    if (age < p.minAge) return s.fromAge(p.minAge);
    if (age > p.maxAge) return s.untilAge(p.maxAge);
  }
  return p.lockedReason || s.lockedFallback;
}

function Option({ p, selected, reason, onPick }: { p: PursuitInfo; selected: boolean; reason: string; onPick: (row: HTMLElement) => void }) {
  const locked = reason !== "";
  return (
    <li>
      <button
        type="button"
        role="radio"
        aria-checked={selected}
        disabled={locked && !selected}
        data-locked={locked}
        onClick={(event) => onPick(event.currentTarget)}
        className="spend-row pursuit-option"
      >
        <span className="min-w-0 space-y-1">
          <span className="block font-semibold">{p.name}</span>
          {p.summary && <span className="block text-sm">{p.summary}</span>}
          {p.matters && <span className="block text-xs text-fg-2">{s.matters}: {p.matters}</span>}
          {locked && <span className="block text-xs text-fg-2">{reason}</span>}
        </span>
      </button>
    </li>
  );
}

/** The Pursuit picker (docs/ui-design.md §10): grouped, described cards. Choose the main one, then, in a Life, an
 *  optional secondary one. The same dialog serves a Life and an Afterlife. */
export function PursuitDialog({ life, open, age, withSecondary, busy, onConfirm, onClose }: {
  life: LifeView; open: string[]; age: number; withSecondary: boolean; busy: boolean;
  onConfirm: (main: string, secondary: string) => void; onClose: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (!dialog.showModal) {
      dialog.dataset.inline = "true"; // no top layer: decision.css pins it to the viewport
      dialog.open = true;
      return;
    }
    dialog.showModal();
    // The sheet takes the focus itself: no ring lights up on its close button when it opens by pointer.
    dialog.focus();
    return () => dialog.close();
  }, []);

  const [step, setStep] = useState<"main" | "second">("main");
  const [main, setMain] = useState(life.pursuitMain);
  const [second, setSecond] = useState(life.pursuitSecondary);
  const pursuits = life.pursuits ?? [];
  const picking = step === "main" ? pursuits : pursuits.filter((p) => p.id !== main);
  const groups: { name: string; items: PursuitInfo[] }[] = [];
  for (const p of picking) {
    const name = p.group || s.otherGroup;
    let group = groups.find((g) => g.name === name);
    if (!group) groups.push((group = { name, items: [] }));
    group.items.push(p);
  }
  const confirm = () => {
    const secondary = withSecondary && second !== main ? second : "";
    if (main !== life.pursuitMain || secondary !== life.pursuitSecondary) onConfirm(main, secondary);
    else onClose();
  };
  const goOn = step === "main" && withSecondary;
  // A new step is a new list: start it at the top instead of wherever the last one was scrolled to.
  useEffect(() => {
    const dialog = ref.current;
    if (dialog) dialog.scrollTop = 0;
    dialog?.querySelector(".spend-body")?.scrollTo?.(0, 0);
  }, [step]);

  return (
    <dialog
      ref={ref}
      tabIndex={-1}
      aria-label={s.dialogTitle}
      aria-modal="true"
      className="spend-dialog modal-card panel m-auto wrap-anywhere"
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <header className="spend-header">
        <p className="decision-kicker font-semibold text-accent">{s.dialogTitle}</p>
        <button type="button" onClick={onClose} className="btn btn-ghost dialog-close" aria-label={s.close} title={s.close}><Icon name="close" /></button>
      </header>
      <div className="spend-body">
        <h2 className="decision-title spend-title">{step === "main" ? s.mainStep : s.secondStep}</h2>
        <p className="mt-2 text-sm text-fg-2">{step === "main" ? s.mainHint : s.secondHint}</p>
        <div role="radiogroup" aria-label={step === "main" ? s.mainStep : s.secondStep}>
          {step === "second" && (
            <ul className="mt-4">
              <li>
                <button type="button" role="radio" aria-checked={second === ""} className="spend-row pursuit-option" onClick={() => setSecond("")}>
                  <span className="font-semibold">{s.noSecond}</span>
                </button>
              </li>
            </ul>
          )}
          {groups.map((g) => (
            <section key={g.name} aria-label={g.name}>
              <h3 className="mt-4 mb-2 text-xs font-semibold text-fg-2">{g.name}</h3>
              <ul className="space-y-2">
                {g.items.map((p) => (
                  <Option
                    key={p.id}
                    p={p}
                    selected={(step === "main" ? main : second) === p.id}
                    reason={lockedReason(p, age, open)}
                    onPick={(row) => {
                      if (step === "main") setMain(p.id);
                      else setSecond(p.id);
                      row.scrollIntoView?.({ block: "nearest" }); // the chosen row stays in view beside "Xác nhận"
                    }}
                  />
                ))}
              </ul>
            </section>
          ))}
        </div>
      </div>
      {/* The way on stays in view: the list scrolls, the footer does not. */}
      <footer className="dialog-footer">
        {step === "second" && <button type="button" className="btn btn-ghost" onClick={() => setStep("main")}><Icon name="back" />{s.back}</button>}
        {goOn ? (
          <button type="button" className="btn btn-primary" disabled={busy} onClick={() => setStep("second")}>{s.next}<Icon name="next" /></button>
        ) : (
          <button type="button" className="btn btn-primary" disabled={busy} onClick={confirm}><Icon name="check" />{s.confirm}</button>
        )}
      </footer>
    </dialog>
  );
}
