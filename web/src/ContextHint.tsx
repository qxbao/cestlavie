import { useEffect, useState } from "react";
import { deviceHasSeen, markDeviceSeen } from "./devicePreferences";
import { vi } from "./i18n";
import "./play/decision.css";

type Topic = keyof typeof vi.hints;
const ALL_OFF = "cestlavie.hint.all";

/** A one-time hint in place (the guided first Life, docs/ui-design.md "Guided first Life"): shown the first time its
 *  topic is met on this device, then never again; "Tắt hết gợi ý" turns every hint off for good. */
export function ContextHint({ topic }: { topic: Topic }) {
  const storageKey = `cestlavie.hint.${topic}`;
  const [visible, setVisible] = useState(() => !deviceHasSeen(storageKey) && !deviceHasSeen(ALL_OFF));
  useEffect(() => {
    if (visible) markDeviceSeen(storageKey);
  }, [storageKey, visible]);

  if (!visible) return null;
  return (
    <div className="context-hint flex flex-wrap items-start justify-between gap-x-2 gap-y-1">
      <p className="min-w-[min(100%,16rem)] flex-1">{vi.hints[topic].text}</p>
      <span className="ml-auto flex shrink-0 gap-1">
        <button type="button" className="rounded-full px-2 py-1 text-accent underline"
          aria-label={vi.hints[topic].dismiss} onClick={() => setVisible(false)}>
          {vi.dismissHint}
        </button>
        <button type="button" className="rounded-full px-2 py-1 text-fg-2 underline"
          onClick={() => { markDeviceSeen(ALL_OFF); setVisible(false); }}>
          {vi.hintsAllOff}
        </button>
      </span>
    </div>
  );
}
