import { useEffect, useState } from "react";
import { deviceHasSeen, markDeviceSeen } from "./devicePreferences";
import { vi } from "./i18n";
import "./play/decision.css";

export function ContextHint({ topic }: { topic: keyof typeof vi.hints }) {
  const storageKey = `cestlavie.hint.${topic}`;
  const [visible, setVisible] = useState(() => !deviceHasSeen(storageKey));
  useEffect(() => {
    if (visible) markDeviceSeen(storageKey);
  }, [storageKey, visible]);

  if (!visible) return null;
  return (
    <div className="context-hint flex flex-wrap items-start justify-between gap-2">
      <p className="min-w-0 flex-1">{vi.hints[topic].text}</p>
      <button type="button" className="rounded-full px-2 py-1 text-accent underline"
        aria-label={vi.hints[topic].dismiss} onClick={() => setVisible(false)}>
        {vi.dismissHint}
      </button>
    </div>
  );
}
