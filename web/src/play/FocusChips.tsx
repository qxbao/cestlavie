import { useEffect, useRef, type ReactNode } from "react";
import type { ChoiceEffect, FocusOption, WorkView } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { effectHint } from "./effects";
import { focusStrings } from "./focusStrings";
import { Icon } from "../ui/icons";

const SKILL_PREFIX = "skill:";

/** "Tay nghề↑ · Sức khỏe↓": the Skill effects by name, the rest through the shared effect hint. */
function optionHint(option: FocusOption): string {
  const skills = (option.effects ?? []).filter((e) => e.key.startsWith(SKILL_PREFIX));
  const rest: ChoiceEffect[] = (option.effects ?? []).filter((e) => !e.key.startsWith(SKILL_PREFIX));
  const named = skills.flatMap((e) => {
    const name = vi.skills[e.key.slice(SKILL_PREFIX.length) as keyof typeof vi.skills];
    return name && e.direction !== 0 ? [`${name}${e.direction > 0 ? "↑" : "↓"}`] : [];
  });
  // Keep the server's order: stats first, then Skills, then money.
  const money = rest.filter((e) => e.key === "money");
  const stats = rest.filter((e) => e.key !== "money");
  return [effectHint(stats), ...named, effectHint(money)].filter(Boolean).join(" · ");
}

/** What the Life is doing now: its Occupation and rank, or its status (the place is in the HUD already). */
function contextLine(work: WorkView): string {
  return work.occupationName
    ? [work.occupationName, work.office?.title || work.rankName].filter(Boolean).join(", ")
    : work.retired ? vi.work.retired : work.focusStatus || focusStrings.noStatus;
}

/** What a Focus does: its effects as whole words, or a note when it changes nothing. */
function Hint({ option, className = "" }: { option: FocusOption; className?: string }) {
  const effects = optionHint(option);
  const note = effects ? "" : option.default ? focusStrings.neutralHint : option.id === "work" ? focusStrings.needsJob : "";
  if (!effects && !note) return null;
  return (
    <span className={`focus-hint ${className}`}>
      {effects ? effects.split(" · ").map((part) => <span key={part}>{part}</span>) : <span>{note}</span>}
    </span>
  );
}

/**
 * "Năm nay dồn sức cho": the heading with the Spend button beside it and what the Life is doing now, then one short
 * button per Focus on offer at this age (its name only, its effects in the tooltip), and under them one line saying
 * what the chosen Focus does (see content/focuses.yml). Babies get a sentence instead.
 */
export function FocusChips({ work, age, auto, locked, pending, onFocus, action }: {
  work: WorkView; age: number; auto?: boolean;
  /** Only an open investment card locks the chips; a request in flight does not (the pick waits for it). */
  locked: boolean;
  /** The Focus on its way to the server, shown as chosen at once. */
  pending?: string;
  onFocus: (id: string) => void;
  /** The Spend button, at the head of the block. */
  action?: ReactNode;
}) {
  const options = work.focusOptions ?? [];
  const value = pending || work.focus || "balanced";
  const chosen = options.find((option) => option.id === value);
  const pills = useRef<HTMLDivElement>(null);
  // On a phone the row scrolls sideways: keep the chosen Focus in view.
  useEffect(() => {
    const row = pills.current;
    const on = row?.querySelector<HTMLElement>('[aria-pressed="true"]');
    if (row && on && row.scrollWidth > row.clientWidth) row.scrollLeft = Math.max(0, on.offsetLeft - row.clientWidth / 2 + on.offsetWidth / 2);
  }, [value]);
  return (
    <div role="group" aria-label={vi.work.focus} className="focus-block">
      <div className="focus-head">
        <div className="min-w-0">
          <p className="panel-title text-base leading-tight"><Icon name="focus" className="panel-icon" />{focusStrings.title}</p>
          <p className="focus-status">{contextLine(work)}</p>
        </div>
        {action}
      </div>
      {options.length === 0 && age < 6 && <p className="text-sm">{focusStrings.babyNote}</p>}
      {options.length > 0 && (
        <>
          <div ref={pills} className="focus-pills">
            {options.map((option) => (
              <button key={option.id} type="button" className="focus-pill" aria-pressed={value === option.id} disabled={locked}
                title={optionHint(option) || undefined} onClick={() => onFocus(option.id)}>
                {option.name}
              </button>
            ))}
          </div>
          {chosen && <p className="focus-current"><b>{chosen.name}</b><Hint option={chosen} /></p>}
        </>
      )}
      {auto && options.length > 0 && <p className="text-xs text-fg-2">{focusStrings.autoNote}</p>}
    </div>
  );
}
