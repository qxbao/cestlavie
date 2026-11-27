import { useEffect, useState } from "react";
import { deviceHasSeen, markDeviceSeen } from "./devicePreferences";
import { vi } from "./i18n";

export function ContextHint({ topic }: { topic: keyof typeof vi.hints }) {
  const storageKey = `cestlavie.hint.${topic}`;
  const [visible, setVisible] = useState(() => !deviceHasSeen(storageKey));
  useEffect(() => {
    if (visible) markDeviceSeen(storageKey);
  }, [storageKey, visible]);

  if (!visible) return null;
  return (
    <div className="my-2 flex flex-wrap items-start justify-between gap-2 rounded border border-page-border bg-page-panel p-2 text-sm text-page-ink">
      <p className="min-w-0 flex-1">{vi.hints[topic].text}</p>
      <button type="button" className="rounded px-2 py-1 underline"
        aria-label={vi.hints[topic].dismiss} onClick={() => setVisible(false)}>
        {vi.dismissHint}
      </button>
    </div>
  );
}
