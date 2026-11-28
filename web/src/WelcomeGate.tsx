import { useEffect, useRef, useState } from "react";
import { vi } from "./i18n";
import { GentleToggle } from "./safety";

const SEEN_KEY = "cestlavie.welcomeSeen";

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
    // storage blocked: the dialog simply opens again next visit
  }
}

/** The intro and 18+ content warning as a modal (docs/ui-design.md §7): it opens by itself on the first visit and
 *  later from the small link under the Start button. */
export function WelcomeNote() {
  const [open, setOpen] = useState(() => !seen());
  const close = () => {
    markSeen();
    setOpen(false);
  };
  return (
    <>
      <button type="button" className="hero-note text-sm text-eggshell/85 underline underline-offset-2" onClick={() => setOpen(true)}>
        {vi.welcome.open}
      </button>
      {open && <WelcomeDialog onClose={close} />}
    </>
  );
}

function WelcomeDialog({ onClose }: { onClose: () => void }) {
  const ref = useRef<HTMLDialogElement>(null);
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
  const w = vi.welcome;
  return (
    <dialog
      ref={ref}
      aria-label={w.title}
      aria-modal="true"
      className="spend-dialog modal-card panel m-auto max-w-md wrap-anywhere"
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <div className="spend-body space-y-3 text-left">
        <h2 className="decision-title spend-title">{w.title}</h2>
        <p>{w.intro}</p>
        <p><strong>{w.warning}</strong> {w.themes}</p>
        <p className="text-sm text-fg-2">{w.boundaries}</p>
        <div className="pt-1"><GentleToggle variant="plain" /></div>
        <div className="flex justify-end pt-2">
          <button type="button" className="btn btn-primary" onClick={onClose}>{w.acknowledge}</button>
        </div>
      </div>
    </dialog>
  );
}
