import { useState } from "react";
import { vi } from "../i18n";
import { Icon } from "../ui/icons";
import { drawEpitaph, type EpitaphData } from "./epitaph";

/** Saves the epitaph card of a finished Life as a PNG (epitaph.ts). The image is made in the browser. */
export function EpitaphButton({ data }: { data: EpitaphData }) {
  const [state, setState] = useState<"idle" | "busy" | "failed">("idle");
  const save = async () => {
    setState("busy");
    try {
      const blob = await drawEpitaph(data);
      if (!blob) throw new Error("no canvas");
      const href = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = href;
      a.download = vi.epitaph.fileName(data.name, data.birthYear);
      a.click();
      setTimeout(() => URL.revokeObjectURL(href), 10_000);
      setState("idle");
    } catch {
      setState("failed");
    }
  };
  return (
    <div className="space-y-1 text-xs">
      <button type="button" className="btn btn-ghost min-h-8 px-3 py-1 text-xs" disabled={state === "busy"} onClick={() => void save()}>
        <Icon name="epitaph" />{vi.epitaph.save}
      </button>
      {state === "failed" && <p role="status" className="text-fg-2">{vi.epitaph.failed}</p>}
    </div>
  );
}
