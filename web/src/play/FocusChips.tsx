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

function contextLine(work: WorkView, place?: string): string {
  const status = work.occupationName
    ? [work.occupationName, work.office?.title || work.rankName].filter(Boolean).join(" · ")
    : work.retired ? vi.work.retired : work.focusStatus || focusStrings.noStatus;
  return [status, place].filter(Boolean).join(" · ");
}

/**
 * "Năm nay dồn sức cho": the context line, then one compact chip per Focus on offer at this age, each with its
 * effect hints (see content/focuses.yml). Babies get a sentence instead of chips.
 */
export function FocusChips({ work, age, place, auto, locked, pending, onFocus }: {
  work: WorkView; age: number; place?: string; auto?: boolean;
  /** Only an open investment card locks the chips; a request in flight does not (the pick waits for it). */
  locked: boolean;
  /** The Focus on its way to the server, shown as chosen at once. */
  pending?: string;
  onFocus: (id: string) => void;
}) {
  const options = work.focusOptions ?? [];
  const value = pending || work.focus || "balanced";
  return (
    <div role="group" aria-label={vi.work.focus} className="space-y-2">
      <div>
        <p className="panel-title text-base leading-tight"><Icon name="focus" className="panel-icon" />{focusStrings.title}</p>
        <p className="text-sm text-fg-2">{contextLine(work, place)}</p>
      </div>
      {options.length === 0 && age < 6 && <p className="text-sm">{focusStrings.babyNote}</p>}
      {options.length > 0 && (
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3">
          {options.map((option) => {
            // Effects ("Sức khỏe↓", "Tay nghề↑") each stay whole and only the gaps wrap; a sentence wraps as text.
            const effects = optionHint(option);
            const note = effects ? "" : option.default ? focusStrings.neutralHint : option.id === "work" ? focusStrings.needsJob : "";
            return (
              <button key={option.id} type="button" className="focus-chip" aria-pressed={value === option.id} disabled={locked}
                onClick={() => onFocus(option.id)}>
                <span className="text-sm font-semibold leading-tight">{option.name}</span>
                {effects && <small className="focus-effects">{effects.split(" · ").map((part) => <span key={part}>{part}</span>)}</small>}
                {note && <small className="focus-note">{note}</small>}
              </button>
            );
          })}
        </div>
      )}
      {auto && options.length > 0 && <p className="text-xs text-fg-2">{focusStrings.autoNote}</p>}
    </div>
  );
}
