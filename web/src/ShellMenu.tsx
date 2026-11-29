import { useEffect, useRef, useState, type ReactNode } from "react";
import { AccountControls } from "./AccountControls";
import type { GameApi } from "./api";
import { GentleToggle } from "./safety";
import { ThemeToggle } from "./ThemeToggle";

/** The "⋯" menu every screen carries (docs/ui-design.md §1b): the screen's own extras (the play HUD adds Share),
 *  theme, "Bớt cảnh nặng" and the account, each one row of the same kind. */
export function ShellMenu({ api, label = "Tùy chọn khác", children, onOpenChange }: {
  api?: GameApi; label?: string; children?: ReactNode;
  /** Told when the menu opens or closes (the play screen holds the year clock while it is open). */
  onOpenChange?: (open: boolean) => void;
}) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);
  useEffect(() => {
    onOpenChange?.(open);
  }, [open, onOpenChange]);
  useEffect(() => () => onOpenChange?.(false), [onOpenChange]);
  useEffect(() => {
    if (!open) return;
    const close = (event: Event) => {
      if (event.type === "keydown" ? (event as KeyboardEvent).key === "Escape" : !root.current?.contains(event.target as Node)) setOpen(false);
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
      <button type="button" className="btn btn-ghost h-10 w-10 p-0 text-xl" aria-label={label} aria-expanded={open}
        onClick={() => setOpen((v) => !v)}>
        <svg aria-hidden="true" viewBox="0 0 24 24" width="20" height="20" fill="currentColor"><circle cx="5" cy="12" r="2" /><circle cx="12" cy="12" r="2" /><circle cx="19" cy="12" r="2" /></svg>
      </button>
      {/* Kept mounted so account notices and their timers survive closing the menu. */}
      <div hidden={!open} className="panel absolute right-0 top-12 z-50 grid w-72 gap-0.5 p-1.5">
        {children}
        <ThemeToggle />
        <GentleToggle />
        {api && <AccountControls api={api} />}
      </div>
    </div>
  );
}
