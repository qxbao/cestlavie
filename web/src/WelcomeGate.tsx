import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { vi } from "./i18n";
import { useGentle } from "./safety";
import "./birth/birth.css";
import "./welcome.css";

const SEEN_KEY = "cestlavie.welcomeSeen";
const SEAL_MS = 900;

function seen(): boolean {
  try {
    return localStorage.getItem(SEEN_KEY) === "1";
  } catch {
    return true; // storage blocked: never nag on every visit
  }
}

function markSeen() {
  try {
    localStorage.setItem(SEEN_KEY, "1");
  } catch {
    // storage blocked: the contract simply opens again next visit
  }
}

function reducedMotion(): boolean {
  return typeof window.matchMedia === "function" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

/** The intro and 18+ warning as a contract the player signs (docs/ui-design.md §7): it opens by itself on the first
 *  visit and later from the small link under the Start button. */
export function WelcomeNote() {
  const [open, setOpen] = useState(() => !seen());
  const close = () => {
    markSeen();
    setOpen(false);
  };
  return (
    <>
      <button type="button" className="hero-note text-sm text-eggshell/80 underline underline-offset-4" onClick={() => setOpen(true)}>
        {vi.welcome.open}
      </button>
      {open && createPortal(<Contract onClose={close} />, document.body)}
    </>
  );
}

function Contract({ onClose }: { onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null);
  const signer = useRef<HTMLInputElement>(null);
  const [gentle, setGentle] = useGentle();
  const [name, setName] = useState("");
  const [signed, setSigned] = useState(false);
  useEffect(() => {
    const dialog = ref.current;
    if (!dialog) return;
    if (!dialog.showModal) {
      dialog.open = true;
      return;
    }
    dialog.showModal();
    signer.current?.focus(); // start on the signature line, not on the optional box
    return () => dialog.close();
  }, []);
  useEffect(() => {
    if (!signed) return;
    const timer = window.setTimeout(onClose, reducedMotion() ? 0 : SEAL_MS);
    return () => window.clearTimeout(timer);
  }, [signed, onClose]);
  const w = vi.welcome;
  return (
    <dialog
      ref={ref}
      aria-label={w.title}
      aria-modal="true"
      className="pact-dialog m-auto"
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <div className="birth-rod" aria-hidden="true" />
      <form
        className="birth-page pact-page"
        onSubmit={(event) => {
          event.preventDefault();
          event.stopPropagation(); // React bubbles submit through portals; never start a Life from here
          setSigned(true);
        }}
      >
        <p className="birth-kicker pact-kicker">{w.kicker}</p>
        <h2 className="pact-title">{w.title}</h2>
        <ol className="pact-terms">
          {w.terms.map((term) => <li key={term}>{term}</li>)}
          <li>
            <label className="pact-gentle">
              <input type="checkbox" checked={gentle} onChange={(event) => setGentle(event.target.checked)} />
              <span>
                <span className="pact-gentle-title">{w.gentle}</span>
                <span className="pact-gentle-note">{w.gentleNote}</span>
              </span>
            </label>
          </li>
        </ol>
        <div className="pact-sign">
          <label className="pact-signer">
            <span className="pact-signer-label">{w.signer}</span>
            <input
              value={name}
              onChange={(event) => setName(event.target.value)}
              placeholder={w.signPlaceholder}
              maxLength={40}
              autoComplete="off"
              ref={signer}
              disabled={signed}
            />
          </label>
          {signed ? (
            <span className="pact-seal" role="status">{w.sealed}</span>
          ) : (
            <button type="submit" className="btn btn-primary pact-button">{w.sign}</button>
          )}
        </div>
      </form>
      <div className="birth-rod" aria-hidden="true" />
    </dialog>
  );
}
