import { createContext, useContext, useEffect, useState, useSyncExternalStore, type ReactNode } from "react";
import type { GameApi } from "./api";
import type { GetHelpLinesResponse } from "./gen/cestlavie/v1/life_pb";
import { vi } from "./i18n";
import { Icon } from "./ui/icons";

/**
 * Safety on the client (ADR 0013 decision 10). "Bớt cảnh nặng" is a device preference: the engine skips heavy-tagged
 * cards and Moments for a Soul that has it, so the choice is sent with StartLife and Choose and recorded server-side
 * in the Soul's action log (that is what keeps replay exact). The help-line box shows beside a line that carries one
 * of the heavy tags the server names; the numbers come from content/helplines.yml, never from the client.
 */

const GENTLE_KEY = "cestlavie.gentle";
let memory: boolean | undefined; // the preference when storage is blocked
const listeners = new Set<() => void>();

/** The stored preference: undefined until the player has ever touched the setting. */
export function gentlePreference(): boolean | undefined {
  try {
    const saved = localStorage.getItem(GENTLE_KEY);
    if (saved === "1") return true;
    if (saved === "0") return false;
  } catch {
    // Blocked storage falls back to the value kept for this page.
  }
  return memory;
}

export function setGentlePreference(on: boolean): void {
  memory = on;
  try {
    localStorage.setItem(GENTLE_KEY, on ? "1" : "0");
  } catch {
    // The setting still holds for this page.
  }
  listeners.forEach((listener) => listener());
}

/** The setting as a request field: absent until the player has touched it, so an untouched device never changes a Soul. */
export function gentleField(): { gentle?: boolean } {
  const saved = gentlePreference();
  return saved === undefined ? {} : { gentle: saved };
}

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

/** The "Bớt cảnh nặng" setting and a way to change it. */
export function useGentle(): [boolean, (on: boolean) => void] {
  const on = useSyncExternalStore(subscribe, () => gentlePreference() ?? false);
  return [on, setGentlePreference];
}

type Help = Pick<GetHelpLinesResponse, "lines" | "showFor" | "hideInShares">;
const NO_HELP: Help = { lines: [], showFor: [], hideInShares: [] };
const HelpContext = createContext<Help>(NO_HELP);

/** Help lines for a Territory, fetched once per Territory ("" = every line, for the menu). Absent API = no lines. */
export function useHelpLines(api: Pick<GameApi, "getHelpLines"> | undefined, territory: string, enabled = true): Help {
  const [help, setHelp] = useState<{ territory: string; value: Help }>({ territory: "\0", value: NO_HELP });
  useEffect(() => {
    if (!enabled || !api?.getHelpLines || help.territory === territory) return;
    let live = true;
    api.getHelpLines({ territory }).then(
      (res) => live && setHelp({ territory, value: { lines: res.lines, showFor: res.showFor, hideInShares: res.hideInShares } }),
      () => live && setHelp({ territory, value: NO_HELP }), // a failed fetch just shows no box
    );
    return () => {
      live = false;
    };
  }, [api, territory, enabled, help.territory]);
  return help.value;
}

/** Makes the help lines of the Life's Territory available to the lines and cards below it. */
export function HelpProvider({ api, territory, children }: { api?: GameApi; territory: string; children: ReactNode }) {
  return <HelpContext.Provider value={useHelpLines(api, territory)}>{children}</HelpContext.Provider>;
}

export function HelpList({ lines }: { lines: Help["lines"] }) {
  return (
    <ul className="mt-1 grid gap-1 text-sm">
      {lines.map((line) => (
        <li key={`${line.name}/${line.number}/${line.url}`}>
          <span className="font-medium">{line.name}</span>
          {line.number && <>: <a className="underline underline-offset-2" href={`tel:${line.number.replace(/[^\d+]/g, "")}`}>{line.number}</a></>}
          {line.url && (
            <>{line.number ? " · " : ": "}<a className="underline underline-offset-2 wrap-anywhere" href={line.url} target="_blank" rel="noreferrer">{line.url.replace(/^https?:\/\//, "")}</a></>
          )}
          {line.note && <span className="text-fg-2"> ({line.note})</span>}
        </li>
      ))}
    </ul>
  );
}

/** A quiet, collapsed box beside a hard moment: shown only when the line carries a tag that needs help lines. */
export function HelpBox({ tags }: { tags?: readonly string[] }) {
  const { lines, showFor } = useContext(HelpContext);
  if (!tags?.some((tag) => showFor.includes(tag)) || lines.length === 0) return null;
  return (
    <details className="help-box mt-2 text-sm text-fg-2">
      <summary className="cursor-pointer">{vi.safety.helpTitle}</summary>
      <p className="mt-1">{vi.safety.helpIntro}</p>
      <HelpList lines={lines} />
    </details>
  );
}

/** "Bớt cảnh nặng": a switch for the "⋯" menu and the first-run screen. */
export function GentleToggle({ variant = "menu" }: { variant?: "menu" | "plain" }) {
  const [on, set] = useGentle();
  if (variant === "plain") {
    return (
      <label className="flex items-start gap-2 text-sm">
        <input type="checkbox" className="mt-1 size-4 accent-accent" checked={on} onChange={(event) => set(event.target.checked)} />
        <span><strong>{vi.safety.gentle}</strong>. {vi.safety.gentleHint}</span>
      </label>
    );
  }
  return (
    <button type="button" aria-pressed={on} aria-label={vi.safety.gentle} onClick={() => set(!on)} className="menu-item" title={vi.safety.gentleHint}>
      <span className="menu-label"><Icon name="gentle" />{vi.safety.gentle}</span>
      <span aria-hidden="true" className="menu-switch" />
    </button>
  );
}

/** "Nếu bạn đang gặp khó khăn" in the "⋯" menu: every help line, since the menu does not know the player's country. */
export function HelpMenuItem({ api }: { api?: GameApi }) {
  const [open, setOpen] = useState(false);
  const { lines } = useHelpLines(api, "", open);
  return (
    <details className="menu-item menu-details" onToggle={(event) => setOpen(event.currentTarget.open)}>
      <summary className="cursor-pointer"><span className="menu-label"><Icon name="help" />{vi.safety.helpTitle}</span></summary>
      <p className="mt-1 text-sm text-fg-2">{vi.safety.helpIntro}</p>
      <HelpList lines={lines} />
    </details>
  );
}
