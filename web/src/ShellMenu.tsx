import { useEffect, useRef, useState, type ReactNode } from "react";
import { AccountControls } from "./AccountControls";
import type { GameApi } from "./api";
import { vi } from "./i18n";
import { GentleToggle } from "./safety";
import { ThemeToggle } from "./ThemeToggle";

/** The "⋯" menu every screen carries (docs/ui-design.md §1b): the screen's own extras (the play HUD adds Share),
 *  then the settings (theme, "Bớt cảnh nặng") and the account, each a group of its own on a solid sheet. */
export function ShellMenu({ api, label = "Tùy chọn khác", children, onOpenChange }: {
  api?: GameApi; label?: string; children?: ReactNode;
  /** Told when the menu opens or closes (the play screen holds the year clock while it is open). */
  onOpenChange?: (open: boolean) => void;
}) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  useEffect(() => {
    onOpenChange?.(open);
  }, [open, onOpenChange]);
  useEffect(() => () => onOpenChange?.(false), [onOpenChange]);
  useEffect(() => {
    if (!open) return;
    // The keyboard lands on the first row; Escape hands it back to the "⋯" button.
    panel.current?.querySelector<HTMLElement>("button:not(:disabled), summary")?.focus({ preventScroll: true });
    const close = (event: Event) => {
      if (event.type === "keydown") {
        if ((event as KeyboardEvent).key !== "Escape") return;
        setOpen(false);
        trigger.current?.focus();
      } else if (!root.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener("pointerdown", close);
    document.addEventListener("keydown", close);
    return () => {
      document.removeEventListener("pointerdown", close);
      document.removeEventListener("keydown", close);
    };
  }, [open]);
  return (
    <div ref={root} className="relative">
      <button ref={trigger} type="button" className="btn btn-ghost menu-trigger h-10 w-10 p-0 text-xl" aria-label={label}
        aria-expanded={open} onClick={() => setOpen((v) => !v)}>
        <svg aria-hidden="true" viewBox="0 0 24 24" width="20" height="20" fill="currentColor"><circle cx="5" cy="12" r="2" /><circle cx="12" cy="12" r="2" /><circle cx="19" cy="12" r="2" /></svg>
      </button>
      {/* Kept mounted so account notices and their timers survive closing the menu. */}
      <div ref={panel} hidden={!open} className="menu-panel">
        {children && <div className="menu-section">{children}</div>}
        <div className="menu-section" role="group" aria-label={vi.menu.settings}>
          <p className="menu-heading" aria-hidden="true">{vi.menu.settings}</p>
          <ThemeToggle />
          <GentleToggle />
        </div>
        {api && <AccountControls api={api} />}
      </div>
    </div>
  );
}
