import { useEffect, useRef, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { vi } from "../i18n";
import { Icon } from "./icons";
import "./ui.css";

/** Portals mount inside .game-shell so they keep the skin's colours (the tokens are defined there). */
function shellRoot(): HTMLElement {
  return document.querySelector<HTMLElement>(".game-shell") ?? document.body;
}

/** The one way the UI reports a problem (docs/ui-design.md, "Errors and confirmations"): a framed notice with a
 *  mark, a short message and its way out (retry, close). Never a bare red line. `floating` shows it as a toast at
 *  the bottom of the screen that closes by itself; otherwise it sits in the flow of the page. */
export function Notice({ children, onRetry, onClose, floating = false, closeAfterMs = 6_000 }: {
  children: ReactNode; onRetry?: () => void; onClose?: () => void; floating?: boolean; closeAfterMs?: number;
}) {
  useEffect(() => {
    if (!floating || !onClose) return;
    const timer = setTimeout(onClose, closeAfterMs);
    return () => clearTimeout(timer);
  }, [floating, onClose, closeAfterMs]);
  const body = (
    <div role="alert" className={floating ? "notice notice-floating" : "notice"}>
      <span className="notice-mark" aria-hidden="true"><Icon name="alert" /></span>
      <p className="notice-text">{children}</p>
      {(onRetry || onClose) && (
        <span className="notice-actions">
          {onRetry && <button type="button" className="btn btn-ghost notice-button" onClick={onRetry}><Icon name="retry" />{vi.retry}</button>}
          {onClose && (
            <button type="button" aria-label={vi.dismissHint} className="btn btn-ghost notice-button notice-close" onClick={onClose}><Icon name="close" /></button>
          )}
        </span>
      )}
    </div>
  );
  return floating ? createPortal(body, shellRoot()) : body;
}

/** A modal that asks before an action that cannot be undone (docs/ui-design.md, "Errors and confirmations"). */
export function ConfirmDialog({ title, children, confirm, busy = false, onConfirm, onCancel }: {
  title: string; children: ReactNode; confirm: string; busy?: boolean; onConfirm: () => void; onCancel: () => void;
}) {
  const ref = useRef<HTMLDialogElement>(null);
  const cancel = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (dialog.showModal) dialog.showModal();
    else dialog.open = true;
    cancel.current?.focus(); // the safe choice has the focus
    return () => dialog.close?.();
  }, []);
  return createPortal(
    <dialog ref={ref} aria-label={title} aria-modal="true" className="confirm-dialog m-auto"
      onCancel={(event) => { event.preventDefault(); onCancel(); }}>
      <h2 className="confirm-title">{title}</h2>
      <div className="confirm-body">{children}</div>
      <div className="confirm-actions">
        <button ref={cancel} type="button" className="btn btn-ghost" onClick={onCancel}>{vi.cancel}</button>
        <button type="button" className="btn btn-danger" disabled={busy} onClick={onConfirm}>{confirm}</button>
      </div>
    </dialog>,
    shellRoot(),
  );
}
